<script setup lang="ts">
import type { Settings, User } from '@/types/api'
import { Building2, Download, ImageUp, KeyRound, Landmark, Monitor, Moon, Palette, Receipt, Sun, Trash2, UserRound } from 'lucide-vue-next'
import { computed, reactive, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import Field from '@/components/Field.vue'
import MoneyInput from '@/components/MoneyInput.vue'
import NativeSelect from '@/components/NativeSelect.vue'
import PageHeader from '@/components/PageHeader.vue'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Textarea } from '@/components/ui/textarea'
import { colorMode } from '@/composables/ui'
import { useAction } from '@/composables/useAction'
import { useApi } from '@/composables/useApi'
import { useSession } from '@/composables/useSession'
import { api } from '@/lib/api'

const SECTIONS = [
  { key: 'profile', label: 'Profile', icon: UserRound, description: 'Your name, sign-in email and password.' },
  { key: 'business', label: 'Business', icon: Building2, description: 'Shown at the top of every invoice.' },
  { key: 'bank', label: 'Bank details', icon: Landmark, description: 'Where clients pay you. Printed on every invoice and shown on the client link.' },
  { key: 'invoicing', label: 'Invoicing', icon: Receipt, description: 'Numbering, payment terms, reminders and the note at the bottom of every invoice.' },
  { key: 'export', label: 'Export', icon: Download, description: 'Download your data as CSV, for your accountant or a spreadsheet.' },
  { key: 'appearance', label: 'Appearance', icon: Palette, description: 'Light, dark, or follow your device.' },
] as const
type SectionKey = typeof SECTIONS[number]['key']

const SECTION_FIELDS: Partial<Record<SectionKey, (keyof Settings)[]>> = {
  business: ['businessName', 'businessEmail', 'businessPhone', 'businessAddress'],
  bank: ['bankName', 'bankAccountName', 'bankAccountNumber'],
  invoicing: ['invoicePrefix', 'nextInvoiceNumber', 'paymentTermsDays', 'defaultHourlyRate', 'invoiceNotes', 'remindersEnabled'],
}

const route = useRoute()
const router = useRouter()
const section = computed(() => SECTIONS.find(s => s.key === route.params.section) ?? SECTIONS[0])
const { user, set: setUser } = useSession()
const { data: settings, refresh } = useApi<Settings>('/settings')
const { busy, errors, run } = useAction()

// --- Settings sections ---
const form = reactive({} as Settings)
watch(settings, s => s && Object.assign(form, s), { immediate: true })
const fields = computed(() => SECTION_FIELDS[section.value.key] ?? [])
const dirty = computed(() => !!settings.value && fields.value.some(k => form[k] !== settings.value![k]))
const nextNumberPreview = computed(() => `${form.invoicePrefix || 'INV'}-${String(form.nextInvoiceNumber || 1).padStart(4, '0')}`)

async function saveSettings() {
  const body = Object.fromEntries(fields.value.map(k => [k, form[k]]))
  const s = await run('settings', () => api<Settings>('/settings', { method: 'PATCH', body }), { success: 'Settings saved' })
  if (s)
    settings.value = s
}

// --- DuitNow QR (saved on upload, separate from the bank form) ---
const qrInput = ref<HTMLInputElement>()
const qrVersion = ref(0) // busts the cached preview after a new upload
async function uploadQR(e: Event) {
  const file = (e.target as HTMLInputElement).files?.[0]
  ;(e.target as HTMLInputElement).value = ''
  if (!file)
    return
  if (file.size > 512 * 1024) {
    errors.value = { image: 'Image must be 512 KB or smaller' }
    return
  }
  const image = await new Promise<string>((resolve, reject) => {
    const r = new FileReader()
    r.onload = () => resolve(r.result as string)
    r.onerror = () => reject(r.error)
    r.readAsDataURL(file)
  })
  const s = await run('qr', () => api<Settings>('/settings/duitnow-qr', { method: 'PUT', body: { image } }), { success: 'DuitNow QR saved' })
  if (s) {
    settings.value = s
    qrVersion.value++
  }
}
async function removeQR() {
  if (await run('qr', () => api('/settings/duitnow-qr', { method: 'DELETE' }).then(() => true), { success: 'DuitNow QR removed' }))
    refresh()
}

