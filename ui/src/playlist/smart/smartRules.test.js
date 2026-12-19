import { describe, it, expect } from 'vitest'
import {
  changeField,
  changeOp,
  firstError,
  fromCriteria,
  newRule,
  toCriteria,
  validateRules,
} from './smartRules'

const roundTrip = (rules) => toCriteria(fromCriteria(rules))

describe('smart playlist rules', () => {
  it('round-trips a typical .nsp file unchanged', () => {
    const rules = {
      all: [
        { is: { loved: true } },
        { gt: { rating: 3 } },
        { inTheRange: { year: [1980, 1989] } },
        { notInTheLast: { lastplayed: 180 } },
        {
          any: [
            { contains: { genre: 'jazz' } },
            { startsWith: { title: 'So' } },
          ],
        },
        { inPlaylist: { id: 'pls-1' } },
      ],
      sort: 'playcount',
      order: 'desc',
      limit: 100,
    }
    expect(roundTrip(rules)).toEqual(rules)
  })

  it('keeps settings and rules the editor does not know', () => {
    const rules = {
      any: [
        { isMissing: { comment: true } },
        { inPlaylist: { path: 'other.nsp' } },
        { is: { mbz_album_id: 'abc' } },
      ],
      offset: 10,
      refreshDelay: '1h',
      limitPercent: 20,
    }
    const state = fromCriteria(rules)
    expect(state.root.items.map((i) => i.kind)).toEqual(['raw', 'raw', 'raw'])
    expect(state.limit).toBe(20)
    expect(state.limitUnit).toBe('percent')
    expect(roundTrip(rules)).toEqual(rules)
  })

  it('reads operator and field names in any case, and writes them canonically', () => {
    expect(roundTrip({ all: [{ NotContains: { Title: 'live' } }] })).toEqual({
      all: [{ notContains: { title: 'live' } }],
    })
  })

  it('writes numbers typed into text boxes as numbers', () => {
    const state = fromCriteria({ all: [{ gt: { playcount: 1 } }] })
    state.root.items[0].value = '5'
    expect(toCriteria(state)).toEqual({ all: [{ gt: { playcount: 5 } }] })
  })

  it('writes a percentage limit as limitPercent, capped at 100', () => {
    const state = fromCriteria({ all: [{ is: { loved: true } }] })
    expect(
      toCriteria({ ...state, limit: '150', limitUnit: 'percent' }).limitPercent,
    ).toBe(100)
    expect(
      toCriteria({ ...state, limit: '', limitUnit: 'songs' }).limit,
    ).toBeUndefined()
  })

  it('drops the order when no sort field is chosen', () => {
    const state = fromCriteria({ all: [{ is: { loved: true } }] })
    expect(
      toCriteria({ ...state, sort: '', order: 'desc' }).order,
    ).toBeUndefined()
  })

  it('resets the value when the field changes type, and keeps it otherwise', () => {
    const rule = { ...newRule('artist'), value: 'Miles' }
    expect(changeField(rule, 'album').value).toBe('Miles')
    const asYear = changeField(rule, 'year')
    expect(asYear.op).toBe('is')
    expect(asYear.value).toBe('')
    expect(changeField(rule, 'lastplayed')).toMatchObject({
      op: 'inTheLast',
      value: 30,
    })
    expect(changeOp(asYear, 'inTheRange').value).toEqual(['', ''])
  })

  it('flags incomplete rules', () => {
    expect(
      firstError(fromCriteria({ all: [{ is: { genre: '' } }] }).root),
    ).toBe('resources.playlist.smart.errors.missingValue')
    expect(
      firstError(
        fromCriteria({ all: [{ inTheRange: { year: [1990, ''] } }] }).root,
      ),
    ).toBe('resources.playlist.smart.errors.missingValue')
    expect(firstError(fromCriteria({ all: [{ all: [] }] }).root)).toBe(
      'resources.playlist.smart.errors.emptyGroup',
    )
    expect(
      firstError(fromCriteria({ all: [{ is: { genre: 'Rock' } }] }).root),
    ).toBeNull()
  })

  it('validates the form value', () => {
    expect(validateRules(undefined)).toBeUndefined()
    expect(validateRules({ all: [] })).toBe(
      'resources.playlist.smart.errors.noRules',
    )
    expect(validateRules({ all: [{ is: { genre: 'Rock' } }] })).toBeUndefined()
  })
})
