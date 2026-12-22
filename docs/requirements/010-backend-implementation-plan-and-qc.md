# SewERP — Master Backend Implementation Plan, Granular Tasks (WBS), & Quality Control (QC) Specification

> **Document ID**: `010-backend-implementation-plan-and-qc.md`  
> **Version**: 1.0 (Production Pre-Implementation Master Blueprint — Code-Free Execution Plan)  
> **Date**: 2026-11-25 · **Status**: Authoritative Master Plan  
> **Target Stack**: Rust 1.80+ (Axum 0.8+ / Tokio / Native AFIT / Zero-Alloc Serde / `mimalloc`) · PostgreSQL 16+ · `sqlx` 0.8+  
> **Monorepo Structure**: Modular Cargo Workspace (`crates/shared`, `crates/domains/*`, `crates/server`)  
> **Direct Cross-References**:
> - [001-SRS](001-SRS.md) (Software Requirements Specification)
> - [002-Challenge](002-challenge-requirement.md) (Confectionery Production Pain Points & Edge Cases)
> - [003-Business-Flow](003-business-status-flow.md) (Authoritative State Machines & Transition Invariants)
> - [004-ERD](004-erd-database.md) (PostgreSQL 16 Schema, Relational Constraints & Enums)
> - [004a-Order-Number](004a-order-number-spec.md) (Deterministic Base-36 Order Number & Collision Increment Engine)
> - [005-API](005-api-contract.md) (RESTful HTTP Contract, DTOs & Event Schemas)
> - [007-Architecture](007-technical-architecture.md) (Modular Clean Architecture, Tri-Model & Zero-Alloc Engine)
> - [008-DDD](008-ddd-bounded-contexts.md) (Decoupled Bounded Context Cards & Domain Invariants)
> - [009-QA-Review](009-qa-api-contract-review.md) (Pre-Implementation Audit, Security, & Gap Solutions)
> - [011-API-Testing-QA](011-api-testing-plan-task-and-qa-matrix.md) (Master API Testing Plan, WBS Tasks, QA Matrix, & Security Suite)

---

## 1. Executive Summary & Code Generation Philosophy

Dokumen ini adalah **panduan eksekusi master** (*implementation playbook*) untuk memandu proses pembuatan dan pengujian kode backend SewERP secara bertahap, deterministik, dan terukur. Seluruh rancangan disusun dengan prinsip **"No Code First, Specification-Driven Development"** — setiap baris kode yang akan digenerate di masa mendatang harus memiliki acuan tugas (*Task ID*), batasan domain (*Invariants*), model kontrak (*API/DTO*), serta verifikasi kendali mutu (*Quality Control Gate*) yang jelas.

### 1.1 Prinsip Fundamental Eksekusi Backend

1. **Pure Domain Isolation**: Lapisan domain (`domain/`) di setiap crate adalah *pure Rust* tanpa dependensi ke framework web (`axum`) maupun pustaka persistensi (`sqlx`). Domain hanya mengekspresikan aturan bisnis, invariant, state machine, dan domain event.
2. **Strict Tri-Model Separation**: Pemisahan tegas antara **Domain Entity** (enkapsulasi aturan bisnis), **Persistence Model** (`sqlx::FromRow` representasi tabel PostgreSQL), dan **Wire API DTO** (serialisasi JSON Serde, zero-copy `Cow<'a, str>`). Dilarang keras memakai model persistensi sebagai DTO API atau Domain Entity.
3. **Decoupled Autonomous Bounded Contexts**: Setiap crate domain (`crates/domains/<context>`) tidak boleh mengimpor modul internal dari domain tetangga. Komunikasi lintas konteks dilakukan secara asinkron via `DomainEvent` atau sinkron via scalar identifier (`UUIDv7`) pada lapisan aplikasi.
4. **Zero-Allocation Hot Paths & Compile-Time Safety**: Mengoptimalkan performa hot route (P99 latency $\le 5\text{ms}$, alokasi memori $\le 256\text{MB}$) dengan menghindari kloning string yang tidak perlu, memanfaatkan memory pool, dan menggunakan `thiserror` yang dipetakan langsung ke RFC 7807 Problem Details.
5. **Quality-Gated Generation**: Setiap fase dan task memiliki kriteria penerimaan (*Acceptance Criteria*) serta uji kendali mutu (*QC Verification Suite*) otomatis yang wajib berstatus **PASS** sebelum melangkah ke task berikutnya.

---

## 2. Strategic Implementation Roadmap & Dependency Graph

Implementasi backend dipecah menjadi **9 Fase Terstruktur (Phase 0 hingga Phase 8)** yang dirancang mengikuti grafik dependensi alami sistem, mulai dari infrastruktur bersama, modul identitas, modul data master, hingga alur inti konveksi (Ordering $\rightarrow$ Billing $\rightarrow$ Production $\rightarrow$ QC $\rightarrow$ Fulfillment).

```mermaid
graph TD
    subgraph Foundation["Phase 0: Workspace & Foundation"]
        P0["Phase 0: Workspace Setup & Shared Crate<br/>(`crates/shared`, Migrations, Test Harness)"]
    end

    subgraph Security_Master["Phase 1 & 2: Security & Master Contexts"]
        P1["Phase 1: IAM Bounded Context<br/>(Auth, JWT, Argon2id, RBAC)"]
        P2A["Phase 2A: CRM Bounded Context<br/>(Customers, PII Encrypt, Blind Index)"]
        P2B["Phase 2B: Supporting Context<br/>(Audit Logs, Idempotency, Notifications)"]
    end

    subgraph Core_Flow["Phase 3 to 7: Core Garment Manufacturing Lifecycle"]
        P3["Phase 3: Ordering Bounded Context<br/>(Sales Orders, Size Matrix, Order Number Engine)"]
        P4["Phase 4: Billing Bounded Context<br/>(Invoices, 50% DP Gate, Payments, Verification)"]
        P5["Phase 5: Production Floor Context<br/>(SPK Work Orders, Cutting/Sewing/Finishing FSM)"]
        P6["Phase 6: Quality Control Context<br/>(Inspections, Defects, Rework Loop, Scrap)"]
        P7["Phase 7: Fulfillment & Logistics Context<br/>(Packing Slips, Waybill Tracking, Dispatch)"]
    end

    subgraph Server_Integration["Phase 8: Composition & Hardening"]
        P8["Phase 8: Composition Root (`crates/server`),<br/>Global Middleware, E2E Scenarios, & Hardening"]
    end

    P0 --> P1
    P0 --> P2A
    P0 --> P2B
    P1 --> P3
    P2A --> P3
    P2B --> P3
    P3 --> P4
    P4 --> P5
    P5 --> P6
    P6 --> P7
    P7 --> P8
    P4 -.->|"DP 50% Payment Verified Gate"| P5
    P6 -.->|"Rework Loop (Failure)"| P5
    P6 -.->|"Passed Gate"| P7
    P4 -.->|"Full Payment Gate"| P7
```

### 2.1 Ringkasan Fase Eksekusi

