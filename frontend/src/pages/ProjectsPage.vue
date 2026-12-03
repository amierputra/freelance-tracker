<script setup lang="ts">
import type { ProjectListItem, ProjectStatus } from '@/types/api'
import { Briefcase, Plus } from 'lucide-vue-next'
import { computed, ref } from 'vue'
import { useRouter } from 'vue-router'
import EmptyState from '@/components/EmptyState.vue'
import PageHeader from '@/components/PageHeader.vue'
import PageState from '@/components/PageState.vue'
import StatusPill from '@/components/StatusPill.vue'
import { Button } from '@/components/ui/button'
import { Tabs, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { useApi } from '@/composables/useApi'
import { useBadges } from '@/composables/useBadges'
import { daysBetween, formatDate, hours, money, plural, projectStatus } from '@/lib/format'

const router = useRouter()
const { badges } = useBadges()
const { data, error, refresh } = useApi<ProjectListItem[]>('/projects')
const filter = ref<'active' | 'done' | 'all'>('active')
const ACTIVE: ProjectStatus[] = ['lead', 'in_progress', 'review']
const visible = computed(() => (data.value ?? []).filter(p =>
  filter.value === 'all' || (filter.value === 'active') === ACTIVE.includes(p.status)))

function deadline(p: ProjectListItem) {
  if (!p.deadline)
    return { text: '—', late: false }
  const today = badges.value?.today
  const late = !!today && p.deadline < today && ACTIVE.includes(p.status) && p.status !== 'lead'
  return { text: late ? `${plural(daysBetween(p.deadline, today!), 'day')} late` : formatDate(p.deadline), late }
}
</script>

<template>
  <div>
    <PageHeader title="Projects" description="What you're working on, and what each one is worth.">
      <template #actions>
        <Button as-child>
          <RouterLink to="/projects/new">
            <Plus />New project
          </RouterLink>
        </Button>
      </template>
    </PageHeader>

    <Tabs v-model="filter" class="mb-4">
      <TabsList>
        <TabsTrigger value="active" class="px-3">
          Active
        </TabsTrigger>
        <TabsTrigger value="done" class="px-3">
          Completed & cancelled
        </TabsTrigger>
        <TabsTrigger value="all" class="px-3">
          All
        </TabsTrigger>
      </TabsList>
    </Tabs>

    <PageState :ready="!!data" :error="error" @retry="refresh">
      <div v-if="!visible.length" class="card">
        <EmptyState v-if="data?.length" :icon="Briefcase" title="Nothing here" description="No projects match this filter." />
        <EmptyState v-else :icon="Briefcase" title="No projects yet" description="A project holds the payment schedule, time entries and invoices for one piece of work.">
          <Button as-child>
            <RouterLink to="/projects/new">
              <Plus />Create your first project
            </RouterLink>
          </Button>
        </EmptyState>
      </div>
      <div v-else class="card overflow-hidden">
        <table class="data-table">
          <thead>
            <tr>
              <th>Project</th>
              <th class="hidden sm:table-cell">
                Status
              </th>
              <th class="hidden md:table-cell">
                Deadline
              </th>
              <th class="hidden text-right! lg:table-cell">
                Hours
              </th>
              <th class="text-right!">
                Owed
              </th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="p in visible" :key="p.id" class="cursor-pointer" @click="router.push(`/projects/${p.id}`)">
              <td class="max-w-0 w-1/2">
                <RouterLink :to="`/projects/${p.id}`" class="block truncate font-medium max-sm:line-clamp-2 max-sm:whitespace-normal" @click.stop>
                  {{ p.title }}
                </RouterLink>
                <span class="block truncate text-[13px] text-muted-foreground">{{ p.clientName }}<span class="max-sm:hidden"> · {{ p.pricingType === 'hourly' ? `${money(p.amount)} / h` : money(p.amount) }}</span></span>
              </td>
              <td class="hidden sm:table-cell">
                <StatusPill v-bind="projectStatus[p.status]" />
              </td>
              <td class="hidden whitespace-nowrap md:table-cell" :class="deadline(p).late ? 'font-medium text-overdue' : 'text-muted-foreground'">
                {{ deadline(p).text }}
              </td>
              <td class="num hidden text-muted-foreground lg:table-cell">
                {{ p.pricingType === 'hourly' ? hours(p.hoursLogged) : '—' }}
              </td>
              <td class="num">
                <span :class="p.owed ? 'font-semibold' : 'text-muted-foreground'">{{ money(p.owed) }}</span>
                <span v-if="p.overdue" class="block text-[13px] font-medium text-overdue">{{ money(p.overdue) }} overdue</span>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </PageState>
  </div>
</template>
