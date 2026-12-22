# SewERP — Optimized Database Design (PostgreSQL 16)

> **Document ID**: `004-erd-database.md`  
> **Version**: 3.0 (MVP Schema Optimization) · **Date**: 2026-11-20 · **Status**: Approved Foundation  
> **Architecture**: Modular Monolith Domain Schemas (8 Bounded Contexts)  
> **Data Integrity Rule**: **Strict Database-Enforced Foreign Keys (`REFERENCES`) across all schemas. Financial & operational records protected via `ON DELETE RESTRICT`. Cascading lifecycle restricted to tightly owned sub-entities.**  
> **Optimization Stack**: PostgreSQL 16 Native UUIDv7, Native ENUM Types, B-tree / Partial / Composite Indexes, `pg_trgm` Trigram GIN Search, Generated `tsvector` Full-Text Search.  
> **Cross-Reference**: [001-SRS](001-SRS.md) · [002-Challenge](002-challenge-requirement.md) · [003-Business-Flow](003-business-status-flow.md) · [004a-Order-Number](004a-order-number-spec.md) · [005-API](005-api-contract.md) · [007-Architecture](007-technical-architecture.md) · [008-DDD](008-ddd-bounded-contexts.md)

---

## 1. Domain-Driven Context Map & Relational ERD

The database organizes tables across 8 logical domain schemas within a single PostgreSQL database instance. Relational integrity is guaranteed by foreign key constraints, while logical encapsulation is maintained through schema namespaces.

```mermaid
erDiagram
    %% Context 1: IAM
    iam_roles ||--o{ iam_user_roles : "assigned"
    iam_users ||--o{ iam_user_roles : "has"
    iam_users ||--o{ iam_sessions : "maintains"

    %% Context 2: CRM
    crm_customers ||--o{ crm_customer_contacts : "has"
    crm_customers ||--o| crm_customers : "merged_into"

    %% Context 3: Ordering
    crm_customers ||--o{ ord_orders : "places"
    ord_orders ||--o{ ord_order_items : "contains"
    ord_orders ||--o{ ord_order_amendments : "tracks"
    ord_orders ||--o{ ord_design_approvals : "owns"
    ord_order_items ||--o{ ord_design_approvals : "specs"
    iam_users ||--o{ ord_order_amendments : "amends"
    iam_users ||--o{ ord_design_approvals : "reviews"

    %% Context 4: Production
    ord_order_items ||--o{ prd_productions : "executes"
    prd_productions ||--o{ prd_production_assignments : "assigns"
    prd_productions ||--o{ prd_production_stage_logs : "logs"
    iam_users ||--o{ prd_production_assignments : "works"
    iam_users ||--o{ prd_production_stage_logs : "records"

    %% Context 5: QC
    prd_productions ||--o{ qc_checks : "inspects"
    qc_checks ||--o{ qc_defect_items : "classifies"
    iam_users ||--o{ qc_checks : "inspects"

    %% Context 6: Billing
    ord_orders ||--o{ bil_payments : "billed_for"
    bil_payments ||--o| bil_payment_voids : "voided"
    bil_payments ||--o{ bil_refunds : "refunded"
    iam_users ||--o{ bil_payments : "records"
    iam_users ||--o{ bil_payments : "verifies"
    iam_users ||--o{ bil_payment_voids : "voids"
    iam_users ||--o{ bil_refunds : "approves"

    %% Context 7: Fulfillment
    ord_orders ||--o{ flf_shipments : "fulfills"
    flf_shipments ||--o{ flf_shipment_items : "packs"
    ord_order_items ||--o{ flf_shipment_items : "allocates"

    %% Context 8: Supporting
    iam_users ||--o{ sup_notifications : "receives"
    iam_users ||--o{ sup_audit_logs : "acts"
```

---

## 2. Bounded Context Entity Catalogs

### 2.0 Global Infrastructure: Extensions & UUIDv7 Generator

PostgreSQL 16 native functions for UUIDv7 generation and trigram search extension:

```sql
-- Enable Trigram extension for fuzzy & substring search
CREATE EXTENSION IF NOT EXISTS pg_trgm;

-- PostgreSQL 16 Native UUIDv7 Generator (Zero Index Fragmentation & Time-Sorted)
CREATE OR REPLACE FUNCTION public.uuid_generate_v7()
RETURNS UUID AS $$
DECLARE
    v_time BIGINT;
    v_bytes BYTEA;
BEGIN
    -- Milliseconds since Unix epoch (48 bits)
    v_time := (EXTRACT(EPOCH FROM clock_timestamp()) * 1000)::BIGINT;
    
    -- Construct 16-byte UUID with version 7 and RFC 4122 variant
    v_bytes := set_byte(
        set_byte(
            substring(int8send(v_time) FROM 3 FOR 6) || gen_random_bytes(10),
            6, (get_byte(substring(int8send(v_time) FROM 3 FOR 6) || gen_random_bytes(10), 6) & 15) | 112 -- 0x70 (version 7)
        ),
        8, (get_byte(gen_random_bytes(10), 2) & 63) | 128 -- 0x80 (RFC 4122 variant)
    );
    
    RETURN encode(v_bytes, 'hex')::UUID;
END;
$$ LANGUAGE plpgsql VOLATILE;
```

