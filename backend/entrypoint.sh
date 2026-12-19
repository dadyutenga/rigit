#!/bin/sh
set -e
mkdir -p "${STORAGE_PATH:-/data/files}"
chown -R nobody:nobody "${STORAGE_PATH:-/data/files}"
exec su-exec nobody /app/rigit-api
