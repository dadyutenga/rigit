-- name: ListTasks :many
SELECT id, user_id, project_id, title, description, status, priority, due_date, completed_at, created_at, updated_at, archived_at
FROM tasks
WHERE user_id = sqlc.arg(user_id)
  AND (
    sqlc.arg(archived_only)::boolean = (archived_at IS NOT NULL)
  )
  AND (sqlc.narg(status)::text IS NULL OR status = sqlc.narg(status))
  AND (sqlc.narg(project_id)::uuid IS NULL OR project_id = sqlc.narg(project_id))
  AND (sqlc.narg(priority)::text IS NULL OR priority = sqlc.narg(priority))
  AND (
    sqlc.narg(tag_id)::uuid IS NULL
    OR EXISTS (
      SELECT 1 FROM task_tags tt
      WHERE tt.task_id = tasks.id AND tt.tag_id = sqlc.narg(tag_id)
    )
  )
  AND (
    sqlc.narg(due_on)::date IS NULL
    OR due_date = sqlc.narg(due_on)
  )
  AND (
    sqlc.narg(due_before)::date IS NULL
    OR (due_date IS NOT NULL AND due_date < sqlc.narg(due_before) AND status <> 'done')
  )
  AND (
    sqlc.narg(due_after)::date IS NULL
    OR (due_date IS NOT NULL AND due_date > sqlc.narg(due_after))
  )
ORDER BY
  CASE WHEN due_date IS NULL THEN 1 ELSE 0 END,
  due_date ASC,
  updated_at DESC;

-- name: GetTask :one
SELECT id, user_id, project_id, title, description, status, priority, due_date, completed_at, created_at, updated_at, archived_at
FROM tasks
WHERE id = $1 AND user_id = $2;

-- name: CreateTask :one
INSERT INTO tasks (user_id, project_id, title, description, status, priority, due_date)
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING id, user_id, project_id, title, description, status, priority, due_date, completed_at, created_at, updated_at, archived_at;

-- name: UpdateTask :one
UPDATE tasks
SET
    project_id = CASE WHEN sqlc.arg(set_project)::boolean THEN sqlc.narg(project_id) ELSE project_id END,
    title = COALESCE(sqlc.narg(title), title),
    description = CASE WHEN sqlc.arg(set_description)::boolean THEN sqlc.narg(description) ELSE description END,
    status = COALESCE(sqlc.narg(status), status),
    priority = COALESCE(sqlc.narg(priority), priority),
    due_date = CASE WHEN sqlc.arg(set_due_date)::boolean THEN sqlc.narg(due_date) ELSE due_date END,
    completed_at = CASE
        WHEN COALESCE(sqlc.narg(status), status) = 'done' AND completed_at IS NULL THEN NOW()
        WHEN COALESCE(sqlc.narg(status), status) <> 'done' THEN NULL
        ELSE completed_at
    END,
    archived_at = CASE
        WHEN sqlc.narg(archived)::boolean IS NULL THEN archived_at
        WHEN sqlc.narg(archived)::boolean THEN COALESCE(archived_at, NOW())
        ELSE NULL
    END,
    updated_at = NOW()
WHERE id = sqlc.arg(id) AND user_id = sqlc.arg(user_id)
RETURNING id, user_id, project_id, title, description, status, priority, due_date, completed_at, created_at, updated_at, archived_at;

-- name: ArchiveTask :one
UPDATE tasks
SET archived_at = COALESCE(archived_at, NOW()), updated_at = NOW()
WHERE id = $1 AND user_id = $2
RETURNING id, user_id, project_id, title, description, status, priority, due_date, completed_at, created_at, updated_at, archived_at;

-- name: RestoreTask :one
UPDATE tasks
SET archived_at = NULL, updated_at = NOW()
WHERE id = $1 AND user_id = $2
RETURNING id, user_id, project_id, title, description, status, priority, due_date, completed_at, created_at, updated_at, archived_at;

-- name: DeleteTask :exec
DELETE FROM tasks
WHERE id = $1 AND user_id = $2;

-- name: ListSubtasks :many
SELECT id, user_id, project_id, title, description, status, priority, due_date, completed_at, created_at, updated_at, archived_at
FROM tasks
WHERE user_id = $1
  AND parent_id = $2
  AND deleted_at IS NULL
  AND archived_at IS NULL
ORDER BY created_at ASC;
