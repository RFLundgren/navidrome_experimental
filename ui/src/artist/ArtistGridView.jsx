import React from 'react'
import PropTypes from 'prop-types'
import { Link } from 'react-router-dom'
import { useListContext, useTranslate } from 'react-admin'
import { useDrag } from 'react-dnd'
import clsx from 'clsx'
import {
  ArtistContextMenu,
  CardGrid,
  CardTitle,
  useCardStyles,
  useGetHandleArtistClick,
} from '../common'
import { Artwork } from '../common/Artwork'
import { DraggableTypes } from '../consts'

const ArtistCard = ({ record, to, albumCount }) => {
  const classes = useCardStyles()
  const translate = useTranslate()
  const [, dragArtistRef] = useDrag(
    () => ({
      type: DraggableTypes.ARTIST,
      item: { artistIds: [record.id] },
      options: { dropEffect: 'copy' },
    }),
    [record],
  )

  return (
    <div
      className={clsx(record.missing && classes.missing)}
      ref={dragArtistRef}
    >
      <div className={classes.coverBox}>
        <Link className={classes.link} to={to}>
          <div className={classes.cover}>
            <Artwork
              record={record}
              className={classes.fill}
              title={record.name}
            />
          </div>
        </Link>
        <div className={classes.overlay}>
          <ArtistContextMenu record={record} color={'white'} />
        </div>
      </div>
      <Link className={classes.link} to={to}>
        <CardTitle>{record.name}</CardTitle>
      </Link>
      {albumCount !== undefined && (
        <span className={classes.subtitle}>
          {albumCount}{' '}
          {translate('resources.album.name', { smart_count: albumCount })}
        </span>
      )}
    </div>
  )
}

ArtistCard.propTypes = {
  record: PropTypes.object.isRequired,
  to: PropTypes.string.isRequired,
  albumCount: PropTypes.number,
}

const ArtistGridView = ({ width }) => {
  const { filterValues } = useListContext()
  const handleArtistLink = useGetHandleArtistClick(width)
  // With a role filter the counts are for that role, as in the table.
  const role = filterValues?.role

  return (
    <CardGrid
      renderCard={(record) => (
        <ArtistCard
          record={record}
          to={handleArtistLink(record.id)}
          albumCount={
            role ? record.stats?.[role]?.albumCount : record.albumCount
          }
        />
      )}
    />
  )
}

ArtistGridView.propTypes = {
  width: PropTypes.string,
}

export default ArtistGridView
