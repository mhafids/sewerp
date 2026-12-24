DELETE FROM iam.endpoint_permissions WHERE path_pattern LIKE '/api/v1/fulfillment/biteship/%' OR path_pattern LIKE '%/biteship-status';
DROP TABLE IF EXISTS fulfillment.biteship_webhook_deliveries;
DROP TABLE IF EXISTS fulfillment.biteship_orders;
DROP TABLE IF EXISTS fulfillment.biteship_quotes;
DROP TABLE IF EXISTS fulfillment.biteship_settings;
DELETE FROM fulfillment.couriers WHERE code = 'BITESHIP';
ALTER TABLE fulfillment.courier_services
    DROP COLUMN IF EXISTS integration_provider,
    DROP COLUMN IF EXISTS external_courier_code,
    DROP COLUMN IF EXISTS external_service_code,
    DROP COLUMN IF EXISTS external_status,
    DROP COLUMN IF EXISTS external_verified_at;
ALTER TABLE fulfillment.couriers DROP CONSTRAINT IF EXISTS couriers_type_check;
ALTER TABLE fulfillment.couriers ADD CONSTRAINT couriers_type_check
    CHECK (type IN ('regular', 'cargo', 'instant', 'rail'));
