<script setup lang="ts">
import type { Component } from 'vue'
import type { SearchResults } from '@/types/api'
import { refDebounced, useEventListener } from '@vueuse/core'
import { BarChart3, Briefcase, FileText, FolderPlus, Home, Moon, Search, Settings, UserPlus, Users, Wallet } from 'lucide-vue-next'
import { ListboxContent, ListboxFilter, ListboxGroup, ListboxGroupLabel, ListboxItem, ListboxRoot } from 'reka-ui'
import { computed, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import { Dialog, DialogContent, DialogDescription, DialogTitle } from '@/components/ui/dialog'
import { newClientOpen, paletteOpen, toggleTheme } from '@/composables/ui'
import { api } from '@/lib/api'
import { invoiceTone } from '@/lib/format'

interface Item { id: string, label: string, hint?: string, icon: Component, run: () => void }

const router = useRouter()
const q = ref('')
const debounced = refDebounced(q, 200)
const results = ref<SearchResults | null>(null)

useEventListener(window, 'keydown', (e: KeyboardEvent) => {
  if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === 'k') {
    e.preventDefault()
    paletteOpen.value = !paletteOpen.value
  }
})

watch(paletteOpen, (o) => {
  if (o)
    q.value = ''
})

let seq = 0
watch(debounced, async (term) => {
  const mine = ++seq
  if (!term.trim()) {
    results.value = null
    return
  }
  const r = await api<SearchResults>(`/search?q=${encodeURIComponent(term.trim())}`).catch(() => null)
  if (mine === seq)
    results.value = r
})

const go = (to: string) => () => router.push(to)

const actions: Item[] = [
  { id: 'a-client', label: 'New client', icon: UserPlus, run: () => { newClientOpen.value = true } },
  { id: 'a-project', label: 'New project', icon: FolderPlus, run: go('/projects/new') },
  { id: 'a-theme', label: 'Toggle light / dark mode', icon: Moon, run: toggleTheme },
]
const pages: Item[] = [
  { id: 'p-today', label: 'Today', icon: Home, run: go('/') },
  { id: 'p-payments', label: 'Payments', icon: Wallet, run: go('/payments') },
  { id: 'p-projects', label: 'Projects', icon: Briefcase, run: go('/projects') },
  { id: 'p-clients', label: 'Clients', icon: Users, run: go('/clients') },
  { id: 'p-invoices', label: 'Invoices', icon: FileText, run: go('/invoices') },
  { id: 'p-reports', label: 'Reports', icon: BarChart3, run: go('/reports') },
  ...(['profile', 'business', 'bank', 'invoicing', 'export', 'appearance'] as const).map(s => ({
    id: `p-settings-${s}`,
    label: `Settings: ${s[0]!.toUpperCase()}${s.slice(1)}`,
    icon: Settings,
    run: go(`/settings/${s}`),
  })),
]

const groups = computed(() => {
  const term = q.value.trim().toLowerCase()
  const match = (i: Item) => !term || i.label.toLowerCase().includes(term)
  const r = results.value
  const out: { heading: string, items: Item[] }[] = []
  if (r && term) {
    out.push({ heading: 'Clients', items: r.clients.map(c => ({ id: `c${c.id}`, label: c.name, hint: c.company || c.email, icon: Users, run: go(`/clients/${c.id}`) })) })
    out.push({ heading: 'Projects', items: r.projects.map(p => ({ id: `pr${p.id}`, label: p.title, hint: p.clientName, icon: Briefcase, run: go(`/projects/${p.id}`) })) })
    out.push({ heading: 'Invoices', items: r.invoices.map(i => ({ id: `i${i.id}`, label: i.invoiceNumber, hint: `${i.clientName} · ${invoiceTone(i).label}`, icon: FileText, run: go(`/invoices/${i.id}`) })) })
  }
  out.push({ heading: 'Actions', items: actions.filter(match) })
  out.push({ heading: 'Go to', items: pages.filter(match) })
  return out.filter(g => g.items.length)
})

function select(id: string) {
  const item = groups.value.flatMap(g => g.items).find(i => i.id === id)
  if (!item)
    return
  paletteOpen.value = false
  item.run()
}
</script>

<template>
  <Dialog v-model:open="paletteOpen">
    <DialogContent :show-close-button="false" class="top-[14vh] translate-y-0 gap-0 overflow-hidden rounded-[22px] p-0 sm:max-w-xl">
      <DialogTitle class="sr-only">
        Search and commands
      </DialogTitle>
      <DialogDescription class="sr-only">
        Search clients, projects and invoices, or run a command.
      </DialogDescription>
      <ListboxRoot highlight-on-hover class="flex flex-col" @update:model-value="(v) => select(String(v))">
        <div class="flex items-center gap-3 border-b px-5">
          <Search class="size-4 shrink-0 text-primary" aria-hidden="true" />
          <ListboxFilter
            v-model="q"
            auto-focus
            aria-label="Search"
            placeholder="Search clients, projects, invoices…"
            class="h-13 w-full bg-transparent text-base outline-none placeholder:text-muted-foreground sm:text-sm"
          />
          <kbd class="hidden rounded-full border bg-muted px-2 py-0.5 font-mono text-[10px] text-muted-foreground sm:block">ESC</kbd>
        </div>
        <ListboxContent class="max-h-[min(60vh,420px)] overflow-y-auto p-2.5">
          <p v-if="!groups.length" class="px-3 py-10 text-center text-sm text-muted-foreground">
            No results for “{{ q }}”
          </p>
          <ListboxGroup v-for="g in groups" :key="g.heading" class="mb-1.5">
            <ListboxGroupLabel class="px-3 pt-2 pb-1 text-[11px] font-bold uppercase tracking-[0.06em] text-muted-foreground">
              {{ g.heading }}
            </ListboxGroupLabel>
            <ListboxItem
              v-for="item in g.items"
              :key="item.id"
              :value="item.id"
              class="flex h-10 cursor-pointer items-center gap-3 rounded-xl px-3 text-sm outline-none transition-colors data-[highlighted]:bg-primary-soft data-[highlighted]:text-primary pointer-coarse:h-11"
            >
              <component :is="item.icon" class="size-4 shrink-0 opacity-75" aria-hidden="true" />
              <span class="truncate font-medium">{{ item.label }}</span>
              <span v-if="item.hint" class="ml-auto truncate text-xs text-muted-foreground">{{ item.hint }}</span>
            </ListboxItem>
          </ListboxGroup>
        </ListboxContent>
      </ListboxRoot>
    </DialogContent>
  </Dialog>
</template>