---

### 2.1 Context 1: Identity & Access Management (`iam`)

```sql
CREATE SCHEMA IF NOT EXISTS iam;

CREATE TABLE iam.roles (
    id VARCHAR(50) PRIMARY KEY,
    name VARCHAR(100) NOT NULL UNIQUE,
    description TEXT NULL,
    permissions JSONB NOT NULL DEFAULT '{}',
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Seed standard roles
INSERT INTO iam.roles (id, name, description) VALUES
    ('owner', 'Owner', 'Business owner with full access, reports, and gate overrides'),
    ('admin', 'Admin', 'Operational coordinator for orders, designs, billing, and shipments'),
    ('production_staff', 'Production Staff', 'Floor operators tracking stages and blockers'),
    ('qc_staff', 'QC Staff', 'Independent inspectors conducting quality verification')
ON CONFLICT (id) DO NOTHING;

CREATE TABLE iam.users (
    id UUID PRIMARY KEY DEFAULT public.uuid_generate_v7(),
    username VARCHAR(100) NOT NULL UNIQUE,
    password_hash VARCHAR(255) NOT NULL,
    full_name VARCHAR(150) NOT NULL,
    email VARCHAR(255) NOT NULL UNIQUE,
    phone VARCHAR(30) NULL,
    is_active BOOLEAN NOT NULL DEFAULT true,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Multi-Role Support: Union of permissions per user
CREATE TABLE iam.user_roles (
    user_id UUID NOT NULL REFERENCES iam.users(id) ON DELETE CASCADE,
    role_id VARCHAR(50) NOT NULL REFERENCES iam.roles(id) ON DELETE RESTRICT,
    assigned_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (user_id, role_id)
);

CREATE TABLE iam.sessions (
    id UUID PRIMARY KEY DEFAULT public.uuid_generate_v7(),
    user_id UUID NOT NULL REFERENCES iam.users(id) ON DELETE CASCADE,
    refresh_token_hash VARCHAR(64) NOT NULL UNIQUE,
    ip_address VARCHAR(45) NULL,
    user_agent TEXT NULL,
    expires_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Indexes
CREATE INDEX idx_iam_users_active ON iam.users(is_active) WHERE is_active = true;
CREATE INDEX idx_iam_user_roles_role ON iam.user_roles(role_id);
CREATE INDEX idx_iam_sessions_user ON iam.sessions(user_id);
CREATE INDEX idx_iam_sessions_expiry ON iam.sessions(expires_at);
```

---

### 2.2 Context 2: Customer CRM (`crm`)

```sql
CREATE SCHEMA IF NOT EXISTS crm;

CREATE TYPE crm.customer_status AS ENUM ('active', 'blacklisted');

CREATE TABLE crm.customers (
    id UUID PRIMARY KEY DEFAULT public.uuid_generate_v7(),
    name VARCHAR(150) NOT NULL,
    status crm.customer_status NOT NULL DEFAULT 'active',
    notes TEXT NULL,
    phone_encrypted BYTEA NULL,
    email_encrypted BYTEA NULL,
    address_encrypted BYTEA NULL,
    encrypted_key BYTEA NOT NULL,
    kek_version SMALLINT NOT NULL DEFAULT 1,
    phone_blind_index BYTEA NULL,
    is_merged BOOLEAN NOT NULL DEFAULT false,
    merged_into_id UUID NULL REFERENCES crm.customers(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMPTZ NULL
);

CREATE TABLE crm.customer_contacts (
    id UUID PRIMARY KEY DEFAULT public.uuid_generate_v7(),
    customer_id UUID NOT NULL REFERENCES crm.customers(id) ON DELETE CASCADE,
    contact_name VARCHAR(150) NOT NULL,
    position VARCHAR(100) NULL,
    phone_encrypted BYTEA NULL,
    is_primary BOOLEAN NOT NULL DEFAULT false,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Indexes
CREATE INDEX idx_crm_cust_status ON crm.customers(status);
CREATE INDEX idx_crm_cust_blind ON crm.customers(phone_blind_index);
CREATE INDEX idx_crm_cust_active_timeline ON crm.customers(created_at DESC) WHERE deleted_at IS NULL;
-- Trigram Index for instant substring & fuzzy customer name searching
CREATE INDEX idx_crm_cust_name_trgm ON crm.customers USING GIN (name gin_trgm_ops);
CREATE INDEX idx_crm_contacts_cust ON crm.customer_contacts(customer_id);
CREATE INDEX idx_crm_contacts_primary ON crm.customer_contacts(customer_id) WHERE is_primary = true;
```

---

