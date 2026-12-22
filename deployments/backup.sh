#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "$0")/.." && pwd)"
BACKUP_DIR="${BACKUP_DIR:-$ROOT_DIR/backups}"
COMPOSE_FILE="${COMPOSE_FILE:-$ROOT_DIR/docker-compose.yml}"
RETENTION_DAYS="${BACKUP_RETENTION_DAYS:-14}"
STAMP="$(date -u +%Y%m%dT%H%M%SZ)"

while [[ $# -gt 0 ]]; do
  case "$1" in
    --compose-file)
      COMPOSE_FILE="$2"
      shift 2
      ;;
    --prod)
      COMPOSE_FILE="$ROOT_DIR/docker-compose.prod.yml"
      shift
      ;;
    --retention-days)
      RETENTION_DAYS="$2"
      shift 2
      ;;
    *)
      echo "Usage: $0 [--compose-file PATH|--prod] [--retention-days N]"
      exit 1
      ;;
  esac
done

if [[ "$COMPOSE_FILE" != /* ]]; then
  COMPOSE_FILE="$ROOT_DIR/$COMPOSE_FILE"
fi

mkdir -p "$BACKUP_DIR"
DEST="$BACKUP_DIR/rigit-$STAMP"
mkdir -p "$DEST/files"

docker compose -f "$COMPOSE_FILE" exec -T db \
  pg_dump -U "${POSTGRES_USER:-rigit}" -d "${POSTGRES_DB:-rigit}" \
  > "$DEST/postgres.sql"

API_CID="$(docker compose -f "$COMPOSE_FILE" ps -q api)"
if [[ -n "$API_CID" ]]; then
  docker cp "$API_CID:/data/files/." "$DEST/files/" || true
fi

if [[ -n "${R2_BUCKET:-}" && -n "${R2_ACCESS_KEY_ID:-}" && -n "${R2_SECRET_ACCESS_KEY:-}" ]]; then
  if command -v aws >/dev/null 2>&1; then
    AWS_ACCESS_KEY_ID="$R2_ACCESS_KEY_ID" AWS_SECRET_ACCESS_KEY="$R2_SECRET_ACCESS_KEY" \
      aws --endpoint-url "${R2_ENDPOINT}" s3 sync "s3://${R2_BUCKET}" "$DEST/r2" || {
        echo "R2 sync failed. Local files and the database dump were still written."
      }
  else
    cat > "$DEST/R2.txt" <<EOF
R2 is configured for bucket ${R2_BUCKET}.
Install the AWS CLI and rerun, or snapshot the bucket separately:
  aws --endpoint-url ${R2_ENDPOINT} s3 sync s3://${R2_BUCKET} ./r2
EOF
  fi
else
  echo "R2 is not configured. Uploaded files were copied from the files-data volume." > "$DEST/R2.txt"
fi

tar -C "$BACKUP_DIR" -czf "$BACKUP_DIR/rigit-$STAMP.tar.gz" "rigit-$STAMP"
rm -rf "$DEST"

find "$BACKUP_DIR" -name 'rigit-*.tar.gz' -mtime +"$RETENTION_DAYS" -delete

echo "Wrote $BACKUP_DIR/rigit-$STAMP.tar.gz"
echo "Copy this archive off the server. A backup is not verified until it has been restored."
