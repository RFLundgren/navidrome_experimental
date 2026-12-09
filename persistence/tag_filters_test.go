package persistence

import (
	"context"

	"github.com/Masterminds/squirrel"
	"github.com/navidrome/navidrome/log"
	"github.com/navidrome/navidrome/model"
	"github.com/navidrome/navidrome/model/request"
	"github.com/navidrome/navidrome/utils/slice"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Tag filters", func() {
	const tag = "mood:filtertest"
	var adminTags model.MediaFileTagRepository

	ctxFor := func(user model.User) context.Context {
		return request.WithUser(log.NewContext(GinkgoT().Context()), user)
	}

	BeforeEach(func() {
		adminTags = NewMediaFileTagRepository(GetDBXBuilder())
	})

	tagSongs := func(songs ...model.MediaFile) {
		for _, s := range songs {
			ctx := ctxFor(adminUser)
			Expect(adminTags.TagSong(ctx, s.ID, tag, model.MediaFileTagSourceAI)).To(Succeed())
			DeferCleanup(func() { Expect(adminTags.UntagSong(ctx, s.ID, tag)).To(Succeed()) })
		}
	}

	albumsFor := func(user model.User) []string {
		repo := NewAlbumRepository(GetDBXBuilder())
		albums, err := repo.GetAll(ctxFor(user), model.QueryOptions{Filters: albumUserTagFilter(ctxFor(user))("user_tag", tag)})
		Expect(err).ToNot(HaveOccurred())
		return slice.Map(albums, func(a model.Album) string { return a.ID })
	}

	songsFor := func(user model.User, filter squirrel.Sqlizer) []string {
		songs, err := NewMediaFileRepository(GetDBXBuilder()).GetAll(ctxFor(user), model.QueryOptions{Filters: filter})
		Expect(err).ToNot(HaveOccurred())
		return slice.Map(songs, func(s model.MediaFile) string { return s.ID })
	}

	Describe("albums", func() {
		// The multi disc album has four songs
		It("leaves out an album where fewer than half the songs have the tag", func() {
			tagSongs(songDisc1Track01)

			Expect(albumsFor(adminUser)).ToNot(ContainElement(albumMultiDisc.ID))
		})

		It("includes an album where half the songs have the tag", func() {
			tagSongs(songDisc1Track01, songDisc1Track02)

			Expect(albumsFor(adminUser)).To(ConsistOf(albumMultiDisc.ID))
		})

		It("counts a song once when it has the tag from two users", func() {
			tagSongs(songDisc1Track01)
			ownTags := NewMediaFileTagRepository(GetDBXBuilder())
			thirdCtx := ctxFor(thirdUser)
			Expect(ownTags.TagSong(thirdCtx, songDisc1Track01.ID, tag, model.MediaFileTagSourceAI)).To(Succeed())
			DeferCleanup(func() { Expect(ownTags.UntagSong(thirdCtx, songDisc1Track01.ID, tag)).To(Succeed()) })

			Expect(albumsFor(thirdUser)).ToNot(ContainElement(albumMultiDisc.ID))
		})

		It("shows the shared AI tags to a user who didn't write them", func() {
			tagSongs(songComeTogether)

			Expect(albumsFor(regularUser)).To(ConsistOf(albumAbbeyRoad.ID))
		})

		It("hides the shared AI tags from a user without the permission", func() {
			tagSongs(songComeTogether)
			gated := regularUser
			gated.FeaturePermissions = map[string]bool{model.FeatureAITags: false}

			Expect(albumsFor(gated)).To(BeEmpty())
		})
	})

	Describe("songs", func() {
		BeforeEach(func() {
			tagSongs(songComeTogether)
		})

		It("shows the shared AI tags to a user who didn't write them", func() {
			filter := mediaFileUserTagFilter(ctxFor(regularUser))("user_tag", tag)

			Expect(songsFor(regularUser, filter)).To(ConsistOf(songComeTogether.ID))
			Expect(songsFor(regularUser, SongTagFilter(ctxFor(regularUser), tag, model.MediaFileTagSourceAI))).
				To(ConsistOf(songComeTogether.ID))
		})

		It("hides the shared AI tags from a user without the permission", func() {
			gated := regularUser
			gated.FeaturePermissions = map[string]bool{model.FeatureAITags: false}

			Expect(songsFor(gated, mediaFileUserTagFilter(ctxFor(gated))("user_tag", tag))).To(BeEmpty())
		})

		It("keeps one user's own tags private", func() {
			adminCtx := ctxFor(adminUser)
			Expect(adminTags.TagSong(adminCtx, songDayInALife.ID, "admin-note", model.MediaFileTagSourceUser)).To(Succeed())
			DeferCleanup(func() { Expect(adminTags.UntagSong(adminCtx, songDayInALife.ID, "admin-note")).To(Succeed()) })

			Expect(songsFor(regularUser, SongTagFilter(ctxFor(regularUser), "admin-note", ""))).To(BeEmpty())
		})

		It("narrows to the requested source", func() {
			Expect(songsFor(adminUser, SongTagFilter(ctxFor(adminUser), tag, model.MediaFileTagSourceUser))).To(BeEmpty())
		})
	})
})
