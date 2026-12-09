package persistence

import (
	"context"

	"github.com/navidrome/navidrome/log"
	"github.com/navidrome/navidrome/model"
	"github.com/navidrome/navidrome/model/request"
	"github.com/navidrome/navidrome/utils/slice"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("FolderTreeFilter", func() {
	var mediaFiles model.MediaFileRepository
	var ctx context.Context
	var top, artist, album, sibling *model.Folder

	BeforeEach(func() {
		ctx = request.WithUser(log.NewContext(GinkgoT().Context()), adminUser)
		conn := GetDBXBuilder()
		folders := newFolderRepository(conn)
		mediaFiles = NewMediaFileRepository(conn)
		lib, err := NewLibraryRepository(conn).Get(ctx, 1)
		Expect(err).ToNot(HaveOccurred())

		top = model.NewFolder(*lib, "TreeTop")
		artist = model.NewFolder(*lib, "TreeTop/Artist")
		album = model.NewFolder(*lib, "TreeTop/Artist/Album")
		sibling = model.NewFolder(*lib, "TreeTop/Sibling")
		for _, f := range []*model.Folder{top, artist, album, sibling} {
			Expect(folders.Put(ctx, f)).To(Succeed())
		}
		for id, folder := range map[string]*model.Folder{"tree-artist": artist, "tree-album": album, "tree-sibling": sibling} {
			Expect(mediaFiles.Put(ctx, &model.MediaFile{ID: id, LibraryID: 1, FolderID: folder.ID, Path: id + ".mp3"})).To(Succeed())
		}
		DeferCleanup(func() {
			_, _ = conn.NewQuery("DELETE FROM media_file WHERE id LIKE 'tree-%'").Execute()
			_, _ = conn.NewQuery("DELETE FROM folder WHERE name = 'TreeTop' OR path LIKE 'TreeTop%'").Execute()
		})
	})

	songsIn := func(folder *model.Folder) []string {
		GinkgoHelper()
		songs, err := mediaFiles.GetAll(ctx, model.QueryOptions{Filters: FolderTreeFilter(folder.ID)})
		Expect(err).ToNot(HaveOccurred())
		return slice.Map(songs, func(mf model.MediaFile) string { return mf.ID })
	}

	It("includes every level below a top-level folder", func() {
		Expect(songsIn(top)).To(ConsistOf("tree-artist", "tree-album", "tree-sibling"))
	})

	It("does not include neighbouring folders", func() {
		Expect(songsIn(artist)).To(ConsistOf("tree-artist", "tree-album"))
		Expect(songsIn(album)).To(ConsistOf("tree-album"))
	})
})
