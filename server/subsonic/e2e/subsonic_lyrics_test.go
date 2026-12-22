package e2e

import (
	"github.com/navidrome/navidrome/conf"
	"github.com/navidrome/navidrome/core/lyrics"
	"github.com/navidrome/navidrome/server/subsonic/responses"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Lyrics endpoints", func() {
	BeforeEach(func() {
		setupTestDB()
	})

	// songID resolves a track title to its Subsonic ID via search3.
	songID := func(title string) string {
		resp := doReq("search3", "query", title, "songCount", "1", "artistCount", "0", "albumCount", "0")
		Expect(resp.Status).To(Equal("ok"))
		Expect(resp.SearchResult3).ToNot(BeNil())
		Expect(resp.SearchResult3.Song).ToNot(BeEmpty(), "expected to find song %q", title)
		return resp.SearchResult3.Song[0].Id
	}

	// firstLyric extracts the first StructuredLyric from a LyricsList response.
	firstLyric := func(list *responses.LyricsList) responses.StructuredLyric {
		Expect(list).ToNot(BeNil())
		Expect(list.StructuredLyrics).ToNot(BeEmpty())
		return list.StructuredLyrics[0]
	}

	// songLyrics extension v1: getLyricsBySongId without the enhanced parameter
	// returns line-level structured lyrics (line[], lang, synced) and must NOT
	// emit any v2/enhanced fields — no cueLine, kind, or agents — even for
	// formats that carry word-level timing (ELRC, Lyricsfile YAML).
	Describe("getLyricsBySongId v1 (line-level, not enhanced)", func() {
		DescribeTable("returns line-level lyrics without enhanced fields",
			func(title string, wantSynced bool, wantLang string) {
				resp := doReq("getLyricsBySongId", "id", songID(title))
				Expect(resp.Status).To(Equal("ok"))
				got := firstLyric(resp.LyricsList)

				Expect(got.Synced).To(Equal(wantSynced))
				Expect(got.Lang).To(Equal(wantLang))
				Expect(got.Line).ToNot(BeEmpty())
				Expect(got.Line[0].Value).To(Equal(firstFixtureLine))

				// v1 must not expose any enhanced (v2) data.
				Expect(got.CueLine).To(BeEmpty())
				Expect(got.Kind).To(BeEmpty())
				Expect(got.Agents).To(BeEmpty())
			},
			// "xxx" is the ISO 639-2 code for "no language specified"; the .lrc/.elrc
			// fixtures declare [lang:eng], the .ttml declares xml:lang, the .yaml sets
			// language: eng, while .srt carries no language and the embedded plain
			// text has none — so each format exercises a different language path.
			Entry("embedded enhanced LRC (word-level)", "Embedded Enhanced LRC", true, "eng"),
			Entry("embedded plain text", "Embedded Plain", false, "xxx"),
			Entry("embedded TTML", "Embedded TTML", true, "eng"),
			Entry("LRC sidecar", "Sidecar LRC", true, "eng"),
			Entry("SRT sidecar", "Sidecar SRT", true, "xxx"),
			Entry("YAML sidecar (word-level)", "Sidecar YAML", true, "eng"),
		)
	})

	// songLyrics extension v2: getLyricsBySongId?enhanced=true opts in to
	// word/syllable-level timing (cueLine) and the kind classification. Every
	// format gains kind="main" for a single untyped lyric layer; only formats
	// that carry word-level timing (ELRC, TTML word spans, Lyricsfile YAML)
	// surface a cueLine. Line-level formats (LRC, SRT, plain) still yield none.
	Describe("getLyricsBySongId v2 (enhanced)", func() {
		DescribeTable("returns enhanced lyrics, with cueLine only for word-level sources",
			func(title string, wantCueLine bool) {
				resp := doReq("getLyricsBySongId", "id", songID(title), "enhanced", "true")
				Expect(resp.Status).To(Equal("ok"))
				got := firstLyric(resp.LyricsList)

				Expect(got.Kind).To(Equal("main"))
				if wantCueLine {
					Expect(got.CueLine).ToNot(BeEmpty())
					// The first line has one cue per word: "Should auld acquaintance be forgot,".
					Expect(got.CueLine[0].Cue).To(HaveLen(5))
					Expect(got.CueLine[0].Cue[0].Value).To(Equal("Should "))
				} else {
					Expect(got.CueLine).To(BeEmpty())
					Expect(got.Line).ToNot(BeEmpty())
				}
			},
			Entry("embedded enhanced LRC (word-level)", "Embedded Enhanced LRC", true),
			Entry("embedded TTML (word-level spans)", "Embedded TTML", true),
			Entry("YAML sidecar (word-level)", "Sidecar YAML", true),
			Entry("embedded plain text (no timing)", "Embedded Plain", false),
			Entry("LRC sidecar (line-level)", "Sidecar LRC", false),
			Entry("SRT sidecar (line-level)", "Sidecar SRT", false),
		)
	})

	// getLyrics is the original Subsonic (pre-OpenSubsonic) endpoint. It looks up
	// by artist/title and returns the main lyric flattened to plain text — every
	// line's Value joined by newlines, with all timing/markup dropped. Synced and
	// word-level formats (ELRC/TTML/SRT/YAML) all degrade to plain text here.
	Describe("getLyrics (legacy artist/title)", func() {
		DescribeTable("returns the main lyric as plain text across formats and sources",
			func(title string) {
				resp := doReq("getLyrics", "artist", "Lyric Tester", "title", title)
				Expect(resp.Status).To(Equal("ok"))
				Expect(resp.Lyrics).ToNot(BeNil())
				Expect(resp.Lyrics.Artist).To(Equal("Lyric Tester"))
				Expect(resp.Lyrics.Title).To(Equal(title))
				Expect(resp.Lyrics.Value).To(ContainSubstring(firstFixtureLine))

				// No timing markup leaks into the plain-text value, regardless of the
				// source format: no LRC brackets/word markers, SRT arrows, or XML tags.
				Expect(resp.Lyrics.Value).ToNot(ContainSubstring("["))
				Expect(resp.Lyrics.Value).ToNot(ContainSubstring("-->"))
				Expect(resp.Lyrics.Value).ToNot(ContainSubstring("<"))
			},
			Entry("embedded enhanced LRC", "Embedded Enhanced LRC"),
			Entry("embedded plain text", "Embedded Plain"),
			Entry("embedded TTML", "Embedded TTML"),
			Entry("LRC sidecar", "Sidecar LRC"),
			Entry("SRT sidecar", "Sidecar SRT"),
			Entry("YAML sidecar", "Sidecar YAML"),
		)
	})

	// Fork extension lyricsSearch: finds songs by a remembered line.
	Describe("searchLyrics", func() {
		BeforeEach(func() {
			Expect(lyrics.NewIndexer(ds).Update(ctx)).To(Succeed())
		})

		It("finds every song with the line, from embedded lyrics and lyrics files", func() {
			resp := doReq("searchLyrics", "query", "should old acquaintance be forgot")
			Expect(resp.Status).To(Equal("ok"))
			var titles []string
			for _, m := range resp.LyricsSearchResult.Match {
				titles = append(titles, m.Song.Title)
				Expect(m.Line).To(Equal(firstFixtureLine))
			}
			Expect(titles).To(ConsistOf("Embedded Enhanced LRC", "Embedded Plain", "Embedded TTML",
				"Sidecar LRC", "Sidecar SRT", "Sidecar YAML"))
		})

		It("limits and pages the results, and gives the line's time when there is one", func() {
			first := doReq("searchLyrics", "query", "auld acquaintance", "count", "1").LyricsSearchResult.Match
			second := doReq("searchLyrics", "query", "auld acquaintance", "count", "5", "offset", "1").LyricsSearchResult.Match
			Expect(first).To(HaveLen(1))
			Expect(second).To(HaveLen(5))
			for _, m := range append(first, second...) {
				Expect(m.Start == nil).To(Equal(m.Song.Title == "Embedded Plain"))
			}
		})

		It("returns an empty result when nothing matches, and an error without a query", func() {
			resp := doReq("searchLyrics", "query", "purple elephants dancing")
			Expect(resp.Status).To(Equal("ok"))
			Expect(resp.LyricsSearchResult).ToNot(BeNil())
			Expect(resp.LyricsSearchResult.Match).To(BeEmpty())
			Expect(doReq("searchLyrics").Error.Code).To(Equal(responses.ErrorMissingParameter))
		})

		It("fails when turned off", func() {
			conf.Update(func(c *conf.Options) { c.Subsonic.LyricsSearch = false })
			Expect(doReq("searchLyrics", "query", "auld").Status).To(Equal("failed"))
		})
	})
})
