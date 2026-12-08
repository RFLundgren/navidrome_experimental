import React from 'react'
import { withWidth } from '@material-ui/core'
import PropTypes from 'prop-types'
import {
  RecordContextProvider,
  ReferenceManyField,
  Title as RaTitle,
  TopToolbar,
  sanitizeListRestProps,
} from 'react-admin'
import { useDispatch } from 'react-redux'
import { makeStyles } from '@material-ui/core/styles'
import {
  FilterableSongSection,
  Title,
  ShuffleAllButton,
  useResourceRefresh,
} from '../common'
import AlbumGridView from '../album/AlbumGridView'
import { setTrack } from '../actions'
import { CreatePlaylistFromTagButton } from './CreatePlaylistFromTagButton'

const useStyles = makeStyles(
  (theme) => ({
    actionsContainer: {
      paddingLeft: '.75rem',
      [theme.breakpoints.down('xs')]: {
        padding: '.5rem',
      },
    },
    toolbar: {
      minHeight: 'auto',
      padding: '0 !important',
      background: 'transparent',
      boxShadow: 'none',
      '& .MuiToolbar-root': {
        minHeight: 'auto',
        padding: '0 !important',
        background: 'transparent',
      },
    },
  }),
  { name: 'NDTagDashboardShow' },
)

// Per-tag landing page for the AI Genre / AI Mood / My Tags dashboards.
// The AI pages are laid out like Genre's show page. Tags belong to songs, so the
// server only returns albums where at least half the songs carry the tag. My Tags
// are picked song by song, so that page stays a plain song list. Everything is
// wrapped in a RecordContextProvider (not a real react-admin Resource record,
// since tag values have no backing DB table) purely so ReferenceManyField has
// the context it expects.
const TagDashboardLayout = ({ dashboard, match, width }) => {
  const classes = useStyles()
  const dispatch = useDispatch()
  useResourceRefresh('album', 'song')

  const tagName = decodeURIComponent(match.params.tag)
  const displayName = dashboard.prefix
    ? tagName.slice(dashboard.prefix.length)
    : tagName
  const showAlbums = dashboard.source === 'ai'

  const handleRowClick = (id, basePath, songRecord) => {
    dispatch(setTrack(songRecord))
    return false
  }

  return (
    <RecordContextProvider value={{ id: tagName, name: displayName }}>
      <RaTitle title={<Title subTitle={displayName} />} />
      <div className={classes.actionsContainer}>
        <TopToolbar className={classes.toolbar} {...sanitizeListRestProps({})}>
          <ShuffleAllButton filters={{ user_tag: tagName }} />
          <CreatePlaylistFromTagButton
            tagName={tagName}
            displayName={displayName}
            source={dashboard.source}
          />
        </TopToolbar>
      </div>
      {showAlbums && (
        <ReferenceManyField
          // Remount per tag, so the previous tag's albums never linger
          key={tagName}
          addLabel={false}
          reference="album"
          target="user_tag"
          sort={{ field: 'max_year', order: 'DESC' }}
          filter={{ user_tag: tagName, missing: false }}
          perPage={0}
        >
          <AlbumGridView width={width} />
        </ReferenceManyField>
      )}
      {showAlbums && (
        <FilterableSongSection
          target="user_tag"
          baseFilter={{ user_tag: tagName, missing: false }}
          sort={{ field: 'play_count', order: 'DESC' }}
          titleKey="resources.genre.topSongs"
          rowClick={handleRowClick}
        />
      )}
      <FilterableSongSection
        target="user_tag"
        baseFilter={{ user_tag: tagName, missing: false }}
        sort={{ field: 'recently_added', order: 'DESC' }}
        titleKey={showAlbums ? 'resources.genre.recentlyAdded' : undefined}
        rowClick={handleRowClick}
      />
    </RecordContextProvider>
  )
}

export const TagDashboardShow = withWidth()(TagDashboardLayout)

TagDashboardLayout.propTypes = {
  dashboard: PropTypes.shape({
    prefix: PropTypes.string,
    source: PropTypes.string.isRequired,
  }).isRequired,
  match: PropTypes.shape({
    params: PropTypes.shape({
      tag: PropTypes.string.isRequired,
    }).isRequired,
  }).isRequired,
  width: PropTypes.string.isRequired,
}
