import React, { useState } from 'react'
import PropTypes from 'prop-types'
import {
  Box,
  Button,
  IconButton,
  InputAdornment,
  MenuItem,
  Paper,
  TextField,
  Tooltip,
  Typography,
} from '@material-ui/core'
import { makeStyles } from '@material-ui/core/styles'
import AddIcon from '@material-ui/icons/Add'
import PlaylistAddIcon from '@material-ui/icons/PlaylistAdd'
import DeleteIcon from '@material-ui/icons/DeleteOutline'
import { useGetList, useTranslate } from 'react-admin'
import {
  FIELDS,
  FIELD_TYPES,
  SORT_FIELDS,
  changeField,
  changeOp,
  fieldType,
  newGroup,
  newRule,
  ruleError,
} from './smartRules'

const useStyles = makeStyles((theme) => ({
  group: {
    padding: theme.spacing(1, 1.5),
    marginBottom: theme.spacing(1),
    borderLeft: `3px solid ${theme.palette.primary.main}`,
  },
  nested: {
    background: theme.palette.action.hover,
  },
  row: {
    display: 'flex',
    flexWrap: 'wrap',
    alignItems: 'flex-start',
    gap: theme.spacing(1),
    marginBottom: theme.spacing(1),
  },
  field: { minWidth: 170 },
  op: { minWidth: 160 },
  value: { minWidth: 200, flex: '1 1 200px', maxWidth: 360 },
  small: { width: 140 },
  raw: { flex: '1 1 400px', fontFamily: 'monospace' },
  header: {
    display: 'flex',
    alignItems: 'center',
    gap: theme.spacing(1),
    marginBottom: theme.spacing(1),
  },
  actions: { display: 'flex', gap: theme.spacing(1), flexWrap: 'wrap' },
}))

const fieldLabel = (translate, name) =>
  translate(`resources.playlist.smart.fields.${name}`, { _: name })

const opLabel = (translate, op) =>
  translate(`resources.playlist.smart.ops.${op}`, { _: op })

const useOwnPlaylists = () => {
  const { data, ids } = useGetList(
    'playlist',
    { page: 1, perPage: 1000 },
    { field: 'name', order: 'ASC' },
    {},
  )
  return (ids || []).map((id) => data[id]).filter(Boolean)
}

const ValueInput = ({ rule, onChange, classes, translate, playlists }) => {
  const type = fieldType(rule.field)
  const err = ruleError(rule)
  const common = { variant: 'outlined', size: 'small', margin: 'dense' }
  const errorProps = (blank) =>
    err && blank ? { error: true, helperText: translate(err) } : {}

  if (type === 'playlist') {
    return (
      <TextField
        select
        {...common}
        className={classes.value}
        label={translate('resources.playlist.smart.labels.playlist')}
        value={rule.value || ''}
        onChange={(e) => onChange({ ...rule, value: e.target.value })}
        {...errorProps(!rule.value)}
      >
        {playlists.map((p) => (
          <MenuItem key={p.id} value={p.id}>
            {p.name}
          </MenuItem>
        ))}
      </TextField>
    )
  }
  if (type === 'boolean') {
    return (
      <TextField
        select
        {...common}
        className={classes.small}
        value={rule.value ? 'true' : 'false'}
        onChange={(e) =>
          onChange({ ...rule, value: e.target.value === 'true' })
        }
      >
        <MenuItem value="true">
          {translate('resources.playlist.smart.labels.yes')}
        </MenuItem>
        <MenuItem value="false">
          {translate('resources.playlist.smart.labels.no')}
        </MenuItem>
      </TextField>
    )
  }
  if (rule.op === 'inTheRange') {
    const inputType = type === 'date' ? 'date' : 'number'
    const setPart = (i, v) => {
      const next = [...rule.value]
      next[i] = v
      onChange({ ...rule, value: next })
    }
    return (
      <>
        {[0, 1].map((i) => (
          <TextField
            key={i}
            {...common}
            type={inputType}
            className={classes.small}
            InputLabelProps={{ shrink: true }}
            label={translate(
              i === 0
                ? 'resources.playlist.smart.labels.from'
                : 'resources.playlist.smart.labels.to',
            )}
            value={rule.value[i] ?? ''}
            onChange={(e) => setPart(i, e.target.value)}
            {...errorProps(rule.value[i] === '' || rule.value[i] === undefined)}
          />
        ))}
      </>
    )
  }
  if (rule.op === 'inTheLast' || rule.op === 'notInTheLast') {
    return (
      <TextField
        {...common}
        type="number"
        className={classes.small}
        value={rule.value}
        onChange={(e) => onChange({ ...rule, value: e.target.value })}
        InputProps={{
          endAdornment: (
            <InputAdornment position="end">
              {translate('resources.playlist.smart.labels.days')}
            </InputAdornment>
          ),
        }}
        {...errorProps(true)}
      />
    )
  }
  if (type === 'date') {
    return (
      <TextField
        {...common}
        type="date"
        className={classes.value}
        InputLabelProps={{ shrink: true }}
        value={rule.value}
        onChange={(e) => onChange({ ...rule, value: e.target.value })}
        {...errorProps(true)}
      />
    )
  }
  return (
    <TextField
      {...common}
      type={type === 'number' ? 'number' : 'text'}
      className={classes.value}
      value={rule.value}
      placeholder={
        rule.field === 'duration'
          ? translate('resources.playlist.smart.labels.seconds')
          : rule.field.endsWith('rating')
            ? '0 - 5'
            : undefined
      }
      onChange={(e) => onChange({ ...rule, value: e.target.value })}
      {...errorProps(true)}
    />
  )
}

