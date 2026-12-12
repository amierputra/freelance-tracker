<script setup lang="ts">
import type { Dashboard } from '@/types/api'
import { ArrowRight, CalendarClock, CircleCheck, FileText, Receipt } from 'lucide-vue-next'
import { computed, ref } from 'vue'
import BarChart from '@/components/BarChart.vue'
import EmptyState from '@/components/EmptyState.vue'
import OnboardingChecklist from '@/components/OnboardingChecklist.vue'
import PageState from '@/components/PageState.vue'
import StatusPill from '@/components/StatusPill.vue'
import { Button } from '@/components/ui/button'
import { useApi } from '@/composables/useApi'
import { usePaymentActions } from '@/composables/usePaymentActions'
import { useSession } from '@/composables/useSession'
import { daysBetween, formatDate, hours, initials, money, monthLabel, plural, projectStatus } from '@/lib/format'

const { user } = useSession()
const { data, error, refresh } = useApi<Dashboard>('/dashboard')
const { busy, markPaid, invoice } = usePaymentActions(refresh)
const cashTab = ref<'collected' | 'forecast'>('collected')

const todayLabel = computed(() => data.value
  ? new Date(`${data.value.today}T00:00:00Z`).toLocaleDateString('en-MY', { timeZone: 'UTC', weekday: 'long', day: 'numeric', month: 'long' })
  : '')

const firstName = computed(() => user.value?.name?.trim().split(/\s+/)[0] || '')

const greeting = computed(() => {
  const h = new Date().getHours()
  const salutation = h < 12 ? 'Good morning' : h < 18 ? 'Good afternoon' : 'Good evening'
  return firstName.value ? `${salutation}, ${firstName.value}` : salutation
})

function dateBadge(iso: string | null | undefined) {
  if (!iso)
    return null
  const [y, m, d] = iso.slice(0, 10).split('-').map(Number)
  const dt = new Date(Date.UTC(y!, m! - 1, d ?? 1))
  return {
    month: dt.toLocaleDateString('en-MY', { timeZone: 'UTC', month: 'short' }).toUpperCase(),
    day: String(d ?? 1).padStart(2, '0'),
  }
}

// Payments and deadlines in the next 7 days, flattened and sorted by date
const weekItems = computed(() => {
  const d = data.value
  if (!d)
    return []
  return [
    ...d.dueThisWeek.map(p => ({
      key: `p${p.id}`,
      date: p.dueDate!,
      title: `${p.label} · ${p.projectTitle}`,
      sub: `${p.clientName}${p.status === 'sent' ? ' · invoice sent' : ''}`,
      amount: p.amount as number | null,
      sent: p.status === 'sent',
      to: `/projects/${p.projectId}`,
    })),
    ...d.deadlinesThisWeek.map(p => ({
      key: `d${p.id}`,
      date: p.deadline!,
      title: p.title,
      sub: `${p.clientName} · Project deadline`,
      amount: null,
      sent: false,
      to: `/projects/${p.id}`,
    })),
  ].sort((a, b) => a.date.localeCompare(b.date))
})

function dayHint(date: string) {
  const n = daysBetween(data.value!.today, date)
  return n === 0 ? 'Today' : n === 1 ? 'Tomorrow' : formatDate(date, { year: false, weekday: true })
}

const chart = computed(() => (data.value?.collected ?? []).map((m, i, all) => ({ label: monthLabel(m.month), values: [m.total], highlight: i === all.length - 1 })))

const forecast = computed(() => {
  const f = data.value?.forecast
  if (!f)
    return null
  const max = Math.max(1, ...f.weeks.map(w => w.total))
  return {
    ...f,
    windows: [
      { label: 'Next 30 days', value: f.next30 },
      { label: 'Next 60 days', value: f.next60 },
      { label: 'Next 90 days', value: f.next90 },
    ],
    bars: f.weeks.map((w, i) => ({
      ...w,
      pct: (w.total / max) * 100,
      title: `${i === 0 ? 'This week' : `Week of ${formatDate(w.start)}`}: ${money(w.total)}`,
    })),
    extras: [
      { label: 'overdue', value: f.overdue, to: '/payments?tab=overdue', tone: 'text-overdue' },
      { label: 'with no due date', value: f.undated, to: '/payments', tone: '' },
      { label: 'unbilled time', value: f.unbilled, to: '/projects', tone: '' },
    ].filter(x => x.value > 0),
  }
})

