<script setup lang="ts">
import type { Report } from '@/types/api'
import { BarChart3, ChevronLeft, ChevronRight } from 'lucide-vue-next'
import { computed, ref } from 'vue'
import BarChart from '@/components/BarChart.vue'
import EmptyState from '@/components/EmptyState.vue'
import PageHeader from '@/components/PageHeader.vue'
import PageState from '@/components/PageState.vue'
import { Button } from '@/components/ui/button'
import { useApi } from '@/composables/useApi'
import { initials, money, monthLabel } from '@/lib/format'

const year = ref<number | null>(null)
const { data, error, refresh } = useApi<Report>(() => year.value ? `/reports?year=${year.value}` : '/reports')
const years = computed(() => [...(data.value?.years ?? [])].sort((a, b) => a - b))
const current = computed(() => data.value?.year ?? new Date().getFullYear())
const idx = computed(() => years.value.indexOf(current.value))
const chart = computed(() => (data.value?.months ?? []).map(m => ({ label: monthLabel(m.month), values: [m.collected, m.invoiced] })))
const maxClient = computed(() => Math.max(1, ...(data.value?.byClient ?? []).map(c => c.collected)))
</script>

<template>
  <div>
    <PageHeader title="Reports" description="What you invoiced and collected, by month and by client.">
      <template #actions>
        <div class="inline-flex items-center gap-1 rounded-full border bg-card p-1 shadow-xs" role="group" aria-label="Year">
          <Button variant="ghost" size="icon-sm" :disabled="idx <= 0" aria-label="Previous year" @click="year = years[idx - 1] ?? null">
            <ChevronLeft />
          </Button>
          <span class="w-14 text-center font-display text-sm font-bold tabular-nums" aria-live="polite">{{ current }}</span>
          <Button variant="ghost" size="icon-sm" :disabled="idx < 0 || idx >= years.length - 1" aria-label="Next year" @click="year = years[idx + 1] ?? null">
            <ChevronRight />
          </Button>
        </div>
      </template>
    </PageHeader>

    <PageState :ready="!!data" :error="error" @retry="refresh">
      <div v-if="data" class="grid grid-cols-[minmax(0,1fr)] gap-6">
        <!-- Wallet-styled Yearly Summary Banner -->
        <section class="wallet-card grid divide-y divide-white/15 sm:grid-cols-3 sm:divide-x sm:divide-y-0" aria-label="Year totals">
          <div class="relative z-[1] px-6 py-5">
            <p class="text-[11px] font-semibold uppercase tracking-[0.08em] text-white/70">
              Collected in {{ data.year }}
            </p>
            <p class="mt-1.5 font-display text-2xl font-bold tracking-[-0.03em] tabular-nums sm:text-3xl" :style="{ color: 'var(--wallet-accent)' }">
              {{ money(data.totals.collected) }}
            </p>
          </div>
          <div class="relative z-[1] px-6 py-5">
            <p class="text-[11px] font-semibold uppercase tracking-[0.08em] text-white/70">
              Invoiced in {{ data.year }}
            </p>
            <p class="mt-1.5 font-display text-2xl font-bold tracking-[-0.03em] text-white tabular-nums sm:text-3xl">
              {{ money(data.totals.invoiced) }}
            </p>
          </div>
          <div class="relative z-[1] px-6 py-5">
            <p class="text-[11px] font-semibold uppercase tracking-[0.08em] text-white/70">
              Outstanding now
            </p>
            <p class="mt-1.5 font-display text-2xl font-bold tracking-[-0.03em] text-white tabular-nums sm:text-3xl">
              {{ money(data.totals.outstanding) }}
            </p>
          </div>
        </section>

        <section class="card p-5 sm:p-6" aria-labelledby="monthly-h">
          <h2 id="monthly-h" class="mb-5 font-display text-lg font-bold tracking-[-0.02em]">
            Collected vs invoiced
          </h2>
          <BarChart :buckets="chart" :series="['Collected', 'Invoiced']" :height="220" />
        </section>

        <section class="card overflow-hidden" aria-labelledby="clients-h">
          <div class="border-b px-5 py-4">
            <h2 id="clients-h" class="font-display text-lg font-bold tracking-[-0.02em]">
              Clients by collected
            </h2>
          </div>
          <EmptyState v-if="!data.byClient.length" :icon="BarChart3" title="No client activity" :description="`Nothing collected or owed in ${data.year}.`" />
          <table v-else class="data-table">
            <thead>
              <tr>
                <th class="w-10">
                  #
                </th>
                <th>Client</th>
                <th class="text-right!">
                  Collected
                </th>
                <th class="hidden text-right! sm:table-cell">
                  Outstanding now
                </th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="(c, i) in data.byClient" :key="c.clientId">
                <td class="font-mono text-xs text-muted-foreground tabular-nums">
                  {{ String(i + 1).padStart(2, '0') }}
                </td>
                <td>
                  <div class="flex items-center gap-3">
                    <span class="grid size-8 shrink-0 place-items-center rounded-xl bg-primary-soft font-display text-xs font-bold text-primary">{{ initials(c.clientName) }}</span>
                    <div class="min-w-0 flex-1">
                      <RouterLink :to="`/clients/${c.clientId}`" class="font-semibold hover:text-primary hover:underline">
                        {{ c.clientName }}
                      </RouterLink>
                      <div class="mt-1.5 h-1.5 rounded-full bg-muted" aria-hidden="true">
                        <div class="h-full rounded-full bg-primary" :style="{ width: `${(c.collected / maxClient) * 100}%` }" />
                      </div>
                    </div>
                  </div>
                </td>
                <td class="num font-semibold">
                  {{ money(c.collected) }}
                </td>
                <td class="num hidden text-muted-foreground sm:table-cell">
                  {{ money(c.outstanding) }}
                </td>
              </tr>
            </tbody>
          </table>
        </section>
      </div>
    </PageState>
  </div>
</template>
