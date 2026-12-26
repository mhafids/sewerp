CREATE TABLE IF NOT EXISTS fulfillment.biteship_settings (
    id SMALLINT PRIMARY KEY DEFAULT 1 CHECK (id = 1),
    settings_enc TEXT NOT NULL DEFAULT '',
    encrypted_dek TEXT NOT NULL DEFAULT '',
    kek_version SMALLINT NOT NULL DEFAULT 1,
    updated_by_user_id UUID NULL,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

INSERT INTO iam.endpoint_permissions (id, method, path_pattern, permission_code, is_public) VALUES
    (gen_random_uuid(), 'PUT', '/api/v1/fulfillment/biteship/settings', 'api.fulfillment.courier.write', FALSE)
ON CONFLICT (method, path_pattern) DO NOTHING;
