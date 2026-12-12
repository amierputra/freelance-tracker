<script setup lang="ts">
import type { ClientListItem, PricingType, Project, ProjectStatus, Settings } from '@/types/api'
import { Plus, Trash2 } from 'lucide-vue-next'
import { computed, reactive, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import ClientForm from '@/components/ClientForm.vue'
import Field from '@/components/Field.vue'
import MoneyInput from '@/components/MoneyInput.vue'
import NativeSelect from '@/components/NativeSelect.vue'
import PageHeader from '@/components/PageHeader.vue'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Textarea } from '@/components/ui/textarea'
import { useAction } from '@/composables/useAction'
import { useApi } from '@/composables/useApi'
import { api } from '@/lib/api'
import { money, projectStatus } from '@/lib/format'

const route = useRoute()
const router = useRouter()
const { data: clients, refresh: refreshClients } = useApi<ClientListItem[]>('/clients?status=active')
const { data: settings } = useApi<Settings>('/settings')
const { busy, errors, run } = useAction()
const clientFormOpen = ref(false)

const form = reactive({
  clientId: route.query.clientId ? Number(route.query.clientId) : null as number | null,
  title: '',
  description: '',
  status: 'in_progress' as ProjectStatus,
  pricingType: 'fixed' as PricingType,
  amount: 0,
  startDate: '',
  deadline: '',
})
const schedule = ref<{ label: string, amount: number, dueDate: string }[]>([])

watch(() => form.pricingType, (t) => {
  if (t === 'hourly' && !form.amount && settings.value)
    form.amount = settings.value.defaultHourlyRate
})

const clientOptions = computed(() => [{ value: null, label: 'Select a client' }, ...(clients.value ?? []).map(c => ({ value: c.id as number | null, label: c.company ? `${c.name} (${c.company})` : c.name }))])
const statusOptions = Object.entries(projectStatus).map(([value, s]) => ({ value: value as ProjectStatus, label: s.label }))
const scheduled = computed(() => schedule.value.reduce((s, p) => s + (Number(p.amount) || 0), 0))
const remaining = computed(() => form.pricingType === 'fixed' ? Math.round((form.amount - scheduled.value) * 100) / 100 : 0)

function addRow(preset?: 'split') {
  if (preset === 'split') {
    const half = Math.round(form.amount * 50) / 100
    schedule.value = [
      { label: 'Deposit', amount: half, dueDate: form.startDate },
      { label: 'Final payment', amount: Math.round((form.amount - half) * 100) / 100, dueDate: form.deadline },
    ]
    return
  }
  schedule.value.push({ label: schedule.value.length ? 'Milestone' : 'Deposit', amount: Math.max(remaining.value, 0), dueDate: '' })
}

async function submit() {
  if (!form.clientId) {
    errors.value = { clientId: 'Choose who this project is for' }
    return
  }
  if (!form.title.trim()) {
    errors.value = { title: 'Give the project a title' }
    return
  }
  const project = await run('save', () => api<Project>('/projects', {
    method: 'POST',
    body: { ...form, payments: schedule.value.map(p => ({ label: p.label || 'Payment', amount: p.amount, dueDate: p.dueDate || null })) },
  }), { success: 'Project created' })
  if (project)
    router.push(`/projects/${project.id}`)
}

function onClientCreated(c: { id: number }) {
  refreshClients().then(() => {
    form.clientId = c.id
  })
}
</script>

