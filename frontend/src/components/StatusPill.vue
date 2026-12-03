<script setup lang="ts">
import type { Tone } from '@/lib/format'

defineProps<{ tone: Tone, label: string }>()

const dot: Record<Tone, string> = {
  overdue: 'bg-overdue',
  paid: 'bg-paid',
  sent: 'bg-sent',
  neutral: 'bg-pending',
  cobalt: 'bg-cobalt',
}
</script>

<template>
  <span
    class="inline-flex h-6 items-center gap-1.5 rounded-full border px-2 text-xs font-medium whitespace-nowrap"
    :class="tone === 'overdue' ? 'border-overdue/25 bg-overdue/8 text-overdue' : 'text-foreground/80'"
  >
    <span class="size-1.5 rounded-full" :class="dot[tone]" aria-hidden="true" />
    {{ label }}
  </span>
</template>
