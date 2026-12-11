ALTER TABLE settings ADD COLUMN multilingual_enabled INTEGER NOT NULL DEFAULT 0;
ALTER TABLE settings ADD COLUMN locale_profiles LONGTEXT;
