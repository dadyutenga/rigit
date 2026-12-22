-- name: CountUsers :one
SELECT COUNT(*) FROM users;

-- name: CreateUser :one
INSERT INTO users (email, password_hash)
VALUES ($1, $2)
RETURNING id, email, password_hash, created_at, updated_at, timezone, daily_digest_enabled, daily_digest_time, reminder_emails_enabled, last_digest_sent_date, calendar_feed_token_hash, landing_page;

-- name: GetUserByEmail :one
SELECT id, email, password_hash, created_at, updated_at, timezone, daily_digest_enabled, daily_digest_time, reminder_emails_enabled, last_digest_sent_date, calendar_feed_token_hash, landing_page
FROM users
WHERE email = $1;

-- name: GetUserByID :one
SELECT id, email, password_hash, created_at, updated_at, timezone, daily_digest_enabled, daily_digest_time, reminder_emails_enabled, last_digest_sent_date, calendar_feed_token_hash, landing_page
FROM users
WHERE id = $1;

-- name: CreateSession :one
INSERT INTO user_sessions (user_id, token_hash, expires_at)
VALUES ($1, $2, $3)
RETURNING id, user_id, token_hash, expires_at, created_at;

-- name: GetSessionByTokenHash :one
SELECT
    s.id,
    s.user_id,
    s.token_hash,
    s.expires_at,
    s.created_at,
    u.email
FROM user_sessions s
JOIN users u ON u.id = s.user_id
WHERE s.token_hash = $1
  AND s.expires_at > NOW();

-- name: DeleteSessionByTokenHash :exec
DELETE FROM user_sessions
WHERE token_hash = $1;

-- name: DeleteExpiredSessions :exec
DELETE FROM user_sessions
WHERE expires_at <= NOW();

-- name: DeleteSessionsByUserID :exec
DELETE FROM user_sessions
WHERE user_id = $1;

-- name: UpdateUserPassword :exec
UPDATE users
SET password_hash = $2, updated_at = NOW()
WHERE id = $1;

-- name: InvalidatePasswordResetsForUser :exec
UPDATE password_reset_tokens
SET used_at = NOW()
WHERE user_id = $1
  AND used_at IS NULL;

-- name: CreatePasswordReset :one
INSERT INTO password_reset_tokens (user_id, token_hash, expires_at)
VALUES ($1, $2, $3)
RETURNING id, user_id, token_hash, expires_at, used_at, created_at;

-- name: GetPasswordResetByTokenHash :one
SELECT id, user_id, token_hash, expires_at, used_at, created_at
FROM password_reset_tokens
WHERE token_hash = $1
  AND used_at IS NULL
  AND expires_at > NOW();

-- name: MarkPasswordResetUsed :exec
UPDATE password_reset_tokens
SET used_at = NOW()
WHERE id = $1;
