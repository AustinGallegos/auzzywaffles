import { describe, it, expect } from 'vitest'
import { formatTime } from './time'

describe('formatTime', () => {
  it('formats durations under a minute', () => {
    expect(formatTime(45000)).toBe('0:45')
  })

  it('formats minutes and seconds', () => {
    expect(formatTime(61000)).toBe('1:01')
  })

  it('formats hours, minutes, and seconds', () => {
    const duration = 2 * 60 * 60 * 1000 + 5 * 60 * 1000 + 7 * 1000
    expect(formatTime(duration)).toBe('2:05:07')
  })

  it('formats days, hours, minutes, and seconds', () => {
    const duration =
      24 * 60 * 60 * 1000 +
      2 * 60 * 60 * 1000 +
      3 * 60 * 1000 +
      4 * 1000
    expect(formatTime(duration)).toBe('1d 02:03:04')
  })
})
