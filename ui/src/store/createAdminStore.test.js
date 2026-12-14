import { describe, it, expect, beforeEach, vi } from 'vitest'
import { createMemoryHistory } from 'history'
import createAdminStore from './createAdminStore'
import { loadState } from './persistState'
import { playerReducer, listViewReducer } from '../reducers'
import { setPlayMode, listViewGrid } from '../actions'

const newStore = () =>
  createAdminStore({
    authProvider: {},
    dataProvider: {},
    history: createMemoryHistory(),
    customReducers: { player: playerReducer, listView: listViewReducer },
  })

describe('createAdminStore', () => {
  beforeEach(() => {
    localStorage.clear()
  })

  it('restores the player play mode after a reload', async () => {
    newStore().dispatch(setPlayMode('orderLoop'))
    await vi.waitFor(() => expect(loadState()?.player?.mode).toBe('orderLoop'))

    expect(newStore().getState().player.mode).toBe('orderLoop')
  })

  it('carries an album table choice from an earlier build across reloads', async () => {
    localStorage.setItem(
      'state',
      JSON.stringify({ albumView: { grid: false } }),
    )
    const store = newStore()
    expect(store.getState().listView.album.grid).toBe(false)

    store.dispatch(listViewGrid('radio'))
    await vi.waitFor(() =>
      expect(loadState()?.listView?.radio?.grid).toBe(true),
    )

    const reloaded = newStore().getState().listView
    expect(reloaded.radio.grid).toBe(true)
    expect(reloaded.album.grid).toBe(false)
  })
})
