DROP INDEX IF EXISTS idx_files_name_trgm;
DROP INDEX IF EXISTS idx_knowledge_title_trgm;
DROP INDEX IF EXISTS idx_tasks_title_trgm;
DROP INDEX IF EXISTS idx_goals_search;
DROP INDEX IF EXISTS idx_reading_search;
DROP INDEX IF EXISTS idx_journal_search;
DROP INDEX IF EXISTS idx_reminders_due_notify;
DROP TABLE IF EXISTS instance_setup;

ALTER TABLE users
    DROP COLUMN IF EXISTS landing_page,
    DROP COLUMN IF EXISTS calendar_feed_token_hash,
    DROP COLUMN IF EXISTS last_digest_sent_date,
    DROP COLUMN IF EXISTS reminder_emails_enabled,
    DROP COLUMN IF EXISTS daily_digest_time,
    DROP COLUMN IF EXISTS daily_digest_enabled,
    DROP COLUMN IF EXISTS timezone;

ALTER TABLE reminders
    DROP COLUMN IF EXISTS next_attempt_at,
    DROP COLUMN IF EXISTS delivery_attempts,
    DROP COLUMN IF EXISTS delivery_error,
    DROP COLUMN IF EXISTS snoozed_until,
    DROP COLUMN IF EXISTS notify_via,
    DROP COLUMN IF EXISTS notified_at;

ALTER TABLE api_tokens
    DROP COLUMN IF EXISTS scopes,
    DROP COLUMN IF EXISTS expires_at;
