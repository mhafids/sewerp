# SewERP — Technical Architecture Blueprint (Modular Cargo Workspace & Decoupled DDD)

> **Document ID**: `007-technical-architecture.md`  
> **Version**: 3.4 (Optimized Clean Architecture Specification & Scalability Blueprint — Code-Free)  
> **Date**: 2026-11-25 · **Status**: Approved Foundation  
> **Backend Architecture**: Decoupled Domain-Driven Design (Modular Cargo Workspace Monorepo)  
> **Frontend Architecture**: Feature-Sliced Modular Single Page Application & Adaptive PWA (SolidJS + TypeScript + Bun)  
> **MVP Runtime Stack**: Rust 1.80+ (Axum 0.8+ / Tokio / Native AFIT / Zero-Alloc Serde / `mimalloc`) · Single PostgreSQL 16 Instance · SolidJS 1.8+ · Bun  
> **Scalability Strategy**: **MVP implements a lean, zero-overhead Vertical & Horizontal Scaling Baseline using smart abstractions (`DatabasePools`, `EventPublisher`, stateless compute). Advanced multi-pod infrastructure (K8s HPA, PgBouncer multiplexing, Read Replicas, Redis Cluster) is deferred to Post-MVP (Phase 2), ensuring that when scaling occurs, code changes are near-zero.**  
> **Architectural Invariants**:
> 1. **Strict Tri-Model Separation**: Domain Entity $\ne$ Persistence Model $\ne$ Wire API DTO. Zero shared domain entities across bounded contexts.
> 2. **Zero-Allocation Hot Path**: Zero heap dynamic reallocations on core hot routes (P99 latency $\le 5\text{ms}$, process memory $\le 256\text{MB}$).
> 3. **Fine-Grained DOM Reactivity**: Zero Virtual DOM overhead in frontend. Direct real-DOM mutations via SolidJS signals and path-based stores.
> **Cross-Reference**: [001-SRS](001-SRS.md) · [003-Business-Flow](003-business-status-flow.md) · [004-ERD](004-erd-database.md) · [004a-Order-Number](004a-order-number-spec.md) · [005-API](005-api-contract.md) · [006-UI/UX](006-ui-ux-sitemap-wireframe.md) · [008-DDD](008-ddd-bounded-contexts.md)

---

## 1. Monorepo Directory Structure & Workspace Architecture

To guarantee compile-time boundary enforcement, prevent architectural leakage, enable parallel compilation, and allow seamless extraction into standalone services when scaled, the backend is organized as a **Modular Cargo Workspace**.

```
sewerp/
├── Cargo.toml                                 # Virtual Cargo Workspace Root
├── Cargo.lock                                 # Pinned Rust dependency lockfile
├── bunfig.toml                                # Bun runtime configuration
│
├── backend/                                    # ── Rust Modular Workspace ──
│   ├── shared/                                # Zero-Cost Foundation Crate (Domain-Agnostic)
│   │   └── src/ (types, error, events, database, telemetry, security, storage, pagination)
│   │
│   ├── domains/                               # ── Autonomous Bounded Context Crates ──
│   │   ├── iam/                               # Context 1: Identity & Access Management
│   │   ├── crm/                               # Context 2: Customer Relationship Management (PII Encrypted)
│   │   ├── ordering/                          # Context 3: Sales Orders, Size Matrix, & Design Approval
│   │   ├── production/                        # Context 4: Production Workshop (Cutting, Sewing, Finishing FSM)
│   │   ├── qc/                                # Context 5: Quality Inspection, Defects, & Rework
│   │   ├── billing/                           # Context 6: Invoices, Payments, DP 50% Rule, & Ledger
│   │   ├── fulfillment/                       # Context 7: Logistics, Shipments, & Courier Tracking
│   │   └── supporting/                        # Context 8: Cross-Cutting Audit Log & Notifications
│   │
│   └── server/                                # ── Composition Root Application Binary ──
│       └── src/ (main.rs, state.rs, middleware, background.rs, config.rs)
│
└── frontend/                                  # ── SolidJS Modular Workspace ──
    ├── package.json                           # Bun package manifest
    ├── vite.config.ts                         # Vite build & chunk configuration
    └── src/
        ├── modules/                           # Domain Feature Slices (1:1 with Backend Contexts)
        │   ├── auth/                          # IAM: login, session store, 401 refresh interceptor
        │   ├── customers/                     # CRM: blind-index lookup, detail modal, customer table
        │   ├── ordering/                      # Ordering: nested size-matrix store, order form
        │   ├── production/                    # Production: tactile floor queue, Kanban, stage handoff
        │   ├── qc/                            # QC: checklist, defect logging, camera capture
        │   ├── billing/                       # Billing: payment register, DP status indicators
        │   ├── fulfillment/                   # Fulfillment: packing slip, courier tracking
        │   └── dashboard/                     # Executive & Operations KPI dashboards
        └── shared/                            # Agnostic Primitives (ui, layout, api, hooks, types)
```

### 1.1 Standard Bounded Context Internal Layering

