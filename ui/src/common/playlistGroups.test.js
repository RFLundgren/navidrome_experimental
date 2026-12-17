import { describe, it, expect } from 'vitest'
import {
  MAX_GROUP_LENGTH,
  distinctGroups,
  groupError,
  groupPlaylists,
  normalizeGroup,
} from './playlistGroups'

describe('playlistGroups', () => {
  describe('normalizeGroup', () => {
    it('trims and collapses whitespace', () => {
      expect(normalizeGroup('  AI \t  Moods ')).toBe('AI Moods')
    })
    it('treats empty and missing as no group', () => {
      expect(normalizeGroup('')).toBe('')
      expect(normalizeGroup('   ')).toBe('')
      expect(normalizeGroup(undefined)).toBe('')
      expect(normalizeGroup(null)).toBe('')
    })
  })

  describe('groupError', () => {
    it('accepts ordinary names, including empty', () => {
      expect(groupError('')).toBeUndefined()
      expect(groupError('Road trip')).toBeUndefined()
    })
    it('rejects a slash, which is reserved for nesting', () => {
      expect(groupError('a/b')).toMatch(/groupSlash/)
    })
    it('counts characters, not bytes', () => {
      expect(groupError('é'.repeat(MAX_GROUP_LENGTH))).toBeUndefined()
      expect(groupError('é'.repeat(MAX_GROUP_LENGTH + 1))).toMatch(/TooLong/)
    })
  })

  describe('distinctGroups', () => {
    it('ignores case, keeps the first spelling, skips empties and sorts', () => {
      const list = [
        { group: 'radio' },
        { group: 'Queues' },
        { group: 'Radio' },
        { group: '' },
        {},
        { group: 'AI Moods' },
      ]
      expect(distinctGroups(list)).toEqual(['AI Moods', 'Queues', 'radio'])
    })
  })

  describe('groupPlaylists', () => {
    it('returns named groups sorted, with ungrouped playlists last', () => {
      const a = { id: 'a', group: 'Radio' }
      const b = { id: 'b' }
      const c = { id: 'c', group: 'AI Moods' }
      const d = { id: 'd', group: 'radio' }
      const result = groupPlaylists([a, b, c, d])
      expect(result.map((g) => g.name)).toEqual(['AI Moods', 'Radio', ''])
      expect(result[1].playlists.map((p) => p.id)).toEqual(['a', 'd'])
      expect(result[2].playlists.map((p) => p.id)).toEqual(['b'])
    })
    it('has no ungrouped bucket when every playlist is in a group', () => {
      const result = groupPlaylists([{ id: 'a', group: 'X' }])
      expect(result).toHaveLength(1)
      expect(result[0].name).toBe('X')
    })
  })
})
