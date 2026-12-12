<script setup lang="ts" generic="T extends string | number | null">
import { ChevronDown } from 'lucide-vue-next'

defineOptions({ inheritAttrs: false })

defineProps<{ options: { value: T, label: string }[] }>()
const model = defineModel<T>()
</script>

<template>
  <div class="relative">
    <select
      v-model="model"
      v-bind="$attrs"
      class="h-10 w-full appearance-none rounded-xl border border-input bg-card pr-9 pl-3.5 text-base shadow-[0_1px_2px_rgb(25_21_40/0.03)] transition-[box-shadow,border-color] outline-none focus-visible:border-ring focus-visible:ring-3 focus-visible:ring-ring/20 aria-invalid:border-destructive disabled:opacity-50 md:text-sm pointer-coarse:h-11 dark:bg-card/80"
    >
      <option v-for="o in options" :key="String(o.value)" :value="o.value">
        {{ o.label }}
      </option>
    </select>
    <ChevronDown class="pointer-events-none absolute top-1/2 right-3 size-4 -translate-y-1/2 text-muted-foreground" aria-hidden="true" />
  </div>
</template>
