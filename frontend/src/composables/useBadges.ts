import type { Badges } from '@/types/api'
import { useDebounceFn } from '@vueuse/core'
import { ref, watch } from 'vue'
import { api, mutations } from '@/lib/api'

const badges = ref<Badges | null>(null)
async function refresh() {
  badges.value = await api<Badges>('/badges').catch(() => badges.value)
}
// Any write may change overdue counts.
watch(mutations, useDebounceFn(refresh, 300))

export function useBadges() {
  return { badges, refresh }
}
