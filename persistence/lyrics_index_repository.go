package persistence

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	. "github.com/Masterminds/squirrel"
	"github.com/navidrome/navidrome/model"
	"github.com/navidrome/navidrome/utils/slice"
	"github.com/pocketbase/dbx"
)

const (
	// maxLyricsCandidates bounds the songs whose lines are compared with the query, per kind of match.
	maxLyricsCandidates = 300
	// minLyricsCoverage is the share of the query's words a line must have, so a line can be found
	// with some words wrong.
	minLyricsCoverage = 0.6
	// minLyricsLooseWords is the number of words a query needs before some of them may be wrong.
	minLyricsLooseWords = 3
)

type lyricsIndexRepository struct {
	sqlRepository
}

func NewLyricsIndexRepository(db dbx.Builder) model.LyricsIndexRepository {
	r := &lyricsIndexRepository{}
	r.db = db
	r.tableName = "media_file_lyrics"
	return r
}

func (r *lyricsIndexRepository) GetOutdated(ctx context.Context, settings string) ([]model.LyricsIndexTask, error) {
	// The folder changes when a lyrics file next to the song does, the song when its tags do.
	stamp := "media_file.updated_at || '|' || coalesce(folder.updated_at, '') || '|' || length(media_file.lyrics) || '|' || ?"
	current := Select("media_file.id as media_file_id").Column(stamp+" as stamp", settings).
		From("media_file").
		LeftJoin("folder on folder.id = media_file.folder_id").
		Where(Eq{"media_file.missing": false})
	sel := Select("current.media_file_id", "current.stamp").
		FromSelect(current, "current").
		LeftJoin("media_file_lyrics on media_file_lyrics.media_file_id = current.media_file_id").
		Where("media_file_lyrics.stamp is null or media_file_lyrics.stamp <> current.stamp")
	var res []model.LyricsIndexTask
	err := r.queryAll(ctx, sel, &res)
	return res, err
}

func (r *lyricsIndexRepository) Put(ctx context.Context, entries ...model.LyricsIndexEntry) error {
	for _, entry := range entries {
		lines := entry.Lines
		if lines == nil {
			lines = []model.LyricsIndexLine{}
		}
		encoded, err := json.Marshal(lines)
		if err != nil {
			return fmt.Errorf("encoding lyrics lines: %w", err)
		}
		text := strings.Join(slice.Map(lines, func(l model.LyricsIndexLine) string {
			return model.NormalizeLyricsText(l.Value)
		}), "\n")
		// The song may have been deleted since it was listed.
		_, err = r.executeSQL(ctx, Expr("insert into media_file_lyrics (media_file_id, stamp, lines, search_text) "+
			"select id, ?, ?, ? from media_file where id = ? "+
			"on conflict (media_file_id) do update set stamp = excluded.stamp, lines = excluded.lines, search_text = excluded.search_text",
			entry.Stamp, string(encoded), text, entry.MediaFileID))
		if err != nil {
			return err
		}
	}
	return nil
}

type dbLyricsCandidate struct {
	MediaFileID string `db:"media_file_id"`
	Lines       string `db:"lines"`
}

type scoredLyrics struct {
	mediaFileID string
	lineIndex   int
	line        model.LyricsIndexLine
	score       float64
}

func (r *lyricsIndexRepository) Search(ctx context.Context, query string, options ...model.QueryOptions) (model.LyricsMatches, error) {
	var opts model.QueryOptions
	if len(options) > 0 {
		opts = options[0]
	}
	q := newLyricsQuery(query)
	if len([]rune(q.text)) < 2 {
		return nil, nil
	}

	seen := map[string]struct{}{}
	var found []scoredLyrics
	for _, cond := range q.conditions() {
		candidates, err := r.candidates(ctx, cond, opts)
		if err != nil {
			return nil, fmt.Errorf("searching lyrics: %w", err)
		}
		for _, c := range candidates {
			if _, ok := seen[c.MediaFileID]; ok {
				continue
			}
			seen[c.MediaFileID] = struct{}{}
			var lines []model.LyricsIndexLine
			if err := json.Unmarshal([]byte(c.Lines), &lines); err != nil {
				return nil, fmt.Errorf("decoding lyrics lines: %w", err)
			}
			if index, score := q.bestLine(lines); score >= minLyricsCoverage {
				found = append(found, scoredLyrics{c.MediaFileID, index, lines[index], score})
			}
		}
	}
	// Stable, so equal scores keep the relevance order of the database.
	slices.SortStableFunc(found, func(a, b scoredLyrics) int { return cmp.Compare(b.score, a.score) })

	found = found[min(opts.Offset, len(found)):]
	if opts.Max > 0 {
		found = found[:min(opts.Max, len(found))]
	}
	return r.hydrate(ctx, found)
}

