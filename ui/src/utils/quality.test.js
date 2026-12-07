import { formatResolution, getQualityTier } from './quality'

describe('getQualityTier', () => {
  it.each([
    ['flac', 16, 44100, 'cd'],
    ['flac', 24, 48000, '24bit'],
    ['FLAC', 24, 96000, 'hires'],
    ['dsf', 1, 2822400, 'dsd'],
    ['m4a', 24, 96000, 'hires'],
    ['m4a', 0, 48000, ''],
    ['mp3', 0, 44100, ''],
    ['wma', 16, 44100, ''],
    ['flac', undefined, 44100, ''],
    ['flac', 16, undefined, ''],
  ])('%s %s/%s is "%s"', (suffix, bitDepth, sampleRate, expected) => {
    expect(getQualityTier({ suffix, bitDepth, sampleRate })).toBe(expected)
  })
})

describe('formatResolution', () => {
  it('shows bit depth and kHz for PCM', () => {
    expect(formatResolution('cd', 16, 44100)).toBe('16/44.1')
    expect(formatResolution('hires', 24, 96000)).toBe('24/96')
  })

  it('names the DSD rate', () => {
    expect(formatResolution('dsd', 1, 2822400)).toBe('DSD64')
    expect(formatResolution('dsd', 1, 5644800)).toBe('DSD128')
    expect(formatResolution('dsd', 1, 3072000)).toBe('DSD64')
  })
})
