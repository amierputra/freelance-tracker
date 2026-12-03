<script setup lang="ts">
import type { Client } from '@/types/api'
import { reactive, watch } from 'vue'
import Field from '@/components/Field.vue'
import FormBody from '@/components/FormBody.vue'
import FormPanel from '@/components/FormPanel.vue'
import NativeSelect from '@/components/NativeSelect.vue'
import { Input } from '@/components/ui/input'
import { Textarea } from '@/components/ui/textarea'
import { useAction } from '@/composables/useAction'
import { api } from '@/lib/api'

const props = defineProps<{ client?: Client | null }>()
const emit = defineEmits<{ saved: [Client] }>()
const open = defineModel<boolean>('open', { required: true })

const empty = { name: '', company: '', email: '', phone: '', notes: '', status: 'active' as Client['status'] }
const form = reactive({ ...empty })
const { busy, errors, run } = useAction()

watch(open, (o) => {
  if (!o)
    return
  errors.value = {}
  const c = props.client
  Object.assign(form, c ? { name: c.name, company: c.company, email: c.email, phone: c.phone, notes: c.notes, status: c.status } : empty)
})

async function save() {
  if (!form.name.trim()) {
    errors.value = { name: 'Name is required' }
    return
  }
  const saved = await run('save', () => props.client
    ? api<Client>(`/clients/${props.client.id}`, { method: 'PATCH', body: form })
    : api<Client>('/clients', { method: 'POST', body: form }), { success: props.client ? 'Client updated' : 'Client added' })
  if (saved) {
    open.value = false
    emit('saved', saved)
  }
}
</script>

<template>
  <FormPanel v-model:open="open" :title="client ? 'Edit client' : 'Add client'" :description="client ? undefined : 'Someone you do work for.'">
    <FormBody :submit-label="client ? 'Save changes' : 'Add client'" :busy="busy === 'save'" @submit="save" @cancel="open = false">
      <Field v-slot="f" label="Name" :error="errors.name">
        <Input :id="f.id" v-model="form.name" autocomplete="off" placeholder="e.g. Aisyah Rahman" :aria-invalid="f.invalid" :aria-describedby="f.describedby" />
      </Field>
      <Field v-slot="f" label="Company" optional :error="errors.company">
        <Input :id="f.id" v-model="form.company" autocomplete="off" :aria-invalid="f.invalid" />
      </Field>
      <div class="grid gap-4 sm:grid-cols-2">
        <Field v-slot="f" label="Email" optional :error="errors.email">
          <Input :id="f.id" v-model="form.email" type="email" autocomplete="off" :aria-invalid="f.invalid" :aria-describedby="f.describedby" />
        </Field>
        <Field v-slot="f" label="Phone" optional :error="errors.phone">
          <Input :id="f.id" v-model="form.phone" type="tel" autocomplete="off" :aria-invalid="f.invalid" />
        </Field>
      </div>
      <Field v-slot="f" label="Notes" optional :error="errors.notes">
        <Textarea :id="f.id" v-model="form.notes" :rows="3" />
      </Field>
      <Field v-if="client" v-slot="f" label="Status" hint="Inactive clients are hidden from the default list.">
        <NativeSelect :id="f.id" v-model="form.status" :options="[{ value: 'active', label: 'Active' }, { value: 'inactive', label: 'Inactive' }]" :aria-describedby="f.describedby" />
      </Field>
    </FormBody>
  </FormPanel>
</template>
