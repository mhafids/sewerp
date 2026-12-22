# SewERP — Token-Efficient Decoupled DDD Bounded Context Specification

> **Document ID**: `008-ddd-bounded-contexts.md`  
> **Version**: 2.0 (Lean MVP Aligned) · **Date**: 2026-11-20 · **Status**: Architecture Specification  
> **Target Stack**: Rust 1.80+ (Axum / Tokio / Zero-Cost Abstractions) · PostgreSQL 16 · SolidJS (Bun + Vite)  
> **Purpose**: Self-contained, token-optimized context cards for modular LLM code generation.  
> **Modular Monolith Invariants**: **Zero shared domain entities across Rust crates. Domain layers communicate via scalar IDs and Domain Events. In the single PostgreSQL 16 database, relational foreign keys (`REFERENCES ... ON DELETE RESTRICT`) are strictly maintained to protect ledger and operational integrity.**
> **High-Performance Execution**: **All context handlers and services adhere to Rust Axum zero-cost standards (stack allocation for hot DTOs, zero-copy serde views, compile-time RAII memory safety, and `sqlx` binary pipelining targeting 50,000+ RPS).**

---

## Architecture Blueprint: The 8 Bounded Contexts

```mermaid
graph TD
    subgraph Core_Upstream["Upstream Commercial"]
        IAM["1. IAM Context (`iam`)"]
        CRM["2. CRM Context (`crm`)"]
        ORD["3. Ordering Context (`ordering`)"]
    end

    subgraph Core_Downstream["Downstream Operations"]
        PRD["4. Production Floor (`production`)"]
        QC["5. Quality Control (`qc`)"]
        BIL["6. Billing & Ledger (`billing`)"]
        FLF["7. Fulfillment & Logistics (`fulfillment`)"]
    end

    subgraph Cross_Cutting["Cross-Cutting Support"]
        SUP["8. Supporting Context (`supporting`)"]
    end

    ORD -->|"ord.order_confirmed"| BIL
    ORD -->|"ord.order_confirmed"| PRD
    BIL -->|"bil.payment_verified (is_dp_satisfied)"| PRD
    PRD -->|"prd.job_ready_for_qc"| QC
    QC -->|"qc.check_completed (passed)"| FLF
    QC -->|"qc.check_completed (rework)"| PRD
    FLF -->|"flf.shipment_dispatched"| ORD
    Core_Upstream -.->|"audit & notif events"| SUP
    Core_Downstream -.->|"audit & notif events"| SUP
```

---

## Context 1: Identity & Access Management (`iam`)

### 1. Domain Boundary & Invariants
- **Aggregate Root**: `User`
- **Entities / VOs**: `Role` (`owner`, `admin`, `production_staff`, `qc_staff`), `UserRole` (multi-role support), `Session`, `PasswordHash` (Argon2id), `JwtClaims`.
- **Invariants**:
  - Email and username must be unique across all active users.
  - Multi-role authorization: User can possess multiple roles; permissions are evaluated as the union of assigned roles.
  - Refresh tokens are single-use (rotated upon refresh) and stored as SHA-256 hashes.
  - Passwords hashed using Argon2id (19 MiB RAM, 2 iterations, 1 thread).

### 2. DDL Slice (`iam`)
```sql
CREATE SCHEMA IF NOT EXISTS iam;
CREATE TABLE iam.roles (
    id VARCHAR(50) PRIMARY KEY,
    name VARCHAR(100) NOT NULL UNIQUE,
    description TEXT NULL,
    permissions JSONB NOT NULL DEFAULT '{}',
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);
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
```

### 3. Application Boundary (Commands & Events)
- **Commands**: `LoginCommand`, `RefreshTokenCommand`, `CreateUserCommand`, `ToggleUserStatusCommand`.
- **Events Published**: `iam.user_authenticated`, `iam.user_deactivated`.

