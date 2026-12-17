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

var _ = Describe("PlaylistRepository groups", func() {
	var ctx context.Context
	var repo model.PlaylistRepository
	var ids []string

	put := func(name, group string) string {
		pls := model.Playlist{Name: name, OwnerID: adminUser.ID, GroupName: group}
		Expect(repo.Put(ctx, &pls)).To(Succeed())
		ids = append(ids, pls.ID)
		return pls.ID
	}
	readAllAs := func(c context.Context, options rest.QueryOptions) ([]string, error) {
		items, err := NewPlaylistRepository(GetDBXBuilder()).(rest.Repository[model.Playlist]).ReadAll(c, options)
		var names []string
		for _, p := range items {
			names = append(names, p.Name)
		}
		return names, err
	}
	readAll := func(options rest.QueryOptions) []string {
		names, err := readAllAs(ctx, options)
		Expect(err).ToNot(HaveOccurred())
		return names
	}

	BeforeEach(func() {
		ctx = request.WithUser(log.NewContext(GinkgoT().Context()), adminUser)
		repo = NewPlaylistRepository(GetDBXBuilder())
		ids = nil
	})

	AfterEach(func() {
		_ = repo.Delete(ctx, ids...)
	})

	It("stores the group and reads it back", func() {
		id := put("grp-stored", "AI Moods")
		got, err := repo.Get(ctx, id)
		Expect(err).ToNot(HaveOccurred())
		Expect(got.GroupName).To(Equal("AI Moods"))
	})

	It("updates only the group with a partial put", func() {
		id := put("grp-partial", "Old")
		got, err := repo.Get(ctx, id)
		Expect(err).ToNot(HaveOccurred())
		got.GroupName = "New"
		got.Name = "should not be saved"
		Expect(repo.Put(ctx, got, "group_name")).To(Succeed())

		again, err := repo.Get(ctx, id)
		Expect(err).ToNot(HaveOccurred())
		Expect(again.GroupName).To(Equal("New"))
		Expect(again.Name).To(Equal("grp-partial"))
	})

	Describe("REST filter and sort", func() {
		BeforeEach(func() {
			put("grp-b", "Mixes")
			put("grp-a", "mixes")
			put("grp-c", "Radio")
			put("grp-none", "")
		})

		It("filters by group ignoring case", func() {
			Expect(readAll(rest.QueryOptions{Filters: map[string]any{"group": "MIXES"}})).To(ConsistOf("grp-a", "grp-b"))
		})

		It("filters to playlists without a group when the value is empty", func() {
			names := readAll(rest.QueryOptions{Filters: map[string]any{"group": "", "q": "grp-"}})
			Expect(names).To(ConsistOf("grp-none"))
		})

		It("sorts by group", func() {
			names := readAll(rest.QueryOptions{Sort: "group", Order: "ASC", Filters: map[string]any{"q": "grp-"}})
			Expect(names).To(HaveLen(4))
			Expect(names[0]).To(Equal("grp-none"))
			Expect(names[3]).To(Equal("grp-c"))
		})

		It("is not ambiguous for a regular user either", func() {
			userCtx := request.WithUser(log.NewContext(GinkgoT().Context()), regularUser)
			_, err := readAllAs(userCtx, rest.QueryOptions{Filters: map[string]any{"group": "Mixes"}, Sort: "group"})
			Expect(err).ToNot(HaveOccurred())
		})
	})
})