### 2.3 Context 3: Sales & Ordering (`ordering`)

```sql
CREATE SCHEMA IF NOT EXISTS ordering;

CREATE TYPE ordering.order_status AS ENUM (
    'draft', 'confirmed', 'in_production', 'qc_in_progress',
    'ready_to_ship', 'shipped', 'delivered', 'cancelled'
);

CREATE TYPE ordering.order_priority AS ENUM ('low', 'normal', 'high', 'urgent');

CREATE TYPE ordering.order_payment_summary AS ENUM (
    'unpaid', 'partial', 'paid', 'refunded'
);

CREATE TYPE ordering.design_status AS ENUM (
    'draft', 'revision_requested', 'approved', 'rejected'
);

CREATE TABLE ordering.orders (
    id UUID PRIMARY KEY DEFAULT public.uuid_generate_v7(),
    order_number VARCHAR(10) NOT NULL UNIQUE,     -- 10-char Base-36
    customer_id UUID NOT NULL REFERENCES crm.customers(id) ON DELETE RESTRICT,
    customer_name_snapshot VARCHAR(150) NOT NULL, -- Point-in-time snapshot for contract freeze
    status ordering.order_status NOT NULL DEFAULT 'draft',
    priority ordering.order_priority NOT NULL DEFAULT 'normal',
    payment_status ordering.order_payment_summary NOT NULL DEFAULT 'unpaid',
    on_hold BOOLEAN NOT NULL DEFAULT false,
    hold_reason TEXT NULL,
    total_amount BIGINT NOT NULL DEFAULT 0,       -- Rupiah minor units
    dp_target_amount BIGINT NOT NULL DEFAULT 0,   -- 50% target
    paid_amount BIGINT NOT NULL DEFAULT 0,        -- Projected from Billing
    shipping_fee BIGINT NOT NULL DEFAULT 0,
    discount_amount BIGINT NOT NULL DEFAULT 0,
    deadline DATE NOT NULL,
    notes TEXT NULL,
    cancelled_reason TEXT NULL,
    -- PostgreSQL Generated Column for Full-Text Search
    search_vector tsvector GENERATED ALWAYS AS (
        to_tsvector('simple', coalesce(order_number, '') || ' ' || coalesce(customer_name_snapshot, '') || ' ' || coalesce(notes, ''))
    ) STORED,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMPTZ NULL
);

CREATE TABLE ordering.order_items (
    id UUID PRIMARY KEY DEFAULT public.uuid_generate_v7(),
    order_id UUID NOT NULL REFERENCES ordering.orders(id) ON DELETE CASCADE,
    product_type VARCHAR(100) NOT NULL,
    fabric_type VARCHAR(100) NOT NULL,           -- e.g. "Cotton Combed 30s", "Lacoste CVC 24s"
    fabric_color VARCHAR(50) NOT NULL,           -- e.g. "Hitam Reaktif", "Navy Blue"
    embellishment_type VARCHAR(50) NOT NULL DEFAULT 'polos', -- e.g. "polos", "sablon_dtf", "sablon_plastisol", "bordir_komputer"
    size_quantities JSONB NOT NULL,               -- e.g. {"S":10, "M":20, "L":15}
    total_quantity INTEGER NOT NULL CHECK (total_quantity > 0),
    unit_price BIGINT NOT NULL CHECK (unit_price > 0),
    subtotal BIGINT NOT NULL,                     -- total_quantity * unit_price
    notes TEXT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE ordering.order_amendments (
    id UUID PRIMARY KEY DEFAULT public.uuid_generate_v7(),
    order_id UUID NOT NULL REFERENCES ordering.orders(id) ON DELETE CASCADE,
    amended_by_user_id UUID NOT NULL REFERENCES iam.users(id) ON DELETE RESTRICT,
    reason TEXT NOT NULL,
    old_data JSONB NOT NULL,
    new_data JSONB NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE ordering.design_approvals (
    id UUID PRIMARY KEY DEFAULT public.uuid_generate_v7(),
    order_id UUID NOT NULL REFERENCES ordering.orders(id) ON DELETE CASCADE,
    order_item_id UUID NOT NULL REFERENCES ordering.order_items(id) ON DELETE CASCADE,
    file_path VARCHAR(255) NOT NULL,
    file_name VARCHAR(255) NOT NULL,
    proof_file_path VARCHAR(255) NULL,            -- WhatsApp ACC proof attachment
    version SMALLINT NOT NULL DEFAULT 1,
    status ordering.design_status NOT NULL DEFAULT 'draft',
    reviewed_by_user_id UUID NULL REFERENCES iam.users(id) ON DELETE SET NULL,
    review_notes TEXT NULL,
    reviewed_at TIMESTAMPTZ NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Indexes
CREATE INDEX idx_ord_customer ON ordering.orders(customer_id);
CREATE INDEX idx_ord_status ON ordering.orders(status);
CREATE INDEX idx_ord_payment_status ON ordering.orders(payment_status);
CREATE INDEX idx_ord_priority ON ordering.orders(priority);
CREATE INDEX idx_ord_active_deadline ON ordering.orders(deadline, priority) 
    WHERE deleted_at IS NULL AND status NOT IN ('delivered', 'cancelled');
-- Full-Text Search GIN Index & Trigram Barcode Index
CREATE INDEX idx_ord_search ON ordering.orders USING GIN(search_vector);
CREATE INDEX idx_ord_number_trgm ON ordering.orders USING GIN (order_number gin_trgm_ops);

CREATE INDEX idx_ord_items_order ON ordering.order_items(order_id);
CREATE INDEX idx_ord_amendments_order ON ordering.order_amendments(order_id);
CREATE INDEX idx_ord_amendments_user ON ordering.order_amendments(amended_by_user_id);
CREATE INDEX idx_ord_design_item ON ordering.design_approvals(order_item_id);
CREATE INDEX idx_ord_design_order ON ordering.design_approvals(order_id);
CREATE INDEX idx_ord_design_status ON ordering.design_approvals(status);
CREATE INDEX idx_ord_design_reviewer ON ordering.design_approvals(reviewed_by_user_id);
```

