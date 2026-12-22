ALTER TABLE api_tokens
    ADD COLUMN IF NOT EXISTS expires_at TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS scopes TEXT[] NOT NULL DEFAULT ARRAY['read', 'capture:write']::text[];

UPDATE api_tokens
SET expires_at = created_at + INTERVAL '90 days'
WHERE expires_at IS NULL;

ALTER TABLE reminders
    ADD COLUMN IF NOT EXISTS notified_at TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS notify_via VARCHAR(20) NOT NULL DEFAULT 'email',
    ADD COLUMN IF NOT EXISTS snoozed_until TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS delivery_error TEXT,
    ADD COLUMN IF NOT EXISTS delivery_attempts INT NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS next_attempt_at TIMESTAMPTZ;

ALTER TABLE users
    ADD COLUMN IF NOT EXISTS timezone VARCHAR(64) NOT NULL DEFAULT 'Africa/Dar_es_Salaam',
    ADD COLUMN IF NOT EXISTS daily_digest_enabled BOOLEAN NOT NULL DEFAULT FALSE,
    ADD COLUMN IF NOT EXISTS daily_digest_time VARCHAR(5) NOT NULL DEFAULT '07:00',
    ADD COLUMN IF NOT EXISTS reminder_emails_enabled BOOLEAN NOT NULL DEFAULT TRUE,
    ADD COLUMN IF NOT EXISTS last_digest_sent_date DATE,
    ADD COLUMN IF NOT EXISTS calendar_feed_token_hash TEXT,
    ADD COLUMN IF NOT EXISTS landing_page VARCHAR(20) NOT NULL DEFAULT 'today';

CREATE TABLE IF NOT EXISTS instance_setup (
    id SMALLINT PRIMARY KEY DEFAULT 1 CHECK (id = 1),
    token_hash TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_reminders_due_notify
    ON reminders (remind_at)
    WHERE is_done = FALSE AND notified_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_journal_search ON journal_entries
    USING GIN (to_tsvector('english', coalesce(content, '')));

CREATE INDEX IF NOT EXISTS idx_reading_search ON reading_items
    USING GIN (to_tsvector('english', coalesce(title, '') || ' ' || coalesce(author, '') || ' ' || coalesce(notes, '')));

CREATE INDEX IF NOT EXISTS idx_goals_search ON goals
    USING GIN (to_tsvector('english', coalesce(title, '') || ' ' || coalesce(description, '')));

CREATE EXTENSION IF NOT EXISTS pg_trgm;

CREATE INDEX IF NOT EXISTS idx_tasks_title_trgm ON tasks USING GIN (title gin_trgm_ops);
CREATE INDEX IF NOT EXISTS idx_knowledge_title_trgm ON knowledge_items USING GIN (title gin_trgm_ops);
CREATE INDEX IF NOT EXISTS idx_files_name_trgm ON files USING GIN (name gin_trgm_ops);
