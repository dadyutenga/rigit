-- name: SearchTasks :many
SELECT id, title, description, status, updated_at
FROM tasks
WHERE user_id = sqlc.arg(user_id)
  AND archived_at IS NULL
  AND deleted_at IS NULL
  AND (
    search_vector @@ plainto_tsquery('english', sqlc.arg(query))
    OR title ILIKE '%' || sqlc.arg(query) || '%'
  )
  AND (
    sqlc.narg(tag_id)::uuid IS NULL
    OR EXISTS (
      SELECT 1 FROM task_tags tt
      WHERE tt.task_id = tasks.id AND tt.tag_id = sqlc.narg(tag_id)
    )
  )
ORDER BY updated_at DESC
LIMIT 50;

-- name: SearchKnowledge :many
SELECT id, type, title, coalesce(left(content, 240), '') AS content, source_url, updated_at
FROM knowledge_items
WHERE user_id = sqlc.arg(user_id)
  AND archived_at IS NULL
  AND deleted_at IS NULL
  AND (sqlc.narg(type)::text IS NULL OR type = sqlc.narg(type))
  AND (
    search_vector @@ plainto_tsquery('english', sqlc.arg(query))
    OR title ILIKE '%' || sqlc.arg(query) || '%'
    OR coalesce(source_url, '') ILIKE '%' || sqlc.arg(query) || '%'
  )
  AND (
    sqlc.narg(tag_id)::uuid IS NULL
    OR EXISTS (
      SELECT 1 FROM knowledge_item_tags kt
      WHERE kt.knowledge_item_id = knowledge_items.id AND kt.tag_id = sqlc.narg(tag_id)
    )
  )
ORDER BY updated_at DESC
LIMIT 50;

-- name: SearchProjects :many
SELECT id, name, description, status, updated_at
FROM projects
WHERE user_id = sqlc.arg(user_id)
  AND status <> 'archived'
  AND (
    name ILIKE '%' || sqlc.arg(query) || '%'
    OR coalesce(description, '') ILIKE '%' || sqlc.arg(query) || '%'
  )
ORDER BY updated_at DESC
LIMIT 20;

-- name: RecentKnowledge :many
SELECT id, user_id, project_id, type, title, coalesce(left(content, 240), '') AS content, source_url, is_pinned, created_at, updated_at, archived_at,
       folder_id, category, is_favorite, cover_file_id
FROM knowledge_items
WHERE user_id = $1 AND archived_at IS NULL AND deleted_at IS NULL
ORDER BY updated_at DESC
LIMIT 8;

-- name: ListAllTasksForExport :many
SELECT id, user_id, project_id, title, description, status, priority, due_date, completed_at, created_at, updated_at, archived_at
FROM tasks
WHERE user_id = $1
ORDER BY created_at ASC;

-- name: ListAllKnowledgeForExport :many
SELECT id, user_id, project_id, type, title, content, source_url, is_pinned, created_at, updated_at, archived_at,
       folder_id, category, is_favorite, cover_file_id
FROM knowledge_items
WHERE user_id = $1 AND deleted_at IS NULL
ORDER BY created_at ASC;

-- name: ListAllProjectsForExport :many
SELECT id, user_id, name, description, status, created_at, updated_at
FROM projects
WHERE user_id = $1
ORDER BY created_at ASC;