const RawRule = ({ rule, onChange, onRemove, classes, translate }) => {
  const [text, setText] = useState(() => JSON.stringify(rule.json))
  const [bad, setBad] = useState(false)
  return (
    <div className={classes.row}>
      <TextField
        variant="outlined"
        size="small"
        margin="dense"
        multiline
        className={classes.raw}
        label={translate('resources.playlist.smart.labels.customRule')}
        helperText={
          bad
            ? translate('resources.playlist.smart.errors.badJson')
            : translate('resources.playlist.smart.labels.customRuleHelp')
        }
        error={bad}
        value={text}
        onChange={(e) => {
          setText(e.target.value)
          try {
            onChange({ ...rule, json: JSON.parse(e.target.value) })
            setBad(false)
          } catch {
            setBad(true)
          }
        }}
      />
      <Tooltip title={translate('resources.playlist.smart.actions.removeRule')}>
        <IconButton size="small" onClick={onRemove} aria-label="remove rule">
          <DeleteIcon />
        </IconButton>
      </Tooltip>
    </div>
  )
}

const RuleRow = ({
  rule,
  onChange,
  onRemove,
  classes,
  translate,
  playlists,
}) => {
  const type = fieldType(rule.field)
  return (
    <div className={classes.row} data-testid="smart-rule">
      <TextField
        select
        variant="outlined"
        size="small"
        margin="dense"
        className={classes.field}
        value={rule.field}
        onChange={(e) => onChange(changeField(rule, e.target.value))}
        inputProps={{
          'aria-label': translate('resources.playlist.smart.labels.field'),
        }}
      >
        {FIELDS.map((f) => (
          <MenuItem key={f.name} value={f.name}>
            {fieldLabel(translate, f.name)}
          </MenuItem>
        ))}
      </TextField>
      <TextField
        select
        variant="outlined"
        size="small"
        margin="dense"
        className={classes.op}
        value={rule.op}
        onChange={(e) => onChange(changeOp(rule, e.target.value))}
        inputProps={{
          'aria-label': translate('resources.playlist.smart.labels.condition'),
        }}
      >
        {FIELD_TYPES[type].map((op) => (
          <MenuItem key={op} value={op}>
            {opLabel(translate, op)}
          </MenuItem>
        ))}
      </TextField>
      <ValueInput
        rule={rule}
        onChange={onChange}
        classes={classes}
        translate={translate}
        playlists={playlists}
      />
      <Tooltip title={translate('resources.playlist.smart.actions.removeRule')}>
        <IconButton size="small" onClick={onRemove} aria-label="remove rule">
          <DeleteIcon />
        </IconButton>
      </Tooltip>
    </div>
  )
}

