<script setup lang="ts">
import { computed } from 'vue'
import { compact, money } from '@/lib/format'

// Small dependency-free bar chart. One or two series per bucket; first series is the accent.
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
      class="flex items-end gap-1.5 sm:gap-2"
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
        <span class="mb-1 truncate text-center text-[11px] text-muted-foreground tabular-nums opacity-0 transition-opacity group-hover:opacity-100" :class="b.highlight && 'opacity-100'">
          {{ compact(b.values[0] ?? 0) }}
        </span>
        <div class="flex min-h-0 flex-1 items-end justify-center gap-0.5">
          <span
            v-for="(v, i) in b.values"
            :key="i"
            class="w-full max-w-7 rounded-t-[3px]"
            :class="i === 0 ? (b.highlight || series.length > 1 ? 'bg-cobalt' : 'bg-cobalt/45') : 'bg-chart-muted'"
            :style="{ height: `max(${(v / max) * 100}%, 2px)` }"
          />
        </div>
      </div>
    </div>
    <div class="mt-2 flex gap-1.5 sm:gap-2" aria-hidden="true">
      <span v-for="b in buckets" :key="b.label" class="flex-1 truncate text-center text-xs text-muted-foreground">
        <!-- 12 labels don't fit a phone: first letter only -->
        <template v-if="buckets.length > 8"><span class="sm:hidden">{{ b.label.slice(0, 1) }}</span><span class="max-sm:hidden">{{ b.label }}</span></template>
        <template v-else>{{ b.label }}</template>
      </span>
    </div>
    <figcaption v-if="series.length > 1" class="mt-3 flex gap-4 text-xs text-muted-foreground">
      <span v-for="(s, i) in series" :key="s" class="inline-flex items-center gap-1.5">
        <span class="size-2 rounded-[2px]" :class="i === 0 ? 'bg-cobalt' : 'bg-chart-muted'" />{{ s }}
      </span>
    </figcaption>
  </figure>
</template>
