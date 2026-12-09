package persistence

import (
	"context"

	"github.com/navidrome/navidrome/log"
	"github.com/navidrome/navidrome/model"
	"github.com/navidrome/navidrome/model/request"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("sqlBookmarks", func() {
	var mr model.MediaFileRepository
	var ctx context.Context

	BeforeEach(func() {
		ctx = request.WithUser(log.NewContext(GinkgoT().Context()), model.User{ID: "userid"})
		mr = NewMediaFileRepository(GetDBXBuilder())
	})

	Describe("Bookmarks", func() {
		It("returns an empty collection if there are no bookmarks", func() {
			Expect(mr.GetBookmarks(ctx)).To(BeEmpty())
		})

		It("saves and overrides bookmarks", func() {
			By("Saving the bookmark")
			Expect(mr.AddBookmark(ctx, songAntenna.ID, "this is a comment", 123)).To(Succeed())

			bms, err := mr.GetBookmarks(ctx)
			Expect(err).ToNot(HaveOccurred())

			Expect(bms).To(HaveLen(1))
			Expect(bms[0].Item.(model.MediaFile).ID).To(Equal(songAntenna.ID))
			Expect(bms[0].Item.(model.MediaFile).Title).To(Equal(songAntenna.Title))
			Expect(bms[0].Comment).To(Equal("this is a comment"))
			Expect(bms[0].Position).To(Equal(int64(123)))
			created := bms[0].CreatedAt
			updated := bms[0].UpdatedAt
			Expect(created.IsZero()).To(BeFalse())
			Expect(updated).To(BeTemporally(">=", created))

			By("Overriding the bookmark")
			Expect(mr.AddBookmark(ctx, songAntenna.ID, "another comment", 333)).To(Succeed())

			bms, err = mr.GetBookmarks(ctx)
			Expect(err).ToNot(HaveOccurred())

			Expect(bms[0].Item.(model.MediaFile).ID).To(Equal(songAntenna.ID))
			Expect(bms[0].Comment).To(Equal("another comment"))
			Expect(bms[0].Position).To(Equal(int64(333)))
			Expect(bms[0].CreatedAt).To(Equal(created))
			Expect(bms[0].UpdatedAt).To(BeTemporally(">=", updated))

			By("Saving another bookmark")
			Expect(mr.AddBookmark(ctx, songComeTogether.ID, "one more comment", 444)).To(Succeed())
			bms, err = mr.GetBookmarks(ctx)
			Expect(err).ToNot(HaveOccurred())
			Expect(bms).To(HaveLen(2))

			By("Delete bookmark")
			Expect(mr.DeleteBookmark(ctx, songAntenna.ID)).To(Succeed())
			bms, err = mr.GetBookmarks(ctx)
			Expect(err).ToNot(HaveOccurred())
			Expect(bms).To(HaveLen(1))
			Expect(bms[0].Item.(model.MediaFile).ID).To(Equal(songComeTogether.ID))
			Expect(bms[0].Item.(model.MediaFile).Title).To(Equal(songComeTogether.Title))

			Expect(mr.DeleteBookmark(ctx, songComeTogether.ID)).To(Succeed())
			Expect(mr.GetBookmarks(ctx)).To(BeEmpty())
		})
	})

	It("reads the bookmark of a user whose id contains a quote", func() {
		quoteCtx := quoteUserCtx(ctx)
		Expect(mr.AddBookmark(quoteCtx, songAntenna.ID, "", 42)).To(Succeed())
		DeferCleanup(func() { _ = mr.DeleteBookmark(quoteCtx, songAntenna.ID) })

		song, err := mr.Get(quoteCtx, songAntenna.ID)
		Expect(err).ToNot(HaveOccurred())
		Expect(song.BookmarkPosition).To(Equal(int64(42)))
	})

	Describe("library access", func() {
		var otherLib model.Library
		var restrictedUser model.User
		var adminCtx, userCtx context.Context
		var userMr model.MediaFileRepository

		BeforeEach(func() {
			adminCtx, otherLib, restrictedUser = restrictedFixture("bmk")

			adminMr := NewMediaFileRepository(GetDBXBuilder())
			Expect(adminMr.Put(adminCtx, &model.MediaFile{
				ID: "bmk-otherlib-track", LibraryID: otherLib.ID,
				Path: "hidden/bookmarked.mp3", Title: "Hidden Bookmarked",
			})).To(Succeed())
			DeferCleanup(func() { _ = adminMr.Delete(adminCtx, "bmk-otherlib-track") })

			userCtx = request.WithUser(ctx, restrictedUser)
			userMr = NewMediaFileRepository(GetDBXBuilder())
		})

		It("does not return bookmarks for tracks outside the user's libraries", func() {
			Expect(userMr.AddBookmark(userCtx, "bmk-otherlib-track", "sneaky", 1)).To(Succeed())

			Expect(userMr.GetBookmarks(userCtx)).To(BeEmpty())
		})

		It("still returns the bookmark for an admin", func() {
			adminMr := NewMediaFileRepository(GetDBXBuilder())
			Expect(adminMr.AddBookmark(adminCtx, "bmk-otherlib-track", "mine", 1)).To(Succeed())
			DeferCleanup(func() { _ = adminMr.DeleteBookmark(adminCtx, "bmk-otherlib-track") })

			bms, err := adminMr.GetBookmarks(adminCtx)
			Expect(err).ToNot(HaveOccurred())
			Expect(bms).To(HaveLen(1))
			Expect(bms[0].Item.(model.MediaFile).ID).To(Equal("bmk-otherlib-track"))
		})

		It("keeps returning bookmarks for tracks inside the user's libraries", func() {
			Expect(userMr.AddBookmark(userCtx, songAntenna.ID, "allowed", 5)).To(Succeed())
			DeferCleanup(func() { _ = userMr.DeleteBookmark(userCtx, songAntenna.ID) })

			bms, err := userMr.GetBookmarks(userCtx)
			Expect(err).ToNot(HaveOccurred())
			Expect(bms).To(HaveLen(1))
			Expect(bms[0].Item.(model.MediaFile).ID).To(Equal(songAntenna.ID))
		})
	})
})

// Bookmarks on a podcast episode exercise the same generic bookmark table as a song, but through
// a different repository - this is the regression coverage for decoupling GetBookmarks from
// MediaFile (see model.Bookmark.Item's switch from a fixed MediaFile to `any`).
var _ = Describe("sqlBookmarks - podcast episodes", func() {
	var er model.PodcastEpisodeRepository
	var channel *model.PodcastChannel
	var episode *model.PodcastEpisode
	var userCtx context.Context

	BeforeEach(func() {
		adminCtx := request.WithUser(log.NewContext(GinkgoT().Context()), model.User{ID: "admin-id", IsAdmin: true})
		userCtx = request.WithUser(log.NewContext(GinkgoT().Context()), model.User{ID: "userid"})

		channel = &model.PodcastChannel{Url: "https://example.com/feed.xml", Title: "Test Feed"}
		Expect(NewPodcastChannelRepository(GetDBXBuilder()).Put(adminCtx, channel)).To(Succeed())

		episode = &model.PodcastEpisode{ChannelID: channel.ID, Title: "Episode 1", Guid: "guid-1"}
		Expect(NewPodcastEpisodeRepository(GetDBXBuilder()).Put(adminCtx, episode)).To(Succeed())

		sub := &model.PodcastSubscription{ChannelID: channel.ID, UserID: "userid"}
		Expect(NewPodcastSubscriptionRepository(GetDBXBuilder()).Put(userCtx, sub)).To(Succeed())

		er = NewPodcastEpisodeRepository(GetDBXBuilder())
	})

	AfterEach(func() {
		adminCtx := request.WithUser(log.NewContext(GinkgoT().Context()), model.User{ID: "admin-id", IsAdmin: true})
		_ = NewPodcastChannelRepository(GetDBXBuilder()).Delete(adminCtx, channel.ID)
	})

	It("returns an empty collection if there are no bookmarks", func() {
		Expect(er.GetBookmarks(userCtx)).To(BeEmpty())
	})

	It("saves, lists, and deletes a podcast episode bookmark, typed as a PodcastEpisode", func() {
		Expect(er.AddBookmark(userCtx, episode.ID, "resume here", 45000)).To(Succeed())

		bms, err := er.GetBookmarks(userCtx)
		Expect(err).ToNot(HaveOccurred())
		Expect(bms).To(HaveLen(1))
		ep := bms[0].Item.(model.PodcastEpisode)
		Expect(ep.ID).To(Equal(episode.ID))
		Expect(ep.Title).To(Equal(episode.Title))
		Expect(bms[0].Comment).To(Equal("resume here"))
		Expect(bms[0].Position).To(Equal(int64(45000)))

		Expect(er.DeleteBookmark(userCtx, episode.ID)).To(Succeed())
		Expect(er.GetBookmarks(userCtx)).To(BeEmpty())
	})
})
