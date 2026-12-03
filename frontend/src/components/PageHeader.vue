<script setup lang="ts">
import { ChevronLeft } from 'lucide-vue-next'

defineProps<{ title: string, description?: string, back?: { to: string, label: string }, mono?: boolean }>()
</script>

<template>
  <header class="mb-6">
    <RouterLink
      v-if="back"
      :to="back.to"
      class="mb-2 -ml-1 inline-flex items-center gap-0.5 rounded-md px-1 text-sm text-muted-foreground hover:text-foreground pointer-coarse:min-h-11"
    >
      <ChevronLeft class="size-4" aria-hidden="true" />{{ back.label }}
    </RouterLink>
    <div class="flex flex-wrap items-start justify-between gap-x-4 gap-y-3">
      <div class="min-w-0">
        <h1 class="text-2xl font-semibold tracking-[-0.02em] text-balance" :class="[!back && 'max-lg:sr-only', mono && 'font-mono tracking-normal']">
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
