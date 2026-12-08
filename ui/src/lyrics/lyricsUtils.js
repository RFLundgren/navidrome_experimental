// Helpers for the OpenSubsonic structuredLyrics returned by getLyricsBySongId.

// Timestamps rarely survive the round trip through audio.currentTime exactly, so
// a seek to a line must not land "just before" it.
const SEEK_TOLERANCE_MS = 50

// The server lists lyrics by source priority. Prefer a timed one if there is one.
export const pickLyrics = (list) => {
  const usable = (list || []).filter((lyrics) =>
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
