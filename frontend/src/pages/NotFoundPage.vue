<script setup lang="ts">
import { FileQuestion } from 'lucide-vue-next'
import EmptyState from '@/components/EmptyState.vue'
import { Button } from '@/components/ui/button'
</script>

<template>
  <div class="card mx-auto max-w-lg">
    <EmptyState :icon="FileQuestion" title="Page not found" description="That page doesn't exist, or it belongs to someone else.">
      <Button as-child>
        <RouterLink to="/">
          Back to Today
        </RouterLink>
      </Button>
    </EmptyState>
  </div>
</template>
