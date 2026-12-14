import { render, screen } from '@testing-library/react'
import { MemoryRouter } from 'react-router-dom'
import { describe, it, expect, vi } from 'vitest'
import ArtistGridView from './ArtistGridView'

let filterValues

vi.mock('react-admin', async (importOriginal) => ({
  ...(await importOriginal()),
  useTranslate: () => (key) => key,
  useListContext: () => ({
    loaded: true,
    filterValues,
    ids: ['a1'],
    data: {
      a1: {
        id: 'a1',
        name: 'Redgum',
        albumCount: 7,
        stats: { composer: { albumCount: 2 } },
      },
    },
  }),
}))
vi.mock('react-dnd', () => ({ useDrag: () => [{}, () => {}] }))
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
vi.mock('../common/useGetHandleArtistClick', () => ({
  useGetHandleArtistClick: () => (id) => `/artist/${id}/show`,
}))
vi.mock('../common/ContextMenus', async (importOriginal) => ({
  ...(await importOriginal()),
  ArtistContextMenu: () => null,
}))

const renderGrid = () =>
  render(
    <MemoryRouter>
      <ArtistGridView width="md" />
    </MemoryRouter>,
  )

describe('ArtistGridView', () => {
  it('links each card to the artist and shows its album count', () => {
    filterValues = {}
    renderGrid()

    expect(screen.getByText('Redgum').closest('a')).toHaveAttribute(
      'href',
      '/artist/a1/show',
    )
    expect(screen.getByText(/^7 /)).toBeTruthy()
  })

  it('counts albums for the role being filtered on', () => {
    filterValues = { role: 'composer' }
    renderGrid()

    expect(screen.getByText(/^2 /)).toBeTruthy()
  })
})
