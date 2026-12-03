import type { MaybeRefOrGetter } from 'vue'
import { ref, shallowRef, toValue, watch } from 'vue'
import { api, ApiError } from '@/lib/api'

/** GET a resource and refetch when the path changes. `data` keeps the last good value during refreshes. */
export function useApi<T>(path: MaybeRefOrGetter<string | null>) {
  const data = shallowRef<T | null>(null)
  const error = ref<ApiError | null>(null)
  const loading = ref(false)

  async function refresh() {
    const p = toValue(path)
    if (!p)
      return
    loading.value = true
    try {
      data.value = await api<T>(p)
      error.value = null
    }
    catch (e) {
      error.value = e instanceof ApiError ? e : new ApiError(0, String(e))
    }
    finally {
      loading.value = false
    }
  }

  watch(() => toValue(path), refresh, { immediate: true })
  return { data, error, loading, refresh }
}
