<script setup lang="ts">
import type { PricingType, Project, ProjectStatus } from '@/types/api'
import { reactive, watch } from 'vue'
import Field from '@/components/Field.vue'
import FormBody from '@/components/FormBody.vue'
import FormPanel from '@/components/FormPanel.vue'
import MoneyInput from '@/components/MoneyInput.vue'
import NativeSelect from '@/components/NativeSelect.vue'
import { Input } from '@/components/ui/input'
import { Textarea } from '@/components/ui/textarea'
import { useAction } from '@/composables/useAction'
import { api } from '@/lib/api'
import { projectStatus } from '@/lib/format'

const props = defineProps<{ project: Project }>()
const emit = defineEmits<{ saved: [Project] }>()
const open = defineModel<boolean>('open', { required: true })

const form = reactive({ title: '', description: '', status: 'lead' as ProjectStatus, pricingType: 'fixed' as PricingType, amount: 0, startDate: '', deadline: '' })
const { busy, errors, run } = useAction()
const statusOptions = Object.entries(projectStatus).map(([value, s]) => ({ value: value as ProjectStatus, label: s.label }))

watch(open, (o) => {
  if (!o)
    return
  errors.value = {}
  const p = props.project
  Object.assign(form, { title: p.title, description: p.description, status: p.status, pricingType: p.pricingType, amount: p.amount, startDate: p.startDate ?? '', deadline: p.deadline ?? '' })
})

async function save() {
  const saved = await run('save', () => api<Project>(`/projects/${props.project.id}`, {
    method: 'PATCH',
    body: { ...form, startDate: form.startDate || null, deadline: form.deadline || null },
  }), { success: 'Project updated' })
  if (saved) {
    open.value = false
    emit('saved', saved)
  }
}
</script>

<template>
  <FormPanel v-model:open="open" title="Edit project">
    <FormBody submit-label="Save changes" :busy="busy === 'save'" @submit="save" @cancel="open = false">
      <Field v-slot="f" label="Title" :error="errors.title">
        <Input :id="f.id" v-model="form.title" :aria-invalid="f.invalid" />
      </Field>
      <Field v-slot="f" label="Description" optional :error="errors.description">
        <Textarea :id="f.id" v-model="form.description" :rows="3" />
      </Field>
      <div class="grid gap-4 sm:grid-cols-2">
        <Field v-slot="f" label="Status" :error="errors.status">
          <NativeSelect :id="f.id" v-model="form.status" :options="statusOptions" />
        </Field>
        <Field v-slot="f" label="Pricing" :error="errors.pricingType">
          <NativeSelect :id="f.id" v-model="form.pricingType" :options="[{ value: 'fixed', label: 'Fixed price' }, { value: 'hourly', label: 'Hourly rate' }]" />
        </Field>
      </div>
      <Field v-slot="f" :label="form.pricingType === 'fixed' ? 'Total amount' : 'Hourly rate'" :error="errors.amount">
        <MoneyInput :id="f.id" v-model="form.amount" :per-hour="form.pricingType === 'hourly'" :aria-invalid="f.invalid" />
      </Field>
      <div class="grid gap-4 sm:grid-cols-2">
        <Field v-slot="f" label="Start date" optional :error="errors.startDate">
          <Input :id="f.id" v-model="form.startDate" type="date" />
        </Field>
        <Field v-slot="f" label="Deadline" optional :error="errors.deadline">
          <Input :id="f.id" v-model="form.deadline" type="date" />
        </Field>
      </div>
    </FormBody>
  </FormPanel>
</template>
