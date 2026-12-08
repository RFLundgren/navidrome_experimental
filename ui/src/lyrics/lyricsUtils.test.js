import { describe, it, expect } from 'vitest'
import { activeLineIndex, lineTimeMs, pickLyrics } from './lyricsUtils'

const lines = [
  { start: 1000, value: 'one' },
  { start: 5000, value: 'two' },
]

describe('pickLyrics', () => {
  it('prefers timed lyrics over an earlier plain one', () => {
    const plain = { synced: false, line: [{ value: 'words' }] }
    const timed = { synced: true, line: lines }

    expect(pickLyrics([plain, timed])).toBe(timed)
    expect(pickLyrics([plain])).toBe(plain)
  })

  it('ignores lyrics with no words', () => {
    expect(pickLyrics([{ synced: true, line: [{ value: '  ' }] }])).toBeNull()
    expect(pickLyrics(undefined)).toBeNull()
  })
})

describe('activeLineIndex', () => {
  it('follows the playback position', () => {
    const lyrics = { line: lines }

    expect(activeLineIndex(lyrics, 0)).toBe(-1)
    expect(activeLineIndex(lyrics, 1000)).toBe(0)
    expect(activeLineIndex(lyrics, 4999.9)).toBe(1)
  })

  it('shows lines sooner for a positive offset', () => {
    const lyrics = { offset: 500, line: lines }

    expect(lineTimeMs(lyrics, lines[1])).toBe(4500)
    expect(activeLineIndex(lyrics, 4500)).toBe(1)
  })
})
