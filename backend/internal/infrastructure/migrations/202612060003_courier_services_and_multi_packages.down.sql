DROP TABLE IF EXISTS fulfillment.courier_shipment_packages;

DROP INDEX IF EXISTS fulfillment.idx_ffl_ship_shipped_at;
DROP INDEX IF EXISTS fulfillment.idx_ffl_ship_service;
DROP INDEX IF EXISTS fulfillment.uq_ffl_ship_tracking;

ALTER TABLE fulfillment.courier_shipments
    DROP CONSTRAINT IF EXISTS chk_ffl_ship_courier_required,
    DROP COLUMN IF EXISTS notes_enc,
    DROP COLUMN IF EXISTS recipient_phone_enc,
    DROP COLUMN IF EXISTS recipient_address_enc,
    DROP COLUMN IF EXISTS shipping_cost,
    DROP COLUMN IF EXISTS delivery_method,
    DROP COLUMN IF EXISTS service_id;

-- Note: courier_id remains nullable if NULLs exist, or restore NOT NULL if clean:
-- ALTER TABLE fulfillment.courier_shipments ALTER COLUMN courier_id SET NOT NULL;
CREATE UNIQUE INDEX uq_ffl_ship_tracking
    ON fulfillment.courier_shipments(courier_id, tracking_number_blind_index);

DROP TABLE IF EXISTS fulfillment.courier_services;
