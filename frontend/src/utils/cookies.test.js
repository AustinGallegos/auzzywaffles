import { describe, it, expect, afterEach } from 'vitest'
import { getCookie } from './cookies'

afterEach(() => {
  document.cookie.split(';').forEach((cookie) => {
    const eqPos = cookie.indexOf('=')
    const name = eqPos > -1 ? cookie.slice(0, eqPos) : cookie
    document.cookie = `${name}=;expires=Thu, 01 Jan 1970 00:00:00 GMT`
  })
})

describe('getCookie', () => {
  it('returns the cookie value when present', () => {
    document.cookie = 'token=abc123'
    expect(getCookie('token')).toBe('abc123')
  })

  it('decodes encoded cookie values', () => {
    const encoded = encodeURIComponent('abc def')
    document.cookie = `token=${encoded}`
    expect(getCookie('token')).toBe('abc def')
  })

  it('returns undefined for missing cookie', () => {
    document.cookie = 'token=abc123'
    expect(getCookie('missing')).toBeUndefined()
  })
})