### 4. API Endpoints
- `POST /api/v1/iam/login` -> `{ token: string, refresh_token: string, user: UserSummary }`
- `POST /api/v1/iam/refresh` -> `{ token: string, refresh_token: string }`
- `GET /api/v1/iam/me` -> `{ user: UserProfile }`
- `GET /api/v1/iam/users` -> `Paginated<UserSummary>` (Owner only)

---

## Context 2: Customer CRM (`crm`)

### 1. Domain Boundary & Invariants
- **Aggregate Root**: `Customer`
- **Entities / VOs**: `CustomerContact`, `EncryptedPII` (AES-256-GCM), `BlindIndex` (HMAC-SHA256).
- **Status Lifecycle**: `active` <-> `blacklisted`.
- **Invariants**:
  - Customer PII (`phone`, `email`, `address`) encrypted before saving using per-customer DEK.
  - Duplicate detection by phone utilizes HMAC-SHA256 blind index without decrypting database records.
  - Merged records are soft-locked (`is_merged = true`, `merged_into_id = surviving_id`).

### 2. DDL Slice (`crm`)
```sql
CREATE SCHEMA IF NOT EXISTS crm;
CREATE TYPE crm.customer_status AS ENUM ('active', 'blacklisted');
CREATE TABLE crm.customers (
    id UUID PRIMARY KEY DEFAULT public.uuid_generate_v7(),
    name VARCHAR(150) NOT NULL,
    status crm.customer_status NOT NULL DEFAULT 'active',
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
CREATE INDEX idx_crm_blind ON crm.customers(phone_blind_index);
```

### 3. Application Boundary (Commands & Events)
- **Commands**: `CreateCustomerCommand`, `UpdateCustomerCommand`, `MergeCustomerCommand`.
- **Events Published**: `crm.customer_created`, `crm.customer_merged`.

### 4. API Endpoints
- `GET /api/v1/crm/customers` -> `Paginated<CustomerSummary>` (Masked phone)
- `POST /api/v1/crm/customers` -> `{ id: UUID }`
- `GET /api/v1/crm/customers/{id}` -> `CustomerDetail` (Decrypted for authorized Admin/Owner)
- `POST /api/v1/crm/customers/merge` -> `{ surviving_customer_id: UUID }`

---

## Context 3: Sales & Ordering (`ordering`)

### 1. Domain Boundary & Invariants
- **Aggregate Root**: `Order`
- **Entities / VOs**: `OrderItem`, `OrderAmendment`, `DesignApproval`, `OrderNumber` (10-char Base-36 Crockford).
- **Invariants**:
  - Inter-context reference: `customer_id` references `crm.customers(id)`; `customer_name_snapshot` is locked at order creation.
  - Auto-calculation: `total_quantity` is the sum of integer values in `size_quantities` JSONB.
  - `subtotal = total_quantity * unit_price`.
  - `total_amount = GREATEST(0, sum(subtotal) + shipping_fee - discount_amount)`.
  - `dp_target_amount = round(total_amount * 0.50)`.
  - Design approval requires Customer ACC proof attachment before advancing to `approved`.

