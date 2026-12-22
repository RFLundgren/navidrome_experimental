import { describe, it, expect } from 'vitest'
import {
  activeLineIndex,
  lineTimeMs,
  pickLyrics,
  startedWords,
  wordsByLine,
} from './lyricsUtils'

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

  it('ignores translations', () => {
    const main = { kind: 'main', synced: false, line: lines }
    const translation = { kind: 'translation', synced: true, line: lines }

    expect(pickLyrics([translation, main])).toBe(main)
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

describe('wordsByLine', () => {
  const cue = (start, byteStart) => ({ start, byteStart })

  it('splits lines into words, counting positions in bytes', () => {
    const lyrics = {
      synced: true,
      offset: 100,
      line: [{ value: 'Är det så' }, { value: 'no words' }],
      cueLine: [
        {
          index: 0,
          value: 'Är det så',
          cue: [cue(1000, 0), cue(1200, 4), cue(1500, 8)],
        },
      ],
    }

    expect(wordsByLine(lyrics)).toEqual([
      [
        { time: 900, text: 'Är ' },
        { time: 1100, text: 'det ' },
        { time: 1400, text: 'så' },
      ],
      null,
    ])
  })

  it('puts singers who share a line after each other', () => {
    const lyrics = {
      synced: true,
      line: [{ value: 'lead echo' }],
      cueLine: [
        { index: 0, value: 'lead', cue: [cue(1000, 0)] },
        { index: 0, value: 'echo', cue: [cue(900, 0)] },
      ],
    }

    const [words] = wordsByLine(lyrics)
    expect(words.map((w) => w.text).join('')).toBe('lead echo')
    expect(startedWords(words, 900)).toEqual([false, true])
  })

  it('has no words for line-timed and plain lyrics', () => {
    expect(wordsByLine({ synced: true, line: lines })).toEqual([null, null])
    expect(wordsByLine({ synced: false, line: lines })).toEqual([null, null])
    expect(wordsByLine(undefined)).toEqual([])
  })
})
