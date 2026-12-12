<script setup lang="ts">
import type { Invoice, Payment, ProjectDetail, ProjectStatus, TimeEntry } from '@/types/api'
import { CircleCheck, Clock, Ellipsis, FileText, Lock, Pencil, Plus, Trash2, Wallet } from 'lucide-vue-next'
import { computed, reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import EmptyState from '@/components/EmptyState.vue'
import Field from '@/components/Field.vue'
import NativeSelect from '@/components/NativeSelect.vue'
import PageHeader from '@/components/PageHeader.vue'
import PageState from '@/components/PageState.vue'
import PaymentForm from '@/components/PaymentForm.vue'
import ProjectForm from '@/components/ProjectForm.vue'
import StatusPill from '@/components/StatusPill.vue'
import { Button } from '@/components/ui/button'
import { DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuSeparator, DropdownMenuTrigger } from '@/components/ui/dropdown-menu'
import { Input } from '@/components/ui/input'
import { useAction } from '@/composables/useAction'
import { useApi } from '@/composables/useApi'
import { useBadges } from '@/composables/useBadges'
import { useConfirm } from '@/composables/useConfirm'
import { usePaymentActions } from '@/composables/usePaymentActions'
import { api } from '@/lib/api'
import { daysBetween, formatDate, hours, invoiceTone, money, paymentTone, plural, projectStatus } from '@/lib/format'

const route = useRoute()
const router = useRouter()
const confirm = useConfirm()
const { badges } = useBadges()
const id = computed(() => Number(route.params.id))
const { data: project, error, refresh } = useApi<ProjectDetail>(() => `/projects/${id.value}`)
const { busy: payBusy, markPaid, invoice } = usePaymentActions(refresh)
const { busy, errors, run } = useAction()

const statusOptions = Object.entries(projectStatus).map(([value, s]) => ({ value: value as ProjectStatus, label: s.label }))
const today = computed(() => badges.value?.today ?? new Date().toLocaleDateString('en-CA'))

const countdown = computed(() => {
  const p = project.value
  if (!p?.deadline)
    return null
  if (p.status === 'completed' || p.status === 'cancelled')
    return { text: `Deadline was ${formatDate(p.deadline)}`, late: false }
  const n = daysBetween(today.value, p.deadline)
  if (n < 0)
    return { text: `${plural(-n, 'day')} past deadline`, late: true }
  return { text: n === 0 ? 'Due today' : `${plural(n, 'day')} left · ${formatDate(p.deadline)}`, late: false }
})

const paidPct = computed(() => {
  const t = project.value?.totals
  if (!t || t.scheduled <= 0)
    return 0
  return Math.min(100, Math.round((t.paid / t.scheduled) * 100))
})

async function setStatus(status: ProjectStatus) {
  if (await run('status', () => api<object>(`/projects/${id.value}`, { method: 'PATCH', body: { status } }), { success: `Status: ${projectStatus[status].label}` }))
    refresh()
}

// --- Payments ---
const paymentOpen = ref(false)
const editing = ref<Payment | null>(null)
const unscheduled = computed(() => project.value?.pricingType === 'fixed' ? Math.max(0, project.value.amount - project.value.totals.scheduled) : 0)

function openPayment(p: Payment | null) {
  editing.value = p
  paymentOpen.value = true
}

async function setPaymentStatus(p: Payment, status: Payment['status']) {
  if (await run(`s${p.id}`, () => api<object>(`/payments/${p.id}`, { method: 'PATCH', body: { status } })))
    refresh()
}

async function deletePayment(p: Payment) {
  const billed = project.value?.timeEntries.some(t => t.paymentId === p.id)
  const ok = await confirm({
    title: `Delete ${p.label}?`,
    description: [p.invoiceId && 'Invoices already generated from it are kept.', billed && 'Time entries billed to it become unbilled again.'].filter(Boolean).join(' ') || undefined,
    confirmLabel: 'Delete payment',
  })
  if (ok && await run(`d${p.id}`, () => api(`/payments/${p.id}`, { method: 'DELETE' }).then(() => true), { success: 'Payment deleted' }))
    refresh()
}

// --- Project actions ---
const editOpen = ref(false)

async function invoiceWholeProject() {
  const p = project.value!
  const inv = await run('invFull', () => api<Invoice>('/invoices', {
    method: 'POST',
    body: { projectId: p.id, lineItems: [{ description: p.title, amount: p.pricingType === 'fixed' ? p.amount : p.totals.owed }] },
  }))
  if (inv)
    router.push(`/invoices/${inv.id}`)
}

async function deleteProject() {
  const p = project.value!
  const ok = await confirm({
    title: `Delete ${p.title}?`,
    description: 'This also deletes its payments, time entries and invoices. It cannot be undone.',
    confirmLabel: 'Delete project',
  })
  if (ok && await run('delete', () => api(`/projects/${p.id}`, { method: 'DELETE' }).then(() => true), { success: 'Project deleted' }))
    router.push('/projects')
}

// --- Time ---
const entry = reactive({ date: '', hours: 1 as number, custom: '', description: '' })
const CHIPS = [0.5, 1, 2, 4]
const unbilled = computed(() => project.value?.timeEntries.filter(t => !t.paymentId) ?? [])

async function logTime() {
  const h = entry.custom ? Number(entry.custom) : entry.hours
  if (!(h > 0 && h <= 24)) {
    errors.value = { hours: 'Enter between 0 and 24 hours' }
    return
  }
  const saved = await run('time', () => api<TimeEntry>('/time-entries', {
    method: 'POST',
    body: { projectId: id.value, date: entry.date || today.value, hours: h, description: entry.description },
  }), { success: `${hours(h)} logged` })
  if (saved) {
    entry.custom = ''
    entry.description = ''
    refresh()
  }
}

async function deleteEntry(t: TimeEntry) {
  if (await run(`t${t.id}`, () => api(`/time-entries/${t.id}`, { method: 'DELETE' }).then(() => true), { success: 'Entry deleted' }))
    refresh()
}

async function billTime() {
  const p = await run('bill', () => api<Payment>(`/projects/${id.value}/bill-time`, { method: 'POST', body: {} }), { success: 'Unbilled time added as a payment' })
  if (p)
    refresh()
}
</script>

<template>
  <PageState :ready="!!project" :error="error" @retry="refresh">
    <div v-if="project">
      <PageHeader :title="project.title" :back="{ to: '/projects', label: 'Projects' }">
        <template #description>
          <RouterLink :to="`/clients/${project.client.id}`" class="font-medium text-foreground hover:text-primary hover:underline">
            {{ project.client.name }}
          </RouterLink>
          · {{ project.pricingType === 'hourly' ? `${money(project.amount)} / h` : `Fixed ${money(project.amount)}` }}
          <template v-if="countdown">
            · <span :class="countdown.late && 'font-semibold text-overdue'">{{ countdown.text }}</span>
          </template>
        </template>
        <template #actions>
          <div class="w-40">
            <NativeSelect :model-value="project.status" :options="statusOptions" aria-label="Project status" :disabled="busy === 'status'" @update:model-value="(v) => v && setStatus(v)" />
          </div>
          <Button variant="outline" @click="editOpen = true">
            <Pencil />Edit
          </Button>
          <DropdownMenu>
            <DropdownMenuTrigger as-child>
              <Button variant="outline" size="icon" aria-label="More actions">
                <Ellipsis />
              </Button>
            </DropdownMenuTrigger>
            <DropdownMenuContent align="end">
              <DropdownMenuItem @select="invoiceWholeProject">
                <FileText />Invoice full project
              </DropdownMenuItem>
              <DropdownMenuSeparator />
              <DropdownMenuItem variant="destructive" @select="deleteProject">
                <Trash2 />Delete project
              </DropdownMenuItem>
            </DropdownMenuContent>
          </DropdownMenu>
        </template>
      </PageHeader>

      <p v-if="project.description" class="-mt-2 mb-6 max-w-2xl text-sm whitespace-pre-line text-muted-foreground">
        {{ project.description }}
      </p>

      <!-- Wallet-styled Project Financial Summary -->
      <section class="wallet-card mb-6 p-5 sm:p-6" aria-label="Totals">
        <div class="relative z-[1] grid gap-4 sm:grid-cols-3">
          <div>
            <p class="text-[11px] font-semibold uppercase tracking-[0.08em] text-white/70">
              Scheduled
            </p>
            <p class="mt-1 font-display text-2xl font-bold tracking-[-0.03em] tabular-nums">
              {{ money(project.totals.scheduled) }}
            </p>
          </div>
          <div>
            <p class="text-[11px] font-semibold uppercase tracking-[0.08em] text-white/70">
              Paid ({{ paidPct }}%)
            </p>
            <p class="mt-1 font-display text-2xl font-bold tracking-[-0.03em] tabular-nums" :style="{ color: 'var(--wallet-accent)' }">
              {{ money(project.totals.paid) }}
            </p>
          </div>
          <div>
            <p class="text-[11px] font-semibold uppercase tracking-[0.08em] text-white/70">
              Owed
            </p>
            <p class="mt-1 font-display text-2xl font-bold tracking-[-0.03em] tabular-nums">
              {{ money(project.totals.owed) }}
            </p>
          </div>
        </div>
        <div class="relative z-[1] mt-4 h-1.5 overflow-hidden rounded-full bg-white/15" aria-hidden="true">
          <div class="h-full rounded-full transition-[width] duration-300" :style="{ width: `${paidPct}%`, background: 'var(--wallet-accent)' }" />
        </div>
      </section>

      <div class="grid gap-6 lg:grid-cols-[minmax(0,1fr)_21rem]">
        <div class="grid min-w-0 content-start gap-6">
          <!-- Payment schedule -->
          <section class="card overflow-hidden" aria-labelledby="pay-h">
            <div class="flex items-center justify-between gap-3 border-b px-5 py-4">
              <h2 id="pay-h" class="font-display text-base font-bold tracking-[-0.02em]">
                Payment schedule
              </h2>
              <Button v-if="project.payments.length" size="sm" variant="outline" @click="openPayment(null)">
                <Plus />Add payment
              </Button>
            </div>
            <EmptyState v-if="!project.payments.length" :icon="Wallet" title="No payments scheduled" description="Add the deposit, milestones and final payment you expect from this project.">
              <Button @click="openPayment(null)">
                <Plus />Add payment
              </Button>
            </EmptyState>
            <ul v-else class="divide-y">
              <li
                v-for="p in project.payments"
                :key="p.id"
                class="flex flex-wrap items-center gap-x-4 gap-y-2.5 px-5 py-3.5 transition-colors hover:bg-hover sm:flex-nowrap"
                :class="p.overdue && 'bg-overdue-soft/45'"
              >
                <div class="min-w-0 flex-1">
                  <p class="truncate text-sm font-semibold" :class="p.status === 'paid' && 'text-muted-foreground'">
                    {{ p.label }}
                  </p>
                  <p class="text-xs" :class="p.overdue ? 'font-semibold text-overdue' : 'text-muted-foreground'">
                    {{ p.status === 'paid' ? `Paid ${formatDate(p.paidDate)}` : p.dueDate ? `Due ${formatDate(p.dueDate)}` : 'No due date' }}
                  </p>
                </div>
                <StatusPill v-bind="paymentTone(p)" />
                <span class="money w-28 text-right text-sm font-semibold">{{ money(p.amount) }}</span>
                <div class="row-actions flex items-center justify-end gap-1.5 sm:w-64">
                  <Button v-if="p.status !== 'paid'" size="xs" :variant="p.overdue ? 'destructive' : 'default'" :disabled="payBusy === `paid${p.id}`" @click="markPaid(p)">
                    <CircleCheck />Mark paid
                  </Button>
                  <Button size="xs" variant="outline" :disabled="payBusy === `inv${p.id}`" @click="invoice(p)">
                    <FileText />{{ p.invoiceId ? 'Invoice' : 'Bill' }}
                  </Button>
                  <DropdownMenu>
                    <DropdownMenuTrigger as-child>
                      <Button variant="ghost" size="icon-xs" :aria-label="`More actions for ${p.label}`">
                        <Ellipsis />
                      </Button>
                    </DropdownMenuTrigger>
                    <DropdownMenuContent align="end">
                      <DropdownMenuItem @select="openPayment(p)">
                        <Pencil />Edit payment
                      </DropdownMenuItem>
                      <DropdownMenuItem v-if="p.status === 'paid'" @select="setPaymentStatus(p, 'pending')">
                        Mark unpaid
                      </DropdownMenuItem>
                      <DropdownMenuItem v-if="p.status === 'pending'" @select="setPaymentStatus(p, 'sent')">
                        Mark sent
                      </DropdownMenuItem>
                      <DropdownMenuSeparator />
                      <DropdownMenuItem variant="destructive" @select="deletePayment(p)">
                        <Trash2 />Delete payment
                      </DropdownMenuItem>
                    </DropdownMenuContent>
                  </DropdownMenu>
                </div>
              </li>
            </ul>
            <button v-if="unscheduled > 0 && project.payments.length" type="button" class="w-full border-t px-5 py-3 text-left text-xs text-muted-foreground transition-colors hover:bg-hover cursor-pointer" @click="openPayment(null)">
              {{ money(unscheduled) }} of the project price isn't scheduled yet. <span class="link font-semibold">Add a payment</span>
            </button>
          </section>

          <!-- Time tracking (hourly projects) -->
          <section v-if="project.pricingType === 'hourly'" class="card overflow-hidden" aria-labelledby="time-h">
            <div class="flex flex-wrap items-center justify-between gap-3 border-b px-5 py-4">
              <div>
                <h2 id="time-h" class="font-display text-base font-bold tracking-[-0.02em]">
                  Time log
                </h2>
                <p class="mt-0.5 text-xs text-muted-foreground tabular-nums">
                  {{ hours(project.totals.hoursLogged) }} logged · {{ hours(project.totals.unbilledHours) }} unbilled
                </p>
              </div>
              <Button v-if="project.totals.unbilledHours > 0" size="sm" :disabled="busy === 'bill'" @click="billTime">
                Bill unbilled ({{ money(project.totals.unbilledAmount) }})
              </Button>
            </div>

            <form class="grid gap-3 border-b bg-muted/35 px-5 py-4" novalidate @submit.prevent="logTime">
              <div class="flex flex-wrap items-end gap-3">
                <Field v-slot="f" label="Date" :error="errors.date">
                  <Input :id="f.id" v-model="entry.date" type="date" :placeholder="today" class="w-40" />
                </Field>
                <fieldset class="grid gap-1.5">
                  <legend class="mb-1.5 text-sm font-medium">
                    Hours
                  </legend>
                  <div class="flex flex-wrap gap-1.5">
                    <button
                      v-for="c in CHIPS"
                      :key="c"
                      type="button"
                      class="h-10 min-w-12 rounded-full border px-3.5 font-mono text-sm font-medium tabular-nums transition-all cursor-pointer pointer-coarse:h-11"
                      :class="!entry.custom && entry.hours === c ? 'border-foreground bg-foreground text-background shadow-xs' : 'bg-card hover:bg-accent'"
                      :aria-pressed="!entry.custom && entry.hours === c"
                      @click="entry.hours = c; entry.custom = ''"
                    >
                      {{ c }}h
                    </button>
                    <Input v-model="entry.custom" type="number" step="0.25" min="0" max="24" inputmode="decimal" placeholder="Other" aria-label="Custom hours" class="w-24" />
                  </div>
                </fieldset>
              </div>
              <div class="flex gap-2">
                <Input v-model="entry.description" placeholder="What did you work on? (optional)" aria-label="Note" />
                <Button type="submit" :disabled="busy === 'time'">
                  <Clock />Log
                </Button>
              </div>
              <p v-if="errors.hours" class="text-xs font-medium text-overdue">
                {{ errors.hours }}
              </p>
            </form>

            <ul v-if="project.timeEntries.length" class="divide-y">
              <li v-for="t in project.timeEntries" :key="t.id" class="flex items-center gap-3 px-5 py-3" :class="{ 'text-muted-foreground': t.paymentId }">
                <span class="w-24 shrink-0 text-xs text-muted-foreground">{{ formatDate(t.date, { year: false, weekday: true }) }}</span>
                <span class="min-w-0 flex-1 truncate text-sm">{{ t.description || '—' }}</span>
                <span class="money text-sm font-semibold">{{ hours(t.hours) }}</span>
                <span v-if="t.paymentId" class="flex size-8 items-center justify-center" title="Billed, locked">
                  <Lock class="size-3.5" aria-label="Billed" />
                </span>
                <Button v-else variant="ghost" size="icon-xs" class="row-actions" :aria-label="`Delete ${hours(t.hours)} entry`" @click="deleteEntry(t)">
                  <Trash2 />
                </Button>
              </li>
            </ul>
            <p v-else class="px-5 py-6 text-sm text-muted-foreground">
              No time logged yet. Pick the hours above and press Log.
            </p>
            <p v-if="unbilled.length && project.timeEntries.length > unbilled.length" class="border-t px-5 py-2.5 text-xs text-muted-foreground">
              Locked entries are already billed.
            </p>
          </section>
        </div>

        <!-- Invoices -->
        <aside class="grid content-start gap-6">
          <section class="card overflow-hidden" aria-labelledby="inv-h">
            <div class="border-b px-5 py-4">
              <h2 id="inv-h" class="font-display text-base font-bold tracking-[-0.02em]">
                Invoices
              </h2>
            </div>
            <ul v-if="project.invoices.length" class="divide-y">
              <li v-for="i in project.invoices" :key="i.id">
                <RouterLink :to="`/invoices/${i.id}`" class="flex items-center gap-3 px-5 py-3.5 transition-colors hover:bg-hover" :class="i.overdue && 'bg-overdue-soft/45'">
                  <span class="min-w-0 flex-1">
                    <span class="block font-mono text-[13px] font-semibold text-primary">{{ i.invoiceNumber }}</span>
                    <span class="block text-xs text-muted-foreground">{{ formatDate(i.issueDate) }}</span>
                  </span>
                  <span class="text-right">
                    <span class="money block text-sm font-semibold">{{ money(i.total) }}</span>
                    <StatusPill v-bind="invoiceTone(i)" class="mt-1" />
                  </span>
                </RouterLink>
              </li>
            </ul>
            <p v-else class="px-5 py-6 text-sm text-muted-foreground">
              No invoices yet. Use <strong class="font-semibold text-foreground">Bill</strong> on a payment to create one.
            </p>
          </section>
        </aside>
      </div>

      <PaymentForm v-model:open="paymentOpen" :project-id="project.id" :payment="editing" :suggested-amount="unscheduled" @saved="refresh" />
      <ProjectForm v-model:open="editOpen" :project="project" @saved="refresh" />
    </div>
  </PageState>
</template>
