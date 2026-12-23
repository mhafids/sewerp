-- Extend ordering.orders with full order fields, AES-256-GCM encryption, and global+per-order chaining
ALTER TABLE ordering.orders
    ADD COLUMN IF NOT EXISTS code VARCHAR(32) UNIQUE,
    ADD COLUMN IF NOT EXISTS name_enc TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS name_blind_index TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS customer_name_enc TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS customer_code VARCHAR(40) NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS price_list_id UUID NULL REFERENCES crm.price_lists(id) ON DELETE SET NULL,
    ADD COLUMN IF NOT EXISTS price_list_name_enc TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS description_enc TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS shipping_fee BIGINT NOT NULL DEFAULT 0 CHECK (shipping_fee >= 0),
    ADD COLUMN IF NOT EXISTS per_order_surcharge_ids JSONB NOT NULL DEFAULT '[]'::jsonb,
    ADD COLUMN IF NOT EXISTS subtotal_items BIGINT NOT NULL DEFAULT 0 CHECK (subtotal_items >= 0),
    ADD COLUMN IF NOT EXISTS total_per_order_surcharges BIGINT NOT NULL DEFAULT 0 CHECK (total_per_order_surcharges >= 0),
    ADD COLUMN IF NOT EXISTS grand_total BIGINT NOT NULL DEFAULT 0 CHECK (grand_total >= 0),
    ADD COLUMN IF NOT EXISTS is_archived BOOLEAN NOT NULL DEFAULT false,
    ADD COLUMN IF NOT EXISTS qc_ready BOOLEAN NOT NULL DEFAULT false,
    ADD COLUMN IF NOT EXISTS prev_order_id UUID NOT NULL DEFAULT '00000000-0000-0000-0000-000000000000',
    ADD COLUMN IF NOT EXISTS order_hash CHAR(64) NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS encrypted_dek TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS kek_version SMALLINT NOT NULL DEFAULT 1;

CREATE INDEX IF NOT EXISTS idx_ord_orders_archived ON ordering.orders(is_archived) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_ord_orders_name_blind ON ordering.orders(name_blind_index) WHERE name_blind_index <> '';

