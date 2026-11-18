#!/usr/bin/env bash
set -euo pipefail
"$(dirname "$0")/backup-db.sh"
TIMESTAMP=$(date +%Y%m%d_%H%M%S)
tar -czf "/opt/kazi/backups/uploads_${TIMESTAMP}.tar.gz" -C /opt/kazi backend/uploads 2>/dev/null || true
echo "[KAZI] Full backup completed (${TIMESTAMP})."
