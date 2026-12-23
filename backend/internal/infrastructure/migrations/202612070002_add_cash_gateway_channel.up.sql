ALTER TABLE billing.payment_gateways
    DROP CONSTRAINT IF EXISTS payment_gateways_channel_type_check,
    ADD CONSTRAINT payment_gateways_channel_type_check
        CHECK (channel_type IN ('virtual_account', 'ewallet', 'qris', 'bank_transfer', 'retail_outlet', 'credit_card', 'cash'));