-- Order Items
CREATE TABLE IF NOT EXISTS ordering.order_items (
    id UUID PRIMARY KEY,
    order_id UUID NOT NULL REFERENCES ordering.orders(id) ON DELETE CASCADE,
    price_list_item_id UUID NULL,
    sku VARCHAR(50) NULL,
    product_name_enc TEXT NOT NULL,
    description_enc TEXT NOT NULL,
    mockups_enc TEXT NOT NULL DEFAULT '',
    per_item_surcharge_ids JSONB NOT NULL DEFAULT '[]'::jsonb,
    total_qty INT NOT NULL CHECK (total_qty >= 0),
    subtotal BIGINT NOT NULL CHECK (subtotal >= 0),
    encrypted_dek TEXT NOT NULL,
    kek_version SMALLINT NOT NULL DEFAULT 1,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_ord_items_order ON ordering.order_items(order_id);

-- Order Item Sizes
CREATE TABLE IF NOT EXISTS ordering.order_item_sizes (
    id UUID PRIMARY KEY,
    order_item_id UUID NOT NULL REFERENCES ordering.order_items(id) ON DELETE CASCADE,
    size VARCHAR(30) NOT NULL,
    qty INT NOT NULL CHECK (qty >= 1),
    unit_price BIGINT NOT NULL CHECK (unit_price >= 0),
    per_size_surcharge_ids JSONB NOT NULL DEFAULT '[]'::jsonb,
    subtotal BIGINT NOT NULL CHECK (subtotal >= 0)
);

CREATE INDEX IF NOT EXISTS idx_ord_item_sizes_item ON ordering.order_item_sizes(order_item_id);

-- Order Shipments
CREATE TABLE IF NOT EXISTS ordering.order_shipments (
    id UUID PRIMARY KEY,
    order_id UUID NOT NULL UNIQUE REFERENCES ordering.orders(id) ON DELETE CASCADE,
    fulfillment_shipment_id UUID NULL,
    courier_id UUID NOT NULL,
    courier_name VARCHAR(120) NOT NULL,
    service_id UUID NULL,
    service_name VARCHAR(120) NULL,
    weight_grams INT NOT NULL CHECK (weight_grams > 0),
    length_cm INT NOT NULL CHECK (length_cm > 0),
    width_cm INT NOT NULL CHECK (width_cm > 0),
    height_cm INT NOT NULL CHECK (height_cm > 0),
    dimensions_cm VARCHAR(60) NOT NULL,
    tracking_number_enc TEXT NOT NULL,
    tracking_number_blind_index TEXT NOT NULL DEFAULT '',
    receipt_photos_enc TEXT NOT NULL,
    encrypted_dek TEXT NOT NULL,
    kek_version SMALLINT NOT NULL DEFAULT 1,
    shipped_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Blockchain-style append-only Order Blocks
CREATE TABLE IF NOT EXISTS ordering.order_blocks (
    id UUID PRIMARY KEY,
    order_id UUID NOT NULL REFERENCES ordering.orders(id) ON DELETE CASCADE,
    block_index INT NOT NULL CHECK (block_index >= 0),
    prev_block_id UUID NOT NULL DEFAULT '00000000-0000-0000-0000-000000000000',
    prev_hash CHAR(64) NOT NULL,
    block_hash CHAR(64) NOT NULL,
    event_type VARCHAR(50) NOT NULL,
    from_status VARCHAR(30) NULL,
    to_status VARCHAR(30) NOT NULL,
    action_label VARCHAR(100) NOT NULL,
    payload_enc TEXT NOT NULL,
    encrypted_dek TEXT NOT NULL,
    kek_version SMALLINT NOT NULL DEFAULT 1,
    actor_name VARCHAR(100) NOT NULL DEFAULT 'System',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (order_id, block_index)
);

CREATE INDEX IF NOT EXISTS idx_ord_blocks_order ON ordering.order_blocks(order_id, block_index ASC);

-- Backfill legacy ordering.orders rows safely
UPDATE ordering.orders
SET
    code = COALESCE(code, order_number),
    grand_total = CASE WHEN grand_total = 0 THEN total_amount ELSE grand_total END,
    subtotal_items = CASE WHEN subtotal_items = 0 THEN total_amount ELSE subtotal_items END
WHERE code IS NULL OR grand_total = 0 OR subtotal_items = 0;

-- ===========================================================================
-- Performance indexes (search + sort on ordering.orders)
-- ===========================================================================
CREATE INDEX IF NOT EXISTS idx_ord_orders_created
    ON ordering.orders(created_at DESC) WHERE deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_ord_orders_status_created
    ON ordering.orders(status, created_at DESC) WHERE deleted_at IS NULL;

-- trigram indexes for ILIKE '%search%' on the list endpoint
CREATE INDEX IF NOT EXISTS idx_ord_orders_code_trgm
    ON ordering.orders USING GIN (LOWER(code) gin_trgm_ops);
CREATE INDEX IF NOT EXISTS idx_ord_orders_order_number_trgm
    ON ordering.orders USING GIN (LOWER(order_number) gin_trgm_ops);
CREATE INDEX IF NOT EXISTS idx_ord_orders_cust_name_trgm
    ON ordering.orders USING GIN (LOWER(customer_name_snapshot) gin_trgm_ops);

-- ===========================================================================
-- Reporting materialized views (refreshed every 5 min by the API refresher;
-- unique indexes are required for REFRESH ... CONCURRENTLY)
-- ===========================================================================
CREATE SCHEMA IF NOT EXISTS reporting;

CREATE MATERIALIZED VIEW reporting.daily_order_stats AS
SELECT
    (created_at AT TIME ZONE 'Asia/Jakarta')::date AS stat_date,
    customer_id,
    status,
    payment_status,
    COUNT(*)                                  AS order_count,
    COALESCE(SUM(GREATEST(grand_total, total_amount)), 0) AS omset,
    COALESCE(SUM(shipping_fee), 0)            AS shipping_fee,
    COALESCE(SUM(paid_amount), 0)             AS paid_amount
FROM ordering.orders
WHERE deleted_at IS NULL
GROUP BY 1, 2, 3, 4;

CREATE UNIQUE INDEX uq_reporting_daily_order_stats
    ON reporting.daily_order_stats (stat_date, customer_id, status, payment_status);
CREATE INDEX idx_reporting_daily_order_stats_date
    ON reporting.daily_order_stats (stat_date);

CREATE MATERIALIZED VIEW reporting.daily_payment_stats AS
SELECT
    (created_at AT TIME ZONE 'Asia/Jakarta')::date AS stat_date,
    payment_method,
    COUNT(*)                    AS payment_count,
    COALESCE(SUM(amount), 0)    AS amount,
    COALESCE(SUM(gateway_fee), 0) AS gateway_fee,
    COALESCE(SUM(net_amount), 0)  AS net_amount
FROM billing.payments
WHERE is_voided = false AND status = 'verified'
GROUP BY 1, 2;

CREATE UNIQUE INDEX uq_reporting_daily_payment_stats
    ON reporting.daily_payment_stats (stat_date, payment_method);

CREATE MATERIALIZED VIEW reporting.daily_customer_stats AS
SELECT
    (created_at AT TIME ZONE 'Asia/Jakarta')::date AS stat_date,
    customer_id,
    MAX(customer_name_snapshot) AS customer_name,
    COUNT(*)                    AS order_count,
    COALESCE(SUM(GREATEST(grand_total, total_amount)), 0) AS omset,
    COALESCE(SUM(paid_amount), 0) AS paid_amount
FROM ordering.orders
WHERE deleted_at IS NULL AND status <> 'draft'
GROUP BY 1, 2;

CREATE UNIQUE INDEX uq_reporting_daily_customer_stats
    ON reporting.daily_customer_stats (stat_date, customer_id);
