DROP TABLE IF EXISTS fulfillment.shipment_tracking_logs;
DROP INDEX IF EXISTS fulfillment.idx_ffl_ship_delivered_cleanup;
ALTER TABLE fulfillment.courier_shipments DROP COLUMN IF EXISTS delivered_at;
