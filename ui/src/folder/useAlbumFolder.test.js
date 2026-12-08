import { describe, it, expect } from 'vitest'
import { albumOfFolder } from './useAlbumFolder'

const song = (albumId, folderId = 'f1') => ({ albumId, folderId })

describe('albumOfFolder', () => {
  it('finds the album when the folder holds only that album', () => {
    expect(albumOfFolder('f1', [song('a1'), song('a1')], 2)).toBe('a1')
  })

  it('is not an album folder when albums are mixed', () => {
    expect(albumOfFolder('f1', [song('a1'), song('a2')], 2)).toBeNull()
  })

  it('is not an album folder when there is music further down', () => {
    expect(albumOfFolder('f1', [song('a1'), song('a1', 'f2')], 2)).toBeNull()
  })

  it('is not an album folder when it is empty or too big to check', () => {
    expect(albumOfFolder('f1', [], 0)).toBeNull()
    expect(albumOfFolder('f1', [song('a1')], 501)).toBeNull()
  })
})
