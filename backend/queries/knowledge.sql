-- name: ListKnowledge :many
SELECT id, user_id, project_id, type, title,
       CASE WHEN sqlc.arg(summary)::boolean THEN left(content, 240) ELSE content END AS content,
       source_url, is_pinned, created_at, updated_at, archived_at,
       folder_id, category, is_favorite, cover_file_id
FROM knowledge_items
WHERE user_id = sqlc.arg(user_id)
  AND deleted_at IS NULL
  AND (
    sqlc.arg(archived_only)::boolean = (archived_at IS NOT NULL)
  )
  AND (sqlc.narg(type)::text IS NULL OR type = sqlc.narg(type))
  AND (sqlc.narg(project_id)::uuid IS NULL OR project_id = sqlc.narg(project_id))
  AND (sqlc.narg(folder_id)::uuid IS NULL OR folder_id = sqlc.narg(folder_id))
  AND (
    sqlc.narg(tag_id)::uuid IS NULL
    OR EXISTS (
      SELECT 1 FROM knowledge_item_tags kt
      WHERE kt.knowledge_item_id = knowledge_items.id AND kt.tag_id = sqlc.narg(tag_id)
    )
  )
ORDER BY is_pinned DESC, updated_at DESC
LIMIT sqlc.arg(page_limit) OFFSET sqlc.arg(page_offset);

-- name: GetKnowledge :one
SELECT id, user_id, project_id, type, title, content, source_url, is_pinned, created_at, updated_at, archived_at
FROM knowledge_items
WHERE id = $1 AND user_id = $2;

-- name: CreateKnowledge :one
INSERT INTO knowledge_items (user_id, project_id, type, title, content, source_url, is_pinned)
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING id, user_id, project_id, type, title, content, source_url, is_pinned, created_at, updated_at, archived_at;

-- name: UpdateKnowledge :one
UPDATE knowledge_items
SET
    project_id = CASE WHEN sqlc.arg(set_project)::boolean THEN sqlc.narg(project_id) ELSE project_id END,
    type = COALESCE(sqlc.narg(type), type),
    title = COALESCE(sqlc.narg(title), title),
    content = CASE WHEN sqlc.arg(set_content)::boolean THEN sqlc.narg(content) ELSE content END,
    source_url = CASE WHEN sqlc.arg(set_source_url)::boolean THEN sqlc.narg(source_url) ELSE source_url END,
    is_pinned = COALESCE(sqlc.narg(is_pinned), is_pinned),
    archived_at = CASE
        WHEN sqlc.narg(archived)::boolean IS NULL THEN archived_at
        WHEN sqlc.narg(archived)::boolean THEN COALESCE(archived_at, NOW())
        ELSE NULL
    END,
    updated_at = NOW()
WHERE id = sqlc.arg(id) AND user_id = sqlc.arg(user_id)
RETURNING id, user_id, project_id, type, title, content, source_url, is_pinned, created_at, updated_at, archived_at;

-- name: ArchiveKnowledge :one
UPDATE knowledge_items
SET archived_at = COALESCE(archived_at, NOW()), updated_at = NOW()
WHERE id = $1 AND user_id = $2
RETURNING id, user_id, project_id, type, title, content, source_url, is_pinned, created_at, updated_at, archived_at;

-- name: RestoreKnowledge :one
UPDATE knowledge_items
SET archived_at = NULL, updated_at = NOW()
WHERE id = $1 AND user_id = $2
RETURNING id, user_id, project_id, type, title, content, source_url, is_pinned, created_at, updated_at, archived_at;

-- name: DeleteKnowledge :exec
DELETE FROM knowledge_items
WHERE id = $1 AND user_id = $2;
