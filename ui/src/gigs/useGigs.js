import { createPluginData } from '../common/pluginData'
import { GIGS_PLAYLIST, parseGigs } from './gigs'

// Shared by the menu, the Live Gigs page and artist pages, so together they ask the server once.
const { useData, clearCache } = createPluginData(GIGS_PLAYLIST, parseGigs)

// The user's gigs: undefined while loading, null when the server doesn't have the plugin.
export const useGigs = useData
export const clearGigsCache = clearCache
