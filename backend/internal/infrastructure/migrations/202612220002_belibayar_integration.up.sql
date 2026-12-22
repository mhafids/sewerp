-- Belibayar Direct API integration: generalize payment gateway columns,
-- add operational ledger tables and IAM policies.

ALTER TABLE billing.payments
    RENAME COLUMN qris_payment_id TO gateway_reference;
ALTER TABLE billing.payments
    RENAME COLUMN qris_status TO gateway_status;
ALTER TABLE billing.payments
    RENAME COLUMN qris_method_code TO gateway_method_code;

ALTER TABLE billing.payments
    ALTER COLUMN gateway_reference TYPE VARCHAR(255);

ALTER TABLE billing.payments
    DROP CONSTRAINT IF EXISTS payments_qris_status_check;
ALTER TABLE billing.payments
    ADD CONSTRAINT payments_gateway_status_check
        CHECK (gateway_status IS NULL OR gateway_status IN ('pending', 'paid', 'expired', 'cancelled'));

ALTER TABLE billing.payments
    DROP CONSTRAINT IF EXISTS payments_payment_method_check;
ALTER TABLE billing.payments
    ADD CONSTRAINT payments_payment_method_check
        CHECK (payment_method IN (
            'manual_transfer', 'bank_transfer', 'cash', 'qris',
            'virtual_account', 'ewallet', 'retail_outlet', 'credit_card'
        ));

ALTER TABLE billing.payments
    ADD COLUMN IF NOT EXISTS gateway_id UUID NULL REFERENCES billing.payment_gateways(id) ON DELETE SET NULL,
    ADD COLUMN IF NOT EXISTS gateway_transaction_id VARCHAR(64) NULL,
    ADD COLUMN IF NOT EXISTS qr_content_enc TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS qr_url TEXT NOT NULL DEFAULT '';
-- payment_code_enc/payment_code_type and payment_link_url_enc are reused for
-- Belibayar VA/retail codes, e-wallet/card payment URLs and QR references.

CREATE INDEX IF NOT EXISTS idx_bil_pay_gateway_ref ON billing.payments(gateway_reference) WHERE gateway_reference IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_bil_pay_gateway_tx ON billing.payments(gateway_transaction_id) WHERE gateway_transaction_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_bil_pay_gateway ON billing.payments(gateway_id) WHERE gateway_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_bil_pay_active_gateway_order ON billing.payments(order_id, gateway_status)
    WHERE is_voided = false AND gateway_status = 'pending';

