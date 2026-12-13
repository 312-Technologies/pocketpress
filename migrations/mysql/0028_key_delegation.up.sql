ALTER TABLE api_keys ADD COLUMN parent_id VARCHAR(36), ADD CONSTRAINT api_key_parent FOREIGN KEY (parent_id) REFERENCES api_keys(id) ON DELETE CASCADE;
