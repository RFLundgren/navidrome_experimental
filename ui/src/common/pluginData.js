import { useEffect, useState } from 'react'
import dataProvider from '../dataProvider'

const CACHE_MS = 10 * 60 * 1000

// Some plugins keep each user's results as JSON in the comment of that user's own playlist with a
// fixed name, so no playlist means no plugin. Returns null when there are no usable results.
export const parsePluginData = (playlists, userId, name, isValid) => {
  const own = (playlists || []).find(
    (p) => p.name === name && p.ownerId === userId,
  )
  if (!own?.comment) return null
  try {
    const data = JSON.parse(own.comment)
    return isValid(data) ? data : null
  } catch {
    return null
  }
}

// Makes a hook that reads one plugin's results. Everything using the hook shares one request.
// The hook gives undefined while loading, and null when the server doesn't have the plugin.
export const createPluginData = (name, parse) => {
  let cache = null

  const load = () => {
    const userId = localStorage.getItem('userId')
    if (cache?.userId === userId && Date.now() - cache.at < CACHE_MS) {
      return cache.promise
    }
    const promise = dataProvider
      .getList('playlist', {
        filter: { q: name, owner_id: userId },
        pagination: { page: 1, perPage: 10 },
        sort: { field: 'name', order: 'ASC' },
      })
      .then(({ data }) => parse(data, userId))
      .catch(() => {
        cache = null // try again next time
        return null
      })
    cache = { userId, at: Date.now(), promise }
    return promise
  }

  const useData = () => {
    const [data, setData] = useState(undefined)
    useEffect(() => {
      let cancelled = false
      load().then((d) => !cancelled && setData(d))
      return () => {
        cancelled = true
      }
    }, [])
    return data
  }

  const clearCache = () => {
    cache = null
  }

  return { useData, clearCache }
}
