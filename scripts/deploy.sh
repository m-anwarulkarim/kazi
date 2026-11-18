#!/usr/bin/env bash
set -euo pipefail
SHA="${1:-latest}"
echo "[KAZI] Deploying release ${SHA}..."
git pull origin main
docker compose -f docker-compose.yml -f docker-compose.prod.yml pull || true
docker compose -f docker-compose.yml -f docker-compose.prod.yml up -d --build --remove-orphans
sleep 4
curl -fsS http://127.0.0.1/api/v1/health | grep -q "healthy" && echo "[KAZI] Health check PASSED!" || (echo "[KAZI] Health check FAILED!" && exit 1)
