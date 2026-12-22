DROP TABLE IF EXISTS ordering.order_blocks;
DROP TABLE IF EXISTS ordering.order_shipments;
DROP TABLE IF EXISTS ordering.order_item_sizes;
DROP TABLE IF EXISTS ordering.order_items;

ALTER TABLE ordering.orders
    DROP COLUMN IF EXISTS code,
    DROP COLUMN IF EXISTS name_enc,
    DROP COLUMN IF EXISTS name_blind_index,
    DROP COLUMN IF EXISTS customer_name_enc,
    DROP COLUMN IF EXISTS customer_code,
    DROP COLUMN IF EXISTS price_list_id,
    DROP COLUMN IF EXISTS price_list_name_enc,
    DROP COLUMN IF EXISTS description_enc,
    DROP COLUMN IF EXISTS shipping_fee,
    DROP COLUMN IF EXISTS per_order_surcharge_ids,
    DROP COLUMN IF EXISTS subtotal_items,
    DROP COLUMN IF EXISTS total_per_order_surcharges,
    DROP COLUMN IF EXISTS grand_total,
    DROP COLUMN IF EXISTS is_archived,
    DROP COLUMN IF EXISTS qc_ready,
    DROP COLUMN IF EXISTS prev_order_id,
    DROP COLUMN IF EXISTS order_hash,
    DROP COLUMN IF EXISTS encrypted_dek,
    DROP COLUMN IF EXISTS kek_version;
DROP MATERIALIZED VIEW IF EXISTS reporting.daily_customer_stats;
DROP MATERIALIZED VIEW IF EXISTS reporting.daily_payment_stats;
DROP MATERIALIZED VIEW IF EXISTS reporting.daily_order_stats;
DROP SCHEMA IF EXISTS reporting CASCADE;
DROP INDEX IF EXISTS ordering.idx_ord_orders_cust_name_trgm;
DROP INDEX IF EXISTS ordering.idx_ord_orders_order_number_trgm;
DROP INDEX IF EXISTS ordering.idx_ord_orders_code_trgm;
DROP INDEX IF EXISTS ordering.idx_ord_orders_status_created;
DROP INDEX IF EXISTS ordering.idx_ord_orders_created;
