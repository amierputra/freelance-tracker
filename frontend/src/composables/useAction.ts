import { ref } from 'vue'
import { toast } from 'vue-sonner'
import { ApiError, errorMessage } from '@/lib/api'

/**
 * Runs a mutation with a busy key, toasts failures, and collects 422 field errors.
 * Returns the result, or undefined when it failed.
 */
export function useAction() {
  const busy = ref<string | null>(null)
  const errors = ref<Record<string, string>>({})

  async function run<T>(key: string, fn: () => Promise<T>, opts: { success?: string } = {}): Promise<T | undefined> {
    busy.value = key
    errors.value = {}
    try {
      const result = await fn()
      if (opts.success)
        toast.success(opts.success)
      return result
    }
    catch (e) {
      if (e instanceof ApiError && e.status === 401)
        return undefined
      if (e instanceof ApiError && Object.keys(e.fields).length)
        errors.value = e.fields
      toast.error(errorMessage(e))
      return undefined
    }
    finally {
      busy.value = null
    }
  }

  return { busy, errors, run }
}
