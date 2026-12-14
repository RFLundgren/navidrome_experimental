import { cloneElement } from 'react'
import { useListContext } from 'react-admin'
import { useScrollRestoration } from './useScrollRestoration'

// Waits for rows: restoring into an unrendered list leaves the page too short to hold the offset.
export const ScrollRestorer = ({ children, ...rest }) => {
  const { loaded, total } = useListContext()
  useScrollRestoration(loaded && total > 0)
  return cloneElement(children, rest)
}
