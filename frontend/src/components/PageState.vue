<script setup lang="ts">
import type { ApiError } from '@/lib/api'
import { AlertCircle, FileQuestion } from 'lucide-vue-next'
import EmptyState from '@/components/EmptyState.vue'
import { Button } from '@/components/ui/button'
import { Skeleton } from '@/components/ui/skeleton'

// Loading skeleton / not found / error wrapper. The default slot renders once data exists.
defineProps<{ ready: boolean, error: ApiError | null, rows?: number }>()
defineEmits<{ retry: [] }>()
</script>

<template>
  <slot v-if="ready" />
  <EmptyState v-else-if="error?.status === 404" :icon="FileQuestion" title="Not found" description="It may have been deleted, or the link is wrong.">
    <Button as-child variant="outline">
      <RouterLink to="/">
        Back to Today
      </RouterLink>
    </Button>
  </EmptyState>
  <EmptyState v-else-if="error && error.status !== 401" :icon="AlertCircle" title="Couldn't load this page" :description="error.message">
    <Button variant="outline" @click="$emit('retry')">
      Try again
    </Button>
  </EmptyState>
  <div v-else class="grid gap-5" aria-busy="true" aria-label="Loading">
    <Skeleton class="h-9 w-64 rounded-full" />
    <div class="grid gap-5 lg:grid-cols-[minmax(0,1.35fr)_minmax(20rem,0.95fr)]">
      <div class="grid gap-3">
        <Skeleton v-for="i in rows ?? 4" :key="i" class="h-20 rounded-[18px]" />
      </div>
      <div class="grid content-start gap-4">
        <Skeleton class="h-48 rounded-[22px]" />
        <Skeleton class="h-44 rounded-[20px]" />
      </div>
    </div>
  </div>
</template>
