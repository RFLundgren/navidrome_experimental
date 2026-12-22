package model_test

import (
	. "github.com/navidrome/navidrome/model"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Lyrics index", func() {
	DescribeTable("NormalizeLyricsText",
		func(text, expected string) { Expect(NormalizeLyricsText(text)).To(Equal(expected)) },
		Entry("case, punctuation and spaces", "  Hello,   WORLD! (oh-oh) ", "hello world oh oh"),
		Entry("straight and curly apostrophes", "Don't you, don’t", "dont you dont"),
		Entry("accents", "Je t'aimé, Bjørk", "je taime bjork"),
		Entry("search operators", `"a" AND b* OR (c)`, "a and b or c"),
		Entry("only symbols", "♪ ... ♪", ""),
	)

	Describe("LyricsIndexLines", func() {
		It("keeps the main lyrics' lines, with the offset applied and empty lines dropped", func() {
			lines := LyricsIndexLines(LyricList{
				{Kind: "translation", Line: []Line{{Value: "traducido"}}},
				{Kind: "main", Synced: true, Offset: new(int64(500)), Line: []Line{
					{Start: new(int64(200)), Value: "first"},
					{Start: new(int64(1000)), Value: "♪"},
					{Start: new(int64(2000)), Value: "second\nhalf"},
				}},
			})
			Expect(lines).To(Equal([]LyricsIndexLine{
				{Start: new(int64(0)), Value: "first"},
				{Start: new(int64(1500)), Value: "second half"},
			}))
		})

		It("has no times for plain lyrics, and no lines without lyrics", func() {
			Expect(LyricsIndexLines(LyricList{{Line: []Line{{Value: "plain"}}}})).To(Equal([]LyricsIndexLine{{Value: "plain"}}))
			Expect(LyricsIndexLines(nil)).To(BeEmpty())
		})
	})
})
