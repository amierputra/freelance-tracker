<script setup lang="ts">
import { computed } from 'vue'
import { compact, money } from '@/lib/format'

// Studio Focus pill-bar chart. One or two series per bucket; first series is the brand accent.
const props = defineProps<{
  buckets: { label: string, values: number[], highlight?: boolean }[]
  series: string[]
  height?: number
}>()

const max = computed(() => Math.max(1, ...props.buckets.flatMap(b => b.values)))
const summary = computed(() => props.buckets.map(b => `${b.label}: ${b.values.map((v, i) => `${props.series[i]} ${money(v)}`).join(', ')}`).join('; '))
</script>

<template>
  <figure>
    <div
      class="flex items-end gap-2 sm:gap-2.5"
      :style="{ height: `${height ?? 160}px` }"
      role="img"
      :aria-label="summary"
    >
      <div
        v-for="b in buckets"
        :key="b.label"
        class="group flex h-full min-w-0 flex-1 flex-col justify-end"
        :title="`${b.label} · ${b.values.map((v, i) => `${series[i]} ${money(v)}`).join(' · ')}`"
        aria-hidden="true"
      >
        <span
          class="mb-1.5 truncate text-center font-mono text-[11px] font-medium tabular-nums transition-opacity group-hover:opacity-100"
          :class="b.highlight ? 'text-primary opacity-100' : 'text-muted-foreground opacity-0'"
        >
          {{ compact(b.values[0] ?? 0) }}
        </span>
        <div class="flex min-h-0 flex-1 items-end justify-center gap-1">
          <span
            v-for="(v, i) in b.values"
            :key="i"
            class="w-full max-w-9 rounded-full transition-all duration-200 group-hover:brightness-95"
            :class="i === 0
              ? (b.highlight ? 'bg-primary shadow-xs' : series.length > 1 ? 'bg-primary' : 'bg-primary-soft group-hover:bg-primary/40')
              : 'bg-chart-muted'"
            :style="{ height: `max(${(v / max) * 100}%, 6px)` }"
          />
        </div>
      </div>
    </div>
    <div class="mt-2.5 flex gap-2 sm:gap-2.5" aria-hidden="true">
      <span
        v-for="b in buckets"
        :key="b.label"
        class="flex-1 truncate text-center text-xs"
        :class="b.highlight ? 'font-semibold text-foreground' : 'text-muted-foreground'"
      >
        <template v-if="buckets.length > 8">
          <span class="sm:hidden">{{ b.label.slice(0, 1) }}</span>
          <span class="max-sm:hidden">{{ b.label }}</span>
        </template>
        <template v-else>
          {{ b.label }}
        </template>
      </span>
    </div>
    <figcaption v-if="series.length > 1" class="mt-4 flex gap-5 text-xs font-medium text-muted-foreground">
      <span v-for="(s, i) in series" :key="s" class="inline-flex items-center gap-2">
        <span class="size-2.5 rounded-full" :class="i === 0 ? 'bg-primary' : 'bg-chart-muted'" />{{ s }}
      </span>
    </figcaption>
  </figure>
</template>
