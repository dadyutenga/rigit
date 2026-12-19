-- name: ListProjects :many
SELECT id, user_id, name, description, status, created_at, updated_at
FROM projects
WHERE user_id = $1
  AND (sqlc.narg(status)::text IS NULL OR status = sqlc.narg(status))
ORDER BY updated_at DESC;

-- name: GetProject :one
SELECT id, user_id, name, description, status, created_at, updated_at
FROM projects
WHERE id = $1 AND user_id = $2;

-- name: CreateProject :one
INSERT INTO projects (user_id, name, description, status)
VALUES ($1, $2, $3, $4)
RETURNING id, user_id, name, description, status, created_at, updated_at;

-- name: UpdateProject :one
UPDATE projects
SET
    name = COALESCE(sqlc.narg(name), name),
    description = COALESCE(sqlc.narg(description), description),
    status = COALESCE(sqlc.narg(status), status),
    updated_at = NOW()
WHERE id = sqlc.arg(id) AND user_id = sqlc.arg(user_id)
RETURNING id, user_id, name, description, status, created_at, updated_at;

-- name: DeleteProject :exec
DELETE FROM projects
WHERE id = $1 AND user_id = $2;
