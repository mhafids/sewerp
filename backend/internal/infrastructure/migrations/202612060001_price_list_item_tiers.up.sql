CREATE TABLE crm.price_list_item_tiers (
    id UUID PRIMARY KEY,
    price_list_item_id UUID NOT NULL REFERENCES crm.price_list_items(id) ON DELETE CASCADE,
    sort_order INT NOT NULL DEFAULT 0,
    min_qty_enc TEXT NOT NULL,
    unit_price_enc TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_crm_plit_item_sort ON crm.price_list_item_tiers(price_list_item_id, sort_order ASC);
CREATE UNIQUE INDEX uq_crm_plit_item_sort ON crm.price_list_item_tiers(price_list_item_id, sort_order);
