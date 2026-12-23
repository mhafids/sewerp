-- 1. Restore package & shipment status constraints
ALTER TABLE fulfillment.courier_shipment_packages
    DROP CONSTRAINT IF EXISTS courier_shipment_packages_current_status_check;
UPDATE fulfillment.courier_shipment_packages
SET current_status = CASE
    WHEN current_status = 'processing' THEN 'pending_pickup'
    WHEN current_status = 'shipped' THEN 'in_transit'
    ELSE 'delivered'
END;
ALTER TABLE fulfillment.courier_shipment_packages
    ALTER COLUMN current_status SET DEFAULT 'pending_pickup',
    ADD CONSTRAINT courier_shipment_packages_current_status_check
        CHECK (current_status IN ('pending_pickup', 'in_transit', 'arrived_at_destination', 'out_for_delivery', 'delivered'));

ALTER TABLE fulfillment.courier_shipments
    DROP CONSTRAINT IF EXISTS courier_shipments_current_status_check;
UPDATE fulfillment.courier_shipments
SET current_status = CASE
    WHEN current_status = 'processing' THEN 'pending_pickup'
    WHEN current_status = 'shipped' THEN 'in_transit'
    ELSE 'delivered'
END;
ALTER TABLE fulfillment.courier_shipments
    ADD CONSTRAINT courier_shipments_current_status_check
        CHECK (current_status IN ('pending_pickup', 'in_transit', 'arrived_at_destination', 'out_for_delivery', 'delivered'));

ALTER TABLE fulfillment.courier_shipments
    DROP COLUMN IF EXISTS receipt_photos_enc;

-- 2. Recreate tracking events table
CREATE TABLE IF NOT EXISTS fulfillment.courier_tracking_events (
    id UUID PRIMARY KEY,
    shipment_id UUID NOT NULL REFERENCES fulfillment.courier_shipments(id) ON DELETE CASCADE,
    status VARCHAR(30) NOT NULL CHECK (status IN ('pending_pickup', 'in_transit', 'arrived_at_destination', 'out_for_delivery', 'delivered')),
    location_enc TEXT NOT NULL,
    note_enc TEXT NOT NULL DEFAULT '',
    occurred_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_ffl_evt_shipment_time ON fulfillment.courier_tracking_events(shipment_id, occurred_at ASC);

-- 3. Restore supporting assets purpose constraints
ALTER TABLE supporting.assets
    DROP CONSTRAINT IF EXISTS assets_purpose_check,
    ADD CONSTRAINT assets_purpose_check
        CHECK (purpose IN ('price_list_mockup', 'design', 'payment_proof', 'qc_defect'));

ALTER TABLE supporting.asset_upload_keys
    DROP CONSTRAINT IF EXISTS asset_upload_keys_purpose_check,
    ADD CONSTRAINT asset_upload_keys_purpose_check
        CHECK (purpose IN ('price_list_mockup', 'design', 'payment_proof', 'qc_defect'));