| Fase | Nama Fase | Fokus Implementasi | Artefak Utama | Estimasi Task |
|:---:|:---|:---|:---|:---:|
| **Phase 0** | **Workspace & Shared Foundation** | Inisialisasi virtual workspace Cargo, `crates/shared`, database pool, domain events bus, error RFC 7807, types, migrator. | `Cargo.toml`, `crates/shared/*`, runner migrasi | TASK-001 s/d TASK-005 |
| **Phase 1** | **IAM Bounded Context** | Autentikasi user, hash password Argon2id, token JWT, role-based access control, session revocation, extraction IP aman. | `crates/domains/iam/*` | TASK-101 s/d TASK-105 |
| **Phase 2** | **CRM & Supporting Contexts** | Master pelanggan, enkripsi PII (AES-GCM), HMAC blind index, immutable audit log, idempotency key store, notifikasi. | `crates/domains/crm/*`, `crates/domains/supporting/*` | TASK-201 s/d TASK-206 |
| **Phase 3** | **Ordering Bounded Context** | Intake order konveksi, generator nomor order Base-36 (`base36({YYYYMMDD}{2digit_seq}{5digit_random})`), size matrix breakdown, approval desain, state machine order. | `crates/domains/ordering/*` | TASK-301 s/d TASK-307 |
| **Phase 4** | **Billing Bounded Context** | Invoice DP/Pelunasan, pencatatan pembayaran & upload bukti, verifikasi manual, aturan mutlak DP 50%, pembukuan mutasi. | `crates/domains/billing/*` | TASK-401 s/d TASK-407 |
| **Phase 5** | **Production Floor Context** | Surat Perintah Kerja (SPK), FSM tahapan lantai potong/jahit/finishing, penugasan operator, pencatatan kendala (issue). | `crates/domains/production/*` | TASK-501 s/d TASK-507 |
| **Phase 6** | **Quality Control (QC) Context** | Inspeksi kualitas, check item, logging cacat (kritis/mayor/minor), disposisi pass/rework/scrap, dispatch loop perbaikan. | `crates/domains/qc/*` | TASK-601 s/d TASK-606 |
| **Phase 7** | **Fulfillment & Logistics Context** | Pembuatan packing slip, seleksi kurir, integrasi nomor resi (waybill), dispatching, konfirmasi serah terima/selesai. | `crates/domains/fulfillment/*` | TASK-701 s/d TASK-706 |
| **Phase 8** | **Composition Root & E2E Hardening** | `crates/server`, Axum router assembly, rate limiter, graceful shutdown, uji end-to-end multi-konteks, benchmark P99. | `crates/server/*`, E2E test suite | TASK-801 s/d TASK-806 |

---

## 3. Standard Operating Procedure (SOP) Arsitektur & Layering

Setiap kali agent atau engineer mengimplementasikan task di dalam domain crate (`crates/domains/<context>/`), struktur 4 lapisan wajib diterapkan secara konsisten:

```
backend/domains/<context>/
├── Cargo.toml
└── src/
    ├── lib.rs                                 # Eksposisi public API crate & router builder
    ├── domain/                                # LAYER 1: PURE DOMAIN (Zero external deps)
    │   ├── mod.rs
    │   ├── entities/                          # Aggregate Root & Entities (private fields, business methods)
    │   ├── value_objects/                     # Validated Immutable Value Objects (Money, Email, dll.)
    │   ├── events/                            # Domain Event types yang diemisikan aggregate
    │   ├── errors.rs                          # Domain-specific errors (enum DomainError)
    │   └── repositories.rs                    # Repository Port Traits (async trait interface)
    │
    ├── application/                           # LAYER 2: APPLICATION & USE CASES
    │   ├── mod.rs
    │   ├── commands/                          # Command structs & handlers (Mutasi state)
    │   ├── queries/                           # Query structs & handlers (Read/Proyeksi)
    │   ├── dto/                               # Internal DTOs & Use Case inputs/outputs
    │   └── ports/                             # Outbound port traits (EventPublisher, Clock, Ciphers)
    │
    ├── infrastructure/                        # LAYER 3: PERSISTENCE & ADAPTERS
    │   ├── mod.rs
    │   ├── models/                            # Relational Database Models (sqlx::FromRow 1:1 schema)
    │   ├── mappers/                           # Explicit Mapper (to_domain, from_domain)
    │   └── repositories/                      # SQLx PostgreSQL Repository implementations
    │
    └── presentation/                          # LAYER 4: TRANSPORT & WIRE ADAPTERS
        ├── mod.rs
        ├── routes.rs                          # Axum Router mounting untuk sub-modul ini
        ├── handlers/                          # Axum HTTP Request Handlers (extract params, invoke use cases)
        └── dto/                               # Inbound Request DTOs (Serde, Validator) & Outbound JSON Views
```

### 3.1 Aturan Emas Pemisahan Model (*Tri-Model Invariant*)

```mermaid
flowchart TD
    subgraph Wire_Layer["Layer 4: Presentation"]
        DTO["API Request/Response DTO<br/>(Serde, Validator, Cow<'a, str>)"]
    end

    subgraph App_Layer["Layer 2: Application"]
        Cmd["Command / Query DTO"]
    end

    subgraph Domain_Layer["Layer 1: Domain"]
        Entity["Domain Aggregate Root<br/>(Private State, Mutators, Invariant Checks)"]
    end

    subgraph Infra_Layer["Layer 3: Infrastructure"]
        DBRow["SQLx Persistence Model<br/>(Exact PostgreSQL Columns, Primitive Types)"]
    end

    DTO -->|Validation & Conversion| Cmd
    Cmd -->|Invokes Business Method| Entity
    Entity -->|Emits Domain Events| App_Layer
    Entity <-->|Explicit Mapper| DBRow
```

- **Domain Entity**: Tidak boleh memiliki atribut `pub` terbuka. Modifikasi state hanya melalui method bisnis (contoh: `order.confirm()`, `job.advance_stage()`). Method mengembalikan `Result<Vec<DomainEvent>, DomainError>`.
- **Persistence Model**: Hanya boleh dipanggil oleh lapisan infrastruktur. Menggunakan tipe data primitif PostgreSQL (`Uuid`, `i64`, `String`, `Option<DateTime<Utc>>`).
- **Wire DTO**: Bertanggung jawab atas deserialisasi JSON, validasi sintaksis input (`validator`), dan serialisasi response sesuai standar `005-api-contract.md`.

---

## 4. Detailed Work Breakdown Structure (WBS) & Task Catalog

Berikut adalah katalog tugas granular terperinci dari Phase 0 hingga Phase 8. Setiap tugas memiliki kode unik, prasyarat, komponen target, dan checklist verifikasi.

---

### Phase 0: Virtual Workspace, Shared Foundation & Test Infrastructure

| Task ID | Nama Tugas | Prasyarat | Target Crate / Direktori | Deskripsi & Ruang Lingkup | Kriteria Keberhasilan (Definition of Done) |
|:---|:---|:---:|:---|:---|:---|
| **TASK-001** | **Root Cargo Workspace & Dependencies Setup** | - | `/`, `Cargo.toml`, `Cargo.lock` | Inisialisasi virtual workspace Cargo yang memuat konfigurasi profile rilis (`opt-level = 3`, `lto = "fat"`, `codegen-units = 1`, `panic = "abort"`), deklarasi dependensi terpusat (*workspace dependencies*) untuk Axum 0.8+, Tokio, SQLx, Serde, UUIDv7, Tracing, Argon2, Validator, Mimalloc. | `cargo check` berhasil mendeteksi seluruh workspace tanpa konflik dependensi. |
| **TASK-002** | **Zero-Cost Shared Foundation Crate (`crates/shared`)** | TASK-001 | `crates/shared/src/` | Bangun primitive domain-agnostik: <br>1. `types`: `Money` (i64 minor units rupiah), `PageRequest`, `PageResponse`, `CursorRequest`, `OrderNumberValue`.<br>2. `error`: `AppError`, `DomainError`, builder RFC 7807 problem details dengan field `code`, `title`, `status`, `detail`, `instance`.<br>3. `events`: Trait `DomainEvent`, struktur `EventMetadata` (event_id UUIDv7, timestamp, correlation_id), in-memory event publisher interface. | Seluruh tipe lolos unit test (`cargo test -p shared`), error RFC 7807 serialisasi valid ke JSON. |
| **TASK-003** | **Database Abstraction & Multi-Schema Connection Pool** | TASK-002 | `crates/shared/src/database/` | Buat wrapper `DbPool` (`sqlx::PgPool`) dengan tuning pool (min 5, max 50 koneksi), timeout akuisisi 5 detik, listener notifikasi Postgres, dan helper unit-of-work/transaksional (`run_in_transaction`). | Helper transaksi dapat melakukan commit dan otomatis rollback saat error. |
| **TASK-004** | **Cryptographic & Security Utilities** | TASK-002 | `crates/shared/src/security/` | Implementasikan enkripsi simetris data-at-rest (AES-256-GCM) untuk perlindungan PII, HMAC-SHA256 hasher untuk Blind Indexing pencarian cepat, serta utilitas ekstraksi aman Client IP dari reverse proxy terpercaya (mengatasi celah GAP-02 pada 009-QA). | Enkripsi-dekripsi roundtrip sukses; blind index konsisten dan deterministik; IP tidak dapat dipalsukan klien. |
| **TASK-005** | **Database Migration Automation & Test Harness** | TASK-003 | `crates/shared/src/testing/`, `migrations/` | Siapkan test harness otomatis yang mengeksekusi script SQL migrasi (`00001_initial_schemas.sql` dan `00002_idempotency_and_indexes.sql`) pada database uji (isolated schema/Postgres container) dan helper test HTTP client. | Migrasi database tereksekusi tanpa galat pada database bersih. |

