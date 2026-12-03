// Hand-written from docs/API.md (the contract). Dates are 'YYYY-MM-DD', timestamps RFC 3339.
export type ISODate = string

export interface User { id: number, email: string, name: string, createdAt: string }

export interface Settings {
  businessName: string
  businessEmail: string
  businessPhone: string
  businessAddress: string
  bankName: string
  bankAccountName: string
  bankAccountNumber: string
  invoicePrefix: string
  nextInvoiceNumber: number
  invoiceNotes: string
  paymentTermsDays: number
  defaultHourlyRate: number
  remindersEnabled: boolean
  hasDuitNowQr: boolean
  /** 'log' = the server prints emails instead of sending them (no SMTP set up). */
  emailMode: 'smtp' | 'log'
}

export type ClientStatus = 'active' | 'inactive'
export interface Client {
  id: number
  name: string
  company: string
  email: string
  phone: string
  notes: string
  status: ClientStatus
  createdAt: string
  updatedAt: string
}
export interface Owed { owed: number, overdue: number, paid: number }
export type ClientListItem = Client & Owed & { projectCount: number }
export type ClientDetail = Client & Owed & {
  projects: (Project & { owed: number, overdue: number })[]
  invoices: InvoiceSummary[]
}

export type ProjectStatus = 'lead' | 'in_progress' | 'review' | 'completed' | 'cancelled'
export type PricingType = 'fixed' | 'hourly'
export interface Project {
  id: number
  clientId: number
  title: string
  description: string
  status: ProjectStatus
  pricingType: PricingType
  amount: number
  startDate: ISODate | null
  deadline: ISODate | null
  createdAt: string
  updatedAt: string
}
export type ProjectListItem = Project & Owed & { clientName: string, hoursLogged: number }
export interface ProjectTotals {
  scheduled: number
  paid: number
  owed: number
  hoursLogged: number
  unbilledHours: number
  unbilledAmount: number
}
export type ProjectDetail = Project & {
  client: Client
  payments: Payment[]
  timeEntries: TimeEntry[]
  invoices: InvoiceSummary[]
  totals: ProjectTotals
}

export type PaymentStatus = 'pending' | 'sent' | 'paid'
export interface Payment {
  id: number
  projectId: number
  label: string
  amount: number
  status: PaymentStatus
  dueDate: ISODate | null
  paidDate: ISODate | null
  createdAt: string
  overdue: boolean
  invoiceId: number | null
}
export type PaymentListItem = Payment & {
  projectTitle: string
  clientId: number
  clientName: string
  invoiceNumber: string | null
  invoiceStatus: InvoiceStatus | null
}
export type PaymentFilter = 'open' | 'overdue' | 'paid' | 'all'

export interface TimeEntry {
  id: number
  projectId: number
  date: ISODate
  hours: number
  description: string
  paymentId: number | null
  createdAt: string
}

export interface LineItem { description: string, amount: number }
export interface Party { name: string, company: string, email: string, phone: string, address: string }
export type InvoiceStatus = 'draft' | 'sent' | 'paid'
export interface InvoiceSummary {
  id: number
  invoiceNumber: string
  clientId: number
  projectId: number
  paymentId: number | null
  issueDate: ISODate
  dueDate: ISODate | null
  subtotal: number
  total: number
  currency: string
  status: InvoiceStatus
  overdue: boolean
  createdAt: string
  clientName: string
  projectTitle: string
}
export type Invoice = InvoiceSummary & {
  lineItems: LineItem[]
  notes: string
  billFrom: Party & { bankName: string, bankAccountName: string, bankAccountNumber: string }
  billTo: Party
  publicToken: string
  emails: InvoiceEmail[]
}
export interface InvoiceEmail { kind: 'invoice' | 'reminder', stage: string | null, toEmail: string, sentAt: string }

/** What a client sees at /i/:token. */
export interface PublicInvoice {
  invoiceNumber: string
  issueDate: ISODate
  dueDate: ISODate | null
  status: InvoiceStatus
  overdue: boolean
  subtotal: number
  total: number
  currency: string
  lineItems: LineItem[]
  notes: string
  billFrom: Invoice['billFrom']
  billTo: Party
  hasDuitNowQr: boolean
}

export interface Badges { today: ISODate, overdueCount: number, overdueTotal: number }

export interface OnboardingStep { key: string, label: string, to: string, done: boolean }
export interface Onboarding { steps: OnboardingStep[], allDone: boolean, dismissed: boolean }

export interface SearchResults {
  clients: Client[]
  projects: (Project & { clientName: string })[]
  invoices: InvoiceSummary[]
}

export interface PaymentRow {
  id: number
  label: string
  amount: number
  status: PaymentStatus
  dueDate: ISODate | null
  projectId: number
  projectTitle: string
  clientName: string
}
export interface DashboardProject { id: number, title: string, status: ProjectStatus, deadline: ISODate | null, clientName: string }
export interface Dashboard {
  today: ISODate
  outstandingBalance: number
  overdueTotal: number
  collectedThisMonth: number
  unbilledHours: number
  activeProjects: DashboardProject[]
  overduePayments: PaymentRow[]
  readyToInvoice: PaymentRow[]
  dueThisWeek: PaymentRow[]
  lateProjects: DashboardProject[]
  deadlinesThisWeek: DashboardProject[]
  collected: { month: string, total: number }[]
  forecast: Forecast
}
export interface Forecast {
  next30: number
  next60: number
  next90: number
  overdue: number
  undated: number
  unbilled: number
  weeks: { start: ISODate, total: number }[]
}

export interface Report {
  year: number
  years: number[]
  months: { month: string, collected: number, invoiced: number }[]
  byClient: { clientId: number, clientName: string, collected: number, outstanding: number }[]
  totals: { collected: number, invoiced: number, outstanding: number }
}

export interface ApiErrorBody { error: string, fields?: Record<string, string> }
