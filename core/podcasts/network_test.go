package podcasts

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/navidrome/navidrome/conf"
	"github.com/navidrome/navidrome/model"
	"github.com/navidrome/navidrome/utils/netguard"
)

// Feed and enclosure URLs are untrusted: neither may reach the server's own network.
func TestFeedAndEpisodeFetchRefusePrivateAddresses(t *testing.T) {
	requests := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		requests++
		_, _ = w.Write([]byte(`<rss version="2.0"><channel><title>Internal</title></channel></rss>`))
	}))
	defer srv.Close()
	ctx := context.Background()

	if _, err := fetchFeed(ctx, srv.URL); !errors.Is(err, netguard.ErrPrivateAddress) {
		t.Errorf("fetchFeed: expected ErrPrivateAddress, got %v", err)
	}
	relPath, _, _, err := fetchEpisodeToDisk(ctx, model.PodcastEpisode{ID: "ep-1", ChannelID: "ch-1", EnclosureUrl: srv.URL})
	if !errors.Is(err, netguard.ErrPrivateAddress) {
		t.Errorf("fetchEpisodeToDisk: expected ErrPrivateAddress, got %v", err)
	}
	if relPath != "" {
		t.Errorf("expected nothing to be saved, got %q", relPath)
	}
	if requests != 0 {
		t.Errorf("expected no requests to reach the server, got %d", requests)
	}
}

func TestFeedFetchAllowsPrivateAddressesWhenConfigured(t *testing.T) {
	old := conf.Server()
	t.Cleanup(func() { conf.Update(func(o *conf.Options) { *o = old }) })
	conf.Update(func(o *conf.Options) { o.Podcasts.AllowPrivateNetworks = true })
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`<rss version="2.0"><channel><title>Home feed</title></channel></rss>`))
	}))
	defer srv.Close()

	feed, err := fetchFeed(context.Background(), srv.URL)
	if err != nil {
		t.Fatalf("fetchFeed returned error: %v", err)
	}
	if feed.Title != "Home feed" {
		t.Errorf("expected title %q, got %q", "Home feed", feed.Title)
	}
}
