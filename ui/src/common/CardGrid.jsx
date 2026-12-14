import React from 'react'
import PropTypes from 'prop-types'
import { GridList, GridListTile, Typography } from '@material-ui/core'
import withWidth from '@material-ui/core/withWidth'
import { Loading, useListContext } from 'react-admin'
import { OverflowTooltip } from './OverflowTooltip'
import { useCardStyles } from './useCardStyles'

// The column counts and text styles of the album grid, for the other card views.
const getColsForWidth = (width) => {
  if (width === 'xs') return 2
  if (width === 'sm') return 3
  if (width === 'md') return 4
  if (width === 'lg') return 6
  return 9
}

export const CardTitle = ({ children }) => {
  const classes = useCardStyles()
  return (
    <OverflowTooltip title={children || ''}>
      <Typography className={classes.name}>{children}</Typography>
    </OverflowTooltip>
  )
}

const Grid = ({ renderCard, width }) => {
  const classes = useCardStyles()
  const { ids, data, loaded } = useListContext()

  if (!loaded || !ids || !data) return <Loading />

  return (
    <div className={classes.root}>
      <GridList
        component={'div'}
        cellHeight={'auto'}
        cols={getColsForWidth(width)}
        spacing={20}
      >
        {ids.map(
          (id) =>
            data[id] && (
              <GridListTile key={id}>{renderCard(data[id])}</GridListTile>
            ),
        )}
      </GridList>
    </div>
  )
}

const GridWithWidth = withWidth()(Grid)

export const CardGrid = ({ renderCard }) => (
  <GridWithWidth renderCard={renderCard} />
)

CardGrid.propTypes = {
  renderCard: PropTypes.func.isRequired,
}
