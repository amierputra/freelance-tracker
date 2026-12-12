<script setup lang="ts">
import type { Component } from 'vue'
import { BarChart3, Briefcase, FileText, FolderPlus, Home, LogOut, Menu, Moon, Plus, Search, Settings, Sun, UserPlus, Users, Wallet } from 'lucide-vue-next'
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
  <div class="min-h-dvh flex flex-col">
    <!-- Desktop floating capsule header -->
    <header class="sticky top-0 z-30 hidden bg-background/80 backdrop-blur-md lg:block">
      <div class="mx-auto flex h-20 w-full max-w-[1220px] items-center justify-between gap-4 px-8">
        <!-- Brand -->
        <RouterLink to="/" class="flex shrink-0 items-center gap-2.5 rounded-full py-1 pr-2 transition-opacity hover:opacity-85">
          <span class="grid size-9 place-items-center rounded-[12px] bg-primary font-display text-sm font-bold text-primary-foreground shadow-sm">
            FT
          </span>
          <span class="font-display text-[17px] font-bold tracking-[-0.03em] whitespace-nowrap">
            Freelance Tracker
          </span>
        </RouterLink>

        <!-- Center floating capsule nav dock -->
        <nav
          aria-label="Main"
          class="flex items-center gap-1 rounded-full border bg-card/95 p-1.5 shadow-[0_6px_22px_rgb(25_21_40/0.07)] dark:shadow-[0_8px_28px_rgb(0_0_0/0.35)]"
        >
          <RouterLink
            v-for="l in nav"
            :key="l.to"
            :to="l.to"
            class="relative inline-flex h-9 items-center gap-2 rounded-full px-4 text-sm font-medium transition-all"
            :class="isActive(l.to)
              ? 'bg-foreground text-background shadow-xs font-semibold'
              : 'text-muted-foreground hover:bg-accent hover:text-foreground'"
            :aria-current="isActive(l.to) ? 'page' : undefined"
          >
            <span>{{ l.label }}</span>
            <span
              v-if="l.badge && overdue"
              class="grid h-5 min-w-5 place-items-center rounded-full bg-overdue px-1.5 font-mono text-[10px] font-semibold text-white tabular-nums"
            >{{ overdue }}<span class="sr-only"> overdue</span></span>
          </RouterLink>
        </nav>

        <!-- Right utility pills -->
        <div class="flex shrink-0 items-center gap-2">
          <button
            type="button"
            class="inline-flex h-9.5 items-center gap-2 rounded-full border bg-card px-3.5 text-xs font-medium text-muted-foreground shadow-xs transition-colors hover:bg-accent hover:text-foreground cursor-pointer"
            aria-label="Search (opens command palette)"
            @click="paletteOpen = true"
          >
            <Search class="size-3.5" aria-hidden="true" />
            <kbd class="font-mono text-[11px]">{{ mac ? '⌘' : 'Ctrl ' }}K</kbd>
          </button>

          <DropdownMenu>
            <DropdownMenuTrigger as-child>
              <Button size="sm" class="h-9.5 px-4">
                <Plus class="size-4" />New
              </Button>
            </DropdownMenuTrigger>
            <DropdownMenuContent align="end" class="w-48">
              <DropdownMenuItem @select="router.push('/projects/new')">
                <FolderPlus />New project
              </DropdownMenuItem>
              <DropdownMenuItem @select="newClientOpen = true">
                <UserPlus />New client
              </DropdownMenuItem>
            </DropdownMenuContent>
          </DropdownMenu>

          <DropdownMenu>
            <DropdownMenuTrigger as-child>
              <button
                type="button"
                class="grid size-9.5 place-items-center rounded-full border bg-card font-display text-xs font-bold text-primary shadow-xs transition-all hover:border-primary/40 hover:bg-primary-soft cursor-pointer"
                aria-label="Account menu"
              >
                {{ initials(user?.name) }}
              </button>
            </DropdownMenuTrigger>
            <DropdownMenuContent align="end" class="w-56">
              <DropdownMenuLabel class="font-normal">
                <span class="block truncate text-sm font-semibold text-foreground">{{ user?.name }}</span>
                <span class="block truncate text-xs text-muted-foreground">{{ user?.email }}</span>
              </DropdownMenuLabel>
              <DropdownMenuSeparator />
              <DropdownMenuItem @select="router.push('/settings/profile')">
                <Settings />Profile &amp; settings
              </DropdownMenuItem>
              <DropdownMenuItem @select="router.push('/settings/appearance')">
                <Sun v-if="isDark" /><Moon v-else />Appearance &amp; theme
              </DropdownMenuItem>
              <DropdownMenuItem @select="toggleTheme">
                <Sun v-if="isDark" /><Moon v-else />Switch to {{ isDark ? 'light' : 'dark' }}
              </DropdownMenuItem>
              <DropdownMenuSeparator />
              <DropdownMenuItem variant="destructive" @select="signOut">
                <LogOut />Sign out
              </DropdownMenuItem>
            </DropdownMenuContent>
          </DropdownMenu>
        </div>
      </div>
    </header>

    <!-- Mobile top bar -->
    <header class="sticky top-0 z-30 flex h-14 items-center gap-2 border-b bg-background/85 pr-3 pl-4 pt-[env(safe-area-inset-top)] backdrop-blur-md lg:hidden">
      <RouterLink to="/" class="grid size-8 shrink-0 place-items-center rounded-[10px] bg-primary font-display text-xs font-bold text-primary-foreground shadow-xs" aria-label="Today">
        FT
      </RouterLink>
      <p class="flex-1 truncate font-display text-lg font-bold tracking-[-0.02em]">
        {{ route.meta.title }}
      </p>
      <Button variant="ghost" size="icon-sm" aria-label="Search" @click="paletteOpen = true">
        <Search />
      </Button>
      <DropdownMenu>
        <DropdownMenuTrigger as-child>
          <Button size="icon-sm" aria-label="Quick add">
            <Plus />
          </Button>
        </DropdownMenuTrigger>
        <DropdownMenuContent align="end" class="w-48">
          <DropdownMenuItem class="min-h-11" @select="router.push('/projects/new')">
            <FolderPlus />New project
          </DropdownMenuItem>
          <DropdownMenuItem class="min-h-11" @select="newClientOpen = true">
            <UserPlus />New client
          </DropdownMenuItem>
        </DropdownMenuContent>
      </DropdownMenu>
    </header>

    <main class="min-w-0 flex-1 pb-[calc(5.75rem+env(safe-area-inset-bottom))] lg:pb-12">
      <div class="mx-auto w-full max-w-[1220px] px-4 py-5 sm:px-6 lg:px-8 lg:pt-4 lg:pb-8">
        <slot />
      </div>
    </main>

    <!-- Mobile floating capsule dock -->
    <div class="pointer-events-none fixed inset-x-0 bottom-0 z-30 px-3 pb-[calc(0.75rem+env(safe-area-inset-bottom))] lg:hidden">
      <nav
        aria-label="Main"
        class="pointer-events-auto mx-auto grid max-w-md grid-cols-5 items-center rounded-full border bg-card/95 p-1.5 shadow-[0_10px_30px_rgb(25_21_40/0.16)] backdrop-blur-md dark:shadow-[0_12px_34px_rgb(0_0_0/0.55)]"
      >
        <RouterLink
          v-for="l in tabs"
          :key="l.to"
          :to="l.to"
          class="relative flex h-12 flex-col items-center justify-center gap-0.5 rounded-full text-[10px] font-semibold transition-all"
          :class="isActive(l.to) ? 'bg-foreground text-background shadow-xs' : 'text-muted-foreground'"
          :aria-current="isActive(l.to) ? 'page' : undefined"
        >
          <component :is="l.icon" class="size-4.5" aria-hidden="true" />
          {{ l.label }}
          <span
            v-if="l.badge && overdue"
            class="absolute top-1 right-2.5 grid h-4 min-w-4 place-items-center rounded-full bg-overdue px-1 font-mono text-[9px] font-bold text-white tabular-nums"
          >{{ overdue }}<span class="sr-only"> overdue</span></span>
        </RouterLink>
        <button
          type="button"
          class="flex h-12 flex-col items-center justify-center gap-0.5 rounded-full text-[10px] font-semibold transition-all"
          :class="more.some(m => isActive(m.to)) ? 'bg-foreground text-background shadow-xs' : 'text-muted-foreground'"
          @click="moreOpen = true"
        >
          <Menu class="size-4.5" aria-hidden="true" />More
        </button>
      </nav>
    </div>

    <Sheet v-model:open="moreOpen">
      <SheetContent side="bottom" class="gap-0 pb-[env(safe-area-inset-bottom)]">
        <SheetTitle class="px-6 pt-6 pb-2 font-display text-lg font-bold">
          More
        </SheetTitle>
        <SheetDescription class="sr-only">
          Other pages and your account
        </SheetDescription>
        <nav class="grid gap-1 px-3 pb-4">
          <RouterLink v-for="l in more" :key="l.to" :to="l.to" class="flex h-12 items-center gap-3 rounded-2xl px-4 text-sm font-medium transition-colors hover:bg-accent">
            <component :is="l.icon" class="size-5 text-primary" aria-hidden="true" />{{ l.label }}
          </RouterLink>
          <button type="button" class="flex h-12 items-center gap-3 rounded-2xl px-4 text-sm font-medium transition-colors hover:bg-accent" @click="toggleTheme">
            <Sun v-if="isDark" class="size-5 text-primary" /><Moon v-else class="size-5 text-primary" />{{ isDark ? 'Light mode' : 'Dark mode' }}
          </button>
          <button type="button" class="flex h-12 items-center gap-3 rounded-2xl px-4 text-sm font-medium text-overdue transition-colors hover:bg-overdue-soft" @click="signOut">
            <LogOut class="size-5" aria-hidden="true" />Sign out
          </button>
        </nav>
      </SheetContent>
    </Sheet>

    <CommandPalette />
    <ClientForm v-model:open="newClientOpen" @saved="onClientSaved" />
  </div>
</template>
