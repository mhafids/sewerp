-- Re-activate every Belibayar gateway still present. Rows deleted by the up
-- migration are recreated by `migrate seed` once the channel list is restored.
UPDATE billing.payment_gateways
SET status = CASE WHEN UPPER(COALESCE(method_type_code, '')) = 'CARD' THEN 'inactive' ELSE 'active' END,
    updated_at = now()
WHERE LOWER(provider) = 'belibayar';
