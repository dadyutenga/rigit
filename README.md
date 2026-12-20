# RigIT

Self-hosted personal productivity and knowledge management.

## Quick start

```bash
cp .env.example .env
docker compose up --build
```

Open [http://localhost:8088](http://localhost:8088) and create the owner account on first launch.

## What you can do

- Sign in and stay signed in with a secure cookie session
- Create, edit, complete, archive, and restore tasks
- Organize work into projects
- Write Markdown notes, save inspirations, and keep bookmarks
- Tag items and search across the workspace
- Use Quick Capture from any screen
- Export everything as JSON or Markdown
- See due tasks on the calendar and download an iCal feed
- Get suggestions from your own tasks, tags, and notes
- Keep working offline; queued changes sync when you reconnect
- Capture pages with the browser extension in `extension/`
- Install the app as a PWA on desktop or phone
- Store uploaded files in the Cloudflare R2 bucket configured by `R2_*` environment variables
- Scan uploads for malware, enforce a storage quota, and reject scriptable or spoofed files

## Local development

```bash
docker compose up db
```

```bash
export DATABASE_URL='postgres://rigit:rigit@localhost:5433/rigit?sslmode=disable'
export MIGRATIONS_PATH="$PWD/backend/migrations"
export CORS_ORIGINS='http://localhost:5173'
cd backend && go run ./cmd/api
```

```bash
cd frontend && npm install && npm run dev
```

## Backups

```bash
./deployments/backup.sh
./deployments/restore.sh backups/rigit-YYYYMMDDTHHMMSSZ.sql
```

Copy dumps off the server. Restore at least once so the backup is verified.

## Production

Point `deployments/Caddyfile.prod` at your domain, set `COOKIE_SECURE=true`, and serve the stack behind HTTPS. Keep secrets in environment variables.

Cloudflare R2 is configured with `R2_ENDPOINT`, `R2_BUCKET`, `R2_ACCESS_KEY_ID`, `R2_SECRET_ACCESS_KEY`, and `R2_REGION`. Those values live in `.env` locally and in the server environment in production. Settings shows the bucket, endpoint, and whether the keys are present. The secret key itself is never returned by the API.

The product specification is in [`docs/PRD.md`](docs/PRD.md).