Each autonomous domain crate under `crates/domains/<context>/` enforces a strict 4-layer Onion/Hexagonal DDD architecture:

| Architectural Layer | Directory | Responsibilities & Invariants | Prohibitions |
|:---|:---|:---|:---|
| **1. Domain** | `src/domain/` | Pure business logic, Aggregate Roots, Entities, Value Objects, Domain Events, and Repository Port Traits. | **NO** external framework dependencies (`axum`, `sqlx`, `tokio`). Pure Rust only. |
| **2. Application** | `src/application/` | CQRS Command & Query handlers, Use Case orchestrators, Inbound/Outbound DTOs, and Port interfaces. | **NO** direct SQL queries, **NO** direct HTTP transport logic. |
| **3. Infrastructure** | `src/infrastructure/` | Relational persistence models (`sqlx::FromRow`), repository adapter implementations, external ciphers, and drivers. | **NO** domain invariants modification outside domain entities. |
| **4. Presentation** | `src/presentation/` | Inbound HTTP adapters, Axum route mounting, request extractors, and response DTO mapping. | **NO** direct database queries or raw persistence transactions. |

### 1.2 Compiler Profile & Workspace Configuration Guarantees

- **Compile-Time Boundary Protection**: Domain crates cannot import internal modules of neighboring domain crates. Cross-domain interactions are strictly decoupled via scalar UUIDs and asynchronous `DomainEvents`.
- **Release Profile Optimizations (`Cargo.toml`)**:
  - `opt-level = 3`: Maximum compiler vectorization and instruction optimization.
  - `lto = "fat"`: Aggressive link-time optimization across all workspace crates.
  - `codegen-units = 1`: Single code generation unit per crate to maximize cross-module inlining.
  - `panic = "abort"`: Strips stack unwinding landing pads, reducing binary size by ~30% and eliminating unwinding overhead.
  - `strip = true`: Automatically strips symbol tables and debug information from release binaries.

---

## 2. Decoupled DDD Clean Architecture & Strict Tri-Model Separation

To prevent domain pollution, leaky database abstractions, and broken API contracts, every Bounded Context enforces **Strict Tri-Model Separation**:

```mermaid
flowchart LR
    subgraph Presentation["Presentation / Wire Layer"]
        DTO["API DTO<br/>(CreateOrderRequest / OrderSummaryResponse)<br/>• Serde Serialize/Deserialize<br/>• Zero-Copy & Cow Borrowing<br/>• Input Validation (validator)"]
    end

    subgraph Application["Application Layer"]
        Command["Command / Handler<br/>(CreateOrderCommand)"]
    end

    subgraph Domain["Domain Layer (Pure Business Rules)"]
        Entity["Domain Entity / Aggregate Root<br/>(Order)<br/>• Encapsulated State (Private Fields)<br/>• Business Methods (order.confirm())<br/>• Invariant Validation<br/>• ZERO framework dependencies"]
    end

    subgraph Infrastructure["Infrastructure / Persistence Layer"]
        Model["Persistence Model<br/>(OrderRow)<br/>• sqlx::FromRow<br/>• Exact PostgreSQL Table Columns<br/>• Foreign Keys (UUID)<br/>• Zero business logic"]
    end

    DTO -->|Transforms into| Command
    Command -->|Instantiates / Mutates| Entity
    Entity -->|Persisted via Domain Repository Trait| Infrastructure
    Model -->|Explicit Mapper (to_domain / from_domain)| Entity
```

### 2.1 The Tri-Model Roles

| Model Type | Location | Responsibilities & Invariants | Prohibitions |
|:---|:---|:---|:---|
| **Domain Entity** | `domain/entities/` | Encapsulates domain invariants, identity, and business state transitions. State is private; mutators return `Result<DomainEvent, DomainError>`. | **NO** `sqlx`, **NO** `axum`, **NO** public mutable fields. |
| **Persistence Model** | `infrastructure/models/` | Direct 1:1 mapping to PostgreSQL relational schema (`sqlx::FromRow`). Handles database nullability, raw JSONB, foreign keys. | **NO** business logic, **NO** invariant enforcement. |
| **API / DTO Model** | `application/dto/`, `presentation/dto/` | Optimized for network transport, Serde serialization, and JSON schema validation. Supports zero-copy string views (`Cow<'a, str>`). | **NO** persistence logic, **NO** direct domain mutators. |

### 2.2 Concrete Tri-Model Specification (Ordering Context Example)

1. **Domain Entity Aggregate Root (`Order`)**:
   - **Encapsulated State**: All internal fields (`id`, `order_number`, `customer_id`, `customer_name_snapshot`, `status`, `items`, `total_amount`, `paid_amount`, `deadline`) are private. Access is mediated through read-only getters.
   - **Reconstitution Factory**: Provides a dedicated constructor to rehydrate trusted state from persistence storage without re-triggering business validation checks.
   - **State Transition Invariants (`confirm()`)**:
     - Requires at least one order line item ($\ge 1$).
     - Requires positive total monetary amount ($> 0$).
     - Current state must strictly be `OrderStatus::Draft`. Any invalid transition yields an un-transited error (`InvalidStatusTransition`).
     - Emits authoritative `OrderConfirmedEvent` upon successful transition.

