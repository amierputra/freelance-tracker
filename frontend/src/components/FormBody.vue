<script setup lang="ts">
import { Button } from '@/components/ui/button'

// Shared form layout for FormPanel: scrolling fields plus a sticky footer.
defineProps<{ submitLabel: string, busy?: boolean }>()
defineEmits<{ submit: [], cancel: [] }>()
</script>

<template>
  <form class="flex min-h-0 flex-1 flex-col" novalidate @submit.prevent="$emit('submit')">
    <div class="grid flex-1 content-start gap-4 px-5 py-5 sm:px-6">
      <slot />
    </div>
    <div class="sticky bottom-0 flex justify-end gap-2 border-t bg-background px-5 py-3 sm:px-6">
      <Button type="button" variant="ghost" @click="$emit('cancel')">
        Cancel
      </Button>
      <Button type="submit" :disabled="busy">
        {{ submitLabel }}
      </Button>
    </div>
  </form>
</template>
