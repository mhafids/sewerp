-- 1. Extend supporting assets purpose
ALTER TABLE supporting.asset_upload_keys
    DROP CONSTRAINT IF EXISTS asset_upload_keys_purpose_check,
    ADD CONSTRAINT asset_upload_keys_purpose_check
        CHECK (purpose IN ('price_list_mockup', 'design', 'payment_proof', 'qc_defect', 'shipment_receipt'));

ALTER TABLE supporting.assets
    DROP CONSTRAINT IF EXISTS assets_purpose_check,
    ADD CONSTRAINT assets_purpose_check
        CHECK (purpose IN ('price_list_mockup', 'design', 'payment_proof', 'qc_defect', 'shipment_receipt'));

-- 2. Drop tracking events table
DROP TABLE IF EXISTS fulfillment.courier_tracking_events;

-- 3. Add encrypted receipt photos & simplify shipment/package status
ALTER TABLE fulfillment.courier_shipments
    ADD COLUMN IF NOT EXISTS receipt_photos_enc TEXT NOT NULL DEFAULT '';

ALTER TABLE fulfillment.courier_shipments
    DROP CONSTRAINT IF EXISTS courier_shipments_current_status_check;
UPDATE fulfillment.courier_shipments
SET current_status = CASE
    WHEN current_status = 'pending_pickup' THEN 'processing'
    WHEN current_status IN ('in_transit', 'arrived_at_destination', 'out_for_delivery') THEN 'shipped'
    ELSE 'delivered'
END;
ALTER TABLE fulfillment.courier_shipments
    ADD CONSTRAINT courier_shipments_current_status_check
        CHECK (current_status IN ('processing', 'shipped', 'delivered'));

ALTER TABLE fulfillment.courier_shipment_packages
    DROP CONSTRAINT IF EXISTS courier_shipment_packages_current_status_check;
UPDATE fulfillment.courier_shipment_packages
SET current_status = CASE
    WHEN current_status = 'pending_pickup' THEN 'processing'
    WHEN current_status IN ('in_transit', 'arrived_at_destination', 'out_for_delivery') THEN 'shipped'
    ELSE 'delivered'
END;
ALTER TABLE fulfillment.courier_shipment_packages
    ALTER COLUMN current_status SET DEFAULT 'processing',
    ADD CONSTRAINT courier_shipment_packages_current_status_check
        CHECK (current_status IN ('processing', 'shipped', 'delivered'));
