import React from 'react'
import {
  RecordContextProvider,
  ReferenceManyField,
  useGetOne,
  Title as RaTitle,
} from 'react-admin'
import { makeStyles } from '@material-ui/core/styles'
import AlbumDetails from '../album/AlbumDetails'
import AlbumSongs from '../album/AlbumSongs'
import AlbumActions from '../album/AlbumActions'
import { Title } from '../common'

const useStyles = makeStyles({
  albumActions: { width: '100%' },
})

// The album page, listing only the tracks that are in this folder.
const FolderAlbum = ({ albumId, folderId }) => {
  const classes = useStyles()
  const { data: album } = useGetOne('album', albumId)

  if (!album) return null

  // Parts of the album page read the surrounding record, which here would
  // otherwise be the folder
  return (
    <RecordContextProvider value={album}>
      <RaTitle title={<Title subTitle={album.name} />} />
      <AlbumDetails record={album} />
      <ReferenceManyField
        record={album}
        resource="album"
        basePath="/album"
        addLabel={false}
        reference="song"
        target="album_id"
        filter={{ folder_id: folderId }}
        sort={{ field: 'album', order: 'ASC' }}
        perPage={0}
        pagination={null}
      >
        <AlbumSongs
          resource="song"
          exporter={false}
          album={album}
          actions={
            <AlbumActions className={classes.albumActions} record={album} />
          }
        />
      </ReferenceManyField>
    </RecordContextProvider>
  )
}

export default FolderAlbum
