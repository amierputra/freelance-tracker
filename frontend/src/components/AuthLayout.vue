<script setup lang="ts">
defineProps<{ title: string, description: string }>()
</script>

<template>
  <main class="relative grid min-h-dvh place-items-center overflow-hidden px-4 py-12">
    <!-- Subtle Royal Iris ambient glow -->
    <div
      class="pointer-events-none absolute -top-32 left-1/2 size-[520px] -translate-x-1/2 rounded-full opacity-25 blur-3xl"
      :style="{ background: 'radial-gradient(circle, var(--primary) 0%, transparent 70%)' }"
      aria-hidden="true"
    />

    <div class="relative z-[1] w-full max-w-md">
      <div class="mb-7 flex items-center justify-center gap-2.5">
        <span class="grid size-10 place-items-center rounded-[13px] bg-primary font-display text-sm font-bold text-primary-foreground shadow-sm">
          FT
        </span>
        <span class="font-display text-xl font-bold tracking-[-0.03em]">
          Freelance Tracker
        </span>
      </div>

      <div class="card p-6 sm:p-8">
        <h1 class="font-display text-2xl font-bold tracking-[-0.03em]">
          {{ title }}
        </h1>
        <p class="mt-1.5 text-sm text-muted-foreground">
          {{ description }}
        </p>
        <div class="mt-6">
          <slot />
        </div>
      </div>
    </div>
  </main>
</template>
