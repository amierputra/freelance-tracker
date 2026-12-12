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
              <Button variant="outline" size="icon" aria-label="More actions">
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

      <div class="grid gap-6 lg:grid-cols-[20rem_minmax(0,1fr)]">
        <aside class="grid content-start gap-4">
          <!-- Client Wallet Summary -->
          <section class="wallet-card p-5" aria-label="Totals">
            <div class="relative z-[1]">
              <p class="text-[11px] font-semibold uppercase tracking-[0.08em] text-white/70">
                Currently owed
              </p>
              <p class="mt-1 font-display text-3xl font-bold tracking-[-0.03em] tabular-nums">
                {{ money(client.owed) }}
              </p>
            </div>
            <div class="relative z-[1] mt-5 grid grid-cols-2 gap-3 border-t border-white/15 pt-4">
              <div>
                <p class="text-[11px] text-white/65">
                  Overdue
                </p>
                <p class="money mt-0.5 text-sm font-semibold" :style="{ color: client.overdue ? 'var(--wallet-alert)' : 'rgb(255 255 255 / 0.85)' }">
                  {{ money(client.overdue) }}
                </p>
              </div>
              <div>
                <p class="text-[11px] text-white/65">
                  Paid total
                </p>
                <p class="money mt-0.5 text-sm font-semibold" :style="{ color: 'var(--wallet-accent)' }">
                  {{ money(client.paid) }}
                </p>
              </div>
            </div>
          </section>

          <section class="card grid gap-2.5 p-5 text-sm" aria-label="Contact">
            <p class="section-kicker">
              Contact
            </p>
            <a v-if="client.email" :href="`mailto:${client.email}`" class="flex items-center gap-2.5 truncate rounded-xl bg-muted/50 px-3 py-2 text-sm font-medium transition-colors hover:bg-primary-soft hover:text-primary"><Mail class="size-4 shrink-0 text-primary" />{{ client.email }}</a>
            <a v-if="client.phone" :href="`tel:${client.phone}`" class="flex items-center gap-2.5 rounded-xl bg-muted/50 px-3 py-2 text-sm font-medium transition-colors hover:bg-primary-soft hover:text-primary"><Phone class="size-4 shrink-0 text-primary" />{{ client.phone }}</a>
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
            <div class="border-b px-5 py-4">
              <h2 id="projects-h" class="font-display text-base font-bold tracking-[-0.02em]">
                Projects
              </h2>
            </div>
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
                    <RouterLink :to="`/projects/${p.id}`" class="font-semibold hover:text-primary hover:underline">
                      {{ p.title }}
                    </RouterLink>
                  </td>
                  <td><StatusPill v-bind="projectStatus[p.status]" /></td>
                  <td class="num">
                    <span :class="p.owed ? 'font-semibold' : 'text-muted-foreground'">{{ money(p.owed) }}</span>
                    <span v-if="p.overdue" class="block text-xs font-semibold text-overdue">{{ money(p.overdue) }} overdue</span>
                  </td>
                </tr>
              </tbody>
            </table>
          </section>

          <section class="card overflow-hidden" aria-labelledby="invoices-h">
            <div class="border-b px-5 py-4">
              <h2 id="invoices-h" class="font-display text-base font-bold tracking-[-0.02em]">
                Invoices
              </h2>
            </div>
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
                <tr v-for="i in client.invoices" :key="i.id" :class="i.overdue && 'bg-overdue-soft/45'">
                  <td>
                    <RouterLink :to="`/invoices/${i.id}`" class="font-mono text-[13px] font-semibold text-primary hover:underline">
                      {{ i.invoiceNumber }}
                    </RouterLink>
                  </td>
                  <td class="hidden text-[13px] text-muted-foreground sm:table-cell">
                    {{ formatDate(i.issueDate) }}
                  </td>
                  <td class="num font-semibold">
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
