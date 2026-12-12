# Contributing

## Git rules

Every change gets its own branch, made from `main`, and goes back into `main`
with a merge commit (no fast-forward). Never commit straight on `main`.

### Steps

1. Start from an up-to-date `main`:
   ```
   git switch main
   git pull
   ```
2. Make a new branch from `main` (no tracking):
   ```
   git switch -c <type>/<short-name> --no-track main
   ```
   Types: `feat/`, `fix/`, `chore/`, `docs/`. Example: `fix/login-error`.
3. Make the change, run the checks (below), and commit it on that branch:
   ```
   git add -A
   git commit -m "Short message in simple English"
   ```
4. Go back to `main` and merge with a merge commit:
   ```
   git switch main
   git merge --no-ff <type>/<short-name>
   ```
5. Delete the branch:
   ```
   git branch -d <type>/<short-name>
   ```

### Deleting branches

- Always delete a branch after it is merged into `main` (step 5).
- Use `git branch -d` (small d). It refuses to delete a branch that is not
  merged yet, so no work is lost. Do not use `-D` unless you really want to
  throw that work away.
- See which branches are already merged and safe to delete:
  ```
  git branch --merged main
  ```
- Delete several at once:
  ```
  git branch -d <branch-1> <branch-2>
  ```

## Checks before you commit

Backend changed (`backend/`):
```
cd backend
gofmt -l .        # must print nothing
go vet ./...
go test ./...     # needs TEST_DATABASE_URL, see README
```

Frontend changed (`frontend/`):
```
cd frontend
npm run lint
npm run build     # runs vue-tsc type checks, then vite build
```

API changed: update `docs/API.md` in the same branch, so backend and frontend
stay in step.

## Database changes

Never edit a migration that is already on `main`. Add a new numbered file in
`backend/internal/db/migrations/` (for example `0003_add_tags.sql`). It runs
on the next server start.

## Rules

- One branch per change. Do not reuse an old branch.
- Never commit `.env` files, passwords, keys or tokens.
- Every query on user data filters by `user_id`. A user must never see or
  touch another user's rows. Add a test when you add a new endpoint.
- Deploy only from `main`, after the merge. Pushing to `main` runs the checks, then deploys (see "Production" in `README.md`).
