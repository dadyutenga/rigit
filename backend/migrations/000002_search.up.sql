ALTER TABLE tasks
    ADD COLUMN search_vector tsvector
    GENERATED ALWAYS AS (
        setweight(to_tsvector('english', coalesce(title, '')), 'A') ||
        setweight(to_tsvector('english', coalesce(description, '')), 'B')
    ) STORED;

ALTER TABLE knowledge_items
    ADD COLUMN search_vector tsvector
    GENERATED ALWAYS AS (
        setweight(to_tsvector('english', coalesce(title, '')), 'A') ||
        setweight(to_tsvector('english', coalesce(content, '')), 'B') ||
        setweight(to_tsvector('english', coalesce(source_url, '')), 'C')
    ) STORED;

CREATE INDEX idx_tasks_search ON tasks USING GIN (search_vector);
CREATE INDEX idx_knowledge_search ON knowledge_items USING GIN (search_vector);
CREATE INDEX idx_tasks_user_archived ON tasks(user_id, archived_at);
CREATE INDEX idx_knowledge_user_archived ON knowledge_items(user_id, archived_at);
CREATE INDEX idx_knowledge_user_pinned ON knowledge_items(user_id, is_pinned);
