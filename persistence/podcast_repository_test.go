package persistence

import (
	"context"

	"github.com/deluan/rest"
	"github.com/navidrome/navidrome/log"
	"github.com/navidrome/navidrome/model"
	"github.com/navidrome/navidrome/model/request"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// Regression tests for "ambiguous column name" errors: podcast channel/episode queries are joined
// with podcast_subscription (and annotation/bookmark), which share column names such as id,
// channel_id, created_at and updated_at, so every filter and sort must name its table.
var _ = Describe("Podcast repositories (joined queries)", func() {
	var adminCtx, userCtx context.Context
	var channelID, otherChannelID, episodeID string

	BeforeEach(func() {
		adminCtx = request.WithUser(log.NewContext(GinkgoT().Context()), adminUser)
		userCtx = request.WithUser(log.NewContext(GinkgoT().Context()), regularUser)
		channels := NewPodcastChannelRepository(GetDBXBuilder())
		episodes := NewPodcastEpisodeRepository(GetDBXBuilder())
		subs := NewPodcastSubscriptionRepository(GetDBXBuilder())

		ch := model.PodcastChannel{Url: "http://example.com/feed-a", Title: "Feed A"}
		Expect(channels.Put(adminCtx, &ch)).To(Succeed())
		channelID = ch.ID
		other := model.PodcastChannel{Url: "http://example.com/feed-b", Title: "Feed B"}
		Expect(channels.Put(adminCtx, &other)).To(Succeed())
		otherChannelID = other.ID

		ep := model.PodcastEpisode{ChannelID: channelID, Guid: "guid-a", Title: "Episode A", EnclosureUrl: "http://example.com/a.mp3"}
		Expect(episodes.Put(adminCtx, &ep)).To(Succeed())
		episodeID = ep.ID
		otherEp := model.PodcastEpisode{ChannelID: otherChannelID, Guid: "guid-b", Title: "Episode B", EnclosureUrl: "http://example.com/b.mp3"}
		Expect(episodes.Put(adminCtx, &otherEp)).To(Succeed())

		// regularUser is subscribed to channel A only
		Expect(subs.Put(adminCtx, &model.PodcastSubscription{ChannelID: channelID, UserID: regularUser.ID})).To(Succeed())
	})

	AfterEach(func() {
		channels := NewPodcastChannelRepository(GetDBXBuilder())
		_ = channels.Delete(adminCtx, channelID)
		_ = channels.Delete(adminCtx, otherChannelID)
	})

	episodeRepo := func() rest.Repository[model.PodcastEpisode] {
		return NewPodcastEpisodeRepository(GetDBXBuilder()).(rest.Repository[model.PodcastEpisode])
	}
	channelRepo := func() rest.Repository[model.PodcastChannel] {
		return NewPodcastChannelRepository(GetDBXBuilder()).(rest.Repository[model.PodcastChannel])
	}

	for _, who := range []string{"an admin", "a regular user"} {
		Context("as "+who, func() {
			var ctx context.Context
			BeforeEach(func() {
				ctx = adminCtx
				if who == "a regular user" {
					ctx = userCtx
				}
			})

			It("filters episodes by channel_id", func() {
				res, err := episodeRepo().ReadAll(ctx, rest.QueryOptions{Filters: map[string]any{"channel_id": channelID}})
				Expect(err).ToNot(HaveOccurred())
				Expect(res).To(HaveLen(1))
				Expect(res[0].ID).To(Equal(episodeID))
			})

			It("filters episodes by id", func() {
				res, err := episodeRepo().ReadAll(ctx, rest.QueryOptions{Filters: map[string]any{"id": episodeID}})
				Expect(err).ToNot(HaveOccurred())
				Expect(res).To(HaveLen(1))
			})

			It("filters channels by id", func() {
				res, err := channelRepo().ReadAll(ctx, rest.QueryOptions{Filters: map[string]any{"id": channelID}})
				Expect(err).ToNot(HaveOccurred())
				Expect(res).To(HaveLen(1))
				Expect(res[0].ID).To(Equal(channelID))
			})

			It("filters channels by status", func() {
				_, err := channelRepo().ReadAll(ctx, rest.QueryOptions{Filters: map[string]any{"status": "completed"}})
				Expect(err).ToNot(HaveOccurred())
			})

			It("returns a channel with its episodes", func() {
				res, err := NewPodcastChannelRepository(GetDBXBuilder()).GetWithEpisodes(ctx, channelID)
				Expect(err).ToNot(HaveOccurred())
				Expect(res.Episodes).To(HaveLen(1))
			})

			It("sorts channels by every sortable column", func() {
				for _, sort := range []string{"id", "title", "created_at", "updated_at"} {
					_, err := channelRepo().ReadAll(ctx, rest.QueryOptions{Sort: sort, Order: "asc"})
					Expect(err).ToNot(HaveOccurred(), sort)
				}
			})
		})
	}

	It("keeps a regular user scoped to their own subscriptions", func() {
		res, err := channelRepo().ReadAll(userCtx, rest.QueryOptions{})
		Expect(err).ToNot(HaveOccurred())
		ids := []string{}
		for _, c := range res {
			ids = append(ids, c.ID)
		}
		Expect(ids).To(ContainElement(channelID))
		Expect(ids).ToNot(ContainElement(otherChannelID))

		eps, err := episodeRepo().ReadAll(userCtx, rest.QueryOptions{Filters: map[string]any{"channel_id": otherChannelID}})
		Expect(err).ToNot(HaveOccurred())
		Expect(eps).To(BeEmpty())
	})
})
