# RigIT

Self-hosted personal productivity and knowledge management. The web app uses a Stripe-style interface: a full-page workspace, a sign-in card, settings, badges, banners, and light or dark appearance.

## Quick start

```bash
cp .env.example .env
docker compose up --build
```

Open [http://localhost:8088](http://localhost:8088). On a fresh instance, create the owner account with the setup token printed in the API log, or with `SETUP_TOKEN` if you set one. `BOOTSTRAP_EMAIL` and `BOOTSTRAP_PASSWORD` can create the owner without the setup screen.

## What you can do

- Sign in and stay signed in with a secure cookie session
- Start the day on Today: due tasks, reminders, goals, and the journal
- Create, edit, complete, archive, and restore tasks, including recurring tasks
- Organize work into projects
- Write Markdown notes, save inspirations, and keep bookmarks
- Tag items and search notes, tasks, files, journal entries, reading, and goals
- Open the command palette with Ctrl+K or Cmd+K
- Use Quick Capture from any screen
- Export everything as JSON or Markdown
- See due tasks on the calendar, download an iCal feed, or subscribe with a private calendar link
- Receive reminder emails and an optional daily digest when Njiwa-Mail is configured
- Get suggestions from your own tasks, tags, and notes
- Keep working offline; queued changes sync when you reconnect
- Capture pages with the browser extension in `extension/`
- Install the app as a PWA on desktop or phone
- Store uploaded files on the local volume, or in Cloudflare R2 when `R2_ACCESS_KEY_ID` and `R2_SECRET_ACCESS_KEY` are set
- Scan uploads for malware when `CLAMAV_ENABLED=true`, enforce a storage quota, and reject scriptable or spoofed files

Malware scanning is off unless `CLAMAV_ENABLED=true`. When it is enabled, `CLAMD_ADDR` is required and uploads fail if ClamAV cannot be reached. The local and production Compose files start ClamAV and enable scanning.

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
./deployments/backup.sh --prod
./deployments/restore.sh backups/rigit-YYYYMMDDTHHMMSSZ.tar.gz
./deployments/restore.sh --yes --prod backups/rigit-YYYYMMDDTHHMMSSZ.tar.gz
```

`COMPOSE_FILE` or `--compose-file` selects the Compose file. The default is `docker-compose.yml`. `--prod` uses `docker-compose.prod.yml`.

A backup archive contains a PostgreSQL dump and the uploaded files from the `files-data` volume. When R2 credentials are present, the script also syncs the bucket if the AWS CLI is installed; otherwise it writes the snapshot command into the archive. Old archives are pruned after `BACKUP_RETENTION_DAYS` (default 14).

Schedule backups with `deployments/rigit-backup.timer`, the cron line in `deployments/backup-cron.txt`, or:

```bash
docker compose -f docker-compose.prod.yml --profile backup up -d backup
```

Restore asks you to type `RESTORE` before it runs `DROP SCHEMA public CASCADE`. `--yes` skips that prompt. Copy dumps off the server. Restore at least once so the backup is verified.

## Production

Use `docker-compose.prod.yml`, point `deployments/Caddyfile.prod` at your domain, set `COOKIE_SECURE=true`, and serve the stack behind HTTPS. Keep secrets in environment variables.

Set `SETUP_TOKEN` before the first boot, or copy the one-time token from the API log. After the owner exists, `/auth/setup` stays closed.

Set `NJIWA_MAIL_URL`, `NJIWA_MAIL_API_KEY`, and `NJIWA_MAIL_FROM` to send reminder and digest email. Reminder emails and the daily digest are configured in Settings, including timezone and digest time.

Cloudflare R2 is used only when both access keys are set, together with `R2_ENDPOINT`, `R2_BUCKET`, and `R2_REGION`. Placeholder endpoint values are ignored while the keys are empty. Settings shows the bucket, endpoint, and whether the keys are present. The secret key itself is never returned by the API.

The product specification is in [`docs/PRD.md`](docs/PRD.md).
