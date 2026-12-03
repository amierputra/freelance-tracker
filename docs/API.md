# API contract

The Go backend (`backend/`) and the Vue frontend (`frontend/`) both build
against this file. Change it first, then the code.

## Conventions

- Base path `/api`. JSON in and out, keys in `camelCase`.
- Money: JSON numbers, 2 decimal places, currency is always MYR.
- Dates: `"YYYY-MM-DD"` strings or `null`. Timestamps: RFC 3339 strings.
- Errors: non-2xx status with body `{ "error": "Human readable message" }`.
  Validation errors are `422` and may add `"fields": { "email": "Invalid email" }`.
- Auth: HttpOnly cookie `ft_session` (SameSite=Lax, 30 days). Every endpoint
  except `auth/signup`, `auth/login`, `health` returns `401` without it.
- Requests with a body must send `Content-Type: application/json` (`415`
  otherwise). Bodyless POST/DELETE are fine; SameSite=Lax covers CSRF.
- Tenant isolation: a row owned by another user behaves exactly like a missing
  row (`404`). Foreign ids in bodies (clientId, projectId, paymentId) are
  checked for ownership too.
- PATCH bodies are partial: only keys present are changed. `null` clears a
  nullable field.
- "Today" is computed in `APP_TZ` (default `Asia/Kuala_Lumpur`). Overdue flags,
  default dates and reports all use it. The frontend uses `today` from
  `/api/dashboard` / `/api/badges`, not the browser clock.
- A foreign id in a body that is missing or owned by someone else -> `422`
  with `fields.<key>` (e.g. `fields.projectId`).
