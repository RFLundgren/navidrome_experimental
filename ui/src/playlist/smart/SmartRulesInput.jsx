import React, { useEffect, useState } from 'react'
import PropTypes from 'prop-types'
import {
  FormControlLabel,
  Switch,
  TextField,
  Typography,
} from '@material-ui/core'
import { makeStyles } from '@material-ui/core/styles'
import { useInput, useTranslate } from 'react-admin'
import { SmartRulesEditor } from './SmartRulesEditor'
import { SmartPreview } from './SmartPreview'
import {
  DEFAULT_RULES,
  fromCriteria,
  toCriteria,
  validateRules,
} from './smartRules'

const useStyles = makeStyles((theme) => ({
  root: { width: '100%', maxWidth: 1000, marginBottom: theme.spacing(2) },
  title: { marginTop: theme.spacing(1) },
  json: { fontFamily: 'monospace', width: '100%' },
}))

// SmartRulesInput is the form input for a playlist's "rules": the point-and-click editor, a
// text view of the same rules, and a live preview of the songs they match.
export const SmartRulesInput = ({ source = 'rules', ...props }) => {
  const classes = useStyles()
  const translate = useTranslate()
  const {
    input: { value, onChange },
  } = useInput({ source, validate: validateRules, ...props })
  const [state, setState] = useState(() => fromCriteria(value || DEFAULT_RULES))
  const [asText, setAsText] = useState(false)
  const [text, setText] = useState('')
  const [textError, setTextError] = useState(null)

  // A new smart playlist starts with the default rules, so put them in the form straight away
  useEffect(() => {
    if (!value) onChange(toCriteria(state))
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [])

  const update = (next) => {
    setState(next)
    onChange(toCriteria(next))
  }

  const toggleText = (on) => {
    if (on) {
      setText(JSON.stringify(toCriteria(state), null, 2))
      setTextError(null)
    }
    setAsText(on)
  }

  const onText = (e) => {
    setText(e.target.value)
    try {
      const parsed = JSON.parse(e.target.value)
      if (!parsed || typeof parsed !== 'object' || Array.isArray(parsed)) {
        throw new Error('not an object')
      }
      const next = fromCriteria(parsed)
      setState(next)
      onChange(toCriteria(next))
      setTextError(null)
    } catch {
      setTextError(translate('resources.playlist.smart.errors.badJson'))
    }
  }

  const rules = toCriteria(state)
  const complete = !textError && !validateRules(rules)

  return (
    <div className={classes.root} data-testid="smart-rules-input">
      <Typography variant="subtitle1" className={classes.title}>
        {translate('resources.playlist.smart.labels.rules')}
      </Typography>
      <FormControlLabel
        control={
          <Switch
            size="small"
            checked={asText}
            onChange={(e) => toggleText(e.target.checked)}
          />
        }
        label={translate('resources.playlist.smart.labels.editAsText')}
      />
      {asText ? (
        <TextField
          variant="outlined"
          multiline
          minRows={8}
          className={classes.json}
          InputProps={{ classes: { input: classes.json } }}
          value={text}
          onChange={onText}
          error={Boolean(textError)}
          helperText={
            textError || translate('resources.playlist.smart.labels.textHelp')
          }
        />
      ) : (
        <SmartRulesEditor state={state} onChange={update} />
      )}
      <SmartPreview rules={complete ? rules : null} />
    </div>
  )
}

SmartRulesInput.propTypes = {
  source: PropTypes.string,
}