2. **Persistence Model & Explicit Mapper (`OrderRow` & `OrderMapper`)**:
   - **Schema Representation**: Direct 1:1 mapping to the PostgreSQL `ord_orders` table row implementing `sqlx::FromRow`. Holds native database primitives (`Uuid`, `String`, `i64`, `Option<DateTime<Utc>>`).
   - **Explicit Bidirectional Mapping**:
     - `to_domain`: Hydrates relational columns into domain entities, mapping primitive foreign keys into strongly typed identifiers (`OrderId`, `CustomerId`) and minor currency units into `Money`.
     - `from_domain`: Deconstructs domain entities into relational rows for SQL parameter binding without business logic execution.

3. **API Wire DTO Models (`CreateOrderRequest` & `OrderSummaryResponse`)**:
   - **Inbound Validation**: Implements declarative validation constraints (`validator`) verifying array lengths, numeric boundaries, and timestamp formatting.
   - **Zero-Copy Borrowing**: Utilizes `std::borrow::Cow<'a, str>` for non-static string parameters, eliminating unnecessary heap allocations during JSON deserialization.
   - **Outbound Projection**: Projects clean, decoupled JSON views hiding internal database metadata and exposing ISO 8601 timestamps and integer-based minor currency values.

---

## 3. High-RPS & Zero-Allocation Rust Axum Engine

SewERP's backend is engineered to satisfy the strictest performance SLAs: **50,000+ RPS**, **P99 latency $\le$ 5ms**, and **process memory $\le$ 256MB**. All hot execution paths strictly avoid heap allocation.

### 3.1 Architectural Performance Optimization Matrix

| Optimization Vector | Conventional Approach | SewERP Architecture Standard | Performance Impact |
|:---|:---|:---|:---|
| **Async Trait Dispatch** | `#[async_trait]` macro generating `Pin<Box<dyn Future>>` heap allocations. | **Rust 1.75+ Native AFIT** (Async Functions in Traits) with unboxed state machines. | **Zero heap allocation** on every asynchronous repository and service call. |
| **Error Envelopes** | Dynamic string formatting (`format!`) and boxed error traits on failure paths. | **Zero-Alloc RFC 7807 `AppError`** using `&'static str` and `Cow<'static, str>`. | Zero memory allocation on validation errors and static error responses. |
| **Memory Layout** | Struct fields packed arbitrarily, leading to CPU cache line splits and internal padding. | **64-Byte CPU L1 Cache-Aligned Structs** packed in strict descending type-size order. | 100% cache-line utilization, zero struct padding bytes, accelerated memory access. |
| **Memory Allocation** | Default glibc system allocator prone to heap fragmentation under high concurrency. | **`mimalloc` Global Memory Allocator** with background thread page purging. | **2.5x faster allocation**, reduced heap fragmentation, process memory $\le 256\text{MB}$. |

### 3.2 Cache-Friendly Struct Packing Specification (64-Byte CPU L1 Line)

Hot domain value objects and headers pack fields in strict descending order of type size to fit within exactly 64 bytes (1 standard CPU L1 cache line):

| Offset Range | Field Name | Primitive Data Type | Allocated Size | Purpose |
|:---|:---|:---|:---|:---|
| **00 .. 08** | `total_amount` | `i64` | 8 Bytes | Minor currency unit (Rupiah cents) |
| **08 .. 16** | `paid_amount` | `i64` | 8 Bytes | Minor currency unit (verified DP/Pelunasan) |
| **16 .. 24** | `created_at` | `i64` | 8 Bytes | Unix epoch millisecond timestamp |
| **24 .. 32** | `updated_at` | `i64` | 8 Bytes | Unix epoch millisecond timestamp |
| **32 .. 48** | `id` | `[u8; 16]` | 16 Bytes | Raw binary UUIDv7 order identifier |
| **48 .. 64** | `customer_id` | `[u8; 16]` | 16 Bytes | Raw binary UUIDv7 customer identifier |
| **Summary** | **Total Size: 64 Bytes** | **Alignment: 8 Bytes** | **Padding: 0 Bytes** | **Fits exactly inside one L1 cache line** |

---

## 4. MVP Scalability Foundation (Lean Vertical & Horizontal Scaling)

### 4.1 The "Zero-Rewrite" Scaling Principle

The MVP architecture is intentionally constructed so that transitioning from a single-node deployment to advanced multi-pod horizontal scaling and large vertical hardware requires **near-zero code changes to business logic, domain entities, or repositories**. Only environment configuration and composition wiring in `crates/server` change.

