// Mirrors the tier rules in model/quality.go
const losslessSuffixes = new Set([
  'flac',
  'alac',
  'ape',
  'shn',
  'wv',
  'wvp',
  'tak',
  'wav',
  'aif',
  'aiff',
  'm4a',
])

export const qualityTierNames = {
  dsd: 'DSD',
  hires: 'HI-RES',
  '24bit': '24-BIT',
  cd: 'CD',
}

export const qualityColors = {
  light: {
    dsd: '#7B1FA2',
    hires: '#8D6100',
    '24bit': '#1565C0',
    cd: '#2E7D32',
  },
  dark: {
    dsd: '#CE93D8',
    hires: '#FFCA28',
    '24bit': '#64B5F6',
    cd: '#81C784',
  },
}

export const getQualityTier = ({ suffix, bitDepth, sampleRate } = {}) => {
  const ext = (suffix || '').toLowerCase()
  if (ext === 'dsf' || ext === 'dff' || bitDepth === 1) return 'dsd'
  if (!losslessSuffixes.has(ext) || !(bitDepth > 0) || !(sampleRate > 0)) {
    return ''
  }
  if (sampleRate > 48000) return 'hires'
  if (bitDepth > 16) return '24bit'
  return 'cd'
}

const dsdMultiples = [64, 128, 256, 512]

// "DSD64", "DSD128"... or "24/96", "16/44.1"
export const formatResolution = (tier, bitDepth, sampleRate) => {
  if (tier === 'dsd') {
    if (!(sampleRate > 0)) return qualityTierNames.dsd
    const ratio = sampleRate / 44100
    const multiple = dsdMultiples.reduce((best, m) =>
      Math.abs(m - ratio) < Math.abs(best - ratio) ? m : best,
    )
    return `DSD${multiple}`
  }
  return `${bitDepth}/${sampleRate / 1000}`
}
