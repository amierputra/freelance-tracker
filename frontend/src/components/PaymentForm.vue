<script setup lang="ts">
import type { Payment, PaymentStatus } from '@/types/api'
import { reactive, watch } from 'vue'
import Field from '@/components/Field.vue'
import FormBody from '@/components/FormBody.vue'
import FormPanel from '@/components/FormPanel.vue'
import MoneyInput from '@/components/MoneyInput.vue'
import NativeSelect from '@/components/NativeSelect.vue'
import { Input } from '@/components/ui/input'
import { useAction } from '@/composables/useAction'
import { api } from '@/lib/api'

const props = defineProps<{ projectId: number, payment?: Payment | null, suggestedAmount?: number }>()
const emit = defineEmits<{ saved: [Payment] }>()
const open = defineModel<boolean>('open', { required: true })

const form = reactive({ label: '', amount: 0, status: 'pending' as PaymentStatus, dueDate: '', paidDate: '' })
const { busy, errors, run } = useAction()

watch(open, (o) => {
  if (!o)
    return
  errors.value = {}
  const p = props.payment
  Object.assign(form, p
    ? { label: p.label, amount: p.amount, status: p.status, dueDate: p.dueDate ?? '', paidDate: p.paidDate ?? '' }
    : { label: '', amount: props.suggestedAmount ?? 0, status: 'pending', dueDate: '', paidDate: '' })
})

async function save() {
  if (!(form.amount > 0)) {
    errors.value = { amount: 'Amount must be more than 0' }
    return
  }
  const body = {
    label: form.label.trim() || 'Payment',
    amount: form.amount,
    status: form.status,
    dueDate: form.dueDate || null,
    ...(form.status === 'paid' && form.paidDate && { paidDate: form.paidDate }),
  }
  const saved = await run('save', () => props.payment
    ? api<Payment>(`/payments/${props.payment.id}`, { method: 'PATCH', body })
    : api<Payment>('/payments', { method: 'POST', body: { ...body, projectId: props.projectId } }), { success: props.payment ? 'Payment updated' : 'Payment added' })
  if (saved) {
    open.value = false
    emit('saved', saved)
  }
}
</script>

<template>
  <FormPanel v-model:open="open" :title="payment ? 'Edit payment' : 'Add payment'" :description="payment ? undefined : 'A deposit, milestone or final payment you expect.'">
    <FormBody :submit-label="payment ? 'Save changes' : 'Add payment'" :busy="busy === 'save'" @submit="save" @cancel="open = false">
      <Field v-slot="f" label="Label" :error="errors.label">
        <Input :id="f.id" v-model="form.label" placeholder="e.g. Deposit" autocomplete="off" :aria-invalid="f.invalid" />
      </Field>
      <Field v-slot="f" label="Amount" :error="errors.amount">
        <MoneyInput :id="f.id" v-model="form.amount" :aria-invalid="f.invalid" :aria-describedby="f.describedby" />
      </Field>
      <div class="grid gap-4 sm:grid-cols-2">
        <Field v-slot="f" label="Due date" optional :error="errors.dueDate">
          <Input :id="f.id" v-model="form.dueDate" type="date" :aria-invalid="f.invalid" />
        </Field>
        <Field v-slot="f" label="Status" :error="errors.status">
          <NativeSelect :id="f.id" v-model="form.status" :options="[{ value: 'pending', label: 'Pending' }, { value: 'sent', label: 'Sent' }, { value: 'paid', label: 'Paid' }]" />
        </Field>
      </div>
      <Field v-if="form.status === 'paid'" v-slot="f" label="Paid on" hint="Leave empty for today." :error="errors.paidDate">
        <Input :id="f.id" v-model="form.paidDate" type="date" :aria-describedby="f.describedby" />
      </Field>
    </FormBody>
  </FormPanel>
</template>
