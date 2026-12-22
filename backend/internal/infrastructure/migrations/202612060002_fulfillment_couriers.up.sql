CREATE SCHEMA IF NOT EXISTS fulfillment;

CREATE TABLE fulfillment.couriers (
    id UUID PRIMARY KEY,
    code VARCHAR(16) NOT NULL UNIQUE,
    name VARCHAR(120) NOT NULL,
    type VARCHAR(20) NOT NULL CHECK (type IN ('regular', 'cargo', 'instant', 'rail')),
    status VARCHAR(20) NOT NULL CHECK (status IN ('active', 'inactive')),
    logo_url TEXT NULL,
    api_base_url TEXT NULL,
    api_key_enc TEXT NOT NULL DEFAULT '',
    api_secret_enc TEXT NOT NULL DEFAULT '',
    pic_name_enc TEXT NOT NULL DEFAULT '',
    contact_email_enc TEXT NOT NULL DEFAULT '',
    contact_phone_enc TEXT NOT NULL DEFAULT '',
    contact_phone_blind_index TEXT NOT NULL DEFAULT '',
    encrypted_dek TEXT NOT NULL,
    kek_version SMALLINT NOT NULL DEFAULT 1,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ NULL
);

CREATE INDEX idx_ffl_couriers_filters ON fulfillment.couriers(status, type, updated_at DESC) WHERE deleted_at IS NULL;
CREATE INDEX idx_ffl_couriers_active_name ON fulfillment.couriers(name ASC) WHERE deleted_at IS NULL AND status = 'active';
CREATE INDEX idx_ffl_couriers_name_fts ON fulfillment.couriers USING GIN (to_tsvector('simple', name)) WHERE deleted_at IS NULL;
CREATE INDEX idx_ffl_couriers_name_trgm ON fulfillment.couriers USING GIN (LOWER(name) gin_trgm_ops) WHERE deleted_at IS NULL;
CREATE INDEX idx_ffl_couriers_code_trgm ON fulfillment.couriers USING GIN (LOWER(code) gin_trgm_ops) WHERE deleted_at IS NULL;

CREATE TABLE fulfillment.courier_shipments (
    id UUID PRIMARY KEY,
    courier_id UUID NOT NULL REFERENCES fulfillment.couriers(id),
    order_number VARCHAR(16) NOT NULL,
    recipient_name_enc TEXT NOT NULL,
    destination_enc TEXT NOT NULL,
    tracking_number_enc TEXT NOT NULL,
    tracking_number_blind_index TEXT NOT NULL,
    current_status VARCHAR(30) NOT NULL CHECK (current_status IN ('pending_pickup', 'in_transit', 'arrived_at_destination', 'out_for_delivery', 'delivered')),
    current_status_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    shipped_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    encrypted_dek TEXT NOT NULL,
    kek_version SMALLINT NOT NULL DEFAULT 1,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_ffl_ship_courier_shipped ON fulfillment.courier_shipments(courier_id, shipped_at DESC);
CREATE INDEX idx_ffl_ship_ongoing ON fulfillment.courier_shipments(courier_id) WHERE current_status <> 'delivered';
CREATE INDEX idx_ffl_ship_order_number ON fulfillment.courier_shipments(order_number);
CREATE UNIQUE INDEX uq_ffl_ship_tracking ON fulfillment.courier_shipments(courier_id, tracking_number_blind_index);

CREATE TABLE fulfillment.courier_tracking_events (
    id UUID PRIMARY KEY,
    shipment_id UUID NOT NULL REFERENCES fulfillment.courier_shipments(id) ON DELETE CASCADE,
    status VARCHAR(30) NOT NULL CHECK (status IN ('pending_pickup', 'in_transit', 'arrived_at_destination', 'out_for_delivery', 'delivered')),
    location_enc TEXT NOT NULL,
    note_enc TEXT NOT NULL DEFAULT '',
    occurred_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_ffl_evt_shipment_time ON fulfillment.courier_tracking_events(shipment_id, occurred_at ASC);
