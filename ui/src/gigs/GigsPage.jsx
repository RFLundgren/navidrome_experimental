import React, { useState } from 'react'
import { useLocation } from 'react-router-dom'
import { Loading, Title as RaTitle, useLocale, useTranslate } from 'react-admin'
import { Button, MenuItem, TextField, Typography } from '@material-ui/core'
import { makeStyles } from '@material-ui/core/styles'
import { Title } from '../common'
import { GigRow, JamBaseCredit } from './GigRow'
import { useGigs } from './useGigs'
import {
  byMonth,
  canShowNear,
  DEFAULT_RADIUS,
  defaultWhere,
  filterGigs,
  formatDay,
  gigCountries,
  hasEurope,
  RADIUS_OPTIONS,
} from './gigs'

const PAGE = 200

const useStyles = makeStyles(
  (theme) => ({
    root: { padding: theme.spacing(1, 2, 2), maxWidth: 960 },
    filters: {
      display: 'flex',
      flexWrap: 'wrap',
      gap: theme.spacing(2),
      marginBottom: theme.spacing(2),
    },
    select: { minWidth: 180 },
    problem: {
      marginBottom: theme.spacing(2),
      color: theme.palette.error.main,
    },
    month: { marginTop: theme.spacing(2) },
    empty: { padding: theme.spacing(3, 0) },
    footer: { marginTop: theme.spacing(2) },
  }),
  { name: 'NDGigsPage' },
)

const Gigs = ({ data }) => {
  const classes = useStyles()
  const translate = useTranslate()
  const locale = useLocale()
  const artistId = new URLSearchParams(useLocation().search).get('artist')
  const countries = gigCountries(data)
  const europe = hasEurope(data)

  const [radius, setRadius] = useState(() => {
    const saved = Number(localStorage.getItem('gigsRadius'))
    return RADIUS_OPTIONS.includes(saved) ? saved : DEFAULT_RADIUS
  })
  const [where, setWhere] = useState(() => {
    if (artistId) return 'all'
    const saved = localStorage.getItem('gigsWhere')
    const valid =
      saved === 'all' ||
      (saved === 'europe' && europe) ||
      (saved === 'near' && canShowNear(data.home)) ||
      countries.some((c) => c.code === saved)
    return valid ? saved : defaultWhere(data, radius)
  })
  const [search, setSearch] = useState('')
  const [shown, setShown] = useState(PAGE)

  const changeWhere = (value) => {
    localStorage.setItem('gigsWhere', value)
    setWhere(value)
    setShown(PAGE)
  }
  const changeRadius = (value) => {
    localStorage.setItem('gigsRadius', value)
    setRadius(value)
    setShown(PAGE)
  }

  const gigs = filterGigs(data, { where, radius, search, artistId })
  const waiting = data.stats?.artistsWaiting || 0

  return (
    <div className={classes.root}>
      <div className={classes.filters}>
        <TextField
          select
          className={classes.select}
          label={translate('resources.gigs.where')}
          value={where}
          onChange={(e) => changeWhere(e.target.value)}
        >
          {canShowNear(data.home) && (
            <MenuItem value="near">
              {translate('resources.gigs.near', { city: data.home.city })}
            </MenuItem>
          )}
          <MenuItem value="all">{translate('resources.gigs.all')}</MenuItem>
          {europe && (
            <MenuItem value="europe">
              {translate('resources.gigs.europe')}
            </MenuItem>
          )}
          {countries.map((c) => (
            <MenuItem key={c.code} value={c.code}>
              {c.name}
            </MenuItem>
          ))}
        </TextField>
        {where === 'near' && (
          <TextField
            select
            label={translate('resources.gigs.within')}
            value={radius}
            onChange={(e) => changeRadius(e.target.value)}
          >
            {RADIUS_OPTIONS.map((r) => (
              <MenuItem key={r} value={r}>{`${r} km`}</MenuItem>
            ))}
          </TextField>
        )}
        <TextField
          label={translate('resources.gigs.search')}
          value={search}
          onChange={(e) => {
            setSearch(e.target.value)
            setShown(PAGE)
          }}
        />
      </div>
      {data.problem && (
        <Typography variant="body2" className={classes.problem}>
          {translate(`resources.gigs.problem.${data.problem}`, {
            _: translate('resources.gigs.problem.unreachable'),
          })}
        </Typography>
      )}
      {gigs.length === 0 && (
        <div className={classes.empty}>
          <Typography gutterBottom>
            {translate(
              data.gigs.length || !waiting
                ? 'resources.gigs.noneHere'
                : 'resources.gigs.waiting',
            )}
          </Typography>
          {where !== 'all' && data.gigs.length > 0 && (
            <Button color="primary" onClick={() => changeWhere('all')}>
              {translate('resources.gigs.showAll')}
            </Button>
          )}
        </div>
      )}
      {byMonth(gigs.slice(0, shown)).map(({ month, gigs: list }) => (
        <div key={month} className={classes.month}>
          <Typography variant="h6">
            {formatDay(
              `${month}-01`,
              { month: 'long', year: 'numeric' },
              locale,
            )}
          </Typography>
          {list.map((g) => (
            <GigRow key={g.id} gig={g} />
          ))}
        </div>
      ))}
      {gigs.length > shown && (
        <Button color="primary" onClick={() => setShown(shown + PAGE)}>
          {translate('resources.gigs.more')}
        </Button>
      )}
      <div className={classes.footer}>
        <JamBaseCredit />
      </div>
    </div>
  )
}

export const GigsPage = () => {
  const translate = useTranslate()
  const classes = useStyles()
  const data = useGigs()

  if (data === undefined) return <Loading />
  return (
    <>
      <RaTitle title={<Title subTitle={translate('resources.gigs.name')} />} />
      {data ? (
        <Gigs data={data} />
      ) : (
        <Typography className={classes.root}>
          {translate('resources.gigs.noPlugin')}
        </Typography>
      )}
    </>
  )
}