```mermaid
flowchart TD
    Client["Client / Web & Mobile (SolidJS)"] --> ReverseProxy["Reverse Proxy / TLS Terminator (Nginx / Caddy / Cloudflare)"]
    
    subgraph ComputeCluster["Stateless Axum Backend (MVP: 1..2 Processes)"]
        Server1["Rust Axum Node 1<br/>• Tokio Threads = num_cpus<br/>• mimalloc memory allocator<br/>• Zero local in-memory session state"]
        Server2["Rust Axum Node 2 (Optional local scale)"]
    end

    ReverseProxy -->|Round Robin| Server1
    ReverseProxy -->|Round Robin| Server2

    subgraph CoreAbstractions["MVP Scaling Ports (In-Crate Zero-Rewrite Abstractions)"]
        Pools["DatabasePools Abstraction<br/>(pools.reader() & pools.writer())"]
        EventPort["EventPublisher Port<br/>(InMemoryEventPublisher in MVP)"]
    end

    Server1 --> Pools
    Server1 --> EventPort
    Server2 --> Pools
    Server2 --> EventPort

    Pools --> PostgreSQL[("Single PostgreSQL 16 Database Instance<br/>• Direct sqlx::PgPool (max 20 conn)<br/>• Prepared Statements Cached")]
```

### 4.2 Core Scalability Abstraction Ports

| Abstraction Port | MVP Baseline Implementation | Phase 2 Scaled Target | Zero-Rewrite Transition Guarantee |
|:---|:---|:---|:---|
| **`DatabasePools`** | Holds `writer` and `reader` pointing to the exact same single `sqlx::PgPool`. | `writer` connects to PostgreSQL Primary; `reader` connects to Read Replicas. | Repositories always call `pools.writer()` for mutations and `pools.reader()` for queries. **0 lines of repo code change**. |
| **`EventPublisher`** | `InMemoryEventPublisher` using `tokio::sync::broadcast` (< 1µs dispatch latency). | Transactional Outbox Engine with PostgreSQL `LISTEN / NOTIFY` or message broker. | Domain services invoke `self.event_publisher.publish(&event)`. **0 lines of domain code change**. |
| **Compute State** | Stateless Axum binary. Sessions stored in PostgreSQL `iam.sessions`. Tokens signed with Ed25519. | Multi-pod cluster (1..50 pods) behind load balancer with auto-scaling. | Compute nodes store zero in-memory session state. Multi-process deployment works Day 1. |
| **Asset Storage** | `StoragePort` using local filesystem (`./uploads/{category}/{uuid}`). | `StoragePort` using AWS S3 or Cloudflare R2 object storage. | Domain services interact only with the `StoragePort` contract. **0 lines of domain code change**. |

### 4.3 Graceful Shutdown Protocol (Zero Dropped Requests & Safe DB Draining)

In an ERP system, abrupt process termination causes operational hazards: partially written file uploads, interrupted payment ledger updates, and lingering PostgreSQL socket leaks.

```mermaid
sequenceDiagram
    autonumber
    participant OS as OS / Docker / Kubernetes
    participant Signal as Shutdown Signal Listener (SIGINT / SIGTERM)
    participant Axum as Axum HTTP Engine
    participant Tasks as Background Workers & Event Bus
    participant DB as PostgreSQL Connection Pool (sqlx::PgPool)

    OS->>Signal: Send SIGTERM or SIGINT (Ctrl+C)
    Signal->>Axum: Trigger Axum graceful drain (.with_graceful_shutdown)
    Note over Axum: 1. Stop binding new incoming TCP connections<br/>2. Allow in-flight HTTP requests to complete
    Axum-->>Signal: HTTP traffic drained
    Signal->>Tasks: Broadcast CancellationToken::cancel()
    Note over Tasks: In-flight event subscribers & workers complete current cycle (timeout: 10s)
    Signal->>DB: Call db_pools.writer().close().await
    Note over DB: All active prepared statements flushed & connections safely closed in PostgreSQL
    Signal->>OS: Exit Process with code 0 (Clean Shutdown)
```

1. **Signal Interception**: Multi-platform listener captures `SIGINT` (Ctrl+C) and Unix `SIGTERM`.
2. **In-Flight HTTP Draining**: Axum stops binding new incoming TCP connections and allows active HTTP requests to complete.
3. **Background Worker Cancellation**: Cooperatively cancels background event loops via `CancellationToken::cancel()` with a 10-second drain deadline.
4. **Database Connection Draining**: Closes writer and reader database connection pools, gracefully terminating prepared statements.
5. **Clean Exit**: Flushes non-blocking structured telemetry buffers and exits with status code 0.

### 4.4 MVP Background Task Runner

Background operational jobs execute without external queue infrastructure (Redis/RabbitMQ/Celery) by utilizing native Tokio asynchronous loops tied to the application `CancellationToken`:
- **Daily Overdue Invoice Checker**: Runs every 24 hours to transition unpaid orders exceeding payment deadlines into overdue state.
- **Session Cleanup Worker**: Runs every 6 hours to purge expired session records from `iam.sessions`.
- **Cooperative Termination**: Workers check cancellation tokens on each interval tick, shutting down cleanly during deployment restarts.

### 4.5 Multi-Tier Secure Asset & Media Storage Pipeline (Defense-in-Depth)

Garment operations store proprietary design mockups (`design_mockups`), payment receipts (`transfer_receipts`), and QC defect photos (`defect_photos`). Unrestricted file uploads and direct public storage links expose the system to arbitrary code execution, path traversal, stored XSS, pixel flood denial-of-service, and financial PII breaches.

