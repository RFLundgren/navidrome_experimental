package migrations

import (
	"database/sql"
	"os"
	"strconv"
	"strings"

	_ "github.com/mattn/go-sqlite3"
	"github.com/navidrome/navidrome/model"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("add album quality", func() {
	type track struct {
		suffix     string
		bitDepth   int
		sampleRate int
		missing    bool
	}

	albums := map[string][]track{
		"cd":          {{"flac", 16, 44100, false}, {"wav", 16, 48000, false}},
		"24bit":       {{"flac", 24, 48000, false}, {"flac", 24, 48000, false}},
		"hires":       {{"FLAC", 24, 96000, false}, {"m4a", 24, 96000, false}},
		"dsd":         {{"dsf", 1, 2822400, false}},
		"mixed":       {{"flac", 24, 96000, false}, {"flac", 16, 44100, false}},
		"lossy":       {{"flac", 24, 96000, false}, {"mp3", 0, 44100, false}},
		"gone-lossy":  {{"flac", 24, 96000, false}, {"mp3", 0, 44100, true}},
		"all-missing": {{"flac", 16, 44100, true}},
		"no-depth":    {{"flac", 0, 44100, false}},
	}

	It("backfills the same values the scanner would calculate", func() {
		db, err := sql.Open("sqlite3", "file::memory:")
		Expect(err).ToNot(HaveOccurred())
		db.SetMaxOpenConns(1)
		DeferCleanup(func() { _ = db.Close() })

		_, err = db.ExecContext(GinkgoT().Context(), `
			CREATE TABLE album (id text);
			CREATE TABLE media_file (album_id text, suffix text, bit_depth integer, sample_rate integer, missing bool);
		`)
		Expect(err).ToNot(HaveOccurred())

		for id, tracks := range albums {
			_, err = db.ExecContext(GinkgoT().Context(), `INSERT INTO album (id) VALUES (?)`, id)
			Expect(err).ToNot(HaveOccurred())
			for _, t := range tracks {
				_, err = db.ExecContext(GinkgoT().Context(), `INSERT INTO media_file VALUES (?, ?, ?, ?, ?)`, id, t.suffix, t.bitDepth, t.sampleRate, t.missing)
				Expect(err).ToNot(HaveOccurred())
			}
		}

		script, err := os.ReadFile("20270101010133_add_album_quality.sql")
		Expect(err).ToNot(HaveOccurred())
		up, _, found := strings.Cut(string(script), "-- +goose Down")
		Expect(found).To(BeTrue())
		_, err = db.ExecContext(GinkgoT().Context(), up)
		Expect(err).ToNot(HaveOccurred())

		for id, tracks := range albums {
			mfs := model.MediaFiles{}
			for i, t := range tracks {
				mfs = append(mfs, model.MediaFile{
					Path: strconv.Itoa(i), Suffix: t.suffix, BitDepth: &t.bitDepth, SampleRate: t.sampleRate, Missing: t.missing,
				})
			}
			expected := mfs.ToAlbum()

			var tier model.QualityTier
			var sampleRate, bitDepth int
			row := db.QueryRowContext(GinkgoT().Context(), `SELECT quality_tier, quality_sample_rate, quality_bit_depth FROM album WHERE id = ?`, id)
			Expect(row.Scan(&tier, &sampleRate, &bitDepth)).To(Succeed())

			Expect(tier).To(Equal(expected.QualityTier), id)
			Expect(sampleRate).To(Equal(expected.QualitySampleRate), id)
			Expect(bitDepth).To(Equal(expected.QualityBitDepth), id)
		}
	})
})