-- Unified Belibayar activity log (order payments, static QRIS payments,
-- payment links, withdrawals, inquiries and sandbox simulations).
CREATE TABLE IF NOT EXISTS billing.belibayar_transactions (
    id UUID PRIMARY KEY,
    kind VARCHAR(30) NOT NULL CHECK (kind IN (
        'payment', 'static_qris_payment', 'payment_link', 'withdrawal', 'withdrawal_inquiry', 'sandbox_simulation'
    )),
    reference VARCHAR(255) NOT NULL,
    provider_id VARCHAR(120) NOT NULL DEFAULT '',
    payment_id UUID NULL REFERENCES billing.payments(id) ON DELETE SET NULL,
    order_id UUID NULL,
    payment_method VARCHAR(30) NOT NULL DEFAULT '',
    payment_channel VARCHAR(30) NOT NULL DEFAULT '',
    status VARCHAR(30) NOT NULL DEFAULT '',
    amount BIGINT NOT NULL DEFAULT 0,
    base_amount BIGINT NOT NULL DEFAULT 0,
    customer_fee BIGINT NOT NULL DEFAULT 0,
    provider_fee BIGINT NOT NULL DEFAULT 0,
    fee_bearer VARCHAR(20) NOT NULL DEFAULT '',
    net_credit BIGINT NOT NULL DEFAULT 0,
    currency VARCHAR(10) NOT NULL DEFAULT 'IDR',
    customer_name VARCHAR(150) NOT NULL DEFAULT '',
    customer_email VARCHAR(200) NOT NULL DEFAULT '',
    customer_phone VARCHAR(40) NOT NULL DEFAULT '',
    payment_url TEXT NOT NULL DEFAULT '',
    qr_content TEXT NOT NULL DEFAULT '',
    qr_url TEXT NOT NULL DEFAULT '',
    va_number VARCHAR(120) NOT NULL DEFAULT '',
    static_qr_reference VARCHAR(120) NOT NULL DEFAULT '',
    static_qr_label VARCHAR(120) NOT NULL DEFAULT '',
    expires_at TIMESTAMPTZ NULL,
    paid_at TIMESTAMPTZ NULL,
    raw JSONB NOT NULL DEFAULT '{}'::jsonb,
    meta JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_bil_byr_tx_kind_created ON billing.belibayar_transactions(kind, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_bil_byr_tx_status ON billing.belibayar_transactions(status, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_bil_byr_tx_reference ON billing.belibayar_transactions(reference);
CREATE INDEX IF NOT EXISTS idx_bil_byr_tx_provider_id ON billing.belibayar_transactions(provider_id) WHERE provider_id <> '';
CREATE INDEX IF NOT EXISTS idx_bil_byr_tx_payment ON billing.belibayar_transactions(payment_id) WHERE payment_id IS NOT NULL;

-- Standalone payment links.
CREATE TABLE IF NOT EXISTS billing.belibayar_payment_links (
    id UUID PRIMARY KEY,
    reference VARCHAR(50) NOT NULL UNIQUE,
    link_id UUID NULL UNIQUE,
    payment_link_url TEXT NOT NULL DEFAULT '',
    amount BIGINT NOT NULL CHECK (amount > 0),
    base_amount BIGINT NOT NULL DEFAULT 0 CHECK (base_amount >= 0),
    customer_fee BIGINT NOT NULL DEFAULT 0 CHECK (customer_fee >= 0),
    currency VARCHAR(10) NOT NULL DEFAULT 'IDR',
    channels_allowed JSONB NOT NULL DEFAULT '[]'::jsonb,
    description TEXT NOT NULL DEFAULT '',
    customer_name VARCHAR(150) NOT NULL DEFAULT '',
    customer_email VARCHAR(200) NOT NULL DEFAULT '',
    customer_phone VARCHAR(40) NOT NULL DEFAULT '',
    expiry_minutes INT NOT NULL DEFAULT 1440,
    status VARCHAR(20) NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'selected', 'paid', 'expired', 'cancelled')),
    expires_at TIMESTAMPTZ NULL,
    paid_at TIMESTAMPTZ NULL,
    transaction_id VARCHAR(64) NOT NULL DEFAULT '',
    transaction_payload JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_by_user_id UUID NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_bil_byr_link_status ON billing.belibayar_payment_links(status, created_at DESC);

-- Static QRIS.
CREATE TABLE IF NOT EXISTS billing.belibayar_static_qris (
    id UUID PRIMARY KEY,
    reference VARCHAR(80) NOT NULL UNIQUE,
    merchant_reference VARCHAR(64) NULL UNIQUE,
    label VARCHAR(100) NOT NULL,
    qr_content TEXT NOT NULL DEFAULT '',
    status VARCHAR(20) NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'inactive')),
    deactivated_at TIMESTAMPTZ NULL,
    created_by_user_id UUID NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_bil_byr_sqr_status ON billing.belibayar_static_qris(status, created_at DESC);

-- Webhook idempotency ledger.
CREATE TABLE IF NOT EXISTS billing.belibayar_webhook_events (
    id UUID PRIMARY KEY,
    event_key VARCHAR(220) NOT NULL UNIQUE,
    event_type VARCHAR(40) NOT NULL DEFAULT '',
    reference VARCHAR(255) NOT NULL DEFAULT '',
    transaction_id VARCHAR(64) NOT NULL DEFAULT '',
    status VARCHAR(30) NOT NULL DEFAULT '',
    payload JSONB NOT NULL DEFAULT '{}'::jsonb,
    processed_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_bil_byr_wh_reference ON billing.belibayar_webhook_events(reference);

-- IAM: admin gets the risky billing void action too (owner is wildcard).
INSERT INTO iam.role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM iam.roles r
CROSS JOIN iam.permissions p
WHERE r.slug = 'admin'
  AND p.code = 'billing.payment.void'
ON CONFLICT DO NOTHING;

-- IAM: public Belibayar webhook.
INSERT INTO iam.endpoint_permissions (id, method, path_pattern, is_public)
VALUES (gen_random_uuid(), 'POST', '/api/v1/billing/belibayar/webhook', true)
ON CONFLICT (method, path_pattern) DO NOTHING;

-- IAM: Belibayar operational endpoints.
INSERT INTO iam.endpoint_permissions (id, method, path_pattern, permission_code, is_public) VALUES
  (gen_random_uuid(), 'GET',   '/api/v1/billing/belibayar/status',                      'api.billing.payment.read',  false),
  (gen_random_uuid(), 'GET',   '/api/v1/billing/belibayar/balance',                     'api.billing.payment.read',  false),
  (gen_random_uuid(), 'GET',   '/api/v1/billing/belibayar/channels',                    'api.billing.gateway.read',  false),
  (gen_random_uuid(), 'POST',  '/api/v1/billing/belibayar/gateways/sync',               'api.billing.gateway.write', false),
  (gen_random_uuid(), 'POST',  '/api/v1/billing/belibayar/payments',                    'api.billing.payment.write', false),
  (gen_random_uuid(), 'GET',   '/api/v1/billing/belibayar/payments/:id/status',         'api.billing.payment.read',  false),
  (gen_random_uuid(), 'POST',  '/api/v1/billing/belibayar/payments/:id/cancel',         'api.billing.payment.write', false),
  (gen_random_uuid(), 'POST',  '/api/v1/billing/belibayar/payments/:id/simulate',       'api.billing.payment.write', false),
  (gen_random_uuid(), 'GET',   '/api/v1/billing/belibayar/orders/:orderId/pending',     'api.billing.payment.read',  false),
  (gen_random_uuid(), 'GET',   '/api/v1/billing/belibayar/payment-links/',              'api.billing.payment.read',  false),
  (gen_random_uuid(), 'POST',  '/api/v1/billing/belibayar/payment-links/',              'api.billing.payment.write', false),
  (gen_random_uuid(), 'POST',  '/api/v1/billing/belibayar/payment-links/:id/status',    'api.billing.payment.read',  false),
  (gen_random_uuid(), 'POST',  '/api/v1/billing/belibayar/payment-links/:id/cancel',    'api.billing.payment.write', false),
  (gen_random_uuid(), 'GET',   '/api/v1/billing/belibayar/qris-static/',                'api.billing.payment.read',  false),
  (gen_random_uuid(), 'POST',  '/api/v1/billing/belibayar/qris-static/',                'api.billing.payment.write', false),
  (gen_random_uuid(), 'GET',   '/api/v1/billing/belibayar/qris-static/:id',             'api.billing.payment.read',  false),
  (gen_random_uuid(), 'POST',  '/api/v1/billing/belibayar/qris-static/:id/deactivate',  'api.billing.payment.write', false),
  (gen_random_uuid(), 'POST',  '/api/v1/billing/belibayar/qris-static/:id/simulate',    'api.billing.payment.write', false),
  (gen_random_uuid(), 'GET',   '/api/v1/billing/belibayar/withdraw/banks',              'api.billing.payment.read',  false),
  (gen_random_uuid(), 'POST',  '/api/v1/billing/belibayar/withdraw/inquiry',            'api.billing.payment.write', false),
  (gen_random_uuid(), 'POST',  '/api/v1/billing/belibayar/withdraw',                    'api.billing.payment.write', false),
  (gen_random_uuid(), 'GET',   '/api/v1/billing/belibayar/withdraw/:reference/status',  'api.billing.payment.read',  false),
  (gen_random_uuid(), 'GET',   '/api/v1/billing/belibayar/transactions',                'api.billing.payment.read',  false),
  (gen_random_uuid(), 'PATCH', '/api/v1/billing/payment-gateways/:id/fee',              'api.billing.gateway.write', false)
ON CONFLICT (method, path_pattern) DO NOTHING;
