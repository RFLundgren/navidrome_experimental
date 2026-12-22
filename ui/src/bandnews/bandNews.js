import { parsePluginData } from '../common/pluginData'

// Recent and announced releases and lineup changes, from the New Releases plugin.
export const RELEASES_PLAYLIST = 'Releases-Data'

const KINDS = ['joined', 'left', 'disbanded']

export const parseReleases = (playlists, userId) =>
  parsePluginData(playlists, userId, RELEASES_PLAYLIST, (d) =>
    Array.isArray(d?.newReleases),
  )

// What is new for one artist. Plugin versions before 0.2.0 have no lineups, and kinds of change
// this page doesn't know are left out.
export const latestFor = (data, artistId) => {
  const lineup = (data?.lineups || []).find((l) => l.artistId === artistId)
  const current = lineup?.current || []
  return {
    releases: (data?.newReleases || []).filter((r) => r.artistId === artistId),
    changes: (lineup?.changes || []).filter(
      (c) => KINDS.includes(c.kind) && c.date,
    ),
    // A list of one is a gap in MusicBrainz, not a band.
    members: current.length > 1 ? current : [],
    lineupUrl: musicBrainzLink(lineup?.musicBrainzUrl),
  }
}

export const musicBrainzLink = (url) =>
  url?.startsWith('https://musicbrainz.org/') ? url : undefined

export const withRoles = ({ name, roles }) =>
  roles?.length ? `${name} (${roles.join(', ')})` : name

// MusicBrainz dates can be a year, a month or a day. They are formatted without shifting time zones.
export const formatPartialDate = (date, locale) => {
  const [, year, month, day] =
    /^(\d{4})(?:-(\d{2}))?(?:-(\d{2}))?$/.exec(date || '') || []
  if (!month) return date || ''
  try {
    return new Date(
      `${year}-${month}-${day || '01'}T00:00:00Z`,
    ).toLocaleDateString(locale, {
      year: 'numeric',
      month: 'short',
      day: day ? 'numeric' : undefined,
      timeZone: 'UTC',
    })
  } catch {
    return date
  }
}
