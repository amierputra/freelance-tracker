<script setup lang="ts">
defineProps<{ title: string, description: string }>()
</script>

<template>
  <main class="grid min-h-dvh place-items-center px-4 py-10">
    <div class="w-full max-w-sm">
      <div class="mb-8 flex items-center gap-2 font-semibold tracking-[-0.01em]">
        <img src="/favicon.svg" alt="" class="size-7 dark:invert">
        Freelance Tracker
      </div>
      <h1 class="text-2xl font-semibold tracking-[-0.02em]">
        {{ title }}
      </h1>
      <p class="mt-1 text-sm text-muted-foreground">
        {{ description }}
      </p>
      <div class="mt-6">
        <slot />
      </div>
    </div>
  </main>
</template>
