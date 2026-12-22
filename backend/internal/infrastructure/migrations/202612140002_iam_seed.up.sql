-- Idempotent IAM seed: all ids are randomly generated standard UUIDv7
-- (current millisecond timestamp + CSPRNG randomness from gen_random_uuid()).
-- Natural unique keys keep re-runs safe without fixed/sequential ids.
CREATE OR REPLACE FUNCTION iam.random_uuid_v7() RETURNS UUID
LANGUAGE sql VOLATILE AS $$
  SELECT (
    substr(ts, 1, 8) || '-' ||
    substr(ts, 9, 4) || '-' ||
    '7' || substr(rand_a, 1, 3) || '-' ||
    variant || substr(rand_b, 1, 3) || '-' ||
    substr(rand_b, 4, 12)
  )::uuid
  FROM (
    SELECT
      lpad(to_hex(floor(extract(epoch FROM clock_timestamp()) * 1000)::bigint), 12, '0') AS ts,
      substr(r, 1, 3) AS rand_a,
      substr(r, 6, 15) AS rand_b,
      to_hex(8 + (get_byte(decode(substr(r, 4, 2), 'hex'), 0) & 3)) AS variant
    FROM (SELECT replace(gen_random_uuid()::text, '-', '') AS r) s
  ) x
$$;

-- 1. Permissions -------------------------------------------------------------
INSERT INTO iam.permissions (id, code, name, kind) VALUES
  (iam.random_uuid_v7(),        'menu.dashboard',        'Dashboard',        'menu'),
  (iam.random_uuid_v7(),           'menu.orders',           'Pesanan',          'menu'),
  (iam.random_uuid_v7(),        'menu.customers',        'Pelanggan',        'menu'),
  (iam.random_uuid_v7(),      'menu.price_lists',      'Daftar Harga',     'menu'),
  (iam.random_uuid_v7(),       'menu.surcharges',       'Biaya Tambahan',   'menu'),
  (iam.random_uuid_v7(),         'menu.couriers',         'Kurir',            'menu'),
  (iam.random_uuid_v7(),        'menu.shipments',        'Pengiriman',       'menu'),
  (iam.random_uuid_v7(),         'menu.payments',         'Keuangan',         'menu'),
  (iam.random_uuid_v7(), 'menu.payment_gateways', 'Payment Gateway',  'menu'),
  (iam.random_uuid_v7(),        'menu.reporting',        'Reporting',        'menu'),
  (iam.random_uuid_v7(),      'menu.admin_users',      'Manajemen User',   'menu'),
  (iam.random_uuid_v7(),      'menu.admin_roles',      'Manajemen Role',   'menu'),
  (iam.random_uuid_v7(),      'menu.admin_menus',      'Manajemen Menu',   'menu')
ON CONFLICT (code) DO NOTHING;

