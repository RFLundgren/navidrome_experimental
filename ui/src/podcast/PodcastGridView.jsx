import React from 'react'
import PropTypes from 'prop-types'
import { Link } from 'react-router-dom'
import { linkToRecord, useTranslate } from 'react-admin'
import { IconButton } from '@material-ui/core'
import { makeStyles } from '@material-ui/core/styles'
import EditIcon from '@material-ui/icons/Edit'
import MicIcon from '@material-ui/icons/Mic'
import { CardGrid, CardTitle, useCardStyles } from '../common'
import { Artwork } from '../common/Artwork'

const useStyles = makeStyles((theme) => ({
  noImage: {
    display: 'flex',
    alignItems: 'center',
    justifyContent: 'center',
    backgroundColor: theme.palette.action.hover,
  },
  icon: { fontSize: '4rem' },
}))

const PodcastCard = ({ record, isAdmin, basePath }) => {
  const classes = useCardStyles()
  const cardClasses = useStyles()
  const translate = useTranslate()
  const hasImage = record.uploadedImage || record.coverArtUrl
  const policy = record.subscription?.downloadPolicy

  const to = linkToRecord(basePath, record.id, 'show')

  return (
    <div>
      <div className={classes.coverBox}>
        <Link className={classes.link} to={to}>
          {hasImage ? (
            <div className={classes.cover}>
              <Artwork
                record={record}
                className={classes.fill}
                title={record.title}
              />
            </div>
          ) : (
            <div className={`${classes.cover} ${cardClasses.noImage}`}>
              <MicIcon color="disabled" className={cardClasses.icon} />
            </div>
          )}
        </Link>
        {isAdmin && (
          <div className={classes.overlay}>
            <IconButton
              component={Link}
              to={linkToRecord(basePath, record.id)}
              aria-label={translate('ra.action.edit')}
              color="inherit"
              size="small"
            >
              <EditIcon fontSize="small" />
            </IconButton>
          </div>
        )}
      </div>
      <Link className={classes.link} to={to}>
        <CardTitle>{record.title}</CardTitle>
      </Link>
      <span className={classes.subtitle}>
        {record.status === 'error'
          ? translate('resources.podcastChannel.refreshError')
          : policy &&
            translate(`resources.podcastChannel.downloadPolicy.${policy}`)}
      </span>
    </div>
  )
}

PodcastCard.propTypes = {
  record: PropTypes.object.isRequired,
  isAdmin: PropTypes.bool,
  basePath: PropTypes.string,
}

const PodcastGridView = ({ isAdmin, basePath = '/podcastChannel' }) => (
  <CardGrid
    renderCard={(record) => (
      <PodcastCard record={record} isAdmin={isAdmin} basePath={basePath} />
    )}
  />
)

PodcastGridView.propTypes = {
  isAdmin: PropTypes.bool,
  basePath: PropTypes.string,
}

export default PodcastGridView
