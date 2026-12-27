DELETE FROM iam.endpoint_permissions
WHERE method = 'POST'
  AND path_pattern IN (
      '/api/v1/fulfillment/shipping/rates',
      '/api/v1/fulfillment/shipping/tracking'
  );

DELETE FROM iam.menus
WHERE key IN ('cek-ongkir', 'cek-resi');

DELETE FROM iam.role_permissions
WHERE permission_id IN (
    SELECT id FROM iam.permissions WHERE code IN ('menu.cek_ongkir', 'menu.cek_resi')
);

DELETE FROM iam.permissions
WHERE code IN ('menu.cek_ongkir', 'menu.cek_resi');