- Lists are not paginated (one freelancer's books are small).
- Dev: Vite proxies `/api` to `:8080`, so the app is same-origin (cookies work,
  PDF iframe works). Prod: the Go binary serves `frontend/dist` with SPA fallback.

## Shared shapes

```ts
User      { id, email, name, createdAt }
Settings  { businessName, businessEmail, businessPhone, businessAddress,
            bankName, bankAccountName, bankAccountNumber,
            invoicePrefix, nextInvoiceNumber, invoiceNotes,
            paymentTermsDays /* default 14 */, defaultHourlyRate /* default 0 */,
            remindersEnabled /* default false */, hasDuitNowQr /* read-only */,
            emailMode: 'smtp'|'log' /* read-only; 'log' = server prints emails instead of sending */ }
Client    { id, name, company, email, phone, notes, status: 'active'|'inactive',
            createdAt, updatedAt }
Project   { id, clientId, title, description,
            status: 'lead'|'in_progress'|'review'|'completed'|'cancelled',
            pricingType: 'fixed'|'hourly', amount /* fixed total or hourly rate */,
            startDate, deadline, createdAt, updatedAt }
Payment   { id, projectId, label, amount,
            status: 'pending'|'sent'|'paid',   /* overdue is never stored */
            dueDate, paidDate, createdAt,
            overdue: boolean   /* pending/sent with dueDate < today */,
            invoiceId: number|null /* latest invoice made from this payment */ }
TimeEntry { id, projectId, date, hours, description, paymentId: number|null /* set once billed */, createdAt }
LineItem  { description, amount }
Party     { name, company, email, phone, address }   // snapshot printed on the PDF
Invoice   { id, invoiceNumber, clientId, projectId, paymentId, issueDate, dueDate,
            subtotal, total, currency, lineItems: LineItem[], notes,
            status: 'draft'|'sent'|'paid', overdue: boolean /* sent and dueDate < today */,
            billFrom: Party & { bankName, bankAccountName, bankAccountNumber },
            billTo: Party, createdAt,
            clientName, projectTitle,
            publicToken /* 64 hex chars; client link is <origin>/i/<publicToken> */,
            emails: InvoiceEmail[] /* newest first */ }
InvoiceEmail { kind: 'invoice'|'reminder', stage: null|'before-3'|'after-1'|'after-7'|'after-14', toEmail, sentAt }
InvoiceSummary = Invoice without lineItems, notes, billFrom, billTo
```

## Endpoints

### Health
- `GET /api/health` -> `{ ok: true }`

### Auth
- `POST /api/auth/signup` `{ name, email, password (min 8), businessName? }` -> `201 User`, sets cookie. `409` if email taken. Creates the settings row (with businessName if given). Open sign-up: every user is an isolated tenant.
- `POST /api/auth/login` `{ email, password }` -> `User`, sets cookie. `401 "Invalid email or password"`. Unknown email still runs a bcrypt compare (no timing leak). `429` after 10 failed tries per IP in 15 min (remote addr; `X-Forwarded-For` only if `TRUST_PROXY=1`).
- `POST /api/auth/logout` -> `204`, clears cookie and deletes the session.
- `GET /api/auth/me` -> `User`
- `PATCH /api/auth/me` `{ name?, email? }` -> `User` (`409` if email taken)
- `POST /api/auth/password` `{ currentPassword, newPassword (min 8) }` -> `204`. Wrong current -> `422`. Other sessions are revoked.

### Settings
- `GET /api/settings` -> `Settings`
- `PATCH /api/settings` partial `Settings` -> `Settings`. `nextInvoiceNumber >= 1`, `paymentTermsDays 0..365`.
- `GET /api/settings/duitnow-qr` -> the image (`404` if none)
- `PUT /api/settings/duitnow-qr` `{ image: "data:image/png;base64,..." }` -> `Settings`. PNG or JPEG, max 512 KB, 50..4000 px; `422` on `fields.image` otherwise.
- `DELETE /api/settings/duitnow-qr` -> `204`

### Badges (sidebar counts, cheap)
- `GET /api/badges` -> `{ today, overdueCount, overdueTotal }`

### Onboarding
- `GET /api/onboarding` -> `{ steps: { key, label, to, done }[], allDone, dismissed }`
  Steps, in order: `settings` (businessName set, to `/settings/business`), `clients` (to `/clients`),
  `projects` (to `/projects/new`), `payments` (to `/projects`), `invoices` (to `/invoices`).
- `POST /api/onboarding/dismiss` `{ dismissed: boolean }` -> `204`

### Search (command palette)
- `GET /api/search?q=` -> `{ clients: Client[], projects: (Project & { clientName })[], invoices: InvoiceSummary[] }`, max 5 each, case-insensitive match on name/company/email, title, invoiceNumber/client name. Empty `q` -> empty lists.

### Clients
- `GET /api/clients?status=active|inactive&q=` -> `(Client & { owed, overdue, paid, projectCount })[]`, newest first. `owed` = unpaid payment total, `overdue` = overdue payment total, `paid` = paid total.
- `POST /api/clients` `{ name (required), company?, email?, phone?, notes?, status? }` -> `201 Client`
- `GET /api/clients/{id}` -> `Client & { owed, overdue, paid, projects: (Project & { owed, overdue })[], invoices: InvoiceSummary[] }`
- `PATCH /api/clients/{id}` -> `Client`
- `DELETE /api/clients/{id}` -> `204` (cascades to projects, payments, time entries, invoices; the UI must confirm strongly and suggest marking inactive instead)

### Projects
- `GET /api/projects?status=&clientId=` -> `(Project & { clientName, owed, overdue, paid, hoursLogged })[]`, newest first
- `POST /api/projects` `{ clientId, title, description?, status?, pricingType?, amount?, startDate?, deadline?, payments?: { label, amount, dueDate? }[] }` -> `201 Project`.
  `payments` lets the "new project" form create the payment schedule in one call (same transaction).
- `GET /api/projects/{id}` -> `Project & { client: Client, payments: Payment[], timeEntries: TimeEntry[], invoices: InvoiceSummary[], totals: { scheduled, paid, owed, hoursLogged, unbilledHours, unbilledAmount } }`
  `unbilledAmount` = unbilled hours x project amount for hourly projects, else 0.
- `PATCH /api/projects/{id}` -> `Project`. `clientId` cannot be changed (ignored).
- `DELETE /api/projects/{id}` -> `204`
- `POST /api/projects/{id}/bill-time` `{ label?, dueDate? }` -> `201 Payment`. Hourly projects only (`422` otherwise, and `422` if no unbilled entries). Creates a pending payment of `round(unbilled hours x rate, 2)`, label default `"Time: 12.5 h"`, and links those entries to it.

### Payments
- `GET /api/payments?filter=open|overdue|paid|all&projectId=&clientId=` (default `open` = not paid) -> `(Payment & { projectTitle, clientId, clientName, invoiceNumber, invoiceStatus })[]`, ordered by dueDate (nulls last)
- `POST /api/payments` `{ projectId, label?, amount (> 0), status?, dueDate?, paidDate? }` -> `201 Payment`
- `PATCH /api/payments/{id}` -> `Payment`. Becoming `paid` without `paidDate` sets it to today; leaving `paid` clears `paidDate`.
- `DELETE /api/payments/{id}` -> `204`. Time entries billed to it become unbilled again.

### Time entries
- `POST /api/time-entries` `{ projectId, date, hours (0 < h <= 24), description? }` -> `201 TimeEntry`
- `PATCH /api/time-entries/{id}` `{ date?, hours?, description? }` -> `TimeEntry` (`422` if already billed)
- `DELETE /api/time-entries/{id}` -> `204` (`422` if already billed)

### Invoices
- `GET /api/invoices?status=draft|sent|paid|overdue&q=` -> `InvoiceSummary[]`, newest first. `q` matches invoice number, client name, project title.
- `POST /api/invoices` `{ projectId, paymentId?, issueDate?, dueDate?, lineItems?: LineItem[] (min 1), notes? }` -> `201 Invoice`
  - Client comes from the project. `issueDate` default today, `dueDate` default issueDate + `paymentTermsDays`.
  - `lineItems` default: one line from the payment (`"<project title> - <payment label>"`, payment amount). Without payment and without lineItems -> `422`.
  - `notes` default `settings.invoiceNotes`.
  - Line amounts may be negative (discounts) but the total must be > 0 (`422`).
  - Number = `<invoicePrefix>-<nextInvoiceNumber padded to 4>`, allocated with `UPDATE settings SET next_invoice_number = next_invoice_number + 1 ... RETURNING` in the same transaction as the insert. If the number already exists (user lowered the counter or changed prefix) -> `409 "Invoice number INV-0003 already exists; raise the next number in settings"`.
  - `billFrom` / `billTo` are snapshotted from settings and client at creation.
- `GET /api/invoices/{id}` -> `Invoice`
- `PATCH /api/invoices/{id}` `{ status?, issueDate?, dueDate?, lineItems?, notes? }` -> `Invoice`. Totals are recomputed from lineItems.
  Status sync to the linked payment, forward only: invoice -> `sent` moves a `pending` payment to `sent`; invoice -> `paid` marks the payment `paid` (paidDate today). Nothing else syncs (moving an invoice back, paying the payment directly, or deleting the invoice leaves the other side alone).
- `DELETE /api/invoices/{id}` -> `204`
- `GET /api/invoices/{id}/pdf[?download=1]` -> `application/pdf`, rendered on the fly from the stored invoice (inline, or attachment `INV-0001.pdf` with `download=1`). No PDF files on disk. Includes the DuitNow QR when one is uploaded.
- `POST /api/invoices/{id}/send` `{ to?, message? }` -> `Invoice`. Emails the PDF plus the client link. `to` defaults to the client's current email, then the billTo snapshot (`422 fields.to` if none). `message` defaults to "Please find attached invoice ... due on ...". A draft becomes `sent` (with the payment sync). `429` after 30 sends per user per 24 h. `502` if the mail server refuses (nothing is recorded).
- `POST /api/invoices/{id}/public-link/reset` -> `Invoice` with a new `publicToken`; the old link stops working.

### Public invoice link (no auth)
- `GET /api/public/invoices/{token}` -> `{ invoiceNumber, issueDate, dueDate, status, overdue, subtotal, total, currency, lineItems, notes, billFrom, billTo, hasDuitNowQr }` (no internal ids). Unknown token -> `404`.
- `GET /api/public/invoices/{token}/pdf[?download=1]`, `GET /api/public/invoices/{token}/duitnow-qr`
- Responses send `Cache-Control: private, no-store` and `X-Robots-Tag: noindex`.

### Payment reminders
When `remindersEnabled`, the server emails reminders for `sent` invoices with a due date: 3 days before (`before-3`), then 1, 7 and 14 days after (`after-1`, `after-7`, `after-14`). Checked every 30 minutes between 09:00 and 20:00 in `APP_TZ`. Only the latest due stage is sent (missed ones are skipped), each stage at most once per invoice, and nothing more after `after-14` or once the invoice is paid. Recipient as for `send`; invoices without any client email are skipped.

### Dashboard
- `GET /api/dashboard` ->
  ```ts
  { today, outstandingBalance, overdueTotal, collectedThisMonth, unbilledHours,
    activeProjects: { id, title, status, deadline, clientName }[],   // lead|in_progress|review, deadline asc nulls last
    overduePayments: PaymentRow[], readyToInvoice: PaymentRow[] /* pending, not overdue, no invoice, max 5 */,
    dueThisWeek: PaymentRow[] /* pending|sent due today..+7d, excluding readyToInvoice ones */,
    lateProjects, deadlinesThisWeek,     // subsets of activeProjects (late excludes leads)
    collected: { month: 'YYYY-MM', total }[] /* last 6 months incl. current, zero-filled */,
    forecast: { next30, next60, next90 /* unpaid payments due from today within N days */,
                overdue, undated, unbilled /* unbilled hours x rate, hourly projects */,
                weeks: { start: 'YYYY-MM-DD', total }[13] /* weekly buckets from today */ } }
  PaymentRow = { id, label, amount, status, dueDate, projectId, projectTitle, clientName }
  ```

### Reports
- `GET /api/reports?year=2026` -> `{ year, years: number[] /* years with any data, plus current */, months: { month: 'YYYY-MM', collected, invoiced }[12], byClient: { clientId, clientName, collected, outstanding }[] (by collected desc), totals: { collected, invoiced, outstanding } }`
  `collected` = payments paid in that month, `invoiced` = invoice totals by issueDate.

### CSV export
- `GET /api/export/{clients|projects|payments|invoices}.csv` -> `text/csv` attachment, all of the user's rows, header row first.
