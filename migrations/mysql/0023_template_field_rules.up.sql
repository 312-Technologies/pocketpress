ALTER TABLE custom_field_groups ADD COLUMN template_id VARCHAR(36), ADD FOREIGN KEY (template_id) REFERENCES post_templates(id) ON DELETE CASCADE;
CREATE UNIQUE INDEX custom_field_groups_template ON custom_field_groups(template_id);
CREATE TABLE category_template_rules (
    category_id VARCHAR(36) PRIMARY KEY,
    template_id VARCHAR(36) NOT NULL,
    FOREIGN KEY (category_id) REFERENCES categories(id) ON DELETE CASCADE,
    FOREIGN KEY (template_id) REFERENCES post_templates(id) ON DELETE CASCADE
);
CREATE INDEX category_template_rules_template ON category_template_rules(template_id);
