import React from 'react'
import {
  act,
  cleanup,
  fireEvent,
  render,
  screen,
  waitFor,
} from '@testing-library/react'
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { useSelector } from 'react-redux'
import subsonic from '../subsonic'
import { LyricsPanel } from './LyricsPanel'

vi.mock('react-redux', () => ({
  useDispatch: () => vi.fn(),
  useSelector: vi.fn(),
}))

vi.mock('react-admin', () => ({
  useTranslate: () => (key) => key,
}))

vi.mock('../subsonic', () => ({
  default: { getLyricsBySongId: vi.fn() },
}))

const reply = (response) => ({ json: { 'subsonic-response': response } })

const found = (lyrics) =>
  reply({ status: 'ok', lyricsList: { structuredLyrics: [lyrics] } })

const timed = {
  synced: true,
  line: [
    { start: 1000, value: 'first line' },
    { start: 5000, value: 'second line' },
  ],
}

const makeAudio = () => {
  const audio = document.createElement('audio')
  let time = 0
  Object.defineProperty(audio, 'currentTime', {
    get: () => time,
    set: (value) => {
      time = value
    },
  })
  return audio
}

describe('<LyricsPanel />', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    useSelector.mockImplementation((select) =>
      select({ lyrics: { open: true } }),
    )
  })

  afterEach(cleanup)

  it('does not ask for lyrics while closed', () => {
    useSelector.mockImplementation((select) =>
      select({ lyrics: { open: false } }),
    )

    render(<LyricsPanel trackId="1" />)

    expect(subsonic.getLyricsBySongId).not.toHaveBeenCalled()
  })

  it('highlights the line being played and seeks on click', async () => {
    subsonic.getLyricsBySongId.mockResolvedValue(found(timed))
    const audio = makeAudio()

    render(<LyricsPanel trackId="1" audioInstance={audio} />)
    const second = (await screen.findByText('second line')).closest('button')
    expect(second.getAttribute('aria-current')).toBeNull()

    act(() => {
      audio.currentTime = 6
      audio.dispatchEvent(new Event('timeupdate'))
    })
    expect(second.getAttribute('aria-current')).toBe('true')

    fireEvent.click(screen.getByText('first line'))
    expect(audio.currentTime).toBe(1)
  })

  it('lights up the active line word by word', async () => {
    subsonic.getLyricsBySongId.mockResolvedValue(
      found({
        ...timed,
        cueLine: [
          {
            index: 1,
            value: 'second line',
            cue: [
              { start: 5000, byteStart: 0 },
              { start: 5500, byteStart: 7 },
            ],
          },
        ],
      }),
    )
    const audio = makeAudio()
    render(<LyricsPanel trackId="1" audioInstance={audio} />)
    await screen.findByText('second line')

    act(() => {
      audio.currentTime = 5.2
      audio.dispatchEvent(new Event('timeupdate'))
    })
    const [first, second] = [
      screen.getByText('second'),
      screen.getByText('line', { exact: true }),
    ]
    expect(first.dataset.sung).toBe('true')
    expect(second.dataset.sung).toBeUndefined()

    audio.currentTime = 5.6
    await waitFor(() => expect(second.dataset.sung).toBe('true'))
  })

  it('shows plain lyrics as text', async () => {
    subsonic.getLyricsBySongId.mockResolvedValue(
      found({ synced: false, line: [{ value: 'just words' }] }),
    )

    render(<LyricsPanel trackId="1" />)

    expect((await screen.findByText('just words')).closest('button')).toBeNull()
  })

  it('says when there are no lyrics', async () => {
    subsonic.getLyricsBySongId.mockResolvedValue(
      reply({ status: 'ok', lyricsList: {} }),
    )

    render(<LyricsPanel trackId="1" />)

    expect(await screen.findByText('lyrics.empty')).toBeTruthy()
  })

  it('says when the lyrics could not be loaded', async () => {
    subsonic.getLyricsBySongId.mockRejectedValue(new Error('offline'))

    render(<LyricsPanel trackId="1" />)

    expect(await screen.findByText('lyrics.error')).toBeTruthy()
  })

  it('does not look up lyrics for radio', () => {
    render(<LyricsPanel trackId="1" isRadio />)

    expect(subsonic.getLyricsBySongId).not.toHaveBeenCalled()
  })
})
