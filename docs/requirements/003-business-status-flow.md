# SewERP — Business Flow & Status Flow Specification

> **Document Version**: 2.0 (MVP Aligned)  
> **Date**: 2026-11-20  
> **Status**: Approved Foundation for ERD, API, UI/UX, & Technical Architecture  
> **Target System**: SewERP (Konveksi Management System)  
> **Scope**: Lean MVP (v1.0) with Explicit Post-MVP (v1.1 / v2.0) Extension Points  
> **Target Audience**: Software Architects, Full-stack Developers (Rust/SolidJS), QA Engineers, Operations Managers  
> **Supported Platforms**: Responsive Web (Desktop Admin/Owner) & Mobile Web (Production/QC Floor)  
> **Primary References**: [001-SRS.md](001-SRS.md), [002-challenge-requirement.md](002-challenge-requirement.md)

---

## Document Overview & Architecture Blueprint

This document defines the **authoritative, field-validated business workflows, state machines, lifecycle models, role permissions, and edge-case handling protocols** for SewERP.

Following the architectural audit in `002-challenge-requirement.md` and alignment with `001-SRS.md`, this specification adheres to a **Two-Tier Architecture**:
1. **Tier 1 (MVP v1.0 Scope)**: A deterministic, lean, and resilient core designed specifically for Indonesian garment manufacturing SMEs (UMKM). It eliminates premature enterprise complexity (such as mid-production batch splitting, piece-by-piece mobile tap logging across 7 stages, automated 48-hour warranty crons, and dual-key design reviews) while hardening real-world failure points (payment immutability, data entry typo voiding, production blockers, customer WhatsApp approval proof, and strict DP/pelunasan release gates).
2. **Tier 2 (Post-MVP Roadmap: v1.1 / v2.0)**: Advanced automation, partial delivery splitting, piece-rate payroll, CRM pipelines, and courier/payment gateway integrations, preserved as designated extension points without polluting the MVP implementation.

### Core Architectural Principles
1. **Deterministic State Machines**: Every business entity (Order, Design, Payment, Production Job, QC Check, Shipment) transitions through explicit, mathematically verifiable states. No implicit status changes or magic boolean flags.
2. **Strict Financial Invariance & Ledger Immutability**: All payment entries are append-only. Existing payments cannot be modified in-place or deleted. Correcting administrative typos is executed via formal voiding records (`payment_voids`) or authorized refunds (`refunds`). Order balance is derived from verified ledgers.
3. **Item-Level Operational Granularity**: Commercial contracts are encapsulated in an Order, but physical manufacturing assets (designs, patterns, cutting, sewing, finishing, QC) are scoped per **Order Item**. An order with 200 Polo Shirts and 50 Jackets executes separate, asynchronous production and design lifecycles.
4. **Guarded Business Gates**:
   - **Production Release Gate**: Physical fabric cutting cannot commence until **100% of item designs are approved** AND **down payment threshold ($\ge 50\%$) is verified** (or Owner cryptographic override is recorded).
   - **Shipment Release Gate**: Finished goods cannot leave the workshop premises until **100% of items pass QC** AND **order balance is fully paid** (or Owner credit waiver is recorded).
5. **Practical Factory Floor Operations**: Mobile web interfaces for floor workers are designed for high-throughput, low-friction operation. Floor tracking relies on whole-batch stage handoffs and blocker alerts, avoiding unrealistic piece-by-piece mobile logging.
6. **Strict Separation of Duties (SoD)**: Enforces clear permission boundaries between Owner (strategic/commercial gatekeeper, voiding, refunds), Admin (operational intake, design coordination, payments, logistics), Production Staff (manufacturing execution and blocker reporting), and QC Staff (independent quality gating).

---

## Table of Contents

