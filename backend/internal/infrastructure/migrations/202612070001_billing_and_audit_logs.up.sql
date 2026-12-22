CREATE SCHEMA IF NOT EXISTS ordering;
CREATE SCHEMA IF NOT EXISTS billing;
CREATE SCHEMA IF NOT EXISTS supporting;

-- 1. Minimal ordering.orders table (aligned with 004-erd-database.md & BillingOrderSummary)
CREATE TABLE IF NOT EXISTS ordering.orders (
    id UUID PRIMARY KEY,
    order_number VARCHAR(16) NOT NULL UNIQUE,
    customer_id UUID NOT NULL REFERENCES crm.customers(id) ON DELETE RESTRICT,
    customer_name_snapshot VARCHAR(150) NOT NULL,
    status VARCHAR(30) NOT NULL DEFAULT 'confirmed',
    payment_status VARCHAR(20) NOT NULL DEFAULT 'unpaid' CHECK (payment_status IN ('unpaid', 'partial', 'paid', 'refunded')),
    total_amount BIGINT NOT NULL CHECK (total_amount >= 0),
    dp_target_amount BIGINT NOT NULL DEFAULT 0 CHECK (dp_target_amount >= 0),
    paid_amount BIGINT NOT NULL DEFAULT 0 CHECK (paid_amount >= 0),
    deadline DATE NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ NULL
);

CREATE INDEX IF NOT EXISTS idx_ord_orders_customer ON ordering.orders(customer_id);
CREATE INDEX IF NOT EXISTS idx_ord_orders_payment_status ON ordering.orders(payment_status) WHERE deleted_at IS NULL;

-- 2. billing.payment_gateways
CREATE TABLE IF NOT EXISTS billing.payment_gateways (
    id UUID PRIMARY KEY,
    name VARCHAR(120) NOT NULL,
    provider VARCHAR(60) NOT NULL,
    channel_type VARCHAR(30) NOT NULL CHECK (channel_type IN ('virtual_account', 'ewallet', 'qris', 'bank_transfer', 'retail_outlet', 'credit_card')),
    status VARCHAR(20) NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'inactive')),
    environment VARCHAR(20) NOT NULL DEFAULT 'sandbox' CHECK (environment IN ('sandbox', 'production')),
    is_prod_ready BOOLEAN NOT NULL DEFAULT false,
    requires_api_replacement BOOLEAN NOT NULL DEFAULT false,
    logo_url TEXT NULL,
    description TEXT NULL,
    fee_type VARCHAR(20) NOT NULL DEFAULT 'none' CHECK (fee_type IN ('none', 'flat', 'percentage', 'mixed')),
    fee_flat BIGINT NULL CHECK (fee_flat >= 0),
    fee_percent NUMERIC(6,3) NULL CHECK (fee_percent >= 0),
    fee_bearer VARCHAR(20) NULL CHECK (fee_bearer IS NULL OR fee_bearer IN ('customer', 'merchant')),
    settlement_days INT NULL,
    settlement_sla VARCHAR(100) NULL,
    min_amount BIGINT NULL,
    max_amount BIGINT NULL,
    instructions TEXT NULL,
    method_type_code VARCHAR(30) NULL,
    api_key_enc TEXT NOT NULL DEFAULT '',
    api_secret_enc TEXT NOT NULL DEFAULT '',
    webhook_secret_enc TEXT NOT NULL DEFAULT '',
    encrypted_dek TEXT NOT NULL,
    kek_version SMALLINT NOT NULL DEFAULT 1,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_bil_gw_filters ON billing.payment_gateways(status, channel_type, fee_type, environment, name ASC);

