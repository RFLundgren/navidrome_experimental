// Converts between a smart playlist's rules (the JSON the server stores, the same as a .nsp file) and
// the state the point-and-click editor works on. Anything the editor cannot show as a normal rule is
// kept as a "raw" rule, so opening and saving a playlist never loses part of its rules.

export const FIELD_TYPES = {
  string: ['is', 'isNot', 'contains', 'notContains', 'startsWith', 'endsWith'],
  number: ['is', 'isNot', 'gt', 'lt', 'inTheRange'],
  date: ['inTheLast', 'notInTheLast', 'before', 'after', 'inTheRange'],
  boolean: ['is'],
  playlist: ['inPlaylist', 'notInPlaylist'],
}

// The fields offered in the editor, in menu order. "playlist" is a pseudo field for the
// inPlaylist/notInPlaylist operators.
export const FIELDS = [
  { name: 'title', type: 'string' },
  { name: 'artist', type: 'string' },
  { name: 'albumartist', type: 'string' },
  { name: 'album', type: 'string' },
  { name: 'genre', type: 'string' },
  { name: 'usertag', type: 'string' },
  { name: 'composer', type: 'string' },
  { name: 'mood', type: 'string' },
  { name: 'grouping', type: 'string' },
  { name: 'releasetype', type: 'string' },
  { name: 'comment', type: 'string' },
  { name: 'filepath', type: 'string' },
  { name: 'filetype', type: 'string' },
  { name: 'year', type: 'number' },
  { name: 'originalyear', type: 'number' },
  { name: 'rating', type: 'number' },
  { name: 'averagerating', type: 'number' },
  { name: 'playcount', type: 'number' },
  { name: 'albumrating', type: 'number' },
  { name: 'albumplaycount', type: 'number' },
  { name: 'artistplaycount', type: 'number' },
  { name: 'duration', type: 'number' },
  { name: 'bitrate', type: 'number' },
  { name: 'bpm', type: 'number' },
  { name: 'tracknumber', type: 'number' },
  { name: 'discnumber', type: 'number' },
  { name: 'lastplayed', type: 'date' },
  { name: 'dateadded', type: 'date' },
  { name: 'datemodified', type: 'date' },
  { name: 'dateloved', type: 'date' },
  { name: 'daterated', type: 'date' },
  { name: 'albumlastplayed', type: 'date' },
  { name: 'albumdateadded', type: 'date' },
  { name: 'loved', type: 'boolean' },
  { name: 'albumloved', type: 'boolean' },
  { name: 'artistloved', type: 'boolean' },
  { name: 'compilation', type: 'boolean' },
  { name: 'hascoverart', type: 'boolean' },
  { name: 'playlist', type: 'playlist' },
]

const FIELD_BY_NAME = Object.fromEntries(FIELDS.map((f) => [f.name, f]))

// Fields the songs can be sorted by: every real field, plus random.
export const SORT_FIELDS = [
  ...FIELDS.filter((f) => f.type !== 'playlist' && f.name !== 'usertag').map(
    (f) => f.name,
  ),
  'random',
]

export const fieldType = (name) => FIELD_BY_NAME[name]?.type

// Operator names as the server writes them; it reads them case-insensitively.
const OPERATORS = [
  ...new Set(Object.values(FIELD_TYPES).flat()),
  'isMissing',
  'isPresent',
]
const canonicalOp = (key) =>
  OPERATORS.find((op) => op.toLowerCase() === key.toLowerCase())

let nextId = 1
const newId = () => `r${nextId++}`

export const defaultValue = (type, op) => {
  if (op === 'inTheRange') return ['', '']
  if (op === 'inTheLast' || op === 'notInTheLast') return 30
  if (type === 'boolean') return true
  return ''
}

export const newRule = (field = 'genre') => {
  const type = fieldType(field)
  const op = FIELD_TYPES[type][0]
  return { id: newId(), kind: 'rule', field, op, value: defaultValue(type, op) }
}

export const newGroup = (conj = 'all', items) => ({
  id: newId(),
  kind: 'group',
  conj,
  items: items || [newRule()],
})

const rawRule = (json) => ({ id: newId(), kind: 'raw', json })

// parseExpression turns one {"op": {...}} object from a rules list into editor state.
const parseExpression = (expr) => {
  const keys = expr && typeof expr === 'object' ? Object.keys(expr) : []
  if (keys.length !== 1) return rawRule(expr)
  const key = keys[0]
  const lower = key.toLowerCase()
  const body = expr[key]
  if (lower === 'all' || lower === 'any') {
    if (!Array.isArray(body)) return rawRule(expr)
    return newGroup(lower, body.map(parseExpression))
  }
  const op = canonicalOp(key)
  if (!op || !body || typeof body !== 'object' || Array.isArray(body)) {
    return rawRule(expr)
  }
  const fields = Object.keys(body)
  if (fields.length !== 1) return rawRule(expr)

  if (op === 'inPlaylist' || op === 'notInPlaylist') {
    if (fields[0] !== 'id' || typeof body.id !== 'string') return rawRule(expr)
    return { id: newId(), kind: 'rule', field: 'playlist', op, value: body.id }
  }
  const field = fields[0].toLowerCase()
  const type = fieldType(field)
  if (!type || type === 'playlist' || !FIELD_TYPES[type].includes(op)) {
    return rawRule(expr)
  }
  const value = body[fields[0]]
  if (op === 'inTheRange' && !(Array.isArray(value) && value.length === 2)) {
    return rawRule(expr)
  }
  if (type === 'boolean' && typeof value !== 'boolean') {
    if (value !== 'true' && value !== 'false') return rawRule(expr)
    return { id: newId(), kind: 'rule', field, op, value: value === 'true' }
  }
  return { id: newId(), kind: 'rule', field, op, value }
}

