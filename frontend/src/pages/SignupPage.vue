<script setup lang="ts">
import type { User } from '@/types/api'
import { reactive } from 'vue'
import { useRouter } from 'vue-router'
import AuthLayout from '@/components/AuthLayout.vue'
import Field from '@/components/Field.vue'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { useAction } from '@/composables/useAction'
import { useSession } from '@/composables/useSession'
import { api } from '@/lib/api'

const router = useRouter()
const session = useSession()
const form = reactive({ name: '', email: '', password: '', businessName: '' })
const { busy, errors, run } = useAction()

async function submit() {
  if (form.password.length < 8) {
    errors.value = { password: 'Use at least 8 characters' }
    return
  }
  const user = await run('signup', () => api<User>('/auth/signup', {
    method: 'POST',
    body: { ...form, businessName: form.businessName.trim() || undefined },
  }))
  if (!user)
    return
  session.set(user)
  router.replace('/')
}
</script>

<template>
  <AuthLayout title="Create your account" description="Track clients, payments and invoices in one place. Free, and your data stays yours.">
    <form class="grid gap-4" novalidate @submit.prevent="submit">
      <Field v-slot="f" label="Your name" :error="errors.name">
        <Input :id="f.id" v-model="form.name" autocomplete="name" required autofocus :aria-invalid="f.invalid" />
      </Field>
      <Field v-slot="f" label="Email" :error="errors.email">
        <Input :id="f.id" v-model="form.email" type="email" autocomplete="email" required :aria-invalid="f.invalid" />
      </Field>
      <Field v-slot="f" label="Password" hint="At least 8 characters." :error="errors.password">
        <Input :id="f.id" v-model="form.password" type="password" autocomplete="new-password" required :aria-invalid="f.invalid" :aria-describedby="f.describedby" />
      </Field>
      <Field v-slot="f" label="Business name" optional hint="Printed on your invoices. You can change it later." :error="errors.businessName">
        <Input :id="f.id" v-model="form.businessName" autocomplete="organization" :aria-describedby="f.describedby" />
      </Field>
      <Button type="submit" size="lg" class="mt-2" :disabled="busy === 'signup'">
        {{ busy === 'signup' ? 'Creating account…' : 'Create account' }}
      </Button>
    </form>
    <p class="mt-6 text-center text-sm text-muted-foreground">
      Already have an account? <RouterLink to="/login" class="link font-medium">
        Sign in
      </RouterLink>
    </p>
  </AuthLayout>
</template>
