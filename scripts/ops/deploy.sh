#!/usr/bin/env bash
set -euo pipefail

SHA="${1:-latest}"
echo "[KAZI] Deploying release ${SHA}..."

PREV_SHA=$(git rev-parse HEAD@{1} 2>/dev/null || echo "")
CURR_SHA=$(git rev-parse HEAD)

CHANGED_FILES=""
if [ -n "$PREV_SHA" ] && [ "$PREV_SHA" != "$CURR_SHA" ]; then
  CHANGED_FILES=$(git diff --name-only "$PREV_SHA" "$CURR_SHA" || true)
fi

SERVICES=""
if echo "$CHANGED_FILES" | grep -qE '^backend/'; then
  SERVICES="$SERVICES backend"
fi
if echo "$CHANGED_FILES" | grep -qE '^frontend/'; then
  SERVICES="$SERVICES frontend"
fi

if [ -n "$SERVICES" ]; then
  echo "[KAZI] Rebuilding changed services:$SERVICES"
  docker compose build $SERVICES
  docker compose up -d $SERVICES
fi

if echo "$CHANGED_FILES" | grep -qE '^docker/nginx\.conf$'; then
  echo "[KAZI] Reloading nginx..."
  docker compose up -d --force-recreate nginx
  docker exec kazi_nginx nginx -t
fi

if [ -z "$SERVICES" ] && ! echo "$CHANGED_FILES" | grep -qE '^docker/nginx\.conf$'; then
  echo "[KAZI] No backend/frontend/nginx changes detected; ensuring containers are up."
  docker compose up -d backend frontend nginx
fi

echo "[KAZI] Waiting for backend health..."
for i in $(seq 1 15); do
  if curl -fsS http://127.0.0.1:8000/api/v1/health | grep -q "System is operational"; then
    echo "[KAZI] Health check PASSED!"
    echo "[KAZI] Cleaning dangling Docker images & capping build cache at 5GB..."
    docker image prune -f >/dev/null 2>&1 || true
    docker builder prune -f --keep-storage=5GB >/dev/null 2>&1 || true
    exit 0
  fi
  sleep 2
done

echo "[KAZI] Health check FAILED!"
exit 1