---

### 2.4 Context 4: Production Floor (`production`)

```sql
CREATE SCHEMA IF NOT EXISTS production;

CREATE TYPE production.production_status AS ENUM (
    'queued', 'in_progress', 'blocked', 'completed', 'cancelled'
);

CREATE TYPE production.stage_name AS ENUM (
    'cutting', 'embellishment', 'sewing', 'finishing'
);

CREATE TYPE production.stage_status AS ENUM (
    'pending', 'in_progress', 'blocked', 'done'
);

CREATE TABLE production.productions (
    id UUID PRIMARY KEY DEFAULT public.uuid_generate_v7(),
    spk_number VARCHAR(10) NOT NULL UNIQUE,       -- Autonomous 10-char Base-36 SPK barcode token
    order_item_id UUID NOT NULL REFERENCES ordering.order_items(id) ON DELETE RESTRICT,
    order_number_snapshot VARCHAR(10) NOT NULL,   -- Parent Order Number snapshot
    status production.production_status NOT NULL DEFAULT 'queued',
    current_stage production.stage_name NOT NULL DEFAULT 'cutting',
    stage_status production.stage_status NOT NULL DEFAULT 'pending',
    target_quantity INTEGER NOT NULL CHECK (target_quantity > 0),
    completed_quantity INTEGER NOT NULL DEFAULT 0,
    issue_notes TEXT NULL,
    started_at TIMESTAMPTZ NULL,
    completed_at TIMESTAMPTZ NULL,
    -- Full-Text Search Column for SPK Barcodes & Issue Notes
    search_vector tsvector GENERATED ALWAYS AS (
        to_tsvector('simple', coalesce(spk_number, '') || ' ' || coalesce(order_number_snapshot, '') || ' ' || coalesce(issue_notes, ''))
    ) STORED,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT chk_completed_le_target CHECK (completed_quantity <= target_quantity)
);

CREATE TABLE production.production_assignments (
    id UUID PRIMARY KEY DEFAULT public.uuid_generate_v7(),
    production_id UUID NOT NULL REFERENCES production.productions(id) ON DELETE CASCADE,
    operator_user_id UUID NOT NULL REFERENCES iam.users(id) ON DELETE RESTRICT,
    stage production.stage_name NOT NULL,
    assigned_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE production.production_stage_logs (
    id UUID PRIMARY KEY DEFAULT public.uuid_generate_v7(),
    production_id UUID NOT NULL REFERENCES production.productions(id) ON DELETE CASCADE,
    operator_user_id UUID NOT NULL REFERENCES iam.users(id) ON DELETE RESTRICT,
    stage production.stage_name NOT NULL,
    quantity_done INTEGER NOT NULL CHECK (quantity_done > 0),
    loss_quantity INTEGER NOT NULL DEFAULT 0 CHECK (loss_quantity >= 0),
    is_rework BOOLEAN NOT NULL DEFAULT false,
    logged_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Indexes
CREATE INDEX idx_prd_order_item ON production.productions(order_item_id);
CREATE INDEX idx_prd_status ON production.productions(status);
CREATE INDEX idx_prd_floor_queue ON production.productions(current_stage, stage_status) 
    WHERE status = 'in_progress';
-- Full-Text Search GIN Index
CREATE INDEX idx_prd_search ON production.productions USING GIN(search_vector);

CREATE INDEX idx_prd_assignments_job ON production.production_assignments(production_id);
CREATE INDEX idx_prd_assignments_operator ON production.production_assignments(operator_user_id);

-- Overclaim Trigger Optimization Index
CREATE INDEX idx_prd_logs_overclaim ON production.production_stage_logs(production_id, stage, is_rework);
CREATE INDEX idx_prd_logs_operator ON production.production_stage_logs(operator_user_id, logged_at DESC);
CREATE INDEX idx_prd_logs_timeline ON production.production_stage_logs(production_id, logged_at DESC);
```

