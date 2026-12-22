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

var _ = Describe("LyricsIndexRepository", func() {
	var ctx context.Context
	var repo model.LyricsIndexRepository

	index := func(id string, lines ...string) {
		GinkgoHelper()
		Expect(repo.Put(ctx, model.LyricsIndexEntry{
			LyricsIndexTask: model.LyricsIndexTask{MediaFileID: id, Stamp: "x"},
			Lines:           slice.Map(lines, func(l string) model.LyricsIndexLine { return model.LyricsIndexLine{Value: l} }),
		})).To(Succeed())
	}
	search := func(query string, options ...model.QueryOptions) []string {
		GinkgoHelper()
		matches, err := repo.Search(ctx, query, options...)
		Expect(err).ToNot(HaveOccurred())
		return slice.Map(matches, func(m model.LyricsMatch) string { return m.MediaFile.ID + ": " + m.Line.Value })
	}

	BeforeEach(func() {
		ctx = request.WithUser(log.NewContext(GinkgoT().Context()), adminUser)
		repo = NewLyricsIndexRepository(GetDBXBuilder())
		DeferCleanup(func() {
			_, err := GetDBXBuilder().NewQuery("delete from media_file_lyrics").Execute()
			Expect(err).ToNot(HaveOccurred())
		})
		index("1001", "I read the news today, oh boy", "About a lucky man who made the grade")
		index("1002", "He got feet down below his knee", "Come together, right now", "Over me")
		index("1003", "Radioactivity", "Is in the air for you and me")
		index("3001", "僕はここにいる", "空を見上げて")
	})

	It("finds a song by part of a line, ignoring case and punctuation", func() {
		Expect(search("THE NEWS TODAY oh")).To(Equal([]string{"1001: I read the news today, oh boy"}))
	})

	It("matches the word being typed by its beginning", func() {
		Expect(search("made the gra")).To(Equal([]string{"1001: About a lucky man who made the grade"}))
	})

	It("finds words that run over two lines", func() {
		Expect(search("right now over me")).To(Equal([]string{"1002: Come together, right now"}))
	})

	It("tolerates a wrong word, but not a mostly wrong line", func() {
		Expect(search("I heard the news today")).To(Equal([]string{"1001: I read the news today, oh boy"}))
		Expect(search("the elephants walked slowly")).To(BeEmpty())
	})

	It("puts the exact line before songs that only have the words", func() {
		index("1004", "now come right in", "we work together")
		index("3002", "together right now we come")
		Expect(search("come together right now")).To(Equal([]string{
			"1002: Come together, right now",
			"3002: together right now we come",
			"1004: now come right in",
		}))
	})

	It("finds text in scripts without spaces between words", func() {
		Expect(search("見上げ")).To(Equal([]string{"3001: 空を見上げて"}))
	})

	It("returns nothing for a query without words, and treats search operators as words", func() {
		Expect(search("")).To(BeEmpty())
		Expect(search(`"*(`)).To(BeEmpty())
		Expect(search(`news AND NOT "today" NEAR(`)).ToNot(ContainElement(ContainSubstring("1002")))
	})

	It("pages through the results", func() {
		index("1004", "over me again")
		all := search("over me")
		Expect(all).To(HaveLen(2))
		Expect(search("over me", model.QueryOptions{Max: 1})).To(Equal(all[:1]))
		Expect(search("over me", model.QueryOptions{Max: 1, Offset: 1})).To(Equal(all[1:]))
		Expect(search("over me", model.QueryOptions{Max: 1, Offset: 5})).To(BeEmpty())
	})

	It("replaces a song's lyrics", func() {
		index("1001", "Something else entirely")
		Expect(search("news today")).To(BeEmpty())
		Expect(search("something else")).To(HaveLen(1))
		index("1001")
		Expect(search("something else")).To(BeEmpty())
	})

	It("ignores songs that no longer exist", func() {
		index("no-such-song", "ghost words here")
		Expect(search("ghost words")).To(BeEmpty())
	})

	It("filters by library and by what the user may see", func() {
		Expect(search("news today", model.QueryOptions{Filters: squirrel.Eq{"media_file.library_id": []int{99}}})).To(BeEmpty())

		_, lib, user := restrictedFixture("lyrics-index")
		mfr := NewMediaFileRepository(GetDBXBuilder())
		hidden := mf(model.MediaFile{ID: "lyrics-hidden", Title: "Hidden", Path: "hidden.mp3"})
		hidden.LibraryID = lib.ID
		Expect(mfr.Put(ctx, &hidden)).To(Succeed())
		DeferCleanup(func() { _ = mfr.Delete(ctx, hidden.ID) })
		index(hidden.ID, "news from the hidden library")

		Expect(search("news from the hidden library")).To(ContainElement(HavePrefix(hidden.ID)))
		matches, err := repo.Search(request.WithUser(ctx, user), "news from the hidden library")
		Expect(err).ToNot(HaveOccurred())
		for _, m := range matches {
			Expect(m.MediaFile.ID).ToNot(Equal(hidden.ID))
		}
	})

	Describe("GetOutdated", func() {
		outdated := func(settings string) map[string]string {
			GinkgoHelper()
			tasks, err := repo.GetOutdated(ctx, settings)
			Expect(err).ToNot(HaveOccurred())
			return slice.ToMap(tasks, func(t model.LyricsIndexTask) (string, string) { return t.MediaFileID, t.Stamp })
		}

		It("lists a song until it is stored with the stamp it was listed with", func() {
			stamp := outdated("s")["1001"]
			Expect(stamp).ToNot(BeEmpty())
			Expect(repo.Put(ctx, model.LyricsIndexEntry{LyricsIndexTask: model.LyricsIndexTask{MediaFileID: "1001", Stamp: stamp}})).To(Succeed())

			Expect(outdated("s")).ToNot(HaveKey("1001"))
			Expect(outdated("s")).To(HaveKey("1002"))
			Expect(outdated("other settings")).To(HaveKey("1001"))
		})
	})
})
