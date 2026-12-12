CREATE TABLE integration_settings (
    service VARCHAR(32) PRIMARY KEY,
    sealed TEXT NOT NULL
);
CREATE TABLE form_email_rules (
    id VARCHAR(36) PRIMARY KEY,
    form_id VARCHAR(36) NOT NULL,
    kind VARCHAR(16) NOT NULL,
    destination VARCHAR(320) NOT NULL,
    UNIQUE (form_id, kind),
    FOREIGN KEY (form_id) REFERENCES forms(id) ON DELETE CASCADE
);
CREATE TABLE form_email_queue (
    submission_id VARCHAR(36) NOT NULL,
    rule_id VARCHAR(36) NOT NULL,
    attempts INTEGER NOT NULL DEFAULT 0,
    due_at BIGINT NOT NULL,
    PRIMARY KEY (submission_id, rule_id),
    FOREIGN KEY (submission_id) REFERENCES form_submissions(id) ON DELETE CASCADE,
    FOREIGN KEY (rule_id) REFERENCES form_email_rules(id) ON DELETE CASCADE
);
CREATE INDEX idx_form_email_due ON form_email_queue(due_at);
