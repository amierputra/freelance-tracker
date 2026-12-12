<script setup lang="ts">
import type { ClientListItem } from '@/types/api'
import { refDebounced } from '@vueuse/core'
import { Plus, Search, Users } from 'lucide-vue-next'
import { computed, ref } from 'vue'
import { useRouter } from 'vue-router'
import ClientForm from '@/components/ClientForm.vue'
import EmptyState from '@/components/EmptyState.vue'
import PageHeader from '@/components/PageHeader.vue'
import PageState from '@/components/PageState.vue'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Tabs, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { useApi } from '@/composables/useApi'
import { initials, money } from '@/lib/format'

const router = useRouter()
const status = ref<'active' | 'inactive' | 'all'>('active')
const q = ref('')
const query = refDebounced(q, 250)
const path = computed(() => {
  const p = new URLSearchParams()
  if (status.value !== 'all')
    p.set('status', status.value)
  if (query.value.trim())
    p.set('q', query.value.trim())
  return `/clients?${p}`
})
const { data, error, refresh } = useApi<ClientListItem[]>(path)
const formOpen = ref(false)
</script>

<template>
  <div>
    <PageHeader title="Clients" description="Everyone you work with, and what they owe.">
      <template #actions>
        <Button @click="formOpen = true">
          <Plus />Add client
        </Button>
      </template>
    </PageHeader>

    <div class="mb-5 flex flex-wrap items-center gap-3">
      <Tabs v-model="status">
        <TabsList>
          <TabsTrigger value="active">
            Active
          </TabsTrigger>
          <TabsTrigger value="inactive">
            Inactive
          </TabsTrigger>
          <TabsTrigger value="all">
            All
          </TabsTrigger>
        </TabsList>
      </Tabs>
      <div class="relative w-full sm:ml-auto sm:w-72">
        <Search class="pointer-events-none absolute top-1/2 left-3.5 size-4 -translate-y-1/2 text-muted-foreground" aria-hidden="true" />
        <Input v-model="q" type="search" placeholder="Search clients…" aria-label="Search clients" class="rounded-full pl-9.5" />
      </div>
    </div>

    <PageState :ready="!!data" :error="error" @retry="refresh">
      <div v-if="data && !data.length" class="card">
        <EmptyState
          v-if="q || status !== 'active'"
          :icon="Search"
          title="No clients match"
          description="Try another search or filter."
        />
        <EmptyState v-else :icon="Users" title="No clients yet" description="Add the people and companies you work for. Projects and invoices hang off them.">
          <Button @click="formOpen = true">
            <Plus />Add your first client
          </Button>
        </EmptyState>
      </div>
      <div v-else-if="data" class="card overflow-hidden">
        <table class="data-table">
          <thead>
            <tr>
              <th>Client</th>
              <th class="hidden md:table-cell">
                Email
              </th>
              <th class="hidden text-right! sm:table-cell">
                Projects
              </th>
              <th class="text-right!">
                Owed
              </th>
              <th class="hidden text-right! md:table-cell">
                Paid
              </th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="c in data" :key="c.id" class="cursor-pointer" @click="router.push(`/clients/${c.id}`)">
              <td>
                <RouterLink :to="`/clients/${c.id}`" class="flex items-center gap-3 py-0.5" @click.stop>
                  <span class="grid size-9 shrink-0 place-items-center rounded-2xl bg-primary-soft font-display text-xs font-bold text-primary">{{ initials(c.name) }}</span>
                  <span class="min-w-0">
                    <span class="block truncate font-semibold">{{ c.name }}<span v-if="c.status === 'inactive'" class="ml-2 rounded-full bg-muted px-2 py-0.5 text-[11px] font-medium text-muted-foreground">Inactive</span></span>
                    <span v-if="c.company" class="block truncate text-xs text-muted-foreground">{{ c.company }}</span>
                  </span>
                </RouterLink>
              </td>
              <td class="hidden max-w-56 truncate text-[13px] text-muted-foreground md:table-cell">
                {{ c.email || '—' }}
              </td>
              <td class="num hidden text-muted-foreground sm:table-cell">
                {{ c.projectCount }}
              </td>
              <td class="num">
                <span :class="c.owed ? 'font-semibold' : 'text-muted-foreground'">{{ money(c.owed) }}</span>
                <span v-if="c.overdue" class="block text-xs font-semibold text-overdue">{{ money(c.overdue) }} overdue</span>
              </td>
              <td class="num hidden text-muted-foreground md:table-cell">
                {{ money(c.paid) }}
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </PageState>

    <ClientForm v-model:open="formOpen" @saved="(c) => router.push(`/clients/${c.id}`)" />
  </div>
</template>
