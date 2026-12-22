import React, { useCallback, useEffect, useMemo, useRef, useState } from 'react'
import PropTypes from 'prop-types'
import { useDispatch, useSelector } from 'react-redux'
import { useTranslate } from 'react-admin'
import {
  ButtonBase,
  CircularProgress,
  Drawer,
  IconButton,
  Typography,
} from '@material-ui/core'
import { makeStyles } from '@material-ui/core/styles'
import CloseIcon from '@material-ui/icons/Close'
import subsonic from '../subsonic'
import { closeLyricsPanel } from '../actions'
import {
  activeLineIndex,
  lineTimeMs,
  pickLyrics,
  startedWords,
  wordsByLine,
} from './lyricsUtils'

// Subsonic's "data not found", e.g. for a podcast episode, which has no lyrics
const NOT_FOUND = 70

const useStyles = makeStyles(
  (theme) => ({
    paper: {
      width: 360,
      // Leave the player bar usable underneath
      height: 'calc(100% - 80px)',
      [theme.breakpoints.down('xs')]: {
        width: '100%',
        height: '100%',
      },
    },
    header: {
      display: 'flex',
      alignItems: 'center',
      justifyContent: 'space-between',
      padding: theme.spacing(1, 1, 1, 2),
      borderBottom: `1px solid ${theme.palette.divider}`,
    },
    body: {
      flex: 1,
      overflowY: 'auto',
      padding: theme.spacing(2, 1),
    },
    message: {
      textAlign: 'center',
      padding: theme.spacing(4, 2),
    },
    line: {
      display: 'block',
      width: '100%',
      textAlign: 'center',
      padding: theme.spacing(0.75, 1),
      whiteSpace: 'pre-wrap',
      color: theme.palette.text.primary,
    },
    timedLine: {
      opacity: 0.5,
      borderRadius: theme.shape.borderRadius,
      '&:hover, &:focus-visible': {
        opacity: 0.85,
        backgroundColor: theme.palette.action.hover,
      },
    },
    word: {
      opacity: 0.45,
      transition: 'opacity 150ms linear',
    },
    sungWord: { opacity: 1 },
    activeLine: {
      opacity: 1,
      fontWeight: 700,
      fontSize: '1.15rem',
      '&:hover, &:focus-visible': { opacity: 1 },
    },
  }),
  { name: 'NDLyricsPanel' },
)

// Fetches the same lyrics other Subsonic clients get: embedded, sidecar files and
// plugins, in the order set by the server's LyricsPriority.
const useLyrics = (trackId) => {
  const [result, setResult] = useState(null)

  useEffect(() => {
    if (!trackId) return undefined
    let cancelled = false
    subsonic
      .getLyricsBySongId(trackId)
      .then(({ json }) => {
        const response = json['subsonic-response']
        if (response.status !== 'ok' && response.error?.code !== NOT_FOUND) {
          throw new Error(response.error?.message)
        }
        const lyrics = pickLyrics(response.lyricsList?.structuredLyrics)
        if (!cancelled) setResult({ trackId, lyrics })
      })
      .catch(() => !cancelled && setResult({ trackId, failed: true }))
    return () => {
      cancelled = true
    }
  }, [trackId])

  return result?.trackId === trackId ? result : null
}

const useActiveLine = (audioInstance, lyrics) => {
  const [active, setActive] = useState(-1)

  useEffect(() => {
    if (!audioInstance || !lyrics?.synced) return undefined
    const update = () =>
      setActive(activeLineIndex(lyrics, audioInstance.currentTime * 1000))
    update()
    audioInstance.addEventListener('timeupdate', update)
    return () => audioInstance.removeEventListener('timeupdate', update)
  }, [audioInstance, lyrics])

  return active
}

