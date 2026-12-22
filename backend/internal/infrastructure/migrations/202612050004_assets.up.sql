CREATE TABLE supporting.asset_upload_keys (
    id UUID PRIMARY KEY,
    key_hash TEXT NOT NULL UNIQUE,
    purpose VARCHAR(40) NOT NULL CHECK (purpose IN ('price_list_mockup', 'design', 'payment_proof', 'qc_defect')),
    declared_file_name VARCHAR(255) NOT NULL,
    declared_mime_type VARCHAR(100) NOT NULL,
    declared_size_bytes BIGINT NOT NULL CHECK (declared_size_bytes > 0),
    status VARCHAR(20) NOT NULL CHECK (status IN ('pending', 'used', 'expired')),
    expires_at TIMESTAMPTZ NOT NULL,
    used_at TIMESTAMPTZ NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_supporting_upload_keys_expires ON supporting.asset_upload_keys(expires_at) WHERE status = 'pending';
CREATE INDEX idx_supporting_upload_keys_status ON supporting.asset_upload_keys(status, purpose);

CREATE TABLE supporting.assets (
    id UUID PRIMARY KEY,
    code VARCHAR(32) NOT NULL UNIQUE,
    purpose VARCHAR(40) NOT NULL CHECK (purpose IN ('price_list_mockup', 'design', 'payment_proof', 'qc_defect')),
    storage_provider VARCHAR(20) NOT NULL CHECK (storage_provider IN ('local', 'minio', 's3', 'gdrive', 'onedrive')),
    storage_key TEXT NOT NULL,
    file_name VARCHAR(255) NOT NULL,
    original_name_enc TEXT NOT NULL,
    mime_type VARCHAR(100) NOT NULL CHECK (mime_type IN ('image/webp', 'application/pdf')),
    size_bytes BIGINT NOT NULL CHECK (size_bytes > 0),
    width INT NULL,
    height INT NULL,
    sha256_checksum CHAR(64) NOT NULL,
    encrypted_dek TEXT NOT NULL,
    kek_version SMALLINT NOT NULL DEFAULT 1,
    upload_key_id UUID NOT NULL REFERENCES supporting.asset_upload_keys(id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ NULL
);

CREATE INDEX idx_supporting_assets_filters ON supporting.assets(purpose, mime_type, storage_provider, created_at DESC) WHERE deleted_at IS NULL;
CREATE INDEX idx_supporting_assets_checksum ON supporting.assets(sha256_checksum) WHERE deleted_at IS NULL;
CREATE INDEX idx_supporting_assets_filename_fts ON supporting.assets USING GIN (to_tsvector('simple', file_name)) WHERE deleted_at IS NULL;
CREATE INDEX idx_supporting_assets_filename_trgm ON supporting.assets USING GIN (LOWER(file_name) gin_trgm_ops) WHERE deleted_at IS NULL;
CREATE INDEX idx_supporting_assets_code_trgm ON supporting.assets USING GIN (LOWER(code) gin_trgm_ops) WHERE deleted_at IS NULL;

CREATE TABLE supporting.asset_access_links (
    id UUID PRIMARY KEY,
    asset_id UUID NOT NULL REFERENCES supporting.assets(id) ON DELETE CASCADE,
    token_hash TEXT NOT NULL UNIQUE,
    action VARCHAR(16) NOT NULL CHECK (action IN ('view', 'download')),
    expires_at TIMESTAMPTZ NOT NULL,
    access_window_seconds INT NOT NULL CHECK (access_window_seconds > 0),
    first_accessed_at TIMESTAMPTZ NULL,
    effective_expires_at TIMESTAMPTZ NULL,
    access_count INT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_supporting_aal_asset_action ON supporting.asset_access_links(asset_id, action);
CREATE INDEX idx_supporting_aal_expires ON supporting.asset_access_links(expires_at);
