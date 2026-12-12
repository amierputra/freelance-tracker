<script setup lang="ts">
import type { Invoice, Settings } from '@/types/api'
import { reactive, watch } from 'vue'
import Field from '@/components/Field.vue'
import FormBody from '@/components/FormBody.vue'
import FormPanel from '@/components/FormPanel.vue'
import { Input } from '@/components/ui/input'
import { Textarea } from '@/components/ui/textarea'
import { useAction } from '@/composables/useAction'
import { useApi } from '@/composables/useApi'
import { api } from '@/lib/api'
import { formatDate, money } from '@/lib/format'

const props = defineProps<{ invoice: Invoice }>()
const emit = defineEmits<{ sent: [Invoice] }>()
const open = defineModel<boolean>('open', { required: true })

const { data: settings } = useApi<Settings>(() => open.value ? '/settings' : null)
const form = reactive({ to: '', message: '' })
const { busy, errors, run } = useAction()

watch(open, (o) => {
  if (!o)
    return
  errors.value = {}
  const inv = props.invoice
  form.to = inv.emails[0]?.toEmail ?? inv.billTo.email
  form.message = `Please find attached invoice ${inv.invoiceNumber} for ${money(inv.total)}${inv.dueDate ? `, due on ${formatDate(inv.dueDate, { year: true })}` : ''}.`
})

async function send() {
  const inv = await run('send', () => api<Invoice>(`/invoices/${props.invoice.id}/send`, { method: 'POST', body: { to: form.to.trim(), message: form.message } }), {
    success: `Sent to ${form.to.trim()}`,
  })
  if (inv) {
    open.value = false
    emit('sent', inv)
  }
}
</script>

<template>
  <FormPanel v-model:open="open" :title="`Send ${invoice.invoiceNumber}`" description="Emails the PDF and a link where your client can view it and pay.">
    <FormBody submit-label="Send invoice" :busy="busy === 'send'" @submit="send" @cancel="open = false">
      <p v-if="settings?.emailMode === 'log'" class="rounded-2xl border border-dashed bg-muted/40 px-4 py-3 text-xs text-muted-foreground">
        Email isn't set up on this server yet, so the message is written to the server log instead of being delivered.
      </p>
      <Field v-slot="f" label="To" :error="errors.to">
        <Input :id="f.id" v-model="form.to" type="email" inputmode="email" autocomplete="off" placeholder="client@example.com" :aria-invalid="f.invalid" :aria-describedby="f.describedby" />
      </Field>
      <Field v-slot="f" label="Message" hint="We add a greeting, the invoice link and your sign-off." :error="errors.message">
        <Textarea :id="f.id" v-model="form.message" rows="5" :aria-invalid="f.invalid" :aria-describedby="f.describedby" />
      </Field>
      <p v-if="invoice.status === 'draft'" class="text-[13px] text-muted-foreground">
        Sending marks the invoice as sent.
      </p>
    </FormBody>
  </FormPanel>
</template>
