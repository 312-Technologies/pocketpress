CREATE TABLE analytics_settings (
    id INTEGER PRIMARY KEY,
    enabled INTEGER NOT NULL DEFAULT 0,
    origin VARCHAR(512) NOT NULL DEFAULT '',
    country_header INTEGER NOT NULL DEFAULT 0
);
INSERT INTO analytics_settings (id) VALUES (1);

CREATE TABLE analytics_views (
    event_key CHAR(32) PRIMARY KEY,
    viewed_at BIGINT NOT NULL,
    visitor CHAR(32) NOT NULL,
    origin VARCHAR(512) NOT NULL,
    page_path VARCHAR(512) NOT NULL,
    content_id VARCHAR(64) NOT NULL,
    referrer VARCHAR(253) NOT NULL,
    country VARCHAR(2) NOT NULL,
    device VARCHAR(20) NOT NULL,
    browser VARCHAR(24) NOT NULL,
    platform VARCHAR(24) NOT NULL
);
CREATE INDEX analytics_views_time ON analytics_views(viewed_at);
CREATE INDEX analytics_views_visit ON analytics_views(visitor, viewed_at);
