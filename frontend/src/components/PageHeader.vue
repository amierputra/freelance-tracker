<script setup lang="ts">
import { ChevronLeft } from 'lucide-vue-next'

defineProps<{ title: string, description?: string, back?: { to: string, label: string }, mono?: boolean }>()
</script>

<template>
  <header class="mb-6">
    <RouterLink
      v-if="back"
      :to="back.to"
      class="mb-3 inline-flex items-center gap-1 rounded-full border bg-card px-3 py-1 text-xs font-medium text-muted-foreground shadow-xs transition-colors hover:text-foreground pointer-coarse:min-h-10"
    >
      <ChevronLeft class="size-3.5" aria-hidden="true" />{{ back.label }}
    </RouterLink>
    <div class="flex flex-wrap items-end justify-between gap-x-4 gap-y-3">
      <div class="min-w-0">
        <h1 class="font-display text-3xl font-bold tracking-[-0.03em] text-balance" :class="[!back && 'max-lg:sr-only', mono && 'font-mono tracking-tight']">
          {{ title }}
        </h1>
        <div v-if="description || $slots.description" class="mt-1 text-sm text-muted-foreground">
          <slot name="description">
            {{ description }}
          </slot>
        </div>
      </div>
      <div v-if="$slots.actions" class="flex flex-wrap items-center gap-2">
        <slot name="actions" />
      </div>
    </div>
  </header>
</template>
