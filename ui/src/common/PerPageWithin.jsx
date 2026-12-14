import { cloneElement } from 'react'
import { usePerPageWithin } from './useViewPaging'

// Lives inside <List>, where the list's current page size can be read.
export const PerPageWithin = ({ allowed, fallback, children, ...rest }) => {
  usePerPageWithin(allowed, fallback)
  return cloneElement(children, rest)
}
