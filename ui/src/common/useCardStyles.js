import { makeStyles } from '@material-ui/core/styles'

export const useCardStyles = makeStyles(
  (theme) => ({
    root: { margin: '20px', display: 'grid' },
    cover: {
      position: 'relative',
      width: '100%',
      aspectRatio: '1',
      overflow: 'hidden',
      borderRadius: '4px',
    },
    fill: { width: '100%', height: '100%' },
    // Holds the cover and the buttons laid over it.
    coverBox: {
      position: 'relative',
      '&:hover $overlay, &:focus-within $overlay': {
        opacity: 1,
        pointerEvents: 'auto',
      },
    },
    link: {
      display: 'block',
      textDecoration: 'none',
      color: 'inherit',
      cursor: 'pointer',
    },
    // Shown on hover where there is a pointer to hover with, and always on touch screens.
    overlay: {
      position: 'absolute',
      left: 0,
      right: 0,
      bottom: 0,
      display: 'flex',
      justifyContent: 'flex-end',
      background: 'linear-gradient(to top, rgba(0,0,0,0.7), rgba(0,0,0,0))',
      color: 'white',
      transition: 'opacity 150ms ease-out',
      '@media (hover: hover)': { opacity: 0, pointerEvents: 'none' },
    },
    name: {
      fontSize: '14px',
      color: theme.palette.type === 'dark' ? '#eee' : 'black',
      overflow: 'hidden',
      whiteSpace: 'nowrap',
      textOverflow: 'ellipsis',
      marginTop: '8px',
    },
    subtitle: {
      display: 'block',
      fontSize: '12px',
      color: theme.palette.type === 'dark' ? '#c5c5c5' : '#696969',
      overflow: 'hidden',
      whiteSpace: 'nowrap',
      textOverflow: 'ellipsis',
    },
    missing: { opacity: 0.3 },
  }),
  { name: 'NDCardGrid' },
)
