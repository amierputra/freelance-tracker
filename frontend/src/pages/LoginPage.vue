<script setup lang="ts">
import type { User } from '@/types/api'
import { reactive } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import AuthLayout from '@/components/AuthLayout.vue'
import Field from '@/components/Field.vue'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { useAction } from '@/composables/useAction'
import { useSession } from '@/composables/useSession'
import { api } from '@/lib/api'

const route = useRoute()
const router = useRouter()
const session = useSession()
const form = reactive({ email: '', password: '' })
const { busy, errors, run } = useAction()

async function submit() {
  const user = await run('login', () => api<User>('/auth/login', { method: 'POST', body: form }))
  if (!user)
    return
  session.set(user)
  const next = typeof route.query.next === 'string' && /^\/(?![/\\])/.test(route.query.next) ? route.query.next : '/' // '//host' or '/\host' would leave the site
  router.replace(next)
}
</script>

<template>
  <AuthLayout title="Sign in" description="Welcome back. Your clients, payments and invoices are waiting.">
    <form class="grid gap-4" @submit.prevent="submit">
      <Field v-slot="f" label="Email" :error="errors.email">
        <Input :id="f.id" v-model="form.email" type="email" autocomplete="email" required autofocus :aria-invalid="f.invalid" />
      </Field>
      <Field v-slot="f" label="Password" :error="errors.password">
        <Input :id="f.id" v-model="form.password" type="password" autocomplete="current-password" required :aria-invalid="f.invalid" />
      </Field>
      <Button type="submit" size="lg" class="mt-2" :disabled="busy === 'login'">
        {{ busy === 'login' ? 'Signing in…' : 'Sign in' }}
      </Button>
    </form>
    <p class="mt-6 text-center text-sm text-muted-foreground">
      New here? <RouterLink to="/signup" class="link font-medium">
        Create an account
      </RouterLink>
    </p>
  </AuthLayout>
</template>
