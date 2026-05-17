import { describe, it, expect, vi, afterEach } from 'vitest'

vi.mock('axios', () => ({
  default: { create: vi.fn() },
}))

const ORIGINAL_BASE_URL = import.meta.env.VITE_API_BASE_URL

afterEach(() => {
  vi.resetModules()
  vi.clearAllMocks()
  if (ORIGINAL_BASE_URL === undefined) {
    delete import.meta.env.VITE_API_BASE_URL
  } else {
    import.meta.env.VITE_API_BASE_URL = ORIGINAL_BASE_URL
  }
})

describe('API configuration', () => {
  it('instantiates axios with baseURL and withCredentials', async () => {
    const baseURL = 'https://example.com'
    import.meta.env.VITE_API_BASE_URL = baseURL
    await import('./api.js')
    const axios = (await import('axios')).default
    expect(axios.create).toHaveBeenCalledWith({
      baseURL,
      withCredentials: true,
    })
  })

  it('throws when VITE_API_BASE_URL is missing', async () => {
    delete import.meta.env.VITE_API_BASE_URL
    await expect(import('./config.js')).rejects.toThrow(
      'VITE_API_BASE_URL is not defined'
    )
  })
})
