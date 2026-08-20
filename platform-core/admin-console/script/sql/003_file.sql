-- 文件管理表

CREATE TABLE IF NOT EXISTS file_storage_configs (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(64) NOT NULL,
    provider VARCHAR(32) NOT NULL,
    bucket VARCHAR(128),
    endpoint VARCHAR(255),
    region VARCHAR(64),
    access_key VARCHAR(128),
    secret_key VARCHAR(255),
    default_storage SMALLINT DEFAULT 0,
    status SMALLINT DEFAULT 1,
    created_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS file_categories (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(64) NOT NULL,
    code VARCHAR(64) UNIQUE NOT NULL,
    parent_id BIGINT DEFAULT 0,
    sort INT DEFAULT 0,
    status SMALLINT DEFAULT 1,
    created_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS file_records (
    id BIGSERIAL PRIMARY KEY,
    original_name VARCHAR(255) NOT NULL,
    file_name VARCHAR(255) NOT NULL,
    file_path VARCHAR(500) NOT NULL,
    file_url VARCHAR(500),
    file_size BIGINT DEFAULT 0,
    mime_type VARCHAR(128),
    extension VARCHAR(32),
    category_id BIGINT,
    storage_config_id BIGINT,
    uploader_id BIGINT,
    usage_type VARCHAR(64),
    status SMALLINT DEFAULT 1,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_file_records_category_id ON file_records(category_id);
CREATE INDEX IF NOT EXISTS idx_file_records_uploader_id ON file_records(uploader_id);
CREATE INDEX IF NOT EXISTS idx_file_records_usage_type ON file_records(usage_type);
