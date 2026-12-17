package playlists_test

import (
	"context"
	"strings"
	"time"

	"github.com/deluan/rest"
	"github.com/navidrome/navidrome/core/artwork"
	"github.com/navidrome/navidrome/core/playlists"
	"github.com/navidrome/navidrome/db"
	"github.com/navidrome/navidrome/model"
	"github.com/navidrome/navidrome/model/request"
	"github.com/navidrome/navidrome/persistence"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Playlist groups", func() {
	var ds model.DataStore
	var ps playlists.Playlists
	var ctx context.Context
	var repo rest.Persistable[model.Playlist]

	asUser := func(id string, admin bool) context.Context {
		return request.WithUser(ctx, model.User{ID: id, IsAdmin: admin})
	}
	stored := func(id string) *model.Playlist { return storedPlaylist(ctx, ds, id) }

	BeforeEach(func() {
		ctx = GinkgoT().Context()
		ds = persistence.New(db.Db())
		putUsers(ctx, ds, "user-1", "other-user")
		putPlaylists(ctx, ds,
			&model.Playlist{ID: "pls-1", Name: "One", OwnerID: "user-1", Public: true},
			&model.Playlist{ID: "pls-2", Name: "Two", OwnerID: "user-1"},
			&model.Playlist{ID: "pls-3", Name: "Three", OwnerID: "other-user", Public: true},
		)
		ps = playlists.NewPlaylists(ds, artwork.NewUploader(ds))
		repo = ps.Repository().(rest.Persistable[model.Playlist])
	})

	Describe("SetGroup", func() {
		It("puts the playlist in a group and takes it out again", func() {
			Expect(ps.SetGroup(asUser("user-1", false), "pls-1", "AI Moods")).To(Succeed())
			Expect(stored("pls-1").GroupName).To(Equal("AI Moods"))

			Expect(ps.SetGroup(asUser("user-1", false), "pls-1", "")).To(Succeed())
			Expect(stored("pls-1").GroupName).To(BeEmpty())
		})

		It("trims and collapses whitespace", func() {
			Expect(ps.SetGroup(asUser("user-1", false), "pls-1", "  AI    Moods ")).To(Succeed())
			Expect(stored("pls-1").GroupName).To(Equal("AI Moods"))
		})

		It("reuses the existing spelling of a group with the same name in another case", func() {
			Expect(ps.SetGroup(asUser("user-1", false), "pls-1", "AI Moods")).To(Succeed())
			Expect(ps.SetGroup(asUser("user-1", false), "pls-2", "ai moods")).To(Succeed())
			Expect(stored("pls-2").GroupName).To(Equal("AI Moods"))
		})

		It("keeps groups separate per owner", func() {
			Expect(ps.SetGroup(asUser("user-1", false), "pls-1", "Mixes")).To(Succeed())
			Expect(ps.SetGroup(asUser("other-user", false), "pls-3", "mixes")).To(Succeed())
			Expect(stored("pls-3").GroupName).To(Equal("mixes"))
		})

		It("does not change updatedAt, so cover art URLs stay stable", func() {
			before := stored("pls-1").UpdatedAt
			time.Sleep(10 * time.Millisecond)
			Expect(ps.SetGroup(asUser("user-1", false), "pls-1", "Radio")).To(Succeed())
			Expect(stored("pls-1").UpdatedAt).To(BeTemporally("==", before))
		})

		It("lets an admin group another user's playlist under the owner's groups", func() {
			Expect(ps.SetGroup(asUser("user-1", false), "pls-1", "Mixes")).To(Succeed())
			Expect(ps.SetGroup(asUser("admin-1", true), "pls-2", "mixes")).To(Succeed())
			Expect(stored("pls-2").GroupName).To(Equal("Mixes"))
		})

		It("denies a user who does not own the playlist", func() {
			err := ps.SetGroup(asUser("other-user", false), "pls-1", "Mine now")
			Expect(err).To(MatchError(model.ErrNotAuthorized))
			Expect(stored("pls-1").GroupName).To(BeEmpty())
		})

		It("rejects a name with a slash or that is too long", func() {
			Expect(ps.SetGroup(asUser("user-1", false), "pls-1", "AI/Moods")).To(MatchError(model.ErrPlaylistGroupInvalidChar))
			tooLong := strings.Repeat("x", model.MaxPlaylistGroupLength+1)
			Expect(ps.SetGroup(asUser("user-1", false), "pls-1", tooLong)).To(MatchError(model.ErrPlaylistGroupTooLong))
			Expect(stored("pls-1").GroupName).To(BeEmpty())
		})
	})

	Describe("REST", func() {
		It("saves a new playlist into the group it was created with", func() {
			pls := &model.Playlist{Name: "From radio", GroupName: " Radio "}
			id, err := repo.Save(asUser("user-1", false), pls)
			Expect(err).ToNot(HaveOccurred())
			Expect(stored(id).GroupName).To(Equal("Radio"))
		})

		It("rejects a bad group on create with a validation error", func() {
			_, err := repo.Save(asUser("user-1", false), &model.Playlist{Name: "x", GroupName: "a/b"})
			var vErr *rest.ValidationError
			Expect(err).To(BeAssignableToTypeOf(vErr))
		})

		It("moves a playlist when only the group is sent, without touching updatedAt", func() {
			before := stored("pls-1").UpdatedAt
			time.Sleep(10 * time.Millisecond)
			Expect(repo.Update(asUser("user-1", false), "pls-1", model.Playlist{GroupName: "Queues"}, "group")).To(Succeed())
			got := stored("pls-1")
			Expect(got.GroupName).To(Equal("Queues"))
			Expect(got.Name).To(Equal("One"))
			Expect(got.UpdatedAt).To(BeTemporally("==", before))
		})

		It("clears the group when it is sent empty", func() {
			Expect(ps.SetGroup(asUser("user-1", false), "pls-1", "Queues")).To(Succeed())
			Expect(repo.Update(asUser("user-1", false), "pls-1", model.Playlist{}, "group")).To(Succeed())
			Expect(stored("pls-1").GroupName).To(BeEmpty())
		})

		It("leaves the group alone when it is not sent", func() {
			Expect(ps.SetGroup(asUser("user-1", false), "pls-1", "Queues")).To(Succeed())
			Expect(repo.Update(asUser("user-1", false), "pls-1", model.Playlist{Name: "Renamed"}, "name")).To(Succeed())
			got := stored("pls-1")
			Expect(got.Name).To(Equal("Renamed"))
			Expect(got.GroupName).To(Equal("Queues"))
		})

		It("changes the name and the group together", func() {
			Expect(repo.Update(asUser("user-1", false), "pls-1", model.Playlist{Name: "Both", GroupName: "Genres"}, "name", "group")).To(Succeed())
			got := stored("pls-1")
			Expect(got.Name).To(Equal("Both"))
			Expect(got.GroupName).To(Equal("Genres"))
		})

		It("denies a non-owner", func() {
			err := repo.Update(asUser("other-user", false), "pls-1", model.Playlist{GroupName: "Mine"}, "group")
			Expect(err).To(Equal(rest.ErrPermissionDenied))
		})
	})
})
