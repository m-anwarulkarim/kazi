#!/usr/bin/env bash
set -euo pipefail
BACKUP_DIR="${BACKUP_DIR:-/opt/kazi/backups/pg}"
TIMESTAMP=$(date +%Y%m%d_%H%M%S)
mkdir -p "$BACKUP_DIR"
docker exec kazi_postgres pg_dump -U "${DB_USER:-postgres}" -Fc "${DB_NAME:-delivery_db}" > "$BACKUP_DIR/kazi_${TIMESTAMP}.dump"
find "$BACKUP_DIR" -name "kazi_*.dump" -mtime +14 -delete
echo "[KAZI] Database backup saved to $BACKUP_DIR/kazi_${TIMESTAMP}.dump"