const Group = ({
  group,
  depth,
  onChange,
  onRemove,
  classes,
  translate,
  playlists,
}) => {
  const setItem = (item) =>
    onChange({
      ...group,
      items: group.items.map((child) => (child.id === item.id ? item : child)),
    })
  const dropItem = (id) =>
    onChange({ ...group, items: group.items.filter((c) => c.id !== id) })

  return (
    <Paper
      variant="outlined"
      className={`${classes.group} ${depth > 0 ? classes.nested : ''}`}
      data-testid="smart-group"
    >
      <div className={classes.header}>
        <Typography variant="body2">
          {translate('resources.playlist.smart.labels.matchPrefix')}
        </Typography>
        <TextField
          select
          variant="outlined"
          size="small"
          margin="dense"
          value={group.conj}
          onChange={(e) => onChange({ ...group, conj: e.target.value })}
          inputProps={{
            'aria-label': translate('resources.playlist.smart.labels.match'),
          }}
        >
          <MenuItem value="all">
            {translate('resources.playlist.smart.labels.all')}
          </MenuItem>
          <MenuItem value="any">
            {translate('resources.playlist.smart.labels.any')}
          </MenuItem>
        </TextField>
        <Typography variant="body2">
          {translate('resources.playlist.smart.labels.matchSuffix')}
        </Typography>
        <Box flexGrow={1} />
        {onRemove && (
          <Tooltip
            title={translate('resources.playlist.smart.actions.removeGroup')}
          >
            <IconButton
              size="small"
              onClick={onRemove}
              aria-label="remove group"
            >
              <DeleteIcon />
            </IconButton>
          </Tooltip>
        )}
      </div>
      {group.items.length === 0 && (
        <Typography variant="body2" color="error" gutterBottom>
          {translate('resources.playlist.smart.errors.emptyGroup')}
        </Typography>
      )}
      {group.items.map((item) => {
        if (item.kind === 'group') {
          return (
            <Group
              key={item.id}
              group={item}
              depth={depth + 1}
              onChange={setItem}
              onRemove={() => dropItem(item.id)}
              classes={classes}
              translate={translate}
              playlists={playlists}
            />
          )
        }
        if (item.kind === 'raw') {
          return (
            <RawRule
              key={item.id}
              rule={item}
              onChange={setItem}
              onRemove={() => dropItem(item.id)}
              classes={classes}
              translate={translate}
            />
          )
        }
        return (
          <RuleRow
            key={item.id}
            rule={item}
            onChange={setItem}
            onRemove={() => dropItem(item.id)}
            classes={classes}
            translate={translate}
            playlists={playlists}
          />
        )
      })}
      <div className={classes.actions}>
        <Button
          size="small"
          color="primary"
          startIcon={<AddIcon />}
          onClick={() =>
            onChange({ ...group, items: [...group.items, newRule()] })
          }
        >
          {translate('resources.playlist.smart.actions.addRule')}
        </Button>
        {depth < 3 && (
          <Button
            size="small"
            color="primary"
            startIcon={<PlaylistAddIcon />}
            onClick={() =>
              onChange({
                ...group,
                items: [
                  ...group.items,
                  newGroup(group.conj === 'all' ? 'any' : 'all'),
                ],
              })
            }
          >
            {translate('resources.playlist.smart.actions.addGroup')}
          </Button>
        )}
      </div>
    </Paper>
  )
}

// SmartRulesEditor edits editor state (see smartRules.js). It is fully controlled.
export const SmartRulesEditor = ({ state, onChange }) => {
  const classes = useStyles()
  const translate = useTranslate()
  const playlists = useOwnPlaylists()
  const sortKnown = !state.sort || SORT_FIELDS.includes(state.sort)

  return (
    <div>
      <Group
        group={state.root}
        depth={0}
        onChange={(root) => onChange({ ...state, root })}
        classes={classes}
        translate={translate}
        playlists={playlists}
      />
      <div className={classes.row}>
        <TextField
          select
          variant="outlined"
          size="small"
          margin="dense"
          className={classes.field}
          label={translate('resources.playlist.smart.labels.sortBy')}
          value={state.sort}
          onChange={(e) => onChange({ ...state, sort: e.target.value })}
        >
          <MenuItem value="">
            {translate('resources.playlist.smart.labels.defaultSort')}
          </MenuItem>
          {!sortKnown && <MenuItem value={state.sort}>{state.sort}</MenuItem>}
          {SORT_FIELDS.map((f) => (
            <MenuItem key={f} value={f}>
              {fieldLabel(translate, f)}
            </MenuItem>
          ))}
        </TextField>
        <TextField
          select
          variant="outlined"
          size="small"
          margin="dense"
          className={classes.op}
          label={translate('resources.playlist.smart.labels.order')}
          value={state.order || 'asc'}
          disabled={!state.sort || state.sort === 'random'}
          onChange={(e) => onChange({ ...state, order: e.target.value })}
        >
          <MenuItem value="asc">
            {translate('resources.playlist.smart.labels.asc')}
          </MenuItem>
          <MenuItem value="desc">
            {translate('resources.playlist.smart.labels.desc')}
          </MenuItem>
        </TextField>
        <TextField
          variant="outlined"
          size="small"
          margin="dense"
          type="number"
          className={classes.small}
          label={translate('resources.playlist.smart.labels.limit')}
          placeholder={translate('resources.playlist.smart.labels.noLimit')}
          InputLabelProps={{ shrink: true }}
          inputProps={{ min: 0 }}
          value={state.limit}
          onChange={(e) => onChange({ ...state, limit: e.target.value })}
        />
        <TextField
          select
          variant="outlined"
          size="small"
          margin="dense"
          className={classes.op}
          value={state.limitUnit}
          onChange={(e) => onChange({ ...state, limitUnit: e.target.value })}
          inputProps={{
            'aria-label': translate(
              'resources.playlist.smart.labels.limitUnit',
            ),
          }}
        >
          <MenuItem value="songs">
            {translate('resources.playlist.smart.labels.songs')}
          </MenuItem>
          <MenuItem value="percent">
            {translate('resources.playlist.smart.labels.percent')}
          </MenuItem>
        </TextField>
      </div>
    </div>
  )
}

SmartRulesEditor.propTypes = {
  state: PropTypes.object.isRequired,
  onChange: PropTypes.func.isRequired,
}
