import * as React from 'react'
import { cleanup, fireEvent, render, screen } from '@testing-library/react'
import { MemoryRouter } from 'react-router-dom'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { GigsPage } from './GigsPage'
import { clearGigsCache } from './useGigs'
import dataProvider from '../dataProvider'

vi.mock('../dataProvider', () => ({ default: { getList: vi.fn() } }))
vi.mock('../common', () => ({ Title: () => null }))
vi.mock('react-admin', () => ({
  useTranslate: () => (key) => key,
  useLocale: () => 'en',
  Loading: () => <div>loading</div>,
  Title: () => null,
}))

const gig = (id, name, country, lat, lon) => ({
  id,
  date: '2027-01-15',
  country,
  countryName: country,
  lat,
  lon,
  ticketUrl: `https://tickets.example/${id}`,
  artists: [{ artistId: `a${id}`, artistName: name }],
})
const results = {
  home: { city: 'Melbourne', country: 'AU', lat: -37.82, lon: 144.975 },
  gigs: [
    gig('1', 'Local Heroes', 'AU', -37.81, 144.96),
    gig('2', 'Far Away', 'DE', 52.52, 13.4),
  ],
}

const show = (payload, path = '/gigs') => {
  dataProvider.getList.mockResolvedValue({
    data: payload
      ? [{ name: 'Gigs-Data', ownerId: 'u1', comment: JSON.stringify(payload) }]
      : [],
  })
  render(
    <MemoryRouter initialEntries={[path]}>
      <GigsPage />
    </MemoryRouter>,
  )
}

describe('GigsPage', () => {
  beforeEach(() => {
    clearGigsCache()
    localStorage.clear()
    localStorage.setItem('userId', 'u1')
  })
  afterEach(cleanup)

  it('shows gigs near home first, with the ticket link and credit', async () => {
    show(results)
    expect(await screen.findByText('Local Heroes')).toBeTruthy()
    expect(screen.queryByText('Far Away')).toBeNull()
    const link = screen.getByText('resources.gigs.tickets').closest('a')
    expect(link.getAttribute('href')).toBe('https://tickets.example/1')
    expect(link.getAttribute('rel')).toContain('nofollow')
    expect(screen.getByText('resources.gigs.credit')).toBeTruthy()
  })

  it('opens on all tours when there is nothing nearer', async () => {
    show({ ...results, gigs: [results.gigs[1]] })
    expect(await screen.findByText('Far Away')).toBeTruthy()
  })

  it('offers all tours when the chosen place is empty, and remembers it', async () => {
    localStorage.setItem('gigsWhere', 'near')
    show({ ...results, gigs: [results.gigs[1]] })
    fireEvent.click(await screen.findByText('resources.gigs.showAll'))
    expect(screen.getByText('Far Away')).toBeTruthy()
    expect(localStorage.getItem('gigsWhere')).toBe('all')
  })

  it("shows one artist's gigs everywhere", async () => {
    show(results, '/gigs?artist=a2')
    expect(await screen.findByText('Far Away')).toBeTruthy()
    expect(screen.queryByText('Local Heroes')).toBeNull()
  })

  it('says when the key was refused', async () => {
    show({ ...results, problem: 'key' })
    expect(await screen.findByText('resources.gigs.problem.key')).toBeTruthy()
  })

  it('explains when the server has no plugin', async () => {
    show(null)
    expect(await screen.findByText('resources.gigs.noPlugin')).toBeTruthy()
  })
})
