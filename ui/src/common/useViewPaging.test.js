import { renderHook } from '@testing-library/react-hooks'
import { describe, it, expect, vi, beforeEach } from 'vitest'
import { usePerPageWithin } from './useViewPaging'

let perPage
const setPerPage = vi.fn()

vi.mock('react-admin', () => ({
  useListContext: () => ({ perPage, setPerPage }),
}))
vi.mock('./Pagination', () => ({ Pagination: () => null }))

describe('usePerPageWithin', () => {
  beforeEach(() => setPerPage.mockClear())

  it('replaces a page size carried over from the other view', () => {
    perPage = 36
    renderHook(() => usePerPageWithin([15, 25, 50], 15))

    expect(setPerPage).toHaveBeenCalledWith(15)
  })

  it('keeps a page size this view offers', () => {
    perPage = 25
    renderHook(() => usePerPageWithin([15, 25, 50], 15))

    expect(setPerPage).not.toHaveBeenCalled()
  })
})
