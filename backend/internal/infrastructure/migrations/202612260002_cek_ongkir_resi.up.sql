-- Internal fulfillment tools: merged Cek Ongkir and standalone Cek Resi.
-- Default access is Owner (wildcard) and Admin.

INSERT INTO iam.permissions (id, code, name, kind) VALUES
    (iam.random_uuid_v7(), 'menu.cek_ongkir', 'Cek Ongkir', 'menu'),
    (iam.random_uuid_v7(), 'menu.cek_resi',   'Cek Resi',   'menu')
ON CONFLICT (code) DO NOTHING;

INSERT INTO iam.role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM iam.roles r
CROSS JOIN iam.permissions p
WHERE r.slug = 'admin'
  AND p.code IN ('menu.cek_ongkir', 'menu.cek_resi')
ON CONFLICT DO NOTHING;

INSERT INTO iam.menus (id, section_id, key, label, mobile_label, href, icon, sort_order, permission_id) VALUES
    (iam.random_uuid_v7(),
     (SELECT id FROM iam.menu_sections WHERE key = 'transactions'),
     'cek-ongkir', 'Cek Ongkir', NULL, '/cek-ongkir', 'truck', 3,
     (SELECT id FROM iam.permissions WHERE code = 'menu.cek_ongkir')),
    (iam.random_uuid_v7(),
     (SELECT id FROM iam.menu_sections WHERE key = 'transactions'),
     'cek-resi', 'Cek Resi', NULL, '/cek-resi', 'file-text', 4,
     (SELECT id FROM iam.permissions WHERE code = 'menu.cek_resi'))
ON CONFLICT (key) DO NOTHING;

INSERT INTO iam.endpoint_permissions (id, method, path_pattern, permission_code, is_public) VALUES
    (gen_random_uuid(), 'POST', '/api/v1/fulfillment/shipping/rates',    'api.fulfillment.shipment.write', FALSE),
    (gen_random_uuid(), 'POST', '/api/v1/fulfillment/shipping/tracking', 'api.fulfillment.shipment.read', FALSE)
ON CONFLICT (method, path_pattern) DO NOTHING;
