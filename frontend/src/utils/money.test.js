import { describe, it, expect } from 'vitest'
import { formatDollars } from './money'

describe('formatDollars', () => {
  it('formats positive numbers with waffle token and commas', () => {
    expect(formatDollars(1234567)).toBe('🧇1,234,567')
  })

  it('formats negative numbers with leading -🧇', () => {
    expect(formatDollars(-1234)).toBe('-🧇1,234')
  })

  it('formats zero as 🧇0', () => {
    expect(formatDollars(0)).toBe('🧇0')
  })

  it('formats positive decimals with cents', () => {
    expect(formatDollars(1234.56)).toBe('🧇1,234.56')
  })

  it('formats negative decimals with cents', () => {
    expect(formatDollars(-1234.56)).toBe('-🧇1,234.56')
  })
})
