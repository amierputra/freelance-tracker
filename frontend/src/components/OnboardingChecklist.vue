<script setup lang="ts">
import type { Onboarding } from '@/types/api'
import { Check, ChevronRight, Sparkles, X } from 'lucide-vue-next'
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
  <section v-if="visible && data" class="card overflow-hidden p-5" aria-labelledby="onboarding-title">
    <div class="flex items-start gap-3">
      <span class="grid size-9 shrink-0 place-items-center rounded-2xl bg-primary-soft text-primary">
        <Sparkles class="size-4" aria-hidden="true" />
      </span>
      <div class="min-w-0 flex-1">
        <h2 id="onboarding-title" class="font-display text-base font-bold tracking-[-0.02em]">
          Getting started
        </h2>
        <p class="text-xs text-muted-foreground">
          {{ done }} of {{ data.steps.length }} setup steps complete
        </p>
      </div>
      <Button variant="ghost" size="icon-sm" aria-label="Hide getting started" @click="dismiss">
        <X />
      </Button>
    </div>
    <div class="mt-3.5 h-1.5 overflow-hidden rounded-full bg-muted">
      <div class="h-full rounded-full bg-primary transition-[width] duration-300" :style="{ width: `${(done / data.steps.length) * 100}%` }" />
    </div>
    <ol class="mt-3.5 grid gap-1.5 sm:grid-cols-2">
      <li v-for="(s, i) in data.steps" :key="s.key">
        <RouterLink
          :to="s.to"
          class="flex min-h-11 items-center gap-3 rounded-2xl border px-3 py-2.5 text-sm transition-colors hover:bg-hover"
          :class="s.done ? 'border-transparent bg-muted/40' : 'border-border bg-card'"
        >
          <span
            class="grid size-6 shrink-0 place-items-center rounded-full text-xs font-semibold tabular-nums"
            :class="s.done ? 'bg-paid text-white' : 'bg-primary-soft text-primary'"
          >
            <Check v-if="s.done" class="size-3.5" aria-label="Done" />
            <template v-else>{{ i + 1 }}</template>
          </span>
          <span class="flex-1 truncate" :class="s.done ? 'text-muted-foreground line-through' : 'font-medium'">{{ s.label }}</span>
          <ChevronRight v-if="!s.done" class="size-4 text-muted-foreground" aria-hidden="true" />
        </RouterLink>
      </li>
    </ol>
  </section>
</template>
