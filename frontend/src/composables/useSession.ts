import type { User } from '@/types/api'
import { ref } from 'vue'
import { api, ApiError } from '@/lib/api'

const user = ref<User | null>(null)
let loaded = false

/** The signed-in user, loaded once per page load. */
export function useSession() {
  async function load() {
    if (loaded)
      return user.value
    try {
      user.value = await api<User>('/auth/me')
    }
    catch (e) {
      if (!(e instanceof ApiError && e.status === 401))
        throw e
      user.value = null
    }
    loaded = true
    return user.value
  }

  function set(u: User | null) {
    user.value = u
    loaded = true
  }

  async function logout() {
    await api('/auth/logout', { method: 'POST' }).catch(() => {})
    set(null)
  }

  return { user, load, set, logout }
}
