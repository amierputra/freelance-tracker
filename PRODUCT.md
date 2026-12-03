# Product

<!-- impeccable:product-schema 1 -->

## Platform

web

## Users
Solo freelancers in Malaysia, each tracking their own client work. Anyone can sign up; every account has its own isolated clients, projects, payments, invoices and settings. Used equally on desktop (at the desk, doing admin: invoices, project setup) and on phone (quick checks: what's overdue, what's due next).

## Product Purpose
Keep a freelancer's money and deadlines under control: who the clients are, which projects are live, which payments are owed or overdue, and which invoices have gone out. Success = nothing slips: no missed deadline, no forgotten unpaid payment, invoices generated in seconds.

## Operating Context
- Currency is MYR, shown as `RM 1,234.00`; dates in `en-MY` format; "today" is Malaysia time.
- Flow: client → project (fixed or hourly) → payments (deposit, milestone, final, lump sum, or billed time) → invoice generated from a payment.
- Invoices are previewed in the app and downloaded or shared as PDF; sending happens outside the app.
- First run: sign up, then an onboarding checklist on the dashboard.

## Capabilities and Constraints
- Go API (`backend/`, stdlib net/http + pgx) on Postgres; Vue 3 + shadcn-vue + Tailwind v4 frontend (`frontend/`). Contract in `docs/API.md`.
- Entities: clients (active/inactive), projects (lead, in_progress, review, completed, cancelled), payments (pending, sent, paid; overdue is derived from the due date), time entries (hourly projects, billed into a payment), invoices (draft, sent, paid, with a snapshot of both parties), business settings (bank details, invoice prefix/number, payment terms, notes).
- Dashboard: overdue first, outstanding, collected this month, unbilled hours, ready to invoice, this week, 6-month collected chart.
- Getting paid: email invoices from the app with automatic reminders (3 days before due, then 1, 7, 14 days after), a no-login client link per invoice with DuitNow QR and bank details, and a cash-flow forecast (next 30/60/90 days) on the dashboard.
- Also: payments list, invoice detail with PDF preview, yearly reports, CSV export, Cmd+K search.
- Light and dark mode both supported.

## Evidence on Hand
No real data yet. `go run ./cmd/seed` creates a demo account with realistic sample data. No testimonials, logos or brand assets exist beyond the name "Freelance Tracker".

## Product Principles
1. Money owed is the first thing seen; overdue is never quiet.
2. Next deadline before history.
3. Every common action (mark paid, generate invoice) is one step from where the data is shown.
4. Works as well on a phone as at the desk.
