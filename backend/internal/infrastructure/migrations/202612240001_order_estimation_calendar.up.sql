-- 1. Durasi tambahan pada surcharge & price list item (hari, nullable/0).
ALTER TABLE crm.surcharges
    ADD COLUMN IF NOT EXISTS duration_days INT NULL CHECK (duration_days IS NULL OR duration_days >= 0);

ALTER TABLE crm.price_list_items
    ADD COLUMN IF NOT EXISTS duration_days INT NOT NULL DEFAULT 0 CHECK (duration_days >= 0);

-- 2. Snapshot estimasi per item (dipisah dari order_items).
CREATE TABLE IF NOT EXISTS ordering.order_item_estimates (
    order_item_id UUID PRIMARY KEY REFERENCES ordering.order_items(id) ON DELETE CASCADE,
    base_days INT NOT NULL DEFAULT 0 CHECK (base_days >= 0),
    surcharge_days INT NOT NULL DEFAULT 0 CHECK (surcharge_days >= 0),
    total_days INT NOT NULL DEFAULT 0 CHECK (total_days >= 0),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- 3. Timeline pengerjaan order (dipisah dari orders).
CREATE TABLE IF NOT EXISTS ordering.order_timelines (
    order_id UUID PRIMARY KEY REFERENCES ordering.orders(id) ON DELETE CASCADE,
    estimated_days INT NOT NULL DEFAULT 0 CHECK (estimated_days >= 0),
    start_date DATE NULL,
    estimated_end_date DATE NULL,
    paused_at TIMESTAMPTZ NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_order_timelines_active_window
    ON ordering.order_timelines(start_date, estimated_end_date)
    WHERE start_date IS NOT NULL;

-- 4. Riwayat pause order; alasan disimpan terenkripsi (AES-256-GCM envelope).
CREATE TABLE IF NOT EXISTS ordering.order_pauses (
    id UUID PRIMARY KEY,
    order_id UUID NOT NULL REFERENCES ordering.orders(id) ON DELETE CASCADE,
    paused_at TIMESTAMPTZ NOT NULL,
    paused_by_user_id UUID NULL,
    reason_enc TEXT NOT NULL,
    encrypted_dek TEXT NOT NULL,
    kek_version SMALLINT NOT NULL DEFAULT 1,
    resumed_at TIMESTAMPTZ NULL,
    resumed_by_user_id UUID NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_order_pauses_order ON ordering.order_pauses(order_id, paused_at DESC);
CREATE UNIQUE INDEX IF NOT EXISTS idx_order_pauses_one_open
    ON ordering.order_pauses(order_id) WHERE resumed_at IS NULL;

-- 5. Kalender: libur nasional (cuti bersama tidak dihitung), weekend, log sync.
CREATE TABLE IF NOT EXISTS supporting.holidays (
    holiday_date DATE PRIMARY KEY,
    name VARCHAR(150) NOT NULL,
    type VARCHAR(30) NOT NULL DEFAULT 'libur_nasional' CHECK (type IN ('libur_nasional', 'custom')),
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    source VARCHAR(30) NOT NULL DEFAULT 'manual',
    synced_at TIMESTAMPTZ NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS supporting.weekend_days (
    day_of_week SMALLINT PRIMARY KEY CHECK (day_of_week BETWEEN 0 AND 6),
    is_weekend BOOLEAN NOT NULL DEFAULT FALSE,
    updated_by_user_id UUID NULL,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

INSERT INTO supporting.weekend_days (day_of_week, is_weekend) VALUES
    (0, TRUE), (1, FALSE), (2, FALSE), (3, FALSE), (4, FALSE), (5, FALSE), (6, TRUE)
ON CONFLICT (day_of_week) DO NOTHING;

CREATE TABLE IF NOT EXISTS supporting.holiday_sync_logs (
    id UUID PRIMARY KEY,
    year INT NOT NULL,
    source VARCHAR(100) NOT NULL,
    status VARCHAR(20) NOT NULL,
    total_rows INT NOT NULL DEFAULT 0,
    message TEXT NOT NULL DEFAULT '',
    synced_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_holiday_sync_logs_year ON supporting.holiday_sync_logs(year, synced_at DESC);

-- 6. Permissions kalender.
INSERT INTO iam.permissions (id, code, name, kind) VALUES
    (gen_random_uuid(), 'api.calendar.read', 'Baca Kalender & Libur', 'api'),
    (gen_random_uuid(), 'api.calendar.write', 'Kelola Kalender & Libur', 'api')
ON CONFLICT (code) DO NOTHING;

-- Admin boleh baca + tulis; role dengan akses dashboard boleh baca.
INSERT INTO iam.role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM iam.roles r
CROSS JOIN iam.permissions p
WHERE r.slug = 'admin'
  AND p.code IN ('api.calendar.read', 'api.calendar.write')
ON CONFLICT DO NOTHING;

INSERT INTO iam.role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM iam.roles r
CROSS JOIN iam.permissions p
WHERE r.slug IN ('production_staff', 'qc_staff')
  AND p.code = 'api.calendar.read'
ON CONFLICT DO NOTHING;

-- Semua role yang punya menu.dashboard mendapat izin baca kalender.
INSERT INTO iam.role_permissions (role_id, permission_id)
SELECT rp.role_id, p.id
FROM iam.role_permissions rp
JOIN iam.permissions dash ON dash.id = rp.permission_id AND dash.code = 'menu.dashboard'
CROSS JOIN iam.permissions p
WHERE p.code = 'api.calendar.read'
ON CONFLICT DO NOTHING;

-- 7. Endpoint policies.
INSERT INTO iam.endpoint_permissions (id, method, path_pattern, permission_code, is_public) VALUES
    (gen_random_uuid(), 'GET',  '/api/v1/ordering/orders/calendar', 'api.ordering.order.read', FALSE),
    (gen_random_uuid(), 'POST', '/api/v1/ordering/orders/:id/pause', 'api.ordering.order.write', FALSE),
    (gen_random_uuid(), 'POST', '/api/v1/ordering/orders/:id/resume', 'api.ordering.order.write', FALSE),
    (gen_random_uuid(), 'GET',  '/api/v1/calendar/holidays', 'api.calendar.read', FALSE),
    (gen_random_uuid(), 'POST', '/api/v1/calendar/holidays/sync', 'api.calendar.write', FALSE),
    (gen_random_uuid(), 'GET',  '/api/v1/calendar/weekend-days', 'api.calendar.read', FALSE),
    (gen_random_uuid(), 'PUT',  '/api/v1/calendar/weekend-days', 'api.calendar.write', FALSE)
ON CONFLICT (method, path_pattern) DO NOTHING;

-- 8. Seed libur nasional Indonesia 2026 (sumber: rust.am/data/libur-2026.json, SKB 3 Menteri).
-- Hanya libur_nasional; cuti bersama sengaja tidak dimasukkan.
INSERT INTO supporting.holidays (holiday_date, name, type, is_active, source, synced_at) VALUES
    ('2026-01-01', 'Tahun Baru 2026 Masehi', 'libur_nasional', TRUE, 'seed', NOW()),
    ('2026-01-16', 'Isra Mikraj Nabi Muhammad SAW', 'libur_nasional', TRUE, 'seed', NOW()),
    ('2026-02-17', 'Tahun Baru Imlek 2577 Kongzili', 'libur_nasional', TRUE, 'seed', NOW()),
    ('2026-03-19', 'Hari Suci Nyepi (Tahun Baru Saka 1948)', 'libur_nasional', TRUE, 'seed', NOW()),
    ('2026-03-21', 'Idulfitri 1447 H', 'libur_nasional', TRUE, 'seed', NOW()),
    ('2026-03-22', 'Idulfitri 1447 H', 'libur_nasional', TRUE, 'seed', NOW()),
    ('2026-04-03', 'Wafat Yesus Kristus', 'libur_nasional', TRUE, 'seed', NOW()),
    ('2026-04-05', 'Kebangkitan Yesus Kristus (Paskah)', 'libur_nasional', TRUE, 'seed', NOW()),
    ('2026-05-01', 'Hari Buruh Internasional', 'libur_nasional', TRUE, 'seed', NOW()),
    ('2026-05-14', 'Kenaikan Yesus Kristus', 'libur_nasional', TRUE, 'seed', NOW()),
    ('2026-05-27', 'Iduladha 1447 H', 'libur_nasional', TRUE, 'seed', NOW()),
    ('2026-05-31', 'Hari Raya Waisak 2570 BE', 'libur_nasional', TRUE, 'seed', NOW()),
    ('2026-06-01', 'Hari Lahir Pancasila', 'libur_nasional', TRUE, 'seed', NOW()),
    ('2026-06-16', '1 Muharam Tahun Baru Islam 1448 H', 'libur_nasional', TRUE, 'seed', NOW()),
    ('2026-08-17', 'Proklamasi Kemerdekaan', 'libur_nasional', TRUE, 'seed', NOW()),
    ('2026-08-25', 'Maulid Nabi Muhammad SAW', 'libur_nasional', TRUE, 'seed', NOW()),
    ('2026-12-25', 'Kelahiran Yesus Kristus (Natal)', 'libur_nasional', TRUE, 'seed', NOW())
ON CONFLICT (holiday_date) DO NOTHING;


-- Seed libur nasional Indonesia 2027 (sumber: rust.am/data/libur-2027.json, SKB 3 Menteri).
-- Hanya libur_nasional; cuti bersama sengaja tidak dimasukkan.
INSERT INTO supporting.holidays (holiday_date, name, type, is_active, source, synced_at) VALUES
    ('2027-01-01', 'Tahun Baru 2027 Masehi', 'libur_nasional', TRUE, 'seed', NOW()),
    ('2027-01-05', 'Isra Mikraj Nabi Muhammad SAW', 'libur_nasional', TRUE, 'seed', NOW()),
    ('2027-02-06', 'Tahun Baru Imlek 2578 Kongzili', 'libur_nasional', TRUE, 'seed', NOW()),
    ('2027-03-08', 'Hari Suci Nyepi (Tahun Baru Saka 1949)', 'libur_nasional', TRUE, 'seed', NOW()),
    ('2027-03-10', 'Idulfitri 1448 H', 'libur_nasional', TRUE, 'seed', NOW()),
    ('2027-03-11', 'Idulfitri 1448 H', 'libur_nasional', TRUE, 'seed', NOW()),
    ('2027-03-26', 'Wafat Yesus Kristus', 'libur_nasional', TRUE, 'seed', NOW()),
    ('2027-03-28', 'Kebangkitan Yesus Kristus (Paskah)', 'libur_nasional', TRUE, 'seed', NOW()),
    ('2027-05-01', 'Hari Buruh Internasional', 'libur_nasional', TRUE, 'seed', NOW()),
    ('2027-05-06', 'Kenaikan Yesus Kristus', 'libur_nasional', TRUE, 'seed', NOW()),
    ('2027-05-17', 'Iduladha 1448 H', 'libur_nasional', TRUE, 'seed', NOW()),
    ('2027-05-20', 'Hari Raya Waisak 2571 BE', 'libur_nasional', TRUE, 'seed', NOW()),
    ('2027-06-01', 'Hari Lahir Pancasila', 'libur_nasional', TRUE, 'seed', NOW()),
    ('2027-06-06', '1 Muharam Tahun Baru Islam 1449 H', 'libur_nasional', TRUE, 'seed', NOW()),
    ('2027-08-15', 'Maulid Nabi Muhammad SAW', 'libur_nasional', TRUE, 'seed', NOW()),
    ('2027-08-17', 'Proklamasi Kemerdekaan', 'libur_nasional', TRUE, 'seed', NOW()),
    ('2027-12-25', 'Kelahiran Yesus Kristus (Natal)', 'libur_nasional', TRUE, 'seed', NOW()),
    ('2027-12-26', 'Isra Mikraj Nabi Muhammad SAW', 'libur_nasional', TRUE, 'seed', NOW())
ON CONFLICT (holiday_date) DO NOTHING;

-- 9. Backfill timeline untuk order lama (estimated 0).
INSERT INTO ordering.order_timelines (order_id, estimated_days, created_at, updated_at)
SELECT o.id, 0, o.created_at, NOW()
FROM ordering.orders o
ON CONFLICT (order_id) DO NOTHING;
