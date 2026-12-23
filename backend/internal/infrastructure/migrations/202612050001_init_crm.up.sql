CREATE EXTENSION IF NOT EXISTS pg_trgm;

CREATE SCHEMA IF NOT EXISTS crm;

CREATE TABLE crm.customers (
    id UUID PRIMARY KEY,
    code VARCHAR(32) NOT NULL UNIQUE,
    name VARCHAR(120) NOT NULL,
    category VARCHAR(20) NOT NULL CHECK (category IN ('b2b', 'community', 'retail')),
    status VARCHAR(20) NOT NULL CHECK (status IN ('active', 'archived', 'blacklisted')),
    phone_enc TEXT NOT NULL,
    email_enc TEXT NULL,
    notes_enc TEXT NULL,
    phone_blind_index TEXT NOT NULL,
    encrypted_dek TEXT NOT NULL,
    kek_version SMALLINT NOT NULL DEFAULT 1,
    address_count INT NOT NULL DEFAULT 1,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ NULL
);

CREATE TABLE crm.customer_addresses (
    id UUID PRIMARY KEY,
    customer_id UUID NOT NULL REFERENCES crm.customers(id) ON DELETE CASCADE,
    label_enc TEXT NOT NULL,
    recipient_name_enc TEXT NOT NULL,
    recipient_phone_enc TEXT NOT NULL,
    street_enc TEXT NOT NULL,
    city_enc TEXT NOT NULL,
    province_enc TEXT NOT NULL,
    postal_code_enc TEXT NOT NULL,
    is_default BOOLEAN NOT NULL DEFAULT false,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE UNIQUE INDEX uq_crm_addr_one_default ON crm.customer_addresses(customer_id) WHERE is_default = true;
CREATE INDEX idx_crm_addr_customer_id ON crm.customer_addresses(customer_id);
CREATE INDEX idx_crm_cust_filters ON crm.customers(status, category, address_count, created_at DESC) WHERE deleted_at IS NULL;
CREATE INDEX idx_crm_cust_phone_blind ON crm.customers(phone_blind_index) WHERE deleted_at IS NULL;
CREATE INDEX idx_crm_cust_name_fts ON crm.customers USING GIN (to_tsvector('simple', name)) WHERE deleted_at IS NULL;
CREATE INDEX idx_crm_cust_name_trgm ON crm.customers USING GIN (LOWER(name) gin_trgm_ops) WHERE deleted_at IS NULL;
CREATE INDEX idx_crm_cust_code_trgm ON crm.customers USING GIN (LOWER(code) gin_trgm_ops) WHERE deleted_at IS NULL;
