import React, { useEffect } from 'react'
import { useListContext } from 'react-admin'
import { Pagination } from './Pagination'
import { defaultRowsPerPageOptions } from './perPageStore'
import { useGridPerPage } from './useAlbumsPerPage'
import { useIsGridView } from './useIsGridView'

// Page sizes for a list that can be shown as a table or a grid. `listProps` go on <List>;
// `allowed` and `fallback` go to usePerPageWithin inside it.
export const useViewPaging = (resource, width, tableDefault) => {
  const grid = useIsGridView(resource)
  const [gridPerPage, gridOptions] = useGridPerPage(resource, width)

  if (grid) {
    return {
      grid,
      listProps: {
        perPage: gridPerPage,
        pagination: <Pagination rowsPerPageOptions={gridOptions} />,
      },
      allowed: gridOptions,
      fallback: gridPerPage,
    }
  }
  return {
    grid,
    listProps: { perPage: tableDefault },
    allowed: [...defaultRowsPerPageOptions, tableDefault],
    fallback: tableDefault,
  }
}

// The size carried over from the other view may not be one of this view's choices.
export const usePerPageWithin = (allowed, fallback) => {
  const { perPage, setPerPage } = useListContext()
  useEffect(() => {
    if (perPage && !allowed.includes(perPage)) {
      setPerPage(fallback)
    }
  }, [allowed, fallback, perPage, setPerPage])
}
