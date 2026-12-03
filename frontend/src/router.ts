import { createRouter, createWebHistory } from 'vue-router'
import { useSession } from '@/composables/useSession'

declare module 'vue-router' {
  // public: signed-out pages (login). bare: open to anyone, no app shell (client-facing invoice link).
  interface RouteMeta { public?: boolean, bare?: boolean, title?: string }
}

export const router = createRouter({
  history: createWebHistory(),
  scrollBehavior: (_to, _from, saved) => saved ?? { top: 0 },
  routes: [
    { path: '/login', component: () => import('@/pages/LoginPage.vue'), meta: { public: true, title: 'Sign in' } },
    { path: '/signup', component: () => import('@/pages/SignupPage.vue'), meta: { public: true, title: 'Create account' } },
    { path: '/', component: () => import('@/pages/TodayPage.vue'), meta: { title: 'Today' } },
    { path: '/payments', component: () => import('@/pages/PaymentsPage.vue'), meta: { title: 'Payments' } },
    { path: '/clients', component: () => import('@/pages/ClientsPage.vue'), meta: { title: 'Clients' } },
    { path: '/clients/:id(\\d+)', component: () => import('@/pages/ClientPage.vue'), meta: { title: 'Client' } },
    { path: '/projects', component: () => import('@/pages/ProjectsPage.vue'), meta: { title: 'Projects' } },
    { path: '/projects/new', component: () => import('@/pages/ProjectNewPage.vue'), meta: { title: 'New project' } },
    { path: '/projects/:id(\\d+)', component: () => import('@/pages/ProjectPage.vue'), meta: { title: 'Project' } },
    { path: '/invoices', component: () => import('@/pages/InvoicesPage.vue'), meta: { title: 'Invoices' } },
    { path: '/invoices/:id(\\d+)', component: () => import('@/pages/InvoicePage.vue'), meta: { title: 'Invoice' } },
    { path: '/reports', component: () => import('@/pages/ReportsPage.vue'), meta: { title: 'Reports' } },
    { path: '/settings', redirect: '/settings/profile' },
    { path: '/settings/:section(profile|business|bank|invoicing|export|appearance)', component: () => import('@/pages/SettingsPage.vue'), meta: { title: 'Settings' } },
    { path: '/i/:token([0-9a-f]{64})', component: () => import('@/pages/PublicInvoicePage.vue'), meta: { bare: true, title: 'Invoice' } },
    { path: '/:pathMatch(.*)*', component: () => import('@/pages/NotFoundPage.vue'), meta: { title: 'Not found' } },
  ],
})

router.beforeEach(async (to) => {
  if (to.meta.bare)
    return
  const user = await useSession().load()
  if (!user && !to.meta.public)
    return { path: '/login', query: to.fullPath === '/' ? {} : { next: to.fullPath } }
  if (user && to.meta.public)
    return '/'
})

router.afterEach((to) => {
  document.title = to.meta.title ? `${to.meta.title} · Freelance Tracker` : 'Freelance Tracker'
})
