-- Keep only the Belibayar channels that are actually enabled on the merchant
-- account. Unused gateways are removed; a gateway already referenced by a
-- payment is deactivated instead so historical records stay valid (the FK is
-- ON DELETE SET NULL, but keeping the row preserves the channel label).

CREATE TEMP TABLE belibayar_enabled_channels(code) AS
VALUES ('BNI'), ('BRI'), ('MANDIRI'), ('PERMATA'), ('BSI'), ('CIMB'), ('BNC'), ('QRIS');

DELETE FROM billing.payment_gateways g
WHERE LOWER(g.provider) = 'belibayar'
  AND UPPER(COALESCE(g.method_type_code, '')) NOT IN (SELECT code FROM belibayar_enabled_channels)
  AND NOT EXISTS (
      SELECT 1 FROM billing.payments p WHERE p.gateway_id = g.id
  );

UPDATE billing.payment_gateways g
SET status = 'inactive', updated_at = now()
WHERE LOWER(g.provider) = 'belibayar'
  AND UPPER(COALESCE(g.method_type_code, '')) NOT IN (SELECT code FROM belibayar_enabled_channels)
  AND g.status <> 'inactive';

DROP TABLE belibayar_enabled_channels;