SewERP enforces a multi-tier defense-in-depth pipeline covering both Ingestion (Write Path) and Serving (Read Path):

```mermaid
flowchart TD
    subgraph Ingestion["Ingestion Pipeline (Upload Write Path)"]
        Upload["Client Multipart Upload"] --> L1["Layer 1: Ingress Rate Limiting & Size Guard<br/>• 10 req/min/IP • Max 5MB (Photos/Receipts) • Max 25MB (Designs)"]
        L1 --> L2["Layer 2: Magic-Byte Binary Sniffing<br/>• Inspect first 512 bytes (Strict Allowlist: JPEG, PNG, WebP, PDF)<br/>• Unconditional rejection of SVG, HTML, PHP, Executables"]
        L2 --> L3["Layer 3: Decompression Bomb & Pixel Flood Guard<br/>• Dimension validation (Max 4096 x 4096 px)<br/>• Memory-safe chunked streaming (Zero RAM flood)"]
        L3 --> L4["Layer 4: Path Traversal Immunity<br/>• Discard original client filename<br/>• Server assigns random UUIDv7: /uploads/{category}/{uuidv7}.webp"]
        L4 --> L5["Layer 5: Encryption at Rest (UU PDP)<br/>• AES-256-GCM envelope encryption for transfer receipts<br/>• Stored outside web server root directory"]
    end

    subgraph Serving["Serving Pipeline (Zero-Trust Read Path)"]
        ReadReq["Client GET /api/v1/files/{category}/{id}"] --> AuthGate["Authentication & Entity-Level Ownership Gate<br/>• Valid JWT required • BOLA / IDOR protection<br/>• User/Tenant permission check against associated Order/Job"]
        AuthGate --> Stream["Authenticated Streaming Response<br/>• In-memory AES-256-GCM decryption for receipts<br/>• Hardened Security Headers:<br/>  - X-Content-Type-Options: nosniff<br/>  - Content-Security-Policy: default-src 'none'; sandbox<br/>  - Cache-Control: private, no-transform"]
    end
```

#### 4.5.1 Ingestion Security Safeguards (Write Path)

| Security Defense Layer | Threat Vector Mitigated | Architectural Enforcement Standard |
|:---|:---|:---|
| **1. Ingress Rate & Size Cap** | Buffer exhaustion, Disk flooding DoS | • Max 5MB for payment receipts and QC photos.<br/>• Max 25MB for vector design files and PDF specs.<br/>• Upload endpoint rate-limited to 10 req/min per authenticated session via Tower/Governor. |
| **2. Magic-Byte Sniffing** | Extension spoofing, Polyglot malware, Stored XSS | • Client-supplied `Content-Type` header and file extensions are **strictly untrusted**.<br/>• Server inspects initial 512 binary bytes against canonical magic signatures (JPEG: `FF D8 FF`, PNG: `89 50 4E 47`, WebP: `52 49 46 46`, PDF: `%PDF-`).<br/>• SVG files are strictly prohibited due to embedded `<script>`/XSS vectors. |
| **3. Decompression Bomb Guard** | Pixel flood attacks, CPU/RAM starvation | • Image dimensions are verified from headers without full bitmap decompression.<br/>• Images with dimensions $> 4096 \times 4096$ pixels or compression ratios $> 100:1$ are immediately rejected. |
| **4. Cryptographic Renaming** | Path traversal (`../../`), Arbitrary file overwrite | • Original filenames are stripped and discarded.<br/>• Files are stored using a server-generated UUIDv7 name: `/uploads/{category}/{uuidv7}.{verified_ext}`.<br/>• Root storage directory sits entirely outside the web server document root. |
| **5. Encryption at Rest** | Financial PII breach, Physical drive theft | • `transfer_receipts` containing customer banking PII are encrypted at rest via AES-256-GCM.<br/>• Storage volumes utilize filesystem-level encryption (LUKS / encrypted block storage in MVP; AWS KMS SSE in Phase 2). |

#### 4.5.2 Zero-Trust Asset Serving Pipeline (Read Path)

1. **Zero Public Static Folders**: Assets are **never** mounted to a public URL (e.g. `http://server/uploads/...` is structurally blocked).
2. **Authenticated Streaming with BOLA/IDOR Immunity**:
   - Access to any file requires routing through the authenticated endpoint `/api/v1/files/{category}/{id}`.
   - Enforces Broken Object Level Authorization (BOLA) validation: The requesting user must own or be assigned to the associated business entity (e.g. only the customer who placed the order or finance admins can view its payment receipt; only assigned factory floor operators can view design mockups).
3. **Hardened HTTP Response Headers**:
   - `X-Content-Type-Options: nosniff`: Prevents browser MIME-sniffing execution attacks.
   - `Content-Security-Policy: default-src 'none'; sandbox`: Restricts browser rendering to an isolated sandbox, neutralizing any potential script execution even if an attacker bypasses binary validation.
   - `Cache-Control: private, no-transform, max-age=86400`: Strictly forbids shared proxy caches and public CDNs from caching sensitive financial receipts.
   - `Content-Disposition: inline; filename="asset.webp"`: Ensures predictable and safe browser handling.
