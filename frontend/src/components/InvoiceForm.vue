<script setup lang="ts">
import type { Invoice, PaymentListItem, ProjectListItem } from '@/types/api'
import { computed, reactive, watch } from 'vue'
import { useRouter } from 'vue-router'
import Field from '@/components/Field.vue'
import FormBody from '@/components/FormBody.vue'
import FormPanel from '@/components/FormPanel.vue'
import MoneyInput from '@/components/MoneyInput.vue'
import NativeSelect from '@/components/NativeSelect.vue'
import { Input } from '@/components/ui/input'
import { useAction } from '@/composables/useAction'
import { useApi } from '@/composables/useApi'
import { api } from '@/lib/api'
import { money } from '@/lib/format'

const open = defineModel<boolean>('open', { required: true })
const router = useRouter()

const form = reactive({ projectId: null as number | null, paymentId: null as number | null, description: '', amount: 0 })
const { busy, errors, run } = useAction()

// Fetch only while the panel is open
const { data: projects } = useApi<ProjectListItem[]>(() => open.value ? '/projects' : null)
const { data: payments } = useApi<PaymentListItem[]>(() => open.value && form.projectId ? `/payments?filter=open&projectId=${form.projectId}` : null)

const projectOptions = computed(() => [
  { value: null, label: 'Choose a project' },
  ...(projects.value ?? []).filter(p => p.status !== 'cancelled').map(p => ({ value: p.id, label: `${p.title} · ${p.clientName}` })),
])
// Payments that already have an invoice are left out, so nothing is billed twice
const paymentOptions = computed(() => [
  { value: null, label: 'None, enter a line myself' },
  ...(payments.value ?? []).filter(p => !p.invoiceId).map(p => ({ value: p.id, label: `${p.label} · ${money(p.amount)}` })),
])

watch(open, (o) => {
  if (!o)
    return
  errors.value = {}
  Object.assign(form, { projectId: null, paymentId: null, description: '', amount: 0 })
})
watch(() => form.projectId, () => {
  form.paymentId = null
  errors.value = {}
})

async function save() {
  if (!form.projectId) {
    errors.value = { projectId: 'Choose a project' }
    return
  }
  const body = form.paymentId
    ? { projectId: form.projectId, paymentId: form.paymentId }
    : { projectId: form.projectId, lineItems: [{ description: form.description.trim(), amount: form.amount }] }
  if (!form.paymentId && !body.lineItems?.[0]?.description) {
    errors.value = { description: 'Describe the work' }
    return
  }
  const inv = await run('save', () => api<Invoice>('/invoices', { method: 'POST', body }), { success: 'Invoice created' })
  if (inv) {
    open.value = false
    router.push(`/invoices/${inv.id}`)
  }
}

// Server keys line errors as lineItems.0.*; show them on the matching field
const lineError = (key: 'description' | 'amount') => errors.value[key] ?? errors.value[`lineItems.0.${key}`] ?? (key === 'amount' ? errors.value.lineItems : undefined)
</script>

<template>
  <FormPanel v-model:open="open" title="New invoice" description="Starts as a draft. You can add lines and change dates before sending.">
    <FormBody submit-label="Create invoice" :busy="busy === 'save'" @submit="save" @cancel="open = false">
      <Field v-slot="f" label="Project" :error="errors.projectId">
        <NativeSelect :id="f.id" v-model="form.projectId" :options="projectOptions" :aria-invalid="f.invalid" :aria-describedby="f.describedby" />
      </Field>
      <Field v-if="form.projectId" v-slot="f" label="Bill a payment" hint="Picking one fills the line and links the invoice to it." :error="errors.paymentId">
        <NativeSelect :id="f.id" v-model="form.paymentId" :options="paymentOptions" :aria-invalid="f.invalid" :aria-describedby="f.describedby" />
      </Field>
      <template v-if="form.projectId && !form.paymentId">
        <Field v-slot="f" label="Description" :error="lineError('description')">
          <Input :id="f.id" v-model="form.description" placeholder="e.g. Website design" autocomplete="off" :aria-invalid="f.invalid" :aria-describedby="f.describedby" />
        </Field>
        <Field v-slot="f" label="Amount" :error="lineError('amount')">
          <MoneyInput :id="f.id" v-model="form.amount" :aria-invalid="f.invalid" :aria-describedby="f.describedby" />
        </Field>
      </template>
    </FormBody>
  </FormPanel>
</template>
