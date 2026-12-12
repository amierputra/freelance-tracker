<script setup lang="ts">
import type { Tone } from '@/lib/format'

defineProps<{ tone: Tone, label: string }>()

const styles: Record<Tone, string> = {
  overdue: 'bg-overdue-soft text-overdue',
  paid: 'bg-paid-soft text-paid',
  sent: 'bg-sent-soft text-sent',
  cobalt: 'bg-primary-soft text-primary',
  neutral: 'bg-muted text-muted-foreground',
}

const dot: Record<Tone, string> = {
  overdue: 'bg-overdue',
  paid: 'bg-paid',
  sent: 'bg-sent',
  cobalt: 'bg-primary',
  neutral: 'bg-pending',
}
</script>

<template>
  <span
    class="inline-flex h-6 items-center gap-1.5 rounded-full px-2.5 text-xs font-semibold whitespace-nowrap"
    :class="styles[tone]"
  >
    <span class="size-1.5 rounded-full" :class="dot[tone]" aria-hidden="true" />
    {{ label }}
  </span>
</template>