4. **Phase 2 S3/R2 Cloud Evolution**:
   - Transition to private AWS S3 / Cloudflare R2 buckets using **short-lived HMAC-SHA256 presigned URLs** (15-minute TTL).
   - Presigned URLs are generated only after satisfying the exact same application-level authorization and entity ownership checks.

---

## 5. Enterprise Security, Personal Data Protection (UU PDP), & Resiliency

Compliance with the Indonesian Personal Data Protection Act (UU PDP No. 27/2022) is enforced directly within the application architecture:

```mermaid
sequenceDiagram
    autonumber
    participant App as Rust Axum (crates/domains/crm)
    participant DB as PostgreSQL 16 (crm_customers)
    participant BI as Blind Index Engine

    Note over App,DB: 1. Secure Ingestion (Write Path)
    App->>App: Normalize phone number (E.164: +62812...)
    App->>BI: Compute phone_blind_index = HMAC-SHA256(phone, SALT)
    App->>App: Generate random 32-byte DEK (AES-256)
    App->>App: Encrypt PII fields (phone, email, address) with DEK via AES-256-GCM
    App->>App: Wrap DEK with Master KEK (from KMS / Env)
    App->>DB: INSERT customer (name, phone_encrypted, phone_blind_index, encrypted_key, kek_version=1)
    App->>App: Clear cleartext DEK memory using zeroize trait

    Note over App,DB: 2. Right to Erasure / Cryptographic Shredding
    App->>DB: UPDATE crm_customers SET encrypted_key = NULL, phone_encrypted = NULL, phone_blind_index = NULL WHERE id = ?
    Note over DB: Irrevocably shredded: PII is mathematically unrecoverable.<br/>Order ledgers and audit foreign keys remain intact.
```

### 5.1 UU PDP Technical Safeguards Matrix

| Safeguard Pillar | Technical Mechanism | Architectural Invariant | Legal Guarantee |
|:---|:---|:---|:---|
| **Envelope Encryption** | Ephemeral 32-byte DEK (AES-256-GCM) wrapped with Master Key Encryption Key (KEK). | Plaintext PII is never stored in table columns; keys in RAM implement `Zeroize` to scrub memory buffers on drop. | Article 35: Data confidentiality & integrity protection. |
| **Blind Indexing** | Deterministic HMAC-SHA256 hash generated over normalized phone numbers using a secret salt. | Database customer lookups execute in $O(1)$ via exact hash matches without decrypting database records. | Minimizes exposure of decryptable customer indices. |
| **Cryptographic Shredding** | Setting `encrypted_key = NULL` on the target customer record. | PII becomes mathematically unrecoverable while sales ledgers, order items, and audit foreign keys remain intact. | Article 39: Right to erasure without corrupting accounting history. |
| **Audit Log PII Redaction**| Zero-cost sanitizer (`sanitize_audit_payload`) applied before inserting into `supporting.audit_logs`. | Plaintext customer PII (`phone`, `email`, `address`, `bank_account_number`) is **strictly forbidden** in audit JSON logs. | Article 36: Prevention of unauthorized internal data exposure. |
| **Financial Asset Protection** | AES-256-GCM encryption on disk for transfer receipts; zero public static folder access; authenticated streaming proxy. | Payment receipts containing banking PII are encrypted at rest and invalidated if the associated customer is shredded. | Article 35 & 39: Confidentiality of financial personal data and right to complete erasure. |

---

## 6. Domain Interface Contracts (Rust 1.75+ Native AFIT)

All repository interfaces operate strictly on **Domain Entities** and **Strongly-Typed IDs**, never on DTOs or raw database models:

| Domain Repository Port | Primary Operations & Signatures | Core Invariants Enforced |
|:---|:---|:---|
| **`OrderRepository`** | • `find_by_id(OrderId) -> Result<Option<Order>>`<br/>• `save(&Order) -> Result<()>`<br/>• `update_status(OrderId, OrderStatus) -> Result<()>` | Reconstitutes aggregates with private fields; commits state transitions atomically with event dispatch. |
| **`PaymentRepository`** | • `find_by_id(PaymentId) -> Result<Option<Payment>>`<br/>• `save(&Payment) -> Result<()>`<br/>• `void_payment(PaymentId, reason, UserId) -> Result<()>`<br/>• `sum_verified_by_order(OrderId) -> Result<i64>` | Maintains double-entry accounting integrity; validates DP 50% threshold calculation for order release. |
| **`ProductionRepository`**| • `find_by_id(ProductionId) -> Result<Option<ProductionJob>>`<br/>• `save(&ProductionJob) -> Result<()>`<br/>• `advance_stage(ProductionId, ProductionStage) -> Result<()>` | Enforces strict Cutting $\rightarrow$ Sewing $\rightarrow$ Finishing state progression; enforces operator assignment rules. |

---

## 7. SolidJS Modular Frontend Architecture

The frontend mirrors the backend bounded contexts, organized into autonomous domain slices under `frontend/src/modules/`:

