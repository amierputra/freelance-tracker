<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { AlertDialog, AlertDialogCancel, AlertDialogContent, AlertDialogDescription, AlertDialogFooter, AlertDialogHeader, AlertDialogTitle } from '@/components/ui/alert-dialog'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { confirmState } from '@/composables/useConfirm'

const typed = ref('')
watch(confirmState, () => {
  typed.value = ''
})
const canConfirm = computed(() => !confirmState.value?.requireText || typed.value.trim() === confirmState.value.requireText.trim())

function close(ok: boolean) {
  confirmState.value?.resolve(ok)
  confirmState.value = null
}
</script>

<template>
  <AlertDialog :open="!!confirmState" @update:open="(o) => !o && close(false)">
    <AlertDialogContent v-if="confirmState" class="rounded-[22px] sm:max-w-md">
      <AlertDialogHeader>
        <AlertDialogTitle>{{ confirmState.title }}</AlertDialogTitle>
        <AlertDialogDescription v-if="confirmState.description" class="whitespace-pre-line">
          {{ confirmState.description }}
        </AlertDialogDescription>
      </AlertDialogHeader>
      <div v-if="confirmState.requireText" class="grid gap-1.5">
        <label for="confirm-text" class="text-sm">Type <strong class="font-semibold">{{ confirmState.requireText }}</strong> to confirm</label>
        <Input id="confirm-text" v-model="typed" autocomplete="off" @keydown.enter="canConfirm && close(true)" />
      </div>
      <AlertDialogFooter>
        <AlertDialogCancel @click="close(false)">
          Cancel
        </AlertDialogCancel>
        <Button :disabled="!canConfirm" :variant="confirmState.destructive ? 'destructive' : 'default'" @click="close(true)">
          {{ confirmState.confirmLabel ?? 'Confirm' }}
        </Button>
      </AlertDialogFooter>
    </AlertDialogContent>
  </AlertDialog>
</template>