// --- Profile ---
const profile = reactive({ name: '', email: '' })
watch(user, u => u && Object.assign(profile, { name: u.name, email: u.email }), { immediate: true })
const profileDirty = computed(() => !!user.value && (profile.name !== user.value.name || profile.email !== user.value.email))
async function saveProfile() {
  const u = await run('profile', () => api<User>('/auth/me', { method: 'PATCH', body: profile }), { success: 'Profile saved' })
  if (u)
    setUser(u)
}

const pw = reactive({ currentPassword: '', newPassword: '' })
async function changePassword() {
  if (pw.newPassword.length < 8) {
    errors.value = { newPassword: 'Use at least 8 characters' }
    return
  }
  const ok = await run('password', () => api('/auth/password', { method: 'POST', body: pw }).then(() => true), { success: 'Password changed. Other devices were signed out.' })
  if (ok)
    Object.assign(pw, { currentPassword: '', newPassword: '' })
}

// --- Appearance ---
const MODES = [
  { value: 'light', label: 'Light', icon: Sun },
  { value: 'dark', label: 'Dark', icon: Moon },
  { value: 'auto', label: 'System', icon: Monitor },
] as const

async function showOnboarding() {
  if (await run('onb', () => api('/onboarding/dismiss', { method: 'POST', body: { dismissed: false } }).then(() => true)))
    router.push('/')
}

const mode = computed({
  get: () => colorMode.store.value,
  set: (v) => {
    colorMode.store.value = v
  },
})

const EXPORTS = ['clients', 'projects', 'payments', 'invoices'] as const
const sectionOptions = SECTIONS.map(s => ({ value: s.key as string, label: s.label }))
</script>

