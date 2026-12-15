import { describe, it, expect } from 'vitest'
import { hasRadioImage } from './helper'

describe('hasRadioImage', () => {
  it('is true for an uploaded image or a logo the server found', () => {
    expect(hasRadioImage({ uploadedImage: 'r1_logo.png' })).toBe(true)
    expect(hasRadioImage({ imageHash: 'abc123' })).toBe(true)
  })

  it('is false when the station has no image', () => {
    expect(hasRadioImage({})).toBe(false)
    expect(hasRadioImage({ imageAbsent: true })).toBe(false)
  })
})