INSERT INTO iam.permissions (id, code, name, kind) VALUES
  (iam.random_uuid_v7(), 'crm.customer.create', 'Tambah Pelanggan', 'action'),
  (iam.random_uuid_v7(), 'crm.customer.update', 'Ubah Pelanggan', 'action'),
  (iam.random_uuid_v7(),'crm.customer.archive','Arsipkan Pelanggan','action'),
  (iam.random_uuid_v7(), 'crm.customer.delete', 'Hapus Pelanggan', 'action'),
  (iam.random_uuid_v7(), 'crm.pricelist.create', 'Tambah Harga', 'action'),
  (iam.random_uuid_v7(), 'crm.pricelist.update', 'Ubah Harga', 'action'),
  (iam.random_uuid_v7(),'crm.pricelist.archive','Arsipkan Harga','action'),
  (iam.random_uuid_v7(), 'crm.pricelist.delete', 'Hapus Harga', 'action'),
  (iam.random_uuid_v7(), 'crm.surcharge.create', 'Tambah Biaya', 'action'),
  (iam.random_uuid_v7(), 'crm.surcharge.update', 'Ubah Biaya', 'action'),
  (iam.random_uuid_v7(),'crm.surcharge.archive','Arsipkan Biaya','action'),
  (iam.random_uuid_v7(), 'crm.surcharge.delete', 'Hapus Biaya', 'action'),
  (iam.random_uuid_v7(), 'ordering.order.create', 'Buat Pesanan', 'action'),
  (iam.random_uuid_v7(), 'ordering.order.update', 'Ubah Pesanan', 'action'),
  (iam.random_uuid_v7(),'ordering.order.archive','Arsipkan Pesanan','action'),
  (iam.random_uuid_v7(), 'ordering.order.delete', 'Hapus Pesanan', 'action'),
  (iam.random_uuid_v7(),'ordering.order.process','Proses Pesanan','action'),
  (iam.random_uuid_v7(),     'ordering.order.qc',     'QC Pesanan', 'action'),
  (iam.random_uuid_v7(),   'ordering.order.ship',   'Kirim Pesanan', 'action'),
  (iam.random_uuid_v7(),'ordering.order.complete','Selesaikan Pesanan','action'),
  (iam.random_uuid_v7(),    'ordering.order.pay',    'Bayar Pesanan', 'action'),
  (iam.random_uuid_v7(),'billing.payment.create','Catat Pembayaran','action'),
  (iam.random_uuid_v7(),'billing.payment.verify','Verifikasi Pembayaran','action'),
  (iam.random_uuid_v7(),  'billing.payment.void',  'Void Pembayaran', 'action'),
  (iam.random_uuid_v7(),'billing.gateway.status','Ubah Status Gateway','action'),
  (iam.random_uuid_v7(),'fulfillment.courier.create','Tambah Kurir','action'),
  (iam.random_uuid_v7(),'fulfillment.courier.update','Ubah Kurir','action'),
  (iam.random_uuid_v7(),'fulfillment.shipment.create','Buat Pengiriman','action'),
  (iam.random_uuid_v7(),'fulfillment.shipment.status','Ubah Status Pengiriman','action'),
  (iam.random_uuid_v7(),'fulfillment.shipment.receipt','Ubah Resi','action'),
  (iam.random_uuid_v7(),'supporting.asset.upload','Unggah Asset','action'),
  (iam.random_uuid_v7(),'supporting.asset.delete','Hapus Asset','action'),
  (iam.random_uuid_v7(), 'reporting.export', 'Export Laporan', 'action'),
  (iam.random_uuid_v7(),  'iam.user.manage',  'Kelola User', 'action'),
  (iam.random_uuid_v7(),  'iam.role.manage',  'Kelola Role', 'action'),
  (iam.random_uuid_v7(),  'iam.menu.manage',  'Kelola Menu', 'action')
ON CONFLICT (code) DO NOTHING;

INSERT INTO iam.permissions (id, code, name, kind) VALUES
  (iam.random_uuid_v7(),        'api.crm.customer.read',        'Baca Pelanggan', 'api'),
  (iam.random_uuid_v7(),       'api.crm.customer.write',       'Tulis Pelanggan', 'api'),
  (iam.random_uuid_v7(),       'api.crm.pricelist.read',       'Baca Harga', 'api'),
  (iam.random_uuid_v7(),      'api.crm.pricelist.write',      'Tulis Harga', 'api'),
  (iam.random_uuid_v7(),       'api.crm.surcharge.read',       'Baca Biaya', 'api'),
  (iam.random_uuid_v7(),      'api.crm.surcharge.write',      'Tulis Biaya', 'api'),
  (iam.random_uuid_v7(),      'api.ordering.order.read',      'Baca Pesanan', 'api'),
  (iam.random_uuid_v7(),     'api.ordering.order.write',     'Tulis Pesanan', 'api'),
  (iam.random_uuid_v7(),       'api.ordering.order.pay',       'Bayar Pesanan', 'api'),
  (iam.random_uuid_v7(),     'api.billing.payment.read',     'Baca Pembayaran', 'api'),
  (iam.random_uuid_v7(),    'api.billing.payment.write',    'Tulis Pembayaran', 'api'),
  (iam.random_uuid_v7(),     'api.billing.gateway.read',     'Baca Gateway', 'api'),
  (iam.random_uuid_v7(),    'api.billing.gateway.write',    'Tulis Gateway', 'api'),
  (iam.random_uuid_v7(), 'api.fulfillment.courier.read', 'Baca Kurir', 'api'),
  (iam.random_uuid_v7(),'api.fulfillment.courier.write','Tulis Kurir', 'api'),
  (iam.random_uuid_v7(),'api.fulfillment.shipment.read','Baca Pengiriman', 'api'),
  (iam.random_uuid_v7(),'api.fulfillment.shipment.write','Tulis Pengiriman', 'api'),
  (iam.random_uuid_v7(),    'api.supporting.asset.read',    'Baca Asset', 'api'),
  (iam.random_uuid_v7(),   'api.supporting.asset.write',   'Tulis Asset', 'api'),
  (iam.random_uuid_v7(),    'api.supporting.audit.read',    'Baca Audit Log', 'api'),
  (iam.random_uuid_v7(),   'api.supporting.audit.write',   'Tulis Audit Log', 'api'),
  (iam.random_uuid_v7(),'api.supporting.notification.read','Baca Notifikasi','api'),
  (iam.random_uuid_v7(),          'api.reporting.read',           'Baca Laporan', 'api'),
  (iam.random_uuid_v7(),        'api.reporting.export',         'Export Laporan', 'api'),
  (iam.random_uuid_v7(),         'api.iam.user.manage',          'Kelola User', 'api'),
  (iam.random_uuid_v7(),         'api.iam.role.manage',          'Kelola Role', 'api'),
  (iam.random_uuid_v7(),         'api.iam.menu.manage',          'Kelola Menu', 'api')