const lateIds = computed(() => new Set(data.value?.lateProjects.map(p => p.id)))
const attention = computed(() => data.value ? data.value.overduePayments.length + data.value.readyToInvoice.length + data.value.lateProjects.length : 0)
</script>

<template>
  <PageState :ready="!!data" :error="error" @retry="refresh">
    <div v-if="data" class="grid items-start gap-7 lg:grid-cols-[minmax(0,1.35fr)_minmax(21rem,0.95fr)]">
      <!-- LEFT: Studio Focus Action Queue -->
      <div class="grid min-w-0 grid-cols-[minmax(0,1fr)] content-start gap-6">
        <header>
          <p class="text-xs font-medium text-muted-foreground">
            {{ todayLabel }} · MYT
          </p>
          <h1 class="mt-1 font-display text-3xl font-bold tracking-[-0.03em] text-balance sm:text-[34px] sm:leading-[1.12]">
            {{ greeting }}
          </h1>
          <p class="mt-1.5 text-sm text-muted-foreground">
            <template v-if="attention">
              <span class="font-semibold text-foreground">{{ plural(attention, 'item') }}</span> need{{ attention === 1 ? 's' : '' }} your attention today.
            </template>
            <template v-else>
              Everything is on track. Nothing urgent needs you today.
            </template>
          </p>
        </header>

        <OnboardingChecklist />

        <!-- Overdue Focus Cards (never dismissable) -->
        <section v-if="data.overduePayments.length" aria-labelledby="overdue-title">
          <div class="mb-2.5 flex items-center justify-between gap-2 px-1">
            <h2 id="overdue-title" class="section-kicker text-overdue">
              Overdue · {{ money(data.overdueTotal) }}
            </h2>
            <RouterLink to="/payments?tab=overdue" class="inline-flex items-center gap-1 text-xs font-semibold text-overdue underline-offset-4 hover:underline">
              View all <ArrowRight class="size-3.5" aria-hidden="true" />
            </RouterLink>
          </div>
          <ul class="grid grid-cols-[minmax(0,1fr)] gap-2.5">
            <li
              v-for="p in data.overduePayments"
              :key="p.id"
              class="focus-card-urgent flex flex-wrap items-center gap-3.5 px-4 py-3.5 sm:flex-nowrap"
            >
              <div class="cal-tile-late" aria-hidden="true">
                <span class="text-[9px] font-bold uppercase tracking-[0.06em] opacity-85">Late</span>
                <span class="font-display text-[15px] leading-none font-bold tabular-nums">{{ daysBetween(p.dueDate!, data.today) }}d</span>
              </div>
              <RouterLink :to="`/projects/${p.projectId}`" class="min-w-0 flex-1">
                <span class="block truncate text-sm font-semibold text-foreground hover:text-primary">{{ p.label }} · {{ p.projectTitle }}</span>
                <span class="mt-0.5 block truncate text-xs text-muted-foreground">
                  {{ p.clientName }} · <span class="font-semibold text-overdue">{{ plural(daysBetween(p.dueDate!, data.today), 'day') }} past due</span>
                </span>
              </RouterLink>
              <div class="flex w-full items-center justify-between gap-3 pt-1 sm:w-auto sm:flex-col sm:items-end sm:justify-center sm:gap-1.5 sm:pt-0">
                <span class="money text-sm font-semibold">{{ money(p.amount) }}</span>
                <Button size="xs" variant="destructive" :disabled="busy === `paid${p.id}`" @click="markPaid(p)">
                  Mark paid
                </Button>
              </div>
            </li>
          </ul>
        </section>

        <!-- Ready to invoice -->
        <section aria-labelledby="ready-title">
          <div class="mb-2.5 flex items-center justify-between gap-2 px-1">
            <h2 id="ready-title" class="section-kicker">
              Ready to invoice
            </h2>
            <span class="font-mono text-xs font-medium text-muted-foreground tabular-nums">{{ data.readyToInvoice.length }}</span>
          </div>
          <ul v-if="data.readyToInvoice.length" class="grid grid-cols-[minmax(0,1fr)] gap-2.5">
            <li
              v-for="p in data.readyToInvoice"
              :key="p.id"
              class="focus-card flex flex-wrap items-center gap-3.5 px-4 py-3.5 hover:border-primary/35 sm:flex-nowrap"
            >
              <div v-if="dateBadge(p.dueDate)" class="cal-tile" aria-hidden="true">
                <span class="text-[9px] font-bold uppercase tracking-[0.06em] text-primary">{{ dateBadge(p.dueDate)!.month }}</span>
                <span class="font-display text-base leading-none font-bold">{{ dateBadge(p.dueDate)!.day }}</span>
              </div>
              <div v-else class="cal-tile text-primary" aria-hidden="true">
                <Receipt class="size-4.5" />
              </div>
              <RouterLink :to="`/projects/${p.projectId}`" class="min-w-0 flex-1">
                <span class="block truncate text-sm font-semibold hover:text-primary">{{ p.label }} · {{ p.projectTitle }}</span>
                <span class="mt-0.5 block truncate text-xs text-muted-foreground">
                  {{ p.clientName }} · {{ p.dueDate ? `due ${formatDate(p.dueDate)}` : 'no due date' }}
                </span>
              </RouterLink>
              <div class="flex w-full items-center justify-between gap-3 pt-1 sm:w-auto sm:justify-end sm:pt-0">
                <span class="money text-sm font-semibold">{{ money(p.amount) }}</span>
                <Button size="sm" :disabled="busy === `inv${p.id}`" @click="invoice(p)">
                  <FileText />Invoice
                </Button>
              </div>
            </li>
          </ul>
          <div v-else class="card px-5 py-5 text-sm text-muted-foreground">
            Nothing waiting to be billed. Uninvoiced payments appear here automatically.
          </div>
        </section>

        <!-- This week -->
        <section aria-labelledby="week-title">
          <div class="mb-2.5 flex items-center justify-between gap-2 px-1">
            <h2 id="week-title" class="section-kicker">
              This week · Next 7 days
            </h2>
            <span class="font-mono text-xs text-muted-foreground tabular-nums">{{ weekItems.length }}</span>
          </div>
          <ul v-if="weekItems.length" class="grid grid-cols-[minmax(0,1fr)] gap-2.5">
            <li v-for="i in weekItems" :key="i.key">
              <RouterLink
                :to="i.to"
                class="focus-card flex items-center gap-3.5 px-4 py-3.5 hover:border-primary/35"
              >
                <div class="cal-tile" aria-hidden="true">
                  <span class="text-[9px] font-bold uppercase tracking-[0.06em] text-primary">{{ dateBadge(i.date)!.month }}</span>
                  <span class="font-display text-base leading-none font-bold">{{ dateBadge(i.date)!.day }}</span>
                </div>
                <div class="min-w-0 flex-1">
                  <span class="block truncate text-sm font-semibold">{{ i.title }}</span>
                  <span class="mt-0.5 block truncate text-xs text-muted-foreground">{{ dayHint(i.date) }} · {{ i.sub }}</span>
                </div>
                <div class="flex shrink-0 items-center gap-2.5">
                  <span v-if="i.amount !== null" class="money text-sm font-semibold">{{ money(i.amount) }}</span>
                  <StatusPill v-if="i.amount === null" tone="cobalt" label="Deadline" />
                  <StatusPill v-else-if="i.sent" tone="sent" label="Sent" />
                </div>
              </RouterLink>
            </li>
          </ul>
          <div v-else class="card">
            <EmptyState :icon="CircleCheck" title="A quiet week" description="No payments due and no project deadlines in the next 7 days." />
          </div>
        </section>
      </div>

      <!-- RIGHT: Sticky Wallet Hero & Momentum Panel -->
      <aside class="grid content-start gap-5 lg:sticky lg:top-24">
        <!-- Physical Studio Wallet Card -->
        <section class="wallet-card p-6" aria-label="Studio balance summary">
          <div class="relative z-[1] flex items-center justify-between gap-2">
            <span class="text-[11px] font-semibold uppercase tracking-[0.09em] text-white/70">
              Studio Balance · MYR
            </span>
            <span
              class="inline-flex items-center gap-1.5 rounded-full px-2.5 py-0.5 text-[11px] font-semibold"
              :style="{ background: 'rgb(255 255 255 / 0.13)', color: data.overdueTotal > 0 ? 'var(--wallet-alert)' : 'var(--wallet-accent)' }"
            >
              <span class="size-1.5 rounded-full bg-current" aria-hidden="true" />
              {{ data.overdueTotal > 0 ? `${data.overduePayments.length} overdue` : 'All current' }}
            </span>
          </div>

          <RouterLink to="/payments" class="group relative z-[1] mt-5 block">
            <p class="text-xs text-white/70">
              Total outstanding
            </p>
            <p class="mt-1 font-display text-[34px] leading-tight font-bold tracking-[-0.03em] tabular-nums transition-opacity group-hover:opacity-90">
              {{ money(data.outstandingBalance) }}
            </p>
          </RouterLink>

          <div class="relative z-[1] mt-6 grid grid-cols-3 gap-3 border-t border-white/15 pt-4">
            <RouterLink to="/reports" class="group min-w-0">
              <p class="text-[11px] text-white/65">
                Collected
              </p>
              <p class="money mt-0.5 truncate text-[13px] font-semibold group-hover:underline" :style="{ color: 'var(--wallet-accent)' }">
                {{ money(data.collectedThisMonth) }}
              </p>
            </RouterLink>
            <RouterLink to="/payments?tab=overdue" class="group min-w-0">
              <p class="text-[11px] text-white/65">
                Overdue
              </p>
              <p
                class="money mt-0.5 truncate text-[13px] font-semibold group-hover:underline"
                :style="{ color: data.overdueTotal > 0 ? 'var(--wallet-alert)' : 'rgb(255 255 255 / 0.9)' }"
              >
                {{ money(data.overdueTotal) }}
              </p>
            </RouterLink>
            <RouterLink to="/projects" class="group min-w-0">
              <p class="text-[11px] text-white/65">
                Unbilled
              </p>
              <p class="money mt-0.5 truncate text-[13px] font-semibold text-white group-hover:underline">
                {{ hours(data.unbilledHours) }}
              </p>
            </RouterLink>
          </div>
        </section>

        <!-- Tabbed Cash Flow Card -->
        <section class="card p-5" aria-labelledby="cashflow-title">
          <div class="mb-4 flex items-center justify-between gap-2">
            <h2 id="cashflow-title" class="font-display text-base font-bold tracking-[-0.02em]">
              Cash flow
            </h2>
            <div v-if="forecast" class="inline-flex rounded-full bg-muted p-0.5 text-xs font-semibold" role="tablist" aria-label="Cash flow view">
              <button
                type="button"
                role="tab"
                :aria-selected="cashTab === 'collected'"
                class="rounded-full px-3 py-1 transition-all cursor-pointer"
                :class="cashTab === 'collected' ? 'bg-card text-foreground shadow-xs' : 'text-muted-foreground hover:text-foreground'"
                @click="cashTab = 'collected'"
              >
                6 Months
              </button>
              <button
                type="button"
                role="tab"
                :aria-selected="cashTab === 'forecast'"
                class="rounded-full px-3 py-1 transition-all cursor-pointer"
                :class="cashTab === 'forecast' ? 'bg-card text-foreground shadow-xs' : 'text-muted-foreground hover:text-foreground'"
                @click="cashTab = 'forecast'"
              >
                Forecast
              </button>
            </div>
          </div>

          <!-- 6 Months Collected -->
          <div v-if="cashTab === 'collected' || !forecast">
            <BarChart :buckets="chart" :series="['Collected']" :height="136" />
          </div>

          <!-- Forecast -->
          <div v-else>
            <dl class="grid gap-2 text-sm">
              <div v-for="(w, i) in forecast.windows" :key="w.label" class="flex items-baseline justify-between gap-3">
                <dt class="text-muted-foreground">
                  {{ w.label }}
                </dt>
                <dd class="money" :class="i === 0 ? 'text-base font-semibold text-primary' : 'font-medium'">
                  {{ money(w.value) }}
                </dd>
              </div>
            </dl>
            <div class="mt-4 flex h-16 items-end gap-1.5" role="img" :aria-label="forecast.bars.map(b => b.title).join('; ')">
              <span
                v-for="(b, i) in forecast.bars"
                :key="b.start"
                class="flex-1 rounded-full transition-all"
                :class="b.total ? (i === 0 ? 'bg-primary' : 'bg-primary-soft') : 'bg-chart-muted'"
                :style="{ height: b.total ? `max(${b.pct}%, 6px)` : '3px' }"
                :title="b.title"
              />
            </div>
            <div class="mt-2 flex justify-between font-mono text-[11px] text-muted-foreground" aria-hidden="true">
              <span>This week</span><span>13 weeks</span>
            </div>
            <p v-if="forecast.extras.length" class="mt-4 border-t pt-3 text-xs leading-relaxed text-muted-foreground">
              Not on timeline:
              <template v-for="(x, i) in forecast.extras" :key="x.label">
                <RouterLink :to="x.to" class="font-semibold underline-offset-4 hover:underline" :class="x.tone || 'text-foreground'">{{ money(x.value) }}</RouterLink> {{ x.label }}<template v-if="i < forecast.extras.length - 1">
                  ·
                </template>
              </template>
            </p>
          </div>
        </section>

        <!-- Active Projects -->
        <section class="card overflow-hidden" aria-labelledby="projects-title">
          <div class="flex items-center justify-between border-b px-5 py-3.5">
            <h2 id="projects-title" class="font-display text-base font-bold tracking-[-0.02em]">
              Active projects
            </h2>
            <RouterLink to="/projects" class="link text-xs font-semibold">
              View all
            </RouterLink>
          </div>
          <ul v-if="data.activeProjects.length" class="divide-y">
            <li v-for="p in data.activeProjects.slice(0, 6)" :key="p.id">
              <RouterLink :to="`/projects/${p.id}`" class="flex items-center gap-3 px-5 py-3 transition-colors hover:bg-hover">
                <span class="grid size-8 shrink-0 place-items-center rounded-xl bg-primary-soft font-display text-xs font-bold text-primary">
                  {{ initials(p.clientName) }}
                </span>
                <span class="min-w-0 flex-1">
                  <span class="block truncate text-sm font-semibold">{{ p.title }}</span>
                  <span class="block truncate text-xs text-muted-foreground">{{ p.clientName }}</span>
                </span>
                <span v-if="lateIds.has(p.id)" class="inline-flex items-center gap-1 rounded-full bg-overdue-soft px-2.5 py-0.5 text-xs font-semibold whitespace-nowrap text-overdue">
                  <CalendarClock class="size-3" aria-hidden="true" />{{ daysBetween(p.deadline!, data.today) }}d late
                </span>
                <span v-else class="text-xs font-medium whitespace-nowrap text-muted-foreground">
                  {{ p.deadline ? `Due ${formatDate(p.deadline, { year: false })}` : projectStatus[p.status].label }}
                </span>
              </RouterLink>
            </li>
          </ul>
          <p v-else class="px-5 py-6 text-sm text-muted-foreground">
            No active projects. <RouterLink to="/projects/new" class="link font-medium">
              Start one
            </RouterLink>
          </p>
        </section>
      </aside>
    </div>
  </PageState>
</template>
