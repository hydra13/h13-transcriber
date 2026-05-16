import { describe, expect, it } from 'vitest'

import { formatPercent, formatTimestamp } from './format'

describe('formatTimestamp', () => {
  it('formats milliseconds as zero-padded hours minutes and seconds', () => {
    expect(formatTimestamp(3_723_900)).toBe('01:02:03')
  })

  it('clamps negative timestamps to zero', () => {
    expect(formatTimestamp(-1200)).toBe('00:00:00')
  })
})

describe('formatPercent', () => {
  it('formats a fractional progress value as a rounded percentage', () => {
    expect(formatPercent(0.346)).toBe('35%')
  })

  it('clamps values outside the progress range', () => {
    expect(formatPercent(1.4)).toBe('100%')
    expect(formatPercent(-0.2)).toBe('0%')
  })
})