### 2. DDL Slice (`ordering`)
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
    order_number VARCHAR(10) NOT NULL UNIQUE,
    customer_id UUID NOT NULL REFERENCES crm.customers(id) ON DELETE RESTRICT,
    customer_name_snapshot VARCHAR(150) NOT NULL,
    status ordering.order_status NOT NULL DEFAULT 'draft',
    priority ordering.order_priority NOT NULL DEFAULT 'normal',
    payment_status ordering.order_payment_summary NOT NULL DEFAULT 'unpaid',
    on_hold BOOLEAN NOT NULL DEFAULT false,
    hold_reason TEXT NULL,
    total_amount BIGINT NOT NULL DEFAULT 0,
    dp_target_amount BIGINT NOT NULL DEFAULT 0,
    paid_amount BIGINT NOT NULL DEFAULT 0,
    shipping_fee BIGINT NOT NULL DEFAULT 0,
    discount_amount BIGINT NOT NULL DEFAULT 0,
    deadline DATE NOT NULL,
    notes TEXT NULL,
    cancelled_reason TEXT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMPTZ NULL
);
CREATE TABLE ordering.order_items (
    id UUID PRIMARY KEY DEFAULT public.uuid_generate_v7(),
    order_id UUID NOT NULL REFERENCES ordering.orders(id) ON DELETE CASCADE,
    product_type VARCHAR(100) NOT NULL,
    fabric_type VARCHAR(100) NOT NULL,
    fabric_color VARCHAR(50) NOT NULL,
    embellishment_type VARCHAR(50) NOT NULL DEFAULT 'polos',
    size_quantities JSONB NOT NULL,
    total_quantity INTEGER NOT NULL CHECK (total_quantity > 0),
    unit_price BIGINT NOT NULL CHECK (unit_price > 0),
    subtotal BIGINT NOT NULL,
    notes TEXT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE TABLE ordering.design_approvals (
    id UUID PRIMARY KEY DEFAULT public.uuid_generate_v7(),
    order_id UUID NOT NULL REFERENCES ordering.orders(id) ON DELETE CASCADE,
    order_item_id UUID NOT NULL REFERENCES ordering.order_items(id) ON DELETE CASCADE,
    file_path VARCHAR(255) NOT NULL,
    file_name VARCHAR(255) NOT NULL,
    proof_file_path VARCHAR(255) NULL,
    version SMALLINT NOT NULL DEFAULT 1,
    status ordering.design_status NOT NULL DEFAULT 'draft',
    reviewed_by_user_id UUID NULL REFERENCES iam.users(id) ON DELETE SET NULL,
    review_notes TEXT NULL,
    reviewed_at TIMESTAMPTZ NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);
```

### 3. Application Boundary (Commands & Events)
- **Commands**: `CreateOrderCommand`, `ConfirmOrderCommand`, `UpdateOrderCommand`, `CancelOrderCommand`, `OverrideGateCommand`, `UploadItemDesignCommand`, `ReviewDesignCommand`.
- **Events Published**: `ord.order_confirmed` (`{ order_id, order_number, total_amount, dp_target_amount }`), `ord.order_cancelled`, `ord.gate_overridden`.
- **Events Consumed**: `bil.payment_verified`, `flf.shipment_dispatched`.

### 4. API Endpoints
- `GET /api/v1/ordering/orders` -> `Paginated<OrderSummary>`
- `POST /api/v1/ordering/orders` -> `{ id: UUID, order_number: string, ... }`
- `GET /api/v1/ordering/orders/{id}` -> `OrderDetailWithItems`
- `PUT /api/v1/ordering/orders/{id}/confirm` -> `{ status: "confirmed" }`
- `POST /api/v1/ordering/orders/{id}/override-gate` -> `{ id: UUID, status: "in_production" }`
- `POST /api/v1/ordering/orders/{id}/items/{item_id}/designs` -> `{ id: UUID, version: int, status: "draft" }`
- `POST /api/v1/ordering/orders/{id}/cancel` -> `{ status: "cancelled" }`
- `GET /api/v1/ordering/orders/{id}/print/spk` -> `HTML SPK Printout`

---

## Context 4: Production Floor (`production`)

### 1. Domain Boundary & Invariants
- **Aggregate Root**: `Production` (Job / SPK)
- **Entities / VOs**: `ProductionAssignment`, `ProductionStageLog`, `StageName` (`cutting`, `embellishment`, `sewing`, `finishing`), `StageStatus` (`pending`, `in_progress`, `blocked`, `done`).
- **Invariants**:
  - **Over-Claim Prevention Constraint**: `completed_quantity <= target_quantity`.
  - **Stage Guard Trigger**: Pessimistic row-locked (`FOR NO KEY UPDATE`) ceiling: `SUM(quantity_done) FOR (production_id, stage) <= target_quantity` on original runs (`is_rework = false`).
  - **Rework Separation**: QC rework logs (`is_rework = true`) are logged separately without tripping original target quantity ceilings.
  - **Floor Loss Accounting**: Fabric cut losses and damaged panels logged explicitly via `loss_quantity >= 0`.
  - **Log Immutability**: `production_stage_logs` is strictly append-only.

### 2. DDL Slice (`production`)
```sql
CREATE SCHEMA IF NOT EXISTS production;
CREATE TYPE production.production_status AS ENUM (
    'queued', 'in_progress', 'blocked', 'completed', 'cancelled'
);
CREATE TYPE production.stage_name AS ENUM (
    'cutting', 'embellishment', 'sewing', 'finishing'
);
CREATE TYPE production.stage_status AS ENUM ('pending', 'in_progress', 'blocked', 'done');
CREATE TABLE production.productions (
    id UUID PRIMARY KEY DEFAULT public.uuid_generate_v7(),
    spk_number VARCHAR(10) NOT NULL UNIQUE,
    order_item_id UUID NOT NULL REFERENCES ordering.order_items(id) ON DELETE RESTRICT,
    order_number_snapshot VARCHAR(10) NOT NULL,
    status production.production_status NOT NULL DEFAULT 'queued',
    current_stage production.stage_name NOT NULL DEFAULT 'cutting',
    stage_status production.stage_status NOT NULL DEFAULT 'pending',
    target_quantity INTEGER NOT NULL CHECK (target_quantity > 0),
    completed_quantity INTEGER NOT NULL DEFAULT 0,
    issue_notes TEXT NULL,
    started_at TIMESTAMPTZ NULL,
    completed_at TIMESTAMPTZ NULL,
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
```

### 3. Application Boundary (Commands & Events)
- **Commands**: `InitializeProductionJobsCommand`, `AssignOperatorCommand`, `AdvanceStageCommand`, `ReportIssueCommand`, `ResolveIssueCommand`.
- **Events Published**: `prd.job_started`, `prd.job_ready_for_qc` (`{ production_id, completed_quantity }`).
- **Events Consumed**: `bil.payment_verified` (when DP verified -> advances order to `in_production` and jobs to `queued`), `ord.gate_overridden`, `qc.check_completed`.

### 4. API Endpoints
- `GET /api/v1/production/jobs` -> `Paginated<ProductionJobSummary>`
- `GET /api/v1/production/my-queue` -> `List<AssignedJob>` (Floor mobile view)
- `POST /api/v1/production/jobs/{id}/assign` -> `{ success: true }`
- `PUT /api/v1/production/jobs/{id}/advance` -> `{ id: UUID, current_stage: string, quantity_done: int }`
- `POST /api/v1/production/jobs/{id}/issue` -> `{ id: UUID, status: "blocked" }`
- `PUT /api/v1/production/jobs/{id}/resolve-issue` -> `{ id: UUID, status: "in_progress" }`

---

## Context 5: Quality Control (`qc`)

### 1. Domain Boundary & Invariants
- **Aggregate Root**: `QCCheck`
- **Entities / VOs**: `QCDefectItem`, `DefectCategory` (`stitching`, `finishing`, `embellishment`, `fabric`, `sizing`, `other`), `Severity` (`minor`, `medium`, `critical`).
- **Invariants**:
  - `quantity_passed + quantity_failed = quantity_checked`.
  - When status is `rework`, `rework_target_stage` must be declared (`sewing` or `finishing`).
  - When status is `scrap`, an escalation alert is triggered for Owner decision (remake or concession).

### 2. DDL Slice (`qc`)
```sql
CREATE SCHEMA IF NOT EXISTS qc;
CREATE TYPE qc.qc_status AS ENUM ('in_inspection', 'passed', 'rework', 'scrap');
CREATE TYPE qc.defect_category AS ENUM ('stitching', 'finishing', 'embellishment', 'fabric', 'sizing', 'other');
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
```

### 3. Application Boundary (Commands & Events)
- **Commands**: `PerformInspectionCommand`.
- **Events Published**: `qc.check_completed` (`{ qc_check_id, production_id, status, quantity_passed, rework_target_stage }`).
- **Events Consumed**: `prd.job_ready_for_qc`.

### 4. API Endpoints
- `GET /api/v1/qc/queue` -> `List<PendingQCJob>`
- `POST /api/v1/qc/checks` -> `{ id: UUID, status: string, quantity_passed: int }`
- `GET /api/v1/qc/checks/{id}` -> `QCCheckDetail`

---

## Context 6: Billing & Invoicing (`billing`)

### 1. Domain Boundary & Invariants
- **Aggregate Root**: `Payment`
- **Entities / VOs**: `PaymentVoid`, `Refund`, `Money` (`BIGINT` Rupiah minor units).
- **Invariants**:
  - Immutability: Payments are never updated or deleted; errors require a `PaymentVoid` compensating entry.
  - Voids and refunds can never exceed the original recorded payment amount.
  - Net paid calculation: `SUM(active verified payments) - SUM(refunds)`.

### 2. DDL Slice (`billing`)
```sql
CREATE SCHEMA IF NOT EXISTS billing;
CREATE TYPE billing.payment_record_status AS ENUM ('recorded', 'verified', 'voided');
CREATE TYPE billing.payment_type AS ENUM ('dp', 'pelunasan');
CREATE TYPE billing.payment_method AS ENUM ('cash', 'bank_transfer', 'qris', 'other');
CREATE TABLE billing.payments (
    id UUID PRIMARY KEY DEFAULT public.uuid_generate_v7(),
    order_id UUID NOT NULL REFERENCES ordering.orders(id) ON DELETE RESTRICT,
    amount BIGINT NOT NULL CHECK (amount > 0),
    payment_type billing.payment_type NOT NULL,
    payment_method billing.payment_method NOT NULL,
    destination_bank VARCHAR(100) NULL,
    recorded_by_user_id UUID NOT NULL REFERENCES iam.users(id) ON DELETE RESTRICT,
    reference_number VARCHAR(100) NULL,
    proof_file_path VARCHAR(255) NULL,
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
```

### 3. Application Boundary (Commands & Events)
- **Commands**: `RecordPaymentCommand`, `VerifyPaymentCommand`, `VoidPaymentCommand`, `IssueRefundCommand`.
- **Events Published**: `bil.payment_recorded` (`{ payment_id, order_id, amount }`), `bil.payment_verified` (`{ payment_id, order_id, amount, is_dp_satisfied }`), `bil.payment_voided`.
- **Events Consumed**: `ord.order_confirmed`.

### 4. API Endpoints
- `GET /api/v1/billing/payments` -> `Paginated<PaymentRecord>`
- `POST /api/v1/billing/payments` -> `{ id: UUID, amount: int, is_voided: false }`
- `POST /api/v1/billing/payments/{id}/verify` -> `{ status: "verified" }`
- `POST /api/v1/billing/payments/{id}/void` -> `{ void_id: UUID, is_voided: true }`
- `POST /api/v1/billing/refunds` -> `{ refund_id: UUID, amount: int }`
- `GET /api/v1/billing/orders/{id}/print/invoice` -> `HTML Invoice / Kwitansi Printout`

---

## Context 7: Fulfillment & Logistics (`fulfillment`)

### 1. Domain Boundary & Invariants
- **Aggregate Root**: `Shipment`
- **Entities / VOs**: `ShipmentItem`, `DeliveryMethod` (`third_party_courier`, `workshop_driver`, `self_pickup`), `TrackingNumber`.
- **Invariants**:
  - `delivery_method = 'self_pickup'` does not require `courier` or `tracking_number`.
  - Dispatch gate validation: Order must be verified QC passed and fully paid (or authorized credit) before dispatch.

### 2. DDL Slice (`fulfillment`)
```sql
CREATE SCHEMA IF NOT EXISTS fulfillment;
CREATE TYPE fulfillment.delivery_method AS ENUM ('third_party_courier', 'workshop_driver', 'self_pickup');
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
```

### 3. Application Boundary (Commands & Events)
- **Commands**: `CreateShipmentCommand`, `UpdateShipmentStatusCommand`.
- **Events Published**: `flf.shipment_dispatched` (`{ shipment_id, order_id, courier, tracking_number }`).

### 4. API Endpoints
- `GET /api/v1/fulfillment/shipments` -> `Paginated<ShipmentSummary>`
- `POST /api/v1/fulfillment/shipments` -> `{ id: UUID, status: "packed" }`
- `PUT /api/v1/fulfillment/shipments/{id}/status` -> `{ id: UUID, status: string }`
- `GET /api/v1/fulfillment/shipments/{id}/print/delivery-note` -> `HTML Surat Jalan Printout`

---

## Context 8: Supporting Context (`supporting`)

### 1. Domain Boundary & Invariants
- **Aggregate Roots**: `AuditLog`, `Notification`
- **Invariants**:
  - `audit_logs` are strictly append-only; zero updates or deletes permitted.
  - Plaintext customer PII must never be stored inside `audit_logs.old_values` or `new_values`.

### 2. DDL Slice (`supporting`)
```sql
CREATE SCHEMA IF NOT EXISTS supporting;
CREATE TABLE supporting.notifications (
    id UUID PRIMARY KEY DEFAULT public.uuid_generate_v7(),
    recipient_user_id UUID NOT NULL,
    title VARCHAR(255) NOT NULL,
    message TEXT NOT NULL,
    metadata JSONB NULL,
    is_read BOOLEAN NOT NULL DEFAULT false,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE TABLE supporting.audit_logs (
    id UUID PRIMARY KEY DEFAULT public.uuid_generate_v7(),
    actor_user_id UUID NULL,
    table_name VARCHAR(100) NOT NULL,
    record_id VARCHAR(100) NOT NULL,
    action VARCHAR(20) NOT NULL,
    old_values JSONB NULL,
    new_values JSONB NULL,
    ip_address VARCHAR(45) NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX idx_sup_notif_user ON supporting.notifications(recipient_user_id, is_read);
CREATE INDEX idx_sup_audit_target ON supporting.audit_logs(table_name, record_id);
CREATE INDEX idx_sup_audit_brin ON supporting.audit_logs USING BRIN(created_at);
```

### 3. Application Boundary & Endpoints
- `POST /api/v1/supporting/uploads` -> `{ file_path: string, sha256_hash: string }`
- `GET /api/v1/supporting/notifications` -> `List<Notification>`
- `PUT /api/v1/supporting/notifications/{id}/read` -> `{ success: true }`
- `GET /api/v1/supporting/audit-logs` -> `Paginated<AuditLog>`

---

## Token Efficiency Matrix

| Bounded Context | Lines of Spec | Estimated LLM Tokens | Autonomous Generation Target |
| :--- | :---: | :---: | :--- |
| **IAM** | ~55 | ~850 | `src/domains/iam` & `frontend/src/modules/auth` |
| **CRM** | ~60 | ~900 | `src/domains/crm` & `frontend/src/modules/customers` |
| **Ordering** | ~75 | ~1,200 | `src/domains/ordering` & `frontend/src/modules/ordering` |
| **Production** | ~65 | ~1,050 | `src/domains/production` & `frontend/src/modules/production` |
| **QC** | ~55 | ~850 | `src/domains/qc` & `frontend/src/modules/qc` |
| **Billing** | ~60 | ~950 | `src/domains/billing` & `frontend/src/modules/billing` |
| **Fulfillment** | ~60 | ~950 | `src/domains/fulfillment` & `frontend/src/modules/fulfillment` |
| **Supporting** | ~45 | ~700 | `src/domains/supporting` & Shared infrastructure |
| **TOTAL** | **~475** | **~7,450** | *(Entire system partitioned; ~1,000 tokens per prompt!)* |