// The active line of word-timed lyrics, lit up word by word. "timeupdate" only fires a few times a
// second, too coarse for words, so this follows the player on every frame.
const ActiveWords = ({ words, audioInstance }) => {
  const classes = useStyles()
  const [started, setStarted] = useState([])

  useEffect(() => {
    let frame
    const update = () => {
      const now = startedWords(words, audioInstance.currentTime * 1000)
      setStarted((before) =>
        before.length === now.length && before.every((b, i) => b === now[i])
          ? before
          : now,
      )
      frame = requestAnimationFrame(update)
    }
    update()
    return () => cancelAnimationFrame(frame)
  }, [words, audioInstance])

  return (
    <span>
      {words.map((word, i) => (
        <span
          key={i}
          className={`${classes.word} ${started[i] ? classes.sungWord : ''}`}
          data-sung={started[i] ? 'true' : undefined}
        >
          {word.text}
        </span>
      ))}
    </span>
  )
}

ActiveWords.propTypes = {
  words: PropTypes.array.isRequired,
  audioInstance: PropTypes.object.isRequired,
}

const LyricsBody = ({ trackId, audioInstance }) => {
  const classes = useStyles()
  const translate = useTranslate()
  const result = useLyrics(trackId)
  const lyrics = result?.lyrics
  const active = useActiveLine(audioInstance, lyrics)
  const activeRef = useRef(null)
  const words = useMemo(() => wordsByLine(lyrics), [lyrics])

  useEffect(() => {
    activeRef.current?.scrollIntoView?.({
      block: 'center',
      behavior: 'smooth',
    })
  }, [active])

  const seekTo = useCallback(
    (line) => {
      if (audioInstance) {
        audioInstance.currentTime = lineTimeMs(lyrics, line) / 1000
      }
    },
    [audioInstance, lyrics],
  )

  const message = (key) => (
    <Typography className={classes.message} color="textSecondary">
      {translate(key)}
    </Typography>
  )

  if (!trackId) return message('lyrics.empty')
  if (!result) {
    return (
      <div className={classes.message}>
        <CircularProgress size={24} />
      </div>
    )
  }
  if (result.failed) return message('lyrics.error')
  if (!lyrics) return message('lyrics.empty')

  return lyrics.line.map((line, i) =>
    lyrics.synced ? (
      <ButtonBase
        key={i}
        ref={i === active ? activeRef : undefined}
        className={`${classes.line} ${classes.timedLine} ${
          i === active ? classes.activeLine : ''
        }`}
        aria-current={i === active ? 'true' : undefined}
        onClick={() => seekTo(line)}
      >
        {i === active && words[i] ? (
          <ActiveWords words={words[i]} audioInstance={audioInstance} />
        ) : (
          line.value || ' '
        )}
      </ButtonBase>
    ) : (
      <Typography key={i} className={classes.line}>
        {line.value || ' '}
      </Typography>
    ),
  )
}

LyricsBody.propTypes = {
  trackId: PropTypes.string,
  audioInstance: PropTypes.object,
}

export const LyricsPanel = ({ trackId, isRadio, audioInstance }) => {
  const classes = useStyles()
  const translate = useTranslate()
  const dispatch = useDispatch()
  const open = useSelector((state) => state.lyrics?.open)

  if (!open) return null

  return (
    <Drawer
      anchor="right"
      variant="persistent"
      open
      classes={{ paper: classes.paper }}
    >
      <div className={classes.header}>
        <Typography variant="h6">{translate('lyrics.title')}</Typography>
        <IconButton
          aria-label={translate('ra.action.close')}
          onClick={() => dispatch(closeLyricsPanel())}
        >
          <CloseIcon />
        </IconButton>
      </div>
      <div className={classes.body}>
        {/* The key resets the highlight and scroll position for each song */}
        <LyricsBody
          key={trackId}
          trackId={isRadio ? undefined : trackId}
          audioInstance={audioInstance}
        />
      </div>
    </Drawer>
  )
}

LyricsPanel.propTypes = {
  trackId: PropTypes.string,
  isRadio: PropTypes.bool,
  audioInstance: PropTypes.object,
}
