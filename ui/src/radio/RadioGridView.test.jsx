import { render, screen, fireEvent, waitFor } from '@testing-library/react'
import { MemoryRouter } from 'react-router-dom'
import { describe, it, expect, vi, beforeEach } from 'vitest'
import RadioGridView from './RadioGridView'

const dispatch = vi.fn()

vi.mock('react-redux', () => ({ useDispatch: () => dispatch }))
vi.mock('react-admin', async (importOriginal) => ({
  ...(await importOriginal()),
  useTranslate: () => (key) => key,
  useListContext: () => ({
    loaded: true,
    ids: ['r1'],
    data: { r1: { id: 'r1', name: 'Triple J', streamUrl: 'http://x/s' } },
  }),
}))
vi.mock('./helper', async (importOriginal) => ({
  ...(await importOriginal()),
  songFromRadio: async (radio) => ({ ...radio, isRadio: true }),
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

const renderGrid = (isAdmin) =>
  render(
    <MemoryRouter>
      <RadioGridView isAdmin={isAdmin} />
    </MemoryRouter>,
  )

describe('RadioGridView', () => {
  beforeEach(() => dispatch.mockClear())

  it('plays the station when the card is clicked', async () => {
    renderGrid(false)
    fireEvent.click(screen.getByText('Triple J'))

    await waitFor(() => expect(dispatch).toHaveBeenCalled())
    expect(JSON.stringify(dispatch.mock.calls[0][0])).toContain('Triple J')
  })

  it('offers editing to admins only, without starting playback', () => {
    const { unmount } = renderGrid(false)
    expect(screen.queryByLabelText('ra.action.edit')).toBeNull()
    unmount()

    renderGrid(true)
    const edit = screen.getByLabelText('ra.action.edit')
    expect(edit).toHaveAttribute('href', '/radio/r1')
    fireEvent.click(edit)
    expect(dispatch).not.toHaveBeenCalled()
  })
})