---

### Phase 1: Identity & Access Management (`iam`) Bounded Context

| Task ID | Nama Tugas | Prasyarat | Target Crate / Direktori | Deskripsi & Ruang Lingkup | Kriteria Keberhasilan (Definition of Done) |
|:---|:---|:---:|:---|:---|:---|
| **TASK-101** | **IAM Domain Models & Role Entities** | TASK-002 | `crates/domains/iam/src/domain/` | Bangun entity `User`, value object `UserRole` (`owner`, `admin`, `cutting_operator`, `sewing_operator`, `finishing_operator`, `qc_inspector`), `Username`, `HashedPassword`, FSM status user (`active`, `suspended`, `inactive`), dan port `UserRepository`. | Unit test: transisi status user valid, pembuatan entitas memverifikasi format username & role. |
| **TASK-102** | **Password Hashing (Argon2id) & JWT Service** | TASK-101, TASK-004 | `crates/domains/iam/src/infrastructure/` | Implementasikan adapter hash password Argon2id v19 (memory cost 64MB, iterations 3, parallelism 4). Buat generator & verifikator token JWT (Access Token 15 menit, Refresh Token 7 hari dengan UUID token ID dan token rotation). | Password berhasil di-hash dan diverifikasi; klaim JWT tervalidasi dan kadaluarsa tepat waktu. |
| **TASK-103** | **IAM SQLx Persistence & User Repository** | TASK-101, TASK-003 | `crates/domains/iam/src/infrastructure/` | Buat model persistensi `UserRow`, `RefreshTokenRow`, explicit mapper, dan implementasi SQLx repository yang menargetkan skema `iam.users` dan `iam.refresh_tokens`. | Uji integrasi database: CRUD user, update last_login, simpan dan revocasi refresh token berjalan transaksional. |
| **TASK-104** | **IAM Use Cases & Application Handlers** | TASK-102, TASK-103 | `crates/domains/iam/src/application/` | Buat command handlers: `LoginCommand`, `RefreshTokenCommand`, `LogoutCommand`, `CreateUserCommand`, `UpdatePasswordCommand`, dan query `GetUserProfileQuery`. Masukkan perbaikan GAP-08 (endpoint reset password oleh Owner). | Use case mengembalikan DTO yang benar dan mengemisikan audit event saat login berhasil/gagal. |
| **TASK-105** | **IAM Presentation Handlers & RBAC Middleware** | TASK-104 | `crates/domains/iam/src/presentation/` | Implementasikan endpoint Axum: `POST /api/v1/iam/login`, `POST /api/v1/iam/refresh`, `POST /api/v1/iam/logout`, `GET /api/v1/iam/me`, `POST /api/v1/iam/users`, `PUT /api/v1/iam/me/password`. Buat extractor `AuthenticatedUser` dan middleware otorisasi berbasis role. | HTTP Contract Test sesuai spesifikasi `005-api-contract.md`; unauthorized access ditolak dengan status 401/403. |

---

### Phase 2: CRM & Supporting Bounded Contexts

| Task ID | Nama Tugas | Prasyarat | Target Crate / Direktori | Deskripsi & Ruang Lingkup | Kriteria Keberhasilan (Definition of Done) |
|:---|:---|:---:|:---|:---|:---|
| **TASK-201** | **CRM Domain Entities & PII Security** | TASK-002, TASK-004 | `crates/domains/crm/src/domain/` | Bangun entity `Customer`, `CustomerContact`, value object `CustomerStatus` (`active`, `blacklisted`), `TaxId`, kalkulator limit kredit dinamis (solusi GAP-09), serta repository port `CustomerRepository`. | Unit test: customer tidak dapat dibuat dengan data kontak kosong, komputasi status kredit sesuai batasan piutang. |
| **TASK-202** | **CRM Persistence dengan Enkripsi AES-GCM & Blind Index** | TASK-201, TASK-003 | `crates/domains/crm/src/infrastructure/` | Implementasikan `CustomerRow` untuk tabel `crm.customers`. Field `phone` dan `email` wajib dienkripsi sebelum disimpan ke DB dan didekripsi saat dibaca. Simpan hash blind index untuk query pencarian exact-match. | Data mentah di database terenkripsi (ciphertext); pencarian customer via nomor telepon menggunakan blind index berhasil cepat. |
| **TASK-203** | **CRM Use Cases & Presentation API Handlers** | TASK-202 | `crates/domains/crm/src/` | Bangun use case dan router Axum untuk `POST /api/v1/crm/customers`, `GET /api/v1/crm/customers` (dengan pencarian blind index & pagination), `GET /api/v1/crm/customers/{id}`, `PUT /api/v1/crm/customers/{id}`, dan manajemen kontak. | API Contract test: skema response 100% cocok dengan `005-api-contract.md`, IDOR terlindungi (API-05). |
| **TASK-204** | **Supporting Context: Immutable Audit Log Engine** | TASK-002, TASK-003 | `crates/domains/supporting/src/audit/` | Implementasikan entitas dan repository `supporting.audit_logs`. Consumer background Tokio yang mendengarkan `DomainEvent` dari channel broadcast dan menyimpannya secara asinkron tanpa memblokir request pengguna. | Audit log tersimpan rapi mencakup user_id, action, context, payload diff, IP address aman. |
| **TASK-205** | **Supporting Context: Idempotency Key Middleware** | TASK-002, TASK-003 | `crates/domains/supporting/src/idempotency/` | Bangun middleware idempotensi Axum menggunakan tabel `supporting.idempotency_keys` (solusi API-02). Memvalidasi header `Idempotency-Key: <UUIDv7>`, mencocokkan hash payload request, dan me-replay response JSON yang dicache jika request berulang. | Replay request identik menghasilkan response yang sama persis tanpa mutasi database ganda. |
| **TASK-206** | **Supporting Context: Notification Engine & SSE/WebSocket Hub** | TASK-002 | `crates/domains/supporting/src/notifications/` | Bangun model `supporting.notifications`, repositori penyimpanan notifikasi, dan handler pengiriman notifikasi internal ke user/role tertentu saat terjadi event penting (contoh: DP verified, QC rework). | Notifikasi tersimpan dan dapat diambil via endpoint `GET /api/v1/supporting/notifications`. |

---

### Phase 3: Sales & Ordering (`ordering`) Bounded Context

