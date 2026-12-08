package persistence

import (
	"github.com/navidrome/navidrome/log"
	"github.com/navidrome/navidrome/model"
	"github.com/navidrome/navidrome/model/request"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// Podcast episodes share playlists with songs but belong to no library, so the library check that
// guards songs must leave them alone.
var _ = Describe("Playlist podcast episodes for a user limited to some libraries", func() {
	It("keeps and counts episodes while dropping songs from other libraries", func() {
		adminCtx, otherLib, user := restrictedFixture("plsep")
		adminSongs := NewMediaFileRepository(adminCtx, GetDBXBuilder())
		Expect(adminSongs.Put(&model.MediaFile{ID: "plsep-hidden", LibraryID: otherLib.ID, Path: "hidden.mp3", Title: "Hidden"})).To(Succeed())
		DeferCleanup(func() { _ = adminSongs.Delete("plsep-hidden") })

		ctx := request.WithUser(log.NewContext(GinkgoT().Context()), user)
		repo := NewPlaylistRepository(ctx, GetDBXBuilder())
		pls := model.Playlist{Name: "Mixed", OwnerID: user.ID, OwnerName: user.UserName}
		Expect(repo.Put(&pls)).To(Succeed())
		DeferCleanup(func() { _ = repo.Delete(pls.ID) })

		tracks := repo.Tracks(pls.ID, false)
		added, err := tracks.AddItems([]model.PlaylistTrackRef{
			{ID: songAntenna.ID, ItemType: model.PlaylistTrackSong},
			{ID: "plsep-hidden", ItemType: model.PlaylistTrackSong},
			{ID: "plsep-episode", ItemType: model.PlaylistTrackPodcastEpisode},
		})
		Expect(err).ToNot(HaveOccurred())
		Expect(added).To(Equal(2))
		Expect(tracks.Count()).To(Equal(int64(2)))
	})
})
