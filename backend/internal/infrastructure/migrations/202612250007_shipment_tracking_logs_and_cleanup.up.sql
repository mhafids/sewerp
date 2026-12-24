ALTER TABLE fulfillment.courier_shipments
    ADD COLUMN IF NOT EXISTS delivered_at TIMESTAMPTZ NULL;

UPDATE fulfillment.courier_shipments
SET delivered_at = current_status_at
WHERE current_status = 'delivered' AND delivered_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_ffl_ship_delivered_cleanup
    ON fulfillment.courier_shipments(delivered_at)
    WHERE current_status = 'delivered';

CREATE TABLE IF NOT EXISTS fulfillment.shipment_tracking_logs (
    id UUID PRIMARY KEY,
    shipment_id UUID NOT NULL REFERENCES fulfillment.courier_shipments(id) ON DELETE CASCADE,
    source VARCHAR(30) NOT NULL DEFAULT 'manual',
    status VARCHAR(40) NOT NULL DEFAULT '',
    note_enc TEXT NOT NULL DEFAULT '',
    location_enc TEXT NOT NULL DEFAULT '',
    occurred_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    event_key_blind_index TEXT NOT NULL DEFAULT '',
    encrypted_dek TEXT NOT NULL DEFAULT '',
    kek_version SMALLINT NOT NULL DEFAULT 1,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_ffl_ship_tracking_logs_shipment
    ON fulfillment.shipment_tracking_logs(shipment_id, occurred_at ASC);
CREATE UNIQUE INDEX IF NOT EXISTS uq_ffl_ship_tracking_logs_event
    ON fulfillment.shipment_tracking_logs(shipment_id, event_key_blind_index)
    WHERE event_key_blind_index <> '';