| Task ID | Nama Tugas | Prasyarat | Target Crate / Direktori | Deskripsi & Ruang Lingkup | Kriteria Keberhasilan (Definition of Done) |
|:---|:---|:---:|:---|:---|:---|
| **TASK-301** | **Ordering Domain Aggregate & State Machine FSM** | TASK-002 | `crates/domains/ordering/src/domain/` | Bangun Aggregate Root `Order`, entity `OrderItem`, `SizeMatrixItem` (XS, S, M, L, XL, XXL, Custom), `OrderDesign`. Implementasikan FSM: `draft` $\rightarrow$ `confirmed` $\rightarrow$ `in_production` $\rightarrow$ `completed` / `cancelled`. Enkapsulasi seluruh transisi status. | Unit test FSM: order draft tanpa item gagal di-confirm; transisi ilegal ditolak; emisi event `ord.order_confirmed`. |
| **TASK-302** | **Deterministic Base-36 Order & SPK Number Engine** | TASK-003 | `crates/domains/ordering/src/infrastructure/sequence/` | Implementasikan engine penghasil nomor order & SPK Base-36 sesuai `004a-order-number-spec.md` (`base36({YYYYMMDD}{2digit_seq}{5digit_random})` sepanjang 10 karakter `[0-9A-Z]{10}`). Alur: ambil `YYYYMMDD`, set `seq = 01`, generate random 5 digit (`00000..99999`), kalkulasi $N$, konversi ke Base-36. Jika nomor sudah ada di DB, sequence 2 digit bertambah (`seq = seq + 1`) dan generate ulang hingga unik. | Uji keunikan & collision: jika terjadi duplikasi nomor di DB, sequence otomatis bertambah (+1) dan menghasilkan nomor Base-36 10 karakter unik. |
| **TASK-303** | **Design Approval Workflow & Direct Pre-Upload Support** | TASK-002 | `crates/domains/ordering/src/domain/design/` | Sediakan logika approval desain (`pending` $\rightarrow$ `approved` / `rejected`), integrasi file upload pre-signed/direct upload storage abstraction (solusi GAP-04), dan validasi ekstensi biner file mockup (PDF, AI, PNG, CDR). | Desain yang ditolak mewajibkan catatan revisi; file desain tervalidasi path dan metadata-nya. |
| **TASK-304** | **Ordering SQLx Persistence Models & Mappers** | TASK-301, TASK-302 | `crates/domains/ordering/src/infrastructure/` | Bangun `OrderRow`, `OrderItemRow`, `SizeMatrixRow`, `OrderDesignRow`, dan `OrderRepository` transaksional pada skema `ordering.*`. Menyimpan agregat order secara utuh dalam satu transaksi database PostgreSQL. | Integrasi database: simpan order lengkap beserta relasi nested size matrix dan desain berhasil atomik. |
| **TASK-305** | **Ordering Application Commands & Query Services** | TASK-304 | `crates/domains/ordering/src/application/` | Implementasikan command: `CreateOrderCommand`, `ConfirmOrderCommand`, `CancelOrderCommand`, `SubmitDesignCommand`, `ApproveDesignCommand`. Query: `GetOrderDetailQuery`, `ListOrdersQuery` (dengan filter status, tanggal, customer, dan cursor/keyset pagination). | Use cases mengorkestrasi sequence generator, repository, dan mengemisikan domain event terstandarisasi. |
| **TASK-306** | **Ordering Presentation Handlers & Route Mounting** | TASK-305 | `crates/domains/ordering/src/presentation/` | Bangun controller Axum: `POST /api/v1/ordering/orders`, `GET /api/v1/ordering/orders`, `GET /api/v1/ordering/orders/{id}`, `POST /api/v1/ordering/orders/{id}/confirmations`, `POST /api/v1/ordering/orders/{id}/cancellations`, `POST /api/v1/ordering/orders/{id}/designs`. Wajibkan `Idempotency-Key`. | Kontrak API 100% cocok dengan `005-api-contract.md`; validasi payload Serde ketat. |
| **TASK-307** | **Domain Event Handlers: Order Confirmed Integration** | TASK-305, TASK-002 | `crates/domains/ordering/src/events/` | Buat event dispatcher saat `ord.order_confirmed` terbit, yang menyiarkan metadata order agar dapat dikonsumsi oleh Billing Context untuk mencetak Down Payment Invoice. | Event payload terverifikasi serialisasinya ke JSON standar. |

---

### Phase 4: Billing & Financial (`billing`) Bounded Context

| Task ID | Nama Tugas | Prasyarat | Target Crate / Direktori | Deskripsi & Ruang Lingkup | Kriteria Keberhasilan (Definition of Done) |
|:---|:---|:---:|:---|:---|:---|
| **TASK-401** | **Billing Domain Entities & The 50% Down Payment Rule** | TASK-002 | `crates/domains/billing/src/domain/` | Bangun Aggregate Root `Invoice`, entity `Payment`, `LedgerEntry`. Terapkan aturan mutlak konveksi: `InvoiceType::DownPayment` minimal $\ge 50\%$ dari nilai total pesanan. Transisi status invoice: `draft` $\rightarrow$ `issued` $\rightarrow$ `partially_paid` $\rightarrow$ `paid` $\rightarrow$ `void`. | Unit test: pembayaran DP di bawah $50\%$ ditolak kecuali ada flag `OwnerOverride`; invariant kalkulasi balance selalu tepat. |
| **TASK-402** | **Payment Verification Invariant & Anti-Fraud Engine** | TASK-401 | `crates/domains/billing/src/domain/verification/` | Terapkan resolusi GAP-01: rilis ke produksi hanya boleh terjadi saat status pembayaran berubah menjadi `verified` oleh Admin/Owner (`bil.payment_verified`), bukan saat baru dicatat (`recorded`). Pembayaran fiktif dicegah. | Pembayaran berstatus `recorded` tidak memicu pelepasan SPK; status `verified` memicu event pelepasan produksi. |
| **TASK-403** | **Billing SQLx Persistence Models & Repository** | TASK-401, TASK-003 | `crates/domains/billing/src/infrastructure/` | Bangun model `InvoiceRow`, `PaymentRow`, `LedgerRow` untuk tabel `billing.*`. Implementasikan repository dengan lock optimistik (`version`) atau row-level locking (`FOR UPDATE`) untuk mencegah *double payment recording*. | Transaksi pembayaran ganda secara bersamaan (*race condition*) dicegah oleh database locking. |
| **TASK-404** | **Payment Proof Attachment & Direct Upload Handler** | TASK-004 | `crates/domains/billing/src/infrastructure/storage/` | Sediakan handler validasi dan penyimpanan bukti transfer mutasi bank (PDF, JPG, PNG) dengan pembatasan ukuran file maksimal 5MB dan hashing berkas bukti pembayaran. | Berkas bukti transfer tersimpan dengan nama acak aman dan path dicatat di `billing.payments`. |
| **TASK-405** | **Billing Application Commands & Use Cases** | TASK-402, TASK-403 | `crates/domains/billing/src/application/` | Bangun use case: `CreateInvoiceFromOrderCommand`, `RecordPaymentCommand`, `VerifyPaymentCommand`, `VoidPaymentCommand`, `GetOrderBillingSummaryQuery`. Menghasilkan ledger mutasi keuangan secara berpasangan (*double-entry balancing*). | Transaksi keuangan tercatat di ledger debit/kredit; mutasi tidak dapat dihapus (*append-only*). |
| **TASK-406** | **Billing Presentation Endpoints & Financial Idempotency** | TASK-405, TASK-205 | `crates/domains/billing/src/presentation/` | Implementasikan endpoint: `GET /api/v1/billing/invoices/{id}`, `POST /api/v1/billing/payments`, `POST /api/v1/billing/payments/{id}/verifications`, `POST /api/v1/billing/payments/{id}/voids`. Wajibkan `Idempotency-Key` pada seluruh pembayaran. | HTTP test: double submit request dengan key yang sama tidak membuat record pembayaran ganda. |
| **TASK-407** | **Integration Event Listener: Rilis Otomatis ke Produksi** | TASK-405, TASK-307 | `crates/domains/billing/src/events/` | Bangun event listener yang mendengarkan `bil.payment_verified`. Jika total verified payment $\ge 50\%$, sistem mengemisikan event `bil.dp_satisfied` yang diterima oleh Production Context untuk membuka gembok pembuatan SPK. | Simulasi event flow: pembayaran diverifikasi $\rightarrow$ event `bil.dp_satisfied` terbit dengan payload benar. |

---

### Phase 5: Production Floor (`production`) Bounded Context

