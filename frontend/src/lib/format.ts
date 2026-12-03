import type { InvoiceStatus, PaymentStatus, ProjectStatus } from '@/types/api'

const moneyFmt = new Intl.NumberFormat('en-MY', { minimumFractionDigits: 2, maximumFractionDigits: 2 })

/** 1234 -> "RM 1,234.00"; negatives as "-RM 50.00". */
export function money(n: number | null | undefined) {
  const v = n ?? 0
  return `${v < 0 ? '-' : ''}RM\u00A0${moneyFmt.format(Math.abs(v))}`
}

/** Short axis label: 12500 -> "12.5K". */
export function compact(n: number) {
  return n ? n.toLocaleString('en-MY', { notation: 'compact', maximumFractionDigits: 1 }) : '0'
}

// API dates are calendar dates; parse and format them in UTC so the browser timezone can't shift the day.
function utc(d: string) {
  const [y, m, day] = d.slice(0, 10).split('-').map(Number)
  return new Date(Date.UTC(y!, m! - 1, day ?? 1))
}

/** "2026-12-03" -> "3 Dec 2026" */
export function formatDate(d: string | null | undefined, opts: { year?: boolean, weekday?: boolean } = {}) {
  if (!d)
    return '—'
  return utc(d).toLocaleDateString('en-MY', {
    timeZone: 'UTC',
    day: 'numeric',
    month: 'short',
    ...(opts.year !== false && { year: 'numeric' }),
    ...(opts.weekday && { weekday: 'short' }),
  })
}

/** "2026-05" -> "May" (or "May 2026" with year) */
export function monthLabel(ym: string, year = false) {
  return utc(ym).toLocaleDateString('en-MY', { timeZone: 'UTC', month: 'short', ...(year && { year: 'numeric' }) })
}

/** Whole days from `from` to `to` (both YYYY-MM-DD). */
export function daysBetween(from: string, to: string) {
  return Math.round((utc(to).getTime() - utc(from).getTime()) / 86_400_000)
}

export function plural(n: number, word: string) {
  return `${n} ${word}${n === 1 ? '' : 's'}`
}

/** Due date relative to today: "3 days late", "Due today", "Due tomorrow", "In 5 days". */
export function relativeDue(due: string | null | undefined, today: string) {
  if (!due)
    return 'No due date'
  const d = daysBetween(today, due)
  if (d < 0)
    return `${plural(-d, 'day')} late`
  if (d === 0)
    return 'Due today'
  if (d === 1)
    return 'Due tomorrow'
  return `In ${plural(d, 'day')}`
}

export function hours(h: number) {
  return `${Number(h.toFixed(2))} h`
}

export function addDays(d: string, n: number) {
  const date = utc(d)
  date.setUTCDate(date.getUTCDate() + n)
  return date.toISOString().slice(0, 10)
}

export function initials(name: string | null | undefined) {
  return (name || '?').split(/\s+/).filter(Boolean).map(w => w[0]).slice(0, 2).join('').toUpperCase()
}

export type Tone = 'overdue' | 'paid' | 'sent' | 'neutral' | 'cobalt'

export const projectStatus: Record<ProjectStatus, { label: string, tone: Tone }> = {
  lead: { label: 'Lead', tone: 'neutral' },
  in_progress: { label: 'In progress', tone: 'cobalt' },
  review: { label: 'In review', tone: 'sent' },
  completed: { label: 'Completed', tone: 'paid' },
  cancelled: { label: 'Cancelled', tone: 'neutral' },
}

export function paymentTone(p: { status: PaymentStatus, overdue: boolean }): { label: string, tone: Tone } {
  if (p.overdue)
    return { label: 'Overdue', tone: 'overdue' }
  return { pending: { label: 'Pending', tone: 'neutral' as Tone }, sent: { label: 'Sent', tone: 'sent' as Tone }, paid: { label: 'Paid', tone: 'paid' as Tone } }[p.status]
}

export function invoiceTone(i: { status: InvoiceStatus, overdue: boolean }): { label: string, tone: Tone } {
  if (i.overdue)
    return { label: 'Overdue', tone: 'overdue' }
  return { draft: { label: 'Draft', tone: 'neutral' as Tone }, sent: { label: 'Sent', tone: 'sent' as Tone }, paid: { label: 'Paid', tone: 'paid' as Tone } }[i.status]
}