ON CONFLICT (code) DO NOTHING;

-- 2. Roles -------------------------------------------------------------------
INSERT INTO iam.roles (id, slug, name, description, is_owner, is_system) VALUES
  (iam.random_uuid_v7(), 'owner', 'Owner', 'Pemilik bisnis, akses penuh', true, true),
  (iam.random_uuid_v7(), 'admin', 'Admin', 'Koordinator operasional', false, true),
  (iam.random_uuid_v7(), 'production_staff', 'Production Staff', 'Operator produksi', false, true),
  (iam.random_uuid_v7(), 'qc_staff', 'QC Staff', 'Inspektur kualitas', false, true)
ON CONFLICT (slug) DO NOTHING;

-- Owner is a wildcard; only non-owner roles need explicit assignments.
INSERT INTO iam.role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM iam.roles r
CROSS JOIN iam.permissions p
WHERE r.slug = 'admin'
  AND p.code NOT IN ('api.iam.user.manage', 'api.iam.role.manage', 'api.iam.menu.manage',
                     'iam.user.manage', 'iam.role.manage', 'iam.menu.manage',
                     'menu.admin_users', 'menu.admin_roles', 'menu.admin_menus',
                     'billing.payment.void', 'crm.customer.delete', 'ordering.order.delete')
ON CONFLICT DO NOTHING;

INSERT INTO iam.role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM iam.roles r
CROSS JOIN iam.permissions p
WHERE r.slug = 'production_staff'
  AND p.code IN ('menu.dashboard', 'menu.orders', 'menu.shipments',
                 'api.ordering.order.read', 'api.fulfillment.shipment.read',
                 'ordering.order.process', 'ordering.order.qc')
ON CONFLICT DO NOTHING;

INSERT INTO iam.role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM iam.roles r
CROSS JOIN iam.permissions p
WHERE r.slug = 'qc_staff'
  AND p.code IN ('menu.dashboard', 'menu.orders',
                 'api.ordering.order.read', 'ordering.order.qc')
ON CONFLICT DO NOTHING;

-- 3. Menu sections ------------------------------------------------------------
INSERT INTO iam.menu_sections (id, key, title, sort_order) VALUES
  (iam.random_uuid_v7(), 'main', 'Utama', 0),
  (iam.random_uuid_v7(), 'transactions', 'Transaksi & Pelanggan', 1),
  (iam.random_uuid_v7(), 'master', 'Master Data', 2),
  (iam.random_uuid_v7(), 'finance', 'Keuangan & Laporan', 3),
  (iam.random_uuid_v7(), 'admin', 'Administrasi', 4)
ON CONFLICT (key) DO NOTHING;

