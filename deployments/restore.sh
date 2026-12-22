#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "$0")/.." && pwd)"
COMPOSE_FILE="${COMPOSE_FILE:-$ROOT_DIR/docker-compose.yml}"
ASSUME_YES=0
ARCHIVE=""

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
    --yes)
      ASSUME_YES=1
      shift
      ;;
    -*)
      echo "Usage: $0 [--compose-file PATH|--prod] [--yes] backups/rigit-YYYYMMDDTHHMMSSZ.tar.gz"
      exit 1
      ;;
    *)
      ARCHIVE="$1"
      shift
      ;;
  esac
done

if [[ -z "$ARCHIVE" ]]; then
  echo "Usage: $0 [--compose-file PATH|--prod] [--yes] backups/rigit-YYYYMMDDTHHMMSSZ.tar.gz"
  exit 1
fi

if [[ "$COMPOSE_FILE" != /* ]]; then
  COMPOSE_FILE="$ROOT_DIR/$COMPOSE_FILE"
fi

if [[ "$ASSUME_YES" -ne 1 ]]; then
  echo "This restore drops schema public and replaces uploaded files."
  read -r -p "Type RESTORE to continue: " confirm
  if [[ "$confirm" != "RESTORE" ]]; then
    echo "Restore cancelled."
    exit 1
  fi
fi

WORKDIR="$(mktemp -d)"
trap 'rm -rf "$WORKDIR"' EXIT

if [[ "$ARCHIVE" == *.sql ]]; then
  DUMP_FILE="$ARCHIVE"
  FILES_DIR=""
else
  tar -xzf "$ARCHIVE" -C "$WORKDIR"
  DUMP_FILE="$(find "$WORKDIR" -name postgres.sql | head -n 1)"
  FILES_DIR="$(find "$WORKDIR" -type d -name files | head -n 1)"
fi

if [[ -z "${DUMP_FILE:-}" || ! -f "$DUMP_FILE" ]]; then
  echo "Could not find a PostgreSQL dump in $ARCHIVE"
  exit 1
fi

docker compose -f "$COMPOSE_FILE" exec -T db \
  psql -U "${POSTGRES_USER:-rigit}" -d "${POSTGRES_DB:-rigit}" \
  -c "DROP SCHEMA public CASCADE; CREATE SCHEMA public;"

docker compose -f "$COMPOSE_FILE" exec -T db \
  psql -U "${POSTGRES_USER:-rigit}" -d "${POSTGRES_DB:-rigit}" < "$DUMP_FILE"

if [[ -n "${FILES_DIR:-}" && -d "$FILES_DIR" ]]; then
  API_CID="$(docker compose -f "$COMPOSE_FILE" ps -q api)"
  if [[ -n "$API_CID" ]]; then
    docker compose -f "$COMPOSE_FILE" exec -T api sh -c 'rm -rf /data/files/*'
    docker cp "$FILES_DIR/." "$API_CID:/data/files/"
  fi
fi

echo "Restore completed from $ARCHIVE"