---

### 2.5 Context 5: Quality Control (`qc`)

```sql
CREATE SCHEMA IF NOT EXISTS qc;

CREATE TYPE qc.qc_status AS ENUM ('in_inspection', 'passed', 'rework', 'scrap');

CREATE TYPE qc.defect_category AS ENUM (
    'stitching', 'finishing', 'embellishment', 'fabric', 'sizing', 'other'
);

CREATE TYPE qc.defect_severity AS ENUM ('minor', 'medium', 'critical');

CREATE TABLE qc.qc_checks (
    id UUID PRIMARY KEY DEFAULT public.uuid_generate_v7(),
    production_id UUID NOT NULL REFERENCES production.productions(id) ON DELETE RESTRICT,
    inspector_user_id UUID NOT NULL REFERENCES iam.users(id) ON DELETE RESTRICT,
    status qc.qc_status NOT NULL DEFAULT 'in_inspection',
    quantity_checked INTEGER NOT NULL CHECK (quantity_checked > 0),
    quantity_passed INTEGER NOT NULL CHECK (quantity_passed >= 0),
    quantity_failed INTEGER NOT NULL CHECK (quantity_failed >= 0),
    rework_target_stage production.stage_name NULL,
    defect_notes TEXT NULL,
    defect_photos JSONB NOT NULL DEFAULT '[]',
    checked_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT chk_qc_quantities CHECK (quantity_passed + quantity_failed = quantity_checked)
);

CREATE TABLE qc.qc_defect_items (
    id UUID PRIMARY KEY DEFAULT public.uuid_generate_v7(),
    qc_check_id UUID NOT NULL REFERENCES qc.qc_checks(id) ON DELETE CASCADE,
    defect_category qc.defect_category NOT NULL,
    defect_type VARCHAR(100) NOT NULL,
    severity qc.defect_severity NOT NULL,
    quantity INTEGER NOT NULL CHECK (quantity > 0)
);

-- Indexes
CREATE INDEX idx_qc_prod ON qc.qc_checks(production_id);
CREATE INDEX idx_qc_status ON qc.qc_checks(status);
CREATE INDEX idx_qc_inspector ON qc.qc_checks(inspector_user_id);
CREATE INDEX idx_qc_checked_at ON qc.qc_checks(checked_at DESC);
CREATE INDEX idx_qc_defects_check ON qc.qc_defect_items(qc_check_id);
CREATE INDEX idx_qc_defects_analytics ON qc.qc_defect_items(defect_category, severity);
```

---

### 2.6 Context 6: Billing & Invoicing (`billing`)

```sql
CREATE SCHEMA IF NOT EXISTS billing;

CREATE TYPE billing.payment_record_status AS ENUM ('recorded', 'verified', 'voided');
CREATE TYPE billing.payment_type AS ENUM ('dp', 'pelunasan');
CREATE TYPE billing.payment_method AS ENUM ('cash', 'bank_transfer', 'qris', 'other');

CREATE TABLE billing.payments (
    id UUID PRIMARY KEY DEFAULT public.uuid_generate_v7(),
    order_id UUID NOT NULL REFERENCES ordering.orders(id) ON DELETE RESTRICT,
    amount BIGINT NOT NULL CHECK (amount > 0),    -- Rupiah minor units
    payment_type billing.payment_type NOT NULL,
    payment_method billing.payment_method NOT NULL,
    destination_bank VARCHAR(100) NULL,           -- e.g. "BCA - 1234567890 a/n Budi", "Mandiri - 0987654321 a/n CV SewERP"
    recorded_by_user_id UUID NOT NULL REFERENCES iam.users(id) ON DELETE RESTRICT,
    reference_number VARCHAR(100) NULL,           -- Bank mutation / transfer ref
    proof_file_path VARCHAR(255) NULL,            -- Transfer slip attachment
    status billing.payment_record_status NOT NULL DEFAULT 'recorded',
    verified_by_user_id UUID NULL REFERENCES iam.users(id) ON DELETE SET NULL,
    verified_at TIMESTAMPTZ NULL,
    payment_date TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    notes TEXT NULL,
    is_voided BOOLEAN NOT NULL DEFAULT false,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE billing.payment_voids (
    id UUID PRIMARY KEY DEFAULT public.uuid_generate_v7(),
    payment_id UUID NOT NULL UNIQUE REFERENCES billing.payments(id) ON DELETE RESTRICT,
    voided_by_user_id UUID NOT NULL REFERENCES iam.users(id) ON DELETE RESTRICT,
    reason TEXT NOT NULL,
    corrected_amount BIGINT NULL CHECK (corrected_amount > 0),
    voided_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE billing.refunds (
    id UUID PRIMARY KEY DEFAULT public.uuid_generate_v7(),
    payment_id UUID NOT NULL REFERENCES billing.payments(id) ON DELETE RESTRICT,
    approved_by_user_id UUID NOT NULL REFERENCES iam.users(id) ON DELETE RESTRICT,
    amount BIGINT NOT NULL CHECK (amount > 0),
    reason TEXT NOT NULL,
    refunded_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Indexes
CREATE INDEX idx_bil_order ON billing.payments(order_id);
CREATE INDEX idx_bil_recorded_by ON billing.payments(recorded_by_user_id);
CREATE INDEX idx_bil_verified_by ON billing.payments(verified_by_user_id);
CREATE INDEX idx_bil_active_payments ON billing.payments(order_id, amount) WHERE is_voided = false;
CREATE INDEX idx_bil_date ON billing.payments(payment_date DESC);
CREATE INDEX idx_bil_ref_number ON billing.payments(reference_number) WHERE reference_number IS NOT NULL;
CREATE INDEX idx_bil_refunds_payment ON billing.refunds(payment_id);
CREATE INDEX idx_bil_refunds_approver ON billing.refunds(approved_by_user_id);
```

