<script setup lang="ts">
import { useRoute } from 'vue-router'
import AppShell from '@/components/AppShell.vue'
import ConfirmDialog from '@/components/ConfirmDialog.vue'
import { Toaster } from '@/components/ui/sonner'
import { isDesktop } from '@/composables/ui'

const route = useRoute()
</script>

<template>
  <template v-if="route.matched.length">
    <RouterView v-if="route.meta.public || route.meta.bare" />
    <AppShell v-else>
      <RouterView />
    </AppShell>
  </template>
  <ConfirmDialog />
  <Toaster :position="isDesktop ? 'bottom-right' : 'top-center'" :offset="isDesktop ? undefined : 64" close-button />
</template>