### 7.1 State Management Strategy per Domain

| Primitive | Architectural Purpose | Concrete Usage in SewERP | Performance SLA |
|:---|:---|:---|:---|
| **`createSignal`** | Scalar, primitive, or toggle states | Authentication tokens, modal visibility, active tab. | Instant scalar notify, zero memory reallocation. |
| **`createStore`** | Deeply nested, mutable tabular state | `modules/ordering/stores/order-form.store.ts` (Dynamic Size Matrix quantities & line items). | Path-based proxy updates; modifies only the targeted cell without re-rendering form. |
| **`createResource`** | Server queries & caching | `modules/production/pages/FloorQueuePage.tsx` (declarative data fetching with Suspense). | Built-in abort controller, cache invalidation, declarative skeleton states. |

### 7.2 Nested Form Management for Garment Size Matrix

Garment orders require multi-dimensional data entry (Product Types $\times$ Sizes S/M/L/XL/XXL $\times$ Quantities $\times$ Unit Prices):
- **Fine-Grained Proxy Reactivity**: `createStore` manages the nested state tree. When an operator updates the quantity of size `L` on item index `2`, SolidJS mutates the exact text node directly. Sibling inputs, other line items, and the parent table do not re-render.
- **Pure Derived Computations**: Total item count and monetary amounts are computed on demand from reactive store accessors, eliminating manual synchronization bugs.

### 7.3 Dual-Posture Ergonomics (Desktop Admin vs Mobile Floor PWA)

Rather than generic responsive design, the UI adapts to two distinct factory postures:

| Ergonomic Characteristic | Administrative Hub (Desktop $\ge 1024\text{px}$) | Factory Floor Portal (Mobile/PWA $\le 768\text{px}$) |
|:---|:---|:---|
| **Target User Roles** | Business Owner, Admin, Cashier, Finance Manager | Pattern Cutters, Sewing Operators, QC Inspectors |
| **Primary Interaction** | Mouse, Physical Keyboard, Barcode Scanner, `Ctrl+K` | Thumb touch, camera tap, tactile hardware keys |
| **Information Density** | High (Multi-column tables, nested row expansion) | Low to Medium (Prominent status chips, card stacks) |
| **Minimum Touch Target** | $32\text{px} \times 32\text{px}$ | $\ge 48\text{px} \times 48\text{px}$ (compliant with WCAG AAA) |
| **Action Confirmation** | Standard modal dialogue or keyboard shortcut | Double-tap protection or bottom sheet swipe to advance |
| **Network Resilience** | High (Office Wi-Fi / Gigabit LAN) | Variable (Spotty factory floor cellular/Wi-Fi) |

### 7.4 Network Resilience & Token Handling

- **In-Memory Access Token**: Access tokens are kept strictly in memory (never in `localStorage`) to prevent XSS credential exfiltration. Refresh tokens are stored in `HttpOnly` Secure cookies.
- **Transparent 401 Refresh Mutex Queue**: If multiple parallel requests encounter a 401 response, a client-side mutex lock pauses requests and executes a single refresh call before replaying all queued requests transparently.
- **RFC 7807 Error Translation**: API responses with `application/problem+json` are parsed automatically to display contextual toast alerts and field-level validation cues.

---

## 8. Automated Verification & Performance Benchmarks

All core endpoints must satisfy continuous integration benchmarks via `cargo bench` (Criterion):

| Benchmark Target | Latency SLA | Invariant Validated |
|:---|:---|:---|
| `bench_order_inquiry_hot_route` | $\le 1,210\text{ ns/iter}$ | Zero heap reallocations on order query hot path. |
| `bench_advance_production_status` | $\le 1,450\text{ ns/iter}$ | In-memory FSM state transition & domain event emit. |
| `bench_authenticate_token` | $\le 720\text{ ns/iter}$ | Fast cryptographic signature check & permission unpack. |

### Continuous Verification SLAs:
- **SLA 1 (Zero-Allocation Hot Path)**: Hot-path endpoints (`/orders/:id`, `/productions/:id/advance`, `/iam/me`) must incur **zero heap reallocations** and zero runtime GC pauses.
- **SLA 2 (P99 Latency)**: P99 Latency under 50,000 RPS burst must remain **$\le$ 5ms**.
- **SLA 3 (Memory Footprint)**: Single-node process memory footprint must not exceed **256MB** under continuous high-concurrency operation.

---

## 9. Advanced Scalability Roadmap & Transition Matrix (Post-MVP / Phase 2)

