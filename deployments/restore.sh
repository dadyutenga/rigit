#!/usr/bin/env bash
set -euo pipefail

if [[ $# -ne 1 ]]; then
  echo "Usage: $0 backups/rigit-YYYYMMDDTHHMMSSZ.sql"
  exit 1
fi

ROOT_DIR="$(cd "$(dirname "$0")/.." && pwd)"
DUMP_FILE="$1"

docker compose -f "$ROOT_DIR/docker-compose.yml" exec -T db \
  psql -U "${POSTGRES_USER:-rigit}" -d "${POSTGRES_DB:-rigit}" \
  -c "DROP SCHEMA public CASCADE; CREATE SCHEMA public;"

docker compose -f "$ROOT_DIR/docker-compose.yml" exec -T db \
  psql -U "${POSTGRES_USER:-rigit}" -d "${POSTGRES_DB:-rigit}" < "$DUMP_FILE"

echo "Restore completed from $DUMP_FILE"
