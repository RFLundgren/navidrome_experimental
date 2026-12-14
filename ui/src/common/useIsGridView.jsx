import { useSelector } from 'react-redux'

export const useIsGridView = (resource) =>
  useSelector((state) => !!state.listView?.[resource]?.grid)