<template>
  <div class="mx-auto max-w-3xl">
    <PageHeader title="New project" description="The basics, how you charge, and when the money comes in." :back="{ to: '/projects', label: 'Projects' }" />

    <form class="grid gap-5" novalidate @submit.prevent="submit">
      <section class="card grid gap-4 p-5 sm:p-6">
        <h2 class="font-display text-base font-bold tracking-[-0.02em]">
          Details
        </h2>
        <Field v-slot="f" label="Client" :error="errors.clientId">
          <div class="flex gap-2">
            <div class="flex-1">
              <NativeSelect :id="f.id" v-model="form.clientId" :options="clientOptions" :aria-invalid="f.invalid" :aria-describedby="f.describedby" />
            </div>
            <Button type="button" variant="outline" @click="clientFormOpen = true">
              <Plus />New
            </Button>
          </div>
        </Field>
        <Field v-slot="f" label="Title" :error="errors.title">
          <Input :id="f.id" v-model="form.title" placeholder="e.g. Website revamp" :aria-invalid="f.invalid" :aria-describedby="f.describedby" />
        </Field>
        <Field v-slot="f" label="Description" optional :error="errors.description">
          <Textarea :id="f.id" v-model="form.description" :rows="3" />
        </Field>
        <div class="grid gap-4 sm:grid-cols-3">
          <Field v-slot="f" label="Status" :error="errors.status">
            <NativeSelect :id="f.id" v-model="form.status" :options="statusOptions" />
          </Field>
          <Field v-slot="f" label="Start date" optional :error="errors.startDate">
            <Input :id="f.id" v-model="form.startDate" type="date" />
          </Field>
          <Field v-slot="f" label="Deadline" optional :error="errors.deadline">
            <Input :id="f.id" v-model="form.deadline" type="date" />
          </Field>
        </div>
      </section>

      <section class="card grid gap-4 p-5 sm:p-6">
        <h2 class="font-display text-base font-bold tracking-[-0.02em]">
          Pricing
        </h2>
        <div role="radiogroup" aria-label="Pricing type" class="grid gap-3 sm:grid-cols-2">
          <label
            v-for="o in [{ v: 'fixed', t: 'Fixed price', d: 'One total for the whole project' }, { v: 'hourly', t: 'Hourly rate', d: 'Log time, then bill it' }]"
            :key="o.v"
            class="flex cursor-pointer gap-3 rounded-2xl border p-4 transition-all has-checked:border-primary has-checked:bg-primary-soft/50 has-focus-visible:ring-3 has-focus-visible:ring-ring/25"
          >
            <input v-model="form.pricingType" type="radio" name="pricing" :value="o.v" class="mt-0.5 accent-primary">
            <span>
              <span class="block text-sm font-semibold">{{ o.t }}</span>
              <span class="block text-xs text-muted-foreground">{{ o.d }}</span>
            </span>
          </label>
        </div>
        <Field v-slot="f" :label="form.pricingType === 'fixed' ? 'Total amount' : 'Hourly rate'" hint="Leave at 0 if it's still a lead without a price." :error="errors.amount">
          <div class="sm:w-64">
            <MoneyInput :id="f.id" v-model="form.amount" :per-hour="form.pricingType === 'hourly'" :aria-invalid="f.invalid" :aria-describedby="f.describedby" />
          </div>
        </Field>
      </section>

      <section class="card grid gap-4 p-5 sm:p-6">
        <div class="flex flex-wrap items-baseline justify-between gap-2">
          <div>
            <h2 class="font-display text-base font-bold tracking-[-0.02em]">
              Payment schedule
            </h2>
            <p class="mt-0.5 text-xs text-muted-foreground">
              {{ form.pricingType === 'hourly' ? 'Optional. Hourly projects are usually billed from logged time.' : 'Deposit, milestones, final payment. You can add these later too.' }}
            </p>
          </div>
          <Button v-if="form.pricingType === 'fixed' && form.amount > 0 && !schedule.length" type="button" variant="secondary" size="sm" @click="addRow('split')">
            Split 50 / 50
          </Button>
        </div>
        <ul v-if="schedule.length" class="grid gap-3">
          <li v-for="(p, i) in schedule" :key="i" class="grid grid-cols-2 items-end gap-2.5 rounded-2xl border p-3.5 sm:grid-cols-[1fr_9rem_10rem_auto] sm:border-0 sm:p-0">
            <Field v-slot="f" label="Label" class="col-span-2 sm:col-span-1" :error="errors[`payments.${i}.label`]">
              <Input :id="f.id" v-model="p.label" />
            </Field>
            <Field v-slot="f" label="Amount" :error="errors[`payments.${i}.amount`]">
              <MoneyInput :id="f.id" v-model="p.amount" :aria-invalid="f.invalid" />
            </Field>
            <Field v-slot="f" label="Due" :error="errors[`payments.${i}.dueDate`]">
              <Input :id="f.id" v-model="p.dueDate" type="date" />
            </Field>
            <Button type="button" variant="ghost" size="icon" class="col-span-2 justify-self-end sm:col-span-1" :aria-label="`Remove ${p.label || 'payment'}`" @click="schedule.splice(i, 1)">
              <Trash2 />
            </Button>
          </li>
        </ul>
        <div class="flex flex-wrap items-center justify-between gap-2">
          <Button type="button" variant="outline" size="sm" @click="addRow()">
            <Plus />Add payment
          </Button>
          <p v-if="form.pricingType === 'fixed' && schedule.length" class="money text-xs font-medium" :class="remaining ? 'text-muted-foreground' : 'text-paid'">
            {{ money(scheduled) }} of {{ money(form.amount) }} scheduled<template v-if="remaining > 0">
              · {{ money(remaining) }} left
            </template>
          </p>
        </div>
      </section>

      <div class="flex justify-end gap-2">
        <Button as-child variant="ghost">
          <RouterLink to="/projects">
            Cancel
          </RouterLink>
        </Button>
        <Button type="submit" :disabled="busy === 'save'">
          Create project
        </Button>
      </div>
    </form>

    <ClientForm v-model:open="clientFormOpen" @saved="onClientCreated" />
  </div>
</template>
