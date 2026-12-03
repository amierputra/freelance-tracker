<script setup lang="ts">
import type { Component } from 'vue'

defineProps<{ icon: Component, title: string, description?: string }>()
</script>

<template>
  <div class="flex flex-col items-center px-6 py-14 text-center">
    <span class="grid size-10 place-items-center rounded-lg border bg-muted/50 text-muted-foreground">
      <component :is="icon" class="size-5" aria-hidden="true" />
    </span>
    <p class="mt-4 font-medium">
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