-- 4. Menus ---------------------------------------------------------------------
INSERT INTO iam.menus (id, section_id, key, label, mobile_label, href, icon, sort_order, permission_id) VALUES
  (iam.random_uuid_v7(), (SELECT id FROM iam.menu_sections WHERE key = 'main'), 'dashboard', 'Dashboard', NULL, '/', 'home', 0, (SELECT id FROM iam.permissions WHERE code = 'menu.dashboard')),
  (iam.random_uuid_v7(), (SELECT id FROM iam.menu_sections WHERE key = 'transactions'), 'orders', 'Pesanan', NULL, '/orders', 'package', 0, (SELECT id FROM iam.permissions WHERE code = 'menu.orders')),
  (iam.random_uuid_v7(), (SELECT id FROM iam.menu_sections WHERE key = 'transactions'), 'customers', 'Pelanggan', NULL, '/customers', 'users', 1, (SELECT id FROM iam.permissions WHERE code = 'menu.customers')),
  (iam.random_uuid_v7(), (SELECT id FROM iam.menu_sections WHERE key = 'transactions'), 'shipments', 'Pengiriman', NULL, '/shipments', 'package', 2, (SELECT id FROM iam.permissions WHERE code = 'menu.shipments')),
  (iam.random_uuid_v7(), (SELECT id FROM iam.menu_sections WHERE key = 'master'), 'price-lists', 'Daftar Harga', NULL, '/price-lists', 'tags', 0, (SELECT id FROM iam.permissions WHERE code = 'menu.price_lists')),
  (iam.random_uuid_v7(), (SELECT id FROM iam.menu_sections WHERE key = 'master'), 'surcharges', 'Biaya Tambahan', NULL, '/surcharges', 'layers', 1, (SELECT id FROM iam.permissions WHERE code = 'menu.surcharges')),
  (iam.random_uuid_v7(), (SELECT id FROM iam.menu_sections WHERE key = 'master'), 'couriers', 'Kurir', NULL, '/couriers', 'truck', 2, (SELECT id FROM iam.permissions WHERE code = 'menu.couriers')),
  (iam.random_uuid_v7(), (SELECT id FROM iam.menu_sections WHERE key = 'finance'), 'payments', 'Keuangan', 'Keuangan & Tagihan', '/payments', 'wallet', 0, (SELECT id FROM iam.permissions WHERE code = 'menu.payments')),
  (iam.random_uuid_v7(), (SELECT id FROM iam.menu_sections WHERE key = 'finance'), 'payment-gateways', 'Payment Gateway', 'Payment Gateway', '/payment-gateways', 'credit-card', 1, (SELECT id FROM iam.permissions WHERE code = 'menu.payment_gateways')),
  (iam.random_uuid_v7(), (SELECT id FROM iam.menu_sections WHERE key = 'finance'), 'reporting', 'Reporting', 'Reporting', '/reporting', 'bar-chart', 2, (SELECT id FROM iam.permissions WHERE code = 'menu.reporting')),
  (iam.random_uuid_v7(), (SELECT id FROM iam.menu_sections WHERE key = 'admin'), 'admin-users', 'Manajemen User', 'User', '/admin/users', 'users', 0, (SELECT id FROM iam.permissions WHERE code = 'menu.admin_users')),
  (iam.random_uuid_v7(), (SELECT id FROM iam.menu_sections WHERE key = 'admin'), 'admin-roles', 'Manajemen Role', 'Role', '/admin/roles', 'shield', 1, (SELECT id FROM iam.permissions WHERE code = 'menu.admin_roles')),
  (iam.random_uuid_v7(), (SELECT id FROM iam.menu_sections WHERE key = 'admin'), 'admin-menus', 'Manajemen Menu', 'Menu', '/admin/menus', 'settings', 2, (SELECT id FROM iam.permissions WHERE code = 'menu.admin_menus'))
ON CONFLICT (key) DO NOTHING;

