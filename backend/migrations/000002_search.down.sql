DROP INDEX IF EXISTS idx_knowledge_user_pinned;
DROP INDEX IF EXISTS idx_knowledge_user_archived;
DROP INDEX IF EXISTS idx_tasks_user_archived;
DROP INDEX IF EXISTS idx_knowledge_search;
DROP INDEX IF EXISTS idx_tasks_search;
ALTER TABLE knowledge_items DROP COLUMN IF EXISTS search_vector;
ALTER TABLE tasks DROP COLUMN IF EXISTS search_vector;
