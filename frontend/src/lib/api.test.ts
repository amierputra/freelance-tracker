import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { api, ApiError, mutations, onUnauthorized } from './api'

function respond(status: number, body?: unknown) {
  vi.stubGlobal('fetch', vi.fn(async () => new Response(body === undefined ? null : JSON.stringify(body), {
    status,
    headers: body === undefined ? {} : { 'Content-Type': 'application/json' },
  })))
}

describe('api wrapper', () => {
  const unauthorized = vi.fn()
  beforeEach(() => {
    onUnauthorized(unauthorized)
    unauthorized.mockReset()
    window.history.replaceState(null, '', '/projects')
  })
  afterEach(() => vi.unstubAllGlobals())

  it('sends JSON and returns the parsed body', async () => {
    respond(201, { id: 1 })
    const before = mutations.value
    await expect(api('/clients', { method: 'POST', body: { name: 'A' } })).resolves.toEqual({ id: 1 })
    const [url, init] = vi.mocked(fetch).mock.calls[0]!
    expect(url).toBe('/api/clients')
    expect(init).toMatchObject({ method: 'POST', credentials: 'same-origin', body: '{"name":"A"}' })
    expect((init!.headers as Record<string, string>)['Content-Type']).toBe('application/json')
    expect(mutations.value).toBe(before + 1)
  })

  it('returns undefined for 204', async () => {
    respond(204)
    await expect(api('/clients/1', { method: 'DELETE' })).resolves.toBeUndefined()
  })

  it('exposes 422 field errors', async () => {
    respond(422, { error: 'Please check the highlighted fields', fields: { email: 'Invalid email' } })
    const err = await api('/clients', { method: 'POST', body: {} }).catch(e => e)
    expect(err).toBeInstanceOf(ApiError)
    expect(err.status).toBe(422)
    expect(err.message).toBe('Please check the highlighted fields')
    expect(err.fields).toEqual({ email: 'Invalid email' })
    expect(unauthorized).not.toHaveBeenCalled()
  })

  it('redirects on 401 outside auth pages', async () => {
    respond(401, { error: 'Unauthorized' })
    await expect(api('/dashboard')).rejects.toMatchObject({ status: 401 })
    expect(unauthorized).toHaveBeenCalledOnce()
  })

  it('does not redirect on 401 from the login page', async () => {
    window.history.replaceState(null, '', '/login')
    respond(401, { error: 'Invalid email or password' })
    await expect(api('/auth/login', { method: 'POST', body: {} })).rejects.toMatchObject({ message: 'Invalid email or password' })
    expect(unauthorized).not.toHaveBeenCalled()
  })

  it('falls back to status text when the body is not JSON', async () => {
    vi.stubGlobal('fetch', vi.fn(async () => new Response('boom', { status: 500, statusText: 'Internal Server Error' })))
    await expect(api('/x')).rejects.toMatchObject({ status: 500, message: 'Internal Server Error', fields: {} })
  })
})
