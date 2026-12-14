import React from 'react'
import PropTypes from 'prop-types'
import { useDispatch } from 'react-redux'
import { Button, useTranslate } from 'react-admin'
import { ButtonGroup, Typography } from '@material-ui/core'
import ViewHeadlineIcon from '@material-ui/icons/ViewHeadline'
import ViewModuleIcon from '@material-ui/icons/ViewModule'
import { makeStyles } from '@material-ui/core/styles'
import { listViewGrid, listViewTable } from '../actions'
import { useIsGridView } from './useIsGridView'

const useStyles = makeStyles({
  title: { margin: '1rem' },
  buttonGroup: { width: '100%', justifyContent: 'center' },
  leftButton: { paddingRight: '0.5rem' },
  rightButton: { paddingLeft: '0.5rem' },
})

export const ListViewToggler = React.forwardRef(
  ({ resource, showTitle = true }, ref) => {
    const dispatch = useDispatch()
    const grid = useIsGridView(resource)
    const classes = useStyles()
    const translate = useTranslate()
    return (
      <div ref={ref}>
        {showTitle && (
          <Typography className={classes.title}>
            {translate('ra.toggleFieldsMenu.layout')}
          </Typography>
        )}
        <ButtonGroup
          variant="text"
          color="primary"
          aria-label="text primary button group"
          className={classes.buttonGroup}
        >
          <Button
            size="small"
            className={classes.leftButton}
            label={translate('ra.toggleFieldsMenu.grid')}
            color={grid ? 'primary' : 'secondary'}
            onClick={() => dispatch(listViewGrid(resource))}
          >
            <ViewModuleIcon fontSize="inherit" />
          </Button>
          <Button
            size="small"
            className={classes.rightButton}
            label={translate('ra.toggleFieldsMenu.table')}
            color={grid ? 'secondary' : 'primary'}
            onClick={() => dispatch(listViewTable(resource))}
          >
            <ViewHeadlineIcon fontSize="inherit" />
          </Button>
        </ButtonGroup>
      </div>
    )
  },
)

ListViewToggler.displayName = 'ListViewToggler'

ListViewToggler.propTypes = {
  resource: PropTypes.string.isRequired,
  showTitle: PropTypes.bool,
}
