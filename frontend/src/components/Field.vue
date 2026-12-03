<script setup lang="ts">
import { useId } from 'vue'

defineProps<{ label: string, error?: string, hint?: string, optional?: boolean }>()
const id = useId()
</script>

<template>
  <div class="grid gap-1.5">
    <label :for="id" class="text-sm font-medium">
      {{ label }}<span v-if="optional" class="font-normal text-muted-foreground"> (optional)</span>
    </label>
    <slot :id="id" :invalid="!!error" :describedby="error || hint ? `${id}-msg` : undefined" />
    <p v-if="error" :id="`${id}-msg`" class="text-[13px] text-overdue">
      {{ error }}
    </p>
    <p v-else-if="hint" :id="`${id}-msg`" class="text-[13px] text-muted-foreground">
      {{ hint }}
    </p>
  </div>
</template>