| Task ID | Nama Tugas | Prasyarat | Target Crate / Direktori | Deskripsi & Ruang Lingkup | Kriteria Keberhasilan (Definition of Done) |
|:---|:---|:---:|:---|:---|:---|
| **TASK-501** | **Production Job Aggregate Root & Stage State Machine** | TASK-002 | `crates/domains/production/src/domain/` | Bangun Aggregate Root `ProductionJob` (Surat Perintah Kerja), entity `StageProgress`, `OperatorAssignment`, `ProductionIssue`. Tahapan wajib sekuensial: `cutting` $\rightarrow$ `sewing` $\rightarrow$ `finishing`. Status stage: `pending` $\rightarrow$ `in_progress` $\rightarrow$ `completed` (atau `paused`). | Unit test FSM: dilarang melompat langsung dari cutting ke finishing; sewing hanya bisa dimulai jika cutting selesai. |
| **TASK-502** | **Production Floor Invariant: Gembok Pembayaran DP 50%** | TASK-501, TASK-401 | `crates/domains/production/src/domain/guards/` | Enkapsulasi invariant bahwa `ProductionJob` tidak boleh bertransisi ke `in_progress` jika status DP belum terpenuhi (`is_dp_satisfied == false`), kecuali ada `OwnerBypassAuthorization` tercatat. | Unit test: operator gagal memulai cutting jika order belum DP $50\%$; pesan error RFC 7807 `ERR_INSUFFICIENT_DP`. |
| **TASK-503** | **Production SQLx Models & Repository** | TASK-501, TASK-003 | `crates/domains/production/src/infrastructure/` | Bangun `ProductionRow`, `StageProgressRow`, `ProductionIssueRow` pada skema `production.*`. Manfaatkan indeks komposit parsial `idx_prd_floor_active_stage` untuk antrean tugas operator lantai produksi. | Uji performa query: pengambilan daftar antrean operator lantai potong sangat cepat ($< 2\text{ms}$). |
| **TASK-504** | **Operator Assignment & Shift Work Logging** | TASK-501 | `crates/domains/production/src/domain/assignment/` | Implementasikan penugasan operator per stage (contoh: user dengan role `cutting_operator` ke stage cutting), pencatatan output potongan (kuantiti actual vs kuantiti target size matrix). | Operator hanya bisa mengambil tugas sesuai role-nya; selisih kuantiti potongan tercatat rapi. |
| **TASK-505** | **Issue Flagging & Production Pause Workflow** | TASK-501 | `crates/domains/production/src/application/` | Buat alur pelaporan kendala produksi (`POST /production/jobs/{id}/issues`): mesin rusak, kain cacat, benang habis. Status stage otomatis berubah menjadi `paused` dan notifikasi terkirim ke Supervisor/Admin. | Stage yang mengalami issue tidak dapat di-advance ke stage berikutnya sampai issue berstatus `resolved`. |
| **TASK-506** | **Production Presentation Handlers & Tactile Mobile API** | TASK-503, TASK-505 | `crates/domains/production/src/presentation/` | Bangun endpoint Axum: `GET /api/v1/production/jobs`, `GET /api/v1/production/jobs/{id}`, `POST /api/v1/production/jobs/{id}/stage-advancements`, `POST /api/v1/production/jobs/{id}/issues`, `POST /api/v1/production/jobs/{id}/issue-resolutions`. | Response payload ringkas dan dioptimasi untuk konsumsi UI mobile/tablet operator konveksi. |
| **TASK-507** | **Event Integration: Handoff ke Quality Control** | TASK-506 | `crates/domains/production/src/events/` | Ketika tahapan `finishing` berhasil diselesaikan (`completed`), Aggregate Root mengemisikan event `prd.job_ready_for_qc` yang membawa ringkasan kuantiti akhir dan nomor order. | Event `prd.job_ready_for_qc` tertrigger dan siap dikonsumsi oleh QC Context. |

---

### Phase 6: Quality Control (`qc`) Bounded Context

| Task ID | Nama Tugas | Prasyarat | Target Crate / Direktori | Deskripsi & Ruang Lingkup | Kriteria Keberhasilan (Definition of Done) |
|:---|:---|:---:|:---|:---|:---|
| **TASK-601** | **QC Inspection Aggregate Root & Defect Taxonomy** | TASK-002 | `crates/domains/qc/src/domain/` | Bangun Aggregate `QcInspection`, entity `QcDefectItem`. Taksonomi cacat terstandarisasi: kriteria `stitching`, `sizing`, `cleanliness`, `fabric_flaw`, `color_shade`. Tingkat keparahan: `minor`, `major`, `critical`. Disposisi: `passed`, `rework`, `scrap`. | Unit test: inspeksi dengan cacat tingkat `critical` otomatis menolak disposisi `passed`. |
| **TASK-602** | **Rework Loop FSM & Scrap Sub-Job Generator** | TASK-601 | `crates/domains/qc/src/domain/rework/` | Terapkan resolusi GAP-05: Jika disposisi adalah `rework`, sistem membuat instruksi perbaikan dan mengembalikan job ke stage spesifik (`sewing`/`finishing`) serta menaikkan counter `rework_count`. Jika `scrap`, catat kerugian material dan trigger approval Owner. | Siklus perbaikan terekam; riwayat inspeksi sebelumnya tidak tertimpa (*audit trail history* utuh). |
| **TASK-603** | **QC SQLx Persistence Models & Repository** | TASK-601, TASK-003 | `crates/domains/qc/src/infrastructure/` | Bangun model `QcInspectionRow`, `QcDefectItemRow` pada skema `qc.*`. Menyimpan relasi nested item cacat dan foto bukti cacat secara atomik. | Penyimpanan data inspeksi dan daftar cacat berhasil dengan integritas referensial terjaga. |
| **TASK-604** | **QC Application Use Cases & Defect Photo Upload** | TASK-603, TASK-004 | `crates/domains/qc/src/application/` | Buat use cases: `CreateInspectionCommand`, `LogDefectsCommand`, `FinalizeInspectionCommand`, `GetOrderQcHistoryQuery`. Sediakan penyimpanan foto cacat dengan kompresi metadata. | Use cases mengecek apakah inspector memiliki role `qc_inspector` atau `owner`. |
| **TASK-605** | **QC Presentation Handlers & Route Mounting** | TASK-604 | `crates/domains/qc/src/presentation/` | Implementasikan endpoint: `POST /api/v1/qc/inspections`, `GET /api/v1/qc/inspections/{id}`, `POST /api/v1/qc/inspections/{id}/defects`, `POST /api/v1/qc/inspections/{id}/decisions`. | API Contract test: validasi input enum disposisi dan defect list sesuai standar kontrak. |
| **TASK-606** | **QC Event Dispatcher: Gembok Kelulusan ke Fulfillment** | TASK-605 | `crates/domains/qc/src/events/` | Emisikan event `qc.check_completed`. Jika hasil `passed`, payload memuat izin pengemasan barang untuk Fulfillment Context. Jika `rework`, kirim event alert balik ke Production Floor. | Barang tidak dapat dipacking jika belum ada event `qc.check_completed` dengan status `passed`. |

---

### Phase 7: Fulfillment & Logistics (`fulfillment`) Bounded Context

| Task ID | Nama Tugas | Prasyarat | Target Crate / Direktori | Deskripsi & Ruang Lingkup | Kriteria Keberhasilan (Definition of Done) |
|:---|:---|:---:|:---|:---|:---|
| **TASK-701** | **Fulfillment Aggregate Root & Packing List Entities** | TASK-002 | `crates/domains/fulfillment/src/domain/` | Bangun Aggregate `Shipment`, entity `Package`, `PackingItem`. Mode logistik: `courier` (JNE, J&T, SiCepat), `internal_delivery`, `customer_pickup`. Status pengiriman: `packing` $\rightarrow$ `ready_for_pickup` $\rightarrow$ `dispatched` $\rightarrow$ `delivered`. | Unit test: berat paket $> 0$, dimensi paket (P $\times$ L $\times$ T) divalidasi, nomor resi wajib diisi jika mode `courier`. |
| **TASK-702** | **Fulfillment Invariant: Gembok Pelunasan Pembayaran (100%)** | TASK-701, TASK-401 | `crates/domains/fulfillment/src/domain/guards/` | Terapkan aturan bisnis konveksi: barang tidak boleh di-dispatch (`dispatched`) jika sisa tagihan belum lunas ($100\%$ terverifikasi), kecuali terdapat `OwnerCreditOverride` (solusi GAP-09). | Dispatch ditolak sistem jika ada outstanding balance; pesan error RFC 7807 `ERR_PAYMENT_UNSETTLED`. |
| **TASK-703** | **Fulfillment SQLx Persistence Models & Repository** | TASK-701, TASK-003 | `crates/domains/fulfillment/src/infrastructure/` | Bangun model `ShipmentRow`, `PackageRow`, `PackingItemRow` pada skema `fulfillment.*`. Relasi foreign key ke `ordering.orders(id)` dan `qc.inspections(id)`. | Integrasi persistensi: data packing slip dan airway bill tersimpan atomik. |
| **TASK-704** | **Waybill (Resi) Tracking & Application Use Cases** | TASK-703 | `crates/domains/fulfillment/src/application/` | Buat use cases: `CreateShipmentCommand`, `PackItemsCommand`, `DispatchShipmentCommand`, `ConfirmDeliveryCommand`. Generator nomor Surat Jalan / Packing Slip otomatis. | Use case memverifikasi kelaikan QC dan status pelunasan sebelum menandai barang terkirim. |
| **TASK-705** | **Fulfillment Presentation Handlers & Route Mounting** | TASK-704 | `crates/domains/fulfillment/src/presentation/` | Implementasikan endpoint Axum: `POST /api/v1/fulfillment/shipments`, `GET /api/v1/fulfillment/shipments/{id}`, `POST /api/v1/fulfillment/shipments/{id}/dispatches`, `POST /api/v1/fulfillment/shipments/{id}/deliveries`. | Kontrak API fulfillment teruji dan siap dicetak sebagai label pengiriman / packing slip. |
| **TASK-706** | **Event Integration: Penutupan Siklus Order (Order Completed)** | TASK-705, TASK-301 | `crates/domains/fulfillment/src/events/` | Ketika pengiriman terkonfirmasi tiba (`delivered`) atau pesanan diambil di tempat oleh pelanggan, sistem mengemisikan event `flf.shipment_delivered` yang menandai status akhir order menjadi `completed`. | Siklus end-to-end order resmi selesai di seluruh sistem. |

