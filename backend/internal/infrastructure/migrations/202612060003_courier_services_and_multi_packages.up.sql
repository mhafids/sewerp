CREATE TABLE fulfillment.courier_services (
    id UUID PRIMARY KEY,
    courier_id UUID NOT NULL REFERENCES fulfillment.couriers(id) ON DELETE CASCADE,
    code VARCHAR(24) NOT NULL,
    name VARCHAR(120) NOT NULL,
    service_type VARCHAR(20) NOT NULL CHECK (
        service_type IN ('regular', 'economy', 'next_day', 'same_day', 'instant', 'cargo', 'rail')
    ),
    sla_min_days SMALLINT NULL CHECK (sla_min_days IS NULL OR sla_min_days >= 0),
    sla_max_days SMALLINT NULL CHECK (sla_max_days IS NULL OR sla_max_days >= 0),
    sla_label VARCHAR(60) NOT NULL DEFAULT '',
    status VARCHAR(20) NOT NULL CHECK (status IN ('active', 'inactive')),
    description TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ NULL
);

CREATE UNIQUE INDEX uq_ffl_courier_services_code
    ON fulfillment.courier_services(courier_id, UPPER(code))
    WHERE deleted_at IS NULL;
CREATE INDEX idx_ffl_courier_services_lookup
    ON fulfillment.courier_services(courier_id, status, service_type)
    WHERE deleted_at IS NULL;

-- Perluas fulfillment.courier_shipments untuk mendukung service_id, delivery_method, ongkir, & PII alamat/telepon terenkripsi
ALTER TABLE fulfillment.courier_shipments
    ALTER COLUMN courier_id DROP NOT NULL,
    ADD COLUMN service_id UUID NULL REFERENCES fulfillment.courier_services(id),
    ADD COLUMN delivery_method VARCHAR(30) NOT NULL DEFAULT 'third_party_courier'
        CHECK (delivery_method IN ('third_party_courier', 'workshop_driver', 'self_pickup')),
    ADD COLUMN shipping_cost BIGINT NOT NULL DEFAULT 0 CHECK (shipping_cost >= 0),
    ADD COLUMN recipient_address_enc TEXT NOT NULL DEFAULT '',
    ADD COLUMN recipient_phone_enc TEXT NOT NULL DEFAULT '',
    ADD COLUMN notes_enc TEXT NOT NULL DEFAULT '';

-- Constraint: kurir pihak ketiga wajib memilih courier_id & memiliki tracking_number
ALTER TABLE fulfillment.courier_shipments
    ADD CONSTRAINT chk_ffl_ship_courier_required CHECK (
        delivery_method <> 'third_party_courier'
        OR (courier_id IS NOT NULL AND tracking_number_enc <> '' AND tracking_number_blind_index <> '')
    );

DROP INDEX IF EXISTS fulfillment.uq_ffl_ship_tracking;
CREATE UNIQUE INDEX uq_ffl_ship_tracking
    ON fulfillment.courier_shipments(courier_id, tracking_number_blind_index)
    WHERE courier_id IS NOT NULL AND tracking_number_blind_index <> '';

CREATE INDEX idx_ffl_ship_service ON fulfillment.courier_shipments(service_id) WHERE service_id IS NOT NULL;
CREATE INDEX idx_ffl_ship_shipped_at ON fulfillment.courier_shipments(shipped_at DESC);

-- Tabel multi-paket / multi-koli per pengiriman
CREATE TABLE fulfillment.courier_shipment_packages (
    id UUID PRIMARY KEY,
    shipment_id UUID NOT NULL REFERENCES fulfillment.courier_shipments(id) ON DELETE CASCADE,
    package_number INT NOT NULL CHECK (package_number >= 1),
    package_code VARCHAR(32) NOT NULL DEFAULT '',
    sub_tracking_number_enc TEXT NOT NULL DEFAULT '',
    contents_summary_enc TEXT NOT NULL,
    quantity INT NOT NULL DEFAULT 1 CHECK (quantity >= 1),
    weight_grams INT NOT NULL DEFAULT 0 CHECK (weight_grams >= 0),
    dimensions_cm VARCHAR(40) NOT NULL DEFAULT '',
    current_status VARCHAR(30) NOT NULL DEFAULT 'pending_pickup' CHECK (
        current_status IN ('pending_pickup', 'in_transit', 'arrived_at_destination', 'out_for_delivery', 'delivered')
    ),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE UNIQUE INDEX uq_ffl_ship_pkg_number
    ON fulfillment.courier_shipment_packages(shipment_id, package_number);
CREATE INDEX idx_ffl_ship_pkg_shipment
    ON fulfillment.courier_shipment_packages(shipment_id, package_number ASC);