// lyricsCondition is one way of selecting candidates; order is empty when they have no relevance.
type lyricsCondition struct {
	match string
	like  string
}

func (r *lyricsIndexRepository) candidates(ctx context.Context, cond lyricsCondition, opts model.QueryOptions) ([]dbLyricsCandidate, error) {
	sel := Select("media_file_lyrics.media_file_id", "media_file_lyrics.lines").
		From("media_file_lyrics").
		Join("media_file on media_file.id = media_file_lyrics.media_file_id").
		Where(Eq{"media_file.missing": false}).
		Limit(maxLyricsCandidates)
	if cond.match != "" {
		sel = sel.Join("media_file_lyrics_fts on media_file_lyrics_fts.rowid = media_file_lyrics.id "+
			"and media_file_lyrics_fts match ?", cond.match).
			OrderBy("bm25(media_file_lyrics_fts)", "media_file_lyrics.id")
	} else {
		sel = sel.Where(Like{"media_file_lyrics.search_text": "%" + cond.like + "%"}).OrderBy("media_file_lyrics.id")
	}
	sel = r.applyLibraryFilter(ctx, sel, "media_file")
	if opts.Filters != nil {
		sel = sel.Where(opts.Filters)
	}
	var res []dbLyricsCandidate
	err := r.queryAll(ctx, sel, &res)
	return res, err
}

func (r *lyricsIndexRepository) hydrate(ctx context.Context, found []scoredLyrics) (model.LyricsMatches, error) {
	if len(found) == 0 {
		return nil, nil
	}
	ids := slice.Map(found, func(s scoredLyrics) string { return s.mediaFileID })
	songs, err := NewMediaFileRepository(r.db).GetAll(ctx, model.QueryOptions{Filters: Eq{"media_file.id": ids}})
	if err != nil {
		return nil, err
	}
	byID := make(map[string]model.MediaFile, len(songs))
	for _, song := range songs {
		byID[song.ID] = song
	}
	matches := make(model.LyricsMatches, 0, len(found))
	for _, s := range found {
		if song, ok := byID[s.mediaFileID]; ok {
			matches = append(matches, model.LyricsMatch{MediaFile: song, LineIndex: s.lineIndex, Line: s.line})
		}
	}
	return matches, nil
}

type lyricsQuery struct {
	text  string
	words []string
	cjk   bool
}

func newLyricsQuery(query string) lyricsQuery {
	text := model.NormalizeLyricsText(query)
	return lyricsQuery{text: text, words: slice.Unique(strings.Fields(text)), cjk: containsCJK(text)}
}

// conditions lists the ways to look for the query, from strict to loose. The words come from
// NormalizeLyricsText, so they hold nothing that is special to FTS5 once quoted.
func (q lyricsQuery) conditions() []lyricsCondition {
	if q.cjk {
		// These scripts don't separate words with spaces, so there are no words to match.
		return []lyricsCondition{{like: q.text}}
	}
	conditions := []lyricsCondition{{match: `"` + q.text + `"*`}}
	if len(q.words) == 1 {
		return conditions
	}
	quoted := slice.Map(q.words, func(w string) string { return `"` + w + `"` })
	all := slices.Clone(quoted)
	all[len(all)-1] += "*"
	conditions = append(conditions, lyricsCondition{match: strings.Join(all, " AND ")})
	if len(q.words) >= minLyricsLooseWords {
		conditions = append(conditions, lyricsCondition{match: strings.Join(quoted, " OR ")})
	}
	return conditions
}

// bestLine returns the line that matches the query best and how well: 1 when it has every word, more
// when it has them in the same order. People often remember words from two lines in a row, so each line
// is also tried together with the next one.
func (q lyricsQuery) bestLine(lines []model.LyricsIndexLine) (int, float64) {
	best, bestScore := 0, 0.0
	texts := slice.Map(lines, func(l model.LyricsIndexLine) string { return model.NormalizeLyricsText(l.Value) })
	for i, text := range texts {
		score := q.score(text)
		if i+1 < len(texts) {
			score = max(score, q.score(text+" "+texts[i+1])*0.95)
		}
		if score > bestScore {
			best, bestScore = i, score
		}
	}
	return best, bestScore
}

func (q lyricsQuery) score(text string) float64 {
	if strings.Contains(" "+text, " "+q.text) || (q.cjk && strings.Contains(text, q.text)) {
		return 2
	}
	words := strings.Fields(text)
	matched := 0
	for i, word := range q.words {
		last := i == len(q.words)-1
		if slices.ContainsFunc(words, func(w string) bool {
			return w == word || (last && strings.HasPrefix(w, word))
		}) {
			matched++
		}
	}
	return float64(matched) / float64(len(q.words))
}
