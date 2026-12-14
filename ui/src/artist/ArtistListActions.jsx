import React, { cloneElement } from 'react'
import { sanitizeListRestProps, TopToolbar } from 'react-admin'
import { useMediaQuery } from '@material-ui/core'
import {
  GridSortMenu,
  ListViewToggler,
  ToggleFieldsMenu,
  useIsGridView,
} from '../common'
import config from '../config'

const sortOptions = () =>
  [
    { field: 'name', order: 'ASC' },
    { field: 'albumCount', order: 'DESC' },
    { field: 'songCount', order: 'DESC' },
    { field: 'size', order: 'DESC' },
    { field: 'playCount', order: 'DESC' },
    config.enableStarRating && { field: 'rating', order: 'DESC' },
    config.enableFavourites && { field: 'starred_at', order: 'DESC' },
  ]
    .filter(Boolean)
    .map((o) => ({ ...o, label: `resources.artist.fields.${o.field}` }))

const ArtistListActions = ({
  className,
  filters,
  resource,
  showFilter,
  displayedFilters,
  filterValues,
  ...rest
}) => {
  const isNotSmall = useMediaQuery((theme) => theme.breakpoints.up('sm'))
  const grid = useIsGridView('artist')

  return (
    <TopToolbar className={className} {...sanitizeListRestProps(rest)}>
      {filters &&
        cloneElement(filters, {
          resource,
          showFilter,
          displayedFilters,
          filterValues,
          context: 'button',
        })}
      {grid && <GridSortMenu options={sortOptions()} />}
      {/* In the menu on phones too: beside the filter and sort buttons the
          two layout buttons do not fit. */}
      <ToggleFieldsMenu
        resource="artist"
        topbarComponent={ListViewToggler}
        hideColumns={grid || !isNotSmall}
      />
    </TopToolbar>
  )
}

export default ArtistListActions
