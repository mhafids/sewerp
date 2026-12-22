ALTER TABLE billing.payments
    ADD COLUMN IF NOT EXISTS payment_code_enc TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS payment_code_type VARCHAR(30) NULL;
