<script setup lang="ts">
import type { Component } from 'vue'
import { useLocalStorage } from '@vueuse/core'
import { BarChart3, Briefcase, ChevronsUpDown, FileText, FolderPlus, Home, LogOut, Menu, Moon, PanelLeftClose, PanelLeftOpen, Plus, Search, Settings, Sun, UserPlus, Users, Wallet } from 'lucide-vue-next'
import { computed, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import ClientForm from '@/components/ClientForm.vue'
import CommandPalette from '@/components/CommandPalette.vue'
import { Button } from '@/components/ui/button'
import { DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuLabel, DropdownMenuSeparator, DropdownMenuTrigger } from '@/components/ui/dropdown-menu'
import { Sheet, SheetContent, SheetDescription, SheetTitle } from '@/components/ui/sheet'
import { colorMode, newClientOpen, paletteOpen, toggleTheme } from '@/composables/ui'
import { useBadges } from '@/composables/useBadges'
import { useSession } from '@/composables/useSession'
import { initials } from '@/lib/format'

interface NavLink { to: string, label: string, icon: Component, badge?: boolean }

const route = useRoute()
const router = useRouter()
const { user, logout } = useSession()
const { badges, refresh: refreshBadges } = useBadges()
const collapsed = useLocalStorage('ft-sidebar-collapsed', false)
const moreOpen = ref(false)

const nav: NavLink[] = [
  { to: '/', label: 'Today', icon: Home },
  { to: '/payments', label: 'Payments', icon: Wallet, badge: true },
  { to: '/projects', label: 'Projects', icon: Briefcase },
  { to: '/clients', label: 'Clients', icon: Users },
  { to: '/invoices', label: 'Invoices', icon: FileText },
  { to: '/reports', label: 'Reports', icon: BarChart3 },
]
const tabs = [nav[0]!, nav[1]!, nav[2]!, nav[4]!]
const more = [nav[3]!, nav[5]!, { to: '/settings', label: 'Settings', icon: Settings }]

const overdue = computed(() => badges.value?.overdueCount ?? 0)
const isActive = (to: string) => to === '/' ? route.path === '/' : route.path.startsWith(to)
const isDark = computed(() => colorMode.state.value === 'dark')
const mac = typeof navigator !== 'undefined' && /Mac|iPhone|iPad/.test(navigator.platform)

watch(() => route.path, () => {
  moreOpen.value = false
  refreshBadges()
}, { immediate: true })

async function signOut() {
  await logout()
  router.push('/login')
}

function onClientSaved(c: { id: number }) {
  router.push(`/clients/${c.id}`)
}
</script>

<template>
  <div class="min-h-dvh lg:flex">
    <!-- Desktop sidebar -->
    <aside
      class="sticky top-0 hidden h-dvh shrink-0 flex-col border-r bg-card transition-[width] duration-150 ease-out lg:flex"
      :class="collapsed ? 'w-16' : 'w-60'"
      aria-label="Main"
    >
      <div class="flex h-14 items-center gap-2 px-3" :class="collapsed && 'justify-center'">
        <RouterLink v-if="!collapsed" to="/" class="flex min-w-0 items-center gap-2 rounded-md px-1.5 text-sm font-semibold tracking-[-0.01em] whitespace-nowrap">
          <img src="/favicon.svg" alt="" class="size-6 dark:invert">
          Freelance Tracker
        </RouterLink>
        <Button variant="ghost" size="icon-sm" class="text-muted-foreground" :class="!collapsed && 'ml-auto'" :aria-label="collapsed ? 'Expand sidebar' : 'Collapse sidebar'" @click="collapsed = !collapsed">
          <PanelLeftOpen v-if="collapsed" />
          <PanelLeftClose v-else />
        </Button>
      </div>

      <div class="px-3 pb-2">
        <button
          type="button"
          class="flex h-9 w-full items-center gap-2 rounded-md border bg-background px-2.5 text-sm text-muted-foreground transition-colors hover:text-foreground"
          :class="collapsed && 'justify-center px-0'"
          aria-label="Search (opens command palette)"
          @click="paletteOpen = true"
        >
          <Search class="size-4 shrink-0" aria-hidden="true" />
          <template v-if="!collapsed">
            <span class="flex-1 text-left">Search…</span>
            <kbd class="font-mono text-[11px]">{{ mac ? '⌘' : 'Ctrl ' }}K</kbd>
          </template>
        </button>
      </div>

      <nav class="flex flex-col gap-0.5 px-3 py-2">
        <RouterLink
          v-for="l in nav"
          :key="l.to"
          :to="l.to"
          :title="collapsed ? l.label : undefined"
          class="relative flex h-9 items-center gap-2.5 rounded-md px-2.5 text-sm font-medium transition-colors"
          :class="[isActive(l.to) ? 'bg-accent text-foreground' : 'text-muted-foreground hover:bg-accent/60 hover:text-foreground', collapsed && 'justify-center px-0']"
          :aria-current="isActive(l.to) ? 'page' : undefined"
        >
          <span v-if="isActive(l.to)" class="absolute top-2 bottom-2 left-0 w-0.5 rounded-full bg-cobalt" aria-hidden="true" />
          <component :is="l.icon" class="size-4 shrink-0" :class="isActive(l.to) && 'text-cobalt'" aria-hidden="true" />
          <span v-if="!collapsed">{{ l.label }}</span>
          <span
            v-if="l.badge && overdue"
            class="grid h-5 min-w-5 place-items-center rounded-full bg-overdue px-1.5 text-[11px] font-semibold text-white tabular-nums"
            :class="collapsed ? 'absolute -top-1 right-0.5 h-4 min-w-4 px-1 text-[10px]' : 'ml-auto'"
          >{{ overdue }}<span class="sr-only"> overdue</span></span>
        </RouterLink>
      </nav>

      <div class="mt-auto flex flex-col gap-0.5 border-t px-3 py-3">
        <RouterLink
          to="/settings"
          :title="collapsed ? 'Settings' : undefined"
          class="flex h-9 items-center gap-2.5 rounded-md px-2.5 text-sm font-medium transition-colors"
          :class="[isActive('/settings') ? 'bg-accent text-foreground' : 'text-muted-foreground hover:bg-accent/60 hover:text-foreground', collapsed && 'justify-center px-0']"
        >
          <Settings class="size-4 shrink-0" :class="isActive('/settings') && 'text-cobalt'" aria-hidden="true" />
          <span v-if="!collapsed">Settings</span>
        </RouterLink>
        <DropdownMenu>
          <DropdownMenuTrigger as-child>
            <button type="button" class="flex h-11 w-full items-center gap-2.5 rounded-md px-1.5 text-left text-sm transition-colors hover:bg-accent/60" :class="collapsed && 'justify-center px-0'" aria-label="Account menu">
              <span class="grid size-7 shrink-0 place-items-center rounded-full bg-muted text-[11px] font-semibold">{{ initials(user?.name) }}</span>
              <span v-if="!collapsed" class="min-w-0 flex-1">
                <span class="block truncate font-medium">{{ user?.name }}</span>
                <span class="block truncate text-xs text-muted-foreground">{{ user?.email }}</span>
              </span>
              <ChevronsUpDown v-if="!collapsed" class="size-4 text-muted-foreground" aria-hidden="true" />
            </button>
          </DropdownMenuTrigger>
          <DropdownMenuContent side="top" align="start" class="w-56">
            <DropdownMenuLabel class="truncate font-normal text-muted-foreground">
              {{ user?.email }}
            </DropdownMenuLabel>
            <DropdownMenuSeparator />
            <DropdownMenuItem @select="router.push('/settings/profile')">
              <Settings />Profile & settings
            </DropdownMenuItem>
            <DropdownMenuItem @select="toggleTheme">
              <Sun v-if="isDark" /><Moon v-else />{{ isDark ? 'Light mode' : 'Dark mode' }}
            </DropdownMenuItem>
            <DropdownMenuSeparator />
            <DropdownMenuItem @select="signOut">
              <LogOut />Sign out
            </DropdownMenuItem>
          </DropdownMenuContent>
        </DropdownMenu>
      </div>
    </aside>

    <!-- Mobile top bar -->
    <header class="sticky top-0 z-30 flex h-14 items-center gap-1 border-b bg-background/95 pr-2 pl-4 pt-[env(safe-area-inset-top)] lg:hidden">
      <p class="flex-1 truncate font-semibold">
        {{ route.meta.title }}
      </p>
      <Button variant="ghost" size="icon" aria-label="Search" @click="paletteOpen = true">
        <Search />
      </Button>
      <DropdownMenu>
        <DropdownMenuTrigger as-child>
          <Button variant="ghost" size="icon" aria-label="Quick add">
            <Plus />
          </Button>
        </DropdownMenuTrigger>
        <DropdownMenuContent align="end" class="w-48">
          <DropdownMenuItem class="min-h-11" @select="newClientOpen = true">
            <UserPlus />New client
          </DropdownMenuItem>
          <DropdownMenuItem class="min-h-11" @select="router.push('/projects/new')">
            <FolderPlus />New project
          </DropdownMenuItem>
        </DropdownMenuContent>
      </DropdownMenu>
    </header>

    <main class="min-w-0 flex-1 pb-[calc(4.5rem+env(safe-area-inset-bottom))] lg:pb-0">
      <div class="mx-auto w-full max-w-[1200px] px-4 py-5 sm:px-6 lg:px-8 lg:py-8">
        <slot />
      </div>
    </main>

    <!-- Mobile tab bar -->
    <nav class="fixed inset-x-0 bottom-0 z-30 grid grid-cols-5 border-t bg-background/95 pb-[env(safe-area-inset-bottom)] lg:hidden" aria-label="Main">
      <RouterLink
        v-for="l in tabs"
        :key="l.to"
        :to="l.to"
        class="relative flex h-14 flex-col items-center justify-center gap-0.5 text-[11px] font-medium"
        :class="isActive(l.to) ? 'text-foreground' : 'text-muted-foreground'"
        :aria-current="isActive(l.to) ? 'page' : undefined"
      >
        <component :is="l.icon" class="size-5" :class="isActive(l.to) && 'text-cobalt'" aria-hidden="true" />
        {{ l.label }}
        <span
          v-if="l.badge && overdue"
          class="absolute top-1.5 left-1/2 ml-1.5 grid h-4 min-w-4 place-items-center rounded-full bg-overdue px-1 text-[10px] font-semibold text-white tabular-nums"
        >{{ overdue }}<span class="sr-only"> overdue</span></span>
      </RouterLink>
      <button
        type="button"
        class="flex h-14 flex-col items-center justify-center gap-0.5 text-[11px] font-medium"
        :class="more.some(m => isActive(m.to)) ? 'text-foreground' : 'text-muted-foreground'"
        @click="moreOpen = true"
      >
        <Menu class="size-5" aria-hidden="true" />More
      </button>
    </nav>

    <Sheet v-model:open="moreOpen">
      <SheetContent side="bottom" class="gap-0 rounded-t-xl pb-[env(safe-area-inset-bottom)]">
        <SheetTitle class="px-5 pt-5 pb-2">
          More
        </SheetTitle>
        <SheetDescription class="sr-only">
          Other pages and your account
        </SheetDescription>
        <nav class="grid px-2 pb-3">
          <RouterLink v-for="l in more" :key="l.to" :to="l.to" class="flex h-12 items-center gap-3 rounded-md px-3 text-sm font-medium hover:bg-accent">
            <component :is="l.icon" class="size-5 text-muted-foreground" aria-hidden="true" />{{ l.label }}
          </RouterLink>
          <button type="button" class="flex h-12 items-center gap-3 rounded-md px-3 text-sm font-medium hover:bg-accent" @click="toggleTheme">
            <Sun v-if="isDark" class="size-5 text-muted-foreground" /><Moon v-else class="size-5 text-muted-foreground" />{{ isDark ? 'Light mode' : 'Dark mode' }}
          </button>
          <button type="button" class="flex h-12 items-center gap-3 rounded-md px-3 text-sm font-medium text-overdue hover:bg-accent" @click="signOut">
            <LogOut class="size-5" aria-hidden="true" />Sign out
          </button>
        </nav>
      </SheetContent>
    </Sheet>

    <CommandPalette />
    <ClientForm v-model:open="newClientOpen" @saved="onClientSaved" />
  </div>
</template>
