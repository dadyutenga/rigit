#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "$0")/.." && pwd)"
BACKUP_DIR="${BACKUP_DIR:-$ROOT_DIR/backups}"
STAMP="$(date -u +%Y%m%dT%H%M%SZ)"
mkdir -p "$BACKUP_DIR"

docker compose -f "$ROOT_DIR/docker-compose.yml" exec -T db \
  pg_dump -U "${POSTGRES_USER:-rigit}" -d "${POSTGRES_DB:-rigit}" \
  > "$BACKUP_DIR/rigit-$STAMP.sql"

echo "Wrote $BACKUP_DIR/rigit-$STAMP.sql"
echo "Copy this file off the server. A backup is not verified until it has been restored."
