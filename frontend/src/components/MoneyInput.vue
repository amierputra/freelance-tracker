<script setup lang="ts">
defineOptions({ inheritAttrs: false })
defineProps<{ perHour?: boolean, allowNegative?: boolean }>()
// An emptied box gives "" via v-model.number; send 0 so the server answers with a field error, not a JSON error
const model = defineModel<number>({ required: true, set: v => (typeof v === 'number' ? v : 0) })
</script>

<template>
  <div class="relative">
    <span class="pointer-events-none absolute top-1/2 left-3.5 -translate-y-1/2 font-mono text-xs font-medium text-muted-foreground" aria-hidden="true">RM</span>
    <input
      v-model.number="model"
      v-bind="$attrs"
      type="number"
      inputmode="decimal"
      step="0.01"
      :min="allowNegative ? undefined : 0"
      class="h-10 w-full rounded-xl border border-input bg-card pl-10 font-mono text-base tabular-nums shadow-[0_1px_2px_rgb(25_21_40/0.03)] transition-[box-shadow,border-color] outline-none focus-visible:border-ring focus-visible:ring-3 focus-visible:ring-ring/20 aria-invalid:border-destructive md:text-sm pointer-coarse:h-11 dark:bg-card/80"
      :class="perHour ? 'pr-12' : 'pr-3.5'"
    >
    <span v-if="perHour" class="pointer-events-none absolute top-1/2 right-3.5 -translate-y-1/2 font-mono text-xs text-muted-foreground" aria-hidden="true">/ h</span>
  </div>
</template>