// fromCriteria builds editor state from a playlist's rules. Keys the editor does not handle
// (offset, refreshDelay and anything newer) ride along in `extra` and are written back unchanged.
export const fromCriteria = (rules) => {
  const {
    all,
    any,
    sort = '',
    order = '',
    limit,
    limitPercent,
    ...extra
  } = rules || {}
  let root
  if (Array.isArray(any) && any.length > 0) {
    root = newGroup('any', any.map(parseExpression))
  } else if (Array.isArray(all) && all.length > 0) {
    root = newGroup('all', all.map(parseExpression))
  } else {
    root = newGroup('all')
  }
  let limitValue = ''
  let limitUnit = 'songs'
  if (limit > 0) {
    limitValue = limit
  } else if (limitPercent > 0) {
    limitValue = limitPercent
    limitUnit = 'percent'
  }
  return { root, sort, order, limit: limitValue, limitUnit, extra }
}

const numberOrBlank = (v) => {
  if (v === '' || v === null || v === undefined) return ''
  const n = Number(v)
  return Number.isFinite(n) ? n : ''
}

const ruleValue = (rule) => {
  const type = fieldType(rule.field)
  if (rule.op === 'inTheRange') {
    return type === 'number' ? rule.value.map(numberOrBlank) : rule.value
  }
  if (rule.op === 'inTheLast' || rule.op === 'notInTheLast') {
    return numberOrBlank(rule.value)
  }
  if (type === 'number') return numberOrBlank(rule.value)
  return rule.value
}

const toExpression = (item) => {
  if (item.kind === 'raw') return item.json
  if (item.kind === 'group') {
    return { [item.conj]: item.items.map(toExpression) }
  }
  if (item.field === 'playlist') return { [item.op]: { id: item.value } }
  return { [item.op]: { [item.field]: ruleValue(item) } }
}

// toCriteria builds the JSON the server stores from editor state.
export const toCriteria = (state) => {
  const out = {
    ...state.extra,
    [state.root.conj]: state.root.items.map(toExpression),
  }
  if (state.sort) out.sort = state.sort
  if (state.sort && state.order) out.order = state.order
  const limit = numberOrBlank(state.limit)
  if (limit > 0) {
    if (state.limitUnit === 'percent') out.limitPercent = Math.min(limit, 100)
    else out.limit = Math.floor(limit)
  }
  return out
}

const isBlank = (v) => v === '' || v === null || v === undefined

// ruleError returns the translation key of what is wrong with a rule, or null.
export const ruleError = (rule) => {
  if (rule.kind === 'raw') return null
  if (rule.kind === 'group') {
    if (rule.items.length === 0)
      return 'resources.playlist.smart.errors.emptyGroup'
    return null
  }
  const type = fieldType(rule.field)
  const v = rule.value
  if (rule.op === 'inTheRange') {
    if (!Array.isArray(v) || v.some(isBlank)) {
      return 'resources.playlist.smart.errors.missingValue'
    }
    if (type === 'number' && v.some((x) => !Number.isFinite(Number(x)))) {
      return 'resources.playlist.smart.errors.notANumber'
    }
    return null
  }
  if (type === 'boolean') return null
  if (isBlank(v)) return 'resources.playlist.smart.errors.missingValue'
  if (
    (type === 'number' ||
      rule.op === 'inTheLast' ||
      rule.op === 'notInTheLast') &&
    !Number.isFinite(Number(v))
  ) {
    return 'resources.playlist.smart.errors.notANumber'
  }
  return null
}

// firstError walks the whole tree and returns the first problem found, or null.
export const firstError = (item) => {
  const own = ruleError(item)
  if (own) return own
  if (item.kind === 'group') {
    for (const child of item.items) {
      const err = firstError(child)
      if (err) return err
    }
  }
  return null
}

// Tree edits. Each returns a new tree, leaving the old one untouched.
export const updateItem = (tree, id, fn) => {
  if (tree.id === id) return fn(tree)
  if (tree.kind !== 'group') return tree
  return {
    ...tree,
    items: tree.items.map((child) => updateItem(child, id, fn)),
  }
}

export const removeItem = (tree, id) => {
  if (tree.kind !== 'group') return tree
  return {
    ...tree,
    items: tree.items
      .filter((child) => child.id !== id)
      .map((child) => removeItem(child, id)),
  }
}

// changeField switches a rule to another field, keeping the operator and value when they still fit.
export const changeField = (rule, field) => {
  const oldType = fieldType(rule.field)
  const type = fieldType(field)
  if (type === oldType) return { ...rule, field }
  const op = FIELD_TYPES[type][0]
  return { ...rule, field, op, value: defaultValue(type, op) }
}

export const changeOp = (rule, op) => {
  const type = fieldType(rule.field)
  const wasRange = rule.op === 'inTheRange'
  const isRange = op === 'inTheRange'
  const wasPeriod = rule.op === 'inTheLast' || rule.op === 'notInTheLast'
  const isPeriod = op === 'inTheLast' || op === 'notInTheLast'
  if (wasRange === isRange && wasPeriod === isPeriod) return { ...rule, op }
  return { ...rule, op, value: defaultValue(type, op) }
}

export const DEFAULT_RULES = {
  all: [{ is: { genre: '' } }],
  sort: 'title',
  order: 'asc',
}

// validateRules is the form-level check: the playlist cannot be saved while a rule is incomplete.
export const validateRules = (rules) => {
  if (!rules) return undefined
  const conj = rules.all || rules.any
  if (!Array.isArray(conj) || conj.length === 0) {
    return 'resources.playlist.smart.errors.noRules'
  }
  return firstError(fromCriteria(rules).root) || undefined
}
