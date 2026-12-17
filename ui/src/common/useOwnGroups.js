import { useMemo } from 'react'
import { useGetList } from 'react-admin'
import { distinctGroups } from './playlistGroups'

// The names of the groups the current user already has, for suggestions
export const useOwnGroups = () => {
  const { ids, data } = useGetList(
    'playlist',
    { page: 1, perPage: -1 },
    { field: 'name', order: 'ASC' },
    {},
  )
  return useMemo(() => {
    const userId = localStorage.getItem('userId')
    const own = (ids || [])
      .map((id) => data[id])
      .filter((p) => p && p.ownerId === userId)
    return distinctGroups(own)
  }, [ids, data])
}