-- 5. Menu actions --------------------------------------------------------------
INSERT INTO iam.menu_actions (id, menu_id, key, label, sort_order, permission_id) VALUES
  (iam.random_uuid_v7(), (SELECT id FROM iam.menus WHERE key = 'orders'), 'create', 'Buat Pesanan', 0, (SELECT id FROM iam.permissions WHERE code = 'ordering.order.create')),
  (iam.random_uuid_v7(), (SELECT id FROM iam.menus WHERE key = 'orders'), 'process', 'Proses', 1, (SELECT id FROM iam.permissions WHERE code = 'ordering.order.process')),
  (iam.random_uuid_v7(), (SELECT id FROM iam.menus WHERE key = 'orders'), 'qc', 'QC', 2, (SELECT id FROM iam.permissions WHERE code = 'ordering.order.qc')),
  (iam.random_uuid_v7(), (SELECT id FROM iam.menus WHERE key = 'orders'), 'ship', 'Kirim', 3, (SELECT id FROM iam.permissions WHERE code = 'ordering.order.ship')),
  (iam.random_uuid_v7(), (SELECT id FROM iam.menus WHERE key = 'orders'), 'pay', 'Bayar', 4, (SELECT id FROM iam.permissions WHERE code = 'ordering.order.pay')),
  (iam.random_uuid_v7(), (SELECT id FROM iam.menus WHERE key = 'customers'), 'create', 'Tambah', 0, (SELECT id FROM iam.permissions WHERE code = 'crm.customer.create')),
  (iam.random_uuid_v7(), (SELECT id FROM iam.menus WHERE key = 'customers'), 'update', 'Ubah', 1, (SELECT id FROM iam.permissions WHERE code = 'crm.customer.update')),
  (iam.random_uuid_v7(), (SELECT id FROM iam.menus WHERE key = 'customers'), 'delete', 'Hapus', 2, (SELECT id FROM iam.permissions WHERE code = 'crm.customer.delete')),
  (iam.random_uuid_v7(), (SELECT id FROM iam.menus WHERE key = 'payments'), 'create', 'Catat Pembayaran', 0, (SELECT id FROM iam.permissions WHERE code = 'billing.payment.create')),
  (iam.random_uuid_v7(), (SELECT id FROM iam.menus WHERE key = 'payments'), 'verify', 'Verifikasi', 1, (SELECT id FROM iam.permissions WHERE code = 'billing.payment.verify')),
  (iam.random_uuid_v7(), (SELECT id FROM iam.menus WHERE key = 'payments'), 'void', 'Void', 2, (SELECT id FROM iam.permissions WHERE code = 'billing.payment.void')),
  (iam.random_uuid_v7(), (SELECT id FROM iam.menus WHERE key = 'reporting'), 'export', 'Export XLSX', 0, (SELECT id FROM iam.permissions WHERE code = 'reporting.export')),
  (iam.random_uuid_v7(), (SELECT id FROM iam.menus WHERE key = 'admin-users'), 'manage', 'Kelola User', 0, (SELECT id FROM iam.permissions WHERE code = 'iam.user.manage')),
  (iam.random_uuid_v7(), (SELECT id FROM iam.menus WHERE key = 'admin-roles'), 'manage', 'Kelola Role', 0, (SELECT id FROM iam.permissions WHERE code = 'iam.role.manage')),
  (iam.random_uuid_v7(), (SELECT id FROM iam.menus WHERE key = 'admin-menus'), 'manage', 'Kelola Menu', 0, (SELECT id FROM iam.permissions WHERE code = 'iam.menu.manage'))
ON CONFLICT (menu_id, key) DO NOTHING;

-- 6. Endpoint authorization policies -------------------------------------------
-- Public protocol endpoints.
INSERT INTO iam.endpoint_permissions (id, method, path_pattern, is_public) VALUES
  (iam.random_uuid_v7(), 'GET', '/api/v1/iam/auth/google/start', true),
  (iam.random_uuid_v7(), 'GET', '/api/v1/iam/auth/google/callback', true),
  (iam.random_uuid_v7(), 'POST', '/api/v1/iam/refresh', true),
  (iam.random_uuid_v7(), 'POST', '/api/v1/iam/logout', true),
  (iam.random_uuid_v7(), 'POST', '/api/v1/iam/dev/login', true),
  (iam.random_uuid_v7(), 'POST', '/api/v1/billing/qris/webhook', true)
ON CONFLICT (method, path_pattern) DO NOTHING;

-- Authenticated-only (no specific permission required).
INSERT INTO iam.endpoint_permissions (id, method, path_pattern, is_public) VALUES
  (iam.random_uuid_v7(), 'GET', '/api/v1/iam/me', false),
  (iam.random_uuid_v7(), 'GET', '/api/v1/iam/navigation', false)
ON CONFLICT (method, path_pattern) DO NOTHING;

-- Function to insert a policy row with a permission code.
CREATE OR REPLACE FUNCTION iam.seed_endpoint_policy(p_method TEXT, p_path TEXT, p_code TEXT)
RETURNS VOID LANGUAGE plpgsql AS $$
BEGIN
  INSERT INTO iam.endpoint_permissions (id, method, path_pattern, permission_code, is_public)
  VALUES (iam.random_uuid_v7(), p_method, p_path, p_code, false)
  ON CONFLICT (method, path_pattern) DO NOTHING;
END $$;

SELECT iam.seed_endpoint_policy('GET',    '/api/v1/crm/customers/', 'api.crm.customer.read');
SELECT iam.seed_endpoint_policy('GET',    '/api/v1/crm/customers/search', 'api.crm.customer.read');
SELECT iam.seed_endpoint_policy('GET',    '/api/v1/crm/customers/:id', 'api.crm.customer.read');
SELECT iam.seed_endpoint_policy('POST',   '/api/v1/crm/customers/', 'api.crm.customer.write');
SELECT iam.seed_endpoint_policy('PUT',    '/api/v1/crm/customers/:id', 'api.crm.customer.write');
SELECT iam.seed_endpoint_policy('PATCH',  '/api/v1/crm/customers/:id/archive', 'api.crm.customer.write');
SELECT iam.seed_endpoint_policy('DELETE', '/api/v1/crm/customers/:id', 'api.crm.customer.write');

