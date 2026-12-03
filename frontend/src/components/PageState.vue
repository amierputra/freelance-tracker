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
  <div v-else class="grid gap-4" aria-busy="true" aria-label="Loading">
    <Skeleton class="h-8 w-56" />
    <div class="grid grid-cols-2 gap-3 lg:grid-cols-4">
      <Skeleton v-for="i in 4" :key="i" class="h-20 rounded-xl" />
    </div>
    <div class="card divide-y">
      <div v-for="i in rows ?? 5" :key="i" class="flex h-10 items-center gap-4 px-4">
        <Skeleton class="h-3.5 w-1/3" />
        <Skeleton class="ml-auto h-3.5 w-20" />
      </div>
    </div>
  </div>
</template>
