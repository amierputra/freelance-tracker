<script setup lang="ts">
import type { ClientDetail } from '@/types/api'
import { Briefcase, Ellipsis, FileText, Mail, Pencil, Phone, Plus, Trash2, UserX } from 'lucide-vue-next'
import { computed, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import ClientForm from '@/components/ClientForm.vue'
import EmptyState from '@/components/EmptyState.vue'
import PageHeader from '@/components/PageHeader.vue'
import PageState from '@/components/PageState.vue'
import StatusPill from '@/components/StatusPill.vue'
import { Button } from '@/components/ui/button'
import { DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuSeparator, DropdownMenuTrigger } from '@/components/ui/dropdown-menu'
import { useAction } from '@/composables/useAction'
import { useApi } from '@/composables/useApi'
import { useConfirm } from '@/composables/useConfirm'
import { api } from '@/lib/api'
import { formatDate, invoiceTone, money, projectStatus } from '@/lib/format'

const route = useRoute()
const router = useRouter()
const confirm = useConfirm()
const { run } = useAction()
const id = computed(() => Number(route.params.id))
const { data: client, error, refresh } = useApi<ClientDetail>(() => `/clients/${id.value}`)
const editOpen = ref(false)

async function setInactive() {
  if (await run('status', () => api(`/clients/${id.value}`, { method: 'PATCH', body: { status: client.value?.status === 'active' ? 'inactive' : 'active' } }), { success: 'Client updated' }))
    refresh()
}

async function remove() {
  const c = client.value!
  const yes = await confirm({
    title: `Delete ${c.name}?`,
    description: `This permanently deletes ${c.projects.length} project(s), their payments, time entries and ${c.invoices.length} invoice(s). It cannot be undone.\n\nIf you just don't work with them any more, mark them inactive instead.`,
    confirmLabel: 'Delete client and everything',
    requireText: c.name,
  })
  if (!yes)
    return
  if (await run('delete', () => api(`/clients/${c.id}`, { method: 'DELETE' }).then(() => true), { success: 'Client deleted' }))
    router.push('/clients')
}
</script>

<template>
  <PageState :ready="!!client" :error="error" @retry="refresh">
    <div v-if="client">
      <PageHeader :title="client.name" :back="{ to: '/clients', label: 'Clients' }">
        <template #description>
          {{ client.company || 'No company' }}<span v-if="client.status === 'inactive'"> · Inactive</span>
        </template>
        <template #actions>
          <Button variant="outline" @click="editOpen = true">
            <Pencil />Edit
          </Button>
          <Button as-child>
            <RouterLink :to="`/projects/new?clientId=${client.id}`">
              <Plus />New project
            </RouterLink>
          </Button>
          <DropdownMenu>
            <DropdownMenuTrigger as-child>
              <Button variant="ghost" size="icon" aria-label="More actions">
                <Ellipsis />
              </Button>
            </DropdownMenuTrigger>
            <DropdownMenuContent align="end">
              <DropdownMenuItem @select="setInactive">
                <UserX />{{ client.status === 'active' ? 'Mark inactive' : 'Mark active' }}
              </DropdownMenuItem>
              <DropdownMenuSeparator />
              <DropdownMenuItem variant="destructive" @select="remove">
                <Trash2 />Delete client
              </DropdownMenuItem>
            </DropdownMenuContent>
          </DropdownMenu>
        </template>
      </PageHeader>

      <div class="grid gap-6 lg:grid-cols-[18rem_minmax(0,1fr)]">
        <aside class="grid content-start gap-4">
          <section class="card grid grid-cols-3 divide-x lg:grid-cols-1 lg:divide-x-0 lg:divide-y" aria-label="Totals">
            <div class="px-4 py-3">
              <p class="eyebrow">
                Owed
              </p>
              <p class="mt-0.5 text-lg font-semibold tracking-[-0.02em] tabular-nums">
                {{ money(client.owed) }}
              </p>
            </div>
            <div class="px-4 py-3">
              <p class="eyebrow">
                Overdue
              </p>
              <p class="mt-0.5 text-lg font-semibold tracking-[-0.02em] tabular-nums" :class="client.overdue ? 'text-overdue' : 'text-muted-foreground'">
                {{ money(client.overdue) }}
              </p>
            </div>
            <div class="px-4 py-3">
              <p class="eyebrow">
                Paid
              </p>
              <p class="mt-0.5 text-lg font-semibold tracking-[-0.02em] tabular-nums">
                {{ money(client.paid) }}
              </p>
            </div>
          </section>
          <section class="card grid gap-2 p-4 text-sm" aria-label="Contact">
            <a v-if="client.email" :href="`mailto:${client.email}`" class="link flex items-center gap-2 truncate pointer-coarse:py-2.5"><Mail class="size-4 shrink-0 text-muted-foreground" />{{ client.email }}</a>
            <a v-if="client.phone" :href="`tel:${client.phone}`" class="link flex items-center gap-2 pointer-coarse:py-2.5"><Phone class="size-4 shrink-0 text-muted-foreground" />{{ client.phone }}</a>
            <p v-if="!client.email && !client.phone" class="text-muted-foreground">
              No contact details.
            </p>
            <p v-if="client.notes" class="mt-2 border-t pt-3 whitespace-pre-line text-muted-foreground">
              {{ client.notes }}
            </p>
          </section>
        </aside>

        <div class="grid content-start gap-6">
          <section class="card overflow-hidden" aria-labelledby="projects-h">
            <h2 id="projects-h" class="border-b px-4 py-3 font-semibold">
              Projects
            </h2>
            <EmptyState v-if="!client.projects.length" :icon="Briefcase" title="No projects yet" description="Start a project to schedule payments and invoices.">
              <Button as-child>
                <RouterLink :to="`/projects/new?clientId=${client.id}`">
                  <Plus />New project
                </RouterLink>
              </Button>
            </EmptyState>
            <table v-else class="data-table">
              <thead>
                <tr>
                  <th>Project</th>
                  <th>Status</th>
                  <th class="text-right!">
                    Owed
                  </th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="p in client.projects" :key="p.id">
                  <td>
                    <RouterLink :to="`/projects/${p.id}`" class="font-medium hover:underline">
                      {{ p.title }}
                    </RouterLink>
                  </td>
                  <td><StatusPill v-bind="projectStatus[p.status]" /></td>
                  <td class="num">
                    <span :class="p.owed ? 'font-semibold' : 'text-muted-foreground'">{{ money(p.owed) }}</span>
                    <span v-if="p.overdue" class="block text-[13px] font-medium text-overdue">{{ money(p.overdue) }} overdue</span>
                  </td>
                </tr>
              </tbody>
            </table>
          </section>

          <section class="card overflow-hidden" aria-labelledby="invoices-h">
            <h2 id="invoices-h" class="border-b px-4 py-3 font-semibold">
              Invoices
            </h2>
            <EmptyState v-if="!client.invoices.length" :icon="FileText" title="No invoices yet" description="Generate one from a project payment." />
            <table v-else class="data-table">
              <thead>
                <tr>
                  <th>Number</th>
                  <th class="hidden sm:table-cell">
                    Issued
                  </th>
                  <th class="text-right!">
                    Total
                  </th>
                  <th>Status</th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="i in client.invoices" :key="i.id" :class="i.overdue && 'bg-overdue/5'">
                  <td>
                    <RouterLink :to="`/invoices/${i.id}`" class="font-mono text-[13px] hover:underline">
                      {{ i.invoiceNumber }}
                    </RouterLink>
                  </td>
                  <td class="hidden text-muted-foreground sm:table-cell">
                    {{ formatDate(i.issueDate) }}
                  </td>
                  <td class="num font-medium">
                    {{ money(i.total) }}
                  </td>
                  <td><StatusPill v-bind="invoiceTone(i)" /></td>
                </tr>
              </tbody>
            </table>
          </section>
        </div>
      </div>

      <ClientForm v-model:open="editOpen" :client="client" @saved="refresh" />
    </div>
  </PageState>
</template>
