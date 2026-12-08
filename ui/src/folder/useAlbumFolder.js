import { useEffect, useState } from 'react'
import { useDataProvider, useVersion } from 'react-admin'

const MAX_SONGS = 500

// Returns the album id when every song under the folder sits directly in it and
// belongs to that one album, otherwise null.
export const albumOfFolder = (folderId, songs, total) => {
  if (!songs.length || total > songs.length) return null
  const { albumId } = songs[0]
  const isAlbum = songs.every(
    (song) => song.folderId === folderId && song.albumId === albumId,
  )
  return isAlbum ? albumId : null
}

const useAlbumFolder = (folderId) => {
  const dataProvider = useDataProvider()
  const version = useVersion()
  const [result, setResult] = useState({})

  useEffect(() => {
    if (!folderId) return undefined
    let cancelled = false
    const done = (albumId) => {
      if (!cancelled) setResult({ folderId, albumId })
    }
    dataProvider
      .getList('song', {
        pagination: { page: 1, perPage: MAX_SONGS },
        sort: { field: 'id', order: 'ASC' },
        filter: { folder_id_recursive: folderId, missing: false },
      })
      .then(({ data, total }) => done(albumOfFolder(folderId, data, total)))
      .catch(() => done(null))
    return () => {
      cancelled = true
    }
  }, [dataProvider, folderId, version])

  const checked = result.folderId === folderId
  return { checked, albumId: checked ? result.albumId : null }
}

export default useAlbumFolder
