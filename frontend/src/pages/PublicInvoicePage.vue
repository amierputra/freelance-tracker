<script setup lang="ts">
import type { PublicInvoice } from '@/types/api'
import { CircleCheck, Copy, Download, FileX } from 'lucide-vue-next'
import { computed, onMounted, onUnmounted } from 'vue'
import { useRoute } from 'vue-router'
import { toast } from 'vue-sonner'
import StatusPill from '@/components/StatusPill.vue'
import { Button } from '@/components/ui/button'
import { Skeleton } from '@/components/ui/skeleton'
import { useApi } from '@/composables/useApi'
import { formatDate, invoiceTone, money } from '@/lib/format'

// What the client sees from the invoice link. No login; the token in the URL is the key.
const route = useRoute()
const base = computed(() => `/public/invoices/${route.params.token}`)
const { data: inv, error } = useApi<PublicInvoice>(base)
const from = computed(() => inv.value?.billFrom)
const bank = computed(() => [
  { label: 'Bank', value: from.value?.bankName },
  { label: 'Account name', value: from.value?.bankAccountName },
  { label: 'Account number', value: from.value?.bankAccountNumber, copy: true },
].filter(r => r.value))

// Keep the link out of search engines.
let robots: HTMLMetaElement | undefined
onMounted(() => {
  robots = Object.assign(document.createElement('meta'), { name: 'robots', content: 'noindex' })
  document.head.append(robots)
})
onUnmounted(() => robots?.remove())

async function copy(text: string) {
  try {
    await navigator.clipboard.writeText(text)
    toast.success('Copied')
  }
  catch {
    toast.error('Couldn\'t copy. Select the number to copy it instead.')
  }
}
</script>

