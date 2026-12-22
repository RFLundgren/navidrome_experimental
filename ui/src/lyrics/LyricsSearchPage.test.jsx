import React from 'react'
import { cleanup, fireEvent, render, screen } from '@testing-library/react'
import { MemoryRouter } from 'react-router-dom'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import subsonic from '../subsonic'
import { LyricsSearchPage } from './LyricsSearchPage'

const dispatch = vi.fn()
const getOne = vi.fn()

vi.mock('react-redux', () => ({ useDispatch: () => dispatch }))
vi.mock('react-admin', () => ({
  useTranslate: () => (key) => key,
  useNotify: () => vi.fn(),
  useDataProvider: () => ({ getOne }),
  Title: () => null,
}))
vi.mock('../common', () => ({ Title: () => null }))
vi.mock('../actions', () => ({
  setTrack: (data) => ({ type: 'SET', data }),
}))
vi.mock('../subsonic', () => ({ default: { searchLyrics: vi.fn() } }))

const reply = (match) => ({
  json: {
    'subsonic-response': { status: 'ok', lyricsSearchResult: { match } },
  },
})
const match = (id, line) => ({
  line,
  song: {
    id,
    title: `Song ${id}`,
    artist: 'Someone',
    albumId: 'al',
    album: 'A',
  },
})

const type = (value) => {
  render(
    <MemoryRouter>
      <LyricsSearchPage />
    </MemoryRouter>,
  )
  fireEvent.change(screen.getByRole('textbox'), { target: { value } })
}

describe('<LyricsSearchPage />', () => {
  beforeEach(() => vi.clearAllMocks())
  afterEach(cleanup)

  it('shows the matching lines and plays a song', async () => {
    subsonic.searchLyrics.mockResolvedValue(reply([match('1', 'hello there')]))
    getOne.mockResolvedValue({ data: { id: '1', title: 'Song 1' } })

    type('hello')
    expect(await screen.findByText('“hello there”')).toBeTruthy()
    expect(subsonic.searchLyrics).toHaveBeenCalledWith('hello', 25, 0)

    fireEvent.click(screen.getByRole('button', { name: 'lyrics.search.play' }))
    await vi.waitFor(() =>
      expect(dispatch).toHaveBeenCalledWith({
        type: 'SET',
        data: { id: '1', title: 'Song 1' },
      }),
    )
    expect(getOne).toHaveBeenCalledWith('song', { id: '1' })
  })

  it('loads the next page', async () => {
    const page = Array.from({ length: 25 }, (_, i) =>
      match(`${i}`, `line ${i}`),
    )
    subsonic.searchLyrics
      .mockResolvedValueOnce(reply(page))
      .mockResolvedValueOnce(reply([match('last', 'the last line')]))

    type('line')
    fireEvent.click(await screen.findByText('lyrics.search.more'))

    expect(await screen.findByText('“the last line”')).toBeTruthy()
    expect(subsonic.searchLyrics).toHaveBeenLastCalledWith('line', 25, 25)
    expect(screen.queryByText('lyrics.search.more')).toBeNull()
  })

  it('says when nothing matches and when the search fails', async () => {
    subsonic.searchLyrics.mockResolvedValue(reply(undefined))
    type('nothing')
    expect(await screen.findByText('lyrics.search.none')).toBeTruthy()

    subsonic.searchLyrics.mockRejectedValue(new Error('offline'))
    fireEvent.change(screen.getByRole('textbox'), { target: { value: 'boom' } })
    expect(await screen.findByText('lyrics.search.error')).toBeTruthy()
  })

  it('does not search for a single letter', async () => {
    type('a')
    await new Promise((resolve) => setTimeout(resolve, 450))
    expect(subsonic.searchLyrics).not.toHaveBeenCalled()
  })
})
