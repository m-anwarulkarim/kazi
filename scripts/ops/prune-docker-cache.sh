#!/usr/bin/env bash
set -euo pipefail
LOG_FILE="${PRUNE_LOG_FILE:-/var/log/kazi-docker-prune.log}"
TIMESTAMP=$(date +%Y-%m-%dT%H:%M:%S%z)

{
  echo "[KAZI] ${TIMESTAMP} Starting Docker build cache prune..."
  docker image prune -f
  docker builder prune -f --keep-storage=5GB
  echo "[KAZI] ${TIMESTAMP} Disk usage after prune:"
  df -h /
  echo "[KAZI] ${TIMESTAMP} Docker prune complete."
} >> "$LOG_FILE" 2>&1
