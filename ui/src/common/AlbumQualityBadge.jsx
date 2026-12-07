import React from 'react'
import PropTypes from 'prop-types'
import { makeStyles } from '@material-ui/core/styles'
import clsx from 'clsx'
import {
  formatResolution,
  qualityColors,
  qualityTierNames,
} from '../utils/quality'

const tierStyles = (colors) =>
  Object.fromEntries(
    Object.entries(colors).map(([tier, color]) => [
      `&[data-tier="${tier}"]`,
      { color, borderColor: color },
    ]),
  )

const useStyles = makeStyles(
  (theme) => ({
    badge: {
      display: 'inline-block',
      padding: '1px 5px',
      border: '1px solid',
      borderRadius: 4,
      fontSize: '11px',
      fontWeight: 700,
      lineHeight: 1.4,
      whiteSpace: 'nowrap',
      ...tierStyles(qualityColors[theme.palette.type]),
    },
    // Sits on top of cover art, so it needs its own background in every theme
    overlay: {
      position: 'absolute',
      top: 6,
      right: 6,
      zIndex: 1,
      pointerEvents: 'none',
      backgroundColor: 'rgba(0,0,0,0.75)',
      ...tierStyles(qualityColors.dark),
    },
  }),
  { name: 'NDAlbumQualityBadge' },
)

export const AlbumQualityBadge = ({ record, overlay, className }) => {
  const classes = useStyles()
  const {
    qualityTier: tier,
    qualityBitDepth: bitDepth,
    qualitySampleRate: sampleRate,
  } = record || {}

  if (!qualityTierNames[tier]) {
    return null
  }

  return (
    <span
      className={clsx(classes.badge, overlay && classes.overlay, className)}
      data-tier={tier}
    >
      {sampleRate
        ? formatResolution(tier, bitDepth, sampleRate)
        : qualityTierNames[tier]}
    </span>
  )
}

AlbumQualityBadge.propTypes = {
  record: PropTypes.object,
  overlay: PropTypes.bool,
  className: PropTypes.string,
}
