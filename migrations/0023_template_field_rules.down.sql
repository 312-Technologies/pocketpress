-- A downgrade cannot represent scoped fields. Abort before making them global.
CREATE TEMP TABLE template_scope_guard (scoped INTEGER CHECK (scoped = 0));
INSERT INTO template_scope_guard SELECT COUNT(*) FROM custom_field_groups WHERE template_id IS NOT NULL;
DROP TABLE template_scope_guard;
DROP TABLE category_template_rules;
DROP INDEX custom_field_groups_template;
ALTER TABLE custom_field_groups DROP COLUMN template_id;
