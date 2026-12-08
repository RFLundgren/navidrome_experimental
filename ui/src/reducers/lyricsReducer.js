import { LYRICS_PANEL_CLOSE, LYRICS_PANEL_TOGGLE } from '../actions'

export const lyricsReducer = (previousState = { open: false }, payload) => {
  switch (payload.type) {
    case LYRICS_PANEL_TOGGLE:
      return { open: !previousState.open }
    case LYRICS_PANEL_CLOSE:
      return { open: false }
    default:
      return previousState
  }
}
