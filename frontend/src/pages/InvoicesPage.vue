<script setup lang="ts">
import type { InvoiceSummary } from '@/types/api'
import { refDebounced } from '@vueuse/core'
import { FileText, Plus, Search } from 'lucide-vue-next'
import { computed, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import EmptyState from '@/components/EmptyState.vue'
import InvoiceForm from '@/components/InvoiceForm.vue'
import PageHeader from '@/components/PageHeader.vue'
import PageState from '@/components/PageState.vue'
import StatusPill from '@/components/StatusPill.vue'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Tabs, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { useApi } from '@/composables/useApi'
import { formatDate, invoiceTone, money } from '@/lib/format'

type Tab = 'all' | 'draft' | 'sent' | 'overdue' | 'paid'
const route = useRoute()
const router = useRouter()
const TABS: { value: Tab, label: string }[] = [
  { value: 'all', label: 'All' },
  { value: 'draft', label: 'Draft' },
  { value: 'sent', label: 'Sent' },
  { value: 'overdue', label: 'Overdue' },
  { value: 'paid', label: 'Paid' },
]
const tab = computed<Tab>({
  get: () => TABS.some(t => t.value === route.query.tab) ? route.query.tab as Tab : 'all',
  set: v => router.replace({ query: v === 'all' ? {} : { tab: v } }),
})
const q = ref('')
const query = refDebounced(q, 250)
const path = computed(() => {
  const p = new URLSearchParams()
  if (tab.value !== 'all')
    p.set('status', tab.value)
  if (query.value.trim())
    p.set('q', query.value.trim())
  return `/invoices?${p}`
})
const { data, error, refresh } = useApi<InvoiceSummary[]>(path)
const creating = ref(false)
const total = computed(() => (data.value ?? []).reduce((s, i) => s + i.total, 0))
</script>

<template>
  <div>
    <PageHeader title="Invoices" description="Bill a payment or any work on a project. Preview, send and track them here.">
      <template #actions>
        <div v-if="data?.length" class="inline-flex items-center gap-2 rounded-full border bg-card px-4 py-2 text-sm shadow-xs">
          <span class="text-muted-foreground">{{ data.length }}</span>
          <span class="text-border" aria-hidden="true">·</span>
          <span class="money font-semibold text-foreground">{{ money(total) }}</span>
        </div>
        <Button @click="creating = true">
          <Plus />New invoice
        </Button>
      </template>
    </PageHeader>

    <div class="mb-5 flex flex-wrap items-center gap-3">
      <div class="max-w-full overflow-x-auto pb-0.5">
        <Tabs v-model="tab">
          <TabsList>
            <TabsTrigger v-for="t in TABS" :key="t.value" :value="t.value">
              {{ t.label }}
            </TabsTrigger>
          </TabsList>
        </Tabs>
      </div>
      <div class="relative w-full sm:ml-auto sm:w-72">
        <Search class="pointer-events-none absolute top-1/2 left-3.5 size-4 -translate-y-1/2 text-muted-foreground" aria-hidden="true" />
        <Input v-model="q" type="search" placeholder="Number, client, project…" aria-label="Search invoices" class="rounded-full pl-9.5" />
      </div>
    </div>

    <PageState :ready="!!data" :error="error" @retry="refresh">
      <div v-if="data && !data.length" class="card">
        <EmptyState v-if="q || tab !== 'all'" :icon="Search" title="No invoices match" description="Try another search or filter." />
        <EmptyState v-else :icon="FileText" title="No invoices yet" description="Bill a payment you already set up, or any work on a project.">
          <Button @click="creating = true">
            <Plus />New invoice
          </Button>
        </EmptyState>
      </div>
      <template v-else-if="data">
        <div class="card hidden overflow-hidden md:block">
          <table class="data-table">
            <thead>
              <tr>
                <th>Number</th>
                <th>Client</th>
                <th class="hidden md:table-cell">
                  Issued
                </th>
                <th class="hidden sm:table-cell">
                  Due
                </th>
                <th class="text-right!">
                  Total
                </th>
                <th>Status</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="i in data" :key="i.id" class="cursor-pointer" :class="i.overdue && 'bg-overdue-soft/45 hover:bg-overdue-soft/75'" @click="router.push(`/invoices/${i.id}`)">
                <td>
                  <RouterLink :to="`/invoices/${i.id}`" class="font-mono text-[13px] font-semibold text-primary hover:underline" @click.stop>
                    {{ i.invoiceNumber }}
                  </RouterLink>
                </td>
                <td class="w-1/3 max-w-0">
                  <span class="block truncate font-medium">{{ i.clientName }}</span>
                  <span class="block truncate text-xs text-muted-foreground">{{ i.projectTitle }}</span>
                </td>
                <td class="hidden whitespace-nowrap text-[13px] text-muted-foreground md:table-cell">
                  {{ formatDate(i.issueDate) }}
                </td>
                <td class="hidden whitespace-nowrap text-[13px] sm:table-cell" :class="i.overdue ? 'font-semibold text-overdue' : 'text-muted-foreground'">
                  {{ formatDate(i.dueDate) }}
                </td>
                <td class="num font-semibold">
                  {{ money(i.total) }}
                </td>
                <td><StatusPill v-bind="invoiceTone(i)" /></td>
              </tr>
            </tbody>
          </table>
        </div>

        <!-- Phone focus cards -->
        <ul class="grid gap-3 md:hidden">
          <li v-for="i in data" :key="i.id">
            <RouterLink :to="`/invoices/${i.id}`" class="block p-4 active:bg-hover" :class="i.overdue ? 'focus-card-urgent' : 'focus-card'">
              <div class="flex items-start justify-between gap-3">
                <span class="font-mono text-[13px] font-semibold text-primary">{{ i.invoiceNumber }}</span>
                <span class="money text-sm font-semibold">{{ money(i.total) }}</span>
              </div>
              <span class="mt-1 block truncate font-semibold">{{ i.clientName }}</span>
              <span class="block truncate text-xs text-muted-foreground">{{ i.projectTitle }}</span>
              <div class="mt-2.5 flex items-center gap-2">
                <StatusPill v-bind="invoiceTone(i)" />
                <span v-if="i.dueDate" class="text-xs" :class="i.overdue ? 'font-semibold text-overdue' : 'text-muted-foreground'">Due {{ formatDate(i.dueDate) }}</span>
              </div>
            </RouterLink>
          </li>
        </ul>
      </template>
    </PageState>

    <InvoiceForm v-model:open="creating" />
  </div>
</template>
