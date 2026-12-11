ALTER TABLE post_templates ADD COLUMN kind VARCHAR(4) NOT NULL DEFAULT 'post' CHECK (kind IN ('post', 'page'));
