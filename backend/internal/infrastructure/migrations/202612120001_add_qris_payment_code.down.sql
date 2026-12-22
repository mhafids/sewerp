ALTER TABLE billing.payments
    DROP COLUMN IF EXISTS payment_code_type,
    DROP COLUMN IF EXISTS payment_code_enc;
