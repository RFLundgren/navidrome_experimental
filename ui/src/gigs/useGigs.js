import { useEffect, useState } from 'react'
import dataProvider from '../dataProvider'
import { GIGS_PLAYLIST, parseGigs } from './gigs'

const CACHE_MS = 10 * 60 * 1000

// Shared by the menu, the Live Gigs page and artist pages, so together they ask the server once.
let cache = null

const fetchGigs = () => {
  const userId = localStorage.getItem('userId')
  if (cache?.userId === userId && Date.now() - cache.at < CACHE_MS) {
    return cache.promise
  }
  const promise = dataProvider
    .getList('playlist', {
      filter: { q: GIGS_PLAYLIST, owner_id: userId },
      pagination: { page: 1, perPage: 10 },
      sort: { field: 'name', order: 'ASC' },
    })
    .then(({ data }) => parseGigs(data, userId))
    .catch(() => {
      cache = null // try again next time
      return null
    })
  cache = { userId, at: Date.now(), promise }
  return promise
}

export const clearGigsCache = () => {
  cache = null
}

// The user's gigs: undefined while loading, null when the server doesn't have the plugin.
export const useGigs = () => {
  const [data, setData] = useState(undefined)
  useEffect(() => {
    let cancelled = false
    fetchGigs().then((d) => !cancelled && setData(d))
    return () => {
      cancelled = true
    }
  }, [])
  return data
}
