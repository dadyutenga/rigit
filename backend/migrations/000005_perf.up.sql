CREATE EXTENSION IF NOT EXISTS pg_trgm;

CREATE INDEX IF NOT EXISTS idx_knowledge_user_list
    ON knowledge_items (user_id, is_pinned DESC, updated_at DESC)
    WHERE archived_at IS NULL AND deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_knowledge_user_created
    ON knowledge_items (user_id, created_at DESC);

CREATE INDEX IF NOT EXISTS idx_knowledge_title_trgm
    ON knowledge_items USING GIN (title gin_trgm_ops);

CREATE INDEX IF NOT EXISTS idx_tasks_title_trgm
    ON tasks USING GIN (title gin_trgm_ops);

CREATE INDEX IF NOT EXISTS idx_files_name_trgm
    ON files USING GIN (name gin_trgm_ops);

CREATE INDEX IF NOT EXISTS idx_knowledge_item_tags_item
    ON knowledge_item_tags (knowledge_item_id);

CREATE INDEX IF NOT EXISTS idx_task_tags_task
    ON task_tags (task_id);