1. [Master Business Flow](#1-master-business-flow)
2. [Customer Lifecycle Flow](#2-customer-lifecycle-flow)
3. [Order Lifecycle Flow & Gate Transition Model](#3-order-lifecycle-flow--gate-transition-model)
4. [Design Approval Flow](#4-design-approval-flow)
5. [Payment Flow & Financial State Machine](#5-payment-flow--financial-state-machine)
6. [Production Flow & Workshop Stage Tracking](#6-production-flow--workshop-stage-tracking)
7. [Quality Control (QC) Flow & Defect Management](#7-quality-control-qc-flow--defect-management)
8. [Shipment Flow & Logistics Lifecycle](#8-shipment-flow--logistics-lifecycle)
9. [Role Workflow & RACI Matrix](#9-role-workflow--raci-matrix)
10. [Notification Matrix](#10-notification-matrix)
11. [Audit Trail & Compliance Flow](#11-audit-trail--compliance-flow)
12. [Edge Cases & Exception Handling Playbooks](#12-edge-cases--exception-handling-playbooks)
13. [Master Status Dictionary & Enums](#13-master-status-dictionary--enums)
14. [Master State Transition Tables](#14-master-state-transition-tables)
15. [Roadmap Phasing & Alignment Matrix (MVP vs v1.1 vs v2.0)](#15-roadmap-phasing--alignment-matrix)

---

## 1. Master Business Flow

The Master Business Flow outlines the complete lifecycle of a garment order from customer booking to delivery.

### 1.1 End-to-End Swimlane Workflow (MVP v1.0)

```mermaid
flowchart TD
    subgraph ORDER_INTAKE["Phase 1: Order Booking & Item Breakdown"]
        C1[Customer Inquiry on WhatsApp / Walk-in] --> A1[Admin: Create Customer & Order Draft]
        A1 --> A2[Admin: Add Order Items with Size Breakdown Matrix]
        A2 --> A3[Set Target Deadline & Confirm Order]
    end

    subgraph DESIGN_GATE["Phase 2: Design Upload & Customer Approval Gate"]
        A3 --> A4[Admin/Designer: Upload Item Mockup & Vector Specs]
        A4 --> C2[Customer Reviews Mockup on WhatsApp]
        C2 --> D1{Customer Decision}
        D1 -->|Revision Requested| A4
        D1 -->|Rejected| X1([Order Cancelled / Spec Redo])
        D1 -->|Approved ACC| A5[Admin: Upload WhatsApp Proof of ACC & Mark Approved]
    end

    subgraph FINANCE_DP["Phase 3: Down Payment (DP) Gate"]
        A5 --> A6[Admin: Send DP Bill / Invoice >= 50%]
        A6 --> C3[Customer: Transfer Down Payment]
        C3 --> A7[Admin: Record Payment Record]
        A7 --> D2{DP Threshold Met? (>= 50%)}
        D2 -->|No: Underpaid| A6
        D2 -->|Yes: Cleared| O1[System/Owner: Release Order to In Production]
    end

    subgraph PRODUCTION_EXEC["Phase 4: Production Execution (Per Item SPK)"]
        O1 --> P1[Production Staff: Receive Assigned Job]
        P1 --> P2[Stage 1: Cutting / Potong]
        P2 --> D3{Has Embellishment?}
        D3 -->|Yes: Sablon / Bordir| P3[Stage 2: Sablon / Bordir]
        D3 -->|No: Plain| P4[Stage 3: Sewing / Jahit]
        P3 --> P4
        P4 --> P5[Stage 4: Finishing - Trim, Press, Label]
        P5 --> Q1[Submit Completed Batch to QC]
    end

    subgraph QUALITY_ASSURANCE["Phase 5: Quality Control (QC) Gate"]
        Q1 --> Q2[QC Staff: Inspect Batch against Design & Specs]
        Q2 --> D4{QC Verdict}
        D4 -->|Passed 100%| Q3[Mark Item QC Passed]
        D4 -->|Defect / Fail| Q4[Log Defect Category, Notes & Photo]
        Q4 --> P4
    end

    subgraph FINANCE_FINAL["Phase 6: Final Settlement (Pelunasan) Gate"]
        Q3 --> A8[Admin: Send Pelunasan Bill + Photo Proof]
        A8 --> C4[Customer: Pay Remaining Balance]
        C4 --> A9[Admin: Record Pelunasan Payment]
        A9 --> D5{Paid Amount >= Total Amount?}
        D5 -->|Pending Balance| A8
        D5 -->|Cleared / Fully Paid| S1[Order Status: Ready to Ship]
    end

    subgraph SHIPMENT_DISPATCH["Phase 7: Packing, Logistics & Dispatch"]
        S1 --> S2[Admin: Pack Goods & Create Shipment Record]
        S2 --> D6{Delivery Method}
        D6 -->|Courier: JNE/J&T/Indah| S3[Input Courier & Waybill / Resi]
        D6 -->|Workshop Driver / Pickup| S4[Input Driver Name / Customer Handover]
        S3 --> S5[Shipment Status: Shipped]
        S4 --> S5
        S5 --> S6[Handover / Delivery Confirmed]
        S6 --> S7[Shipment & Order Status: Delivered]
        S7 --> Z1([Order Lifecycle Complete])
    end
```

### 1.2 Phase-by-Phase Operational Description

#### Phase 1: Order Booking & Item Breakdown
- **Input**: Customer specifications confirmed via WhatsApp, phone, or in-person consultation (product category, fabric type, colors, size counts, deadline).
- **Process**: Admin creates or selects the Customer profile. Admin generates a new Order. The system creates a unique, human-readable 10-character Base-36 order number (e.g. `1ZTI8TUUYR`). Admin adds Order Items with detailed **Size Breakdown Matrices** (e.g. S: 10, M: 25, L: 35, XL: 20, XXL: 10) and unit pricing.
- **Gate**: Order cannot advance from `draft` to `confirmed` until at least 1 item exists with valid quantities and a future deadline.
- *(Roadmap Note: Formal Quotation / Price Estimation Engine is slated for v1.1. In MVP, orders start directly at booking).*

#### Phase 2: Design Upload & Customer Approval Gate
- **Input**: Vector logo files, placement guides, mockup PDFs, or high-res raster art.
- **Process**: Admin or In-House Designer uploads the production mockup per Order Item. The customer reviews the mockup (primarily over WhatsApp).
- **Gate (Customer ACC Proof)**: Customer gives final approval. Admin uploads the **Customer ACC Proof** (WhatsApp screenshot or signed mockup sheet) and sets design status to `approved`. Production cannot start without approved designs.

#### Phase 3: Down Payment (DP) Gate
- **Input**: Total order amount and approved designs.
- **Process**: Admin issues payment instructions. Standard policy mandates **minimum 50% down payment** before purchasing fabric or cutting panels. Customer transfers funds. Admin logs the payment transaction (`billing.payments`).
- **Gate**: Order automatically unlocks from `confirmed` to `in_production` when verified `paid_amount >= dp_target_amount` (50% of total) AND all item designs are approved. An Owner override allows production release under exceptional circumstances with an audit trail.

#### Phase 4: Production Execution (Item-Level Multi-Stage)
- **Input**: Production release trigger creates production jobs (`production.productions`) per Order Item with unique SPK numbers.
- **Process**: Production floor personnel view their assigned jobs on mobile browsers. Garments move sequentially through standard workshop stages:
  1. `cutting` (Pemotongan bahan sesuai pola).
  2. `embellishment` (Sablon / DTF / Bordir — conditional stage).
  3. `sewing` (Penjahitan & perakitan panel).
  4. `finishing` (Pembersihan sisa benang, pasang kancing/label, steam gosok).
- **Blocker Reporting**: If an issue occurs (e.g. fabric flaw, needle break, electricity outage), staff taps "Report Blocker" on their mobile device, flagging the job as `blocked` and alerting Admin/Owner.

#### Phase 5: Quality Control (QC) Gate
- **Input**: Finished garments delivered to QC table.
- **Process**: QC Staff inspects garments against approved mockups, sizing tolerances, and stitching standards.
- **Gate**:
  - *Pass*: Batch marked `passed`. Item unlocks for packaging and invoicing.
  - *Rework*: Defects logged with category, description, and photo. Job routed back to `sewing` or `finishing` for repair.
  - *Scrap*: Severe, unrecoverable defect escalated to Owner for scrap/remake authorization.

#### Phase 6: Final Settlement (Pelunasan) Gate
- **Input**: All items in order reach `qc_passed`.
- **Process**: Admin generates the final settlement invoice: `remaining_balance = total_amount + shipping_fee - paid_amount`. Admin shares photos of completed garments with customer on WhatsApp. Customer transfers the remaining balance.
- **Gate**: Goods CANNOT be marked `ready_to_ship` or dispatched until `paid_amount >= total_amount` (or Owner logs a credit/COD waiver).

#### Phase 7: Packing, Logistics & Dispatch
- **Input**: Order status `ready_to_ship`.
- **Process**: Admin packs garments into bundles/boxes. Admin creates the shipment record, selecting between Third-Party Courier (JNE, J&T, SiCepat, Indah Cargo) or Internal Workshop Courier / Self-Pickup.
- **Gate**: Admin records tracking waybill number (nomor resi) or delivery note. Order moves to `shipped`. Once delivered/collected, status updates to `delivered` (terminal state).

---

## 2. Customer Lifecycle Flow

The Customer entity represents retail buyers, corporate clients, and brand resellers. In MVP, customer status is streamlined to operational essentials while protecting customer PII under Indonesian data privacy principles.

### 2.1 Customer State Machine Diagram

```mermaid
stateDiagram-v2
    [*] --> active : Customer Created
    active --> blacklisted : Payment Default / Bad Debt / Severe Fraud
    blacklisted --> active : Owner Debt Settlement Override
    active --> [*]
```

### 2.2 Customer Status Definitions & Business Rules

| Status | Business Meaning | Operational Rule | Allowed Actions | Blocked Actions |
| :--- | :--- | :--- | :--- | :--- |
| **`active`** | Valid customer in good standing. | Default state upon creation. Represents new leads, active buyers, and repeat clients. | Create orders, record payments, view history. | None. |
| **`blacklisted`** | Flagged client blocked due to non-payment, bad checks, or abusive behavior. | Set manually by Owner with mandatory documented justification. | View historical orders, settle outstanding debt. | **STRICTLY BLOCKED** from creating new orders or quotations. |

### 2.3 Customer Insights via Dynamic SQL (No Fragile Cron States)
In MVP, customer tiers and repeat statuses are **queried dynamically** rather than maintained via complex cron jobs:
- **Total Orders**: `SELECT COUNT(*) FROM ordering.orders WHERE customer_id = $1 AND status != 'cancelled'`
- **Lifetime Value (LTV)**: `SELECT COALESCE(SUM(paid_amount), 0) FROM ordering.orders WHERE customer_id = $1`
- **Repeat Customer**: Evaluated on UI as `total_orders >= 2`.

### 2.4 Duplicate Detection & PII Security
- **PII Encryption**: Customer phone, email, and address are encrypted with AES-256-GCM.
- **Duplicate Prevention**: To allow quick search and prevent duplicate customer records without decrypting the entire table, a deterministic blind index is maintained:
  $$\text{phone\_blind\_index} = \text{HMAC-SHA256}(\text{normalized\_phone}, \text{ENV['BLIND\_INDEX\_SALT']})$$
- When Admin enters a phone number during customer creation, the system checks for existing blind index matches. If found, Admin is prompted to view the existing customer.
- *(Roadmap Note: Formal customer merge protocols with foreign key reassignment are scheduled for v1.1).*

---

## 3. Order Lifecycle Flow & Gate Transition Model

The Order entity represents the binding commercial contract between the konveksi workshop and the client.

### 3.1 Order State Machine Diagram (MVP v1.0)

```mermaid
stateDiagram-v2
    [*] --> draft : Admin Creates Order
    draft --> confirmed : Admin Confirms Items & Deadline
    draft --> cancelled : Cancelled before confirmation

    confirmed --> in_production : GATE MET: DP >= 50% AND All Designs Approved
    confirmed --> cancelled : Cancelled (DP not received / Abandoned)

    in_production --> qc_in_progress : All Item Production Finished
    in_production --> on_hold : Floor Blocker Reported
    in_production --> cancelled : Owner Cancellation (Sunk Cost Assessed)

    on_hold --> in_production : Blocker Resolved / Resumed
    on_hold --> cancelled : Order Terminated

    qc_in_progress --> in_production : QC Failed (Rework Required)
    qc_in_progress --> ready_to_ship : GATE MET: All Items QC Passed AND Paid Amount >= Total

    ready_to_ship --> shipped : Goods Handed Over / Courier Resi Assigned
    shipped --> delivered : Delivery Confirmed / Handover Complete

    delivered --> [*]
    cancelled --> [*]
```

### 3.2 Granular Order Status Specification

| Status | Operational Meaning | Entry Conditions | Exit Conditions | Allowed Operations |
| :--- | :--- | :--- | :--- | :--- |
| **`draft`** | Order is being configured. Items, sizing, and pricing are mutable. | Admin initializes order. | Admin finalizes and confirms order. | Edit items, change pricing, set deadline, cancel. |
| **`confirmed`** | Order items and deadline locked. Awaiting design sign-offs and down payment. | $\ge 1$ item added, quantities match size sum, future deadline set. | DP verified AND all item designs approved. | Upload mockups, record DP payment, view status. |
| **`in_production`** | Workshop floor actively manufacturing garments. | Gate verified: $\text{DP} \ge 50\%$ AND all designs approved. | All item jobs report finishing complete. | Advance production stages, report blockers. |
| **`on_hold`** | Production frozen due to material defect, machine breakdown, or dispute. | Floor worker or Admin reports critical blocker. | Blocker marked resolved by Admin/Owner. | Investigate bottleneck, resolve material supply. |
| **`qc_in_progress`** | All garments finished; undergoing physical QC inspection. | All production jobs for all order items completed. | All items pass QC AND final balance settled. | Perform QC checks, record defects, route rework. |
| **`ready_to_ship`** | Goods inspected, packed, and fully paid. Staged for pickup or courier. | 100% items QC passed AND `paid_amount >= total_amount`. | Shipment record created and goods dispatched. | Create shipment, print packing slip, pack boxes. |
| **`shipped`** | Consignment in transit with third-party courier or internal driver. | Courier tracking resi attached or driver dispatched. | Customer receives package or courier confirms delivery. | Track waybill, send resi to customer. |
| **`delivered`** | Goods received and verified by customer. Terminal success state. | Recipient acknowledges delivery or self-pickup complete. | Terminal state for MVP. | View order history, view audit logs. |
| **`cancelled`** | Order terminated prior to completion. Terminal cancel state. | Cancelled with mandatory recorded reason. | Terminal state for MVP. | View settlement notes, process refunds if applicable. |

### 3.3 The Two Hard Business Gates

#### Gate 1: Production Release Gate (`confirmed` $\rightarrow$ `in_production`)
An order CANNOT transition into `in_production` unless **both** of the following validation rules pass:
1. **Design Requirement**: Every order item has an associated `design_approvals` record with `status = 'approved'`.
2. **Financial Commitment**: Verified `paid_amount >= dp_target_amount` (where $\text{dp\_target\_amount} = \text{total\_amount} \times 0.50$).
   - *Exception*: Owner can trigger an administrative override (`owner_dp_override = true`) with a mandatory audit justification (e.g. government tender or trusted corporate client).

#### Gate 2: Shipment Release Gate (`qc_in_progress` $\rightarrow$ `ready_to_ship`)
An order CANNOT transition into `ready_to_ship` unless **both** of the following validation rules pass:
1. **Quality Requirement**: Every order item has a `qc_checks` record with `status = 'passed'`.
2. **Financial Settlement**: Verified `paid_amount >= total_amount`.
   - *Exception*: Owner can authorize a credit release (`owner_credit_waiver = true`) for established corporate clients with NET 30 terms.

---

## 4. Design Approval Flow

In garment manufacturing, different items in the same order (e.g. Polo Shirt vs Baseball Cap) have completely distinct mockups, embroidery files, and print dimensions. Therefore, **design approval is scoped strictly to individual Order Items (`design_approvals.order_item_id`)**.

### 4.1 Design Lifecycle State Diagram

```mermaid
stateDiagram-v2
    [*] --> draft : Upload Vector / Mockup File
    draft --> revision_requested : Customer Requests Adjustments
    revision_requested --> draft : Upload Revised Mockup v(N+1)
    draft --> approved : Customer ACC Confirmed + Proof Attached
    draft --> rejected : Concept Rejected by Customer
    approved --> [*] : Production Gate Unlocked
```

### 4.2 Design Status Definitions

| Status | Meaning | Operational Context |
| :--- | :--- | :--- |
| **`draft`** | Initial mockup uploaded. Under review with customer. | Admin/Designer uploads file, generates preview link. |
| **`revision_requested`** | Customer requested modifications (color, font, size). | Customer feedback text logged; designer prepares `v(N+1)`. |
| **`approved`** | Customer formally confirmed and approved the mockup (ACC). | Mandatory WhatsApp screenshot or signed mockup uploaded. |
| **`rejected`** | Customer fundamentally rejected artwork. | Order halted or spec renegotiated. |

### 4.3 Versioning & WhatsApp ACC Evidence Capture
1. **Immutable Versioning**: Every revision increments the version counter (`v1`, `v2`, `v3`). Previous files are preserved in object storage with SHA-256 checksums for audit defense.
2. **Customer ACC Proof Requirement**: To prevent future disputes ("Saya tidak pernah setuju warna ini"), setting a design to `approved` requires Admin to attach a **Customer ACC Evidence Attachment** (screenshot of the WhatsApp approval message or signed PDF).
3. **Post-Approval Lock**: Once `approved`, the design is locked. Any changes requested after fabric cutting begins trigger **EC-01 (Post-Approval Design Change Playbook)**.

---

## 5. Payment Flow & Financial State Machine

Financial tracking in SewERP follows strict double-entry principles and append-only ledgers. Financial balances are computed directly from transaction rows.

### 5.1 Financial Core Equations & Invariants

$$\text{Order Total Amount} = \sum (\text{Active Order Items} \times \text{Unit Price}) + \text{Shipping Fee} - \text{Discount}$$

$$\text{Net Paid Amount} = \sum (\text{Verified Payments}) - \sum (\text{Approved Refunds})$$

$$\text{Remaining Balance} = \text{Order Total Amount} - \text{Net Paid Amount}$$

$$\text{DP Target Amount} = \text{Order Total Amount} \times 0.50$$

### 5.2 Order Payment Status Lifecycle

```mermaid
stateDiagram-v2
    [*] --> unpaid : Order Created (Total > 0)
    unpaid --> partial : Payment Received < Total Amount
    unpaid --> paid : 100% Upfront Payment Received
    partial --> paid : Final Pelunasan Received
    partial --> refunded : Cancelled & Refunded
    paid --> refunded : Cancelled & Full Refund Issued
```

### 5.3 Order Payment Status Definitions

| Status | Mathematical Condition | Gate Impact | Description |
| :--- | :--- | :--- | :--- |
| **`unpaid`** | $\text{Net Paid} = 0$ | 🔴 Production & Shipment Locked | Zero payment received. |
| **`partial`** | $0 < \text{Net Paid} < \text{Total Amount}$ | 🟢 Production Unlocked if $\ge \text{DP Target}$<br>🔴 Shipment Locked | Down payment or mid-term installment received. |
| **`paid`** | $\text{Net Paid} \ge \text{Total Amount}$ | 🟢 Production & Shipment Unlocked | Order balance completely settled. |
| **`refunded`** | $\text{Net Paid} = 0 \land \text{Refunds} > 0$ | 🔴 Production & Shipment Locked | Order cancelled & refunded. |

### 5.4 Individual Payment Record Lifecycle (`billing.payments`)
Every payment entry represents an immutable bank or cash transfer:
1. **`recorded`**: Admin records the transfer amount, payment method (BCA, Mandiri, BRI, Cash), payment date, and bank reference/receipt attachment.
2. **`verified`**: Owner or Finance Officer verifies the entry against bank mutation statements.
3. **`voided`**: If an Admin makes a data-entry typo (e.g. enters Rp 10.000.000 instead of Rp 1.000.000), the record CANNOT be modified or deleted. The Owner executes a **Void Payment**, creating a compensating entry in `payment_voids`. The system immediately recomputes the order's `paid_amount`.

---

## 6. Production Flow & Workshop Stage Tracking

Production is tracked at the **Order Item** level via production jobs (SPK).

### 6.1 Garment Production Stage Sequence

```mermaid
flowchart LR
    P1[Cutting / Potong] --> D1{Embellishment?}
    D1 -->|Yes: Sablon / Bordir| P2[Sablon / Bordir]
    D1 -->|No: Plain Garment| P3[Sewing / Jahit]
    P2 --> P3
    P3 --> P4[Finishing - Trim, Press, Label]
    P4 --> QC([Deliver to QC])
```

### 6.2 Standard Workshop Stages

| # | Stage Code | Stage Name (ID) | Description | Condition |
| :--- | :--- | :--- | :--- | :--- |
| 1 | `cutting` | Pemotongan (Cutting) | Fabric spreading and panel cutting according to sizing matrix. | Mandatory for all items. |
| 2 | `embellishment`| Sablon / Bordir | Silkscreen, DTF printing, or computer embroidery on cut panels. | Active only if item specs require print/embroidery. Skipped otherwise. |
| 3 | `sewing` | Penjahitan (Sewing) | Assembling cut panels into completed garments. | Mandatory for all items. |
| 4 | `finishing` | Finishing & Gosok | Trimming loose threads, button attachment, steam ironing, and brand tagging. | Mandatory for all items. |

### 6.3 SPK Job Status Lifecycle (`production.productions`)

```mermaid
stateDiagram-v2
    [*] --> queued : Order Enters In Production
    queued --> in_progress : Staff Starts Work on Stage
    in_progress --> blocked : Floor Blocker Occurs (Fabric flaw, machine breakdown)
    blocked --> in_progress : Blocker Resolved
    in_progress --> completed : Finishing Complete (Batch Sent to QC)
    completed --> [*]
```

| Job Status | Meaning | Action Trigger |
| :--- | :--- | :--- |
| **`queued`** | Job created and assigned. Awaiting floor kickoff. | Order moves to `in_production`. |
| **`in_progress`** | Floor staff actively executing current stage. | Staff taps "Start Stage" on mobile interface. |
| **`blocked`** | Work halted due to impediment. Alerts Owner/Admin. | Staff taps "Report Blocker" + selects category. |
| **`completed`** | All units finished through finishing; ready for QC. | Finishing completed and delivered to QC station. |

### 6.4 Practical Floor Tracking for MVP
- **Whole-Batch Tracking**: Instead of requiring workers to tap "+20 pieces" every 30 minutes, MVP tracks stage completion at the batch level (e.g. "Item #1 - 100 Polo Shirts advanced to Sewing").
- **Blocker Reporting**: When a machine fails or fabric runs short, staff taps "Report Blocker", picks a category (`material_defect`, `machine_breakdown`, `spec_confusion`), and types a brief note. This immediately changes SPK status to `blocked` and flags the Order dashboard.

---

## 7. Quality Control (QC) Flow & Defect Management

QC acts as the physical gatekeeper preventing flawed products from reaching the customer.

### 7.1 QC Lifecycle Diagram

```mermaid
stateDiagram-v2
    [*] --> in_inspection : Garments Received at QC Table
    in_inspection --> passed : 100% Units Pass Quality Standard
    in_inspection --> rework : Defects Found (Repairable)
    in_inspection --> scrap : Unrecoverable Damage (Severe fabric tear/ruined print)
    
    rework --> in_inspection : Repaired Units Resubmitted to QC
    passed --> [*] : Cleared for Packing & Invoicing
    scrap --> [*] : Escalated to Owner for Remake Decision
```

### 7.2 Structured Defect Classification

QC Staff must categorize defects using standardized classifications rather than free text:

| Defect Category | Common Defect Examples | Severity | Default Rework Target Stage |
| :--- | :--- | :--- | :--- |
| **Stitching (Jahitan)** | Loose seams (jahitan lepas), crooked stitch (jahitan melenceng) | 🟡 Medium | Route back to `sewing` |
| **Finishing (Finishing)**| Loose threads (sisa benang), missing button, wrinkled press | 🟢 Minor | Route back to `finishing` |
| **Stain / Cleanliness** | Machine oil stain, tailor chalk marks | 🟢 Minor | Chemical spot clean in `finishing` |
| **Embellishment (Sablon/Bordir)**| Cracked ink, color bleed, misaligned embroidery | 🔴 Critical | Touch-up or scrap panel |
| **Dimension / Sizing** | Off-spec sizing (> 2.5 cm outside tolerance) | 🔴 Critical | Escalate to Owner |

### 7.3 Rework Workflow & Circuit Breaker
1. **Rework Ticket**: When QC marks an item as `rework`, QC Staff selects the target stage (`sewing` or `finishing`), selects defect categories, and attaches a photo of the defect.
2. The assigned production staff receives an instant notification, repairs the garments, and marks them resubmitted to QC.
3. **Circuit Breaker**: An item can undergo a **maximum of 2 rework attempts**. If it fails a 3rd time, the system auto-locks the item and escalates to the Owner for a decision: **Scrap & Remake** or **Customer Concession Waiver** (customer accepts minor flaw for a negotiated discount).

### 7.4 Scrap Handling SOP (MVP)
Ketika produk diklasifikasikan sebagai `scrap` (cacat permanen tidak dapat diperbaiki):
1. **Opsi Utama (Remake / Potong Ulang)**: Admin/Owner menerbitkan perintah potong ulang (*remake*) sejumlah unit yang rusak untuk memotong kain dan menjahit unit pengganti, menjaga pemenuhan kuantiti pesanan 100%.
2. **Opsi Alternatif (Toleransi Kurang Kirim)**: Jika kain habis atau waktu mendesak dan pelanggan sepakat menerima sejumlah yang lulus QC (misal 95 dari 100 pcs), Admin melakukan penyesuaian total tagihan pada pesanan (*prorated order deduction*) sebelum invoice pelunasan diterbitkan.

---

## 8. Shipment Flow & Logistics Lifecycle

Shipment mengelola pengemasan, pengiriman, dan serah terima barang. Di MVP, SewERP memberlakukan **1 pengiriman utama per order** untuk menjaga alur kerja tetap sederhana dan andal.

### 8.1 Shipment Lifecycle State Diagram

```mermaid
stateDiagram-v2
    [*] --> packed : Goods Boxed & Shipping Record Created
    packed --> shipped : Handed Over to Courier / Dispatched
    packed --> cancelled : Cancelled Pre-Dispatch
    shipped --> delivered : Delivered / Collected by Customer
    delivered --> [*]
```

### 8.2 Shipment Status Definitions

| Status | Meaning | Operational Action |
| :--- | :--- | :--- |
| **`packed`** | Garments folded, polybagged, boxed, and weighed. | Admin prepares shipping label & packing slip. |
| **`shipped`** | Handed over to third-party courier or internal driver. | Courier resi tracking number recorded. |
| **`delivered`** | Package delivered to recipient or self-pickup complete. | Delivery proof uploaded or handover confirmed. Terminal state. |
| **`cancelled`** | Shipment cancelled before departure. | Goods returned to workshop holding bay. |

### 8.3 Delivery Channels
1. **Third-Party Logistics (3PL)**: JNE, J&T, SiCepat, Indah Cargo, Lion Parcel. Admin inputs courier name and tracking number (nomor resi) manually.
2. **Workshop Driver / Self-Pickup (Ambil Sendiri)**: Handled directly at the workshop. Admin records recipient name and signs off handover.

### 8.4 Physical Operational Documents (@media print)
Di MVP, SewERP menyediakan view HTML siap cetak browser (`Ctrl+P`) untuk operasional lantai pabrik:
1. **Surat Perintah Kerja (SPK Fisik)**: Rincian bahan, warna, matriks ukuran (S/M/L/XL), gambar desain mockup, dan barcode SPK 10-karakter untuk ditempel di bundle kain meja potong.
2. **Surat Jalan / Packing Slip**: Lembar resmi pengiriman barang yang dibawa sopir/kurir berisi daftar item, kuantiti, dan kolom tanda tangan serah terima fisik.
3. **Invoice / Kwitansi Pembayaran**: Faktur cetak bukti pembayaran DP dan Pelunasan untuk arsip SPJ pelanggan B2B/instansi.

---

## 9. Role Workflow & RACI Matrix

SewERP enforces clear separation of duties across four organizational roles.

### 9.1 Role Definitions
- **Owner**: Business executive. Full access to all modules, financial overrides, payment voiding, refund authorization, user management, and system reports.
- **Admin**: Operations manager. Customer intake, order booking, mockup coordination, payment recording, and shipment dispatch.
- **Production Staff**: Factory floor worker. Operates via mobile browser. Views assigned jobs, advances stages, and reports floor blockers.
- **QC Staff**: Quality inspector. Operates via mobile/tablet. Inspects finished goods, records defect categories/photos, and routes rework.

### 9.2 RACI Matrix Across Operational Domains

> **R** = Responsible (Does the work) · **A** = Accountable (Final gatekeeper) · **C** = Consulted · **I** = Informed

| Workflow Domain / Action | Owner | Admin | Production Staff | QC Staff |
| :--- | :---: | :---: | :---: | :---: |
| **Customer CRUD & PII Management** | A | R | I | I |
| **Order Intake & Size Matrix Entry** | A | R | I | I |
| **Order Confirmation (`confirmed`)** | A | R | I | I |
| **Design Upload & Mockup Intake** | A | R | I | I |
| **Customer ACC Proof Attachment** | A | R | I | I |
| **Payment Recording (DP & Pelunasan)** | A | R | I | I |
| **Payment Verification (Bank Audit)** | R / A | C | I | I |
| **Payment Voiding & Refund Authorization** | R / A | ✗ | ✗ | ✗ |
| **DP Production Release Gate Override** | R / A | ✗ | ✗ | ✗ |
| **Production Task Assignment** | A | R | I | I |
| **Production Stage Execution (Cutting/Sewing/Finishing)** | I | I | R | C |
| **Reporting Floor Blocker** | I | C | R | I |
| **QC Inspection & Defect Photo Logging** | I | I | C | R / A |
| **Rework Execution on Floor** | I | I | R | C |
| **Shipment Packaging & Resi Entry** | A | R | I | I |
| **Credit Shipment Release Waiver** | R / A | ✗ | ✗ | ✗ |
| **User Management & Role Assignment** | R / A | ✗ | ✗ | ✗ |
| **Audit Log Inspection** | R / A | I | I | I |

### 9.3 Hard Permission Boundaries & Forbidden Actions
```
+----------------------------------------------------------------------------------------------------+
|                                    FORBIDDEN ACTION ENFORCEMENT                                    |
+----------------------------------------------------------------------------------------------------+
| 1. Production Staff & QC Staff CANNOT view customer PII (phone, email, payment amounts).           |
| 2. Production Staff CANNOT edit Order pricing, sizes, deadlines, or customer details.              |
| 3. Production Staff CANNOT inspect or approve their own work in QC.                                |
| 4. QC Staff CANNOT update production manufacturing stages directly.                                |
| 5. Admin CANNOT void payment records, authorize cash refunds, or delete orders.                    |
| 6. Admin CANNOT bypass the 50% DP rule without Owner cryptographic override.                       |
| 7. NO USER (including Owner) can execute an SQL UPDATE or DELETE on recorded financial payments.   |
+----------------------------------------------------------------------------------------------------+
```

---

## 10. Notification Matrix

SewERP implements lean, automated in-app notifications to keep staff coordinated without spam.

### 10.1 Event Triggers & Routing Matrix (MVP v1.0)

| Event Code | Trigger Condition | Severity | Primary Recipients | Channels | Message Content |
| :--- | :--- | :---: | :--- | :--- | :--- |
| **NOTIF-ORD-01** | Order confirmed | ℹ️ Info | Owner, Admin | In-App | `Order {order_number} confirmed for {customer_name}. Total: {total_amount}.` |
| **NOTIF-DES-01** | Customer approved design (ACC) | ℹ️ Info | Admin, Owner | In-App | `Design approved for {order_number}. Order ready for DP.` |
| **NOTIF-PAY-01** | DP received ($\ge 50\%$) | ℹ️ Info | Admin, Prod Lead | In-App | `DP verified for {order_number}. Production released.` |
| **NOTIF-PROD-01**| Production stage marked as BLOCKED | 🔴 Critical | Owner, Admin | In-App | `🚨 BOTTLENECK: {order_number} blocked at {stage}. Reason: {notes}.` |
| **NOTIF-QC-01**  | QC reports rework defect | ⚠️ Warning | Prod Staff | In-App | `Rework required for {order_number}: {defect_category}. Notes: {notes}.` |
| **NOTIF-QC-02**  | QC 3rd failure circuit breaker | 🔴 Critical | Owner | In-App | `🚨 QC ALERT: {order_number} failed QC 3 times. Owner decision required.` |
| **NOTIF-SHIP-01**| Ready to ship (QC passed & paid) | ℹ️ Info | Admin | In-App | `{order_number} is QC passed and fully paid. Ready for packing.` |
| **NOTIF-DEAD-01**| Deadline T-3 Days approaching | ⚠️ Warning | Admin, Prod Lead | In-App | `Deadline Alert: {order_number} due in 3 days. Stage: {current_stage}.` |
| **NOTIF-DEAD-02**| Deadline D-Day reached (Not Shipped) | 🔴 Critical | Owner, Admin | In-App | `🚨 OVERDUE: {order_number} due today but still in {current_stage}.` |

---

## 11. Audit Trail & Compliance Flow

The Audit module acts as an immutable, append-only security log guaranteeing accountability across commercial and operational activities.

### 11.1 Immutable Audit Architecture
- Audit records are stored in an append-only PostgreSQL table (`sup_audit_logs`). Database-level restrictions prevent `UPDATE` or `DELETE` operations.
- Fields: `id` (UUIDv7), `timestamp`, `actor_id`, `actor_role`, `ip_address`, `entity_name`, `entity_id`, `action_type` (`CREATE`, `UPDATE`, `STATE_TRANSITION`, `VOID`, `SECURITY_EVENT`), `old_state` (JSONB), `new_state` (JSONB), and `rationale`.

### 11.2 Audited Business Events
1. **Financial & Commercial**: Price modifications, payment creation, payment verification, payment voiding, refund authorization, order cancellation.
2. **Operational**: Order state transitions, design approvals, production assignments, blocker reports, QC pass/fail results, shipment dispatches.
3. **Security**: User logins, logouts, failed authentication attempts, role modifications.

### 11.3 Data Privacy & Masking Compliance
- Customer phone numbers, email addresses, and bank accounts are **NEVER written in plaintext into `audit_logs` JSONB**.
- PII fields are masked: `phone: "0812****8890"`, `email: "m***@domain.com"`.
- The Master Key (KEK) is strictly excluded from all logs.

---

## 12. Edge Cases & Exception Handling Playbooks

Real konveksi operations face daily anomalies. The following 10 playbooks define standardized procedures for resolving them.

### EC-01: Post-Approval Design Change
- **Scenario**: Customer approved design, but later requests changes: *"Tolong logo dada kiri diubah warnanya dari kuning ke putih."*
- **SOP (MVP)**:
  - *If Cutting has NOT started*: Admin reverts design status to `draft`, designer uploads revised mockup `v(N+1)`, customer re-approves on WhatsApp, flow continues without penalty.
  - *If Cutting / Printing has started*: Admin puts order `on_hold`. Admin manually calculates ruined fabric/print costs. Customer must agree to pay a remake surcharge. Old panels scrapped, replacement panels cut, production resumes.

### EC-02: Quantity Increase During Production
- **Scenario**: Order for 100 Polo Shirts is in sewing. Customer asks: *"Bisa tambah 20 pcs ukuran L lagi?"*
- **SOP (MVP)**:
  - Admin checks fabric availability.
  - Admin creates a separate new Order for the additional 20 pcs (or updates the draft order if pre-production). For MVP, creating an add-on order avoids destabilizing active production runs.

### EC-03: Quantity Decrease During Production
- **Scenario**: Customer orders 200 jackets, calls mid-production: *"Kurangi jadi 150 pcs saja."*
- **SOP (MVP)**:
  - If pieces are already cut: Customer remains contractually liable for the cut fabric. Admin charges for 150 completed garments plus raw material sunk cost for the 50 cut panels. Cut panels are delivered to the customer as fabric scraps.

### EC-04: Deadline Extension or Rush Acceleration
- **Scenario A (Delay)**: Customer event postponed; delivery pushed back 2 weeks. Admin updates `deadline` with reason. Finished goods staged in workshop.
- **Scenario B (Rush)**: Customer asks for earlier delivery. Admin verifies floor capacity. If feasible, Admin adds a rush surcharge to order notes and prioritizes job.

### EC-05: Customer Cancellation with Sunk Costs
- **Scenario**: Customer cancels order after paying 50% DP.
- **SOP (MVP)**:
  - Production immediately halted; order set to `cancelled`.
  - Admin compiles material and labor costs spent to date.
  - Sunk costs deducted from DP. Remaining balance (if any) refunded by Owner via formal bank transfer (`billing.refunds`). If sunk costs exceed DP, no refund is issued.

### EC-06: QC Partial Failure with Delivery Urgency
- **Scenario**: 200 shirts due today for an event tomorrow. 190 pass QC; 10 have crooked stitching.
- **SOP (MVP)**:
  - The 10 defective units are repaired on rush in `sewing` while the 190 pieces are packed.
  - In MVP, the full order is dispatched once the 10 units complete rapid rework (or customer accepts a discount waiver for the minor flaw).

### EC-07: Bank Transfer Underpayment / Overpayment
- **Scenario A (Underpayment via Admin Fee)**: Customer owes Rp 5.000.000, transfers Rp 4.993.500 (deducted Rp 6.500 transfer fee).
  - *SOP*: Admin notes variance. For minor differences (< Rp 10.000), Owner can authorize shipment clearance.
- **Scenario B (Overpayment)**: Customer transfers Rp 5.100.000 instead of Rp 5.000.000.
  - *SOP*: Admin records exact received amount. Owner authorizes refund of the Rp 100.000 excess via `billing.refunds` or records it as credit for the next order.

### EC-08: Warranty Defect Reported Post-Delivery
- **Scenario**: Customer reports 5 shirts have seam unraveling after first wash.
- **SOP (MVP)**:
  - Workmanship guarantee covers repair within 14 days. Customer returns defective units.
  - Workshop repairs garments in sewing/finishing at workshop expense and returns them to customer.

### EC-09: Uncontactable Customer (Abandoned Goods)
- **Scenario**: Order finished and ready to ship, but customer stops responding for balance payment and delivery.
- **SOP (MVP)**:
  - Day 14: Formal warning message sent via WhatsApp/email.
  - Day 30: Registered physical letter sent.
  - Day 60: Legal forfeiture. Goods liquidated or donated to recover production costs; DP forfeited.

### EC-10: Material Flaw Discovered Mid-Cutting
- **Scenario**: Cutting team discovers a fabric roll has holes or shade variations from the textile mill.
- **SOP (MVP)**:
  - Cutting staff taps "Report Blocker" (`material_defect`). Order status moves to `on_hold`.
  - Admin contacts fabric supplier for emergency replacement roll. Once replaced, blocker marked resolved, and cutting resumes.

---

## 13. Master Status Dictionary & Enums

The following standardized enumerations define the definitive statuses across SewERP for database schemas and API contracts.

### 13.1 `CustomerStatus`
```sql
CREATE TYPE crm.customer_status AS ENUM ('active', 'blacklisted');
```
| Enum Value | Meaning |
| :--- | :--- |
| `active` | Active customer eligible for orders and inquiries. |
| `blacklisted` | Restricted client blocked from placing new orders due to bad debt or fraud. |

### 13.2 `OrderStatus`
```sql
CREATE TYPE ordering.order_status AS ENUM (
    'draft', 'confirmed', 'in_production', 'qc_in_progress',
    'ready_to_ship', 'shipped', 'delivered', 'cancelled'
);
```
*(Note: Operational hold is tracked via `on_hold BOOLEAN NOT NULL DEFAULT false` or a dedicated hold flag with blocker reason, preserving the underlying order progression).*

| Enum Value | Business Meaning | Quality / Financial Gate |
| :--- | :--- | :--- |
| `draft` | Order being drafted; items, sizing, prices mutable. | Initial creation. |
| `confirmed` | Order items and deadline locked; awaiting DP and design ACC. | Items validated, deadline set. |
| `in_production` | Actively undergoing manufacturing on workshop floor. | $\ge 50\%$ DP verified AND 100% item designs approved. |
| `qc_in_progress` | Completed manufacturing; undergoing QC inspection. | All production jobs marked completed. |
| `ready_to_ship` | Quality passed and balance cleared. Ready for packing. | 100% items QC passed AND fully paid. |
| `shipped` | Handed over to courier or driver (in transit). | Tracking resi or driver assigned. |
| `delivered` | Recipient acknowledged receipt. Terminal state. | Delivery confirmed. |
| `cancelled` | Terminated prior to fulfillment. Terminal state. | Cancelled with recorded reason. |

### 13.3 `ItemDesignStatus`
```sql
CREATE TYPE ordering.design_status AS ENUM (
    'draft', 'revision_requested', 'approved', 'rejected'
);
```
| Enum Value | Meaning |
| :--- | :--- |
| `draft` | Mockup uploaded, awaiting customer review. |
| `revision_requested` | Customer requested revisions; designer preparing new version. |
| `approved` | Customer formally approved (ACC) with proof attachment. Unlocks production gate. |
| `rejected` | Artwork concept rejected by customer. |

### 13.4 `OrderPaymentStatus` (Order Summary)
```sql
CREATE TYPE ordering.order_payment_summary AS ENUM (
    'unpaid', 'partial', 'paid', 'refunded'
);
```
| Enum Value | Mathematical Condition | Gate Impact |
| :--- | :--- | :--- |
| `unpaid` | $\text{Net Paid} = 0$ | Production & shipment locked. |
| `partial` | $0 < \text{Net Paid} < \text{Total Amount}$ | Production unlocked if $\ge \text{DP Target}$; shipment locked. |
| `paid` | $\text{Net Paid} \ge \text{Total Amount}$ | Production & shipment unlocked. |
| `refunded` | $\text{Net Paid} = 0 \land \text{Refunds} > 0$ | Order cancelled & refunded. |

### 13.5 `PaymentRecordStatus` (Transaction Level)
```sql
CREATE TYPE billing.payment_record_status AS ENUM ('recorded', 'verified', 'voided');
```
| Enum Value | Meaning |
| :--- | :--- |
| `recorded` | Payment entered by Admin; pending bank verification. |
| `verified` | Payment verified against bank statement mutation. |
| `voided` | Typo entry voided by Owner with mandatory justification. Compensating debit applied. |

### 13.6 `ProductionStatus` (SPK Job Level)
```sql
CREATE TYPE production.production_status AS ENUM (
    'queued', 'in_progress', 'blocked', 'completed', 'cancelled'
);
```
| Enum Value | Meaning |
| :--- | :--- |
| `queued` | Job generated upon order production release; awaiting floor start. |
| `in_progress` | Floor staff actively executing current stage. |
| `blocked` | Halted due to fabric defect, machine breakdown, or blocker. |
| `completed` | All units finished through finishing; ready for QC. |
| `cancelled` | Job aborted due to order cancellation. |

### 13.7 `ProductionStageCode`
```sql
CREATE TYPE production.stage_name AS ENUM (
    'cutting', 'embellishment', 'sewing', 'finishing'
);
```

### 13.8 `QCCheckStatus`
```sql
CREATE TYPE qc.qc_status AS ENUM ('in_inspection', 'passed', 'rework', 'scrap');
```
| Enum Value | Meaning |
| :--- | :--- |
| `in_inspection` | Garments currently being inspected at QC table. |
| `passed` | 100% units pass inspection. Ready for shipment release. |
| `rework` | Defects found. Routed back to sewing/finishing with photo & notes. |
| `scrap` | Severe unrecoverable damage. Escalated to Owner. |

### 13.9 `ShipmentStatus`
```sql
CREATE TYPE fulfillment.shipment_status AS ENUM (
    'packed', 'shipped', 'delivered', 'cancelled'
);
```
| Enum Value | Meaning |
| :--- | :--- |
| `packed` | Garments boxed and labeled; awaiting courier handover. |
| `shipped` | Handed over to courier or driver (in transit). |
| `delivered` | Goods received by customer. |
| `cancelled` | Shipment cancelled prior to dispatch. |

### 13.10 `DeliveryMethod`
```sql
CREATE TYPE fulfillment.delivery_method AS ENUM (
    'third_party_courier', 'workshop_driver', 'self_pickup'
);
```

---

## 14. Master State Transition Tables

These tables define the strict mathematical logic for application business rule validation.

### 14.1 Order State Transition Table

| Current State | Event / Trigger | Actor | Guard Conditions | Next State | Side Effects |
| :--- | :--- | :--- | :--- | :--- | :--- |
| `draft` | Confirm Order | Admin, Owner | Items $\ge 1$, Size sums match, Deadline future | `confirmed` | Generate `order_number`, lock items. |
| `draft` | Cancel Order | Admin, Owner | None | `cancelled` | Soft-delete draft, record audit log. |
| `confirmed` | Release to Production | System, Owner | Verified $\text{Paid} \ge \text{DP Target}$ AND 100% Designs `approved` (or Owner override) | `in_production` | Generate SPK production jobs, alert Prod Lead. |
| `confirmed` | Cancel Order | Admin, Owner | No production started | `cancelled` | Mark cancelled, refund DP if applicable. |
| `in_production` | Report Blocker | Prod Staff | Blocker category + note | `in_production` (`on_hold=true`) | Freeze timers, alert Owner/Admin. |
| `in_production` | Resolve Blocker | Admin, Owner | Blocker resolved | `in_production` (`on_hold=false`) | Resume timers, alert floor staff. |
| `in_production` | All Items Finished | Prod Staff | 100% items finish finishing stage | `qc_in_progress` | Create QC queue entries, alert QC staff. |
| `in_production` | Cancel Order | Owner | Sunk cost assessed | `cancelled` | Cancel SPKs, process refund settlement. |
| `qc_in_progress` | QC Pass & Fully Paid | System, Admin | All items `passed` AND $\text{Paid} \ge \text{Total}$ (or Owner waiver) | `ready_to_ship` | Unlock shipment creation, alert Admin. |
| `qc_in_progress` | QC Rework Triggered | QC Staff | QC marks item `rework` | `in_production` | Route item back to sewing/finishing. |
| `ready_to_ship` | Dispatch Shipment | Admin | Shipment created, resi number attached | `shipped` | Notify customer with tracking link. |
| `shipped` | Confirm Delivery | Admin, System | Delivery confirmed or handover signed | `delivered` | Mark order complete, update customer stats. |

### 14.2 Design Approval Transition Table

| Current State | Event / Trigger | Actor | Guard Conditions | Next State | Side Effects |
| :--- | :--- | :--- | :--- | :--- | :--- |
| `draft` | Customer Requests Revision | Admin | Feedback notes entered | `revision_requested` | Increment version, alert designer. |
| `revision_requested`| Upload Revised Mockup | Designer, Admin | File uploaded | `draft` | Update file path, generate preview. |
| `draft` | Customer Confirms ACC | Admin | Customer proof attachment uploaded | `approved` | Lock design, evaluate Order production gate. |
| `draft` | Customer Rejects Design | Admin | Rejection reason logged | `rejected` | Alert Owner, halt order progress. |

### 14.3 Payment State Transition Table (Order Summary)

| Current State | Event / Trigger | Actor | Guard Conditions | Next State | Side Effects |
| :--- | :--- | :--- | :--- | :--- | :--- |
| `unpaid` | Record Payment < Total | Admin | Verified Payment > 0 | `partial` | Issue receipt, check DP production gate. |
| `unpaid` | Full Payment Upfront | Admin | Verified Payment $\ge$ Total Amount | `paid` | Unlock production & shipment gates. |
| `partial` | Record Remaining Balance| Admin | Cumulative $\text{Paid} \ge \text{Total}$ | `paid` | Unlock shipment release gate. |
| Any State | Full Order Cancellation | Owner | Order cancelled AND Net Paid == 0 | `refunded` | Issue cancellation statement. |

### 14.4 Production SPK Stage Transition Table

| Current Stage | Event / Trigger | Actor | Guard Conditions | Next Stage | Side Effects |
| :--- | :--- | :--- | :--- | :--- | :--- |
| `cutting` | Advance Stage | Prod Staff | Cutting completed | `embellishment` or `sewing` | Hand over panels to next station. |
| `embellishment`| Advance Stage | Prod Staff | Printing/embroidery done | `sewing` | Deliver embellished panels to sewing. |
| `sewing` | Advance Stage | Prod Staff | Garment assembly completed | `finishing` | Deliver garments to finishing station. |
| `finishing` | Complete SPK | Prod Staff | Trimming, pressing, tagging done | Delivered to QC | Set SPK `completed`, move to QC queue. |

### 14.5 QC Inspection Transition Table

| Current State | Event / Trigger | Actor | Guard Conditions | Next State | Side Effects |
| :--- | :--- | :--- | :--- | :--- | :--- |
| `in_inspection` | 100% Pass Recorded | QC Staff | Zero unrepairable defects | `passed` | Unlock item for packing, evaluate shipment gate. |
| `in_inspection` | Defect Logged (Rework) | QC Staff | Target stage selected + photo | `rework` | Route task to floor staff mobile queue. |
| `rework` | Floor Completes Repair | Prod Staff | Repaired units delivered | `in_inspection` | Re-inspect repaired garments. |
| `in_inspection` | 3rd Failure Escalation | System | Failed QC 3 times | `scrap` | Escalate to Owner for scrap/waiver decision. |

---

## 15. Roadmap Phasing & Alignment Matrix

To ensure absolute clarity during implementation, the following matrix demarcates what is built in **MVP (v1.0)** versus what is deferred to **v1.1** and **v2.0**.

| Capability / Feature | MVP (v1.0) Scope | Phase 2 (v1.1) Scope | Phase 3 (v2.0) Scope |
| :--- | :--- | :--- | :--- |
| **Order Intake** | Direct Booking & Sizing Matrix Breakdown | Formal Quotation & Margin Calculator Engine | Public Self-Service Customer Order Portal |
| **Order State Machine** | 8 Lean States (`draft` $\rightarrow$ `delivered`) | Partial Delivery (`partially_shipped`) & Reopen | Multi-Branch Distributed Order Routing |
| **Customer Management**| `active` and `blacklisted` + PII Encryption | `lead` / `inactive` Crons & Customer Merge | AI Customer Churn & Re-order Forecasting |
| **Design Workflow** | 4 States + WhatsApp ACC Screenshot Proof | Design Revision Amendment Surcharge Engine | 3D Interactive Web Mockup Generator |
| **Payment & Billing** | 4 Order States, Immutable Records & Voids | Multi-Method Split Payments & Customer Credits| Payment Gateway Integration (Xendit/Midtrans)|
| **Production Floor** | Batch-Level Tracking (3-4 Core Stages) | Piece-Level Quantity Tracking & Piece-Rate HRIS | Barcode/QR Station Scanners & Subcontract CMT |
| **Quality Control** | Pass / Rework / Scrap + Photo Logging | Partial Batch Splitting (e.g. 95 pass / 5 rework)| Automated Computer Vision Fabric Defect Detection |
| **Shipment & Logistics**| 1 Shipment / Order (Manual Resi & Delivery Note)| Multiple Partial Shipments per Order | Automated 3PL Courier API Tracking Webhooks |
| **Notifications** | In-App Alerts for Critical Gates & Blockers | WhatsApp API Automated Notifications | Automated SMS / Interactive Voice Response |

---

> **End of Business Flow & Status Flow Specification — SewERP v2.0 (MVP Aligned)**
