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
import { money, monthLabel } from '@/lib/format'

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
        <div class="flex items-center gap-1" role="group" aria-label="Year">
          <Button variant="outline" size="icon" :disabled="idx <= 0" aria-label="Previous year" @click="year = years[idx - 1] ?? null">
            <ChevronLeft />
          </Button>
          <span class="w-14 text-center font-semibold tabular-nums" aria-live="polite">{{ current }}</span>
          <Button variant="outline" size="icon" :disabled="idx < 0 || idx >= years.length - 1" aria-label="Next year" @click="year = years[idx + 1] ?? null">
            <ChevronRight />
          </Button>
        </div>
      </template>
    </PageHeader>

    <PageState :ready="!!data" :error="error" @retry="refresh">
      <div v-if="data" class="grid grid-cols-[minmax(0,1fr)] gap-6">
        <section class="card grid divide-y sm:grid-cols-3 sm:divide-x sm:divide-y-0" aria-label="Year totals">
          <div class="px-4 py-3">
            <p class="eyebrow">
              Collected in {{ data.year }}
            </p>
            <p class="mt-0.5 text-lg font-semibold tracking-[-0.02em] tabular-nums sm:text-2xl">
              {{ money(data.totals.collected) }}
            </p>
          </div>
          <div class="px-4 py-3">
            <p class="eyebrow">
              Invoiced in {{ data.year }}
            </p>
            <p class="mt-0.5 text-lg font-semibold tracking-[-0.02em] tabular-nums sm:text-2xl">
              {{ money(data.totals.invoiced) }}
            </p>
          </div>
          <div class="px-4 py-3">
            <p class="eyebrow">
              Outstanding now
            </p>
            <p class="mt-0.5 text-lg font-semibold tracking-[-0.02em] tabular-nums sm:text-2xl">
              {{ money(data.totals.outstanding) }}
            </p>
          </div>
        </section>

        <section class="card p-4 sm:p-5" aria-labelledby="monthly-h">
          <h2 id="monthly-h" class="mb-4 font-semibold">
            Collected vs invoiced
          </h2>
          <BarChart :buckets="chart" :series="['Collected', 'Invoiced']" :height="220" />
        </section>

        <section class="card overflow-hidden" aria-labelledby="clients-h">
          <h2 id="clients-h" class="border-b px-4 py-3 font-semibold">
            Clients by collected
          </h2>
          <EmptyState v-if="!data.byClient.length" :icon="BarChart3" title="No client activity" :description="`Nothing collected or owed in ${data.year}.`" />
          <table v-else class="data-table">
            <thead>
              <tr>
                <th class="w-8">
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
                <td class="text-muted-foreground tabular-nums">
                  {{ i + 1 }}
                </td>
                <td>
                  <RouterLink :to="`/clients/${c.clientId}`" class="font-medium hover:underline">
                    {{ c.clientName }}
                  </RouterLink>
                  <div class="mt-1 h-1 rounded-full bg-muted" aria-hidden="true">
                    <div class="h-full rounded-full bg-cobalt" :style="{ width: `${(c.collected / maxClient) * 100}%` }" />
                  </div>
                </td>
                <td class="num font-medium">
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
