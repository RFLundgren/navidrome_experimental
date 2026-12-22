import { createPluginData } from '../common/pluginData'
import { parseReleases, RELEASES_PLAYLIST } from './bandNews'

const { useData, clearCache } = createPluginData(
  RELEASES_PLAYLIST,
  parseReleases,
)

// The New Releases plugin's results: undefined while loading, null when the server doesn't have it.
export const useReleases = useData
export const clearReleasesCache = clearCache