---

### Phase 8: Composition Root (`crates/server`), Middleware & Hardening

| Task ID | Nama Tugas | Prasyarat | Target Crate / Direktori | Deskripsi & Ruang Lingkup | Kriteria Keberhasilan (Definition of Done) |
|:---|:---|:---:|:---|:---|:---|
| **TASK-801** | **Composition Root & Global AppState Assembly** | Phase 1 s/d 7 | `crates/server/src/` | Bangun binary executable `crates/server`: setup `main.rs`, parsing konfigurasi environment (`Config`), inisialisasi `DbPool`, in-memory broadcast channel untuk Domain Events, pendaftaran seluruh router domain ke master router `/api/v1`. | Binary dapat dikompilasi dan berjalan dengan banner inisialisasi lengkap. |
| **TASK-802** | **Production Middleware Pipeline Axum** | TASK-801 | `crates/server/src/middleware/` | Pasang pipeline middleware berurutan: <br>1. Request ID generator (`x-request-id` UUIDv7)<br>2. Tracing & Structured Logging (Tower HTTP)<br>3. Security Headers (CORS, HSTS, X-Content-Type)<br>4. Timeout (30 detik)<br>5. Concurrency & Rate Limiting (Token Bucket per IP)<br>6. Idempotency Key Validator. | Seluruh request melalui pipeline terstandarisasi; response memuat header `x-request-id`. |
| **TASK-803** | **Tokio Graceful Shutdown & Signal Trap** | TASK-801 | `crates/server/src/shutdown.rs` | Implementasikan penanganan sinyal OS (`SIGINT`, `SIGTERM`) dengan Tokio. Tunggu request yang sedang berjalan selesai, flush event bus, dan tutup koneksi database pool secara bersih. | Server mati secara graceful saat menerima Ctrl+C tanpa request terputus di tengah jalan. |
| **TASK-804** | **Cross-Context End-to-End Test Suite** | TASK-801 | `tests/e2e/` | Bangun skenario uji integrasi lengkap tanpa mocking: <br>Login Owner $\rightarrow$ Buat Pelanggan $\rightarrow$ Buat Order Draft $\rightarrow$ Konfirmasi Order $\rightarrow$ Terbitkan Invoice DP $\rightarrow$ Catat Pembayaran $\rightarrow$ Verifikasi Pembayaran $\rightarrow$ Mulai Cutting $\rightarrow$ Lanjut Sewing $\rightarrow$ Selesai Finishing $\rightarrow$ Lolos QC $\rightarrow$ Pelunasan Sisa $\rightarrow$ Dispatch Logistik. | 100% alur konveksi berhasil dieksekusi tanpa intervensi manual; data di 8 skema konsisten. |
| **TASK-805** | **Static Analysis, Security Audit & Linter Enforcement** | TASK-801 | Workspace Root | Eksekusi audit ketat: `cargo fmt --check`, `cargo clippy --workspace --all-targets -- -D warnings`, `cargo audit` (pemeriksaan CVE vulnerabilitas), `cargo deny check`. | Zero warning clippy, zero format error, zero vulnerable crate dependencies. |
| **TASK-806** | **High-RPS Performance Profiling & Memory Leak Verification** | TASK-804 | `benches/` | Lakukan stress testing simulasi beban (k6 / wrk): uji 10.000 request pada hot paths (`GET /orders`, `GET /production/jobs`). Verifikasi P99 latency $\le 5\text{ms}$ dan memory footprint proses $\le 256\text{MB}$. | SLA performa terbukti terpenuhi di lingkungan pengujian. |

---

## 5. Backend Quality Control (QC), Verification & Test Strategy

Untuk menjamin keandalan sistem tingkat industri (*mission-critical reliability*), backend SewERP memberlakukan piramida pengujian otomatis berlapis dengan 4 tingkatan (*testing tiers*):

```
       / \
      /   \     Tier 4: End-to-End Business Scenarios (Full Lifecycle Integration)
     / E2E \    Target: 100% Critical Flow Coverage (Order -> Money -> SPK -> QC -> Dispatch)
    /-------\
   /   API   \   Tier 3: HTTP Contract Tests (Axum Route + Tower Test, RFC 7807 Verification)
  / Contract  \  Target: 100% Endpoints Verified Against 005-api-contract.md
 /-------------\
/  Integration  \ Tier 2: Persistence & SQLx Tests (Real PostgreSQL Container / Isolated DB)
/-----------------\ Target: 100% Repository Queries & Atomic Transaction Guarantees
/     Unit Tests    \ Tier 1: Pure Domain Logic (Entities, Value Objects, Invariants, FSMs)
/---------------------\ Target: 100% FSM Branch Coverage, Zero Framework Dependencies
```

### 5.1 Definisi 4 Tingkat Pengujian (*Testing Tiers*)

#### Tier 1: Pure Domain Unit Tests (Zero External Dependencies)
- **Cakupan**: Seluruh entitas, value object, dan state machine pada `domain/`.
- **Karakteristik**: Eksekusi ultra-cepat ($< 1\text{ms}$ per test), berjalan murni di memori tanpa database atau network.
- **Fokus Pengujian**:
  - Invariant validasi nilai (`Money`, `Email`, `OrderNumber`).
  - Transisi state machine FSM legal dan penolakan tegas transisi ilegal (misal: order `draft` langsung `completed` harus error).
  - Emisi event domain saat state bermutasi.

#### Tier 2: Infrastructure & Persistence Integration Tests
- **Cakupan**: Seluruh repository SQLx pada `infrastructure/repositories/`.
- **Karakteristik**: Berjalan terhadap instance PostgreSQL 16 riil (via dedicated test database dengan transaksi rollback terisolasi).
- **Fokus Pengujian**:
  - Verifikasi query SQL terhadap schema PostgreSQL.
  - Foreign key constraints (`ON DELETE RESTRICT`) dan pencegahan record yatim (*orphaned records*).
  - Database row locking (`SELECT FOR UPDATE`) untuk mencegah race condition pada pencatatan pembayaran dan nomor sequence.
  - Enkripsi AES-GCM roundtrip dan pencarian blind index pada data pelanggan.

#### Tier 3: API & Contract Integration Tests
- **Cakupan**: Seluruh handler Axum pada `presentation/handlers/`.
- **Karakteristik**: Menggunakan `tower::ServiceExt::oneshot` untuk menguji router tanpa membuka port TCP jaringan publik.
- **Fokus Pengujian**:
  - Validasi deserialisasi JSON payload request (field kosong, tipe salah, format invalid).
  - Status code HTTP yang dikembalikan (200, 201, 400, 401, 403, 404, 409, 422).
  - Konsistensi format error envelope RFC 7807 problem details lengkap dengan machine-readable error `code`.
  - Replay idempotency key pada transaksi finansial.

