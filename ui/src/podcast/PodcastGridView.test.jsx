import { render, screen } from '@testing-library/react'
import { MemoryRouter } from 'react-router-dom'
import { describe, it, expect, vi } from 'vitest'
import PodcastGridView from './PodcastGridView'

vi.mock('react-admin', async (importOriginal) => ({
  ...(await importOriginal()),
  useTranslate: () => (key) => key,
  useListContext: () => ({
    loaded: true,
    ids: ['p1', 'p2'],
    data: {
      p1: {
        id: 'p1',
        title: 'Working',
        status: 'completed',
        subscription: { downloadPolicy: 'new' },
      },
      p2: { id: 'p2', title: 'Broken', status: 'error' },
    },
  }),
}))
// The card titles measure themselves, which jsdom cannot do.
vi.stubGlobal(
  'ResizeObserver',
  class {
    observe() {}
    unobserve() {}
    disconnect() {}
  },
)
// jsdom matches no breakpoint, so give the grid a width.
vi.mock('@material-ui/core/withWidth', () => ({
  default: () => (Component) =>
    function WithWidth(props) {
      return <Component width="md" {...props} />
    },
}))
vi.mock('../common/Artwork', () => ({ Artwork: () => null }))

describe('PodcastGridView', () => {
  it('links to the channel and says when a refresh failed', () => {
    render(
      <MemoryRouter>
        <PodcastGridView />
      </MemoryRouter>,
    )

    expect(screen.getByText('Working').closest('a')).toHaveAttribute(
      'href',
      '/podcastChannel/p1/show',
    )
    expect(
      screen.getByText('resources.podcastChannel.downloadPolicy.new'),
    ).toBeTruthy()
    expect(
      screen.getByText('resources.podcastChannel.refreshError'),
    ).toBeTruthy()
  })
})
