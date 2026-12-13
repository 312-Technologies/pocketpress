DELETE FROM api_keys WHERE parent_id IS NOT NULL;
ALTER TABLE api_keys DROP COLUMN parent_id;
