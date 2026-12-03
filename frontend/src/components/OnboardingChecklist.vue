<script setup lang="ts">
import type { Onboarding } from '@/types/api'
import { Check, ChevronRight, X } from 'lucide-vue-next'
import { computed } from 'vue'
import { Button } from '@/components/ui/button'
import { useApi } from '@/composables/useApi'
import { api } from '@/lib/api'

const { data, refresh } = useApi<Onboarding>('/onboarding')
const visible = computed(() => data.value && !data.value.allDone && !data.value.dismissed)
const done = computed(() => data.value?.steps.filter(s => s.done).length ?? 0)

async function dismiss() {
  await api('/onboarding/dismiss', { method: 'POST', body: { dismissed: true } }).catch(() => {})
  await refresh()
}
defineExpose({ refresh })
</script>

<template>
  <section v-if="visible && data" class="card" aria-labelledby="onboarding-title">
    <div class="flex items-start gap-4 px-5 pt-4">
      <div class="min-w-0 flex-1">
        <h2 id="onboarding-title" class="font-semibold">
          Getting started
        </h2>
        <p class="text-sm text-muted-foreground">
          {{ done }} of {{ data.steps.length }} steps done
        </p>
      </div>
      <Button variant="ghost" size="icon-sm" aria-label="Hide getting started" @click="dismiss">
        <X />
      </Button>
    </div>
    <div class="mx-5 mt-3 h-1 overflow-hidden rounded-full bg-muted">
      <div class="h-full rounded-full bg-cobalt transition-[width] duration-300" :style="{ width: `${(done / data.steps.length) * 100}%` }" />
    </div>
    <ol class="grid gap-px p-2 sm:grid-cols-5 sm:gap-2 sm:p-3">
      <li v-for="(s, i) in data.steps" :key="s.key">
        <RouterLink
          :to="s.to"
          class="flex h-full min-h-11 items-center gap-3 rounded-lg px-3 py-2 text-sm transition-colors hover:bg-accent sm:flex-col sm:items-start sm:gap-2 sm:border sm:p-3"
        >
          <span
            class="grid size-5 shrink-0 place-items-center rounded-full border text-[11px] font-medium tabular-nums"
            :class="s.done ? 'border-transparent bg-primary text-primary-foreground' : 'text-muted-foreground'"
          >
            <Check v-if="s.done" class="size-3" aria-label="Done" />
            <template v-else>{{ i + 1 }}</template>
          </span>
          <span class="flex-1" :class="s.done ? 'text-muted-foreground line-through' : 'font-medium'">{{ s.label }}</span>
          <ChevronRight v-if="!s.done" class="size-4 text-muted-foreground sm:hidden" aria-hidden="true" />
        </RouterLink>
      </li>
    </ol>
  </section>
</template>
