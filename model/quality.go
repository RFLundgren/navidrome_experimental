package model

import (
	"slices"
	"strings"

	"github.com/navidrome/navidrome/utils/gg"
)

// QualityTier classifies the audio resolution of a file or album. Lossy content has no tier.
type QualityTier string

const (
	QualityNone  QualityTier = ""
	QualityCD    QualityTier = "cd"
	Quality24Bit QualityTier = "24bit"
	QualityHiRes QualityTier = "hires"
	QualityDSD   QualityTier = "dsd"
)

// qualityTiers is ordered from lowest to highest.
var qualityTiers = []QualityTier{QualityNone, QualityCD, Quality24Bit, QualityHiRes, QualityDSD}

// losslessQualitySuffixes lists the lossless formats. The same rules are mirrored in ui/src/utils/quality.js and in the album quality migration.
// m4a is listed because ALAC reports a bit depth, while AAC reports none.
var losslessQualitySuffixes = []string{"flac", "alac", "ape", "shn", "wv", "wvp", "tak", "wav", "aif", "aiff", "m4a"}

func (mf MediaFile) QualityTier() QualityTier {
	suffix := strings.ToLower(mf.Suffix)
	bitDepth := gg.V(mf.BitDepth)
	switch {
	case suffix == "dsf" || suffix == "dff" || bitDepth == 1:
		return QualityDSD
	case !slices.Contains(losslessQualitySuffixes, suffix) || bitDepth <= 0 || mf.SampleRate <= 0:
		return QualityNone
	case mf.SampleRate > 48000:
		return QualityHiRes
	case bitDepth > 16:
		return Quality24Bit
	default:
		return QualityCD
	}
}

// albumQuality returns the lowest tier among the present tracks. The sample rate and bit depth are
// only returned when the album has a tier and every track shares them.
func albumQuality(mfs MediaFiles) (tier QualityTier, sampleRate int, bitDepth int) {
	lowest := -1
	uniform := true
	for _, mf := range mfs {
		if mf.Missing {
			continue
		}
		rank := slices.Index(qualityTiers, mf.QualityTier())
		if lowest == -1 {
			lowest, sampleRate, bitDepth = rank, mf.SampleRate, gg.V(mf.BitDepth)
			continue
		}
		lowest = min(lowest, rank)
		uniform = uniform && mf.SampleRate == sampleRate && gg.V(mf.BitDepth) == bitDepth
	}
	if lowest <= 0 {
		return QualityNone, 0, 0
	}
	if !uniform {
		return qualityTiers[lowest], 0, 0
	}
	return qualityTiers[lowest], sampleRate, bitDepth
}
