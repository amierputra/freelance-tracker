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

Pushing to `main` deploys. `.github/workflows/deploy.yml` runs the checks (gofmt, vet, tests, frontend lint/test/build), then SSHes to the server as `deploy`. The key is locked to `deploy/deploy.sh`, which pulls `main`, builds a Docker image tagged with the git SHA, starts it, checks `/api/health` and rolls back to the previous image if that fails. The app runs its own migrations on start and they are not rolled back, so keep them backward compatible. The workflow finishes by checking `https://tracker.amierputra.com/api/health`.

The container listens on `127.0.0.1:8102`; host nginx (`deploy/nginx-freelance-tracker.conf`) proxies `tracker.amierputra.com` to it. Env vars are in `.env.example`.

### One-time server setup

1. DNS: an `A` record for `tracker.amierputra.com` pointing at the server.
2. Clone the repo to `/srv/apps/freelance-tracker`, owned by (or writable by) the `deploy` user.
3. Create `/srv/apps/freelance-tracker/.env` from `.env.example` with real values, then `chmod 600 .env`.
4. Postgres: create a database and a user for the app, and put the DSN in `DATABASE_URL`. The container must be able to reach it.
5. Docker network: `docker network create backend` (skip if it already exists).
6. nginx: `ln -s /srv/apps/freelance-tracker/deploy/nginx-freelance-tracker.conf /etc/nginx/sites-enabled/freelance-tracker`, then `nginx -t && systemctl reload nginx` and `certbot --nginx -d tracker.amierputra.com`.
7. In `~deploy/.ssh/authorized_keys`, add the CI public key locked to the script:
   `command="/srv/apps/freelance-tracker/deploy/deploy.sh",no-port-forwarding,no-X11-forwarding,no-agent-forwarding,no-pty ssh-ed25519 AAAA... ci`
8. GitHub repo secrets: `VPS_SSH_KEY` (the private key) and `VPS_KNOWN_HOSTS` (output of `ssh-keyscan tracker.amierputra.com`).
9. First deploy: run `/srv/apps/freelance-tracker/deploy/deploy.sh` once by hand, or use "Run workflow" in the Actions tab.

## Contributing

See `CONTRIBUTING.md` for the branching rules and the checks to run before merging.
