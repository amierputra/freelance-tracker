<script setup lang="ts">
defineOptions({ inheritAttrs: false })
defineProps<{ perHour?: boolean, allowNegative?: boolean }>()
// An emptied box gives "" via v-model.number; send 0 so the server answers with a field error, not a JSON error
const model = defineModel<number>({ required: true, set: v => (typeof v === 'number' ? v : 0) })
</script>

<template>
  <div class="relative">
    <span class="pointer-events-none absolute top-1/2 left-3 -translate-y-1/2 text-sm text-muted-foreground" aria-hidden="true">RM</span>
    <input
      v-model.number="model"
      v-bind="$attrs"
      type="number"
      inputmode="decimal"
      step="0.01"
      :min="allowNegative ? undefined : 0"
      class="h-9 w-full rounded-md border border-input bg-card pl-10 text-base tabular-nums outline-none transition-[box-shadow] focus-visible:border-ring focus-visible:ring-3 focus-visible:ring-ring/25 aria-invalid:border-destructive md:text-sm pointer-coarse:h-11 dark:bg-input/30"
      :class="perHour ? 'pr-12' : 'pr-3'"
    >
    <span v-if="perHour" class="pointer-events-none absolute top-1/2 right-3 -translate-y-1/2 text-sm text-muted-foreground" aria-hidden="true">/ h</span>
  </div>
</template>
