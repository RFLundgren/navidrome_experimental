// Helpers for the OpenSubsonic structuredLyrics returned by getLyricsBySongId.

// Timestamps rarely survive the round trip through audio.currentTime exactly, so
// a seek to a line must not land "just before" it.
const SEEK_TOLERANCE_MS = 50

// The server lists lyrics by source priority. Prefer a timed one if there is one.
export const pickLyrics = (list) => {
  // Enhanced responses may add translations and pronunciations after the lyrics themselves.
  const usable = (list || []).filter(
    (lyrics) =>
      (lyrics.kind || 'main') === 'main' &&
      lyrics.line?.some((line) => line.value?.trim()),
  )
  return usable.find((lyrics) => lyrics.synced) || usable[0] || null
}

// A positive offset means the lyrics should appear sooner.
export const lineTimeMs = (lyrics, line) =>
  Math.max(0, (line.start || 0) - (lyrics.offset || 0))

// Index of the line being sung at positionMs, or -1 before the first one.
export const activeLineIndex = (lyrics, positionMs) => {
  let active = -1
  lyrics.line.forEach((line, i) => {
    if (lineTimeMs(lyrics, line) <= positionMs + SEEK_TOLERANCE_MS) {
      active = i
    }
  })
  return active
}

// Splits a cue line into its words. The cue positions are UTF-8 byte offsets into the line, and
// everything up to the next cue belongs to the current one, so no text is lost.
const cueLineWords = (lyrics, cueLine) => {
  const bytes = new TextEncoder().encode(cueLine.value)
  const text = new TextDecoder()
  const cues = [...(cueLine.cue || [])].sort(
    (a, b) => a.byteStart - b.byteStart,
  )
  return cues.map((cue, i) => ({
    time: lineTimeMs(lyrics, cue),
    text: text.decode(
      bytes.subarray(
        i === 0 ? 0 : cue.byteStart,
        cues[i + 1]?.byteStart ?? bytes.length,
      ),
    ),
  }))
}

// The words of every line, or null for lines (and whole songs) that only have line timing. When
// several singers share a line, their parts follow each other.
export const wordsByLine = (lyrics) => {
  const result = (lyrics?.line || []).map(() => null)
  if (!lyrics?.synced) return result
  ;(lyrics.cueLine || []).forEach((cueLine) => {
    const words = cueLineWords(lyrics, cueLine)
    if (!words.length || cueLine.index >= result.length) return
    const previous = result[cueLine.index]
    if (previous) {
      previous[previous.length - 1].text += ' '
      previous.push(...words)
    } else {
      result[cueLine.index] = words
    }
  })
  return result
}

// Which of a line's words have started at positionMs. Singers can overlap, so the started words
// are not always the first ones.
export const startedWords = (words, positionMs) =>
  (words || []).map((w) => w.time <= positionMs + SEEK_TOLERANCE_MS)
