DROP TABLE IF EXISTS billing.belibayar_webhook_events;
DROP TABLE IF EXISTS billing.belibayar_static_qris;
DROP TABLE IF EXISTS billing.belibayar_payment_links;
DROP TABLE IF EXISTS billing.belibayar_transactions;

DELETE FROM iam.endpoint_permissions
WHERE path_pattern LIKE '/api/v1/billing/belibayar/%'
   OR path_pattern = '/api/v1/billing/payment-gateways/:id/fee';

ALTER TABLE billing.payments
    DROP COLUMN IF EXISTS qr_url,
    DROP COLUMN IF EXISTS qr_content_enc,
    DROP COLUMN IF EXISTS gateway_transaction_id,
    DROP COLUMN IF EXISTS gateway_id;

ALTER TABLE billing.payments
    RENAME COLUMN gateway_method_code TO qris_method_code;
ALTER TABLE billing.payments
    RENAME COLUMN gateway_status TO qris_status;
ALTER TABLE billing.payments
    RENAME COLUMN gateway_reference TO qris_payment_id;
