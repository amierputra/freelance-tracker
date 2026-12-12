<script setup lang="ts">
import type { PublicInvoice } from '@/types/api'
import { CircleCheck, Copy, Download, FileX, QrCode } from 'lucide-vue-next'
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
    toast.success('Copied to clipboard')
  }
  catch {
    toast.error('Couldn\'t copy. Select the number to copy it instead.')
  }
}
</script>

<template>
  <main class="mx-auto min-h-dvh w-full max-w-2xl px-4 py-8 sm:py-14">
    <div v-if="error" class="card grid place-items-center gap-3 px-6 py-16 text-center">
      <span class="grid size-12 place-items-center rounded-2xl bg-primary-soft text-primary">
        <FileX class="size-6" aria-hidden="true" />
      </span>
      <h1 class="font-display text-xl font-bold">
        {{ error.status === 404 ? 'This invoice link doesn\'t work' : 'Couldn\'t load this invoice' }}
      </h1>
      <p class="max-w-sm text-sm text-muted-foreground">
        {{ error.status === 404 ? 'It may have been replaced with a new link. Ask the sender for the latest one.' : 'Check your connection and reload the page.' }}
      </p>
    </div>

    <div v-else-if="!inv" class="grid gap-4" aria-busy="true">
      <Skeleton class="h-44 w-full rounded-[22px]" />
      <Skeleton class="h-64 w-full rounded-[20px]" />
    </div>

    <article v-else class="grid gap-5">
      <!-- Velvet Royal Iris Wallet Header -->
      <header class="wallet-card p-6 sm:p-7">
        <div class="relative z-[1] flex items-start justify-between gap-3">
          <div class="min-w-0">
            <p class="text-[11px] font-semibold uppercase tracking-[0.08em] text-white/70">
              Invoice from
            </p>
            <h1 class="mt-0.5 truncate font-display text-xl font-bold tracking-[-0.02em] text-white">
              {{ from?.name }}
            </h1>
          </div>
          <StatusPill v-bind="invoiceTone(inv)" />
        </div>

        <div class="relative z-[1] mt-7 flex flex-wrap items-end justify-between gap-4">
          <div>
            <p class="text-xs text-white/70">
              {{ inv.status === 'paid' ? 'Total paid' : 'Amount due' }}
            </p>
            <p class="mt-1 font-display text-4xl leading-none font-bold tracking-[-0.03em] tabular-nums sm:text-[42px]">
              {{ money(inv.total) }}
            </p>
            <p v-if="inv.status !== 'paid' && inv.dueDate" class="mt-2 text-xs font-medium" :style="{ color: inv.overdue ? 'var(--wallet-alert)' : 'rgb(255 255 255 / 0.78)' }">
              {{ inv.overdue ? 'Was due' : 'Due' }} {{ formatDate(inv.dueDate, { year: true }) }}
            </p>
          </div>
          <a
            :href="`/api${base}/pdf?download=1`"
            :download="`${inv.invoiceNumber}.pdf`"
            class="inline-flex h-10 items-center gap-2 rounded-full bg-white px-4.5 text-sm font-semibold text-[#191528] shadow-sm transition-transform hover:bg-white/95 active:scale-[0.98]"
          >
            <Download class="size-4" aria-hidden="true" />Download PDF
          </a>
        </div>

        <p v-if="inv.status === 'paid'" class="relative z-[1] mt-5 flex items-center gap-2 rounded-2xl bg-white/12 px-4 py-2.5 text-sm font-semibold" :style="{ color: 'var(--wallet-accent)' }">
          <CircleCheck class="size-4" aria-hidden="true" />Paid. Thank you!
        </p>
      </header>

      <!-- DuitNow QR & Bank Details -->
      <section v-if="inv.status !== 'paid' && (inv.hasDuitNowQr || bank.length)" class="card p-6" aria-labelledby="pay-h">
        <div class="flex items-center gap-2.5">
          <span class="grid size-8 place-items-center rounded-xl bg-primary-soft text-primary">
            <QrCode class="size-4" aria-hidden="true" />
          </span>
          <h2 id="pay-h" class="font-display text-lg font-bold tracking-[-0.02em]">
            How to pay
          </h2>
        </div>
        <div class="mt-5 grid gap-6 sm:grid-cols-[auto_1fr] sm:items-start">
          <figure v-if="inv.hasDuitNowQr" class="justify-self-center sm:justify-self-start">
            <img :src="`/api${base}/duitnow-qr`" alt="DuitNow QR code" class="size-48 rounded-2xl border bg-white object-contain p-2.5 shadow-xs">
            <figcaption class="mt-2 text-center text-xs text-muted-foreground">
              Scan with any banking or e-wallet app
            </figcaption>
          </figure>
          <dl v-if="bank.length" class="grid content-start gap-3.5 text-sm">
            <div v-for="b in bank" :key="b.label">
              <dt class="eyebrow">
                {{ b.label }}
              </dt>
              <dd class="mt-0.5 flex items-center gap-2 font-semibold">
                <span class="select-all font-mono tabular-nums">{{ b.value }}</span>
                <Button v-if="b.copy" variant="secondary" size="xs" :aria-label="`Copy ${b.label.toLowerCase()}`" @click="copy(b.value!)">
                  <Copy class="size-3" />Copy
                </Button>
              </dd>
            </div>
            <p class="rounded-2xl bg-muted/60 px-3.5 py-2.5 text-xs text-muted-foreground">
              Please use <span class="font-mono font-semibold text-foreground">{{ inv.invoiceNumber }}</span> as the payment reference.
            </p>
          </dl>
        </div>
      </section>

      <!-- Line Items Receipt -->
      <section class="card overflow-hidden" aria-labelledby="items-h">
        <div class="flex flex-wrap items-baseline justify-between gap-2 border-b px-6 py-4">
          <h2 id="items-h" class="font-mono text-base font-semibold text-primary">
            {{ inv.invoiceNumber }}
          </h2>
          <p class="text-xs text-muted-foreground">
            Issued {{ formatDate(inv.issueDate, { year: true }) }}
          </p>
        </div>
        <div class="grid gap-4 px-6 py-5 text-sm sm:grid-cols-2">
          <div class="min-w-0">
            <p class="eyebrow">
              Billed to
            </p>
            <p class="mt-1 font-semibold">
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
            <p class="mt-1 font-semibold">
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
          <li v-for="(l, i) in inv.lineItems" :key="i" class="flex justify-between gap-4 px-6 py-3.5 text-sm">
            <span class="min-w-0">{{ l.description }}</span>
            <span class="money shrink-0 font-medium">{{ money(l.amount) }}</span>
          </li>
        </ul>
        <div class="flex justify-between gap-4 border-t bg-muted/50 px-6 py-4 font-display text-base font-bold">
          <span>Total</span>
          <span class="money">{{ money(inv.total) }}</span>
        </div>
        <p v-if="inv.notes" class="border-t px-6 py-4 text-sm whitespace-pre-line text-muted-foreground">
          {{ inv.notes }}
        </p>
      </section>
    </article>
  </main>
</template>
