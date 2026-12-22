// The Fork Features help articles, grouped into sections. Each article's text lives in
// en.json under forkFeatures.<article>: a title, an overview, and for every task listed here a
// <task>.title and <task>.steps (one step per line). An article may also have tips (one per
// line). Words wrapped in **double asterisks** are shown in bold, for the names of buttons and
// menus.
export const FORK_HELP_SECTIONS = [
  {
    key: 'gettingStarted',
    articles: [
      { key: 'showHide', tasks: ['toggle'] },
      { key: 'gridList', tasks: ['switch'] },
    ],
  },
  {
    key: 'listening',
    articles: [
      { key: 'lyrics', tasks: ['open', 'find'] },
      { key: 'skipSongs', tasks: ['flag', 'unflag'] },
      { key: 'qualityBadges', tasks: ['read'] },
      { key: 'podcasts', tasks: ['subscribe', 'play', 'settings', 'listened'] },
      { key: 'radioLogos', tasks: ['refresh'] },
    ],
  },
  {
    key: 'browsing',
    articles: [
      { key: 'folders', tasks: ['browse', 'play', 'pin', 'showInFolder'] },
      { key: 'genres', tasks: ['browse', 'createPlaylist'] },
      { key: 'tagDashboards', tasks: ['browse', 'createPlaylist'] },
    ],
  },
  {
    key: 'tags',
    articles: [
      { key: 'myTags', tasks: ['add', 'remove', 'find', 'columns'] },
      { key: 'aiTags', tasks: ['get', 'use'] },
    ],
  },
  {
    key: 'playlists',
    articles: [
      { key: 'playlistGroups', tasks: ['setGroup', 'moveMany', 'newPlaylist'] },
      {
        key: 'smartPlaylistEditor',
        tasks: ['create', 'groups', 'sortLimit', 'edit', 'text'],
      },
    ],
  },
  {
    key: 'plugins',
    articles: [
      { key: 'installPlugin', tasks: ['install', 'configure', 'actions'] },
      { key: 'aiAutoTagging', tasks: ['setup', 'run'] },
      { key: 'aiMoodPlaylists', tasks: ['setup', 'custom'] },
      { key: 'aiDailyMixes', tasks: ['setup'] },
      { key: 'newReleases', tasks: ['setup', 'see'] },
      { key: 'liveGigs', tasks: ['key', 'setup', 'see'] },
      { key: 'pulse', tasks: ['setup', 'see'] },
      { key: 'sonicRadio', tasks: ['setup', 'use'] },
    ],
  },
  {
    key: 'apps',
    articles: [
      { key: 'cirqueConnect', tasks: ['resume', 'continueOn', 'remote'] },
      { key: 'otherApps', tasks: ['use'] },
      { key: 'scrobbleAttribution', tasks: ['use'] },
    ],
  },
  {
    key: 'admin',
    articles: [
      { key: 'genreMerge', tasks: ['create', 'apply', 'undo'] },
      { key: 'featureAccess', tasks: ['change'] },
      { key: 'serverOptions', tasks: ['set'] },
    ],
  },
]

// Splits a translated string into lines, dropping blank ones.
export const toLines = (text) =>
  (text || '')
    .split('\n')
    .map((line) => line.trim())
    .filter((line) => line.length > 0)

// Splits text on **bold** markers. Returns [{ text, bold }] parts.
export const toParts = (text) =>
  (text || '')
    .split('**')
    .map((part, i) => ({ text: part, bold: i % 2 === 1 }))
    .filter((part) => part.text.length > 0)
