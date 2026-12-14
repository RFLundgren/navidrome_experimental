import { describe, it, expect } from 'vitest'
import { defaultListView, listViewReducer, migrateListView } from './listView'
import { listViewGrid, listViewTable } from '../actions'

describe('listViewReducer', () => {
  it('shows albums and artists as grids, radio and podcasts as lists', () => {
    expect(listViewReducer(undefined, { type: 'INIT' })).toEqual({
      album: { grid: true },
      artist: { grid: true },
      radio: { grid: false },
      podcastChannel: { grid: false },
    })
  })

  it('changes only the page that was toggled', () => {
    const state = listViewReducer(defaultListView, listViewGrid('radio'))

    expect(state.radio.grid).toBe(true)
    expect(state.album.grid).toBe(true)
    expect(state.podcastChannel.grid).toBe(false)
    expect(listViewReducer(state, listViewTable('radio')).radio.grid).toBe(
      false,
    )
  })
})

describe('migrateListView', () => {
  it('keeps the album choice saved by an earlier build', () => {
    const state = migrateListView({ albumView: { grid: false } })

    expect(state.listView.album).toEqual({ grid: false })
    expect(state.listView.artist).toEqual({ grid: true })
    expect(state).not.toHaveProperty('albumView')
  })

  it('prefers an already saved list view and fills in missing pages', () => {
    const state = migrateListView({
      albumView: { grid: false },
      listView: { album: { grid: true }, radio: { grid: true } },
    })

    expect(state.listView).toEqual({
      ...defaultListView,
      radio: { grid: true },
    })
  })

  it('leaves a browser with nothing saved alone', () => {
    expect(migrateListView(undefined)).toBeUndefined()
  })
})
