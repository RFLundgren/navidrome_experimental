import { describe, it, expect, vi } from 'vitest'
import createAdminStore from './store/createAdminStore'
import { listViewReducer } from './reducers'

vi.mock('./store/createAdminStore', () => ({ default: vi.fn(() => ({})) }))
// The player does not load under jsdom.
vi.mock('navidrome-music-player', () => ({ default: () => null }))

describe('App store', () => {
  // The grid/list pages read state.listView, so the reducer must be registered under that name.
  it('registers the list view state under the name the pages read', async () => {
    await import('./App')

    const [{ customReducers }] = createAdminStore.mock.calls[0]
    expect(customReducers.listView).toBe(listViewReducer)
  }, 30000)
})