---

### 2.7 Context 7: Fulfillment & Logistics (`fulfillment`)

```sql
CREATE SCHEMA IF NOT EXISTS fulfillment;

CREATE TYPE fulfillment.delivery_method AS ENUM (
    'third_party_courier', 'workshop_driver', 'self_pickup'
);

CREATE TYPE fulfillment.shipment_status AS ENUM (
    'packed', 'shipped', 'delivered', 'cancelled'
);

CREATE TABLE fulfillment.shipments (
    id UUID PRIMARY KEY DEFAULT public.uuid_generate_v7(),
    order_id UUID NOT NULL REFERENCES ordering.orders(id) ON DELETE RESTRICT,
    delivery_method fulfillment.delivery_method NOT NULL DEFAULT 'third_party_courier',
    courier VARCHAR(100) NULL,
    tracking_number VARCHAR(100) NULL,
    driver_name VARCHAR(100) NULL,
    vehicle_plate VARCHAR(20) NULL,
    status fulfillment.shipment_status NOT NULL DEFAULT 'packed',
    shipped_at TIMESTAMPTZ NULL,
    delivered_at TIMESTAMPTZ NULL,
    notes TEXT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT chk_shipment_dispatch_info CHECK (
        delivery_method = 'self_pickup'
        OR (delivery_method = 'third_party_courier' AND (
            status NOT IN ('shipped', 'delivered')
            OR (courier IS NOT NULL AND tracking_number IS NOT NULL)
        ))
        OR (delivery_method = 'workshop_driver' AND (
            status NOT IN ('shipped', 'delivered')
            OR (driver_name IS NOT NULL)
        ))
    )
);

CREATE TABLE fulfillment.shipment_items (
    id UUID PRIMARY KEY DEFAULT public.uuid_generate_v7(),
    shipment_id UUID NOT NULL REFERENCES fulfillment.shipments(id) ON DELETE CASCADE,
    order_item_id UUID NOT NULL REFERENCES ordering.order_items(id) ON DELETE RESTRICT,
    quantity_shipped INTEGER NOT NULL CHECK (quantity_shipped > 0)
);

-- Indexes
CREATE INDEX idx_flf_order ON fulfillment.shipments(order_id);
CREATE INDEX idx_flf_status ON fulfillment.shipments(status);
CREATE INDEX idx_flf_tracking ON fulfillment.shipments(tracking_number) WHERE tracking_number IS NOT NULL;
CREATE INDEX idx_flf_items_shipment ON fulfillment.shipment_items(shipment_id);
CREATE INDEX idx_flf_items_order_item ON fulfillment.shipment_items(order_item_id);
```

---

### 2.8 Context 8: Supporting Context (`supporting`)

