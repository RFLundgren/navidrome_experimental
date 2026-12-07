package model_test

import (
	. "github.com/navidrome/navidrome/model"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Quality tiers", func() {
	track := func(suffix string, bitDepth, sampleRate int) MediaFile {
		return MediaFile{Suffix: suffix, BitDepth: &bitDepth, SampleRate: sampleRate}
	}

	DescribeTable("MediaFile.QualityTier",
		func(suffix string, bitDepth, sampleRate int, expected QualityTier) {
			Expect(track(suffix, bitDepth, sampleRate).QualityTier()).To(Equal(expected))
		},
		Entry("CD FLAC", "flac", 16, 44100, QualityCD),
		Entry("16-bit 48kHz", "wav", 16, 48000, QualityCD),
		Entry("24-bit 48kHz", "flac", 24, 48000, Quality24Bit),
		Entry("24-bit 96kHz", "FLAC", 24, 96000, QualityHiRes),
		Entry("16-bit above 48kHz", "flac", 16, 88200, QualityHiRes),
		Entry("DSF", "dsf", 1, 2822400, QualityDSD),
		Entry("DFF without bit depth", "dff", 0, 2822400, QualityDSD),
		Entry("ALAC in m4a", "m4a", 24, 96000, QualityHiRes),
		Entry("AAC in m4a", "m4a", 0, 48000, QualityNone),
		Entry("MP3", "mp3", 0, 44100, QualityNone),
		Entry("lossy reporting a bit depth", "wma", 16, 44100, QualityNone),
		Entry("lossless without bit depth", "flac", 0, 44100, QualityNone),
		Entry("lossless without sample rate", "flac", 16, 0, QualityNone),
	)

	Describe("MediaFiles.ToAlbum", func() {
		It("takes the lowest tier and clears mixed resolutions", func() {
			album := MediaFiles{track("flac", 24, 96000), track("flac", 16, 44100)}.ToAlbum()

			Expect(album.QualityTier).To(Equal(QualityCD))
			Expect(album.QualitySampleRate).To(BeZero())
			Expect(album.QualityBitDepth).To(BeZero())
		})

		It("keeps the resolution when every track shares it", func() {
			album := MediaFiles{track("flac", 24, 96000), track("flac", 24, 96000)}.ToAlbum()

			Expect(album.QualityTier).To(Equal(QualityHiRes))
			Expect(album.QualitySampleRate).To(Equal(96000))
			Expect(album.QualityBitDepth).To(Equal(24))
		})

		It("has no tier when any track is lossy", func() {
			album := MediaFiles{track("flac", 24, 96000), track("mp3", 0, 44100)}.ToAlbum()

			Expect(album.QualityTier).To(Equal(QualityNone))
			Expect(album.QualitySampleRate).To(BeZero())
		})

		It("ignores missing tracks", func() {
			missing := track("mp3", 0, 44100)
			missing.Missing = true
			album := MediaFiles{track("flac", 24, 96000), missing}.ToAlbum()

			Expect(album.QualityTier).To(Equal(QualityHiRes))
			Expect(album.QualitySampleRate).To(Equal(96000))
		})
	})
})