<template>
  <main class="mx-auto min-h-dvh w-full max-w-2xl px-4 py-8 sm:py-14">
    <div v-if="error" class="card grid place-items-center gap-3 px-6 py-16 text-center">
      <FileX class="size-8 text-muted-foreground" aria-hidden="true" />
      <h1 class="text-lg font-semibold">
        {{ error.status === 404 ? 'This invoice link doesn\'t work' : 'Couldn\'t load this invoice' }}
      </h1>
      <p class="max-w-sm text-sm text-muted-foreground">
        {{ error.status === 404 ? 'It may have been replaced with a new link. Ask the sender for the latest one.' : 'Check your connection and reload the page.' }}
      </p>
    </div>

    <div v-else-if="!inv" class="grid gap-4" aria-busy="true">
      <Skeleton class="h-36 w-full rounded-xl" />
      <Skeleton class="h-64 w-full rounded-xl" />
    </div>

    <article v-else class="grid gap-4">
      <header class="card p-5 sm:p-6">
        <div class="flex items-start justify-between gap-3">
          <div class="min-w-0">
            <p class="text-sm text-muted-foreground">
              Invoice from
            </p>
            <h1 class="truncate text-lg font-semibold tracking-[-0.01em]">
              {{ from?.name }}
            </h1>
          </div>
          <StatusPill v-bind="invoiceTone(inv)" />
        </div>

        <div class="mt-6 flex flex-wrap items-end justify-between gap-4">
          <div>
            <p class="eyebrow">
              {{ inv.status === 'paid' ? 'Total paid' : 'Amount due' }}
            </p>
            <p class="amount-lg text-3xl sm:text-4xl">
              {{ money(inv.total) }}
            </p>
            <p v-if="inv.status !== 'paid' && inv.dueDate" class="mt-1 text-sm" :class="inv.overdue ? 'font-medium text-overdue' : 'text-muted-foreground'">
              {{ inv.overdue ? 'Was due' : 'Due' }} {{ formatDate(inv.dueDate, { year: true }) }}
            </p>
          </div>
          <Button variant="outline" as-child>
            <a :href="`/api${base}/pdf?download=1`" :download="`${inv.invoiceNumber}.pdf`"><Download />Download PDF</a>
          </Button>
        </div>

        <p v-if="inv.status === 'paid'" class="mt-5 flex items-center gap-2 rounded-lg bg-paid/10 px-3 py-2.5 text-sm font-medium text-paid">
          <CircleCheck class="size-4" aria-hidden="true" />Paid. Thank you!
        </p>
      </header>

      <section v-if="inv.status !== 'paid' && (inv.hasDuitNowQr || bank.length)" class="card p-5 sm:p-6" aria-labelledby="pay-h">
        <h2 id="pay-h" class="font-semibold">
          How to pay
        </h2>
        <div class="mt-4 grid gap-6 sm:grid-cols-[auto_1fr] sm:items-start">
          <figure v-if="inv.hasDuitNowQr" class="justify-self-center sm:justify-self-start">
            <img :src="`/api${base}/duitnow-qr`" alt="DuitNow QR code" class="size-48 rounded-lg border bg-white object-contain p-2">
            <figcaption class="mt-2 text-center text-[13px] text-muted-foreground">
              Scan with any banking or e-wallet app
            </figcaption>
          </figure>
          <dl v-if="bank.length" class="grid content-start gap-3 text-sm">
            <div v-for="b in bank" :key="b.label">
              <dt class="text-muted-foreground">
                {{ b.label }}
              </dt>
              <dd class="flex items-center gap-1 font-medium">
                <span class="select-all tabular-nums">{{ b.value }}</span>
                <Button v-if="b.copy" variant="ghost" size="icon" :aria-label="`Copy ${b.label.toLowerCase()}`" class="size-8" @click="copy(b.value!)">
                  <Copy class="size-3.5" />
                </Button>
              </dd>
            </div>
            <p class="text-[13px] text-muted-foreground">
              Please use <span class="font-mono font-medium text-foreground">{{ inv.invoiceNumber }}</span> as the payment reference.
            </p>
          </dl>
        </div>
      </section>

      <section class="card overflow-hidden" aria-labelledby="items-h">
        <div class="flex flex-wrap items-baseline justify-between gap-2 border-b px-5 py-4 sm:px-6">
          <h2 id="items-h" class="font-semibold">
            <span class="font-mono">{{ inv.invoiceNumber }}</span>
          </h2>
          <p class="text-[13px] text-muted-foreground">
            Issued {{ formatDate(inv.issueDate, { year: true }) }}
          </p>
        </div>
        <div class="grid gap-4 px-5 py-4 text-sm sm:grid-cols-2 sm:px-6">
          <div class="min-w-0">
            <p class="eyebrow">
              Billed to
            </p>
            <p class="font-medium">
              {{ inv.billTo.name }}
            </p>
            <p v-if="inv.billTo.company" class="text-muted-foreground">
              {{ inv.billTo.company }}
            </p>
          </div>
          <div class="min-w-0">
            <p class="eyebrow">
              From
            </p>
            <p class="font-medium">
              {{ from?.name }}
            </p>
            <p v-for="l in [from?.email, from?.phone].filter(Boolean)" :key="l" class="truncate text-muted-foreground">
              {{ l }}
            </p>
            <p v-if="from?.address" class="whitespace-pre-line text-muted-foreground">
              {{ from.address }}
            </p>
          </div>
        </div>
        <ul class="divide-y border-t">
          <li v-for="(l, i) in inv.lineItems" :key="i" class="flex justify-between gap-4 px-5 py-3 text-sm sm:px-6">
            <span class="min-w-0">{{ l.description }}</span>
            <span class="shrink-0 tabular-nums">{{ money(l.amount) }}</span>
          </li>
        </ul>
        <div class="flex justify-between gap-4 border-t bg-muted/40 px-5 py-3.5 font-semibold sm:px-6">
          <span>Total</span>
          <span class="tabular-nums">{{ money(inv.total) }}</span>
        </div>
        <p v-if="inv.notes" class="border-t px-5 py-4 text-sm whitespace-pre-line text-muted-foreground sm:px-6">
          {{ inv.notes }}
        </p>
      </section>
    </article>
  </main>
</template>
