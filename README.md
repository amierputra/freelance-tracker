# Freelance Tracker

Track clients, projects, payments, time and invoices as a solo freelancer.
Each account's books are kept separate. Amounts are in MYR, and invoices are made as PDFs.

- **Backend:** Go (`backend/`). Uses the standard library `net/http`, pgx, and gopdf.
- **Database:** Postgres. Migrations run automatically when the server starts.
- **Frontend:** Vue 3 + Vite + TypeScript + Tailwind v4 + shadcn-vue (`frontend/`).
- **API contract:** `docs/API.md`. Both sides build against it.

## Requirements

- Go 1.27+
- Node 20+
- Postgres 15+

## Setup

```bash
createdb freelance_tracker
createdb freelance_tracker_test   # only needed for tests

cp backend/.env.example backend/.env   # set DATABASE_URL
cd frontend && npm install
```

## Development

Run each in its own terminal:

```bash
cd backend && go run ./cmd/server     # API on :8080
cd frontend && npm run dev            # app on :5173, proxies /api to :8080
```

Then open http://localhost:5173 and sign up.

For sample data, run `cd backend && go run ./cmd/seed`, then log in as
`demo@example.com` / `password123`. Running the seed again resets the demo account.

## Checks

```bash
cd backend
gofmt -l . && go vet ./...
TEST_DATABASE_URL='postgres://localhost:5432/freelance_tracker_test?sslmode=disable' go test -p 1 ./...

cd frontend
npm run lint && npm test && npm run build
```

## Configuration (backend env)

| Var | Default | |
|---|---|---|
| `DATABASE_URL` | (required) | Postgres DSN |
| `PORT` | `8080` | |
| `APP_TZ` | `Asia/Kuala_Lumpur` | Decides what "today" is for overdue checks and reports |
| `COOKIE_SECURE` | `false` | Set `true` behind HTTPS |
| `TRUST_PROXY` | off | Set `1` to use `X-Forwarded-For` for the login rate limit |
| `STATIC_DIR` | `../frontend/dist` | Built frontend, served with SPA fallback |
| `APP_URL` | `http://localhost:$PORT` | Public address of the app, used for invoice links in emails |
| `SMTP_HOST` | (unset) | Mail server. Unset: emails are printed to the log instead of sent |
| `SMTP_PORT` | `587` | `587` uses STARTTLS, `465` uses TLS |
| `SMTP_USERNAME` / `SMTP_PASSWORD` | (unset) | Mail server login |
| `SMTP_FROM` | (required with `SMTP_HOST`) | Sender address, e.g. `invoices@yourdomain.com`. Replies go to your business email |

## Production

```bash
cd frontend && npm ci && npm run build
cd ../backend && go build -o bin/server ./cmd/server
DATABASE_URL=... COOKIE_SECURE=true STATIC_DIR=../frontend/dist ./bin/server
```

The single binary serves both the API and the built app. It writes nothing to disk, because invoice PDFs are made on request.

## Contributing

See `CONTRIBUTING.md` for the branching rules and the checks to run before merging.