SELECT iam.seed_endpoint_policy('GET',    '/api/v1/crm/surcharges/', 'api.crm.surcharge.read');
SELECT iam.seed_endpoint_policy('GET',    '/api/v1/crm/surcharges/search', 'api.crm.surcharge.read');
SELECT iam.seed_endpoint_policy('GET',    '/api/v1/crm/surcharges/:id', 'api.crm.surcharge.read');
SELECT iam.seed_endpoint_policy('POST',   '/api/v1/crm/surcharges/', 'api.crm.surcharge.write');
SELECT iam.seed_endpoint_policy('PUT',    '/api/v1/crm/surcharges/:id', 'api.crm.surcharge.write');
SELECT iam.seed_endpoint_policy('PATCH',  '/api/v1/crm/surcharges/:id/archive', 'api.crm.surcharge.write');
SELECT iam.seed_endpoint_policy('DELETE', '/api/v1/crm/surcharges/:id', 'api.crm.surcharge.write');

SELECT iam.seed_endpoint_policy('GET',    '/api/v1/crm/price-lists/', 'api.crm.pricelist.read');
SELECT iam.seed_endpoint_policy('GET',    '/api/v1/crm/price-lists/search', 'api.crm.pricelist.read');
SELECT iam.seed_endpoint_policy('GET',    '/api/v1/crm/price-lists/available-customers', 'api.crm.pricelist.read');
SELECT iam.seed_endpoint_policy('GET',    '/api/v1/crm/price-lists/:id', 'api.crm.pricelist.read');
SELECT iam.seed_endpoint_policy('POST',   '/api/v1/crm/price-lists/', 'api.crm.pricelist.write');
SELECT iam.seed_endpoint_policy('PUT',    '/api/v1/crm/price-lists/:id', 'api.crm.pricelist.write');
SELECT iam.seed_endpoint_policy('PATCH',  '/api/v1/crm/price-lists/:id/archive', 'api.crm.pricelist.write');
SELECT iam.seed_endpoint_policy('DELETE', '/api/v1/crm/price-lists/:id', 'api.crm.pricelist.write');

SELECT iam.seed_endpoint_policy('POST',   '/api/v1/supporting/assets/upload-keys', 'api.supporting.asset.write');
SELECT iam.seed_endpoint_policy('POST',   '/api/v1/supporting/assets/', 'api.supporting.asset.write');
SELECT iam.seed_endpoint_policy('GET',    '/api/v1/supporting/assets/', 'api.supporting.asset.read');
SELECT iam.seed_endpoint_policy('GET',    '/api/v1/supporting/assets/:id', 'api.supporting.asset.read');
SELECT iam.seed_endpoint_policy('POST',   '/api/v1/supporting/assets/:id/access-links', 'api.supporting.asset.read');
SELECT iam.seed_endpoint_policy('GET',    '/api/v1/supporting/assets/:id/view', 'api.supporting.asset.read');
SELECT iam.seed_endpoint_policy('GET',    '/api/v1/supporting/assets/:id/download', 'api.supporting.asset.read');
SELECT iam.seed_endpoint_policy('DELETE', '/api/v1/supporting/assets/:id', 'api.supporting.asset.write');

SELECT iam.seed_endpoint_policy('GET',    '/api/v1/fulfillment/couriers/', 'api.fulfillment.courier.read');
SELECT iam.seed_endpoint_policy('GET',    '/api/v1/fulfillment/couriers/search', 'api.fulfillment.courier.read');
SELECT iam.seed_endpoint_policy('GET',    '/api/v1/fulfillment/couriers/ongoing-counts', 'api.fulfillment.courier.read');
SELECT iam.seed_endpoint_policy('GET',    '/api/v1/fulfillment/couriers/:id', 'api.fulfillment.courier.read');
SELECT iam.seed_endpoint_policy('GET',    '/api/v1/fulfillment/couriers/:id/shipments', 'api.fulfillment.courier.read');
SELECT iam.seed_endpoint_policy('PATCH',  '/api/v1/fulfillment/couriers/:id/status', 'api.fulfillment.courier.write');
SELECT iam.seed_endpoint_policy('GET',    '/api/v1/fulfillment/couriers/:id/services', 'api.fulfillment.courier.read');
SELECT iam.seed_endpoint_policy('POST',   '/api/v1/fulfillment/couriers/:id/services', 'api.fulfillment.courier.write');
SELECT iam.seed_endpoint_policy('PUT',    '/api/v1/fulfillment/couriers/:id/services/:service_id', 'api.fulfillment.courier.write');
SELECT iam.seed_endpoint_policy('PATCH',  '/api/v1/fulfillment/couriers/:id/services/:service_id/status', 'api.fulfillment.courier.write');

