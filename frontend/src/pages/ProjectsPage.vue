<script setup lang="ts">
import type { ProjectListItem, ProjectStatus } from '@/types/api'
import { Briefcase, CalendarClock, Clock, Plus } from 'lucide-vue-next'
import { computed, ref } from 'vue'
import EmptyState from '@/components/EmptyState.vue'
import PageHeader from '@/components/PageHeader.vue'
import PageState from '@/components/PageState.vue'
import StatusPill from '@/components/StatusPill.vue'
import { Button } from '@/components/ui/button'
import { Tabs, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { useApi } from '@/composables/useApi'
import { useBadges } from '@/composables/useBadges'
import { daysBetween, formatDate, hours, initials, money, plural, projectStatus } from '@/lib/format'

const { badges } = useBadges()
const { data, error, refresh } = useApi<ProjectListItem[]>('/projects')
const filter = ref<'active' | 'done' | 'all'>('active')
const ACTIVE: ProjectStatus[] = ['lead', 'in_progress', 'review']
const visible = computed(() => (data.value ?? []).filter(p =>
  filter.value === 'all' || (filter.value === 'active') === ACTIVE.includes(p.status)))

function deadline(p: ProjectListItem) {
  if (!p.deadline)
    return { text: 'No deadline', late: false }
  const today = badges.value?.today
  const late = !!today && p.deadline < today && ACTIVE.includes(p.status) && p.status !== 'lead'
  return { text: late ? `${plural(daysBetween(p.deadline, today!), 'day')} late` : `Due ${formatDate(p.deadline)}`, late }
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

    <Tabs v-model="filter" class="mb-5">
      <TabsList>
        <TabsTrigger value="active">
          Active
        </TabsTrigger>
        <TabsTrigger value="done">
          Completed &amp; cancelled
        </TabsTrigger>
        <TabsTrigger value="all">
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

      <!-- Studio Focus Project Cards Grid -->
      <ul v-else class="grid gap-3.5 sm:grid-cols-2 lg:grid-cols-3">
        <li v-for="p in visible" :key="p.id">
          <RouterLink
            :to="`/projects/${p.id}`"
            class="flex h-full flex-col justify-between gap-4 p-5 hover:border-primary/40"
            :class="p.overdue ? 'focus-card-urgent' : 'focus-card'"
          >
            <div>
              <div class="flex items-start justify-between gap-2">
                <span class="grid size-9 shrink-0 place-items-center rounded-2xl bg-primary-soft font-display text-xs font-bold text-primary">
                  {{ initials(p.clientName) }}
                </span>
                <StatusPill v-bind="projectStatus[p.status]" />
              </div>
              <h2 class="mt-3.5 line-clamp-2 font-display text-base font-bold tracking-[-0.02em]">
                {{ p.title }}
              </h2>
              <p class="mt-0.5 truncate text-xs text-muted-foreground">
                {{ p.clientName }} · {{ p.pricingType === 'hourly' ? `${money(p.amount)} / h` : money(p.amount) }}
              </p>
            </div>

            <div class="flex items-end justify-between gap-3 border-t pt-3.5">
              <div class="flex flex-col gap-1 text-xs">
                <span class="inline-flex items-center gap-1.5" :class="deadline(p).late ? 'font-semibold text-overdue' : 'text-muted-foreground'">
                  <CalendarClock class="size-3.5 shrink-0" aria-hidden="true" />
                  {{ deadline(p).text }}
                </span>
                <span v-if="p.pricingType === 'hourly'" class="inline-flex items-center gap-1.5 text-muted-foreground">
                  <Clock class="size-3.5 shrink-0" aria-hidden="true" />
                  {{ hours(p.hoursLogged) }} logged
                </span>
              </div>
              <div class="text-right">
                <p class="text-[10px] font-semibold uppercase tracking-[0.06em] text-muted-foreground">
                  Owed
                </p>
                <p class="money text-sm font-semibold" :class="p.owed ? 'text-foreground' : 'text-muted-foreground'">
                  {{ money(p.owed) }}
                </p>
                <p v-if="p.overdue" class="money text-[11px] font-semibold text-overdue">
                  {{ money(p.overdue) }} late
                </p>
              </div>
            </div>
          </RouterLink>
        </li>
      </ul>
    </PageState>
  </div>
</template>
