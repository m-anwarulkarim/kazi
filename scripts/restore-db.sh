#!/usr/bin/env bash
set -euo pipefail
DUMP_FILE="${1:?Usage: ./scripts/restore-db.sh <path-to-dump-file>}"
echo "[KAZI] Restoring database from $DUMP_FILE..."
cat "$DUMP_FILE" | docker exec -i kazi_postgres pg_restore -U "${DB_USER:-postgres}" -d "${DB_NAME:-delivery_db}" --clean --if-exists
echo "[KAZI] Database restore complete."