<template>
  <div>
    <PageHeader title="Settings" />

    <div class="grid gap-6 md:grid-cols-[12rem_minmax(0,1fr)] lg:gap-10">
      <!-- Section nav -->
      <nav aria-label="Settings sections" class="hidden md:block">
        <ul class="grid gap-0.5">
          <li v-for="s in SECTIONS" :key="s.key">
            <RouterLink
              :to="`/settings/${s.key}`"
              class="flex h-9 items-center gap-2.5 rounded-md px-2.5 text-sm font-medium transition-colors"
              :class="section.key === s.key ? 'bg-accent text-foreground' : 'text-muted-foreground hover:bg-accent/60 hover:text-foreground'"
              :aria-current="section.key === s.key ? 'page' : undefined"
            >
              <component :is="s.icon" class="size-4" :class="section.key === s.key && 'text-cobalt'" aria-hidden="true" />{{ s.label }}
            </RouterLink>
          </li>
        </ul>
      </nav>
      <div class="md:hidden">
        <NativeSelect :model-value="section.key as string" :options="sectionOptions" aria-label="Settings section" @update:model-value="(v) => router.push(`/settings/${v}`)" />
      </div>

      <div class="grid max-w-2xl content-start gap-4">
        <div>
          <h2 class="text-lg font-semibold tracking-[-0.01em]">
            {{ section.label }}
          </h2>
          <p class="text-sm text-muted-foreground">
            {{ section.description }}
          </p>
        </div>

        <!-- Profile -->
        <template v-if="section.key === 'profile'">
          <form class="card grid gap-4 p-4 sm:p-5" novalidate @submit.prevent="saveProfile">
            <Field v-slot="f" label="Name" :error="errors.name">
              <Input :id="f.id" v-model="profile.name" autocomplete="name" :aria-invalid="f.invalid" />
            </Field>
            <Field v-slot="f" label="Email" hint="Used to sign in." :error="errors.email">
              <Input :id="f.id" v-model="profile.email" type="email" autocomplete="email" :aria-invalid="f.invalid" :aria-describedby="f.describedby" />
            </Field>
            <div class="flex justify-end">
              <Button type="submit" :disabled="!profileDirty || busy === 'profile'">
                Save profile
              </Button>
            </div>
          </form>
          <form class="card grid gap-4 p-4 sm:p-5" novalidate @submit.prevent="changePassword">
            <h3 class="flex items-center gap-2 font-medium">
              <KeyRound class="size-4 text-muted-foreground" aria-hidden="true" />Change password
            </h3>
            <div class="grid gap-4 sm:grid-cols-2">
              <Field v-slot="f" label="Current password" :error="errors.currentPassword">
                <Input :id="f.id" v-model="pw.currentPassword" type="password" autocomplete="current-password" :aria-invalid="f.invalid" />
              </Field>
              <Field v-slot="f" label="New password" hint="At least 8 characters." :error="errors.newPassword">
                <Input :id="f.id" v-model="pw.newPassword" type="password" autocomplete="new-password" :aria-invalid="f.invalid" :aria-describedby="f.describedby" />
              </Field>
            </div>
            <div class="flex justify-end">
              <Button type="submit" variant="outline" :disabled="!pw.currentPassword || !pw.newPassword || busy === 'password'">
                Change password
              </Button>
            </div>
          </form>
        </template>

        <!-- Settings-backed sections -->
        <form v-else-if="fields.length && settings" class="card grid gap-4 p-4 sm:p-5" novalidate @submit.prevent="saveSettings">
          <template v-if="section.key === 'business'">
            <Field v-slot="f" label="Business name" :error="errors.businessName">
              <Input :id="f.id" v-model="form.businessName" autocomplete="organization" :aria-invalid="f.invalid" />
            </Field>
            <div class="grid gap-4 sm:grid-cols-2">
              <Field v-slot="f" label="Email" :error="errors.businessEmail">
                <Input :id="f.id" v-model="form.businessEmail" type="email" :aria-invalid="f.invalid" />
              </Field>
              <Field v-slot="f" label="Phone" :error="errors.businessPhone">
                <Input :id="f.id" v-model="form.businessPhone" type="tel" :aria-invalid="f.invalid" />
              </Field>
            </div>
            <Field v-slot="f" label="Address" hint="One line per address line." :error="errors.businessAddress">
              <Textarea :id="f.id" v-model="form.businessAddress" :rows="3" :aria-describedby="f.describedby" />
            </Field>
          </template>

          <template v-else-if="section.key === 'bank'">
            <Field v-slot="f" label="Bank name" :error="errors.bankName">
              <Input :id="f.id" v-model="form.bankName" placeholder="e.g. Maybank" :aria-invalid="f.invalid" />
            </Field>
            <div class="grid gap-4 sm:grid-cols-2">
              <Field v-slot="f" label="Account name" :error="errors.bankAccountName">
                <Input :id="f.id" v-model="form.bankAccountName" :aria-invalid="f.invalid" />
              </Field>
              <Field v-slot="f" label="Account number" :error="errors.bankAccountNumber">
                <Input :id="f.id" v-model="form.bankAccountNumber" inputmode="numeric" :aria-invalid="f.invalid" />
              </Field>
            </div>
            <div class="grid gap-2 border-t pt-4">
              <p class="text-sm font-medium">
                DuitNow QR <span class="font-normal text-muted-foreground">(optional)</span>
              </p>
              <p class="text-[13px] text-muted-foreground">
                Save the DuitNow QR from your banking app and upload it here. It's printed on invoices and shown on the client link, so clients can scan and pay.
              </p>
              <div class="mt-1 flex flex-wrap items-center gap-4">
                <img v-if="settings.hasDuitNowQr" :src="`/api/settings/duitnow-qr?v=${qrVersion}`" alt="Your DuitNow QR" class="size-24 rounded-md border bg-white object-contain p-1">
                <div class="flex flex-wrap gap-2">
                  <input ref="qrInput" type="file" accept="image/png,image/jpeg" class="sr-only" tabindex="-1" aria-hidden="true" @change="uploadQR">
                  <Button type="button" variant="outline" :disabled="busy === 'qr'" @click="qrInput?.click()">
                    <ImageUp />{{ settings.hasDuitNowQr ? 'Replace' : 'Upload QR' }}
                  </Button>
                  <Button v-if="settings.hasDuitNowQr" type="button" variant="ghost" :disabled="busy === 'qr'" @click="removeQR">
                    <Trash2 />Remove
                  </Button>
                </div>
              </div>
              <p v-if="errors.image" class="text-[13px] text-overdue" role="alert">
                {{ errors.image }}
              </p>
            </div>
          </template>

          <template v-else-if="section.key === 'invoicing'">
            <div class="grid gap-4 sm:grid-cols-2">
              <Field v-slot="f" label="Number prefix" :hint="`Next invoice: ${nextNumberPreview}`" :error="errors.invoicePrefix">
                <Input :id="f.id" v-model="form.invoicePrefix" :aria-invalid="f.invalid" :aria-describedby="f.describedby" />
              </Field>
              <Field v-slot="f" label="Next number" :error="errors.nextInvoiceNumber">
                <Input :id="f.id" v-model.number="form.nextInvoiceNumber" type="number" min="1" step="1" :aria-invalid="f.invalid" />
              </Field>
              <Field v-slot="f" label="Payment terms (days)" hint="Default due date = issue date + this." :error="errors.paymentTermsDays">
                <Input :id="f.id" v-model.number="form.paymentTermsDays" type="number" min="0" max="365" :aria-invalid="f.invalid" :aria-describedby="f.describedby" />
              </Field>
              <Field v-slot="f" label="Default hourly rate" hint="Used for new hourly projects." :error="errors.defaultHourlyRate">
                <MoneyInput :id="f.id" v-model="form.defaultHourlyRate" per-hour :aria-invalid="f.invalid" :aria-describedby="f.describedby" />
              </Field>
            </div>
            <Field v-slot="f" label="Default invoice notes" hint="Printed at the bottom of every invoice, e.g. payment instructions." :error="errors.invoiceNotes">
              <Textarea :id="f.id" v-model="form.invoiceNotes" :rows="3" :aria-describedby="f.describedby" />
            </Field>
            <label class="flex cursor-pointer items-start gap-3 rounded-lg border p-3 has-checked:border-foreground has-focus-visible:ring-3 has-focus-visible:ring-ring/25">
              <input v-model="form.remindersEnabled" type="checkbox" class="mt-0.5 size-4 shrink-0 accent-current">
              <span>
                <span class="block text-sm font-medium">Email payment reminders</span>
                <span class="mt-0.5 block text-[13px] text-muted-foreground">
                  For sent invoices: 3 days before the due date, then 1, 7 and 14 days after it. Stops once the invoice is marked paid. Sent between 9am and 8pm.
                </span>
                <span v-if="settings.emailMode === 'log'" class="mt-1.5 block text-[13px] text-muted-foreground">
                  Email isn't set up on this server yet, so reminders are written to the server log instead of being delivered.
                </span>
              </span>
            </label>
          </template>

          <div class="flex items-center justify-end gap-3">
            <span v-if="dirty" class="text-sm text-muted-foreground" aria-live="polite">Unsaved changes</span>
            <Button v-if="dirty" type="button" variant="ghost" @click="refresh">
              Discard
            </Button>
            <Button type="submit" :disabled="!dirty || busy === 'settings'">
              Save
            </Button>
          </div>
        </form>

        <!-- Export -->
        <ul v-else-if="section.key === 'export'" class="card divide-y">
          <li v-for="e in EXPORTS" :key="e" class="flex items-center justify-between gap-3 px-4 py-3">
            <span class="text-sm font-medium capitalize">{{ e }}</span>
            <Button variant="outline" size="sm" as-child>
              <a :href="`/api/export/${e}.csv`" :download="`${e}.csv`"><Download />{{ e }}.csv</a>
            </Button>
          </li>
        </ul>

        <!-- Appearance -->
        <template v-else-if="section.key === 'appearance'">
          <div class="card p-4 sm:p-5">
            <div role="radiogroup" aria-label="Theme" class="grid grid-cols-3 gap-2">
              <label
                v-for="m in MODES"
                :key="m.value"
                class="flex cursor-pointer flex-col items-center gap-2 rounded-lg border px-3 py-4 text-sm font-medium transition-colors has-checked:border-foreground has-checked:bg-accent has-focus-visible:ring-3 has-focus-visible:ring-ring/25"
              >
                <input v-model="mode" type="radio" name="theme" :value="m.value" class="sr-only">
                <component :is="m.icon" class="size-5" aria-hidden="true" />{{ m.label }}
              </label>
            </div>
          </div>
          <div class="card flex flex-wrap items-center justify-between gap-3 p-4 sm:p-5">
            <div>
              <p class="text-sm font-medium">
                Getting started checklist
              </p>
              <p class="text-[13px] text-muted-foreground">
                Bring the setup steps back to the top of Today.
              </p>
            </div>
            <Button variant="outline" size="sm" :disabled="busy === 'onb'" @click="showOnboarding">
              Show on Today
            </Button>
          </div>
        </template>
      </div>
    </div>
  </div>
</template>