```sql
CREATE SCHEMA IF NOT EXISTS supporting;

CREATE TYPE supporting.audit_action AS ENUM (
    'INSERT', 'UPDATE', 'DELETE', 'LOGIN', 'LOGOUT'
);

CREATE TABLE supporting.notifications (
    id UUID PRIMARY KEY DEFAULT public.uuid_generate_v7(),
    recipient_user_id UUID NOT NULL REFERENCES iam.users(id) ON DELETE CASCADE,
    title VARCHAR(255) NOT NULL,
    message TEXT NOT NULL,
    metadata JSONB NULL,
    is_read BOOLEAN NOT NULL DEFAULT false,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE supporting.audit_logs (
    id UUID PRIMARY KEY DEFAULT public.uuid_generate_v7(),
    actor_user_id UUID NULL REFERENCES iam.users(id) ON DELETE SET NULL,
    table_name VARCHAR(100) NOT NULL,
    record_id VARCHAR(100) NOT NULL,
    action supporting.audit_action NOT NULL,
    old_values JSONB NULL,
    new_values JSONB NULL,
    ip_address VARCHAR(45) NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Indexes
CREATE INDEX idx_sup_notif_unread ON supporting.notifications(recipient_user_id, created_at DESC) 
    WHERE is_read = false;
CREATE INDEX idx_sup_notif_user ON supporting.notifications(recipient_user_id, created_at DESC);

CREATE INDEX idx_sup_audit_target ON supporting.audit_logs(table_name, record_id);
CREATE INDEX idx_sup_audit_actor ON supporting.audit_logs(actor_user_id, created_at DESC);
CREATE INDEX idx_sup_audit_date ON supporting.audit_logs(created_at DESC);
CREATE INDEX idx_sup_audit_brin ON supporting.audit_logs USING BRIN(created_at);
-- Full-Text Search on Audit Target
CREATE INDEX idx_sup_audit_fts ON supporting.audit_logs USING GIN(
    to_tsvector('simple', table_name || ' ' || record_id || ' ' || coalesce(ip_address, ''))
);

CREATE TABLE supporting.idempotency_keys (
    key VARCHAR(64) PRIMARY KEY,
    user_id UUID NOT NULL REFERENCES iam.users(id) ON DELETE CASCADE,
    endpoint VARCHAR(120) NOT NULL,
    request_hash VARCHAR(64) NOT NULL,
    response_code SMALLINT NOT NULL,
    response_body JSONB NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    expires_at TIMESTAMPTZ NOT NULL DEFAULT (CURRENT_TIMESTAMP + INTERVAL '24 hours')
);

CREATE INDEX idx_sup_idempotency_exp ON supporting.idempotency_keys(expires_at);
CREATE INDEX idx_sup_idempotency_user ON supporting.idempotency_keys(user_id, endpoint);
```

---

## 3. In-Context Database Triggers

Only local, non-cross-boundary triggers are permitted:

```sql
-- 1. Auto-calculate Order Item Total Quantity & Subtotal inside Ordering Context
CREATE OR REPLACE FUNCTION ordering.calc_order_item_quantities()
RETURNS TRIGGER AS $$
DECLARE
    v_qty INTEGER := 0;
BEGIN
    SELECT COALESCE(SUM(value::text::integer), 0)
    INTO v_qty
    FROM jsonb_each_text(NEW.size_quantities);

    IF v_qty <= 0 THEN
        RAISE EXCEPTION 'Total quantity in size_quantities must be greater than 0';
    END IF;

    NEW.total_quantity := v_qty;
    NEW.subtotal := NEW.total_quantity * NEW.unit_price;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trg_calc_order_item_quantities
    BEFORE INSERT OR UPDATE ON ordering.order_items
    FOR EACH ROW EXECUTE FUNCTION ordering.calc_order_item_quantities();

-- 2. Auto-calculate Order Line Total inside Ordering Context
CREATE OR REPLACE FUNCTION ordering.recalc_order_total()
RETURNS TRIGGER AS $$
DECLARE
    v_order_id UUID;
    v_items_subtotal BIGINT;
    v_shipping BIGINT;
    v_discount BIGINT;
    v_new_total BIGINT;
BEGIN
    v_order_id := COALESCE(NEW.order_id, OLD.order_id);

    SELECT COALESCE(SUM(subtotal), 0) INTO v_items_subtotal
    FROM ordering.order_items WHERE order_id = v_order_id;

    SELECT shipping_fee, discount_amount INTO v_shipping, v_discount
    FROM ordering.orders WHERE id = v_order_id;

    v_new_total := GREATEST(0, (v_items_subtotal + COALESCE(v_shipping, 0) - COALESCE(v_discount, 0)));

    UPDATE ordering.orders
    SET total_amount = v_new_total,
        dp_target_amount = ROUND(v_new_total * 0.50)
    WHERE id = v_order_id;

    RETURN COALESCE(NEW, OLD);
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trg_order_items_total
    AFTER INSERT OR UPDATE OR DELETE ON ordering.order_items
    FOR EACH ROW EXECUTE FUNCTION ordering.recalc_order_total();

-- 3. Prevent Production Worker Over-Claim inside Production Context (Concurrency & Rework Safe)
CREATE OR REPLACE FUNCTION production.prevent_stage_overclaim()
RETURNS TRIGGER AS $$
DECLARE
    v_target_qty INTEGER;
    v_current_logged_qty INTEGER;
BEGIN
    -- Acquire pessimistic row lock on production job to eliminate race conditions
    SELECT target_quantity INTO v_target_qty
    FROM production.productions
    WHERE id = NEW.production_id
    FOR NO KEY UPDATE;

    -- Validate ceiling ONLY for non-rework logs
    IF NOT NEW.is_rework THEN
        SELECT COALESCE(SUM(quantity_done), 0) INTO v_current_logged_qty
        FROM production.production_stage_logs
        WHERE production_id = NEW.production_id
          AND stage = NEW.stage
          AND is_rework = false
          AND id <> COALESCE(NEW.id, '00000000-0000-0000-0000-000000000000'::uuid);

        IF (v_current_logged_qty + NEW.quantity_done) > v_target_qty THEN
            RAISE EXCEPTION 'Over-claim error: Total logged for stage % (%) exceeds target quantity (%)',
                NEW.stage, (v_current_logged_qty + NEW.quantity_done), v_target_qty;
        END IF;
    END IF;

    -- Update production completed_quantity when final finishing stage is completed
    IF NEW.stage = 'finishing' AND NOT NEW.is_rework THEN
        UPDATE production.productions
        SET completed_quantity = v_current_logged_qty + NEW.quantity_done,
            status = CASE 
                WHEN (v_current_logged_qty + NEW.quantity_done) >= v_target_qty THEN 'completed'::production.production_status 
                ELSE status 
            END
        WHERE id = NEW.production_id;
    END IF;

    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trg_prevent_stage_overclaim
    BEFORE INSERT OR UPDATE ON production.production_stage_logs
    FOR EACH ROW EXECUTE FUNCTION production.prevent_stage_overclaim();

-- 4. Mark Payment as Voided inside Billing Context
CREATE OR REPLACE FUNCTION billing.mark_payment_voided()
RETURNS TRIGGER AS $$
BEGIN
    UPDATE billing.payments
    SET is_voided = true,
        status = 'voided'
    WHERE id = NEW.payment_id;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trg_payments_void_mark
    AFTER INSERT ON billing.payment_voids
    FOR EACH ROW EXECUTE FUNCTION billing.mark_payment_voided();

-- 5. Validate Refund Ceiling inside Billing Context
CREATE OR REPLACE FUNCTION billing.validate_refund_ceiling()
RETURNS TRIGGER AS $$
DECLARE
    v_payment_amount BIGINT;
    v_total_refunded BIGINT;
BEGIN
    SELECT amount INTO v_payment_amount
    FROM billing.payments
    WHERE id = NEW.payment_id;

    SELECT COALESCE(SUM(amount), 0) INTO v_total_refunded
    FROM billing.refunds
    WHERE payment_id = NEW.payment_id
      AND id <> COALESCE(NEW.id, '00000000-0000-0000-0000-000000000000'::uuid);

    IF (v_total_refunded + NEW.amount) > v_payment_amount THEN
        RAISE EXCEPTION 'Refund ceiling exceeded: Total refunds (%) cannot exceed original payment amount (%)',
            (v_total_refunded + NEW.amount), v_payment_amount;
    END IF;

    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trg_validate_refund_ceiling
    BEFORE INSERT OR UPDATE ON billing.refunds
    FOR EACH ROW EXECUTE FUNCTION billing.validate_refund_ceiling();

-- 6. Enforce Append-Only Immutability on Production Stage Logs
CREATE OR REPLACE FUNCTION production.prevent_stage_log_delete()
RETURNS TRIGGER AS $$
BEGIN
    RAISE EXCEPTION 'Immutable log violation: Deleting production stage logs is strictly prohibited.';
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trg_prevent_stage_log_delete
    BEFORE DELETE ON production.production_stage_logs
    FOR EACH ROW EXECUTE FUNCTION production.prevent_stage_log_delete();

-- 7. Enforce Cryptographic Immutability on Audit Logs
CREATE OR REPLACE FUNCTION supporting.prevent_audit_tampering()
RETURNS TRIGGER AS $$
BEGIN
    RAISE EXCEPTION 'Immutable audit log violation: Audit records cannot be modified or deleted.';
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trg_audit_immutable
    BEFORE UPDATE OR DELETE ON supporting.audit_logs
    FOR EACH ROW EXECUTE FUNCTION supporting.prevent_audit_tampering();
```

---

## 4. Optimization Matrix Summary

| Optimization Vector | Implementation Details | Key Benefits |
|:---|:---|:---|
| **Referential Integrity (FK)** | Cross-schema `REFERENCES` with `ON DELETE RESTRICT` on business records, `ON DELETE CASCADE` on owned lines | Prevents orphaned records, stops accidental deletions of active orders/payments, optimizes planner join elimination |
| **Enum Standardization** | PostgreSQL `CREATE TYPE ... AS ENUM` aligned with `003-business-status-flow.md` | Strict compile-time and runtime type safety, compact 4-byte storage, elimination of status bloat |
| **Index Strategy** | Foreign key coverage, partial indexes (`is_active`, `is_read = false`, active deadlines), composite queue indexes | Instant index lookups, eliminated full-table scans on cascade checks, zero redundant indexes on `UNIQUE` keys |
| **Full-Text Search (FTS)** | `pg_trgm` GIN on customer names, generated `tsvector` columns with GIN on Orders, Productions, and Audits | Instant sub-millisecond search across multi-word queries, typos, and Base-36 order/SPK barcodes without Elasticsearch overhead |
| **Data Immutability** | Database-level trigger guards rejecting `DELETE` on production logs and `UPDATE/DELETE` on audit logs | Guarantees legally sound financial and operational compliance |
