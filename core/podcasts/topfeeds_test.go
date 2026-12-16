package podcasts

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// fakeApple serves the chart and lookup endpoints; chartBehaviour decides what the chart call does.
func fakeApple(t *testing.T, chartBehaviour func(call int32, w http.ResponseWriter, r *http.Request)) (chartCalls *atomic.Int32) {
	t.Helper()
	chartCalls = new(atomic.Int32)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/chart/") {
			chartBehaviour(chartCalls.Add(1), w, r)
			return
		}
		_, _ = fmt.Fprint(w, `{"results":[{"collectionId":42,"collectionName":"Show","artistName":"Host","feedUrl":"https://example.com/feed.xml"}]}`)
	}))
	t.Cleanup(srv.Close)

	oldChart, oldLookup, oldTimeout, oldAttempts := chartUrlFormat, lookupBaseUrl, directoryAttemptTimeout, directoryAttempts
	chartUrlFormat = srv.URL + "/chart/%s/%d.json"
	lookupBaseUrl = srv.URL + "/lookup"
	directoryAttemptTimeout, directoryAttempts = 200*time.Millisecond, 2
	topChartCache = &chartCache{ttl: topChartTTL, entries: map[string]chartEntry{}}
	t.Cleanup(func() {
		chartUrlFormat, lookupBaseUrl, directoryAttemptTimeout, directoryAttempts = oldChart, oldLookup, oldTimeout, oldAttempts
		topChartCache = &chartCache{ttl: topChartTTL, entries: map[string]chartEntry{}}
	})
	return chartCalls
}

func okChart(w http.ResponseWriter, _ *http.Request) {
	_, _ = fmt.Fprint(w, `{"feed":{"results":[{"id":"42"}]}}`)
}

func TestTopFeedsRetriesAHungChartRequest(t *testing.T) {
	calls := fakeApple(t, func(call int32, w http.ResponseWriter, r *http.Request) {
		if call == 1 {
			<-r.Context().Done() // first attempt hangs until the client gives up
			return
		}
		okChart(w, r)
	})

	start := time.Now()
	got, err := topFeeds(t.Context(), "be")
	if err != nil {
		t.Fatalf("expected the retry to succeed, got %v", err)
	}
	if len(got) != 1 || got[0].Title != "Show" {
		t.Fatalf("unexpected chart: %+v", got)
	}
	if calls.Load() != 2 {
		t.Errorf("expected 2 chart calls, got %d", calls.Load())
	}
	if time.Since(start) > 3*time.Second {
		t.Errorf("a hung attempt should be abandoned after the per-attempt timeout, took %v", time.Since(start))
	}
}

func TestTopFeedsServesFromCache(t *testing.T) {
	calls := fakeApple(t, func(_ int32, w http.ResponseWriter, r *http.Request) { okChart(w, r) })

	for i := 0; i < 3; i++ {
		if _, err := topFeeds(t.Context(), "BE "); err != nil {
			t.Fatal(err)
		}
	}
	if calls.Load() != 1 {
		t.Errorf("expected one upstream chart call for repeated requests, got %d", calls.Load())
	}
}

func TestTopFeedsServesStaleChartWhenAppleFails(t *testing.T) {
	var failing atomic.Bool
	fakeApple(t, func(_ int32, w http.ResponseWriter, r *http.Request) {
		if failing.Load() {
			http.Error(w, "gateway timeout", http.StatusGatewayTimeout)
			return
		}
		okChart(w, r)
	})
	if _, err := topFeeds(t.Context(), "us"); err != nil {
		t.Fatal(err)
	}

	// expire the cached entry, then make Apple fail
	topChartCache.mu.Lock()
	e := topChartCache.entries["us"]
	e.fetchedAt = time.Now().Add(-2 * topChartTTL)
	topChartCache.entries["us"] = e
	topChartCache.mu.Unlock()
	failing.Store(true)

	got, err := topFeeds(t.Context(), "us")
	if err != nil || len(got) != 1 {
		t.Fatalf("expected the stale chart, got %v / %v", got, err)
	}
}

func TestTopFeedsReportsErrorWhenNothingIsCached(t *testing.T) {
	fakeApple(t, func(_ int32, w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "gateway timeout", http.StatusGatewayTimeout)
	})
	if _, err := topFeeds(t.Context(), "us"); err == nil {
		t.Fatal("expected an error with no cached chart")
	}
}
