#!/usr/bin/env bash
# Deploy the latest main: pull, build an image tagged with the git SHA, start,
# health-check, and roll back to the previous image if the new one isn't healthy.
# Run on the server from anywhere: /srv/apps/freelance-tracker/deploy/deploy.sh
set -euo pipefail
cd "$(dirname "$0")/.."

HOST_PORT="${HOST_PORT:-8102}"
compose() { docker compose -f deploy/compose.yml "$@"; }

current=$(compose ps -q app 2>/dev/null || true)
prev=""
if [ -n "$current" ]; then
  prev=$(docker inspect --format '{{.Config.Image}}' "$current" | sed 's/^freelance-tracker://')
fi

git pull --ff-only
export APP_IMAGE_TAG="$(git rev-parse --short HEAD)"
echo "==> Building freelance-tracker:$APP_IMAGE_TAG (previous: ${prev:-none})"
compose build app

# The app runs its own migrations on start and they are not rolled back below,
# so keep them backward compatible with the previous release.
echo "==> Starting"
compose up -d app

echo "==> Health check on 127.0.0.1:$HOST_PORT"
for _ in $(seq 1 30); do
  if curl -fsS "http://127.0.0.1:$HOST_PORT/api/health" >/dev/null 2>&1; then
    docker tag "freelance-tracker:$APP_IMAGE_TAG" freelance-tracker:latest
    echo "==> Deployed freelance-tracker:$APP_IMAGE_TAG"
    # Dangling images + old build cache only; no -a/--volumes so the previous tag stays as rollback target.
    docker image prune -f >/dev/null || true
    docker builder prune -f --filter until=72h >/dev/null || true
    exit 0
  fi
  sleep 2
done

echo "!! freelance-tracker:$APP_IMAGE_TAG is not healthy" >&2
compose logs --tail 50 app >&2 || true
if [ -n "$prev" ] && [ "$prev" != "$APP_IMAGE_TAG" ]; then
  echo "==> Rolling back to freelance-tracker:$prev" >&2
  APP_IMAGE_TAG="$prev" compose up -d app
fi
exit 1
