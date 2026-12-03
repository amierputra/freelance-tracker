import { ref } from 'vue'

export interface ConfirmOptions {
  title: string
  description?: string
  confirmLabel?: string
  /** User must type this text to enable the confirm button. */
  requireText?: string
  destructive?: boolean
}

export const confirmState = ref<(ConfirmOptions & { resolve: (ok: boolean) => void }) | null>(null)

/** Promise-based confirm dialog rendered once by <ConfirmDialog /> in App.vue. */
export function useConfirm() {
  return (opts: ConfirmOptions) => new Promise<boolean>((resolve) => {
    confirmState.value = { destructive: true, ...opts, resolve }
  })
}
