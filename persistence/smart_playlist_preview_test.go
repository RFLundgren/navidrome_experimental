package persistence

import (
	"context"

	"github.com/navidrome/navidrome/log"
	"github.com/navidrome/navidrome/model"
	"github.com/navidrome/navidrome/model/criteria"
	"github.com/navidrome/navidrome/model/request"
	"github.com/navidrome/navidrome/utils/slice"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("PlaylistRepository - PreviewSmartPlaylist", func() {
	var repo model.PlaylistRepository
	var ctx context.Context

	BeforeEach(func() {
		ctx = request.WithUser(log.NewContext(GinkgoT().Context()), model.User{ID: "userid", UserName: "userid", IsAdmin: true})
		repo = NewPlaylistRepository(GetDBXBuilder())
	})

	savedTrackIDs := func(rules criteria.Criteria) []string {
		pls := model.Playlist{Name: "Saved", OwnerID: "userid", Rules: &rules}
		Expect(repo.Put(ctx, &pls)).To(Succeed())
		DeferCleanup(func() { _ = repo.Delete(ctx, pls.ID) })
		loaded, err := repo.GetWithTracks(ctx, pls.ID, true, false)
		Expect(err).ToNot(HaveOccurred())
		return slice.Map(loaded.Tracks, func(t model.PlaylistTrack) string { return t.MediaFileID })
	}

	ids := func(mfs model.MediaFiles) []string {
		return slice.Map(mfs, func(mf model.MediaFile) string { return mf.ID })
	}

	It("lists the same songs, in the same order, as a saved playlist with the same rules", func() {
		rules := criteria.Criteria{Expression: criteria.All{criteria.Contains{"title": "a"}}, Sort: "title", Order: "desc"}
		want := savedTrackIDs(rules)
		Expect(want).ToNot(BeEmpty())

		count, tracks, err := repo.PreviewSmartPlaylist(ctx, rules, 100)
		Expect(err).ToNot(HaveOccurred())
		Expect(count).To(BeNumerically("==", len(want)))
		Expect(ids(tracks)).To(Equal(want))
	})

	It("applies the rules' limit to the count and caps the list at maxTracks", func() {
		all := criteria.Criteria{Expression: criteria.All{criteria.Contains{"title": "a"}}, Sort: "title"}
		allCount, _, err := repo.PreviewSmartPlaylist(ctx, all, 100)
		Expect(err).ToNot(HaveOccurred())
		Expect(allCount).To(BeNumerically(">", 2))

		limited := all
		limited.Limit = 2
		count, tracks, err := repo.PreviewSmartPlaylist(ctx, limited, 100)
		Expect(err).ToNot(HaveOccurred())
		Expect(count).To(BeNumerically("==", 2))
		Expect(tracks).To(HaveLen(2))

		count, tracks, err = repo.PreviewSmartPlaylist(ctx, all, 1)
		Expect(err).ToNot(HaveOccurred())
		Expect(count).To(Equal(allCount))
		Expect(tracks).To(HaveLen(1))
	})

	It("saves nothing", func() {
		before, err := repo.CountAll(ctx)
		Expect(err).ToNot(HaveOccurred())
		_, _, err = repo.PreviewSmartPlaylist(ctx, criteria.Criteria{Expression: criteria.All{criteria.Contains{"title": "a"}}}, 10)
		Expect(err).ToNot(HaveOccurred())
		Expect(repo.CountAll(ctx)).To(Equal(before))
	})

	It("reports a bad field as a validation error", func() {
		_, _, err := repo.PreviewSmartPlaylist(ctx, criteria.Criteria{Expression: criteria.All{criteria.Is{"nosuchfield": "x"}}}, 10)
		Expect(err).To(MatchError(model.ErrValidation))
	})

	It("reports empty rules as a validation error", func() {
		_, _, err := repo.PreviewSmartPlaylist(ctx, criteria.Criteria{}, 10)
		Expect(err).To(MatchError(model.ErrValidation))
	})
})
