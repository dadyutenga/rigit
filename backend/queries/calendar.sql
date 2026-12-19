-- name: ListTasksInRange :many
SELECT id, user_id, project_id, title, description, status, priority, due_date, completed_at, created_at, updated_at, archived_at
FROM tasks
WHERE user_id = sqlc.arg(user_id)
  AND archived_at IS NULL
  AND due_date IS NOT NULL
  AND due_date >= sqlc.arg(start_date)
  AND due_date < sqlc.arg(end_date)
ORDER BY due_date ASC, title ASC;

-- name: ListOpenTasksForCalendar :many
SELECT id, user_id, project_id, title, description, status, priority, due_date, completed_at, created_at, updated_at, archived_at
FROM tasks
WHERE user_id = $1
  AND archived_at IS NULL
  AND due_date IS NOT NULL
ORDER BY due_date ASC, title ASC;

-- name: ListUntaggedTasks :many
SELECT id, title, priority, status, updated_at
FROM tasks
WHERE user_id = $1
  AND archived_at IS NULL
  AND status <> 'done'
  AND NOT EXISTS (SELECT 1 FROM task_tags tt WHERE tt.task_id = tasks.id)
ORDER BY updated_at DESC
LIMIT 8;

-- name: ListHighPriorityOpenTasks :many
SELECT id, user_id, project_id, title, description, status, priority, due_date, completed_at, created_at, updated_at, archived_at
FROM tasks
WHERE user_id = $1
  AND archived_at IS NULL
  AND status <> 'done'
  AND priority IN ('high', 'urgent')
ORDER BY
  CASE priority WHEN 'urgent' THEN 0 ELSE 1 END,
  due_date NULLS LAST,
  updated_at DESC
LIMIT 8;

-- name: ListRelatedKnowledge :many
SELECT DISTINCT k.id, k.user_id, k.project_id, k.type, k.title, k.content, k.source_url, k.is_pinned, k.created_at, k.updated_at, k.archived_at
FROM knowledge_items k
JOIN knowledge_item_tags kt ON kt.knowledge_item_id = k.id
WHERE k.user_id = sqlc.arg(user_id)
  AND k.archived_at IS NULL
  AND kt.tag_id IN (
    SELECT tag_id FROM task_tags WHERE task_id = sqlc.arg(task_id)
    UNION
    SELECT kit.tag_id FROM knowledge_item_tags kit WHERE kit.knowledge_item_id = sqlc.arg(knowledge_id)
  )
ORDER BY k.updated_at DESC
LIMIT 8;
