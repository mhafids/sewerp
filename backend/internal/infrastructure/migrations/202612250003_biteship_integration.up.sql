-- Biteship integration: all payloads/settings are encrypted at rest; API key and webhook secret stay in env.

ALTER TABLE fulfillment.couriers DROP CONSTRAINT IF EXISTS couriers_type_check;
ALTER TABLE fulfillment.couriers ADD CONSTRAINT couriers_type_check
    CHECK (type IN ('regular', 'cargo', 'instant', 'rail', 'aggregator'));

ALTER TABLE fulfillment.courier_services
    ADD COLUMN IF NOT EXISTS integration_provider VARCHAR(30) NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS external_courier_code VARCHAR(60) NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS external_service_code VARCHAR(60) NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS external_status VARCHAR(20) NOT NULL DEFAULT 'unknown'
        CHECK (external_status IN ('unknown', 'active', 'inactive')),
    ADD COLUMN IF NOT EXISTS external_verified_at TIMESTAMPTZ NULL;

CREATE INDEX IF NOT EXISTS idx_ffl_courier_services_external
    ON fulfillment.courier_services(integration_provider, external_courier_code)
    WHERE deleted_at IS NULL;

-- Biteship aggregator master. No credential is stored here: key lives in env.
INSERT INTO fulfillment.couriers (
    id, code, name, type, status, logo_url, encrypted_dek, kek_version, created_at, updated_at
) VALUES (
    gen_random_uuid(), 'BITESHIP', 'Biteship', 'aggregator', 'active',
    '/logos/couriers/biteship.png', '', 1, NOW(), NOW()
) ON CONFLICT (code) DO NOTHING;

CREATE TABLE IF NOT EXISTS fulfillment.biteship_settings (
    id SMALLINT PRIMARY KEY DEFAULT 1 CHECK (id = 1),
    settings_enc TEXT NOT NULL DEFAULT '',
    encrypted_dek TEXT NOT NULL DEFAULT '',
    kek_version SMALLINT NOT NULL DEFAULT 1,
    updated_by_user_id UUID NULL,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS fulfillment.biteship_quotes (
    id UUID PRIMARY KEY,
    order_id UUID NULL REFERENCES ordering.orders(id) ON DELETE SET NULL,
    request_enc TEXT NOT NULL DEFAULT '',
    response_enc TEXT NOT NULL DEFAULT '',
    pricing_enc TEXT NOT NULL DEFAULT '',
    expires_at TIMESTAMPTZ NOT NULL,
    created_by_user_id UUID NULL,
    encrypted_dek TEXT NOT NULL DEFAULT '',
    kek_version SMALLINT NOT NULL DEFAULT 1,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_ffl_biteship_quotes_order ON fulfillment.biteship_quotes(order_id);

CREATE TABLE IF NOT EXISTS fulfillment.biteship_orders (
    id UUID PRIMARY KEY,
    order_id UUID NULL REFERENCES ordering.orders(id) ON DELETE SET NULL,
    shipment_id UUID NULL REFERENCES fulfillment.courier_shipments(id) ON DELETE SET NULL,
    reference_id VARCHAR(120) NOT NULL DEFAULT '',
    biteship_order_id_enc TEXT NOT NULL DEFAULT '',
    biteship_order_id_blind_index TEXT NOT NULL DEFAULT '',
    tracking_id_enc TEXT NOT NULL DEFAULT '',
    tracking_id_blind_index TEXT NOT NULL DEFAULT '',
    waybill_id_enc TEXT NOT NULL DEFAULT '',
    waybill_id_blind_index TEXT NOT NULL DEFAULT '',
    status_enc TEXT NOT NULL DEFAULT '',
    payload_enc TEXT NOT NULL DEFAULT '',
    tracking_payload_enc TEXT NOT NULL DEFAULT '',
    tracking_updated_at TIMESTAMPTZ NULL,
    cancelled_at TIMESTAMPTZ NULL,
    encrypted_dek TEXT NOT NULL DEFAULT '',
    kek_version SMALLINT NOT NULL DEFAULT 1,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE UNIQUE INDEX IF NOT EXISTS uq_ffl_biteship_orders_order_id
    ON fulfillment.biteship_orders(biteship_order_id_blind_index)
    WHERE biteship_order_id_blind_index <> '';
CREATE INDEX IF NOT EXISTS idx_ffl_biteship_orders_tracking
    ON fulfillment.biteship_orders(tracking_id_blind_index)
    WHERE tracking_id_blind_index <> '';
CREATE INDEX IF NOT EXISTS idx_ffl_biteship_orders_shipment
    ON fulfillment.biteship_orders(shipment_id);

CREATE TABLE IF NOT EXISTS fulfillment.biteship_webhook_deliveries (
    id UUID PRIMARY KEY,
    delivery_id_blind_index TEXT NOT NULL UNIQUE,
    payload_enc TEXT NOT NULL DEFAULT '',
    result_enc TEXT NOT NULL DEFAULT '',
    encrypted_dek TEXT NOT NULL DEFAULT '',
    kek_version SMALLINT NOT NULL DEFAULT 1,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

INSERT INTO iam.endpoint_permissions (id, method, path_pattern, permission_code, is_public) VALUES
    (gen_random_uuid(), 'GET',   '/api/v1/fulfillment/biteship/status', 'api.fulfillment.courier.read', FALSE),
    (gen_random_uuid(), 'GET',   '/api/v1/fulfillment/biteship/settings', 'api.fulfillment.courier.read', FALSE),
    (gen_random_uuid(), 'PUT',   '/api/v1/fulfillment/biteship/settings', 'api.fulfillment.courier.write', FALSE),
    (gen_random_uuid(), 'GET',   '/api/v1/fulfillment/biteship/areas', 'api.fulfillment.courier.read', FALSE),
    (gen_random_uuid(), 'POST',  '/api/v1/fulfillment/biteship/rates', 'api.fulfillment.shipment.write', FALSE),
    (gen_random_uuid(), 'POST',  '/api/v1/fulfillment/biteship/orders', 'api.fulfillment.shipment.write', FALSE),
    (gen_random_uuid(), 'POST',  '/api/v1/fulfillment/biteship/orders/:id/cancel', 'api.fulfillment.shipment.write', FALSE),
    (gen_random_uuid(), 'POST',  '/api/v1/fulfillment/biteship/sync-couriers', 'api.fulfillment.courier.write', FALSE),
    (gen_random_uuid(), 'POST',  '/api/v1/fulfillment/biteship/webhook', NULL, TRUE),
    (gen_random_uuid(), 'GET',   '/api/v1/fulfillment/shipments/:id/tracking', 'api.fulfillment.shipment.read', FALSE),
    (gen_random_uuid(), 'PATCH', '/api/v1/fulfillment/couriers/:id/services/:service_id/biteship-status', 'api.fulfillment.courier.write', FALSE)
ON CONFLICT (method, path_pattern) DO NOTHING;
