package podcasts

import (
	"context"
	"testing"

	"github.com/navidrome/navidrome/db"
	"github.com/navidrome/navidrome/model"
	"github.com/navidrome/navidrome/model/request"
	"github.com/navidrome/navidrome/persistence"
	"github.com/navidrome/navidrome/persistence/persistencetest"
	"github.com/navidrome/navidrome/tests"
)

// newTestDS returns a store over a fresh, migrated database holding the users user-1 and user-2.
// Podcast channels and episodes are shared infrastructure, so tests seed them through adminCtx.
func newTestDS(t *testing.T) (model.DataStore, context.Context) {
	t.Helper()
	tests.Init(t, false)
	persistencetest.Init(t)
	ds := persistence.New(db.Db())
	adminCtx := request.WithUser(context.Background(), model.User{ID: "admin-1", UserName: "admin", IsAdmin: true})
	users := []model.User{
		{ID: "admin-1", UserName: "admin", IsAdmin: true, NewPassword: "password"},
		{ID: "user-1", UserName: "user-1", NewPassword: "password"},
		{ID: "user-2", UserName: "user-2", NewPassword: "password"},
	}
	for i := range users {
		if err := ds.User().Put(adminCtx, &users[i]); err != nil {
			t.Fatalf("seeding user %s failed: %v", users[i].ID, err)
		}
	}
	return ds, adminCtx
}

func newTestPodcasts(t *testing.T) (*podcasts, model.DataStore, context.Context) {
	t.Helper()
	ds, adminCtx := newTestDS(t)
	return New(ds, nil).(*podcasts), ds, adminCtx
}

// newTestPodcastsWithEpisode seeds the episode in a channel that user-1 is subscribed to, so user-1
// (a regular user, who only sees episodes of channels they subscribe to) can act on it.
func newTestPodcastsWithEpisode(t *testing.T, episode *model.PodcastEpisode) (*podcasts, model.DataStore, context.Context) {
	t.Helper()
	svc, ds, adminCtx := newTestPodcasts(t)
	channel := &model.PodcastChannel{ID: "channel-1", Url: "https://example.com/feed.xml", Title: "Channel"}
	if err := ds.PodcastChannel().Put(adminCtx, channel); err != nil {
		t.Fatalf("seeding channel failed: %v", err)
	}
	if err := ds.PodcastSubscription().Put(adminCtx, &model.PodcastSubscription{ID: "sub-1", ChannelID: channel.ID, UserID: "user-1"}); err != nil {
		t.Fatalf("seeding subscription failed: %v", err)
	}
	episode.ChannelID = channel.ID
	if episode.Guid == "" {
		episode.Guid = "guid-" + episode.ID
	}
	if episode.Title == "" {
		episode.Title = "Episode"
	}
	if episode.EnclosureUrl == "" {
		episode.EnclosureUrl = "https://example.com/" + episode.ID + ".mp3"
	}
	if err := ds.PodcastEpisode().Put(adminCtx, episode); err != nil {
		t.Fatalf("seeding episode failed: %v", err)
	}
	userCtx := request.WithUser(context.Background(), model.User{ID: "user-1", UserName: "user-1"})
	return svc, ds, userCtx
}

func playCount(t *testing.T, ds model.DataStore, ctx context.Context, episodeID string) int64 {
	t.Helper()
	ep, err := ds.PodcastEpisode().Get(ctx, episodeID)
	if err != nil {
		t.Fatalf("reading episode failed: %v", err)
	}
	return ep.PlayCount
}

// A position short of the completion threshold must not count as a play - the whole point of
// switching away from the old "mark listened the instant streaming starts" behavior.
func TestRecordEpisodePositionBelowThresholdDoesNotMarkListened(t *testing.T) {
	episode := &model.PodcastEpisode{ID: "ep-1", Duration: 600} // 10 minutes
	svc, ds, ctx := newTestPodcastsWithEpisode(t, episode)

	justCompleted, err := svc.RecordEpisodePosition(ctx, episode.ID, 5000) // 5s in
	if err != nil {
		t.Fatalf("RecordEpisodePosition returned error: %v", err)
	}
	if justCompleted {
		t.Fatalf("expected justCompleted=false for a position far short of the episode's duration")
	}
	if got := playCount(t, ds, ctx, episode.ID); got != 0 {
		t.Fatalf("expected PlayCount to remain 0, got %d", got)
	}
}

// A position crossing the completion threshold marks the episode listened, and reports
// justCompleted=true so the caller knows to fire any completion-triggered side effects.
func TestRecordEpisodePositionAtThresholdMarksListened(t *testing.T) {
	episode := &model.PodcastEpisode{ID: "ep-1", Duration: 600} // 10 minutes = 600,000ms
	svc, ds, ctx := newTestPodcastsWithEpisode(t, episode)

	justCompleted, err := svc.RecordEpisodePosition(ctx, episode.ID, 550000) // ~92%
	if err != nil {
		t.Fatalf("RecordEpisodePosition returned error: %v", err)
	}
	if !justCompleted {
		t.Fatalf("expected justCompleted=true once position crosses the completion threshold")
	}
	if got := playCount(t, ds, ctx, episode.ID); got != 1 {
		t.Fatalf("expected PlayCount=1, got %d", got)
	}
}

