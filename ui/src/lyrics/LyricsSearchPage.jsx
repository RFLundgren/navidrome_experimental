import React, { useEffect, useRef, useState } from 'react'
import { Link as RouterLink } from 'react-router-dom'
import { useDispatch } from 'react-redux'
import {
  Title as RaTitle,
  useDataProvider,
  useNotify,
  useTranslate,
} from 'react-admin'
import {
  Button,
  CircularProgress,
  IconButton,
  Link,
  List,
  ListItem,
  ListItemSecondaryAction,
  ListItemText,
  TextField,
  Typography,
} from '@material-ui/core'
import PlayArrowIcon from '@material-ui/icons/PlayArrow'
import { makeStyles } from '@material-ui/core/styles'
import { Title } from '../common'
import { setTrack } from '../actions'
import subsonic from '../subsonic'

const PAGE = 25
const DEBOUNCE_MS = 350
const MIN_LENGTH = 2

const useStyles = makeStyles(
  (theme) => ({
    root: { padding: theme.spacing(2), maxWidth: 800 },
    message: { padding: theme.spacing(3, 0) },
    line: { color: theme.palette.text.primary, fontStyle: 'italic' },
  }),
  { name: 'NDLyricsSearchPage' },
)

const search = async (query, offset) => {
  const { json } = await subsonic.searchLyrics(query, PAGE, offset)
  const response = json['subsonic-response']
  if (response.status !== 'ok') throw new Error(response.error?.message)
  return response.lyricsSearchResult?.match || []
}

export const LyricsSearchPage = () => {
  const classes = useStyles()
  const translate = useTranslate()
  const dispatch = useDispatch()
  const notify = useNotify()
  const dataProvider = useDataProvider()
  const [text, setText] = useState('')
  const [result, setResult] = useState({ status: 'idle', matches: [] })
  const latest = useRef(0)

  useEffect(() => {
    const query = text.trim()
    const request = ++latest.current
    if (query.length < MIN_LENGTH) {
      setResult({ status: 'idle', matches: [] })
      return undefined
    }
    const timer = setTimeout(() => {
      setResult((r) => ({ ...r, status: 'loading' }))
      search(query, 0)
        .then((matches) => {
          if (latest.current !== request) return
          setResult({
            status: 'done',
            query,
            matches,
            more: matches.length === PAGE,
          })
        })
        .catch(() => {
          if (latest.current !== request) return
          setResult({ status: 'failed', matches: [] })
        })
    }, DEBOUNCE_MS)
    return () => clearTimeout(timer)
  }, [text])

  const showMore = () => {
    const request = latest.current
    search(result.query, result.matches.length)
      .then((matches) => {
        if (latest.current !== request) return
        setResult((r) => ({
          ...r,
          matches: [...r.matches, ...matches],
          more: matches.length === PAGE,
        }))
      })
      .catch(() => notify('lyrics.search.error', 'warning'))
  }

  const play = (id) =>
    dataProvider
      .getOne('song', { id })
      .then(({ data }) => dispatch(setTrack(data)))
      .catch(() => notify('ra.page.error', 'warning'))

  const { status, matches } = result
  return (
    <div className={classes.root}>
      <RaTitle title={<Title subTitle={translate('lyrics.search.name')} />} />
      <TextField
        autoFocus
        fullWidth
        variant="outlined"
        label={translate('lyrics.search.placeholder')}
        helperText={translate('lyrics.search.help')}
        value={text}
        onChange={(e) => setText(e.target.value)}
        InputProps={{
          endAdornment: status === 'loading' && <CircularProgress size={20} />,
        }}
      />
      {status === 'failed' && (
        <Typography className={classes.message} color="error">
          {translate('lyrics.search.error')}
        </Typography>
      )}
      {status === 'done' && matches.length === 0 && (
        <Typography className={classes.message} color="textSecondary">
          {translate('lyrics.search.none')}
        </Typography>
      )}
      <List>
        {matches.map(({ song, line }) => (
          <ListItem key={song.id} divider>
            <ListItemText
              disableTypography
              primary={
                <Typography className={classes.line}>“{line}”</Typography>
              }
              secondary={
                <Typography variant="body2" color="textSecondary">
                  {song.title}
                  {song.artist && ` · ${song.artist}`}
                  {song.albumId && (
                    <>
                      {' · '}
                      <Link
                        component={RouterLink}
                        to={`/album/${song.albumId}/show`}
                      >
                        {song.album}
                      </Link>
                    </>
                  )}
                </Typography>
              }
            />
            <ListItemSecondaryAction>
              <IconButton
                edge="end"
                aria-label={translate('lyrics.search.play', {
                  title: song.title,
                })}
                onClick={() => play(song.id)}
              >
                <PlayArrowIcon />
              </IconButton>
            </ListItemSecondaryAction>
          </ListItem>
        ))}
      </List>
      {status === 'done' && result.more && (
        <Button color="primary" onClick={showMore}>
          {translate('lyrics.search.more')}
        </Button>
      )}
    </div>
  )
}