#### Tier 4: End-to-End Business Process Scenarios
- **Cakupan**: Interaksi lintas bounded context dari order masuk hingga pesanan selesai.
- **Karakteristik**: Menguji alur hidup penuh konveksi sesuai skenario operasional riil Indonesia.
- **Skenario Wajib**:
  1. *Happy Path*: Draft $\rightarrow$ Confirm $\rightarrow$ DP 50% Verified $\rightarrow$ Cutting $\rightarrow$ Sewing $\rightarrow$ Finishing $\rightarrow$ QC Passed $\rightarrow$ Full Payment $\rightarrow$ Dispatch $\rightarrow$ Completed.
  2. *Rejection Path*: DP under 50% rejected $\rightarrow$ Production locked.
  3. *Rework Path*: QC found major defect $\rightarrow$ Rework dispatched back to Sewing $\rightarrow$ Sewing re-executed $\rightarrow$ QC re-inspection $\rightarrow$ Passed.
  4. *Double Billing Protection*: Network drop retry $\rightarrow$ Idempotency key catches duplicate $\rightarrow$ Zero double charge.

---

### 5.2 Gerbang Kendali Mutu Mutlak (*The 7 Non-Negotiable Quality Gates*)

Sebelum suatu task atau fase dinyatakan selesai, serangkaian gerbang mutu (*Quality Gates*) berikut wajib divalidasi dan bernilai **PASS**:

| Gate ID | Nama Gerbang | Tools / Perintah Eksekusi | Ambang Batas Lolos (Pass Criteria) |
|:---:|:---|:---|:---|
| **GATE-1** | **Compile & Format Gate** | `cargo check --workspace --all-targets`<br>`cargo fmt --all -- --check` | 0 error kompilasi, 0 perbedaan formatting terhadap rustfmt standar. |
| **GATE-2** | **Strict Linter Gate** | `cargo clippy --workspace --all-targets -- -D warnings` | **Zero warnings**. Dilarang menggunakan `#![allow(...)]` tanpa persetujuan arsitek. |
| **GATE-3** | **Security & Audit Gate** | `cargo audit`<br>`cargo deny check advisories licenses` | 0 vulnerabilitas CVE berkategori Medium/High/Critical pada pustaka pihak ketiga. |
| **GATE-4** | **SQLx Offline Verification** | `cargo sqlx prepare --check --merged` | Seluruh query SQL tervalidasi secara offline terhadap schema migrasi database. |
| **GATE-5** | **Test Suite Coverage Gate** | `cargo test --workspace` | **100% test pass**. Minimal 85% branch coverage pada domain logic (`cargo tarpaulin`). |
| **GATE-6** | **The 7 Invariant Gates** | Unit & Integration Test Assertion | Seluruh 7 aturan bisnis kritis konveksi terbukti terkunci secara programatis. |
| **GATE-7** | **Performance & Footprint Gate** | Benchmark harness / memory profiler | P99 latency $\le 5\text{ms}$ pada rute utama; alokasi memori runtime $\le 256\text{MB}$. |

---

### 5.3 Matriks Verifikasi 7 Invariant Bisnis Konveksi

| Kode Invariant | Deskripsi Aturan Bisnis | Mekanisme Enkapsulasi di Kode | Cara Verifikasi QA / QC |
|:---:|:---|:---|:---|
| **INV-01** | **Format Nomor Order Base-36 & Collision Increment** (`base36({YYYYMMDD}{2digit_seq}{5digit_random})`) | Generator nomor Base-36 10 karakter sesuai `004a-order-number-spec.md`. Jika hasil query exist di DB, lakukan `seq = seq + 1` hingga unik. | Test simulasi collision: mock DB collision, verifikasi generator menaikkan sequence 2-digit (`seq = seq + 1`) dan menghasilkan nomor Base-36 10 karakter unik (contoh: `1ZTI8TUUYR` -> `1ZTI8TVG16`). |
| **INV-02** | **Gembok DP 50% Produksi** (Rilis SPK hanya jika DP verified $\ge 50\%$) | Guard condition pada `ProductionJob::start()` mengecek event `bil.payment_verified` dengan `verified_amount >= total * 0.5`. | Test: coba ubah status job ke `in_progress` saat pembayaran baru berstatus `recorded` atau DP hanya $49\%$ $\rightarrow$ sistem harus mengembalikan error `ERR_INSUFFICIENT_DP`. |
| **INV-03** | **Sekuensial FSM Tahapan Produksi** (`cutting` $\rightarrow$ `sewing` $\rightarrow$ `finishing`) | Enkapsulasi FSM di Aggregate Root `ProductionJob`. State machine menolak transisi jika stage sebelumnya belum `completed`. | Test: coba mulai tahapan `sewing` saat `cutting` masih berstatus `in_progress` $\rightarrow$ sistem harus menolak dengan `ERR_INVALID_STAGE_SEQUENCE`. |
| **INV-04** | **Gembok QC Sebelum Logistik** (Barang tidak boleh dipacking tanpa kelulusan QC) | Guard condition pada `Shipment::create_package()` memverifikasi `qc_status == QcStatus::Passed`. | Test: coba buat packing slip untuk order yang belum diinspeksi QC atau berstatus `rework` $\rightarrow$ sistem harus menolak dengan `ERR_QC_GATE_LOCKED`. |
| **INV-05** | **Gembok Pelunasan Sebelum Dispatch** (Barang tidak boleh dikirim tanpa lunas $100\%$) | Guard condition pada `Shipment::dispatch()` memverifikasi saldo tagihan $= 0$, kecuali terdapat `OwnerCreditOverride`. | Test: coba dispatch pesanan yang masih memiliki sisa piutang tanpa flag override $\rightarrow$ sistem harus mengembalikan error `ERR_PAYMENT_UNSETTLED`. |
| **INV-06** | **Kriptografi PII & Blind Index** (Nomor telepon & email terenkripsi at rest) | Middleware/Type converter AES-256-GCM otomatis pada mapper persistensi; HMAC-SHA256 blind index untuk query search. | Test: inspect raw query database di PostgreSQL, pastikan kolom `phone` dan `email` tidak terbaca (ciphertext), dan query pencarian nomor telepon via blind index berhasil. |
| **INV-07** | **Idempotensi Finansial & Mutasi** (`Idempotency-Key` 24 jam) | Middleware idempotensi Axum memeriksa hash request dan menolak eksekusi ganda dengan me-replay cached response dari `supporting.idempotency_keys`. | Test: kirim 2 request pembayaran identik dengan header `Idempotency-Key` yang sama secara beruntun $\rightarrow$ verifikasi database hanya memiliki 1 baris transaksi pembayaran. |

---

## 6. Code Generation Directives & Prompting Protocol

Ketika instruksi pembuatan kode (*code generation*) dimulai pada sesi berikutnya, developer atau AI agent wajib mematuhi **Protokol Eksekusi Baku** di bawah ini.

### 6.1 Larangan Keras (*Forbidden Anti-Patterns*)

1. ❌ **DILARANG MENGGUNAKAN `.unwrap()` ATAU `.expect()`** pada kode produksi runtime (`domain/`, `application/`, `infrastructure/`, `presentation/`). Seluruh kemungkinan error wajib ditangani secara eksplisit menggunakan operator `?` dan tipe error terstandarisasi. Penggunaan `.unwrap()` hanya diizinkan pada unit test atau inisialisasi konstanta statis (`lazy_static` / `OnceLock`).
2. ❌ **DILARANG MENYATUKAN ENTITY DENGAN DTO ATAU PERSISTENCE ROW**. Dilarang menambahkan atribut `#[derive(Serialize, Deserialize)]` atau `#[derive(sqlx::FromRow)]` pada Domain Entity. Tri-model separation bersifat non-negotiable.
3. ❌ **DILARANG MENGIMPOR MODUL INTERNAL DOMAIN LAIN**. Crate `ordering` tidak boleh mengimpor `crate::domains::billing::infrastructure::*`. Komunikasi lintas domain hanya via scalar ID (`UUIDv7`) atau `DomainEvent`.
4. ❌ **DILARANG MENULIS QUERY SQL RAW DI LAPISAN PRESENTATION ATAU APPLICATION**. Seluruh interaksi database wajib diisolasi di dalam `infrastructure/repositories/`.
5. ❌ **DILARANG MENGEKSTRAKSI IP ADDRESS DARI PAYLOAD JSON KLIEN**. Sesuai solusi GAP-02, IP wajib diambil dari socket peer atau header proxy terpercaya via `axum::extract::ConnectInfo`.

