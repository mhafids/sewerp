CREATE SCHEMA IF NOT EXISTS iam;

-- 1. Roles: dynamic, DB-driven. The single owner role is flagged with is_owner
--    instead of being matched by a hardcoded string in code.
CREATE TABLE IF NOT EXISTS iam.roles (
    id UUID PRIMARY KEY,
    slug VARCHAR(60) NOT NULL UNIQUE,
    name VARCHAR(100) NOT NULL,
    description TEXT NULL,
    is_owner BOOLEAN NOT NULL DEFAULT false,
    is_system BOOLEAN NOT NULL DEFAULT false,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE UNIQUE INDEX IF NOT EXISTS uq_iam_roles_single_owner ON iam.roles(is_owner) WHERE is_owner = true;

-- 2. Users: Google SSO identity only. No code, no roles column, no password.
--    PII is envelope-encrypted; google_sub/email use a blind index for lookup.
CREATE TABLE IF NOT EXISTS iam.users (
    id UUID PRIMARY KEY,
    google_sub_blind_index TEXT NOT NULL,
    email_blind_index TEXT NOT NULL,
    email_enc TEXT NOT NULL,
    full_name_enc TEXT NOT NULL,
    avatar_url_enc TEXT NOT NULL DEFAULT '',
    encrypted_dek TEXT NOT NULL,
    kek_version SMALLINT NOT NULL DEFAULT 1,
    status VARCHAR(20) NOT NULL DEFAULT 'pending'
        CHECK (status IN ('pending', 'active', 'rejected', 'suspended')),
    approved_by_user_id UUID NULL,
    approved_at TIMESTAMPTZ NULL,
    rejection_reason TEXT NULL,
    last_login_at TIMESTAMPTZ NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ NULL
);
CREATE UNIQUE INDEX IF NOT EXISTS uq_iam_users_google_sub ON iam.users(google_sub_blind_index) WHERE deleted_at IS NULL;
CREATE UNIQUE INDEX IF NOT EXISTS uq_iam_users_email ON iam.users(email_blind_index) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_iam_users_status ON iam.users(status) WHERE deleted_at IS NULL;

-- 3. Permissions catalog: menu visibility, action buttons, and API policies.
CREATE TABLE IF NOT EXISTS iam.permissions (
    id UUID PRIMARY KEY,
    code VARCHAR(120) NOT NULL UNIQUE,
    name VARCHAR(150) NOT NULL,
    description TEXT NULL,
    kind VARCHAR(10) NOT NULL CHECK (kind IN ('menu', 'action', 'api')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_iam_permissions_kind ON iam.permissions(kind);

-- 4. User <-> role membership (multi-role, union of permissions).
CREATE TABLE IF NOT EXISTS iam.user_roles (
    user_id UUID NOT NULL REFERENCES iam.users(id) ON DELETE CASCADE,
    role_id UUID NOT NULL REFERENCES iam.roles(id) ON DELETE RESTRICT,
    assigned_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (user_id, role_id)
);
CREATE INDEX IF NOT EXISTS idx_iam_user_roles_role ON iam.user_roles(role_id);

-- 5. Role <-> permission mapping.
CREATE TABLE IF NOT EXISTS iam.role_permissions (
    role_id UUID NOT NULL REFERENCES iam.roles(id) ON DELETE CASCADE,
    permission_id UUID NOT NULL REFERENCES iam.permissions(id) ON DELETE CASCADE,
    PRIMARY KEY (role_id, permission_id)
);
CREATE INDEX IF NOT EXISTS idx_iam_role_permissions_perm ON iam.role_permissions(permission_id);

-- 6. Sidebar sections and menus (navigation is filtered per user permission).
CREATE TABLE IF NOT EXISTS iam.menu_sections (
    id UUID PRIMARY KEY,
    key VARCHAR(60) NOT NULL UNIQUE,
    title VARCHAR(100) NULL,
    sort_order INT NOT NULL DEFAULT 0,
    is_active BOOLEAN NOT NULL DEFAULT true,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS iam.menus (
    id UUID PRIMARY KEY,
    section_id UUID NOT NULL REFERENCES iam.menu_sections(id) ON DELETE RESTRICT,
    key VARCHAR(60) NOT NULL UNIQUE,
    label VARCHAR(100) NOT NULL,
    mobile_label VARCHAR(100) NULL,
    href VARCHAR(200) NOT NULL,
    icon VARCHAR(60) NULL,
    sort_order INT NOT NULL DEFAULT 0,
    is_active BOOLEAN NOT NULL DEFAULT true,
    permission_id UUID NULL REFERENCES iam.permissions(id) ON DELETE RESTRICT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_iam_menus_section ON iam.menus(section_id, sort_order);

-- 7. Action buttons exposed by each menu.
CREATE TABLE IF NOT EXISTS iam.menu_actions (
    id UUID PRIMARY KEY,
    menu_id UUID NOT NULL REFERENCES iam.menus(id) ON DELETE CASCADE,
    key VARCHAR(80) NOT NULL,
    label VARCHAR(100) NOT NULL,
    sort_order INT NOT NULL DEFAULT 0,
    permission_id UUID NOT NULL REFERENCES iam.permissions(id) ON DELETE RESTRICT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (menu_id, key)
);

-- 8. Sessions: own access/refresh tokens are stored hash-only; the Google SSO
--    tokens are envelope-encrypted with a per-session DEK.
CREATE TABLE IF NOT EXISTS iam.sessions (
    id UUID PRIMARY KEY,
    user_id UUID NOT NULL REFERENCES iam.users(id) ON DELETE CASCADE,
    access_token_hash VARCHAR(64) NOT NULL UNIQUE,
    refresh_token_hash VARCHAR(64) NOT NULL UNIQUE,
    previous_refresh_hash VARCHAR(64) NULL,
    previous_refresh_expires_at TIMESTAMPTZ NULL,
    access_expires_at TIMESTAMPTZ NOT NULL,
    refresh_expires_at TIMESTAMPTZ NOT NULL,
    google_access_token_enc TEXT NOT NULL DEFAULT '',
    google_refresh_token_enc TEXT NOT NULL DEFAULT '',
    google_id_token_enc TEXT NOT NULL DEFAULT '',
    google_token_expires_at TIMESTAMPTZ NULL,
    encrypted_dek TEXT NOT NULL,
    kek_version SMALLINT NOT NULL DEFAULT 1,
    ip_address VARCHAR(45) NULL,
    user_agent TEXT NULL,
    last_used_at TIMESTAMPTZ NULL,
    revoked_at TIMESTAMPTZ NULL,
    revoked_reason VARCHAR(80) NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_iam_sessions_user ON iam.sessions(user_id);
CREATE INDEX IF NOT EXISTS idx_iam_sessions_refresh_expiry ON iam.sessions(refresh_expires_at);
CREATE INDEX IF NOT EXISTS idx_iam_sessions_previous_refresh ON iam.sessions(previous_refresh_hash) WHERE previous_refresh_hash IS NOT NULL;

-- 9. OAuth state + PKCE (single-use, short TTL). The PKCE verifier is encrypted.
CREATE TABLE IF NOT EXISTS iam.oauth_states (
    state_hash VARCHAR(64) PRIMARY KEY,
    code_verifier_enc TEXT NOT NULL,
    redirect_uri TEXT NOT NULL,
    return_to TEXT NULL,
    encrypted_dek TEXT NOT NULL,
    kek_version SMALLINT NOT NULL DEFAULT 1,
    expires_at TIMESTAMPTZ NOT NULL,
    consumed_at TIMESTAMPTZ NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_iam_oauth_states_expiry ON iam.oauth_states(expires_at);

-- 10. Endpoint authorization policy, matched by HTTP method + normalized path.
--     A route with no matching row is denied (fail-closed).
CREATE TABLE IF NOT EXISTS iam.endpoint_permissions (
    id UUID PRIMARY KEY,
    method VARCHAR(10) NOT NULL,
    path_pattern VARCHAR(300) NOT NULL,
    permission_code VARCHAR(120) NULL,
    is_public BOOLEAN NOT NULL DEFAULT false,
    description TEXT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (method, path_pattern)
);

-- 11. IAM audit trail (login, approval, role/menu changes).
CREATE TABLE IF NOT EXISTS iam.auth_events (
    id UUID PRIMARY KEY,
    actor_user_id UUID NULL,
    subject_user_id UUID NULL,
    event VARCHAR(80) NOT NULL,
    ip_address VARCHAR(45) NULL,
    user_agent TEXT NULL,
    metadata_enc TEXT NOT NULL DEFAULT '',
    encrypted_dek TEXT NULL,
    kek_version SMALLINT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_iam_auth_events_subject ON iam.auth_events(subject_user_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_iam_auth_events_event ON iam.auth_events(event, created_at DESC);
