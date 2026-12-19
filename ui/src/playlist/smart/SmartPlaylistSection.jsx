import React, { useState } from 'react'
import { FormControlLabel, Switch, Typography } from '@material-ui/core'
import { useForm } from 'react-final-form'
import { useTranslate } from 'react-admin'
import { SmartRulesInput } from './SmartRulesInput'

// SmartPlaylistSection is the "Smart playlist" switch on the create form. Turned on, it shows the
// rules editor; turned off, it takes the rules out of the form so a normal playlist is created.
export const SmartPlaylistSection = () => {
  const translate = useTranslate()
  const form = useForm()
  const [smart, setSmart] = useState(false)

  const toggle = (on) => {
    setSmart(on)
    if (!on) form.change('rules', undefined)
  }

  return (
    <div style={{ width: '100%' }}>
      <FormControlLabel
        control={
          <Switch
            checked={smart}
            onChange={(e) => toggle(e.target.checked)}
            color="primary"
            inputProps={{
              'aria-label': translate(
                'resources.playlist.smart.labels.smartPlaylist',
              ),
            }}
          />
        }
        label={translate('resources.playlist.smart.labels.smartPlaylist')}
      />
      <Typography variant="body2" color="textSecondary">
        {translate('resources.playlist.smart.labels.smartHelp')}
      </Typography>
      {smart && <SmartRulesInput source="rules" />}
    </div>
  )
}
