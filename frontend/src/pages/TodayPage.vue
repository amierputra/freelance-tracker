<script setup lang="ts">
import type { Dashboard } from '@/types/api'
import { AlertTriangle, CalendarClock, CircleCheck, FileText } from 'lucide-vue-next'
import { computed } from 'vue'
import BarChart from '@/components/BarChart.vue'
import EmptyState from '@/components/EmptyState.vue'
import OnboardingChecklist from '@/components/OnboardingChecklist.vue'
import PageState from '@/components/PageState.vue'
import { Button } from '@/components/ui/button'
import { useApi } from '@/composables/useApi'
import { usePaymentActions } from '@/composables/usePaymentActions'
import { daysBetween, formatDate, hours, money, monthLabel, plural, projectStatus } from '@/lib/format'

const { data, error, refresh } = useApi<Dashboard>('/dashboard')
const { busy, markPaid, invoice } = usePaymentActions(refresh)

const todayLabel = computed(() => data.value
  ? new Date(`${data.value.today}T00:00:00Z`).toLocaleDateString('en-MY', { timeZone: 'UTC', weekday: 'long', day: 'numeric', month: 'long' })
  : '')

const tiles = computed(() => {
  const d = data.value!
  return [
    { label: 'Outstanding', value: money(d.outstandingBalance), to: '/payments' },
    { label: 'Overdue', value: money(d.overdueTotal), to: '/payments?tab=overdue', alert: d.overdueTotal > 0 },
    { label: 'Collected this month', value: money(d.collectedThisMonth), to: '/reports' },
    { label: 'Unbilled hours', value: hours(d.unbilledHours), to: '/projects' },
  ]
})

// Payments and deadlines in the next 7 days, merged and grouped by date
const week = computed(() => {
  const d = data.value
  if (!d)
    return []
  const items = [
    ...d.dueThisWeek.map(p => ({ key: `p${p.id}`, date: p.dueDate!, title: p.label, sub: `${p.projectTitle} · ${p.clientName}${p.status === 'sent' ? ' · invoice sent' : ''}`, amount: p.amount as number | null, to: `/projects/${p.projectId}` })),
    ...d.deadlinesThisWeek.map(p => ({ key: `d${p.id}`, date: p.deadline!, title: `Deadline: ${p.title}`, sub: p.clientName, amount: null, to: `/projects/${p.id}` })),
  ].sort((a, b) => a.date.localeCompare(b.date))
  const groups = new Map<string, typeof items>()
  for (const i of items)
    groups.set(i.date, [...(groups.get(i.date) ?? []), i])
  return [...groups].map(([date, list]) => ({ date, list }))
})

