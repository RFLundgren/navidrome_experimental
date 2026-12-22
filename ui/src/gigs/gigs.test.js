import { describe, expect, it } from 'vitest'
import {
  byMonth,
  defaultWhere,
  distanceKm,
  filterGigs,
  formatDay,
  gigCountries,
  gigLink,
  hasEurope,
  parseGigs,
} from './gigs'

const melbourne = {
  city: 'Melbourne',
  country: 'AU',
  lat: -37.82,
  lon: 144.975,
}
const gig = (id, date, country, countryName, lat, lon, artistId = 'a1') => ({
  id,
  date,
  country,
  countryName,
  lat,
  lon,
  venue: `Venue ${id}`,
  artists: [{ artistId, artistName: `Artist ${artistId}` }],
})
const data = {
  home: melbourne,
  gigs: [
    gig('1', '2027-01-15', 'AU', 'Australia', -37.81, 144.96),
    gig('2', '2027-01-20', 'AU', 'Australia', -33.87, 151.21, 'a2'),
    gig('3', '2027-02-01', 'DE', 'Germany', 52.52, 13.4),
    gig('4', '2027-02-02', 'AU', 'Australia'),
  ],
}
const ids = (options) => filterGigs(data, options).map((g) => g.id)

describe('parseGigs', () => {
  const playlist = (ownerId, comment, name = 'Gigs-Data') => ({
    name,
    ownerId,
    comment,
  })

  it("reads the user's own results and ignores other people's", () => {
    const own = playlist('u1', JSON.stringify({ gigs: [{ id: 'x' }] }))
    const other = playlist('u2', JSON.stringify({ gigs: [] }))
    expect(parseGigs([other, own], 'u1').gigs).toHaveLength(1)
    expect(parseGigs([other], 'u1')).toBeNull()
  })

  it('treats a missing playlist, an empty one or bad JSON as no plugin', () => {
    expect(parseGigs(undefined, 'u1')).toBeNull()
    expect(parseGigs([playlist('u1', '')], 'u1')).toBeNull()
    expect(parseGigs([playlist('u1', '{oops')], 'u1')).toBeNull()
    expect(parseGigs([playlist('u1', '{}')], 'u1')).toBeNull()
    expect(
      parseGigs([playlist('u1', '{"gigs":[]}', 'My Gigs-Data')], 'u1'),
    ).toBeNull()
  })
})

describe('filterGigs', () => {
  it('measures distance from home', () => {
    expect(distanceKm(melbourne, data.gigs[1])).toBeGreaterThan(700)
    expect(distanceKm(melbourne, data.gigs[1])).toBeLessThan(730)
  })

  it('filters by place', () => {
    expect(ids({ where: 'near', radius: 100 })).toEqual(['1'])
    expect(ids({ where: 'near', radius: 1000 })).toEqual(['1', '2'])
    expect(ids({ where: 'AU' })).toEqual(['1', '2', '4'])
    expect(ids({ where: 'all' })).toEqual(['1', '2', '3', '4'])
  })

  it('filters by artist and search text', () => {
    expect(ids({ where: 'all', artistId: 'a2' })).toEqual(['2'])
    expect(ids({ where: 'all', search: ' venue 3 ' })).toEqual(['3'])
    expect(ids({ where: 'AU', search: 'artist a1' })).toEqual(['1', '4'])
  })
})

describe('helpers', () => {
  it('starts near home, then the home country, then everywhere, wherever there are gigs', () => {
    const near = gig('n', '2027-01-01', 'AU', 'Australia', -37.81, 144.96)
    const sydney = gig('s', '2027-01-01', 'AU', 'Australia', -33.87, 151.21)
    const berlin = gig('b', '2027-01-01', 'DE', 'Germany', 52.52, 13.4)
    const start = (home, ...gigs) => defaultWhere({ home, gigs }, 100)
    expect(start(melbourne, near, sydney, berlin)).toBe('near')
    expect(start(melbourne, sydney, berlin)).toBe('AU')
    expect(start(melbourne, berlin)).toBe('all')
    expect(start({ city: 'Nowhere', country: 'AU' }, sydney)).toBe('AU')
    expect(start(undefined, near)).toBe('all')
  })

  it('groups European countries together', () => {
    expect(
      filterGigs(data, { where: 'europe' }).every((g) => g.country === 'DE'),
    ).toBe(true)
    expect(hasEurope(data)).toBe(true)
    expect(hasEurope({ gigs: [gig('x', '2027-01-01', 'US', 'USA')] })).toBe(
      false,
    )
  })

  it('lists countries by name and keeps the home country', () => {
    expect(gigCountries(data).map((c) => c.name)).toEqual([
      'Australia',
      'Germany',
    ])
    expect(gigCountries({ home: { country: 'NZ' }, gigs: [] })).toEqual([
      { code: 'NZ', name: 'NZ' },
    ])
  })

  it('groups by month', () => {
    expect(byMonth(data.gigs).map((m) => [m.month, m.gigs.length])).toEqual([
      ['2027-01', 2],
      ['2027-02', 2],
    ])
  })

  it('links to tickets, then the event page, and only to web addresses', () => {
    const ticketUrl = 'https://tickets.example/1?a=1&b=2'
    const eventUrl = 'https://www.jambase.com/show/1'
    expect(gigLink({ ticketUrl, eventUrl })).toBe(ticketUrl)
    expect(gigLink({ eventUrl })).toBe(eventUrl)
    expect(gigLink({ ticketUrl: 'javascript:alert(1)' })).toBeUndefined()
  })

  it("keeps the venue's calendar day in every time zone", () => {
    expect(formatDay('2027-01-15', { day: 'numeric' }, 'en')).toBe('15')
  })
})
