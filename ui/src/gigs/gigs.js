// Upcoming gigs from the Live Gigs plugin. The plugin keeps each user's results as JSON in the
// comment of their own playlist with this name, so no playlist means no plugin.
export const GIGS_PLAYLIST = 'Gigs-Data'

export const RADIUS_OPTIONS = [50, 100, 250, 500]
export const DEFAULT_RADIUS = 100

// Reads the plugin's results from the user's playlists. Returns null when there are none.
export const parseGigs = (playlists, userId) => {
  const own = (playlists || []).find(
    (p) => p.name === GIGS_PLAYLIST && p.ownerId === userId,
  )
  if (!own?.comment) return null
  try {
    const data = JSON.parse(own.comment)
    return Array.isArray(data?.gigs) ? data : null
  } catch {
    return null
  }
}

const rad = (deg) => (deg * Math.PI) / 180

// Great-circle distance in km between two {lat, lon} points.
export const distanceKm = (a, b) => {
  const h =
    Math.sin(rad(b.lat - a.lat) / 2) ** 2 +
    Math.cos(rad(a.lat)) *
      Math.cos(rad(b.lat)) *
      Math.sin(rad(b.lon - a.lon) / 2) ** 2
  return 12742 * Math.asin(Math.min(1, Math.sqrt(h)))
}

const hasPosition = (p) => !!p && !!(p.lat || p.lon)

export const canShowNear = (home) => hasPosition(home)

// ISO codes counted as Europe, including the UK, Iceland, Turkey and the Caucasus.
const EUROPE = new Set(
  (
    'AD AL AM AT AX AZ BA BE BG BY CH CY CZ DE DK EE ES FI FO FR GB GE GG GI GR HR HU IE IM ' +
    'IS IT JE LI LT LU LV MC MD ME MK MT NL NO PL PT RO RS RU SE SI SJ SK SM TR UA VA XK'
  ).split(' '),
)

const inPlace = (g, home, where, radius) => {
  if (where === 'all') return true
  if (where === 'europe') return EUROPE.has(g.country)
  if (where === 'near') return hasPosition(g) && distanceKm(home, g) <= radius
  return g.country === where
}

export const hasEurope = (data) =>
  data.gigs.some((g) => inPlace(g, data.home, 'europe'))

// Where to look first: near home, else the home country, else everywhere, taking the first
// that has any gigs.
export const defaultWhere = (data, radius) => {
  const country = data.home?.country
  const has = (where) =>
    data.gigs.some((g) => inPlace(g, data.home, where, radius))
  if (canShowNear(data.home) && has('near')) return 'near'
  return country && has(country) ? country : 'all'
}

// The countries that have gigs, by name, always including the home country.
export const gigCountries = (data) => {
  const names = {}
  data.gigs.forEach((g) => {
    if (g.country) names[g.country] = g.countryName || g.country
  })
  const home = data.home?.country
  if (home && !names[home]) names[home] = home
  return Object.entries(names)
    .map(([code, name]) => ({ code, name }))
    .sort((a, b) => a.name.localeCompare(b.name))
}

// where is 'near', 'all', 'europe' or a country code.
export const filterGigs = (data, { where, radius, search, artistId }) => {
  const needle = (search || '').trim().toLowerCase()
  return data.gigs.filter((g) => {
    if (artistId && !g.artists?.some((a) => a.artistId === artistId)) {
      return false
    }
    if (!inPlace(g, data.home, where, radius)) return false
    if (!needle) return true
    return [
      ...(g.artists || []).map((a) => a.artistName),
      g.festival,
      g.venue,
      g.city,
    ].some((s) => s?.toLowerCase().includes(needle))
  })
}

// Groups date-sorted gigs by month, as [{ month: 'YYYY-MM', gigs }].
export const byMonth = (gigs) => {
  const groups = []
  gigs.forEach((g) => {
    const month = g.date.slice(0, 7)
    const last = groups[groups.length - 1]
    if (last?.month === month) last.gigs.push(g)
    else groups.push({ month, gigs: [g] })
  })
  return groups
}

// The ticket page, or the event's JamBase page when there is none. The address is used exactly
// as JamBase gives it, which their terms ask for; anything that isn't a web address is dropped.
export const gigLink = (gig) =>
  [gig.ticketUrl, gig.eventUrl].find((u) => /^https?:\/\//i.test(u || ''))

export const placeOf = (gig) =>
  [gig.venue, gig.city, gig.countryName || gig.country]
    .filter(Boolean)
    .join(', ')

// Dates are the venue's own calendar day, so they are formatted without shifting time zones.
export const formatDay = (date, options, locale) => {
  try {
    return new Date(`${date}T00:00:00Z`).toLocaleDateString(locale, {
      ...options,
      timeZone: 'UTC',
    })
  } catch {
    return date
  }
}
