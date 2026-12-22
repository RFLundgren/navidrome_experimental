import * as React from 'react'
import { cleanup, fireEvent, render, screen } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { ArtistLatest } from './ArtistLatest'
import { clearReleasesCache } from './useReleases'
import { formatPartialDate, latestFor } from './bandNews'
import dataProvider from '../dataProvider'

let settings
vi.mock('../dataProvider', () => ({ default: { getList: vi.fn() } }))
vi.mock('react-redux', () => ({
  useSelector: (selector) => selector({ settings }),
}))
vi.mock('react-admin', () => ({
  useTranslate: () => (key, args) =>
    [key.split('.').pop(), ...Object.values(args || {})].join(' '),
  useLocale: () => 'en-GB',
}))

const results = {
  version: 1,
  newReleases: [
    {
      artistId: 'a1',
      releaseGroupMbid: 'g1',
      title: 'Lyra',
      type: 'Album',
      releaseDate: '2027-04-09',
      coverArtUrl: 'https://coverartarchive.org/release-group/g1/front-250',
      musicBrainzUrl: 'https://musicbrainz.org/release-group/g1',
      upcoming: true,
    },
    { artistId: 'a2', releaseGroupMbid: 'g2', title: 'Other', type: 'EP' },
  ],
  lineups: [
    {
      artistId: 'a1',
      changes: [
        { kind: 'joined', date: '2025-12-16', name: 'Ann', roles: ['vocals'] },
        { kind: 'left', date: '2025', name: 'Bob' },
        { kind: 'something new', date: '2025', name: 'Nobody' },
      ],
      current: [{ name: 'Ann', roles: ['vocals'] }, { name: 'Cat' }],
      musicBrainzUrl: 'https://musicbrainz.org/artist/m1/relationships',
    },
  ],
}

const show = (payload, artistId = 'a1') => {
  dataProvider.getList.mockResolvedValue({
    data: payload
      ? [
          {
            name: 'Releases-Data',
            ownerId: 'u1',
            comment: JSON.stringify(payload),
          },
        ]
      : [],
  })
  return render(<ArtistLatest artistId={artistId} />)
}
const settle = () => new Promise((resolve) => setTimeout(resolve, 0))

describe('ArtistLatest', () => {
  beforeEach(() => {
    settings = {}
    clearReleasesCache()
    localStorage.clear()
    localStorage.setItem('userId', 'u1')
  })
  afterEach(cleanup)

  it("shows the artist's releases and lineup changes", async () => {
    const { container } = show(results)
    expect(await screen.findByText('Lyra')).toBeTruthy()
    expect(screen.getByText('9 Apr 2027')).toBeTruthy()
    expect(screen.getByText('upcoming')).toBeTruthy()
    expect(screen.getByTitle('Lyra').getAttribute('href')).toBe(
      'https://musicbrainz.org/release-group/g1',
    )
    expect(screen.queryByText('Other')).toBeNull()
    expect(screen.getByText('joined 16 Dec 2025')).toBeTruthy()
    expect(screen.getByText('Ann (vocals)')).toBeTruthy()
    expect(screen.getByText('left 2025')).toBeTruthy()
    expect(screen.queryByText('Nobody')).toBeNull()
    expect(screen.getByText('members Ann (vocals), Cat')).toBeTruthy()

    fireEvent.error(container.querySelector('img'))
    expect(container.querySelector('img')).toBeNull()
  })

  it.each([
    ['without the plugin', null, 'a1', {}],
    ['without news', results, 'a3', {}],
    ['when switched off', results, 'a1', { showBandNews: false }],
  ])('shows nothing %s', async (_, payload, artistId, chosen) => {
    settings = chosen
    const { container } = show(payload, artistId)
    await settle()
    expect(container.innerHTML).toBe('')
  })
})

describe('latestFor', () => {
  it('reads results from before lineups existed', () => {
    const { lineups, ...old } = results
    expect(lineups).toHaveLength(1)
    expect(latestFor(old, 'a1')).toMatchObject({ changes: [], members: [] })
    expect(latestFor(old, 'a1').releases).toHaveLength(1)
  })

  it('leaves out a one-person member list and links outside MusicBrainz', () => {
    const lineup = {
      ...results.lineups[0],
      current: [{ name: 'Ann' }],
      musicBrainzUrl: 'javascript:alert(1)',
    }
    const latest = latestFor({ newReleases: [], lineups: [lineup] }, 'a1')
    expect(latest.members).toEqual([])
    expect(latest.lineupUrl).toBeUndefined()
  })
})

it('formats whole and partial dates', () => {
  expect(formatPartialDate('2025-12-16', 'en-GB')).toBe('16 Dec 2025')
  expect(formatPartialDate('2026-03', 'en-GB')).toBe('Mar 2026')
  expect(formatPartialDate('2027', 'en-GB')).toBe('2027')
  expect(formatPartialDate(undefined, 'en-GB')).toBe('')
})
