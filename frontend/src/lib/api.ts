import type { ApiErrorBody } from '@/types/api'
import { ref } from 'vue'

export class ApiError extends Error {
  constructor(public status: number, message: string, public fields: Record<string, string> = {}) {
    super(message)
    this.name = 'ApiError'
  }
}

const AUTH_PAGES = ['/login', '/signup']

// Replaced by the router in main.ts; the default keeps the wrapper usable on its own.
let unauthorizedHandler = () => {
  window.location.assign(`/login?next=${encodeURIComponent(window.location.pathname + window.location.search)}`)
}
export function onUnauthorized(fn: () => void) {
  unauthorizedHandler = fn
}

/** Bumped after every successful write, so cheap shared data (badges) can refetch. */
export const mutations = ref(0)

type Method = 'GET' | 'POST' | 'PUT' | 'PATCH' | 'DELETE'

export async function api<T = void>(path: string, opts: { method?: Method, body?: unknown } = {}): Promise<T> {
  const method = opts.method ?? 'GET'
  const res = await fetch(`/api${path}`, {
    method,
    credentials: 'same-origin',
    headers: opts.body === undefined ? { Accept: 'application/json' } : { 'Accept': 'application/json', 'Content-Type': 'application/json' },
    body: opts.body === undefined ? undefined : JSON.stringify(opts.body),
  })

  if (!res.ok) {
    const data = await res.json().catch(() => null) as Partial<ApiErrorBody> | null
    if (res.status === 401 && !AUTH_PAGES.includes(window.location.pathname))
      unauthorizedHandler()
    throw new ApiError(res.status, data?.error || res.statusText || `Request failed (${res.status})`, data?.fields ?? {})
  }

  if (method !== 'GET')
    mutations.value++
  if (res.status === 204 || res.headers.get('content-length') === '0')
    return undefined as T
  return await res.json() as T
}

export function errorMessage(e: unknown) {
  return e instanceof Error ? e.message : 'Something went wrong'
}
