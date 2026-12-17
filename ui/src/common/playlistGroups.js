// Helpers for playlist groups (a flat, per-owner label on a playlist).
// Keep the rules in step with model.NormalizePlaylistGroup on the server.

export const MAX_GROUP_LENGTH = 100

// Groups the app files playlists into by default, per source. The user can
// still change or clear the group in the dialog before saving.
export const DEFAULT_GROUPS = {
  queue: 'Queues',
  genre: 'Genres',
  tag: 'Tags',
  radio: 'Radio',
}

// Same cleanup the server does: trim and collapse runs of whitespace
export const normalizeGroup = (value) =>
  (value || '').split(/\s+/).filter(Boolean).join(' ')

// Returns a translation key for the problem, or undefined when the name is fine
export const groupError = (value) => {
  const name = normalizeGroup(value)
  if (name.includes('/')) return 'resources.playlist.validation.groupSlash'
  if ([...name].length > MAX_GROUP_LENGTH) {
    return 'resources.playlist.validation.groupTooLong'
  }
  return undefined
}

// Distinct group names (case-insensitive, first spelling wins), sorted
export const distinctGroups = (playlists) => {
  const seen = new Map()
  playlists.forEach((p) => {
    const name = normalizeGroup(p?.group)
    if (name && !seen.has(name.toLowerCase()))
      seen.set(name.toLowerCase(), name)
  })
  return [...seen.values()].sort((a, b) =>
    a.localeCompare(b, undefined, { sensitivity: 'base', numeric: true }),
  )
}

// Group the playlists a user owns. Playlists in no group come back under the
// empty-string key. Returns [{ name, playlists }] with named groups sorted
// first and the ungrouped bucket (name === '') last.
export const groupPlaylists = (playlists) => {
  const buckets = new Map()
  playlists.forEach((p) => {
    const name = normalizeGroup(p?.group)
    const key = name.toLowerCase()
    if (!buckets.has(key)) buckets.set(key, { name, playlists: [] })
    buckets.get(key).playlists.push(p)
  })
  const ungrouped = buckets.get('')
  buckets.delete('')
  const named = [...buckets.values()].sort((a, b) =>
    a.name.localeCompare(b.name, undefined, {
      sensitivity: 'base',
      numeric: true,
    }),
  )
  return ungrouped ? [...named, ungrouped] : named
}
