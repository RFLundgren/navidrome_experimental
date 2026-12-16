package podcasts

import (
	"sync"
	"time"

	"github.com/navidrome/navidrome/log"
)

// topChartTTL is how long a country's chart is served without asking Apple again. Apple refreshes
// these charts at most a few times a day.
const topChartTTL = 6 * time.Hour

var topChartCache = &chartCache{ttl: topChartTTL, entries: map[string]chartEntry{}}

type chartEntry struct {
	results   []FeedSearchResult
	fetchedAt time.Time
}

// chartCache holds the last chart fetched for each country. A fresh entry is served directly; when
// it has expired the chart is fetched again, and if that fails the stale entry is served instead of
// an error, so a bad moment at Apple doesn't reach the UI once a chart has been loaded.
type chartCache struct {
	mu      sync.Mutex
	ttl     time.Duration
	entries map[string]chartEntry
}

func (c *chartCache) get(country string, fetch func() ([]FeedSearchResult, error)) ([]FeedSearchResult, error) {
	c.mu.Lock()
	entry, ok := c.entries[country]
	c.mu.Unlock()
	if ok && time.Since(entry.fetchedAt) < c.ttl {
		return entry.results, nil
	}

	results, err := fetch()
	if err != nil {
		if ok {
			log.Warn("Podcast chart refresh failed, serving the last one", "country", country, "age", time.Since(entry.fetchedAt).Round(time.Minute), err)
			return entry.results, nil
		}
		return nil, err
	}
	// An empty chart (unknown country) isn't worth keeping over a real one.
	if len(results) > 0 {
		c.mu.Lock()
		c.entries[country] = chartEntry{results: results, fetchedAt: time.Now()}
		c.mu.Unlock()
	}
	return results, nil
}
