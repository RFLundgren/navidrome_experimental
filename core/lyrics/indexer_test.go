package lyrics_test

import (
	"context"
	"os"
	"path/filepath"
	"time"

	"github.com/navidrome/navidrome/conf"
	"github.com/navidrome/navidrome/core/lyrics"
	"github.com/navidrome/navidrome/db"
	"github.com/navidrome/navidrome/model"
	"github.com/navidrome/navidrome/persistence"
	"github.com/navidrome/navidrome/persistence/persistencetest"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Indexer", func() {
	var ctx context.Context
	var ds model.DataStore
	var indexer *lyrics.Indexer
	var folder *model.Folder
	var dir string

	put := func(id, lyricsJSON string) {
		GinkgoHelper()
		Expect(ds.MediaFile().Put(ctx, &model.MediaFile{ID: id, LibraryID: model.DefaultLibraryID, FolderID: folder.ID,
			Path: id + ".mp3", Title: id, Lyrics: lyricsJSON})).To(Succeed())
	}
	putFolder := func(files ...string) {
		GinkgoHelper()
		folder.LyricsFiles = append([]string{}, files...)
		folder.UpdatedAt = time.Now() // as a scan does when anything in the folder changed
		Expect(ds.Folder().Put(ctx, folder)).To(Succeed())
	}
	find := func(query string) []string {
		GinkgoHelper()
		matches, err := ds.LyricsIndex().Search(ctx, query)
		Expect(err).ToNot(HaveOccurred())
		var ids []string
		for _, m := range matches {
			ids = append(ids, m.MediaFile.ID)
		}
		return ids
	}

	BeforeEach(func() {
		ctx = GinkgoT().Context()
		ds = persistence.New(db.Db())
		conf.Update(func(c *conf.Options) { c.LyricsPriority = ".lrc,embedded,some-plugin" })
		dir = GinkgoT().TempDir()
		persistencetest.SetLibraries(ctx, ds, dir)
		lib, err := ds.Library().Get(ctx, model.DefaultLibraryID)
		Expect(err).ToNot(HaveOccurred())
		folder = model.NewFolder(*lib, ".")
		putFolder("sidecar.lrc")
		Expect(os.WriteFile(filepath.Join(dir, "sidecar.lrc"), []byte("[00:12.00]A river beside the mill"), 0600)).To(Succeed())
		put("sidecar", "[]")
		put("embedded", `[{"lang":"xxx","line":[{"value":"Lanterns over a harbour"}],"synced":false}]`)
		put("silent", "[]")
		indexer = lyrics.NewIndexer(ds)
		Expect(indexer.Update(ctx)).To(Succeed())
	})

	It("indexes embedded lyrics and lyrics files", func() {
		Expect(find("lanterns over a harbour")).To(Equal([]string{"embedded"}))
		matches, err := ds.LyricsIndex().Search(ctx, "river beside the mill")
		Expect(err).ToNot(HaveOccurred())
		Expect(matches).To(HaveLen(1))
		Expect(matches[0].MediaFile.ID).To(Equal("sidecar"))
		Expect(matches[0].Line).To(Equal(model.LyricsIndexLine{Start: new(int64(12000)), Value: "A river beside the mill"}))
	})

	It("leaves nothing to do after an update, also for songs without lyrics", func() {
		tasks, err := ds.LyricsIndex().GetOutdated(ctx, ".lrc,embedded")
		Expect(err).ToNot(HaveOccurred())
		Expect(tasks).To(BeEmpty())
	})

	It("picks up changed embedded lyrics", func() {
		put("embedded", `[{"lang":"xxx","line":[{"value":"Completely new words"}],"synced":false}]`)
		Expect(indexer.Update(ctx)).To(Succeed())
		Expect(find("lanterns over a harbour")).To(BeEmpty())
		Expect(find("completely new")).To(Equal([]string{"embedded"}))
	})

	It("picks up a lyrics file added next to a song", func() {
		Expect(os.WriteFile(filepath.Join(dir, "silent.lrc"), []byte("[00:01.00]No longer silent"), 0600)).To(Succeed())
		putFolder("sidecar.lrc", "silent.lrc")
		Expect(indexer.Update(ctx)).To(Succeed())
		Expect(find("no longer silent")).To(Equal([]string{"silent"}))
	})

	It("indexes everything again when the order of the sources changes", func() {
		conf.Update(func(c *conf.Options) { c.LyricsPriority = "embedded" })
		Expect(indexer.Update(ctx)).To(Succeed())
		Expect(find("river beside the mill")).To(BeEmpty())
	})

	It("forgets a deleted song", func() {
		Expect(ds.MediaFile().Delete(ctx, "embedded")).To(Succeed())
		Expect(find("lanterns over a harbour")).To(BeEmpty())
	})
})
