<script setup lang="ts">
import type { Invoice, InvoiceStatus } from '@/types/api'
import { Check, Download, Ellipsis, ExternalLink, FileText, Link2, Mail, Plus, RotateCcw, Send, Share2, Trash2 } from 'lucide-vue-next'
import { computed, reactive, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { toast } from 'vue-sonner'
import Field from '@/components/Field.vue'
import MoneyInput from '@/components/MoneyInput.vue'
import PageHeader from '@/components/PageHeader.vue'
import PageState from '@/components/PageState.vue'
import SendInvoiceForm from '@/components/SendInvoiceForm.vue'
import StatusPill from '@/components/StatusPill.vue'
import { Button } from '@/components/ui/button'
import { DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuSeparator, DropdownMenuTrigger } from '@/components/ui/dropdown-menu'
import { Input } from '@/components/ui/input'
import { Textarea } from '@/components/ui/textarea'
import { isDesktop } from '@/composables/ui'
import { useAction } from '@/composables/useAction'
import { useApi } from '@/composables/useApi'
import { useConfirm } from '@/composables/useConfirm'
import { api, errorMessage } from '@/lib/api'
import { formatDate, invoiceTone, money } from '@/lib/format'

const route = useRoute()
const router = useRouter()
const confirm = useConfirm()
const id = computed(() => Number(route.params.id))
const { data: invoice, error, refresh } = useApi<Invoice>(() => `/invoices/${id.value}`)
const { busy, errors, run } = useAction()
const version = ref(0) // bumps the iframe src so the preview re-renders after edits

const STEPS: { status: InvoiceStatus, label: string }[] = [
  { status: 'draft', label: 'Draft' },
  { status: 'sent', label: 'Sent' },
  { status: 'paid', label: 'Paid' },
]
const stepIndex = computed(() => STEPS.findIndex(s => s.status === invoice.value?.status))

const form = reactive({ issueDate: '', dueDate: '', notes: '', lineItems: [] as { description: string, amount: number }[] })
watch(invoice, (inv) => {
  if (!inv)
    return
  Object.assign(form, { issueDate: inv.issueDate, dueDate: inv.dueDate ?? '', notes: inv.notes, lineItems: inv.lineItems.map(l => ({ ...l })) })
}, { immediate: true })
const formTotal = computed(() => form.lineItems.reduce((s, l) => s + (Number(l.amount) || 0), 0))
const dirty = computed(() => {
  const inv = invoice.value
  return !!inv && JSON.stringify({ i: form.issueDate, d: form.dueDate || null, n: form.notes, l: form.lineItems }) !== JSON.stringify({ i: inv.issueDate, d: inv.dueDate, n: inv.notes, l: inv.lineItems.map(l => ({ description: l.description, amount: l.amount })) })
})

async function save() {
  const inv = await run('save', () => api<Invoice>(`/invoices/${id.value}`, {
    method: 'PATCH',
    body: { issueDate: form.issueDate, dueDate: form.dueDate || null, notes: form.notes, lineItems: form.lineItems },
  }), { success: 'Invoice saved' })
  if (!inv)
    return false
  invoice.value = inv
  version.value++
  return true
}

async function setStatus(status: InvoiceStatus) {
  if (dirty.value && invoice.value?.status === 'draft' && !(await save()))
    return
  const inv = await run(status, () => api<Invoice>(`/invoices/${id.value}`, { method: 'PATCH', body: { status } }), {
    success: status === 'paid' ? 'Marked paid' : status === 'sent' ? 'Marked sent' : 'Moved back to draft',
  })
  if (inv) {
    invoice.value = inv
    version.value++
  }
}

async function remove() {
  const ok = await confirm({
    title: `Delete ${invoice.value?.invoiceNumber}?`,
    description: 'The linked payment is kept. The invoice number is not reused.',
    confirmLabel: 'Delete invoice',
  })
  if (ok && await run('delete', () => api(`/invoices/${id.value}`, { method: 'DELETE' }).then(() => true), { success: 'Invoice deleted' }))
    router.push('/invoices')
}

const publicUrl = computed(() => invoice.value ? `${window.location.origin}/i/${invoice.value.publicToken}` : '')

async function copyLink() {
  try {
    await navigator.clipboard.writeText(publicUrl.value)
    toast.success('Link copied', { description: 'Anyone with the link can view this invoice.' })
  }
  catch {
    toast.error('Couldn\'t copy. Long-press the link to copy it instead.', { description: publicUrl.value })
  }
}

const canShare = typeof navigator !== 'undefined' && 'share' in navigator
async function share() {
  const inv = invoice.value!
  try {
    await navigator.share({ title: inv.invoiceNumber, text: `Invoice ${inv.invoiceNumber} for ${money(inv.total)}`, url: publicUrl.value })
  }
  catch (e) {
    if ((e as Error).name !== 'AbortError')
      toast.error(errorMessage(e))
  }
}

async function resetLink() {
  const ok = await confirm({
    title: 'Reset the client link?',
    description: 'The current link stops working. Anyone you sent it to will need the new one.',
    confirmLabel: 'Reset link',
  })
  if (!ok)
    return
  const inv = await run('reset', () => api<Invoice>(`/invoices/${id.value}/public-link/reset`, { method: 'POST' }), { success: 'New link created' })
  if (inv)
    invoice.value = inv
}

const sending = ref(false)
async function openSend() {
  if (dirty.value && invoice.value?.status === 'draft' && !(await save()))
    return
  sending.value = true
}
function onSent(inv: Invoice) {
  invoice.value = inv
  version.value++
}

function emailLabel(e: Invoice['emails'][number]) {
  if (e.kind === 'invoice')
    return 'Invoice emailed'
  if (e.stage === 'before-3')
    return 'Reminder: due in 3 days'
  return `Reminder: ${e.stage?.replace('after-', '')} ${e.stage === 'after-1' ? 'day' : 'days'} overdue`
}
const sentAt = (iso: string) => new Date(iso).toLocaleString('en-MY', { day: 'numeric', month: 'short', hour: 'numeric', minute: '2-digit' })
</script>

<template>
  <PageState :ready="!!invoice" :error="error" @retry="refresh">
    <div v-if="invoice">
      <PageHeader :title="invoice.invoiceNumber" mono :back="{ to: '/invoices', label: 'Invoices' }">
        <template #description>
          <RouterLink :to="`/clients/${invoice.clientId}`" class="font-medium text-foreground hover:text-primary hover:underline">
            {{ invoice.clientName }}
          </RouterLink>
          ·
          <RouterLink :to="`/projects/${invoice.projectId}`" class="hover:text-foreground hover:underline">
            {{ invoice.projectTitle }}
          </RouterLink>
        </template>
        <template #actions>
          <Button variant="outline" as-child>
            <a :href="`/api/invoices/${invoice.id}/pdf?download=1`" :download="`${invoice.invoiceNumber}.pdf`"><Download />Download</a>
          </Button>
          <Button v-if="canShare" variant="outline" @click="share">
            <Share2 />Share link
          </Button>
          <Button v-else variant="outline" @click="copyLink">
            <Link2 />Copy link
          </Button>
          <DropdownMenu>
            <DropdownMenuTrigger as-child>
              <Button variant="outline" size="icon" aria-label="More actions">
                <Ellipsis />
              </Button>
            </DropdownMenuTrigger>
            <DropdownMenuContent align="end">
              <DropdownMenuItem v-if="invoice.status !== 'draft'" @select="setStatus('draft')">
                Move back to draft
              </DropdownMenuItem>
              <DropdownMenuItem v-if="canShare" @select="copyLink">
                <Link2 />Copy client link
              </DropdownMenuItem>
              <DropdownMenuItem @select="resetLink">
                <RotateCcw />Reset client link
              </DropdownMenuItem>
              <DropdownMenuSeparator />
              <DropdownMenuItem variant="destructive" @select="remove">
                <Trash2 />Delete invoice
              </DropdownMenuItem>
            </DropdownMenuContent>
          </DropdownMenu>
        </template>
      </PageHeader>

      <div class="grid gap-6 lg:grid-cols-[minmax(0,2fr)_minmax(21rem,1fr)]">
        <!-- PDF preview -->
        <a
          v-if="!isDesktop"
          :href="`/api/invoices/${invoice.id}/pdf`"
          target="_blank"
          rel="noopener"
          class="card order-2 flex items-center gap-3.5 p-4 active:bg-hover"
        >
          <span class="grid size-11 shrink-0 place-items-center rounded-2xl bg-primary-soft text-primary"><FileText class="size-5" aria-hidden="true" /></span>
          <span class="min-w-0 flex-1">
            <span class="block font-semibold">View PDF</span>
            <span class="block text-xs text-muted-foreground">Opens {{ invoice.invoiceNumber }}.pdf</span>
          </span>
          <ExternalLink class="size-4 text-muted-foreground" aria-hidden="true" />
        </a>
        <div v-else class="card order-2 overflow-hidden bg-muted lg:order-1">
          <iframe
            :key="version"
            :src="`/api/invoices/${invoice.id}/pdf#view=FitH`"
            :title="`PDF preview of ${invoice.invoiceNumber}`"
            class="block h-[70dvh] w-full lg:h-[calc(100dvh-12rem)]"
          />
        </div>

        <!-- Side panel -->
        <aside class="order-1 grid content-start gap-4 lg:order-2">
          <!-- Status & Actions Card -->
          <section class="card overflow-hidden" aria-label="Status">
            <div class="wallet-card rounded-none p-5 shadow-none">
              <div class="relative z-[1] flex items-start justify-between gap-3">
                <div>
                  <p class="text-[11px] font-semibold uppercase tracking-[0.08em] text-white/70">
                    Invoice total
                  </p>
                  <p class="mt-1 font-display text-3xl font-bold tracking-[-0.03em] tabular-nums">
                    {{ money(invoice.total) }}
                  </p>
                </div>
                <StatusPill v-bind="invoiceTone(invoice)" />
              </div>
              <p v-if="invoice.overdue" class="relative z-[1] mt-2 text-xs font-semibold" :style="{ color: 'var(--wallet-alert)' }">
                Payment was due {{ formatDate(invoice.dueDate) }}.
              </p>
            </div>

            <div class="p-5">
              <ol class="flex items-center" aria-label="Invoice progress">
                <li v-for="(s, i) in STEPS" :key="s.status" class="flex flex-1 items-center last:flex-none" :aria-current="i === stepIndex ? 'step' : undefined">
                  <span class="flex items-center gap-1.5 text-xs" :class="i <= stepIndex ? 'font-semibold' : 'text-muted-foreground'">
                    <span
                      class="grid size-5.5 place-items-center rounded-full border text-[11px]"
                      :class="i < stepIndex || (i === stepIndex && s.status === 'paid') ? 'border-transparent bg-primary text-primary-foreground' : i === stepIndex ? 'border-primary bg-primary-soft text-primary' : ''"
                    >
                      <Check v-if="i < stepIndex || (i === stepIndex && s.status === 'paid')" class="size-3" aria-hidden="true" />
                      <template v-else>{{ i + 1 }}</template>
                    </span>
                    {{ s.label }}
                  </span>
                  <span v-if="i < STEPS.length - 1" class="mx-2 h-0.5 flex-1 rounded-full" :class="i < stepIndex ? 'bg-primary' : 'bg-border'" aria-hidden="true" />
                </li>
              </ol>

              <div v-if="invoice.status !== 'paid'" class="mt-5 grid gap-2">
                <Button v-if="invoice.status === 'draft'" :disabled="!!busy" @click="openSend">
                  <Send />Send to client
                </Button>
                <Button :variant="invoice.status === 'draft' ? 'outline' : 'default'" :disabled="!!busy" @click="setStatus('paid')">
                  Mark paid
                </Button>
                <Button v-if="invoice.status === 'draft'" variant="ghost" size="sm" :disabled="!!busy" @click="setStatus('sent')">
                  Mark sent without emailing
                </Button>
                <Button v-else variant="ghost" size="sm" :disabled="!!busy" @click="openSend">
                  <Mail />Email again
                </Button>
              </div>
            </div>
          </section>

          <section v-if="invoice.emails.length" class="card p-5" aria-labelledby="emails-h">
            <h2 id="emails-h" class="font-display text-base font-bold tracking-[-0.02em]">
              Emails
            </h2>
            <ul class="mt-3 grid gap-3 text-sm">
              <li v-for="(e, i) in invoice.emails" :key="i" class="flex gap-3">
                <span class="grid size-7 shrink-0 place-items-center rounded-xl bg-primary-soft text-primary">
                  <Mail class="size-3.5" aria-hidden="true" />
                </span>
                <span class="min-w-0">
                  <span class="block font-medium">{{ emailLabel(e) }}</span>
                  <span class="block truncate text-xs text-muted-foreground">{{ e.toEmail }} · {{ sentAt(e.sentAt) }}</span>
                </span>
              </li>
            </ul>
          </section>

          <!-- Editable while draft -->
          <form v-if="invoice.status === 'draft'" class="card grid gap-4 p-5" novalidate @submit.prevent="save">
            <h2 class="font-display text-base font-bold tracking-[-0.02em]">
              Details
            </h2>
            <div class="grid grid-cols-2 gap-3">
              <Field v-slot="f" label="Issued" :error="errors.issueDate">
                <Input :id="f.id" v-model="form.issueDate" type="date" :aria-invalid="f.invalid" />
              </Field>
              <Field v-slot="f" label="Due" :error="errors.dueDate">
                <Input :id="f.id" v-model="form.dueDate" type="date" :aria-invalid="f.invalid" />
              </Field>
            </div>
            <fieldset class="grid gap-2.5">
              <legend class="mb-1 text-sm font-medium">
                Line items
              </legend>
              <div v-for="(l, i) in form.lineItems" :key="i" class="grid gap-2 rounded-2xl border bg-muted/30 p-3">
                <Input v-model="l.description" :aria-label="`Line ${i + 1} description`" placeholder="Description" :aria-invalid="!!errors[`lineItems.${i}.description`]" />
                <div class="flex gap-2">
                  <div class="flex-1">
                    <MoneyInput v-model="l.amount" allow-negative :aria-label="`Line ${i + 1} amount`" :aria-invalid="!!errors[`lineItems.${i}.amount`]" />
                  </div>
                  <Button type="button" variant="ghost" size="icon" :disabled="form.lineItems.length === 1" :aria-label="`Remove line ${i + 1}`" @click="form.lineItems.splice(i, 1)">
                    <Trash2 />
                  </Button>
                </div>
                <p v-if="errors[`lineItems.${i}.description`] || errors[`lineItems.${i}.amount`]" class="text-xs font-medium text-overdue">
                  {{ errors[`lineItems.${i}.description`] || errors[`lineItems.${i}.amount`] }}
                </p>
              </div>
              <div class="flex items-center justify-between pt-1">
                <Button type="button" variant="outline" size="xs" @click="form.lineItems.push({ description: '', amount: 0 })">
                  <Plus />Add line
                </Button>
                <span class="text-sm">Total <span class="money font-semibold">{{ money(formTotal) }}</span></span>
              </div>
              <p v-if="errors.lineItems" class="text-xs font-medium text-overdue">
                {{ errors.lineItems }}
              </p>
            </fieldset>
            <Field v-slot="f" label="Notes" :error="errors.notes">
              <Textarea :id="f.id" v-model="form.notes" :rows="3" />
            </Field>
            <Button type="submit" :variant="dirty ? 'default' : 'outline'" :disabled="!dirty || busy === 'save'">
              {{ dirty ? 'Save changes' : 'Saved' }}
            </Button>
          </form>

          <section v-else class="card grid gap-3.5 p-5 text-sm" aria-label="Details">
            <div class="grid grid-cols-2 gap-3">
              <div>
                <p class="eyebrow">
                  Issued
                </p>
                <p class="mt-0.5 font-medium">
                  {{ formatDate(invoice.issueDate) }}
                </p>
              </div>
              <div>
                <p class="eyebrow">
                  Due
                </p>
                <p class="mt-0.5 font-medium" :class="invoice.overdue && 'text-overdue'">
                  {{ formatDate(invoice.dueDate) }}
                </p>
              </div>
            </div>
            <ul class="divide-y border-y">
              <li v-for="(l, i) in invoice.lineItems" :key="i" class="flex justify-between gap-3 py-2.5">
                <span class="min-w-0">{{ l.description }}</span>
                <span class="money font-medium">{{ money(l.amount) }}</span>
              </li>
            </ul>
            <p v-if="invoice.notes" class="whitespace-pre-line text-muted-foreground">
              {{ invoice.notes }}
            </p>
            <p class="text-xs text-muted-foreground">
              Sent invoices are locked. Move it back to draft from the menu to edit.
            </p>
          </section>
        </aside>
      </div>
      <SendInvoiceForm v-model:open="sending" :invoice="invoice" @sent="onSent" />
    </div>
  </PageState>
</template>
