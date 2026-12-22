import React, { useState } from 'react'
import PropTypes from 'prop-types'
import { useSelector } from 'react-redux'
import { useLocale, useTranslate } from 'react-admin'
import { Link, Typography } from '@material-ui/core'
import { makeStyles } from '@material-ui/core/styles'
import AlbumIcon from '@material-ui/icons/Album'
import { useReleases } from './useReleases'
import {
  formatPartialDate,
  latestFor,
  musicBrainzLink,
  withRoles,
} from './bandNews'

const COVER = 130

const useStyles = makeStyles(
  (theme) => ({
    root: { padding: theme.spacing(1, 2), maxWidth: 960 },
    releases: {
      display: 'flex',
      flexWrap: 'wrap',
      gap: theme.spacing(2),
      padding: theme.spacing(1, 0),
    },
    release: { width: COVER },
    cover: {
      position: 'relative',
      width: COVER,
      height: COVER,
      display: 'flex',
      alignItems: 'center',
      justifyContent: 'center',
      overflow: 'hidden',
      borderRadius: theme.shape.borderRadius,
      backgroundColor: theme.palette.action.hover,
      color: theme.palette.text.secondary,
    },
    image: { width: '100%', height: '100%', objectFit: 'cover' },
    badge: {
      position: 'absolute',
      left: 6,
      bottom: 6,
      padding: '1px 6px',
      borderRadius: 4,
      fontSize: '0.7rem',
      backgroundColor: theme.palette.primary.main,
      color: theme.palette.primary.contrastText,
    },
    title: { fontWeight: 600, marginTop: theme.spacing(0.5) },
    small: { fontSize: '0.8rem', color: theme.palette.text.secondary },
    lineup: { padding: theme.spacing(1, 0) },
    change: { display: 'flex', flexWrap: 'wrap', padding: '2px 0' },
    when: { width: 170, color: theme.palette.text.secondary },
    members: { margin: theme.spacing(1, 0) },
  }),
  { name: 'NDArtistLatest' },
)

const Release = ({ release }) => {
  const classes = useStyles()
  const translate = useTranslate()
  const locale = useLocale()
  // The Cover Art Archive answers 404 when it has no cover.
  const [noCover, setNoCover] = useState(!release.coverArtUrl)
  const badge = release.upcoming ? 'upcoming' : release.owned ? 'owned' : null
  const kind = [release.type, ...(release.secondaryTypes || [])]
    .filter(Boolean)
    .join(' · ')

  return (
    <Link
      className={classes.release}
      href={musicBrainzLink(release.musicBrainzUrl)}
      target="_blank"
      rel="noopener noreferrer"
      color="inherit"
      title={release.title}
    >
      <div className={classes.cover}>
        {noCover ? (
          <AlbumIcon fontSize="large" />
        ) : (
          <img
            className={classes.image}
            src={release.coverArtUrl}
            alt=""
            loading="lazy"
            referrerPolicy="no-referrer"
            onError={() => setNoCover(true)}
          />
        )}
        {badge && (
          <span className={classes.badge}>
            {translate(`resources.bandNews.${badge}`)}
          </span>
        )}
      </div>
      <Typography className={classes.title} variant="body2" noWrap>
        {release.title}
      </Typography>
      <div className={classes.small}>
        {formatPartialDate(release.releaseDate, locale)}
      </div>
      <div className={classes.small}>{kind}</div>
    </Link>
  )
}

Release.propTypes = {
  release: PropTypes.object.isRequired,
}

// The artist's announced and new releases, and who joined or left the band. Renders nothing
// without the New Releases plugin or without news.
export const ArtistLatest = ({ artistId }) => {
  const classes = useStyles()
  const translate = useTranslate()
  const locale = useLocale()
  const show = useSelector((state) => state.settings.showBandNews !== false)
  const data = useReleases()
  if (!data || !show) return null
  const { releases, changes, members, lineupUrl } = latestFor(data, artistId)
  if (releases.length === 0 && changes.length === 0) return null

  return (
    <div className={classes.root}>
      <Typography variant="h6">
        {translate('resources.bandNews.latest')}
      </Typography>
      {releases.length > 0 && (
        <div className={classes.releases}>
          {releases.map((r) => (
            <Release key={r.releaseGroupMbid} release={r} />
          ))}
        </div>
      )}
      {changes.length > 0 && (
        <div className={classes.lineup}>
          <Typography variant="subtitle1">
            {translate('resources.bandNews.lineup')}
          </Typography>
          {changes.map((c, i) => (
            <div key={i} className={classes.change}>
              <span className={classes.when}>
                {translate(`resources.bandNews.${c.kind}`, {
                  date: formatPartialDate(c.date, locale),
                })}
              </span>
              <span>
                {c.kind === 'disbanded'
                  ? translate('resources.bandNews.band')
                  : withRoles(c)}
              </span>
            </div>
          ))}
          {members.length > 0 && (
            <div className={`${classes.small} ${classes.members}`}>
              {translate('resources.bandNews.members', {
                names: members.map(withRoles).join(', '),
              })}
            </div>
          )}
          {lineupUrl && (
            <Link
              href={lineupUrl}
              target="_blank"
              rel="noopener noreferrer"
              variant="caption"
              color="textSecondary"
            >
              {translate('resources.bandNews.allMembers')}
            </Link>
          )}
        </div>
      )}
    </div>
  )
}

ArtistLatest.propTypes = {
  artistId: PropTypes.string.isRequired,
}
