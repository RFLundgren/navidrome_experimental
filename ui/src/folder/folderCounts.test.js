import { describe, expect, it } from 'vitest'
import { folderCounts } from './folderCounts'

const translate = (key, { smart_count }) =>
  ({
    'resources.folder.name': ['Folder', 'Folders'],
    'resources.song.name': ['Song', 'Songs'],
  })[key][smart_count === 1 ? 0 : 1]

describe('folderCounts', () => {
  it('lists subfolders and songs', () => {
    expect(
      folderCounts({ numSubfolders: 3, numAudioFiles: 12 }, translate),
    ).toBe('3 Folders · 12 Songs')
  })

  it('uses the singular for one', () => {
    expect(
      folderCounts({ numSubfolders: 1, numAudioFiles: 1 }, translate),
    ).toBe('1 Folder · 1 Song')
  })

  it('leaves out what a folder does not hold', () => {
    expect(
      folderCounts({ numSubfolders: 0, numAudioFiles: 12 }, translate),
    ).toBe('12 Songs')
    expect(folderCounts({ numSubfolders: 4 }, translate)).toBe('4 Folders')
  })

  it('says nothing for an empty folder or a record without counts', () => {
    expect(
      folderCounts({ numSubfolders: 0, numAudioFiles: 0 }, translate),
    ).toBe('')
    expect(folderCounts({}, translate)).toBe('')
  })
})