SELECT iam.seed_endpoint_policy('GET',    '/api/v1/fulfillment/shipments/', 'api.fulfillment.shipment.read');
SELECT iam.seed_endpoint_policy('POST',   '/api/v1/fulfillment/shipments/', 'api.fulfillment.shipment.write');
SELECT iam.seed_endpoint_policy('GET',    '/api/v1/fulfillment/shipments/:id', 'api.fulfillment.shipment.read');
SELECT iam.seed_endpoint_policy('PATCH',  '/api/v1/fulfillment/shipments/:id/status', 'api.fulfillment.shipment.write');
SELECT iam.seed_endpoint_policy('PUT',    '/api/v1/fulfillment/shipments/:id/status', 'api.fulfillment.shipment.write');
SELECT iam.seed_endpoint_policy('PATCH',  '/api/v1/fulfillment/shipments/:id/receipt', 'api.fulfillment.shipment.write');
SELECT iam.seed_endpoint_policy('PUT',    '/api/v1/fulfillment/shipments/:id/receipt', 'api.fulfillment.shipment.write');
SELECT iam.seed_endpoint_policy('PATCH',  '/api/v1/fulfillment/shipments/:id/packages/:package_id/status', 'api.fulfillment.shipment.write');

SELECT iam.seed_endpoint_policy('GET',    '/api/v1/billing/payments/', 'api.billing.payment.read');
SELECT iam.seed_endpoint_policy('GET',    '/api/v1/billing/payments/:id', 'api.billing.payment.read');
SELECT iam.seed_endpoint_policy('POST',   '/api/v1/billing/payments/', 'api.billing.payment.write');
SELECT iam.seed_endpoint_policy('POST',   '/api/v1/billing/payments/:id/verify', 'api.billing.payment.write');
SELECT iam.seed_endpoint_policy('POST',   '/api/v1/billing/payments/:id/void', 'api.billing.payment.write');
SELECT iam.seed_endpoint_policy('POST',   '/api/v1/billing/qris/payments', 'api.billing.payment.write');
SELECT iam.seed_endpoint_policy('GET',    '/api/v1/billing/qris/payments/:paymentId/status', 'api.billing.payment.read');
SELECT iam.seed_endpoint_policy('GET',    '/api/v1/billing/payment-gateways/', 'api.billing.gateway.read');
SELECT iam.seed_endpoint_policy('GET',    '/api/v1/billing/payment-gateways/:id', 'api.billing.gateway.read');
SELECT iam.seed_endpoint_policy('PATCH',  '/api/v1/billing/payment-gateways/:id/status', 'api.billing.gateway.write');
SELECT iam.seed_endpoint_policy('GET',    '/api/v1/ordering/orders/', 'api.ordering.order.read');
SELECT iam.seed_endpoint_policy('GET',    '/api/v1/ordering/orders/:id', 'api.ordering.order.read');

SELECT iam.seed_endpoint_policy('GET',    '/api/v1/ordering/orders/', 'api.ordering.order.read');
SELECT iam.seed_endpoint_policy('GET',    '/api/v1/ordering/orders/available-customers', 'api.ordering.order.read');
SELECT iam.seed_endpoint_policy('GET',    '/api/v1/ordering/orders/:id', 'api.ordering.order.read');
SELECT iam.seed_endpoint_policy('POST',   '/api/v1/ordering/orders/', 'api.ordering.order.write');
SELECT iam.seed_endpoint_policy('PUT',    '/api/v1/ordering/orders/:id', 'api.ordering.order.write');
SELECT iam.seed_endpoint_policy('PATCH',  '/api/v1/ordering/orders/:id/archive', 'api.ordering.order.write');
SELECT iam.seed_endpoint_policy('DELETE', '/api/v1/ordering/orders/:id', 'api.ordering.order.write');
SELECT iam.seed_endpoint_policy('POST',   '/api/v1/ordering/orders/:id/process', 'api.ordering.order.write');
SELECT iam.seed_endpoint_policy('PATCH',  '/api/v1/ordering/orders/:id/qc', 'api.ordering.order.write');
SELECT iam.seed_endpoint_policy('POST',   '/api/v1/ordering/orders/:id/ship', 'api.ordering.order.write');
SELECT iam.seed_endpoint_policy('POST',   '/api/v1/ordering/orders/:id/complete', 'api.ordering.order.write');
SELECT iam.seed_endpoint_policy('POST',   '/api/v1/ordering/orders/:id/pay', 'api.ordering.order.pay');

