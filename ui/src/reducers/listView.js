import { LIST_VIEW_GRID, LIST_VIEW_TABLE } from '../actions'

export const defaultListView = {
  album: { grid: true },
  artist: { grid: true },
  radio: { grid: false },
  podcastChannel: { grid: false },
}

// Brings a saved browser state up to the current shape. Older builds saved only the album
// choice, as `albumView`; renaming the key without copying it would reset that choice.
export const migrateListView = (state) => {
  if (!state) return state
  const { albumView, listView, ...rest } = state
  return {
    ...rest,
    listView: {
      ...defaultListView,
      ...(albumView && { album: albumView }),
      ...listView,
    },
  }
}

export const listViewReducer = (previousState = defaultListView, action) => {
  const { type, resource } = action
  switch (type) {
    case LIST_VIEW_GRID:
    case LIST_VIEW_TABLE:
      return {
        ...previousState,
        [resource]: {
          ...previousState[resource],
          grid: type === LIST_VIEW_GRID,
        },
      }
    default:
      return previousState
  }
}
