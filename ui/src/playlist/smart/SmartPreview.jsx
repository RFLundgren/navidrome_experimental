import React, { useEffect, useState } from 'react'
import PropTypes from 'prop-types'
import {
  CircularProgress,
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableRow,
  Typography,
} from '@material-ui/core'
import { makeStyles } from '@material-ui/core/styles'
import { useTranslate } from 'react-admin'
import { useDirectDataProvider } from '../../dataProvider'
import { formatDuration } from '../../utils'

const useStyles = makeStyles((theme) => ({
  root: { marginTop: theme.spacing(1) },
  header: { display: 'flex', alignItems: 'center', gap: theme.spacing(1) },
  table: { maxHeight: 360, overflowY: 'auto', marginTop: theme.spacing(1) },
}))

// SmartPreview shows which songs the rules match. rules is null while they are incomplete.
export const SmartPreview = ({ rules, delay = 500 }) => {
  const classes = useStyles()
  const translate = useTranslate()
  const dataProvider = useDirectDataProvider()
  const [result, setResult] = useState(null)
  const [error, setError] = useState(null)
  const [loading, setLoading] = useState(false)
  const key = rules ? JSON.stringify(rules) : null

  useEffect(() => {
    if (!key) {
      setResult(null)
      setError(null)
      return undefined
    }
    let cancelled = false
    const timer = setTimeout(() => {
      setLoading(true)
      dataProvider
        .previewSmartPlaylist(JSON.parse(key))
        .then(({ data: json }) => {
          if (cancelled) return
          setResult(json)
          setError(null)
        })
        .catch((e) => {
          if (cancelled) return
          setResult(null)
          setError(e?.body || e?.message || String(e))
        })
        .finally(() => !cancelled && setLoading(false))
    }, delay)
    return () => {
      cancelled = true
      clearTimeout(timer)
    }
  }, [key, delay, dataProvider])

  return (
    <div className={classes.root} data-testid="smart-preview">
      <div className={classes.header}>
        <Typography variant="subtitle2">
          {translate('resources.playlist.smart.labels.preview')}
        </Typography>
        {loading && <CircularProgress size={16} />}
      </div>
      {!rules && (
        <Typography variant="body2" color="textSecondary">
          {translate('resources.playlist.smart.labels.previewIncomplete')}
        </Typography>
      )}
      {rules && error && (
        <Typography variant="body2" color="error">
          {translate('resources.playlist.smart.errors.preview', {
            error: String(error),
          })}
        </Typography>
      )}
      {rules && result && (
        <>
          <Typography variant="body2">
            {translate('resources.playlist.smart.labels.matches', {
              smart_count: result.count,
            })}
            {result.count > result.tracks.length && result.tracks.length > 0
              ? ' ' +
                translate('resources.playlist.smart.labels.showingFirst', {
                  smart_count: result.tracks.length,
                })
              : ''}
          </Typography>
          {result.tracks.length > 0 && (
            <div className={classes.table}>
              <Table size="small" stickyHeader>
                <TableHead>
                  <TableRow>
                    <TableCell>
                      {translate('resources.song.fields.title')}
                    </TableCell>
                    <TableCell>
                      {translate('resources.song.fields.artist')}
                    </TableCell>
                    <TableCell>
                      {translate('resources.song.fields.album')}
                    </TableCell>
                    <TableCell>
                      {translate('resources.song.fields.year')}
                    </TableCell>
                    <TableCell align="right">
                      {translate('resources.song.fields.duration')}
                    </TableCell>
                  </TableRow>
                </TableHead>
                <TableBody>
                  {result.tracks.map((t) => (
                    <TableRow key={t.id}>
                      <TableCell>{t.title}</TableCell>
                      <TableCell>{t.artist}</TableCell>
                      <TableCell>{t.album}</TableCell>
                      <TableCell>{t.year || ''}</TableCell>
                      <TableCell align="right">
                        {formatDuration(t.duration)}
                      </TableCell>
                    </TableRow>
                  ))}
                </TableBody>
              </Table>
            </div>
          )}
        </>
      )}
    </div>
  )
}

SmartPreview.propTypes = {
  rules: PropTypes.object,
  delay: PropTypes.number,
}
