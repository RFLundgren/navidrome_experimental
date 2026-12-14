import React, { useState } from 'react'
import PropTypes from 'prop-types'
import { Button, useListContext, useTranslate } from 'react-admin'
import { ListItemIcon, ListItemText, Menu, MenuItem } from '@material-ui/core'
import ArrowDownwardIcon from '@material-ui/icons/ArrowDownward'
import ArrowUpwardIcon from '@material-ui/icons/ArrowUpward'
import SortIcon from '@material-ui/icons/Sort'

// A grid has no column headers to click, so this offers the same sorting from the toolbar.
// Picking the current field again reverses it, as a header click does.
export const GridSortMenu = ({ options }) => {
  const [anchorEl, setAnchorEl] = useState(null)
  const { currentSort, setSort } = useListContext()
  const translate = useTranslate()
  const current = options.find((o) => o.field === currentSort?.field)
  const DirectionIcon =
    currentSort?.order === 'DESC' ? ArrowDownwardIcon : ArrowUpwardIcon

  const choose = ({ field, order }) => {
    setSort(field, order)
    setAnchorEl(null)
  }

  return (
    <>
      <Button
        label={
          current
            ? `${translate('ra.action.sort')}: ${translate(current.label)}`
            : translate('ra.action.sort')
        }
        aria-haspopup="true"
        onClick={(event) => setAnchorEl(event.currentTarget)}
      >
        <SortIcon />
      </Button>
      <Menu
        anchorEl={anchorEl}
        open={Boolean(anchorEl)}
        onClose={() => setAnchorEl(null)}
      >
        {options.map((option) => {
          const selected = option.field === currentSort?.field
          return (
            <MenuItem
              key={option.field}
              selected={selected}
              onClick={() => choose(option)}
            >
              <ListItemText primary={translate(option.label)} />
              {selected && (
                <ListItemIcon>
                  <DirectionIcon fontSize="small" />
                </ListItemIcon>
              )}
            </MenuItem>
          )
        })}
      </Menu>
    </>
  )
}

GridSortMenu.propTypes = {
  options: PropTypes.arrayOf(
    PropTypes.shape({
      field: PropTypes.string.isRequired,
      label: PropTypes.string.isRequired,
      order: PropTypes.oneOf(['ASC', 'DESC']).isRequired,
    }),
  ).isRequired,
}
