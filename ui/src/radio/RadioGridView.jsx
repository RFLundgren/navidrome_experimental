import React from 'react'
import PropTypes from 'prop-types'
import { Link } from 'react-router-dom'
import { useDispatch } from 'react-redux'
import { linkToRecord, useTranslate } from 'react-admin'
import { IconButton } from '@material-ui/core'
import { makeStyles } from '@material-ui/core/styles'
import EditIcon from '@material-ui/icons/Edit'
import { CardGrid, CardTitle, useCardStyles } from '../common'
import { Artwork } from '../common/Artwork'
import { setTrack } from '../actions'
import { RADIO_PLACEHOLDER_IMAGE } from '../consts'
import { hasRadioImage, songFromRadio } from './helper'

// Station logos are often tiny, so they sit inside a plain tile rather than filling it.
const useStyles = makeStyles((theme) => ({
  tile: {
    display: 'flex',
    alignItems: 'center',
    justifyContent: 'center',
    backgroundColor: theme.palette.action.hover,
  },
  logo: { width: '60%', height: '60%', objectFit: 'contain' },
}))

const RadioCard = ({ record, isAdmin, basePath }) => {
  const classes = useCardStyles()
  const tileClasses = useStyles()
  const translate = useTranslate()
  const dispatch = useDispatch()

  const play = async () => dispatch(setTrack(await songFromRadio(record)))
  const handleKeyDown = (event) => {
    // Keys pressed on the edit button or the home page link are theirs, not the card's.
    if (event.target !== event.currentTarget) return
    if (event.key === 'Enter' || event.key === ' ') {
      event.preventDefault()
      play()
    }
  }

  return (
    <div>
      <div
        className={classes.link}
        role="button"
        tabIndex={0}
        aria-label={`${translate('resources.radio.actions.playNow')}: ${record.name}`}
        onClick={play}
        onKeyDown={handleKeyDown}
      >
        <div className={classes.coverBox}>
          <div className={`${classes.cover} ${tileClasses.tile}`}>
            {hasRadioImage(record) ? (
              <Artwork
                record={record}
                fit="contain"
                className={tileClasses.logo}
                title={record.name}
              />
            ) : (
              <img
                src={RADIO_PLACEHOLDER_IMAGE}
                alt={record.name}
                className={tileClasses.logo}
              />
            )}
          </div>
          {isAdmin && (
            <div className={classes.overlay}>
              <IconButton
                component={Link}
                to={linkToRecord(basePath, record.id)}
                aria-label={translate('ra.action.edit')}
                color="inherit"
                size="small"
                onClick={(event) => event.stopPropagation()}
              >
                <EditIcon fontSize="small" />
              </IconButton>
            </div>
          )}
        </div>
        <CardTitle>{record.name}</CardTitle>
      </div>
      {record.homePageUrl && (
        <a
          className={classes.subtitle}
          href={record.homePageUrl}
          target="_blank"
          rel="noopener noreferrer"
        >
          {record.homePageUrl}
        </a>
      )}
    </div>
  )
}

RadioCard.propTypes = {
  record: PropTypes.object.isRequired,
  isAdmin: PropTypes.bool,
  basePath: PropTypes.string,
}

const RadioGridView = ({ isAdmin, basePath = '/radio' }) => (
  <CardGrid
    renderCard={(record) => (
      <RadioCard record={record} isAdmin={isAdmin} basePath={basePath} />
    )}
  />
)

RadioGridView.propTypes = {
  isAdmin: PropTypes.bool,
  basePath: PropTypes.string,
}

export default RadioGridView
