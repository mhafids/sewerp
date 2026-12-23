# SewERP — Challenge Requirement Review

> **Version**: 1.0 · **Date**: 2026-11-08 · **Status**: Review
> **Reviewer Perspective**: Senior Product Owner, ERP Consultant, Business Analyst, Operations Manager, Software Architect
> **Reviewed Document**: [mvp.md](file:///home/hikuga/Documents/project-nganggur/SewERP/docs/requirements/mvp.md)

---

## Table of Contents

1. [Missing Requirements](#1-missing-requirements)
2. [Missing Database Entities](#2-missing-database-entities)
3. [Missing Statuses](#3-missing-statuses)
4. [Missing Screens](#4-missing-screens)
5. [Edge Cases](#5-edge-cases)
6. [Operational Risks](#6-operational-risks)
7. [Data Risks](#7-data-risks)
8. [Scalability Risks](#8-scalability-risks)
9. [Must Fix Before ERD](#9-must-fix-before-erd)
10. [Must Fix Before API Design](#10-must-fix-before-api-design)
11. [Nice To Have](#11-nice-to-have)

---

## 1. Missing Requirements

### 1.1 Customer Management

| # | Missing Requirement | Impact | Severity |
|---|---------------------|--------|----------|
| MR-CUST-01 | **Customer duplicate detection** — No mechanism to detect duplicate customers by phone/name. With encrypted PII fields, you cannot even query by phone to check duplicates before insertion. Admin will inevitably create "CV Maju Jaya" and "CV. Maju Jaya" and "Maju Jaya CV" as three separate records. | Polluted data, fragmented order history | 🔴 Critical |
| MR-CUST-02 | **Customer merge strategy** — When duplicates are discovered, there is no defined process to merge two customer records and reassign their orders, payments, and shipments to the surviving record. | Permanent data fragmentation | 🔴 Critical |
| MR-CUST-03 | **Customer blacklist/block** — No status field on customer. What happens when a customer has a history of non-payment, fraud, or abusive returns? Admins need a way to flag problematic customers and optionally block new order creation. | Financial loss, no institutional memory | 🟡 Medium |
| MR-CUST-04 | **Customer communication history** — The spec records orders and payments but not communications (calls, WhatsApp, negotiations). When the admin who handled a customer leaves, all context is lost. | Knowledge loss on staff turnover | 🟡 Medium |
| MR-CUST-05 | **Customer credit terms** — No field for payment terms (NET 30, COD, etc.). Real B2B konveksi customers (brand owners, resellers) negotiate credit. Current spec assumes every customer pays the same way. | Cannot model real B2B relationships | 🟡 Medium |
| MR-CUST-06 | **Customer contact person** — B2B customers often have multiple contacts (purchasing, designer, finance). Current schema stores one phone/email. | Missed communications | 🟡 Medium |
| MR-CUST-07 | **Search by phone** — FR-CUST-04 says "search by name" only. Customers often call and admins identify them by phone number. Encrypted phone field makes this impossible without a blind index or hash. | Usability failure for core workflow | 🔴 Critical |

### 1.2 Order Management

| # | Missing Requirement | Impact | Severity |
|---|---------------------|--------|----------|
| MR-ORD-01 | **Order revision after confirmation** — FR-ORD-06 says "Edit order (before production starts)". But what about quantity changes, size changes, or price renegotiation AFTER production has started? This happens routinely in konveksi. The spec has no amendment/revision trail. | Real-world order changes become impossible or untracked | 🔴 Critical |
| MR-ORD-02 | **Order cancellation with financial impact** — FR-ORD-07 says cancel with reason + soft delete. But what happens to the DP already paid? Is it refunded? Forfeited? Partially returned? There is no cancellation policy engine and no refund workflow. | Financial disputes, no audit trail for refunds | 🔴 Critical |
| MR-ORD-03 | **Partial completion** — What if 95 out of 100 items pass QC, but 5 are defective beyond repair? Current model has no concept of partial delivery. The order is stuck: not all items passed QC, so it can never reach `ready_to_ship`. | Orders permanently stuck in limbo | 🔴 Critical |
| MR-ORD-04 | **Repeat/reorder** — Konveksi businesses survive on repeat customers. There is no "clone order" or "reorder from history" functionality. Admin must manually re-enter all items, sizes, prices every time. | Wasted time, data entry errors | 🟡 Medium |
| MR-ORD-05 | **Order numbering** — The spec uses UUIDv7 for IDs but defines no human-readable order number (e.g., `ORD-2026-0001`). UUIDs are unusable for verbal communication: "Pesanan yang mana?" "Yang UUID 019…" is not realistic. | Staff cannot reference orders verbally | 🔴 Critical |
| MR-ORD-06 | **Deadline change tracking** — Deadline can be edited (FR-ORD-06) but there's no history of deadline changes. When the owner asks "why was this late?", there's no record showing the deadline was pushed three times. | No accountability for delays | 🟡 Medium |
| MR-ORD-07 | **Order priority/urgency** — No priority field. When 50 orders are active simultaneously, production staff has no way to know which order is most urgent. "ASAP" and "normal" orders look identical. | Missed deadlines for high-priority orders | 🟡 Medium |
| MR-ORD-08 | **Price change after order creation** — No mechanism for discount, price adjustment, or additional charges (rush fee, re-print fee). `unit_price` is set once and assumed permanent. | Cannot model real-world price negotiations | 🟡 Medium |
| MR-ORD-09 | **Order total recalculation on item edit** — The spec says `orders.total_amount` is denormalized. What happens if an order item is edited after a partial payment? The paid amount could now exceed the new total. No guard against this. | `paid_amount > total_amount` data corruption | 🔴 Critical |
| MR-ORD-10 | **Reopening cancelled/delivered orders** — No transition out of terminal states. What if an order is cancelled by mistake? What if a delivered order needs rework? The state machine is a one-way trap. | Irreversible mistakes | 🟡 Medium |

### 1.3 Design Approval

| # | Missing Requirement | Impact | Severity |
|---|---------------------|--------|----------|
| MR-DES-01 | **Design is per order, not per order item** — The ERD links `design_approvals` to `orders`. But a single order can have multiple items (Kaos Polo, Kemeja, Jaket). Each item has its own design. A single design file per order is insufficient. | Cannot track individual item designs | 🔴 Critical |
| MR-DES-02 | **Design revision after production start** — The spec blocks production until design is approved (FR-DES-04). But what if the customer requests a design change DURING production? This happens: "Ubah warna logo dari merah ke biru." No post-approval revision workflow exists. | Production continues with wrong design, or halts with no formal process | 🟡 Medium |
| MR-DES-03 | **Design approval by customer** — The spec only tracks internal approval (Owner/Admin). But the real approval that matters is from the CUSTOMER. There is no customer approval workflow, no approval confirmation capture (screenshot of WhatsApp "ACC"), no external sign-off. | Disputes: "Saya tidak pernah setuju desain ini" | 🔴 Critical |
| MR-DES-04 | **Design file size limits and format validation** — No spec on max file size, allowed MIME types, or virus scanning. Admin could upload a 500MB PSD file or a malicious executable renamed to .jpg. | Storage abuse, security vulnerability | 🟡 Medium |
| MR-DES-05 | **Design file storage cleanup** — Rejected/superseded design files accumulate forever. No retention policy or archival strategy. | Unbounded storage growth | 🟢 Low |
| MR-DES-06 | **Verbal/informal approval handling** — The spec doesn't address the reality that most approvals in Indonesian konveksi happen via WhatsApp voice note or phone call. There is no way to record "customer approved verbally on [date]" with evidence attachment. | No proof of approval for dispute resolution | 🟡 Medium |

### 1.4 Production Management

| # | Missing Requirement | Impact | Severity |
|---|---------------------|--------|----------|
| MR-PROD-01 | **Parallel production stages** — The spec assumes a strict linear flow: cutting → sewing → finishing. In reality, cutting for an order might be fully done while sewing is 50% done. Multiple staff may work on different sizes of the same item simultaneously. The model tracks one `stage` per production record. | Cannot represent real production state | 🔴 Critical |
| MR-PROD-02 | **Production quantity tracking** — The production record has no quantity tracking. If an order item is 100 pieces, how many are cut? How many are sewn? The current model only says "this item is at sewing stage" — not "60/100 are sewn." | No real production progress visibility | 🔴 Critical |
| MR-PROD-03 | **Outsourced production** — Indonesian konveksi businesses regularly outsource overflow work to CMT (Cut-Make-Trim) workshops. The spec has no concept of external vendors, subcontracting, or production location. | Cannot track outsourced work | 🟡 Medium |
| MR-PROD-04 | **Multiple staff assignment** — FR-PROD-02 assigns ONE staff per production record. In practice, cutting is done by one person, sewing by another, finishing by a third. Sometimes a team of 5 sewers works on a single order item. | Cannot model real staff allocation | 🔴 Critical |
| MR-PROD-05 | **Production reassignment** — What if the assigned staff calls in sick? No formal reassignment process. The current permission model (`own` assignments only) means nobody else can update the stage. | Production stalls when staff is absent | 🟡 Medium |
| MR-PROD-06 | **Material/fabric dependency** — Production can't start without fabric. The spec has no material tracking (deferred to v1.1). But there's also no concept of a production BLOCKER for missing materials. Staff starts production, discovers fabric hasn't arrived. | Production starts and immediately stalls | 🟡 Medium |
| MR-PROD-07 | **Rework scope** — QC fail sends item back to `finishing` stage. But what if the defect is in the cutting (wrong size) or sewing (structural issue)? Rework should be able to target any stage, not just finishing. | Cannot address fundamental production defects | 🔴 Critical |
| MR-PROD-08 | **Production estimated vs actual time** — No field for estimated production duration. Owner cannot predict when an order will be ready. No basis for deadline feasibility check. | Cannot estimate delivery dates | 🟡 Medium |
| MR-PROD-09 | **Stage skipping** — The status flow doesn't address: what if an item doesn't need cutting (pre-cut fabric)? Can stages be skipped? The linear model assumes all three stages always apply. | Rigid workflow doesn't match all product types | 🟡 Medium |

### 1.5 Quality Control

| # | Missing Requirement | Impact | Severity |
|---|---------------------|--------|----------|
| MR-QC-01 | **Partial QC pass/fail** — QC is per production record, which is per order item. If an order item is 100 pieces, QC is binary: all pass or all fail. There's no way to say "95 pass, 5 fail." | Cannot model partial quality issues | 🔴 Critical |
| MR-QC-02 | **QC defect categories** — QC notes are free-text. No structured defect categorization (jahitan lepas, warna beda, ukuran salah, noda). Cannot generate defect pattern reports. | No root cause analysis capability | 🟡 Medium |
| MR-QC-03 | **Customer acceptance of imperfect products** — What if the customer says "kirim saja yang cacat, saya terima dengan diskon"? No mechanism for conditional acceptance or quality waiver. The flow demands all items pass QC before shipment. | Order stuck when customer would accept imperfection | 🟡 Medium |
| MR-QC-04 | **Maximum rework attempts** — QC fail → rework → QC fail → rework loops forever. No circuit breaker. An item could rework 20 times with no escalation. | Infinite rework loop, wasted resources | 🟡 Medium |
| MR-QC-05 | **QC photos for pass** — SCR-QC-FORM allows defect photos on fail. But successful QC should also capture photos as proof of quality for customer disputes later. | No evidence of quality at time of QC | 🟢 Low |

### 1.6 Payment Management

| # | Missing Requirement | Impact | Severity |
|---|---------------------|--------|----------|
| MR-PAY-01 | **Refund workflow** — FR-PAY-04 says "cannot exceed remaining." But there's no negative payment (refund). If an order is cancelled after DP, or if the order total decreases after price renegotiation, there's no way to model money flowing back to the customer. | Cannot handle cancellations financially | 🔴 Critical |
| MR-PAY-02 | **Overpayment handling** — Validation blocks overpayment. But bank transfers can arrive with incorrect amounts. If the customer sends Rp 1.050.000 instead of Rp 1.000.000, what happens? There's no overpayment reconciliation. | Rigid system rejects valid real-world scenarios | 🟡 Medium |
| MR-PAY-03 | **Payment reversal/void** — What if a payment is recorded incorrectly? Admin records Rp 10.000.000 instead of Rp 1.000.000. Payments are immutable (per pain point P3). But there's no void/reversal mechanism to correct mistakes without violating immutability. | Permanent incorrect payment records | 🔴 Critical |
| MR-PAY-04 | **Payment proof/receipt** — No attachment field for transfer screenshots, receipts, or bank statements. Payment disputes become he-said-she-said. | No evidence for payment disputes | 🟡 Medium |
| MR-PAY-05 | **Payment date vs recording date** — Only `created_at` is tracked. But the customer may have transferred yesterday, and admin records it today. No separate `payment_date` field for the actual transaction date. | Inaccurate financial reports | 🟡 Medium |
| MR-PAY-06 | **Multiple payment methods per transaction** — What if customer pays Rp 500.000 cash + Rp 500.000 transfer? The schema only allows one `payment_method` per record. | Cannot model split payments | 🟢 Low |
| MR-PAY-07 | **Outstanding debt tracking** — The spec tracks payment status per order. But there's no cross-order view of customer debt. "Customer X owes us Rp 50 juta across 5 orders" is a critical business question with no answer. | Cannot assess customer creditworthiness | 🟡 Medium |
| MR-PAY-08 | **DP minimum percentage** — The spec says DP is required before production. But there's no minimum DP amount or percentage. A customer could pay Rp 1 as "DP" and trigger production for a Rp 50.000.000 order. | Financial risk — production funded by workshop | 🔴 Critical |

### 1.7 Shipment Management

| # | Missing Requirement | Impact | Severity |
|---|---------------------|--------|----------|
| MR-SHIP-01 | **Multiple shipments per order** — ERD shows `orders ||--|| shipments` (one-to-one). But what if an order has 500 items across 3 product types and must be shipped in multiple packages? Or if some items ship earlier than others? | Cannot handle real logistics | 🔴 Critical |
| MR-SHIP-02 | **Partial shipment** — Related to above: if 80% of items are QC passed and customer wants them shipped while the remaining 20% go through rework, the system requires ALL items to pass QC before ANY shipment. | Delayed delivery for completed items | 🔴 Critical |
| MR-SHIP-03 | **Self-pickup / direct delivery** — Not all orders ship via courier. Customers may pick up at workshop or workshop delivers directly. The spec forces courier + tracking number. | Cannot model common delivery methods | 🟡 Medium |
| MR-SHIP-04 | **Shipping cost tracking** — No field for shipping cost. This is a real cost that affects profitability. Who pays? Customer or workshop? No record. | Cannot calculate true order cost | 🟡 Medium |
| MR-SHIP-05 | **Lost/damaged shipment** — Shipment status only goes packed → shipped → delivered. No status for lost, damaged, or returned. | Cannot track shipment failures | 🟡 Medium |
| MR-SHIP-06 | **Resend/replacement shipment** — If a shipment is lost or items are damaged in transit, there's no workflow to create a replacement shipment. The one-to-one relationship prevents this. | Cannot handle delivery failures | 🟡 Medium |
| MR-SHIP-07 | **Delivery address per shipment** — Shipment has no delivery address. It presumably uses the customer address, but a customer may want different orders shipped to different locations. | Cannot ship to alternate addresses | 🟡 Medium |

### 1.8 Reporting

| # | Missing Requirement | Impact | Severity |
|---|---------------------|--------|----------|
| MR-RPT-01 | **Profit/margin report** — Revenue report tracks income but not costs (materials, labor, outsourcing). Owner cannot answer "apakah pesanan ini untung atau rugi?" | Cannot assess business profitability | 🟡 Medium |
| MR-RPT-02 | **Staff productivity report** — No report on items produced per staff member, time per stage, or defect rate per staff. Owner cannot identify underperformers or star performers. | Cannot manage staff performance | 🟡 Medium |
| MR-RPT-03 | **Deadline compliance report** — No report showing on-time vs late delivery rate. This is a critical operational metric. | Cannot measure operational effectiveness | 🟡 Medium |
| MR-RPT-04 | **Customer concentration report** — No report showing revenue distribution across customers. If one customer accounts for 80% of revenue, that's a critical business risk. | Hidden business risk | 🟢 Low |
| MR-RPT-05 | **Aging receivables report** — No report showing outstanding payments by age (30/60/90 days overdue). Standard financial report for any business. | Cannot manage cash flow | 🟡 Medium |
| MR-RPT-06 | **Weekly owner summary** — The spec defines dashboards but no automated weekly digest. Owner must log in to check. No push-based reporting. | Owner must actively check system | 🟢 Low |

### 1.9 Permissions & Security

| # | Missing Requirement | Impact | Severity |
|---|---------------------|--------|----------|
| MR-PERM-01 | **Admin can approve designs** — The permission matrix allows Admin to approve/reject designs. But in real operations, only the Owner (or the customer) should have final approval authority. Admin approving designs bypasses quality control by the business owner. | Quality decisions made without owner oversight | 🟡 Medium |
| MR-PERM-02 | **Admin can delete orders** — Admin has soft-delete permission on orders. But can Admin delete a completed/delivered order? The spec doesn't restrict deletion by order status. | Completed order history can be erased | 🔴 Critical |
| MR-PERM-03 | **No payment edit/delete restriction** — Admin can CRUD payments. This means Admin could delete or modify a payment record. For financial integrity, payments should be append-only with void/correction workflow. | Financial records can be tampered | 🔴 Critical |
| MR-PERM-04 | **No supervisor/team lead role** — In a workshop with 20+ production staff, there's no team lead who can oversee production without full admin access. The role gap between "Production Staff" (can only update own items) and "Admin" (can do everything) is too large. | No middle-management access tier | 🟡 Medium |
| MR-PERM-05 | **No API rate limiting** — No mention of rate limiting on any endpoint. A misbehaving client or slow brute-force attack is unmitigated. | DoS and brute-force vulnerability | 🟡 Medium |
| MR-PERM-06 | **No session concurrency limit** — A user can have unlimited active sessions. No "force logout all sessions" capability for compromised accounts. | Compromised accounts remain active | 🟡 Medium |
| MR-PERM-07 | **Password reset** — FR-AUTH-07 has "change own password" but no "forgot password" or admin-initiated password reset. If a user forgets their password, the only option is… nothing. | Locked out users cannot recover | 🔴 Critical |
| MR-PERM-08 | **First-time password change enforcement** — US-AUTH-04 creates users with a temporary password. But there's no requirement to force a password change on first login. Staff will use the temporary password forever. | Weak credentials persist | 🟡 Medium |

### 1.10 Audit Logs

| # | Missing Requirement | Impact | Severity |
|---|---------------------|--------|----------|
| MR-AUD-01 | **Login/logout auditing** — FR-AUD-01 logs CUD operations but not authentication events. Failed login attempts, successful logins from unusual IPs, and session terminations are not tracked. | Cannot detect unauthorized access | 🟡 Medium |
| MR-AUD-02 | **Payment audit sensitivity** — Payments should have enhanced auditing: not just old/new values, but explicit approval chain. Who recorded? Who verified? (Though verification doesn't exist yet, see MR-PAY-03). | Financial changes lack scrutiny | 🟡 Medium |
| MR-AUD-03 | **Audit log for design file access** — Who downloaded/viewed customer design files? These are IP-sensitive. No access logging. | IP theft risk untracked | 🟢 Low |
| MR-AUD-04 | **Audit log export** — Audit logs are viewable but cannot be exported (no mention in report requirements). For legal/compliance needs, audit data must be exportable. | Compliance gap | 🟢 Low |

### 1.11 Mobile Usage

| # | Missing Requirement | Impact | Severity |
|---|---------------------|--------|----------|
| MR-MOB-01 | **Offline capability** — Production staff in a workshop may have poor connectivity. The spec assumes always-online. No offline queue, no optimistic updates, no retry mechanism. | Production updates lost on poor connection | 🟡 Medium |
| MR-MOB-02 | **Quick-action production update** — Production staff must navigate: Login → Dashboard → My Production → Item → Advance Stage. Minimum 4 taps to update one item. With 20 items, that's 80 taps. No batch update, no swipe-to-advance. | Poor UX for most common mobile action | 🟡 Medium |
| MR-MOB-03 | **Camera integration for QC** — QC form allows "defect photos" upload. But is this a file picker or camera capture? Mobile QC staff should tap once to open camera, take photo, and attach. The spec doesn't distinguish. | Slow QC workflow if file-picker based | 🟢 Low |

---

## 2. Missing Database Entities

| # | Entity | Purpose | Relationships |
|---|--------|---------|---------------|
| ME-01 | **`order_amendments`** | Track changes to orders after confirmation (quantity, price, deadline changes). Each amendment records what changed, who requested it, who approved it, and the old/new values. | `order_amendments.order_id → orders.id` |
| ME-02 | **`refunds`** | Track money returned to customers. Links to original payment and order. Includes reason, amount, method, approval status. | `refunds.order_id → orders.id`, `refunds.payment_id → payments.id` |
| ME-03 | **`production_stage_logs`** | Track every stage transition with timestamp, who performed it, and duration. Current schema overwrites `stage` column — no history. The `productions` table only has `started_at` and `completed_at`, losing all intermediate timestamps. | `production_stage_logs.production_id → productions.id` |
| ME-04 | **`qc_defect_items`** | Track individual defect items within a QC check. E.g., "5 out of 100 failed, defect type: jahitan lepas, loose stitching." Enables partial pass/fail. | `qc_defect_items.qc_check_id → qc_checks.id` |
| ME-05 | **`customer_contacts`** | Multiple contacts per customer (B2B). Each with name, role, phone, email. | `customer_contacts.customer_id → customers.id` |
| ME-06 | **`shipment_items`** | Junction table linking shipments to specific order items/productions. Enables partial shipment and multiple shipments per order. | `shipment_items.shipment_id → shipments.id`, `shipment_items.order_item_id → order_items.id` |
| ME-07 | **`payment_attachments`** | Store transfer screenshots, receipts, bank statements as proof of payment. | `payment_attachments.payment_id → payments.id` |
| ME-08 | **`order_number` (Base-36)** | Compact time-seeded order identifier (`base36({YYYYMMDD}{2digit seq}{5_DIGIT_RANDOM})`, e.g., `1ZTI8TUUYR`, 10 chars, no prefix). Replaced sequence table with stateless app generation. | Column on `orders.order_number` (Unique) |
| ME-09 | **`production_assignments`** | Junction table for many-to-many staff-to-production assignment. Replaces single `assigned_to` FK. Includes assignment period and stage responsibility. | `production_assignments.production_id → productions.id`, `production_assignments.user_id → users.id` |
| ME-10 | **`design_approval_items`** | Link designs to specific order items instead of just orders. One design per item, not per order. | `design_approval_items.design_approval_id → design_approvals.id`, `design_approval_items.order_item_id → order_items.id` |

---

## 3. Missing Statuses

### 3.1 Order Status

| # | Missing Status | When It Occurs | Why It's Needed |
|---|---------------|----------------|-----------------|
| MS-ORD-01 | **`awaiting_design`** | Order confirmed but no design uploaded yet | Distinguish "confirmed, waiting for customer's design" from "confirmed, design uploaded, waiting for approval" |
| MS-ORD-02 | **`awaiting_payment`** | Design approved but DP not yet received | Currently goes from `confirmed` directly to `in_production` with no intermediate state for the DP wait |
| MS-ORD-03 | **`partially_shipped`** | Some items shipped, others still in production/QC | Currently impossible: order is either `shipping` or not |
| MS-ORD-04 | **`on_hold`** | Order paused (customer request, material shortage, dispute) | No mechanism to freeze an order without cancelling it |
| MS-ORD-05 | **`completed`** | All shipments delivered AND all payments received. Distinct from `delivered` which only means physical goods received. | Need to close the loop on financial completion |

### 3.2 Production Status

| # | Missing Status | When It Occurs | Why It's Needed |
|---|---------------|----------------|-----------------|
| MS-PROD-01 | **`blocked`** | Production cannot proceed (missing material, machine breakdown, staff sick) | Currently only `issue_notes` text field. No formal blocked state that appears on dashboards and reports. |
| MS-PROD-02 | **`cancelled`** | Order is cancelled while item is in production | Production record has no terminal state for cancellation. What happens to in-progress production when the order is cancelled? |
| MS-PROD-03 | **`partially_complete`** | 60 out of 100 pieces are cut, staff logs progress | Current model is all-or-nothing per stage. Cannot track partial stage completion. |

### 3.3 Payment Status

| # | Missing Status | When It Occurs | Why It's Needed |
|---|---------------|----------------|-----------------|
| MS-PAY-01 | **`overpaid`** | sum(payments) > order_total | Current validation prevents this, but real-world bank transfers can exceed exact amounts. Need a status to flag and reconcile. |
| MS-PAY-02 | **`refunded`** | Payments returned after cancellation or adjustment | No status for orders where money has flowed back to customer. |
| MS-PAY-03 | **`voided`** | Individual payment record marked as void (incorrect entry) | Need to void incorrect payments without deleting them (maintain immutability). |

### 3.4 Shipment Status

| # | Missing Status | When It Occurs | Why It's Needed |
|---|---------------|----------------|-----------------|
| MS-SHIP-01 | **`lost`** | Courier cannot locate or deliver package | Real courier issue. Package disappears. Need to track and trigger replacement workflow. |
| MS-SHIP-02 | **`returned`** | Customer rejects delivery or package returned to sender | Return-to-sender is common. Package arrives damaged, customer refuses. |
| MS-SHIP-03 | **`pickup`** | Customer picks up items directly (no courier) | Not all deliveries use a courier. Self-pickup is extremely common for local konveksi customers. |
| MS-SHIP-04 | **`cancelled`** | Shipment is cancelled before courier pickup | Package was prepared but shipment is called off (customer changes delivery date, wrong items packed). |

### 3.5 Design Approval Status

| # | Missing Status | When It Occurs | Why It's Needed |
|---|---------------|----------------|-----------------|
| MS-DES-01 | **`approved_with_changes`** | Customer approves with minor modifications ("ACC tapi ganti warna biru ke navy") | Common in practice. Not a full rejection, not a clean approval. |
| MS-DES-02 | **`customer_approved`** | Customer (externally) confirms the design | Separate from internal approval. Both must happen. |
| MS-DES-03 | **`revision_requested`** | Different from `rejected`. Rejection is final for that version. Revision request is softer: "bagus, tapi ubah sedikit." | Semantic difference matters for communication and tracking. |

---

## 4. Missing Screens

| # | Screen ID | Screen Name | Purpose | Access |
|---|----------|------------|---------|--------|
| MS-SCR-01 | SCR-ORD-AMEND | Order Amendment Form | Record and approve changes to confirmed/in-production orders | Owner, Admin |
| MS-SCR-02 | SCR-PAY-VOID | Payment Void Form | Void an incorrect payment record with reason | Owner |
| MS-SCR-03 | SCR-REFUND-FORM | Refund Form | Record refund to customer with reason and amount | Owner, Admin |
| MS-SCR-04 | SCR-CUST-MERGE | Customer Merge | Select duplicate customers and merge into one record | Owner |
| MS-SCR-05 | SCR-PROD-REASSIGN | Production Reassignment | Reassign production item to different staff | Owner, Admin |
| MS-SCR-06 | SCR-SHIP-MULTI | Multi-Shipment View | View and manage multiple shipments per order | Owner, Admin |
| MS-SCR-07 | SCR-PROD-BATCH | Production Batch Update | Update multiple production items at once (mobile-optimized) | Prod Staff |
| MS-SCR-08 | SCR-RPT-AGING | Aging Receivables Report | Show outstanding payments by age (30/60/90 days) | Owner |
| MS-SCR-09 | SCR-RPT-STAFF | Staff Performance Report | Production throughput and defect rate per staff member | Owner |
| MS-SCR-10 | SCR-RPT-DEADLINE | Deadline Compliance Report | On-time vs late delivery rate | Owner, Admin |
| MS-SCR-11 | SCR-NOTIF-SETTINGS | Notification Preferences | User configures which notifications they want | All |
| MS-SCR-12 | SCR-PWD-RESET | Password Reset (Admin) | Owner resets staff password | Owner |
| MS-SCR-13 | SCR-AUDIT-DETAIL | Audit Log Detail | Expanded diff view of before/after values for a single audit entry | Owner |

---

## 5. Edge Cases

### 5.1 Customer Edge Cases

| # | Edge Case | Current Behavior | Expected Behavior |
|---|-----------|-----------------|-------------------|
| EC-CUST-01 | Customer is soft-deleted but has active orders | Undefined. FK exists but customer is "deleted." | Block deletion while active orders exist. Or preserve reference via denormalized snapshot. |
| EC-CUST-02 | Two admins create the same customer simultaneously | Both succeed. Two duplicate records created. | Server-side uniqueness check on name+phone hash before insert. |
| EC-CUST-03 | Customer name is updated after orders exist | `orders.customer_name` is a denormalized snapshot. Old orders retain old name. | Correct by design, but could confuse users. UI should indicate "snapshot at order time." |

### 5.2 Order Edge Cases

| # | Edge Case | Current Behavior | Expected Behavior |
|---|-----------|-----------------|-------------------|
| EC-ORD-01 | Order item edited after partial payment. New total < paid amount. | `paid_amount > total_amount`. No validation guard. | Block item edit that would make total < paid_amount, or trigger refund workflow. |
| EC-ORD-02 | All order items are deleted from an order | Order exists with no items. `total_amount = 0`. | Block removal of last item. Or auto-cancel order when all items removed. |
| EC-ORD-03 | Order deadline is set to today | Validation says "must be future date." Today is technically "present." | Clarify: deadline must be ≥ today+1, or ≥ today. |
| EC-ORD-04 | Two admins edit the same order simultaneously | Last-write-wins. Silent data loss. | Optimistic locking via `updated_at` version check (409 Conflict). |
| EC-ORD-05 | Order is cancelled while items are in production | Order status → `cancelled`. Production status unchanged. Orphaned production records. | Cancel production records. Handle DP refund. Notify production staff. |
| EC-ORD-06 | Customer changes quantity from 100 to 50 after cutting is done for 100 | No order amendment workflow exists. Cannot reduce quantity mid-production. | Amendment with cost analysis: 100 already cut, customer pays for 100 cuts + 50 sewing/finishing. |
| EC-ORD-07 | Order has DP paid, design approved, but no items (all deleted) | Production assignment is possible (design approved + DP paid) but there are no items to assign. | Validate item existence before allowing production assignment. |

### 5.3 Production Edge Cases

| # | Edge Case | Current Behavior | Expected Behavior |
|---|-----------|-----------------|-------------------|
| EC-PROD-01 | Staff advances stage but network request fails | No offline queue. Update lost. Staff thinks it's updated. | Optimistic UI with retry queue. Show sync status. |
| EC-PROD-02 | Two QC staff inspect the same item simultaneously | Both create QC checks. Conflicting results (one pass, one fail). | Lock item for inspection (pessimistic lock) or only allow one active QC check per production. |
| EC-PROD-03 | Production assigned but staff account is deactivated | Assigned staff can no longer login. Production is stuck. | Auto-reassignment or alert admin when assigned staff is deactivated. |
| EC-PROD-04 | Rework loop: item fails QC 5 times consecutively | No limit on rework. Infinite loop. Resources wasted. | Escalation after N failures. Force owner review. |
| EC-PROD-05 | Production stage advanced backward (sewing → cutting) | State machine allows only forward transitions. | Ensure API enforces forward-only. But rework should allow controlled backward transition. |
| EC-PROD-06 | Order item is 500 pieces. Does this create 1 production record or 500? | 1 production record per order item. But 500 pieces cannot be tracked individually. | Clarify granularity: per-item or per-piece. If per-item, add quantity tracking fields. |

### 5.4 Payment Edge Cases

| # | Edge Case | Current Behavior | Expected Behavior |
|---|-----------|-----------------|-------------------|
| EC-PAY-01 | Bank transfer arrives 2 days after order is cancelled | Order is cancelled. No active order to apply payment to. | Refund workflow. Log payment against cancelled order for reconciliation. |
| EC-PAY-02 | Admin records same payment twice (double-click, network retry) | Two payment records created. `paid_amount` exceeds actual payment. | Idempotency key. Debounce on UI. Server-side duplicate detection (same amount, same time window). |
| EC-PAY-03 | Customer pays in USD or foreign currency | Schema is BIGINT Rupiah only. No currency handling. | If B2B includes export customers, need currency + exchange rate. For MVP, document that only IDR is supported. |
| EC-PAY-04 | Payment recorded against wrong order | No edit/void mechanism. Incorrect payment is permanent. | Payment void + re-recording on correct order. |
| EC-PAY-05 | Order total changes (item added) after full payment recorded | `payment_status = paid` but new total > paid. Status should revert to `partial`. | Recalculate `payment_status` on any `total_amount` change. |

### 5.5 Shipment Edge Cases

| # | Edge Case | Current Behavior | Expected Behavior |
|---|-----------|-----------------|-------------------|
| EC-SHIP-01 | Shipment marked `delivered` but customer didn't receive it | No reversal. `delivered` is terminal. | Allow dispute workflow. Revert to `shipped` or create claim status. |
| EC-SHIP-02 | Courier returns package (wrong address, nobody home) | No `returned` status. Shipment stays as `shipped` forever. | Add `returned` status. Enable re-shipment. |
| EC-SHIP-03 | Order requires COD (cash on delivery) | No COD payment model. Payment must be recorded before shipment. | Either support COD as payment method with post-delivery confirmation, or document as unsupported. |
| EC-SHIP-04 | Customer requests delivery date (not immediate) | No scheduled delivery field. Shipment is created when ready. | Add optional `scheduled_delivery_date` field. |

### 5.6 Design Approval Edge Cases

| # | Edge Case | Current Behavior | Expected Behavior |
|---|-----------|-----------------|-------------------|
| EC-DES-01 | Customer requests design revision after production has started (50% complete) | No post-production design change workflow. Production continues with old design. | Design amendment workflow. Impact analysis (scrap produced items? Adjust price?). |
| EC-DES-02 | Design approved but file is corrupted/unreadable | No file integrity validation. Production starts with broken design file. | File hash validation on upload. Preview generation to verify readability. |
| EC-DES-03 | Multiple designs uploaded simultaneously for same order | Version auto-increments. Both get versions. Which is current? | Only one pending design per order (or per item) at a time. Queue subsequent uploads. |

---

## 6. Operational Risks

| # | Risk | Probability | Impact | Mitigation |
|---|------|------------|--------|------------|
| OR-01 | **Staff adoption resistance** — Production staff (often low-tech) refuse to use mobile app and continue with verbal updates | High | System becomes inaccurate, owner loses trust | Simplify mobile UX to absolute minimum taps. Mandate system use. Consider barcode scanning. |
| OR-02 | **Single point of failure: Admin** — All data entry flows through Admin. If Admin is sick, overloaded, or leaves, the system stalls. No self-service for anyone else. | High | Bottleneck on one person | Cross-train multiple admins. Consider allowing Owner to perform admin tasks (already specified, but ensure practical). |
| OR-03 | **Delayed data entry** — Admin records payments, shipments, and orders hours or days after they happen. System shows stale data. Owner's dashboard reflects yesterday's reality. | High | Dashboard KPIs unreliable | Add `event_date` separate from `created_at` for all records. Highlight stale entries. |
| OR-04 | **WhatsApp-to-system gap** — Customer communicates via WhatsApp. Admin must manually re-enter all information. Orders, designs, approvals discussed on WhatsApp but not entered into system. | High | System is incomplete mirror of reality | In MVP, acknowledge this gap. In v1.1, add WhatsApp integration (already planned). |
| OR-05 | **Night/weekend production** — Production staff may work outside admin hours. Stage updates accumulate, no real-time visibility until admin reviews. | Medium | Delayed problem detection | Mobile self-update capability already specced. Ensure push notifications for blocked/issue states. |
| OR-06 | **Key rotation for encryption** — Master Key (KEK) is in ENV. No rotation procedure. If compromised, all customer PII is at risk. If rotated, all DEKs must be re-encrypted. No migration plan. | Medium | Catastrophic data breach or data loss | Document key rotation procedure. Build key versioning into encryption service. |
| OR-07 | **Backup restoration testing** — Daily automated backup specified. But is it tested? Is there a restore procedure? If the server dies, can the system be restored in < 4 hours? | Medium | Extended downtime, data loss | Monthly restore drills. Document RTO (Recovery Time Objective). |
| OR-08 | **File storage growth** — Design files accumulate indefinitely. No archival or cleanup policy. With high-resolution images and PDFs, storage can grow to hundreds of GB within a year. | Medium | Increasing storage costs, slow backups | Retention policy: archive completed order files to cold storage after 1 year. |
| OR-09 | **Notification fatigue** — 12+ notification events defined. Owner receives notification for every order, design, payment, shipment. With 100+ orders/month, Owner receives hundreds of notifications daily. | High | Owner ignores all notifications, including critical ones | Notification severity levels. Digest mode (hourly/daily summary). User-configurable notification preferences. |
| OR-10 | **Concurrent order editing** — Two admins edit the same order. No locking mechanism specified. | Medium | Data corruption, silent overwrites | Optimistic concurrency control using `updated_at` as version field. Return 409 on conflict. |

---

## 7. Data Risks

| # | Risk | Description | Mitigation |
|---|------|------------|------------|
| DR-01 | **Denormalized `paid_amount` divergence** — `orders.paid_amount` is a denormalized sum of payments. If a payment is created/deleted without updating `orders.paid_amount`, or if the update fails mid-transaction, the values diverge. | Calculate `paid_amount` from `SUM(payments.amount)` in a database trigger or always compute at read time. Never trust the denormalized value for business logic. |
| DR-02 | **Denormalized `total_amount` divergence** — Same risk as above. `orders.total_amount` is sum of `order_items.item_total`. Edit/delete item without updating order total → inconsistency. | Use DB trigger on `order_items` CUD to recalculate `orders.total_amount`. Or compute at read time. |
| DR-03 | **Soft delete + foreign key integrity** — Soft-deleted `order_items` still exist in the table but should not count toward `orders.total_amount`. If the recalculation query doesn't filter `WHERE deleted_at IS NULL`, deleted items' amounts persist in the total. | All aggregate queries MUST filter `deleted_at IS NULL`. Enforce via DB trigger or application-level invariant checks. |
| DR-04 | **Size matrix JSONB integrity** — `size_quantities` is JSONB (`{"S":10,"M":20}`). No schema validation at the DB level. Application can store `{"S":"abc"}` or `{"XXXXXXXL": -5}`. | Add CHECK constraint or JSONB schema validation. Validate keys against allowed size set. Validate values are positive integers. |
| DR-05 | **`total_quantity` and `item_total` can diverge from `size_quantities`** — These are computed columns stored alongside the source data. If application computes wrong, or if `size_quantities` is edited without recomputing, they diverge. | Compute `total_quantity` and `item_total` via DB generated columns or triggers. Never accept them from client input. |
| DR-06 | **Audit log PII exposure** — `audit_logs.old_values` and `new_values` store JSONB snapshots. If a customer's encrypted PII is decrypted for the audit log, the log now contains plaintext PII in an unencrypted column. | Never store decrypted PII in audit logs. Log only the fact that a change occurred, with field names but masked values. |
| DR-07 | **Orphaned file references** — `design_approvals.file_path` points to a file on disk/S3. If the file is deleted outside the application, the record points to nothing. No file integrity check. | Periodic file integrity check job. Hash verification. Store file checksum in DB. |
| DR-08 | **UUID collision** — UUIDv7 includes timestamp + random. Collision probability is astronomically low but not zero. No unique constraint on generated IDs other than PK. | PK constraint handles this. Risk is negligible but document the assumption. |
| DR-09 | **Timezone inconsistency** — Spec uses `TIMESTAMPTZ`. But if server and application don't consistently use UTC, deadline comparisons (`deadline < today`) produce wrong results for Indonesian time zones (WIB/WITA/WIT). | Standardize: store in UTC, display in `Asia/Jakarta`. Document timezone handling strategy. |
| DR-10 | **Encrypted field update race condition** — Customer row has per-row DEK. If two admins update different PII fields simultaneously, the second write could overwrite the first's encrypted data because the entire DEK/encrypted blob is row-level. | Row-level locking for customer PII updates. Or field-level encryption with separate DEKs per field (complex). |

---

## 8. Scalability Risks

| # | Risk | Current Spec | Threshold | Mitigation |
|---|------|-------------|-----------|------------|
| SR-01 | **Order volume** — Spec targets "up to 500 active orders." But it doesn't define what "active" means. With soft delete, old orders accumulate forever. After 3 years, the `orders` table could have 50,000+ rows. | 500 active | ~5,000 total/year | Partial indexes on `deleted_at IS NULL` help. Archive strategy for completed orders > 2 years old. |
| SR-02 | **Audit log growth** — Every CUD operation generates an audit log with JSONB snapshots. With 500 active orders, dozens of stage updates per day, payments, etc. — audit_logs grows by thousands of rows per day. | Unbounded | ~100K rows/month | Time-based partitioning (already specced). Add partition pruning. Archival of old partitions. |
| SR-03 | **Notification table growth** — Notifications are soft-deleted (have `deleted_at`). Never hard-deleted. Read notifications accumulate. With 12 event types × 500 orders × 4 users, millions of notification rows per year. | Unbounded | ~500K rows/year | Hard-delete read notifications after 90 days. Or move to event-based architecture (read from event stream, not table). |
| SR-04 | **PII decryption at query time** — Customer list decrypts PII on-the-fly for display. With 1,000+ customers, listing all customers requires 1,000 decrypt operations per page load. | 500ms target | Degrade at ~500 customers | Paginate strictly. Decrypt only for detail view, not list. Show only `name` (unencrypted) in list. |
| SR-05 | **JSONB `size_quantities` query performance** — If anyone needs to query "how many size L items are in production," they need to extract JSONB keys across all order items. No indexed JSONB path. | N/A | Degrades on JSONB aggregation at ~10K rows | Create materialized view for size analytics, or denormalize into a `size_breakdown` junction table. |
| SR-06 | **File storage** — Design files stored locally or S3. No CDN. No image optimization/thumbnails. Large PNG/PDF files served directly. | Local/S3 | Degrade at ~10K files | Generate thumbnails on upload. Serve via CDN. Lazy-load in UI. |
| SR-07 | **Report generation** — Reports scan entire dataset (order report, revenue report). With 50K orders and 200K payments, report generation could timeout at the 500ms P95 target. | 500ms P95 | Degrade at ~20K orders | Pre-computed report snapshots. Background job for report generation. Materialized views for common aggregations. |
| SR-08 | **Single-server architecture** — No mention of horizontal scaling, load balancing, or read replicas. 20 concurrent users is fine. What about 100? | 20 concurrent | Ceiling at ~50 | For MVP: acceptable. For v2.0: add read replica, connection pooling (PgBouncer), and load balancer. |
| SR-09 | **Session table cleanup** — Sessions are hard-deleted when expired. But who triggers cleanup? If no cron job is configured, the sessions table grows with every login and never shrinks. | Hard delete | Unbounded if no cleanup | Document: PostgreSQL cron job (`pg_cron`) or application-level scheduled task to purge expired sessions. |

---

## 9. Must Fix Before ERD

> [!CAUTION]
> These issues will cause structural problems in the database that are expensive to fix after the schema is deployed.

| # | Issue | Why It's Blocking | Recommended Resolution |
|---|-------|-------------------|----------------------|
| BF-ERD-01 | **Design linked to Order, not Order Item** | `design_approvals.order_id` → `orders.id`. A multi-item order (Kaos + Kemeja + Jaket) has one design. But each item needs its own design. Adding `order_item_id` later requires migration + data backfill. | Change FK to `order_item_id` or add a junction table `design_approval_items`. Alternatively, keep order-level design AND add optional `order_item_id` for item-specific designs. |
| BF-ERD-02 | **Shipment is one-to-one with Order** | ERD: `orders \|\|--\|\| shipments`. Real orders need multiple shipments. Changing cardinality later breaks all shipment queries and UI. | Change to one-to-many: `orders \|\|--o{ shipments`. Add `shipment_items` junction table. |
| BF-ERD-03 | **Single `assigned_to` on Production** | `productions.assigned_to` is a single FK. Different staff handle different stages. Adding multi-assignment later requires a junction table and migration of all existing data. | Create `production_assignments` table: `(production_id, user_id, stage, assigned_at)`. |
| BF-ERD-04 | **No human-readable order number** | UUID is the only identifier. Adding an order number later requires schema migration. | Add `order_number VARCHAR(10) NOT NULL UNIQUE` to `orders`. Generate via pure Base-36 `base36({YYYYMMDD}{2digit seq}{5_DIGIT_RANDOM})` (e.g., `1ZTI8TUUYR`, see [Order-Number-Spec.md](file:///home/hikuga/Documents/project-nganggur/SewERP/docs/requirements/Order-Number-Spec.md)). |
| BF-ERD-05 | **No production stage history table** | `productions.stage` is overwritten. Stage transitions are lost. Audit log captures changes, but querying audit logs for production duration reports is expensive and fragile. | Create `production_stage_logs (production_id, stage, started_at, ended_at, performed_by)`. |
| BF-ERD-06 | **No quantity tracking on production** | `productions` has no quantity fields. Cannot track "60/100 cut, 40/100 sewn." Cannot model partial QC (95 pass, 5 fail). | Add `quantity_target INTEGER NOT NULL`, `quantity_completed INTEGER DEFAULT 0`, and per-stage quantity tracking in `production_stage_logs`. |
| BF-ERD-07 | **No payment void/refund entity** | Payments are immutable but mistakes happen. Without a void/refund entity designed upfront, the only option is to break immutability or add a negative payment hack. | Create `payment_voids` and `refunds` tables linked to `payments` and `orders`. |
| BF-ERD-08 | **No `payment_date` on payments** | Only `created_at` exists. The date the payment was MADE vs the date it was RECORDED are different. Financial reporting needs the actual payment date. | Add `payment_date DATE NOT NULL` to `payments`. |
| BF-ERD-09 | **Order number format standardization** | Operational teams need compact identifiers for phone calls, WhatsApp search, and labels. | Adopted pure 10-char Base-36 (`1ZTI8TUUYR`, no prefix). Fixed length, opaque, fits 30x20mm thermal labels, no sequence lock. |
| BF-ERD-10 | **QC checks have no quantity fields** | `qc_checks` records pass/fail for an entire production batch. No `quantity_passed` or `quantity_failed` fields. | Add `quantity_inspected`, `quantity_passed`, `quantity_failed` to `qc_checks`. |

---

## 10. Must Fix Before API Design

> [!WARNING]
> These issues will cause API contract problems that are difficult to change once clients depend on them.

| # | Issue | Why It's Blocking | Recommended Resolution |
|---|-------|-------------------|----------------------|
| BF-API-01 | **No optimistic concurrency control** | No `If-Match` / ETag header specified. Concurrent edits silently overwrite each other. Once the API is deployed, adding versioning breaks existing clients. | Add `version INTEGER NOT NULL DEFAULT 1` to all mutable entities. Increment on update. Require `If-Match: {version}` header on PUT/DELETE. Return `409 Conflict` on mismatch. |
| BF-API-02 | **No idempotency mechanism** | POST endpoints (create payment, create shipment) have no idempotency key. Network retries create duplicate records. | Add `Idempotency-Key` header support on all POST endpoints. Store and check within a time window (e.g., 24h). |
| BF-API-03 | **Cancel order is DELETE** | `DELETE /orders/:id` is used for cancellation. But HTTP DELETE implies resource removal. Cancellation is a state change, not deletion. Also, cancellation needs a `reason` body, but DELETE requests with bodies are discouraged. | Use `PUT /orders/:id/cancel` with body `{ "reason": "..." }`. Reserve DELETE for actual soft-delete if ever needed. |
| BF-API-04 | **No bulk operations** | Production staff must update items one at a time. 20 items = 20 API calls. No batch endpoint. | Add `PUT /productions/batch/advance` accepting array of production IDs. |
| BF-API-05 | **Shipment creation assumes single shipment** | `POST /orders/:id/shipment` (singular). `GET /orders/:id/shipment` (singular). API contract encodes one-to-one assumption. Changing to plural later is a breaking change. | Use plural: `POST /orders/:id/shipments`, `GET /orders/:id/shipments`. Even if MVP only allows one, the API contract supports future multiple. |
| BF-API-06 | **No API versioning strategy** | Base URL is `/api/v1`. But no strategy for deprecation, sunset headers, or backward compatibility when v2 is needed. | Document: v1 is supported for minimum 12 months after v2 launch. Add `Sunset` header when deprecating. |
| BF-API-07 | **Report export endpoint may timeout** | `GET /reports/:type/export?format=pdf` generates report synchronously. Large reports will timeout at 500ms P95. | Use async pattern: `POST /reports/:type/export` returns `202 Accepted` + job ID. Poll `GET /reports/jobs/:id` for status and download URL. |
| BF-API-08 | **No pagination on audit logs** | Audit log endpoint doesn't explicitly mention pagination. With millions of rows, unpaginated response will OOM. | Enforce pagination. Default `per_page = 20`. Max data delivered = `1,000` (`1k`) data (`per_page <= 1000`). |
| BF-API-09 | **Production advance endpoint doesn't specify target stage** | `PUT /productions/:id/advance` implies "go to next stage." But what if the system and user disagree on what the current stage is (stale UI)? | Accept `{ "from_stage": "cutting", "to_stage": "sewing" }` in body. Server validates `from_stage` matches current. Prevents blind advancement. |
| BF-API-10 | **No CORS configuration specified** | Frontend is SolidJS (separate origin in dev). No CORS policy mentioned. API will reject requests from frontend during development. | Specify CORS policy: allowed origins, credentials, headers. |

---

## 11. Nice To Have

> [!NOTE]
> These items would improve the system but can safely wait for v1.1 or v2.0 without blocking MVP launch.

| # | Feature | Rationale | Suggested Version |
|---|---------|-----------|-------------------|
| N2H-01 | **Customer portal** — Read-only link for customer to check order status | Reduces WhatsApp inquiries "sudah sampai mana pesanan saya?" | v1.1 |
| N2H-02 | **WhatsApp notification integration** — Send order updates, design approval requests, and payment confirmations via WhatsApp | Primary communication channel for Indonesian businesses | v1.1 |
| N2H-03 | **Material/fabric inventory** — Track fabric stock, consumption per order, minimum stock alerts | Cannot calculate true cost without material tracking | v1.1 |
| N2H-04 | **Barcode/QR labels for production items** — Print labels, scan to update stage | Faster than navigating mobile UI. Reduces data entry errors. | v1.1 |
| N2H-05 | **Customer communication log** — Record calls, WhatsApp messages, notes per customer | Institutional memory. Critical when admin turns over. | v1.1 |
| N2H-06 | **Discount/surcharge on orders** — Percentage or fixed amount adjustments | Common in B2B: volume discount, rush surcharge, loyalty discount | v1.1 |
| N2H-07 | **Product type catalog** — Predefined list of product types with standard pricing | Reduces data entry. Ensures consistency. "Kaos Polo" vs "kaos polo" vs "Polo Shirt." | v1.1 |
| N2H-08 | **Production calendar/capacity planning** — Visual timeline of production load | Owner can see if new orders will overload capacity | v2.0 |
| N2H-09 | **Multi-currency support** — For export customers | Not needed for UMKM. Only for scaling businesses. | v2.0 |
| N2H-10 | **Automated overdue reminders** — Daily cron sends alerts for overdue payments and orders | Spec has "Order overdue" notification but implementation detail is vague | v1.1 |
| N2H-11 | **Dark mode** — Already in MVP spec but should be deprioritized vs critical functionality | Nice UX polish but not a business requirement | v1.1 (deprioritize from MVP) |
| N2H-12 | **Export customer data (GDPR-like compliance)** — Export all customer data on request | Not legally required in Indonesia today but good practice | v2.0 |
| N2H-13 | **Dashboard custom date range** — Owner can select custom periods, not just predefined (daily/weekly/monthly) | More flexible reporting | v1.1 |
| N2H-14 | **Notification channels** — Email, WhatsApp, push notification in addition to in-app | In-app only is insufficient; staff don't keep the app open | v1.1 |
| N2H-15 | **Custom production stages** — Some products need screen printing, embroidery, or other stages not in the standard cutting → sewing → finishing flow | Product types have different workflows | v2.0 |

---

## Summary Matrix

| Category | Critical (🔴) | Medium (🟡) | Low (🟢) | Total |
|----------|--------------|------------|---------|-------|
| Missing Requirements | 15 | 24 | 6 | 45 |
| Missing Entities | — | — | — | 10 |
| Missing Statuses | — | — | — | 13 |
| Missing Screens | — | — | — | 13 |
| Edge Cases | — | — | — | 25 |
| Operational Risks | — | — | — | 10 |
| Data Risks | — | — | — | 10 |
| Scalability Risks | — | — | — | 9 |
| Must Fix Before ERD | — | — | — | 10 |
| Must Fix Before API | — | — | — | 10 |
| Nice To Have | — | — | — | 15 |

> **Verdict**: The MVP specification is well-structured and covers the core happy path. However, it is a **happy-path-only spec**. Real konveksi operations are chaotic: customers change requirements mid-production, payments arrive in wrong amounts, shipments fail, staff get sick, designs get revised after cutting is done. The spec assumes none of these things happen. They all do, regularly.
>
> The **10 Must Fix Before ERD** items are the highest priority. Getting the data model wrong is the most expensive mistake because every other layer (API, UI, business logic) depends on it. Fix those first, then address the API design issues, then tackle the missing requirements in priority order.

---

> **End of Challenge Requirement Review — SewERP v1.0-MVP**
