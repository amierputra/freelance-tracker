<script setup lang="ts">
import type { PaymentFilter, PaymentListItem } from '@/types/api'
import { CircleCheck, FileText, Wallet } from 'lucide-vue-next'
import { computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import EmptyState from '@/components/EmptyState.vue'
import PageHeader from '@/components/PageHeader.vue'
import PageState from '@/components/PageState.vue'
import StatusPill from '@/components/StatusPill.vue'
import { Button } from '@/components/ui/button'
import { Tabs, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { useApi } from '@/composables/useApi'
import { useBadges } from '@/composables/useBadges'
import { usePaymentActions } from '@/composables/usePaymentActions'
import { formatDate, money, paymentTone, relativeDue } from '@/lib/format'

const route = useRoute()
const router = useRouter()
const { badges } = useBadges()
const tabs: { value: PaymentFilter, label: string }[] = [
  { value: 'open', label: 'Open' },
  { value: 'overdue', label: 'Overdue' },
  { value: 'paid', label: 'Paid' },
  { value: 'all', label: 'All' },
]
const tab = computed<PaymentFilter>({
  get: () => tabs.some(t => t.value === route.query.tab) ? route.query.tab as PaymentFilter : 'open',
  set: v => router.replace({ query: v === 'open' ? {} : { tab: v } }),
})

const { data, error, refresh } = useApi<PaymentListItem[]>(() => `/payments?filter=${tab.value}`)
const { busy, markPaid, invoice } = usePaymentActions(refresh)
const today = computed(() => badges.value?.today ?? new Date().toLocaleDateString('en-CA'))
const total = computed(() => (data.value ?? []).reduce((s, p) => s + p.amount, 0))

function when(p: PaymentListItem) {
  return p.status === 'paid' ? `Paid ${formatDate(p.paidDate)}` : relativeDue(p.dueDate, today.value)
}

const emptyCopy: Record<PaymentFilter, { title: string, description: string }> = {
  open: { title: 'Nothing owed right now', description: 'Payments you schedule on a project show up here until they are paid.' },
  overdue: { title: 'Nothing overdue', description: 'Every open payment is still within its due date.' },
  paid: { title: 'No payments received yet', description: 'Mark a payment paid and it lands here.' },
  all: { title: 'No payments yet', description: 'Add a payment schedule to a project to start tracking money owed.' },
}
</script>

<template>
  <div>
    <PageHeader title="Payments" description="Everything clients owe you, and what has come in.">
      <template #actions>
        <div v-if="data?.length" class="inline-flex items-center gap-2 rounded-full border bg-card px-4 py-2 text-sm shadow-xs">
          <span class="text-muted-foreground">{{ data.length }} shown</span>
          <span class="text-border" aria-hidden="true">·</span>
          <span class="money font-semibold text-foreground">{{ money(total) }}</span>
        </div>
      </template>
    </PageHeader>

    <Tabs v-model="tab" class="mb-5">
      <TabsList>
        <TabsTrigger v-for="t in tabs" :key="t.value" :value="t.value">
          {{ t.label }}
          <span v-if="t.value === 'overdue' && badges?.overdueCount" class="grid h-4.5 min-w-4.5 place-items-center rounded-full bg-overdue px-1 font-mono text-[10px] font-bold text-white tabular-nums">{{ badges.overdueCount }}</span>
        </TabsTrigger>
      </TabsList>
    </Tabs>

    <PageState :ready="!!data" :error="error" @retry="refresh">
      <div v-if="data && !data.length" class="card">
        <EmptyState :icon="tab === 'overdue' ? CircleCheck : Wallet" v-bind="emptyCopy[tab]">
          <Button v-if="tab === 'all' || tab === 'open'" as-child>
            <RouterLink to="/projects">
              Go to projects
            </RouterLink>
          </Button>
        </EmptyState>
      </div>

      <template v-else-if="data">
        <!-- Desktop table -->
        <div class="card hidden overflow-hidden md:block">
          <table class="data-table">
            <thead>
              <tr>
                <th>Payment</th>
                <th>Project</th>
                <th>Due</th>
                <th class="text-right!">
                  Amount
                </th>
                <th>Status</th>
                <th><span class="sr-only">Actions</span></th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="p in data" :key="p.id" :class="p.overdue && 'bg-overdue-soft/45 hover:bg-overdue-soft/75'">
                <td class="font-semibold">
                  {{ p.label }}
                </td>
                <td class="max-w-64">
                  <RouterLink :to="`/projects/${p.projectId}`" class="block truncate font-medium hover:text-primary hover:underline">
                    {{ p.projectTitle }}
                  </RouterLink>
                  <RouterLink :to="`/clients/${p.clientId}`" class="block truncate text-xs text-muted-foreground hover:underline">
                    {{ p.clientName }}
                  </RouterLink>
                </td>
                <td class="whitespace-nowrap text-[13px]" :class="p.overdue ? 'font-semibold text-overdue' : 'text-muted-foreground'" :title="formatDate(p.dueDate)">
                  {{ when(p) }}
                </td>
                <td class="num font-semibold">
                  {{ money(p.amount) }}
                </td>
                <td><StatusPill v-bind="paymentTone(p)" /></td>
                <td class="w-px">
                  <div class="row-actions flex justify-end gap-1.5">
                    <Button v-if="p.status !== 'paid'" size="xs" :variant="p.overdue ? 'destructive' : 'default'" :disabled="busy === `paid${p.id}`" @click="markPaid(p)">
                      <CircleCheck />Mark paid
                    </Button>
                    <Button size="xs" variant="outline" :disabled="busy === `inv${p.id}`" @click="invoice(p)">
                      <FileText />{{ p.invoiceId ? p.invoiceNumber : 'Invoice' }}
                    </Button>
                  </div>
                </td>
              </tr>
            </tbody>
          </table>
        </div>

        <!-- Phone focus cards -->
        <ul class="grid gap-3 md:hidden">
          <li
            v-for="p in data"
            :key="p.id"
            class="min-w-0 p-4"
            :class="p.overdue ? 'focus-card-urgent' : 'focus-card'"
          >
            <div class="flex items-start justify-between gap-3">
              <RouterLink :to="`/projects/${p.projectId}`" class="min-w-0">
                <span class="block truncate font-semibold">{{ p.label }}</span>
                <span class="block truncate text-xs text-muted-foreground">{{ p.projectTitle }} · {{ p.clientName }}</span>
              </RouterLink>
              <span class="money shrink-0 text-sm font-semibold whitespace-nowrap">{{ money(p.amount) }}</span>
            </div>
            <div class="mt-2.5 flex items-center gap-2">
              <StatusPill v-bind="paymentTone(p)" />
              <span class="text-xs" :class="p.overdue ? 'font-semibold text-overdue' : 'text-muted-foreground'">{{ when(p) }}</span>
            </div>
            <div class="mt-3.5 grid grid-cols-2 gap-2">
              <Button v-if="p.status !== 'paid'" size="sm" :variant="p.overdue ? 'destructive' : 'default'" :disabled="busy === `paid${p.id}`" @click="markPaid(p)">
                Mark paid
              </Button>
              <Button size="sm" variant="outline" :class="p.status === 'paid' && 'col-span-2'" :disabled="busy === `inv${p.id}`" @click="invoice(p)">
                {{ p.invoiceId ? `Open ${p.invoiceNumber}` : 'Invoice' }}
              </Button>
            </div>
          </li>
        </ul>
      </template>
    </PageState>
  </div>
</template>
