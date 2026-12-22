package lyrics

import (
	"context"
	"slices"
	"strings"
	"time"

	. "github.com/Masterminds/squirrel"
	"github.com/navidrome/navidrome/log"
	"github.com/navidrome/navidrome/model"
	"github.com/navidrome/navidrome/utils/slice"
)

const (
	// indexCheckInterval is how often the indexer looks whether a scan has finished.
	indexCheckInterval = 30 * time.Second
	indexBatchSize     = 200
)

// Indexer keeps the lyrics search index in step with the library: at startup and after each scan it
// reads the lyrics of new and changed songs. Only embedded lyrics and lyrics files are indexed, not
// plugins, which may ask an online service for every song.
type Indexer struct {
	ds      model.DataStore
	service *lyricsService
	paused  func() bool
}

func NewIndexer(ds model.DataStore) *Indexer {
	return &Indexer{
		ds:      ds,
		service: &lyricsService{ds: ds},
		paused:  func() bool { return false },
	}
}

// PauseWhile stops the indexer from working while paused returns true.
func (i *Indexer) PauseWhile(paused func() bool) {
	i.paused = paused
}

// Run blocks until ctx is cancelled.
func (i *Indexer) Run(ctx context.Context) error {
	ticker := time.NewTicker(indexCheckInterval)
	defer ticker.Stop()
	first := true
	var indexed time.Time
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
		}
		if i.paused() {
			continue
		}
		scanned, err := i.lastScan(ctx)
		if err != nil {
			log.Error(ctx, "Error checking for songs with new lyrics", err)
			continue
		}
		if !first && scanned.Equal(indexed) {
			continue
		}
		if err := i.Update(ctx); err != nil {
			if ctx.Err() == nil {
				log.Error(ctx, "Error updating the lyrics search index", err)
			}
			continue
		}
		first = false
		indexed = scanned
	}
}

func (i *Indexer) lastScan(ctx context.Context) (time.Time, error) {
	libraries, err := i.ds.Library().GetAll(ctx)
	if err != nil {
		return time.Time{}, err
	}
	var last time.Time
	for _, library := range libraries {
		if library.LastScanAt.After(last) {
			last = library.LastScanAt
		}
	}
	return last, nil
}

// Update indexes every song whose lyrics changed since they were last indexed.
func (i *Indexer) Update(ctx context.Context) error {
	patterns := localPatterns()
	tasks, err := i.ds.LyricsIndex().GetOutdated(ctx, strings.Join(patterns, ","))
	if err != nil {
		return err
	}
	if len(tasks) == 0 {
		return nil
	}
	start := time.Now()
	log.Info(ctx, "Updating the lyrics search index", "songs", len(tasks))
	withLyrics := 0
	for batch := range slices.Chunk(tasks, indexBatchSize) {
		if err := i.waitWhilePaused(ctx); err != nil {
			return err
		}
		entries, err := i.readBatch(ctx, patterns, batch)
		if err != nil {
			return err
		}
		err = i.ds.WithTxRetry(ctx, func(ctx context.Context, tx model.DataStore) error {
			return tx.LyricsIndex().Put(ctx, entries...)
		}, "lyrics index")
		if err != nil {
			return err
		}
		for _, entry := range entries {
			if len(entry.Lines) > 0 {
				withLyrics++
			}
		}
	}
	log.Info(ctx, "Lyrics search index updated", "songs", len(tasks), "withLyrics", withLyrics, "elapsed", time.Since(start))
	return nil
}

func (i *Indexer) waitWhilePaused(ctx context.Context) error {
	for i.paused() {
		select {
		case <-ctx.Done():
		case <-time.After(time.Second):
		}
		if ctx.Err() != nil {
			break
		}
	}
	return ctx.Err()
}

func (i *Indexer) readBatch(ctx context.Context, patterns []string, tasks []model.LyricsIndexTask) ([]model.LyricsIndexEntry, error) {
	ids := slice.Map(tasks, func(t model.LyricsIndexTask) string { return t.MediaFileID })
	songs, err := i.ds.MediaFile().GetAll(ctx, model.QueryOptions{Filters: Eq{"media_file.id": ids}})
	if err != nil {
		return nil, err
	}
	byID := make(map[string]*model.MediaFile, len(songs))
	for n := range songs {
		byID[songs[n].ID] = &songs[n]
	}
	folders := map[string][]string{}
	entries := make([]model.LyricsIndexEntry, 0, len(tasks))
	for _, task := range tasks {
		song, ok := byID[task.MediaFileID]
		if !ok {
			continue // deleted in the meantime
		}
		list, err := i.service.getLyricsForCandidates(ctx, patterns, []*model.MediaFile{song}, folders)
		if err != nil {
			return nil, err
		}
		// A song without lyrics gets an entry too, so it isn't read again until it changes.
		entries = append(entries, model.LyricsIndexEntry{LyricsIndexTask: task, Lines: model.LyricsIndexLines(list)})
	}
	return entries, ctx.Err()
}

// localPatterns is priorityPatterns without the plugins.
func localPatterns() []string {
	return slices.DeleteFunc(priorityPatterns(), func(p string) bool {
		return !isFileSuffix(p) && !strings.EqualFold(p, "embedded")
	})
}
