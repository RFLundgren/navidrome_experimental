import React from 'react'
import {
  CreateButton,
  Datagrid,
  DateField,
  EditButton,
  Filter,
  FunctionField,
  sanitizeListRestProps,
  SearchInput,
  TextField,
  TopToolbar,
  useRefresh,
  useTranslate,
} from 'react-admin'
import {
  Avatar,
  Box,
  makeStyles,
  Typography,
  useMediaQuery,
  withWidth,
} from '@material-ui/core'
import MicIcon from '@material-ui/icons/Mic'
import {
  GridSortMenu,
  List,
  ListViewToggler,
  ScrollRestorer,
  Title,
  ToggleFieldsMenu,
  useIsGridView,
  PerPageWithin,
  useViewPaging,
} from '../common'
import PodcastGridView from './PodcastGridView'
import subsonic from '../subsonic'
import config from '../config'
import TopFeedsSuggestions from './TopFeedsSuggestions'

const useStyles = makeStyles({
  avatar: {
    width: 32,
    height: 32,
  },
  emptyRoot: {
    textAlign: 'center',
    padding: '3rem 1rem',
  },
  suggestions: {
    display: 'flex',
    justifyContent: 'center',
    marginTop: '1.5rem',
  },
})

const PodcastChannelFilter = (props) => (
  <Filter {...props} variant={'outlined'}>
    <SearchInput id="search" source="title" alwaysOn />
  </Filter>
)

const sortOptions = [
  { field: 'title', order: 'ASC' },
  { field: 'status', order: 'ASC' },
  { field: 'lastCheckedAt', order: 'DESC' },
].map((o) => ({ ...o, label: `resources.podcastChannel.fields.${o.field}` }))

const PodcastChannelListActions = ({
  className,
  filters,
  resource,
  showFilter,
  displayedFilters,
  filterValues,
  ...rest
}) => {
  const translate = useTranslate()
  const isNotSmall = useMediaQuery((theme) => theme.breakpoints.up('sm'))
  const grid = useIsGridView('podcastChannel')
  return (
    <TopToolbar className={className} {...sanitizeListRestProps(rest)}>
      <CreateButton basePath="/podcastChannel">
        {translate('ra.action.create')}
      </CreateButton>
      {grid && <GridSortMenu options={sortOptions} />}
      {isNotSmall ? (
        <ToggleFieldsMenu
          resource="podcastChannel"
          topbarComponent={ListViewToggler}
          hideColumns={grid}
        />
      ) : (
        <ListViewToggler resource="podcastChannel" showTitle={false} />
      )}
    </TopToolbar>
  )
}

const CoverArtField = ({ record }) => {
  const classes = useStyles()
  if (!record) return null
  const src =
    record.uploadedImage || record.coverArtUrl
      ? subsonic.getCoverArtUrl(record, config.uiCoverArtSize, true)
      : undefined
  return (
    <Avatar src={src} variant="rounded" className={classes.avatar}>
      <MicIcon fontSize="small" />
    </Avatar>
  )
}
CoverArtField.defaultProps = { label: '' }

const EmptyPodcastList = ({ basePath }) => {
  const classes = useStyles()
  const translate = useTranslate()
  const refresh = useRefresh()

  return (
    <Box className={classes.emptyRoot}>
      <MicIcon fontSize="large" color="disabled" />
      <Typography variant="h6" gutterBottom>
        {translate('resources.podcastChannel.emptyTitle')}
      </Typography>
      <Typography variant="body2" color="textSecondary" gutterBottom>
        {translate('resources.podcastChannel.emptyBody')}
      </Typography>
      <Box mt={2}>
        <CreateButton basePath={basePath || '/podcastChannel'}>
          {translate('resources.podcastChannel.search')}
        </CreateButton>
      </Box>
      <Box className={classes.suggestions}>
        <TopFeedsSuggestions onSubscribed={refresh} />
      </Box>
    </Box>
  )
}

const PodcastChannelList = ({ permissions, width, ...props }) => {
  const translate = useTranslate()
  const isAdmin = permissions === 'admin'
  const { grid, listProps, allowed, fallback } = useViewPaging(
    'podcastChannel',
    width,
    25,
  )

  return (
    <List
      {...props}
      exporter={false}
      title={<Title title={translate('menu.podcasts')} />}
      sort={{ field: 'title', order: 'ASC' }}
      hasCreate
      bulkActionButtons={grid ? false : undefined}
      actions={<PodcastChannelListActions />}
      filters={<PodcastChannelFilter />}
      empty={<EmptyPodcastList />}
      {...listProps}
    >
      <PerPageWithin allowed={allowed} fallback={fallback}>
        {grid ? (
          <ScrollRestorer>
            <PodcastGridView isAdmin={isAdmin} />
          </ScrollRestorer>
        ) : (
          <Datagrid rowClick="show">
            <CoverArtField source="id" sortable={false} />
            <TextField source="title" />
            <TextField source="status" />
            <FunctionField
              source="downloadPolicy"
              sortable={false}
              render={(record) =>
                record.subscription
                  ? translate(
                      `resources.podcastChannel.downloadPolicy.${record.subscription.downloadPolicy}`,
                    )
                  : null
              }
            />
            <DateField source="lastCheckedAt" showTime />
            {isAdmin && <EditButton />}
          </Datagrid>
        )}
      </PerPageWithin>
    </List>
  )
}

const PodcastChannelListWithWidth = withWidth()(PodcastChannelList)

export default PodcastChannelListWithWidth
