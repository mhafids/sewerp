-- KALOG uses the official kailogistik.id web forms for tariff and tracking
-- checks. Mark the seeded KALOG courier and its RAIL service as KALOG-provider
-- so tracking dispatch and availability checks recognize them.
UPDATE fulfillment.couriers
SET provider = 'kalog', updated_at = NOW()
WHERE code = 'KLG';

UPDATE fulfillment.courier_services AS cs
SET integration_provider = 'kalog', updated_at = NOW()
FROM fulfillment.couriers AS c
WHERE cs.courier_id = c.id
  AND c.code = 'KLG'
  AND cs.code = 'RAIL';

INSERT INTO iam.endpoint_permissions (id, method, path_pattern, permission_code, is_public) VALUES
    (gen_random_uuid(), 'GET',  '/api/v1/fulfillment/kalog/options', 'api.fulfillment.courier.read', FALSE),
    (gen_random_uuid(), 'POST', '/api/v1/fulfillment/kalog/rates',   'api.fulfillment.shipment.write', FALSE)
ON CONFLICT (method, path_pattern) DO NOTHING;
