-- name: CreateAPIToken :one
INSERT INTO api_tokens (user_id, name, token_hash, expires_at, scopes)
VALUES ($1, $2, $3, $4, $5)
RETURNING id, user_id, name, token_hash, created_at, last_used_at, expires_at, scopes;

-- name: ListAPITokens :many
SELECT id, user_id, name, created_at, last_used_at, expires_at, scopes
FROM api_tokens
WHERE user_id = $1
ORDER BY created_at DESC;

-- name: GetAPITokenByHash :one
SELECT
    t.id,
    t.user_id,
    t.name,
    t.token_hash,
    t.created_at,
    t.last_used_at,
    t.expires_at,
    t.scopes,
    u.email
FROM api_tokens t
JOIN users u ON u.id = t.user_id
WHERE t.token_hash = $1;

-- name: TouchAPIToken :exec
UPDATE api_tokens
SET last_used_at = NOW()
WHERE id = $1
  AND (last_used_at IS NULL OR last_used_at < NOW() - INTERVAL '1 minute');

-- name: DeleteAPIToken :exec
DELETE FROM api_tokens
WHERE id = $1 AND user_id = $2;
