CREATE TABLE crm.surcharges (
    id UUID PRIMARY KEY,
    code VARCHAR(32) NOT NULL UNIQUE,
    name VARCHAR(120) NOT NULL,
    scope VARCHAR(20) NOT NULL CHECK (scope IN ('per_size', 'per_order', 'per_item')),
    status VARCHAR(20) NOT NULL CHECK (status IN ('active', 'archived')),
    amount_enc TEXT NOT NULL,
    description_enc TEXT NULL,
    encrypted_dek TEXT NOT NULL,
    kek_version SMALLINT NOT NULL DEFAULT 1,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ NULL
);

CREATE INDEX idx_crm_surcharges_filters ON crm.surcharges(status, scope, created_at DESC) WHERE deleted_at IS NULL;
CREATE INDEX idx_crm_surcharges_name_fts ON crm.surcharges USING GIN (to_tsvector('simple', name)) WHERE deleted_at IS NULL;
CREATE INDEX idx_crm_surcharges_name_trgm ON crm.surcharges USING GIN (LOWER(name) gin_trgm_ops) WHERE deleted_at IS NULL;
CREATE INDEX idx_crm_surcharges_code_trgm ON crm.surcharges USING GIN (LOWER(code) gin_trgm_ops) WHERE deleted_at IS NULL;

CREATE TABLE crm.price_lists (
    id UUID PRIMARY KEY,
    code VARCHAR(32) NOT NULL UNIQUE,
    name VARCHAR(120) NOT NULL,
    customer_id UUID NOT NULL REFERENCES crm.customers(id),
    status VARCHAR(20) NOT NULL CHECK (status IN ('active', 'archived')),
    has_upcharge BOOLEAN NOT NULL DEFAULT false,
    item_count INT NOT NULL DEFAULT 0,
    description_enc TEXT NULL,
    encrypted_dek TEXT NOT NULL,
    kek_version SMALLINT NOT NULL DEFAULT 1,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ NULL
);

CREATE INDEX idx_crm_pl_filters ON crm.price_lists(status, has_upcharge, customer_id, created_at DESC) WHERE deleted_at IS NULL;
CREATE INDEX idx_crm_pl_customer_active ON crm.price_lists(customer_id, name ASC) WHERE deleted_at IS NULL AND status = 'active';
CREATE INDEX idx_crm_pl_name_fts ON crm.price_lists USING GIN (to_tsvector('simple', name)) WHERE deleted_at IS NULL;
CREATE INDEX idx_crm_pl_name_trgm ON crm.price_lists USING GIN (LOWER(name) gin_trgm_ops) WHERE deleted_at IS NULL;
CREATE INDEX idx_crm_pl_code_trgm ON crm.price_lists USING GIN (LOWER(code) gin_trgm_ops) WHERE deleted_at IS NULL;

CREATE TABLE crm.price_list_items (
    id UUID PRIMARY KEY,
    price_list_id UUID NOT NULL REFERENCES crm.price_lists(id) ON DELETE CASCADE,
    sort_order INT NOT NULL DEFAULT 0,
    sku_enc TEXT NOT NULL,
    sku_blind_index TEXT NOT NULL,
    item_name_enc TEXT NOT NULL,
    min_qty_enc TEXT NOT NULL,
    unit_price_enc TEXT NOT NULL,
    description_enc TEXT NOT NULL,
    mockups_enc TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_crm_pli_price_list_id ON crm.price_list_items(price_list_id, sort_order ASC);
CREATE UNIQUE INDEX uq_crm_pli_sku_per_pl ON crm.price_list_items(price_list_id, sku_blind_index);

CREATE TABLE crm.price_list_item_surcharges (
    price_list_item_id UUID NOT NULL REFERENCES crm.price_list_items(id) ON DELETE CASCADE,
    surcharge_id UUID NOT NULL REFERENCES crm.surcharges(id),
    sort_order INT NOT NULL DEFAULT 0,
    PRIMARY KEY (price_list_item_id, surcharge_id)
);

CREATE INDEX idx_crm_plis_surcharge_id ON crm.price_list_item_surcharges(surcharge_id);
