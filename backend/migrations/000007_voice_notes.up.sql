CREATE UNIQUE INDEX IF NOT EXISTS idx_file_links_file_knowledge
    ON file_links (file_id, knowledge_item_id)
    WHERE knowledge_item_id IS NOT NULL;