-- 3. billing.payments
CREATE TABLE IF NOT EXISTS billing.payments (
    id UUID PRIMARY KEY,
    order_id UUID NOT NULL REFERENCES ordering.orders(id) ON DELETE RESTRICT,
    amount BIGINT NOT NULL CHECK (amount > 0),
    gross_amount BIGINT NOT NULL CHECK (gross_amount > 0),
    gateway_fee BIGINT NOT NULL DEFAULT 0 CHECK (gateway_fee >= 0),
    net_amount BIGINT NOT NULL CHECK (net_amount >= 0),
    payment_method VARCHAR(30) NOT NULL CHECK (payment_method IN ('manual_transfer', 'bank_transfer', 'cash', 'qris')),
    status VARCHAR(20) NOT NULL DEFAULT 'recorded' CHECK (status IN ('recorded', 'verified', 'voided')),
    reference_number_enc TEXT NOT NULL DEFAULT '',
    reference_number_blind_index TEXT NOT NULL DEFAULT '',
    payment_date DATE NOT NULL,
    proof_file_path_enc TEXT NOT NULL DEFAULT '',
    proof_asset_id UUID NULL REFERENCES supporting.assets(id) ON DELETE RESTRICT,
    recorded_by_user_id UUID NOT NULL,
    verified_by_user_id UUID NULL,
    verified_at TIMESTAMPTZ NULL,
    void_reason TEXT NULL,
    voided_by_user_id UUID NULL,
    voided_at TIMESTAMPTZ NULL,
    is_voided BOOLEAN NOT NULL DEFAULT false,
    gateway_name VARCHAR(100) NULL,
    qris_payment_id VARCHAR(120) NULL UNIQUE,
    qris_method_code VARCHAR(30) NULL,
    payment_link_url_enc TEXT NOT NULL DEFAULT '',
    qris_status VARCHAR(20) NULL CHECK (qris_status IS NULL OR qris_status IN ('pending', 'paid', 'expired', 'cancelled')),
    expires_at TIMESTAMPTZ NULL,
    webhook_raw_payload_enc TEXT NOT NULL DEFAULT '',
    encrypted_dek TEXT NOT NULL,
    kek_version SMALLINT NOT NULL DEFAULT 1,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_bil_pay_order ON billing.payments(order_id);
CREATE INDEX IF NOT EXISTS idx_bil_pay_filters ON billing.payments(status, payment_method, payment_date DESC, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_bil_pay_active_order ON billing.payments(order_id, amount) WHERE is_voided = false;
CREATE INDEX IF NOT EXISTS idx_bil_pay_ref_blind ON billing.payments(reference_number_blind_index) WHERE reference_number_blind_index <> '';

-- 4. billing.payment_voids
CREATE TABLE IF NOT EXISTS billing.payment_voids (
    id UUID PRIMARY KEY,
    payment_id UUID NOT NULL UNIQUE REFERENCES billing.payments(id) ON DELETE RESTRICT,
    voided_by_user_id UUID NOT NULL,
    reason TEXT NOT NULL,
    voided_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- 5. supporting.audit_logs
CREATE TABLE IF NOT EXISTS supporting.audit_logs (
    id UUID PRIMARY KEY,
    domain VARCHAR(80) NOT NULL,
    event VARCHAR(80) NOT NULL,
    order_id VARCHAR(120) NOT NULL,
    payment_method_type_code VARCHAR(30) NULL,
    amount BIGINT NULL,
    fee BIGINT NULL,
    net_amount BIGINT NULL,
    status VARCHAR(40) NULL,
    masked_payment_id VARCHAR(120) NULL,
    masked_link_url VARCHAR(255) NULL,
    actor_user_id VARCHAR(100) NULL,
    redacted_preview JSONB NULL,
    client_encrypted_envelope JSONB NULL,
    server_payload_enc TEXT NOT NULL,
    encrypted_dek TEXT NOT NULL,
    kek_version SMALLINT NOT NULL DEFAULT 1,
    ip_address VARCHAR(45) NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_sup_audit_domain_event ON supporting.audit_logs(domain, event, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_sup_audit_order ON supporting.audit_logs(order_id, created_at DESC);