### 6.2 Urutan Pembuatan Kode per Task (*Step-by-Step Code Generation Sequence*)

Untuk setiap task bounded context, proses generasi kode wajib mengikuti urutan 5 langkah bertahap:

```mermaid
flowchart LR
    Step1["Langkah 1:<br/>Domain Types & Invariants<br/>(Entities, Value Objects, Errors)"]
    Step2["Langkah 2:<br/>Application Ports & Use Cases<br/>(Commands, Queries, DTOs)"]
    Step3["Langkah 3:<br/>Infrastructure Adapters<br/>(SQLx Rows, Mappers, Repositories)"]
    Step4["Langkah 4:<br/>Presentation Endpoints<br/>(Axum Routes, Handlers, Wire DTOs)"]
    Step5["Langkah 5:<br/>Automated Test Verification<br/>(Unit, Integration, Contract QC)"]

    Step1 --> Step2 --> Step3 --> Step4 --> Step5
```

1. **Langkah 1 (Domain)**: Tulis tipe data murni, invariant enkapsulasi, enum error, dan trait repository. Jalankan unit test domain logic.
2. **Langkah 2 (Application)**: Tulis DTO internal, use cases (command/query handlers), dan trait outbound ports.
3. **Langkah 3 (Infrastructure)**: Tulis model persistensi PostgreSQL, implementasikan mapper dua arah (`to_domain` / `from_domain`), dan implementasikan repository SQLx. Jalankan integration test database.
4. **Langkah 4 (Presentation)**: Tulis inbound request DTO, validator, handler Axum, dan mapping status code RFC 7807.
5. **Langkah 5 (Verification)**: Jalankan contract test, clippy, dan pastikan seluruh test **PASS** tanpa kompromi.

### 6.3 Template Standar Error Handling RFC 7807 Problem Details

Setiap kali terjadi kegagalan validasi atau pelanggaran aturan bisnis di presentation layer, format output JSON wajib mengikuti envelope RFC 7807 standar:

```json
{
  "type": "https://sewerp.app/errors/insufficient-dp",
  "title": "Down Payment Invariant Violation",
  "status": 422,
  "code": "ERR_INSUFFICIENT_DP",
  "detail": "Order 1ZTI8TUUYR requires at least 50% verified down payment (IDR 25,000,000) before releasing to production. Currently verified: IDR 10,000,000.",
  "instance": "/api/v1/production/jobs/01934f8a-9a72-7b2c-8df2-123456789abc/stage-advancements",
  "invalid_params": []
}
```

---

## 7. Requirements Traceability Matrix

Tabel berikut memetakan keterkaitan langsung antara dokumen spesifikasi hulu (SRS, Flow, ERD, API, Arsitektur, QA Review) dengan daftar tugas implementasi backend:

| Dokumen Sumber | Bab / Kebutuhan Acuan | Task ID Terkait |
|:---|:---|:---|
| **001-SRS.md** | REQ-IAM (Autentikasi & Hak Akses) | `TASK-101`, `TASK-102`, `TASK-103`, `TASK-104`, `TASK-105` |
| **001-SRS.md** | REQ-CRM (Master Pelanggan & Riwayat) | `TASK-201`, `TASK-202`, `TASK-203` |
| **001-SRS.md** | REQ-ORD (Order Intake, Size Matrix, Desain) | `TASK-301`, `TASK-303`, `TASK-304`, `TASK-305`, `TASK-306` |
| **001-SRS.md** | REQ-BIL (Aturan DP 50%, Verifikasi, Invoice) | `TASK-401`, `TASK-402`, `TASK-403`, `TASK-405`, `TASK-406` |
| **001-SRS.md** | REQ-PRD (Lantai Produksi, Potong/Jahit/Finishing) | `TASK-501`, `TASK-502`, `TASK-503`, `TASK-504`, `TASK-505` |
| **001-SRS.md** | REQ-QC (Pemeriksaan Kualitas, Cacat, Rework) | `TASK-601`, `TASK-602`, `TASK-603`, `TASK-604`, `TASK-605` |
| **001-SRS.md** | REQ-FLF (Packing, Resi, Dispatch Logistik) | `TASK-701`, `TASK-702`, `TASK-703`, `TASK-704`, `TASK-705` |
| **003-business-status-flow.md** | State Machine Transitions & Invariants | `TASK-301`, `TASK-401`, `TASK-501`, `TASK-601`, `TASK-701` |
| **004-erd-database.md** | PostgreSQL Schemas (`iam`, `crm`, `ord`, dll.) | `TASK-005`, `TASK-103`, `TASK-202`, `TASK-304`, `TASK-403`, `TASK-503`, `TASK-603`, `TASK-703` |
| **004a-order-number-spec.md** | Generator Base-36 `base36({YYYYMMDD}{2digit_seq}{5digit_random})` & Collision Increment | `TASK-302` |
| **005-api-contract.md** | REST API Endpoints, DTO Schemas & Enums | `TASK-105`, `TASK-203`, `TASK-306`, `TASK-406`, `TASK-506`, `TASK-605`, `TASK-705` |
| **007-technical-architecture.md** | Modular Cargo Workspace & Zero-Alloc Engine | `TASK-001`, `TASK-002`, `TASK-003`, `TASK-801`, `TASK-802`, `TASK-806` |
| **008-ddd-bounded-contexts.md** | Bounded Context Specifications & Domain Events | `TASK-101`, `TASK-201`, `TASK-301`, `TASK-401`, `TASK-501`, `TASK-601`, `TASK-701`, `TASK-804` |
| **009-qa-api-contract-review.md** | Resolusi GAP-01 (DP Verified Gate) | `TASK-402`, `TASK-502` |
| **009-qa-api-contract-review.md** | Resolusi GAP-02 (IP Extraction Security) | `TASK-004`, `TASK-105` |
| **009-qa-api-contract-review.md** | Resolusi GAP-04 (Pre-Upload / Direct Upload) | `TASK-303`, `TASK-404`, `TASK-604` |
| **009-qa-api-contract-review.md** | Resolusi GAP-05 (Scrap & Rework Disposition) | `TASK-602` |
| **009-qa-api-contract-review.md** | Resolusi GAP-08 (Owner Password Reset) | `TASK-104`, `TASK-105` |
| **009-qa-api-contract-review.md** | Resolusi GAP-09 (Credit Standing Check) | `TASK-201`, `TASK-702` |
| **009-qa-api-contract-review.md** | Resolusi API-02 (Idempotency Key Middleware) | `TASK-005`, `TASK-205`, `TASK-406`, `TASK-802` |
| **009-qa-api-contract-review.md** | Resolusi API-03 (Keyset/Cursor Pagination) | `TASK-002`, `TASK-305`, `TASK-802` |
| **009-qa-api-contract-review.md** | Resolusi API-04 (Machine-Readable Error Codes) | `TASK-002`, `TASK-802` |

---

## 8. Persiapan Pra-Generasi Kode (Pre-Flight Checklist)

Sebelum memulai eksekusi `TASK-001` pada sesi coding mendatang, pastikan hal-hal berikut telah disiapkan di lingkungan workstation/server:

- [ ] **Toolchain Rust**: Versi Rust stabil terbaru terinstal (`rustc 1.80+`, `cargo`, `rustfmt`, `clippy`).
- [ ] **Database Server**: PostgreSQL 16+ aktif dan ekstensi `pg_trgm` diizinkan.
- [ ] **SQLx CLI**: Utilitas CLI `sqlx-cli` terinstal (`cargo install sqlx-cli --no-default-features --features postgres,native-tls`).
- [ ] **Audit Tools**: `cargo-audit` dan `cargo-deny` terinstal untuk gerbang keamanan.
- [ ] **Environment Configuration**: File `.env` disiapkan memuat konfigurasi `DATABASE_URL`, `JWT_SECRET`, `AES_GCM_KEY`, `PORT=8080`, `RUST_LOG=info`.

---
*Dokumen ini bersifat definitif dan mengikat untuk seluruh tahap implementasi kode backend SewERP. Modifikasi terhadap task atau invariant wajib melalui proses arsitektural review resmi.*
