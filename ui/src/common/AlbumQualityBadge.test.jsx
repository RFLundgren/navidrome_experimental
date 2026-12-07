import * as React from 'react'
import { cleanup, render, screen } from '@testing-library/react'
import { AlbumQualityBadge } from './AlbumQualityBadge'

describe('<AlbumQualityBadge />', () => {
  afterEach(cleanup)

  it('shows the resolution when all tracks match', () => {
    render(
      <AlbumQualityBadge
        record={{
          qualityTier: 'hires',
          qualityBitDepth: 24,
          qualitySampleRate: 96000,
        }}
      />,
    )
    expect(screen.getByText('24/96')).toHaveAttribute('data-tier', 'hires')
  })

  it('shows the tier name for mixed resolutions', () => {
    render(<AlbumQualityBadge record={{ qualityTier: 'cd' }} />)
    expect(screen.getByText('CD')).toBeInTheDocument()
  })

  it('renders nothing without a tier', () => {
    const { container } = render(<AlbumQualityBadge record={{}} />)
    expect(container).toBeEmptyDOMElement()
  })
})
