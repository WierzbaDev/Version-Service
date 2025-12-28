CREATE TABLE IF NOT EXISTS app_versions (
    platform TEXT PRIMARY KEY,
    latest_version TEXT NOT NULL,
    min_supported_version TEXT NOT NULL,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
);