function dayLabel(date: string) {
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
    windows: [{ label: '30 days', value: f.next30 }, { label: '60 days', value: f.next60 }, { label: '90 days', value: f.next90 }],
    bars: f.weeks.map((w, i) => ({ ...w, pct: (w.total / max) * 100, title: `${i === 0 ? 'This week' : `Week of ${formatDate(w.start)}`}: ${money(w.total)}` })),
    // Money that exists but isn't on the timeline yet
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
    <div v-if="data" class="grid gap-6">
      <header>
        <p class="text-sm text-muted-foreground">
          {{ todayLabel }}
        </p>
        <h1 class="mt-0.5 text-2xl font-semibold tracking-[-0.02em]">
          {{ attention ? `${plural(attention, 'thing')} need${attention === 1 ? 's' : ''} you` : 'Nothing needs you today' }}
        </h1>
      </header>

      <!-- Overdue: never dismissable -->
      <section v-if="data.overduePayments.length" class="overflow-hidden rounded-xl border border-overdue/30 bg-overdue/5" aria-labelledby="overdue-title">
        <div class="flex flex-wrap items-center gap-x-3 gap-y-1 px-4 py-3">
          <AlertTriangle class="size-4 shrink-0 text-overdue" aria-hidden="true" />
          <h2 id="overdue-title" class="font-semibold text-overdue">
            {{ money(data.overdueTotal) }} overdue
          </h2>
          <span class="text-sm text-overdue/80">across {{ plural(data.overduePayments.length, 'payment') }}</span>
          <RouterLink to="/payments?tab=overdue" class="ml-auto pointer-coarse:-my-3 pointer-coarse:py-3 text-sm font-medium text-overdue underline-offset-4 hover:underline">
            View all
          </RouterLink>
        </div>
        <ul class="divide-y divide-overdue/15 border-t border-overdue/15 bg-card">
          <li v-for="p in data.overduePayments" :key="p.id" class="flex flex-wrap items-center gap-x-4 gap-y-2 px-4 py-2.5 sm:flex-nowrap">
            <RouterLink :to="`/projects/${p.projectId}`" class="min-w-0 basis-full sm:basis-0 sm:flex-1">
              <span class="block truncate text-sm font-medium">{{ p.label }} · {{ p.projectTitle }}</span>
              <span class="block truncate text-[13px] text-muted-foreground">
                {{ p.clientName }} · <span class="font-medium text-overdue">{{ plural(daysBetween(p.dueDate!, data.today), 'day') }} late</span>
              </span>
            </RouterLink>
            <span class="flex-1 text-sm font-semibold tabular-nums sm:flex-none">{{ money(p.amount) }}</span>
            <Button size="sm" :disabled="busy === `paid${p.id}`" @click="markPaid(p)">
              Mark paid
            </Button>
          </li>
        </ul>
      </section>

      <OnboardingChecklist />

      <!-- Money tiles -->
      <section class="grid grid-cols-2 gap-3 lg:grid-cols-4" aria-label="Summary">
        <RouterLink v-for="t in tiles" :key="t.label" :to="t.to" class="card px-4 py-3.5 transition-colors hover:bg-hover">
          <p class="eyebrow">
            {{ t.label }}
          </p>
          <p class="mt-1 text-xl font-semibold tracking-[-0.02em] tabular-nums sm:text-2xl" :class="t.alert && 'text-overdue'">
            {{ t.value }}
          </p>
        </RouterLink>
      </section>

      <div class="grid gap-6 lg:grid-cols-[minmax(0,1fr)_22rem]">
        <div class="grid content-start gap-6">
          <!-- Ready to invoice -->
          <section class="card" aria-labelledby="ready-title">
            <div class="flex items-center justify-between border-b px-4 py-3">
              <h2 id="ready-title" class="font-semibold">
                Ready to invoice
              </h2>
              <span class="text-sm text-muted-foreground tabular-nums">{{ data.readyToInvoice.length }}</span>
            </div>
            <ul v-if="data.readyToInvoice.length" class="divide-y">
              <li v-for="p in data.readyToInvoice" :key="p.id" class="flex flex-wrap items-center gap-x-4 gap-y-2 px-4 py-2.5 sm:flex-nowrap">
                <RouterLink :to="`/projects/${p.projectId}`" class="min-w-0 basis-full sm:basis-0 sm:flex-1">
                  <span class="block truncate text-sm font-medium">{{ p.label }} · {{ p.projectTitle }}</span>
                  <span class="block truncate text-[13px] text-muted-foreground">{{ p.clientName }} · {{ p.dueDate ? `due ${formatDate(p.dueDate)}` : 'no due date' }}</span>
                </RouterLink>
                <span class="flex-1 text-sm font-semibold tabular-nums sm:flex-none">{{ money(p.amount) }}</span>
                <Button size="sm" variant="outline" :disabled="busy === `inv${p.id}`" @click="invoice(p)">
                  <FileText />Generate invoice
                </Button>
              </li>
            </ul>
            <p v-else class="px-4 py-6 text-sm text-muted-foreground">
              Nothing waiting. Payments without an invoice show up here.
            </p>
          </section>

          <!-- This week -->
          <section class="card" aria-labelledby="week-title">
            <div class="border-b px-4 py-3">
              <h2 id="week-title" class="font-semibold">
                This week
              </h2>
            </div>
            <div v-if="week.length" class="divide-y">
              <div v-for="g in week" :key="g.date" class="grid gap-1 px-4 py-3 sm:grid-cols-[7rem_1fr]">
                <p class="text-[13px] font-medium text-muted-foreground">
                  {{ dayLabel(g.date) }}
                </p>
                <ul class="grid gap-1">
                  <li v-for="i in g.list" :key="i.key">
                    <RouterLink :to="i.to" class="-mx-2 flex items-center gap-3 rounded-md px-2 py-1 hover:bg-hover pointer-coarse:min-h-11">
                      <CalendarClock v-if="i.amount === null" class="size-4 shrink-0 text-muted-foreground" aria-hidden="true" />
                      <span class="min-w-0 flex-1">
                        <span class="block truncate text-sm font-medium">{{ i.title }}</span>
                        <span class="block truncate text-[13px] text-muted-foreground">{{ i.sub }}</span>
                      </span>
                      <span v-if="i.amount !== null" class="text-sm font-semibold tabular-nums">{{ money(i.amount) }}</span>
                    </RouterLink>
                  </li>
                </ul>
              </div>
            </div>
            <EmptyState v-else :icon="CircleCheck" title="A quiet week" description="No payments due and no deadlines in the next 7 days." />
          </section>
        </div>

        <aside class="grid content-start gap-6">
          <section v-if="forecast" class="card p-4" aria-labelledby="forecast-title">
            <div class="flex items-baseline justify-between">
              <h2 id="forecast-title" class="font-semibold">
                Coming in
              </h2>
              <span class="text-xs text-muted-foreground">Scheduled payments</span>
            </div>
            <dl class="mt-3 grid gap-1.5 text-sm">
              <div v-for="(w, i) in forecast.windows" :key="w.label" class="flex items-baseline justify-between gap-3">
                <dt class="text-muted-foreground">
                  Next {{ w.label }}
                </dt>
                <dd class="tabular-nums" :class="i === 0 ? 'text-base font-semibold tracking-[-0.02em]' : 'font-medium'">
                  {{ money(w.value) }}
                </dd>
              </div>
            </dl>
            <div class="mt-4 flex h-14 items-end gap-1" role="img" :aria-label="forecast.bars.map(b => b.title).join('; ')">
              <span
                v-for="(b, i) in forecast.bars"
                :key="b.start"
                class="flex-1 rounded-t-[3px]"
                :class="b.total ? (i === 0 ? 'bg-cobalt' : 'bg-cobalt/45') : 'bg-chart-muted'"
                :style="{ height: b.total ? `max(${b.pct}%, 4px)` : '2px' }"
                :title="b.title"
              />
            </div>
            <div class="mt-1.5 flex justify-between text-xs text-muted-foreground" aria-hidden="true">
              <span>This week</span><span>13 weeks</span>
            </div>
            <p v-if="forecast.extras.length" class="mt-3 border-t pt-3 text-[13px] text-muted-foreground">
              Not on the timeline:
              <template v-for="(x, i) in forecast.extras" :key="x.label">
                <RouterLink :to="x.to" class="font-medium underline-offset-4 hover:underline" :class="x.tone || 'text-foreground'">{{ money(x.value) }}</RouterLink> {{ x.label }}<template v-if="i < forecast.extras.length - 1">
                  ·
                </template>
              </template>
            </p>
          </section>

          <section class="card p-4" aria-labelledby="collected-title">
            <div class="mb-4 flex items-baseline justify-between">
              <h2 id="collected-title" class="font-semibold">
                Collected
              </h2>
              <span class="text-xs text-muted-foreground">Last 6 months</span>
            </div>
            <BarChart :buckets="chart" :series="['Collected']" :height="140" />
          </section>

          <section class="card" aria-labelledby="projects-title">
            <div class="flex items-center justify-between border-b px-4 py-3">
              <h2 id="projects-title" class="font-semibold">
                Active projects
              </h2>
              <RouterLink to="/projects" class="link pointer-coarse:-m-3 pointer-coarse:p-3 text-sm">
                All
              </RouterLink>
            </div>
            <ul v-if="data.activeProjects.length" class="divide-y">
              <li v-for="p in data.activeProjects.slice(0, 6)" :key="p.id">
                <RouterLink :to="`/projects/${p.id}`" class="flex min-h-10 items-center gap-3 px-4 py-2 hover:bg-hover pointer-coarse:min-h-11">
                  <span class="min-w-0 flex-1">
                    <span class="block truncate text-sm font-medium">{{ p.title }}</span>
                    <span class="block truncate text-[13px] text-muted-foreground">{{ p.clientName }}</span>
                  </span>
                  <span v-if="lateIds.has(p.id)" class="text-[13px] font-medium whitespace-nowrap text-overdue">
                    {{ plural(daysBetween(p.deadline!, data.today), 'day') }} late
                  </span>
                  <span v-else class="text-[13px] whitespace-nowrap text-muted-foreground">
                    {{ p.deadline ? `Due ${formatDate(p.deadline, { year: false })}` : projectStatus[p.status].label }}
                  </span>
                </RouterLink>
              </li>
            </ul>
            <p v-else class="px-4 py-6 text-sm text-muted-foreground">
              No active projects. <RouterLink to="/projects/new" class="link">
                Start one
              </RouterLink>
            </p>
          </section>
        </aside>
      </div>
    </div>
  </PageState>
</template>
