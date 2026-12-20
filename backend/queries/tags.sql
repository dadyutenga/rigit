-- name: ListTags :many
SELECT id, user_id, name, created_at
FROM tags
WHERE user_id = $1
ORDER BY name ASC;

-- name: GetTag :one
SELECT id, user_id, name, created_at
FROM tags
WHERE id = $1 AND user_id = $2;

-- name: GetTagByName :one
SELECT id, user_id, name, created_at
FROM tags
WHERE user_id = $1 AND name = $2;

-- name: CreateTag :one
INSERT INTO tags (user_id, name)
VALUES ($1, $2)
RETURNING id, user_id, name, created_at;

-- name: DeleteTag :exec
DELETE FROM tags
WHERE id = $1 AND user_id = $2;

-- name: ListTagsForTask :many
SELECT t.id, t.user_id, t.name, t.created_at
FROM tags t
JOIN task_tags tt ON tt.tag_id = t.id
WHERE tt.task_id = $1 AND t.user_id = $2
ORDER BY t.name;

-- name: ListTagsForKnowledge :many
SELECT t.id, t.user_id, t.name, t.created_at
FROM tags t
JOIN knowledge_item_tags kt ON kt.tag_id = t.id
WHERE kt.knowledge_item_id = $1 AND t.user_id = $2
ORDER BY t.name;

-- name: ListTagsForKnowledgeIDs :many
SELECT kt.knowledge_item_id, t.id, t.user_id, t.name, t.created_at
FROM tags t
JOIN knowledge_item_tags kt ON kt.tag_id = t.id
WHERE t.user_id = sqlc.arg(user_id)
  AND kt.knowledge_item_id = ANY(sqlc.arg(knowledge_ids)::uuid[])
ORDER BY t.name;

-- name: ListTagsForTaskIDs :many
SELECT tt.task_id, t.id, t.user_id, t.name, t.created_at
FROM tags t
JOIN task_tags tt ON tt.tag_id = t.id
WHERE t.user_id = sqlc.arg(user_id)
  AND tt.task_id = ANY(sqlc.arg(task_ids)::uuid[])
ORDER BY t.name;

-- name: DeleteTaskTags :exec
DELETE FROM task_tags
WHERE task_id = $1;

-- name: AddTaskTag :exec
INSERT INTO task_tags (task_id, tag_id)
VALUES ($1, $2);

-- name: DeleteKnowledgeTags :exec
DELETE FROM knowledge_item_tags
WHERE knowledge_item_id = $1;

-- name: AddKnowledgeTag :exec
INSERT INTO knowledge_item_tags (knowledge_item_id, tag_id)
VALUES ($1, $2);
