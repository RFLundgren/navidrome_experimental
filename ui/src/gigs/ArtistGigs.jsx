import React from 'react'
import PropTypes from 'prop-types'
import { Link as RouterLink } from 'react-router-dom'
import { useSelector } from 'react-redux'
import { useTranslate } from 'react-admin'
import { Link, Typography } from '@material-ui/core'
import { makeStyles } from '@material-ui/core/styles'
import { GigRow, JamBaseCredit } from './GigRow'
import { useGigs } from './useGigs'
import { filterGigs } from './gigs'

const MAX_ROWS = 3

const useStyles = makeStyles(
  (theme) => ({
    root: { padding: theme.spacing(1, 2), maxWidth: 960 },
    footer: {
      display: 'flex',
      alignItems: 'center',
      justifyContent: 'space-between',
      paddingTop: theme.spacing(1),
    },
  }),
  { name: 'NDArtistGigs' },
)

// The artist's next gigs anywhere. Renders nothing without the plugin or without gigs.
export const ArtistGigs = ({ artistId }) => {
  const classes = useStyles()
  const translate = useTranslate()
  const show = useSelector((state) => state.settings.showLiveGigs !== false)
  const data = useGigs()
  const gigs = data && show ? filterGigs(data, { where: 'all', artistId }) : []
  if (gigs.length === 0) return null

  return (
    <div className={classes.root}>
      <Typography variant="h6">
        {translate('resources.gigs.upcoming')}
      </Typography>
      {gigs.slice(0, MAX_ROWS).map((g) => (
        <GigRow key={g.id} gig={g} />
      ))}
      <div className={classes.footer}>
        <JamBaseCredit />
        {gigs.length > MAX_ROWS && (
          <Link component={RouterLink} to={`/gigs?artist=${artistId}`}>
            {translate('resources.gigs.seeAll', { count: gigs.length })}
          </Link>
        )}
      </div>
    </div>
  )
}

ArtistGigs.propTypes = {
  artistId: PropTypes.string.isRequired,
}
