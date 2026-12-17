import React from 'react'
import PropTypes from 'prop-types'
import { TextField } from '@material-ui/core'
import { Autocomplete } from '@material-ui/lab'
import { useInput, useTranslate } from 'react-admin'
import { groupError } from './playlistGroups'
import { useOwnGroups } from './useOwnGroups'

// Free-text group field with the user's existing groups as suggestions.
// Controlled by value/onChange so it works in plain dialogs.
export const GroupInput = ({
  value,
  onChange,
  disabled,
  autoFocus,
  variant,
  label,
  fullWidth,
  margin,
}) => {
  const translate = useTranslate()
  const groups = useOwnGroups()
  const errorKey = groupError(value)
  return (
    <Autocomplete
      freeSolo
      disabled={disabled}
      options={groups}
      inputValue={value || ''}
      // 'reset' is the control re-syncing its text to the value (it fires on
      // mount too, which would wipe a default group), so only real edits count
      onInputChange={(_, next, reason) => {
        if (reason !== 'reset') onChange(next || '')
      }}
      onChange={(_, next) => onChange(typeof next === 'string' ? next : '')}
      fullWidth={fullWidth}
      renderInput={(params) => (
        <TextField
          {...params}
          autoFocus={autoFocus}
          variant={variant}
          margin={margin}
          label={label || translate('resources.playlist.fields.group')}
          placeholder={translate('resources.playlist.message.noGroup')}
          error={Boolean(errorKey)}
          helperText={
            errorKey
              ? translate(errorKey, { max: 100 })
              : translate('resources.playlist.message.groupHelp')
          }
        />
      )}
    />
  )
}

GroupInput.propTypes = {
  value: PropTypes.string,
  onChange: PropTypes.func.isRequired,
  disabled: PropTypes.bool,
  autoFocus: PropTypes.bool,
  variant: PropTypes.string,
  label: PropTypes.string,
  fullWidth: PropTypes.bool,
  margin: PropTypes.string,
}

GroupInput.defaultProps = {
  variant: 'outlined',
  fullWidth: true,
}

const validateGroup = (value) => {
  const key = groupError(value)
  return key ? { message: key, args: { max: 100 } } : undefined
}

// react-admin form version, for the playlist create/edit forms
export const GroupFormInput = ({ source, ...rest }) => {
  const {
    input: { value, onChange },
  } = useInput({
    source,
    validate: validateGroup,
    parse: (v) => v ?? '',
  })
  return <GroupInput value={value} onChange={onChange} {...rest} />
}

GroupFormInput.propTypes = { source: PropTypes.string }
GroupFormInput.defaultProps = { source: 'group' }
