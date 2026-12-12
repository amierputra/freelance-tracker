<script setup lang="ts">
import type { Component } from 'vue'

defineProps<{ icon: Component, title: string, description?: string }>()
</script>

<template>
  <div class="flex flex-col items-center px-6 py-14 text-center">
    <span class="grid size-12 place-items-center rounded-2xl bg-primary-soft text-primary">
      <component :is="icon" class="size-5" aria-hidden="true" />
    </span>
    <p class="mt-4 font-display text-base font-semibold tracking-[-0.01em]">
      {{ title }}
    </p>
    <p v-if="description" class="mt-1 max-w-sm text-sm text-pretty text-muted-foreground">
      {{ description }}
    </p>
    <div v-if="$slots.default" class="mt-5">
      <slot />
    </div>
  </div>
</template>
