<script setup lang="ts">
import { Drawer, DrawerContent, DrawerDescription, DrawerHeader, DrawerTitle } from '@/components/ui/drawer'
import { Sheet, SheetContent, SheetDescription, SheetHeader, SheetTitle } from '@/components/ui/sheet'
import { isDesktop } from '@/composables/ui'

// Forms open as a side sheet on desktop and a bottom drawer on phones.
defineProps<{ title: string, description?: string }>()
const open = defineModel<boolean>('open', { required: true })
</script>

<template>
  <Sheet v-if="isDesktop" v-model:open="open">
    <SheetContent class="w-full gap-0 sm:max-w-md">
      <SheetHeader class="border-b px-6 py-5">
        <SheetTitle class="font-semibold">
          {{ title }}
        </SheetTitle>
        <SheetDescription :class="!description && 'sr-only'">
          {{ description || title }}
        </SheetDescription>
      </SheetHeader>
      <div class="flex min-h-0 flex-1 flex-col overflow-y-auto">
        <slot />
      </div>
    </SheetContent>
  </Sheet>
  <Drawer v-else v-model:open="open">
    <DrawerContent class="max-h-[92dvh]">
      <DrawerHeader class="px-5 pt-3 pb-2 text-left">
        <DrawerTitle class="font-semibold">
          {{ title }}
        </DrawerTitle>
        <DrawerDescription :class="!description && 'sr-only'">
          {{ description || title }}
        </DrawerDescription>
      </DrawerHeader>
      <div class="flex min-h-0 flex-1 flex-col overflow-y-auto pb-[env(safe-area-inset-bottom)]">
        <slot />
      </div>
    </DrawerContent>
  </Drawer>
</template>
