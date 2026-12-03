import { createApp } from 'vue'
import App from './App.vue'
import { useSession } from './composables/useSession'
import { onUnauthorized } from './lib/api'
import { router } from './router'
import 'vue-sonner/style.css'
import './style.css'

onUnauthorized(() => {
  useSession().set(null)
  const next = router.currentRoute.value.fullPath
  router.push({ path: '/login', query: next === '/' ? {} : { next } })
})

createApp(App).use(router).mount('#app')