```mermaid
flowchart TD
    Client["Client Traffic (50,000+ RPS)"] --> LB["Cloudflare / Layer-7 Load Balancer"]
    
    subgraph PodCluster["Phase 2: Stateless Axum Pods (HPA: 1 to 50+ Pods)"]
        Pod1["Rust Axum Pod 1"]
        Pod2["Rust Axum Pod 2"]
        PodN["Rust Axum Pod N"]
    end

    LB -->|TLS 1.3 Termination| Pod1
    LB -->|TLS 1.3 Termination| Pod2
    LB -->|TLS 1.3 Termination| PodN

    subgraph OutboxEngine["Phase 2: Transactional Outbox Distributed Event Engine"]
        OutboxTable[("PostgreSQL 16: outbox_events<br/>(Committed in same TX as entity)")]
        ListenNotify["PostgreSQL LISTEN / NOTIFY<br/>or Outbox Poller Worker"]
        OutboxTable --> ListenNotify
    end

    subgraph PoolingLayer["Phase 2: PgBouncer Multiplexing (Transaction Mode)"]
        PB_Write["PgBouncer Writer (Port 6432)"]
        PB_Read["PgBouncer Reader (Port 6433)"]
    end

    Pod1 -->|Mutations / Writes| PB_Write
    Pod1 -->|Read Queries| PB_Read
    Pod2 --> PB_Write
    Pod2 --> PB_Read
    PodN --> PB_Write
    PodN --> PB_Read

    subgraph PostgresCluster["Phase 2: PostgreSQL 16 High-Availability Cluster"]
        PG_Primary[("PostgreSQL 16 Primary (Writer)<br/>• shared_buffers = 25% RAM<br/>• work_mem = 64MB<br/>• NVMe random_page_cost = 1.1")]
        PG_Replica1[("Read Replica 1")]
        PG_Replica2[("Read Replica 2")]
    end

    PB_Write --> PG_Primary
    PB_Read --> PG_Replica1
    PB_Read --> PG_Replica2
    PG_Primary -.->|Physical Streaming Replication| PG_Replica1
    PG_Primary -.->|Physical Streaming Replication| PG_Replica2

    ListenNotify -.->|Broadcast Event| Pod1
    ListenNotify -.->|Broadcast Event| Pod2
    ListenNotify -.->|Broadcast Event| PodN
```

### 9.1 Advanced Horizontal Infrastructure (Post-MVP)
1. **Multi-Pod Autoscaling (Kubernetes / Nomad HPA 1..50)**:
   - Axum containers autoscaled based on CPU (> 70%) or ingress RPS (> 30,000 RPS).
2. **Transactional Outbox Engine**:
   - Replaces in-process Tokio broadcast channel with `outbox_events` table and PostgreSQL `LISTEN / NOTIFY` to reliably coordinate state across independent pods without dual-write loss.
3. **PgBouncer Connection Multiplexing**:
   - Multiplexes 10,000+ client connections down to 100 dedicated PostgreSQL server connections in transaction pooling mode.
4. **PostgreSQL Read Replicas**:
   - Streaming replication with read/write splitting enabled via `DatabasePools::new_split()`.
5. **Redis Cluster**:
   - Distributed sliding window rate limiting and centralized session invalidation.

### 9.2 Advanced Vertical Hardware Profile (Post-MVP)

| PostgreSQL Parameter | Phase 2 Recommended Setting | Architectural Rationale |
|:---|:---|:---|
| `shared_buffers` | `16GB` (25% Total RAM) | Optimal balance between PostgreSQL shared cache and Linux OS page cache. |
| `effective_cache_size`| `48GB` (75% Total RAM) | Informs planner of aggregate memory available for indexes in OS cache. |
| `work_mem` | `64MB` | Allows complex joins and aggregations to execute entirely in RAM without spilling to disk. |
| `maintenance_work_mem`| `2GB` | Accelerates index building, vacuuming, and schema migrations. |
| `wal_buffers` | `64MB` | Minimizes I/O stalls during high write velocity. |
| `random_page_cost` | `1.1` | Directs query planner to utilize fast NVMe SSD random access rather than sequential scans. |
| `effective_io_concurrency` | `200` | Enables asynchronous prefetching on modern NVMe drives. |

### 9.3 Seamless Transition Matrix (MVP $\rightarrow$ Advanced Scale)

The following matrix proves that transitioning to the advanced scale requires **near-zero code changes**:

| Architectural Component | MVP Baseline (Now) | Advanced Scaling (Phase 2) | Code Change Required |
|:---|:---|:---|:---|
| **Compute Nodes** | Stateless Axum binary (1..N processes behind Nginx) | Kubernetes HPA (1..50 pods) | **0 lines** (Docker image / container config only) |
| **Database Routing** | `DatabasePools` (reader = writer = single `PgPool`) | `DatabasePools` (reader $\rightarrow$ Replica, writer $\rightarrow$ Primary) | **0 lines** in domains/repos; only `.env` config |
| **Event Bus** | `InMemoryEventPublisher` (`tokio::sync::broadcast`) | `OutboxEventPublisher` (Postgres `LISTEN / NOTIFY`) | **0 lines** in domain crates; swap DI struct in `crates/server/src/main.rs` |
| **Connection Pool** | Direct `sqlx::PgPool` (max 20) | PgBouncer multiplexer (10,000+ conn) | **0 lines**; only port in `DATABASE_URL` changes |
| **Multi-Core Scaling**| Tokio `num_cpus::get_physical()` + `mimalloc` | Dedicated host NUMA affinity | **0 lines**; auto-detected by Tokio & OS |

---

**End of Technical Architecture Blueprint (v3.4)**
