package model

import (
	"context"
	"strings"
	"unicode"

	"github.com/deluan/sanitize"
)

// LyricsIndexLine is one searchable line of a song's lyrics. Start has the lyrics' offset applied, and is
// nil when the lyrics are not timed.
type LyricsIndexLine struct {
	Start *int64 `json:"s,omitempty"`
	Value string `json:"v"`
}

// LyricsIndexTask is a song whose searchable lyrics are missing or out of date.
type LyricsIndexTask struct {
	MediaFileID string `db:"media_file_id"`
	Stamp       string `db:"stamp"` // to be stored with the new lines
}

type LyricsIndexEntry struct {
	LyricsIndexTask
	Lines []LyricsIndexLine // empty when the song has no lyrics
}

// LyricsMatch is a song found by its lyrics, with the line that matched best.
type LyricsMatch struct {
	MediaFile MediaFile
	LineIndex int
	Line      LyricsIndexLine
}

type LyricsMatches []LyricsMatch

type LyricsIndexRepository interface {
	// GetOutdated lists the songs to index. settings identifies the configuration the lyrics are
	// resolved with, so changing it makes every song outdated.
	GetOutdated(ctx context.Context, settings string) ([]LyricsIndexTask, error)
	Put(ctx context.Context, entries ...LyricsIndexEntry) error
	// Search finds songs by words from their lyrics, best match first. A few wrong or missing words
	// are tolerated. Only options.Max, Offset and Filters (on media_file columns) are used.
	Search(ctx context.Context, query string, options ...QueryOptions) (LyricsMatches, error)
}

// LyricsIndexLines returns the searchable lines of a song's main lyrics.
func LyricsIndexLines(list LyricList) []LyricsIndexLine {
	main, ok := list.Main()
	if !ok {
		return nil
	}
	var lines []LyricsIndexLine
	for _, line := range main.Line {
		value := strings.Join(strings.Fields(line.Value), " ")
		if NormalizeLyricsText(value) == "" {
			continue
		}
		indexed := LyricsIndexLine{Value: value}
		if main.Synced && line.Start != nil {
			start := *line.Start
			if main.Offset != nil {
				start = max(0, start-*main.Offset)
			}
			indexed.Start = &start
		}
		lines = append(lines, indexed)
	}
	return lines
}

// NormalizeLyricsText reduces text to lowercase, unaccented words separated by single spaces.
// Apostrophes are dropped rather than split on, so "don't", "don’t" and "dont" are the same word.
func NormalizeLyricsText(text string) string {
	text = strings.ToLower(sanitize.Accents(text))
	text = strings.Map(func(r rune) rune {
		switch {
		case r == '\'' || r == '’' || r == '‘' || r == '`' || r == '´':
			return -1
		case unicode.IsLetter(r) || unicode.IsNumber(r) || unicode.IsMark(r):
			return r
		default:
			return ' '
		}
	}, text)
	return strings.Join(strings.Fields(text), " ")
}
