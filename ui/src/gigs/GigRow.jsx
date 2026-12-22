import React from 'react'
import PropTypes from 'prop-types'
import { Link as RouterLink } from 'react-router-dom'
import { useLocale, useTranslate } from 'react-admin'
import { Button, Link } from '@material-ui/core'
import { makeStyles } from '@material-ui/core/styles'
import { formatDay, gigLink, placeOf } from './gigs'

const useStyles = makeStyles(
  (theme) => ({
    row: {
      display: 'flex',
      alignItems: 'center',
      gap: theme.spacing(2),
      padding: theme.spacing(1, 0),
      borderBottom: `1px solid ${theme.palette.divider}`,
    },
    date: {
      width: 56,
      flexShrink: 0,
      textAlign: 'center',
      lineHeight: 1.2,
    },
    day: { fontSize: '1.3rem', fontWeight: 600 },
    small: { fontSize: '0.75rem', color: theme.palette.text.secondary },
    main: { flexGrow: 1, minWidth: 0 },
    artists: { fontWeight: 600 },
    place: { fontSize: '0.875rem', color: theme.palette.text.secondary },
    status: { color: theme.palette.error.main, fontSize: '0.8rem' },
    tickets: { flexShrink: 0 },
  }),
  { name: 'NDGigRow' },
)

export const GigRow = ({ gig }) => {
  const classes = useStyles()
  const translate = useTranslate()
  const locale = useLocale()
  const link = gigLink(gig)
  const day = (options) => formatDay(gig.date, options, locale)

  return (
    <div className={classes.row}>
      <div className={classes.date}>
        <div className={classes.small}>{day({ weekday: 'short' })}</div>
        <div className={classes.day}>{day({ day: 'numeric' })}</div>
        <div className={classes.small}>{day({ month: 'short' })}</div>
      </div>
      <div className={classes.main}>
        <div className={classes.artists}>
          {(gig.artists || []).map((a, i) => (
            <React.Fragment key={a.artistId}>
              {i > 0 && ', '}
              <Link component={RouterLink} to={`/artist/${a.artistId}/show`}>
                {a.artistName}
              </Link>
            </React.Fragment>
          ))}
        </div>
        {gig.festival && <div>{gig.festival}</div>}
        <div className={classes.place}>
          {[placeOf(gig), gig.time].filter(Boolean).join(' · ')}
        </div>
        {gig.status && (
          <div className={classes.status}>
            {translate(`resources.gigs.status.${gig.status}`, {
              _: gig.status,
            })}
          </div>
        )}
      </div>
      {link && (
        <Button
          className={classes.tickets}
          size="small"
          color="primary"
          variant="outlined"
          href={link}
          target="_blank"
          rel="nofollow noopener noreferrer"
        >
          {translate(
            link === gig.ticketUrl
              ? 'resources.gigs.tickets'
              : 'resources.gigs.details',
          )}
        </Button>
      )}
    </div>
  )
}

GigRow.propTypes = {
  gig: PropTypes.object.isRequired,
}

// JamBase asks for this credit on every screen that shows its data.
export const JamBaseCredit = () => {
  const translate = useTranslate()
  return (
    <Link
      href="https://www.jambase.com"
      target="_blank"
      rel="nofollow noopener noreferrer"
      variant="caption"
      color="textSecondary"
    >
      {translate('resources.gigs.credit')}
    </Link>
  )
}
