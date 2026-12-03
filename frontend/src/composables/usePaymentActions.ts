import type { Invoice, PaymentStatus } from '@/types/api'
import { useRouter } from 'vue-router'
import { toast } from 'vue-sonner'
import { api, errorMessage } from '@/lib/api'
import { money } from '@/lib/format'
import { useAction } from './useAction'

interface PaymentLike { id: number, label: string, amount: number, status: PaymentStatus, projectId: number, invoiceId?: number | null }

/** One-step payment actions used on Today, Payments, Project and Client pages. */
export function usePaymentActions(onChange: () => unknown) {
  const router = useRouter()
  const { busy, run } = useAction()

  async function markPaid(p: PaymentLike) {
    const previous = p.status
    // PATCH returns the payment; undefined means it failed (already toasted).
    const ok = await run(`paid${p.id}`, () => api<object>(`/payments/${p.id}`, { method: 'PATCH', body: { status: 'paid' } }))
    if (!ok)
      return
    await onChange()
    toast.success(`${p.label} marked paid`, {
      description: money(p.amount),
      action: {
        label: 'Undo',
        onClick: async () => {
          try {
            await api(`/payments/${p.id}`, { method: 'PATCH', body: { status: previous } })
            await onChange()
          }
          catch (e) {
            toast.error(errorMessage(e))
          }
        },
      },
    })
  }

  async function invoice(p: PaymentLike) {
    if (p.invoiceId)
      return router.push(`/invoices/${p.invoiceId}`)
    const inv = await run(`inv${p.id}`, () => api<Invoice>('/invoices', { method: 'POST', body: { projectId: p.projectId, paymentId: p.id } }))
    if (inv) {
      toast.success(`${inv.invoiceNumber} created`)
      await router.push(`/invoices/${inv.id}`)
    }
  }

  return { busy, markPaid, invoice }
}
