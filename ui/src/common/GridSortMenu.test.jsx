import { render, screen, fireEvent } from '@testing-library/react'
import { describe, it, expect, vi } from 'vitest'
import { GridSortMenu } from './GridSortMenu'

const setSort = vi.fn()

vi.mock('react-admin', () => ({
  Button: ({ label, children, ...props }) => (
    <button {...props}>
      {children}
      {label}
    </button>
  ),
  useListContext: () => ({
    currentSort: { field: 'name', order: 'ASC' },
    setSort,
  }),
  useTranslate: () => (key) => key,
}))

const options = [
  { field: 'name', order: 'ASC', label: 'name' },
  { field: 'albumCount', order: 'DESC', label: 'albums' },
]

describe('GridSortMenu', () => {
  it("sorts by the chosen field in that field's usual direction", () => {
    render(<GridSortMenu options={options} />)

    fireEvent.click(screen.getByText('ra.action.sort: name'))
    fireEvent.click(screen.getByText('albums'))

    expect(setSort).toHaveBeenCalledWith('albumCount', 'DESC')
  })
})
