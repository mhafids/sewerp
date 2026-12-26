-- The original cleanup migration had a typo for the seeded KALOG shipment
-- (ORDIDLUM3FJ instead of ORDIDLMUM3FJ), leaving it behind and breaking the
-- KALOG courier menu. Remove the leftover row (and the typo itself if present).
DELETE FROM fulfillment.courier_shipments
WHERE order_number IN ('ORDIDLMUM3FJ', 'ORDIDLUM3FJ');
