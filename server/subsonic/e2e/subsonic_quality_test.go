package e2e

import (
	"github.com/Masterminds/squirrel"
	"github.com/navidrome/navidrome/model"
	"github.com/navidrome/navidrome/server/subsonic/responses"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Quality tier", func() {
	BeforeEach(func() {
		setupTestDB()
	})

	songTier := func(title string) string {
		songs, err := ds.MediaFile().GetAll(ctx, model.QueryOptions{Filters: squirrel.Eq{"title": title}})
		Expect(err).ToNot(HaveOccurred())
		Expect(songs).To(HaveLen(1))
		resp := doReq("getSong", "id", songs[0].ID)
		Expect(resp.Status).To(Equal(responses.StatusOK))
		return resp.Song.QualityTier
	}

	findAlbum := func(name string) model.Album {
		albums, err := ds.Album().GetAll(ctx, model.QueryOptions{Filters: squirrel.Eq{"album.name": name}})
		Expect(err).ToNot(HaveOccurred())
		Expect(albums).To(HaveLen(1))
		return albums[0]
	}

	It("reports the tier of each scanned song", func() {
		Expect(songTier("TC FLAC Standard")).To(Equal("cd"))
		Expect(songTier("TC FLAC HiRes")).To(Equal("hires"))
		Expect(songTier("TC DSD Track")).To(Equal("dsd"))
		Expect(songTier("Come Together")).To(BeEmpty())
	})

	It("gives no tier to an album containing a lossy track", func() {
		resp := doReq("getAlbum", "id", findAlbum("Transcode Formats").ID)

		Expect(resp.Status).To(Equal(responses.StatusOK))
		Expect(resp.AlbumWithSongsID3.QualityTier).To(BeEmpty())
	})

	It("returns a stored album tier", func() {
		album := findAlbum("Abbey Road")
		album.QualityTier = model.QualityHiRes
		album.QualitySampleRate = 96000
		album.QualityBitDepth = 24
		Expect(ds.Album().Put(ctx, &album)).To(Succeed())

		stored := findAlbum("Abbey Road")
		Expect(stored.QualitySampleRate).To(Equal(96000))
		Expect(stored.QualityBitDepth).To(Equal(24))

		resp := doReq("getAlbum", "id", album.ID)
		Expect(resp.AlbumWithSongsID3.QualityTier).To(Equal("hires"))
	})
})
