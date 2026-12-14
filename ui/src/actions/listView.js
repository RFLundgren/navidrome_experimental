export const LIST_VIEW_GRID = 'LIST_VIEW_GRID'
export const LIST_VIEW_TABLE = 'LIST_VIEW_TABLE'

export const listViewGrid = (resource) => ({ type: LIST_VIEW_GRID, resource })

export const listViewTable = (resource) => ({
  type: LIST_VIEW_TABLE,
  resource,
})
