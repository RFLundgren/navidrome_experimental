import React, { useState } from 'react'
import PropTypes from 'prop-types'
import {
  Button as RaButton,
  useNotify,
  useRefresh,
  useTranslate,
  useUpdateMany,
} from 'react-admin'
import {
  Button,
  Dialog,
  DialogActions,
  DialogContent,
  DialogTitle,
} from '@material-ui/core'
import FolderOpenIcon from '@material-ui/icons/FolderOpen'
import { GroupInput } from '../common/GroupInput'
import { groupError, normalizeGroup } from '../common/playlistGroups'

// Bulk action: move the selected playlists into a group (or out of any group)
const MoveToGroupButton = ({
  resource,
  selectedIds,
  onUnselectItems,
  className,
}) => {
  const translate = useTranslate()
  const notify = useNotify()
  const refresh = useRefresh()
  const [open, setOpen] = useState(false)
  const [group, setGroup] = useState('')

  const [moveAll, { loading }] = useUpdateMany(
    resource,
    selectedIds,
    { group: normalizeGroup(group) },
    {
      undoable: false,
      onSuccess: () => {
        notify('resources.playlist.message.moved', {
          messageArgs: { smart_count: selectedIds.length },
        })
        onUnselectItems && onUnselectItems()
        setOpen(false)
        refresh()
      },
      onFailure: () => notify('ra.page.error', 'warning'),
    },
  )

  return (
    <>
      <RaButton
        label={translate('resources.playlist.actions.moveToGroup')}
        onClick={() => setOpen(true)}
        className={className}
      >
        <FolderOpenIcon />
      </RaButton>
      <Dialog
        open={open}
        onClose={() => setOpen(false)}
        fullWidth
        maxWidth="xs"
        onClick={(e) => e.stopPropagation()}
      >
        <DialogTitle>
          {translate('resources.playlist.actions.moveToGroup')}
        </DialogTitle>
        <DialogContent>
          <GroupInput value={group} onChange={setGroup} autoFocus />
        </DialogContent>
        <DialogActions>
          <Button onClick={() => setOpen(false)} disabled={loading}>
            {translate('ra.action.cancel')}
          </Button>
          <Button
            color="primary"
            onClick={moveAll}
            disabled={loading || Boolean(groupError(group))}
          >
            {translate('ra.action.save')}
          </Button>
        </DialogActions>
      </Dialog>
    </>
  )
}

MoveToGroupButton.propTypes = {
  resource: PropTypes.string,
  selectedIds: PropTypes.array,
  onUnselectItems: PropTypes.func,
  className: PropTypes.string,
}

export default MoveToGroupButton
