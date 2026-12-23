CREATE SCHEMA IF NOT EXISTS supporting;

-- 1. Company / website settings (singleton row id = 1).
CREATE TABLE IF NOT EXISTS supporting.site_settings (
    id SMALLINT PRIMARY KEY DEFAULT 1 CHECK (id = 1),
    company_name VARCHAR(150) NOT NULL DEFAULT '',
    legal_name VARCHAR(200) NOT NULL DEFAULT '',
    tax_id VARCHAR(60) NOT NULL DEFAULT '',
    phone VARCHAR(40) NOT NULL DEFAULT '',
    whatsapp VARCHAR(40) NOT NULL DEFAULT '',
    email VARCHAR(150) NOT NULL DEFAULT '',
    website VARCHAR(200) NOT NULL DEFAULT '',
    address_street TEXT NOT NULL DEFAULT '',
    address_city VARCHAR(100) NOT NULL DEFAULT '',
    address_province VARCHAR(100) NOT NULL DEFAULT '',
    address_postal_code VARCHAR(10) NOT NULL DEFAULT '',
    document_footer_note TEXT NOT NULL DEFAULT '',
    signer_name VARCHAR(150) NOT NULL DEFAULT '',
    signer_title VARCHAR(150) NOT NULL DEFAULT '',
    updated_by_user_id UUID NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- 2. Multiple bank accounts shown on invoices.
CREATE TABLE IF NOT EXISTS supporting.site_bank_accounts (
    id UUID PRIMARY KEY,
    bank_name VARCHAR(100) NOT NULL,
    account_number VARCHAR(60) NOT NULL,
    account_holder VARCHAR(150) NOT NULL,
    sort_order INT NOT NULL DEFAULT 0,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_site_bank_accounts_sort
    ON supporting.site_bank_accounts(sort_order, created_at);

-- 3. Company logos (square + wide), stored encrypted in object storage.
CREATE TABLE IF NOT EXISTS supporting.site_logos (
    variant VARCHAR(20) PRIMARY KEY CHECK (variant IN ('square', 'wide')),
    storage_provider VARCHAR(20) NOT NULL,
    storage_key TEXT NOT NULL,
    file_name VARCHAR(255) NOT NULL,
    mime_type VARCHAR(50) NOT NULL,
    size_bytes BIGINT NOT NULL,
    width INT NULL,
    height INT NULL,
    sha256_checksum VARCHAR(64) NOT NULL,
    encrypted_dek TEXT NOT NULL,
    kek_version SMALLINT NOT NULL DEFAULT 1,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- 4. Seed current company profile so existing documents keep working.
INSERT INTO supporting.site_settings (
    id, company_name, address_street, address_city, address_province,
    address_postal_code, phone
) VALUES (
    1, 'SewERP Konveksi Indonesia', 'Jl. Contoh Alamat No. 10', 'Bandung',
    'Jawa Barat', '40111', '0812-0000-0000'
) ON CONFLICT (id) DO NOTHING;

INSERT INTO supporting.site_bank_accounts (
    id, bank_name, account_number, account_holder, sort_order, is_active
)
SELECT
    gen_random_uuid(), 'BCA Cabang Bandung', '123-456-7890',
    'SewERP Konveksi Indonesia', 0, TRUE
WHERE NOT EXISTS (SELECT 1 FROM supporting.site_bank_accounts);

-- 5. Permissions.
INSERT INTO iam.permissions (id, code, name, kind) VALUES
    (gen_random_uuid(), 'menu.settings_website', 'Pengaturan Website', 'menu'),
    (gen_random_uuid(), 'api.supporting.settings.read', 'Baca Pengaturan Website', 'api'),
    (gen_random_uuid(), 'api.supporting.settings.write', 'Tulis Pengaturan Website', 'api')
ON CONFLICT (code) DO NOTHING;

-- Admin role gets the new menu + API permissions (owner is wildcard).
INSERT INTO iam.role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM iam.roles r
CROSS JOIN iam.permissions p
WHERE r.slug = 'admin'
  AND p.code IN (
      'menu.settings_website',
      'api.supporting.settings.read',
      'api.supporting.settings.write'
  )
ON CONFLICT DO NOTHING;

-- 6. Sidebar menu under Administrasi.
INSERT INTO iam.menus (
    id, section_id, key, label, mobile_label, href, icon, sort_order, is_active, permission_id
) VALUES (
    gen_random_uuid(),
    (SELECT id FROM iam.menu_sections WHERE key = 'admin'),
    'settings-website',
    'Pengaturan Website',
    'Pengaturan',
    '/settings/website',
    'settings',
    3,
    TRUE,
    (SELECT id FROM iam.permissions WHERE code = 'menu.settings_website')
)
ON CONFLICT (key) DO NOTHING;

-- 7. Endpoint policies.
INSERT INTO iam.endpoint_permissions (id, method, path_pattern, is_public) VALUES
    (gen_random_uuid(), 'GET', '/api/v1/supporting/site-settings/public', TRUE),
    (gen_random_uuid(), 'GET', '/api/v1/supporting/site-settings/logo/:variant', TRUE)
ON CONFLICT (method, path_pattern) DO NOTHING;

INSERT INTO iam.endpoint_permissions (id, method, path_pattern, permission_code, is_public) VALUES
    (gen_random_uuid(), 'GET', '/api/v1/supporting/site-settings/', 'api.supporting.settings.read', FALSE),
    (gen_random_uuid(), 'PUT', '/api/v1/supporting/site-settings/', 'api.supporting.settings.write', FALSE),
    (gen_random_uuid(), 'POST', '/api/v1/supporting/site-settings/logo/:variant', 'api.supporting.settings.write', FALSE),
    (gen_random_uuid(), 'DELETE', '/api/v1/supporting/site-settings/logo/:variant', 'api.supporting.settings.write', FALSE)
ON CONFLICT (method, path_pattern) DO NOTHING;