SELECT iam.seed_endpoint_policy('POST',   '/api/v1/supporting/audit-logs/', 'api.supporting.audit.write');
SELECT iam.seed_endpoint_policy('GET',    '/api/v1/supporting/audit-logs/', 'api.supporting.audit.read');
SELECT iam.seed_endpoint_policy('GET',    '/api/v1/supporting/notifications/', 'api.supporting.notification.read');
SELECT iam.seed_endpoint_policy('PUT',    '/api/v1/supporting/notifications/read-all', 'api.supporting.notification.read');
SELECT iam.seed_endpoint_policy('PUT',    '/api/v1/supporting/notifications/:id/read', 'api.supporting.notification.read');

SELECT iam.seed_endpoint_policy('GET',    '/api/v1/reporting/dashboard', 'api.reporting.read');
SELECT iam.seed_endpoint_policy('GET',    '/api/v1/reporting/preview', 'api.reporting.read');
SELECT iam.seed_endpoint_policy('GET',    '/api/v1/reporting/export', 'api.reporting.export');

SELECT iam.seed_endpoint_policy('GET',    '/api/v1/iam/users/', 'api.iam.user.manage');
SELECT iam.seed_endpoint_policy('POST',   '/api/v1/iam/users/:id/approve', 'api.iam.user.manage');
SELECT iam.seed_endpoint_policy('POST',   '/api/v1/iam/users/:id/reject', 'api.iam.user.manage');
SELECT iam.seed_endpoint_policy('PUT',    '/api/v1/iam/users/:id/roles', 'api.iam.user.manage');
SELECT iam.seed_endpoint_policy('PATCH',  '/api/v1/iam/users/:id/status', 'api.iam.user.manage');
SELECT iam.seed_endpoint_policy('GET',    '/api/v1/iam/roles/', 'api.iam.role.manage');
SELECT iam.seed_endpoint_policy('POST',   '/api/v1/iam/roles/', 'api.iam.role.manage');
SELECT iam.seed_endpoint_policy('PUT',    '/api/v1/iam/roles/:id', 'api.iam.role.manage');
SELECT iam.seed_endpoint_policy('DELETE', '/api/v1/iam/roles/:id', 'api.iam.role.manage');
SELECT iam.seed_endpoint_policy('PUT',    '/api/v1/iam/roles/:id/permissions', 'api.iam.role.manage');
SELECT iam.seed_endpoint_policy('GET',    '/api/v1/iam/permissions', 'api.iam.role.manage');
SELECT iam.seed_endpoint_policy('GET',    '/api/v1/iam/menu-sections/', 'api.iam.menu.manage');
SELECT iam.seed_endpoint_policy('POST',   '/api/v1/iam/menu-sections/', 'api.iam.menu.manage');
SELECT iam.seed_endpoint_policy('PUT',    '/api/v1/iam/menu-sections/:id', 'api.iam.menu.manage');
SELECT iam.seed_endpoint_policy('DELETE', '/api/v1/iam/menu-sections/:id', 'api.iam.menu.manage');
SELECT iam.seed_endpoint_policy('GET',    '/api/v1/iam/menus/', 'api.iam.menu.manage');
SELECT iam.seed_endpoint_policy('POST',   '/api/v1/iam/menus/', 'api.iam.menu.manage');
SELECT iam.seed_endpoint_policy('PUT',    '/api/v1/iam/menus/:id', 'api.iam.menu.manage');
SELECT iam.seed_endpoint_policy('DELETE', '/api/v1/iam/menus/:id', 'api.iam.menu.manage');
SELECT iam.seed_endpoint_policy('GET',    '/api/v1/iam/menus/:id/actions', 'api.iam.menu.manage');
SELECT iam.seed_endpoint_policy('POST',   '/api/v1/iam/menus/:id/actions', 'api.iam.menu.manage');
SELECT iam.seed_endpoint_policy('PUT',    '/api/v1/iam/menus/:id/actions/:action_id', 'api.iam.menu.manage');
SELECT iam.seed_endpoint_policy('DELETE', '/api/v1/iam/menus/:id/actions/:action_id', 'api.iam.menu.manage');

DROP FUNCTION IF EXISTS iam.seed_endpoint_policy(TEXT, TEXT, TEXT);
DROP FUNCTION IF EXISTS iam.random_uuid_v7();