// Repeated position reports past the threshold (e.g. the client keeps sending updates as the
// episode finishes) must not keep incrementing PlayCount or keep reporting justCompleted.
func TestRecordEpisodePositionIsIdempotentOnceListened(t *testing.T) {
	episode := &model.PodcastEpisode{ID: "ep-1", Duration: 600}
	svc, ds, ctx := newTestPodcastsWithEpisode(t, episode)

	if _, err := svc.RecordEpisodePosition(ctx, episode.ID, 550000); err != nil {
		t.Fatalf("first RecordEpisodePosition returned error: %v", err)
	}
	justCompleted, err := svc.RecordEpisodePosition(ctx, episode.ID, 590000)
	if err != nil {
		t.Fatalf("second RecordEpisodePosition returned error: %v", err)
	}
	if justCompleted {
		t.Fatalf("expected justCompleted=false on a repeat report after the episode is already listened")
	}
	if got := playCount(t, ds, ctx, episode.ID); got != 1 {
		t.Fatalf("expected PlayCount to stay at 1, got %d", got)
	}
}

// An episode with no known duration (some feeds omit <itunes:duration>) can't have a completion
// ratio computed - position reports must never mark it listened.
func TestRecordEpisodePositionSkipsUnknownDuration(t *testing.T) {
	episode := &model.PodcastEpisode{ID: "ep-1", Duration: 0}
	svc, ds, ctx := newTestPodcastsWithEpisode(t, episode)

	justCompleted, err := svc.RecordEpisodePosition(ctx, episode.ID, 999999999)
	if err != nil {
		t.Fatalf("RecordEpisodePosition returned error: %v", err)
	}
	if justCompleted {
		t.Fatalf("expected justCompleted=false for an episode with unknown duration")
	}
	if got := playCount(t, ds, ctx, episode.ID); got != 0 {
		t.Fatalf("expected PlayCount to remain 0, got %d", got)
	}
}

// A non-admin subscriber subscribing to a feed that some other user already subscribes to must
// reuse the existing shared channel row, not create a second one - the whole point of the shared-
// channel model is that a feed is only ever fetched/stored once regardless of subscriber count.
func TestSubscribeReusesExistingSharedChannel(t *testing.T) {
	svc, ds, adminCtx := newTestPodcasts(t)
	existing := &model.PodcastChannel{ID: "existing-channel", Url: "https://example.com/feed.xml", Title: "Existing"}
	if err := ds.PodcastChannel().Put(adminCtx, existing); err != nil {
		t.Fatalf("seeding channel failed: %v", err)
	}

	ctx := request.WithUser(context.Background(), model.User{ID: "user-2", UserName: "user-2", IsAdmin: false})

	channel, err := svc.Subscribe(ctx, existing.Url)
	if err != nil {
		t.Fatalf("Subscribe returned error: %v", err)
	}
	if channel.ID != existing.ID {
		t.Fatalf("expected Subscribe to reuse existing channel %q, got %q", existing.ID, channel.ID)
	}
	count, err := ds.PodcastChannel().CountAll(adminCtx)
	if err != nil {
		t.Fatalf("CountAll returned error: %v", err)
	}
	if count != 1 {
		t.Fatalf("expected exactly 1 channel to exist, got %d", count)
	}

	sub, err := ds.PodcastSubscription().FindByChannelAndUser(ctx, existing.ID, "user-2")
	if err != nil {
		t.Fatalf("expected a subscription to be created for user-2: %v", err)
	}
	if sub.ChannelID != existing.ID {
		t.Fatalf("subscription points at wrong channel: %q", sub.ChannelID)
	}
}

// Subscribing twice for the same user/channel is idempotent - it must not create a second
// subscription row.
func TestSubscribeIsIdempotent(t *testing.T) {
	svc, ds, adminCtx := newTestPodcasts(t)
	existing := &model.PodcastChannel{ID: "existing-channel", Url: "https://example.com/feed.xml", Title: "Existing"}
	if err := ds.PodcastChannel().Put(adminCtx, existing); err != nil {
		t.Fatalf("seeding channel failed: %v", err)
	}

	ctx := request.WithUser(context.Background(), model.User{ID: "user-2", UserName: "user-2", IsAdmin: false})

	if _, err := svc.Subscribe(ctx, existing.Url); err != nil {
		t.Fatalf("first Subscribe returned error: %v", err)
	}
	if _, err := svc.Subscribe(ctx, existing.Url); err != nil {
		t.Fatalf("second Subscribe returned error: %v", err)
	}

	subs, err := ds.PodcastSubscription().FindByChannel(adminCtx, existing.ID)
	if err != nil {
		t.Fatalf("FindByChannel returned error: %v", err)
	}
	count := 0
	for _, s := range subs {
		if s.ChannelID == existing.ID && s.UserID == "user-2" {
			count++
		}
	}
	if count != 1 {
		t.Fatalf("expected exactly 1 subscription for user-2, got %d", count)
	}
}

// Unsubscribing the last remaining subscriber must tear down the now-orphaned shared channel.
func TestUnsubscribeLastSubscriberDeletesChannel(t *testing.T) {
	svc, ds, adminCtx := newTestPodcasts(t)
	existing := &model.PodcastChannel{ID: "existing-channel", Url: "https://example.com/feed.xml", Title: "Existing"}
	if err := ds.PodcastChannel().Put(adminCtx, existing); err != nil {
		t.Fatalf("seeding channel failed: %v", err)
	}
	sub := &model.PodcastSubscription{ID: "sub-1", ChannelID: existing.ID, UserID: "user-2"}
	if err := ds.PodcastSubscription().Put(adminCtx, sub); err != nil {
		t.Fatalf("seeding subscription failed: %v", err)
	}

	ctx := request.WithUser(context.Background(), model.User{ID: "user-2", UserName: "user-2", IsAdmin: false})

	if err := svc.Unsubscribe(ctx, existing.ID); err != nil {
		t.Fatalf("Unsubscribe returned error: %v", err)
	}
	if _, err := ds.PodcastChannel().Get(adminCtx, existing.ID); err == nil {
		t.Fatalf("expected orphaned channel to be deleted")
	}
}
