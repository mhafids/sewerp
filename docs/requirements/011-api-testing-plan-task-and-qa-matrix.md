# SewERP — Master API Testing Plan, Granular Test Tasks (WBS), QA Matrix, & Security Suite Specification

> **Document ID**: `011-api-testing-plan-task-and-qa-matrix.md`  
> **Version**: 1.0 (Code-Free Quality Engineering Blueprint & API Test Generation Guide)  
> **Date**: 2026-11-25 · **Status**: Authoritative Master Quality Assurance Blueprint  
> **Target Stack**: Rust 1.80+ (Axum 0.8+ / Tokio / native AFIT) · PostgreSQL 16+ · `sqlx` 0.8+  
> **Test Harness Architecture**: `crates/test-harness` · Ephemeral Isolated PostgreSQL 16 · Mock Object Storage (S3/MinIO) · Telegram Gateway Stubs  
> **Direct Cross-References**:
> - [001-SRS](001-SRS.md) (Software Requirements Specification)
> - [002-Challenge](002-challenge-requirement.md) (Confectionery Production Pain Points & Edge Cases)
> - [003-Business-Flow](003-business-status-flow.md) (Authoritative State Machines & Transition Invariants)
> - [004-ERD](004-erd-database.md) (PostgreSQL 16 Schema, Relational Constraints & Enums)
> - [004a-Order-Number](004a-order-number-spec.md) (Deterministic Atomic Monthly Order Sequence Engine)
> - [005-API](005-api-contract.md) (RESTful HTTP Contract, DTOs & Event Schemas)
> - [007-Architecture](007-technical-architecture.md) (Modular Clean Architecture, Tri-Model & Zero-Alloc Engine)
> - [008-DDD](008-ddd-bounded-contexts.md) (Decoupled Bounded Context Cards & Domain Invariants)
> - [009-QA-Review](009-qa-api-contract-review.md) (Pre-Implementation Audit, Security, & Gap Solutions)
> - [010-Backend-Plan](010-backend-implementation-plan-and-qc.md) (Master Backend Implementation Plan & WBS)

---

## 1. Executive Summary & Quality Engineering Philosophy

Dokumen ini adalah **cetak biru pengujian komprehensif (*Master Quality Engineering & Test Generation Blueprint*)** untuk platform SewERP. Dokumen ini dirancang khusus untuk memandu proses pembuatan seluruh rangkaian pengujian (*test suite*) secara sistematis, otomatis, dan terverifikasi—mencakup unit test logika murni (*pure domain*), integrasi API HTTP ke database relasional, validasi keamanan mendalam (OWASP API Security Top 10), hingga pengujian skenario bisnis konveksi lintas domain (*end-to-end workflows*).

Sesuai instruksi **"No Code First"**, dokumen ini **bukanlah kode implementasi**, melainkan spesifikasi arsitektur pengujian, rincian tugas WBS pengujian, matriks kasus uji (positif, negatif, batas/boundary, dan konkurensi), assertion model, skema data uji (*fixtures*), dan gerbang kendali mutu (*quality gates*).

### 1.1 Piramida Pengujian SewERP (The Clean Architecture Testing Pyramid)

Piramida pengujian SewERP disusun untuk mencerminkan batas-batas arsitektur *Clean Architecture* dan *Domain-Driven Design (DDD)*:

```mermaid
graph TD
    subgraph Pyramid["Piramida Pengujian SewERP"]
        E2E["Level 4: End-to-End Business Workflows (5%)<br/>(Full Lifecycle: Order -> DP -> Cutting -> Sewing -> QC -> Full Payment -> Delivery)"]
        SEC["Level 3: Security & Penetration Suites (15%)<br/>(OWASP API Top 10, BOLA/BFLA, Token Replay, Concurrency Race, PII Leakage)"]
        INT["Level 2: API HTTP Integration Tests (30%)<br/>(Axum Routes + SQLx + Isolated Ephemeral PostgreSQL + Transaction Rollbacks)"]
        UNIT["Level 1: Pure Domain & Application Unit Tests (50%)<br/>(Domain Invariants, State Machines, Size Matrix Summation, Order Number Engine)"]
    end
    UNIT --> INT --> SEC --> E2E
```

### 1.2 Prinsip Fundamental Pengujian (Guiding QA Principles)

1. **Zero Flakiness via Strict Hermetic Isolation**:
   Setiap test case integrasi harus dieksekusi dalam kondisi kedap (*hermetic*). Tidak boleh ada state yang tertinggal atau bergantung pada urutan eksekusi test runner (*no test pollution*). Pengujian database memanfaatkan PostgreSQL terisolasi dengan pola *transactional rollback* (`BEGIN ... test ... ROLLBACK`) atau skema database acak temporer per thread pekerja.
2. **Deterministic Seeders & Fixture Factories**:
   Data uji dibangun melalui *Factory Pattern* berbasis builder yang deterministik. Penggunaan nilai acak dibatasi hanya pada data non-kritis; seluruh tanggal transaksi, nominal billing, dan breakdown ukuran pakaian dikontrol secara eksplisit agar asersi invariant selalu konsisten.
3. **Compile-Time Contract Verification**:
   Karena backend SewERP menggunakan Rust dan SQLx, seluruh query SQL diuji keabsahan sintaks dan kompatibilitas tipe datanya langsung terhadap skema PostgreSQL riil pada saat kompilasi (`sqlx-data.json`).
4. **Exhaustive Negative & Adversarial Bias**:
   Kualitas sistem ditentukan oleh kemampuannya menolak payload berbahaya, transisi state yang tidak sah, dan pelanggaran invariant. Setiap endpoint REST wajib memiliki rasio skenario negatif minimal 2:1 terhadap skenario positif.
5. **RFC 7807 Compliance Gate**:
   Setiap pengujian negatif wajib memverifikasi bahwa respons error mematuhi kontrak RFC 7807 standar (memuat `type`, `title`, `status`, `code`, `detail`, `instance`, dan `invalid_params`).

---

## 2. Test Architecture, Environment & Mocking Strategy

### 2.1 Arsitektur Test Harness (`crates/test-harness`)

Untuk memastikan seluruh pengujian API konsisten tanpa menduplikasi kode inisialisasi server, sebuah crate khusus `crates/test-harness` disediakan sebagai pondasi:

```mermaid
graph LR
    subgraph TestRunner["Cargo Test Runner (`cargo test`)"]
        TH["`crates/test-harness`"]
        TH --> AppInit["In-Memory Axum App Launcher<br/>(`tower::ServiceExt`)"]
        TH --> DBContext["Ephemeral DB Pool Manager<br/>(Template DB / Connection Pooling)"]
        TH --> AuthHelper["JWT Token Minting Helper<br/>(Owner, Admin, Finance, Staff)"]
        TH --> MockRegistry["External Mock Adapters<br/>(Storage S3, Telegram Gateway, Clock)"]
    end
    AppInit --> Endpoints["API Endpoints Under Test"]
    DBContext --> Postgres[("PostgreSQL 16 Engine")]
```

### 2.2 Strategi Isolasi Database (Database Isolation Strategy)

Untuk menghindari lambatnya migrasi database berulang-ulang pada ribuan integration test:
- **Template Database Pattern**: Saat test runner dijalankan, satu database template bernama `sewerp_test_template` dibuat dan seluruh migrasi skema SQL (`0001` s/d `0008`) diaplikasikan sekali.
- **Isolated Per-Test Databases / Transactions**:
  - *Metode A (Fast Path - Read & Standard Writes)*: Setiap pengujian dibungkus dalam blok `sqlx::Transaction`, di mana koneksi dipaksa melakukan `ROLLBACK` saat uji selesai.
  - *Metode B (Full Concurrency / Race Condition Tests)*: Pengujian yang memverifikasi isolasi transaksi tingkat database (`SERIALIZABLE` atau `FOR UPDATE`) menggunakan database unik temporer yang di-clone instan dari `sewerp_test_template` via `CREATE DATABASE sewerp_test_<uuid> TEMPLATE sewerp_test_template;` dan di-drop saat selesai.

### 2.3 Strategi Mocking & Stubbing Layanan Eksternal

Komponen di luar kendali proses backend SewERP diisolasi menggunakan abstraksi Port & Adapter (*Hexagonal Architecture*):

| Komponen Eksternal | Perilaku Nyata | Mekanisme Mocking / Stub pada Pengujian |
|:---|:---|:---|
| **Object Storage (S3/MinIO)** | Mengunggah mockup desain, bukti transfer pembayaran, foto cacat QC | **Mock Storage Port**: Mengembalikan presigned URL deterministik (`http://mock-storage.local/upload/<key>`) dan memvalidasi ukuran serta format ekstensi tanpa transfer file jaringan nyata. |
| **Telegram Notification Gateway** | Mengirim alert bot Telegram ke Owner/Manajer produksi | **In-Memory Channel Stub**: Menampung payload pesan ke dalam buffer array memori (`Vec<TelegramMessage>`) untuk diverifikasi asersinya oleh test runner. |
| **System Clock / Wall Time** | Waktu sistem riil untuk token expiry, batas deadline, perputaran bulan sequence | **Deterministic Virtual Clock**: Trait `Clock` yang memungkinkan pengujian memajukan waktu (*time travel*) secara instan untuk menguji kadaluarsa JWT, toleransi SLA, dan pergantian bulan nomor pesanan. |

---

## 3. Work Breakdown Structure (WBS) for Test Suite Generation

Berikut adalah daftar tugas granular (*Work Breakdown Structure*) yang menjadi panduan eksekusi pembuatan seluruh rangkaian test suite. Setiap task memiliki kode unik, lingkup spesifik, dan kriteria penerimaan yang terukur.

```mermaid
graph TD
    T0["Fase T-0: Foundation & Test Harness<br/>(`TEST-001` - `TEST-004`)"] --> T1["Fase T-1: Pure Domain Unit Test<br/>(`TEST-101` - `TEST-106`)"]
    T0 --> T2["Fase T-2: IAM & Security Test<br/>(`TEST-201` - `TEST-206`)"]
    T1 --> T3["Fase T-3: CRM API Test<br/>(`TEST-301` - `TEST-304`)"]
    T2 --> T3
    T3 --> T4["Fase T-4: Ordering API Test<br/>(`TEST-401` - `TEST-406`)"]
    T4 --> T5["Fase T-5: Billing API Test<br/>(`TEST-501` - `TEST-506`)"]
    T5 --> T6["Fase T-6: Production API Test<br/>(`TEST-601` - `TEST-606`)"]
    T6 --> T7["Fase T-7: QC API Test<br/>(`TEST-701` - `TEST-705`)"]
    T7 --> T8["Fase T-8: Fulfillment API Test<br/>(`TEST-801` - `TEST-805`)"]
    T8 --> T9["Fase T-9: Supporting & Cross-Cutting<br/>(`TEST-901` - `TEST-904`)"]
    T9 --> T10["Fase T-10: End-to-End Workflow Suites<br/>(`TEST-E2E-01` - `TEST-E2E-04`)"]
    T10 --> T11["Fase T-11: Performance & Concurrency<br/>(`TEST-PERF-01` - `TEST-PERF-04`)"]
```

### 3.1 Katalog Tugas Granular (WBS Task Catalog)

| Task ID | Nama Tugas / Modul | Target Crate / Direktori | Kategori Pengujian | Deskripsi & Ruang Lingkup | Kriteria Keberhasilan (Acceptance Gate) |
|:---|:---|:---|:---|:---|:---|
| **TEST-001** | Test Harness Foundation & DB Fixtures | `crates/test-harness` | Infra Test | Pembangunan runner database terisolasi, migrator otomatis, dan helper koneksi pool. | Database template berhasil dibuat, migrasi tereksekusi 100%, reset state bekerja bersih. |
| **TEST-002** | JWT Token & Auth Fixture Factory | `crates/test-harness` | Infra Test | Pembuatan generator token JWT untuk ke-7 role (Owner, Admin, Finance, Prod Mgr, Staff, QC, Warehouse). | Mampu menerbitkan token valid, token expired, dan token dengan signature rusak untuk pengetesan. |
| **TEST-003** | Mock Storage & Gateway Adapters | `crates/test-harness` | Infra Test | Implementasi mock port untuk AWS S3/MinIO dan Gateway bot Telegram. | Presigned URL stubbing bekerja tanpa jaringan eksternal; pesan Telegram tertampung di memori. |
| **TEST-004** | Deterministic Entity Builders | `crates/test-harness` | Infra Test | Factory builder untuk Order, Customer, Payment, Production Job, dan QC Sheet. | Mampu menghasilkan entitas valid dengan variasi field minim boilerplate. |
| **TEST-101** | Domain Unit: Monthly Sequence Engine | `crates/domains/ordering` | Pure Unit | Verifikasi algoritma penomoran `ORD-YYYYMM-XXXXX`, rotasi bulan, dan validasi format. | 100% tes lolos untuk pergantian bulan, sequence overflow boundary, dan format parsing. |
| **TEST-102** | Domain Unit: Size Matrix Summation | `crates/domains/ordering` | Pure Unit | Pengujian matematis agregasi breakdown ukuran (S/M/L/XL/XXL/Custom) terhadap total quantity. | Invariant penolakan selisih kuantitas aktif; lolos kalkulasi penambahan biaya ukuran custom. |
| **TEST-103** | Domain Unit: DP 50% Gate Invariant | `crates/domains/billing` | Pure Unit | Pengujian aturan pelepasan SPK: pembayaran terverifikasi $\ge 50\%$ dari nilai order. | Menolak nilai $\le 49.99\%$, meloloskan nilai $\ge 50.00\%$, menangani rounding integer Rupiah. |
| **TEST-104** | Domain Unit: State Machine Transitions | Seluruh Crates Domain | Pure Unit | Pengujian matriks transisi status Order, Production Job, QC Inspection, dan Payment. | Seluruh transisi ilegal menghasilkan error domain yang tepat; transisi legal sukses beralih. |
| **TEST-105** | Domain Unit: PII Encryption & Blind Index | `crates/domains/crm` | Pure Unit | Verifikasi enkripsi AES-256-GCM dan determinisme HMAC-SHA256 blind index nomor HP & nama. | Ciphertext tidak memuat plaintext; blind index konsisten untuk lookup yang sama. |
| **TEST-106** | Domain Unit: QC Defect & Qty Aggregation | `crates/domains/qc` | Pure Unit | Verifikasi invariant `quantity_checked == passed + failed` dan aturan disposisi rework/scrap. | Penolakan kalkulasi kuantitas timpang; kalkulasi rasio cacat akurat hingga 2 desimal. |
| **TEST-201** | IAM API: Authentication & Token Lifecycle | `crates/domains/iam` | Integration | Pengetesan endpoint `/login`, rotasi `/refresh`, dan revokasi sesi `/logout`. | Status `200` saat valid; `401` saat password salah/token kadaluarsa; token lama hangus. |
| **TEST-202** | IAM API: Password Reset by Owner | `crates/domains/iam` | Integration | Pengujian alur reset kredensial staf oleh Owner via endpoint `/users/{id}/password-reset`. | Hanya Owner yang berhak (`200`); role lain ditolak `403`; hash password terbarui di DB. |
| **TEST-203** | IAM API: User Management CRUD & RBAC | `crates/domains/iam` | Integration | Pengujian endpoint pembuatan, penonaktifan, dan query data pengguna. | Role guard aktif; data user non-aktif tidak dapat login; RFC 7807 valid saat bentrok username. |
| **TEST-204** | Security: JWT Tampering & Algorithm Attack | `crates/domains/iam` | Security | Pengujian serangan `alg: none`, pemalsuan signature secret, dan payload injection. | Seluruh request manipulasi ditolak `401 Unauthorized` pada middleware autentikasi. |
| **TEST-205** | Security: Refresh Token Reuse Detection | `crates/domains/iam` | Security | Pengujian replay attack menggunakan refresh token yang sudah pernah dirotasi. | Deteksi reuse terpicu; seluruh *family session* user otomatis dihanguskan seketika. |
| **TEST-206** | Security: Login Brute-Force & Rate Limiting | `crates/domains/iam` | Security | Pengujian batas laju request (*rate limit*) 5 request/menit pada route autentikasi. | Request ke-6 mengembalikan status `429 Too Many Requests` dengan header `Retry-After`. |
| **TEST-301** | CRM API: Create & Update Customer | `crates/domains/crm` | Integration | Pengujian pembuatan data pelanggan dengan kontak primer dan alamat pengiriman. | `201 Created`; PII tersimpan dalam bentuk encrypted ciphertext; kontak primer tervalidasi. |
| **TEST-302** | CRM API: Blind Index Search Query | `crates/domains/crm` | Integration | Pengujian pencarian pelanggan via nomor HP dan nama menggunakan blind index. | Query berhasil menemukan record tanpa membaca seluruh DB; data PII didekripsi saat output. |
| **TEST-303** | CRM API: Primary Contact Invariant | `crates/domains/crm` | Integration | Pengujian payload kontak: tanpa kontak primer, atau kontak primer ganda. | Ditolak `422 Unprocessable` dengan kode error `ERR_PRIMARY_CONTACT_REQUIRED`. |
| **TEST-304** | CRM API: Customer Blacklist Guard | `crates/domains/crm` | Integration | Pengujian perubahan status pelanggan ke blacklisted dan dampaknya ke konteks lain. | Perubahan status tercatat di audit log; pemesanan baru otomatis diblokir sistem. |
| **TEST-401** | Ordering API: Create Draft Order | `crates/domains/ordering` | Integration | Pembuatan draft pesanan dengan breakdown matriks ukuran dan kalkulasi subtotal. | `201 Created`; Order ID UUIDv7 dan Order Number ter-generate; status berstatus `draft`. |
| **TEST-402** | Ordering API: Confirm Order Invariant | `crates/domains/ordering` | Integration | Konfirmasi pesanan draft menjadi confirmed dengan pengecekan minimal item & lead time. | Status beralih ke `confirmed`; target DP 50% terkalkulasi; ditolak jika item kosong. |
| **TEST-403** | Ordering API: Design Upload & Approval | `crates/domains/ordering` | Integration | Pengunggahan file mockup dan persetujuan desain oleh admin/pelanggan. | Status desain beralih ke `approved`; user peninjau terekam; proof link tervalidasi. |
| **TEST-404** | Ordering API: Order Cancellation Invariant | `crates/domains/ordering` | Integration | Pengujian pembatalan pesanan pada berbagai status (draft, confirmed, in_production). | Sukses dibatalkan jika belum potong bahan; ditolak `409 Conflict` jika sudah masuk produksi. |
| **TEST-405** | Ordering API: Keyset Pagination & Filtering | `crates/domains/ordering` | Integration | Pengujian query daftar pesanan dengan filter status, tanggal, dan cursor ID. | Output data terurut stabil; cursor pagination mengembalikan subset data yang tepat. |
| **TEST-406** | Ordering API: Idempotency Key Guard | `crates/domains/ordering` | Integration | Pengujian pengiriman duplikat `Idempotency-Key` pada endpoint pembuatan pesanan. | Request pertama `201 Created`; request kedua mengembalikan respons cache identik tanpa duplikasi. |
| **TEST-501** | Billing API: Record Down Payment (DP) | `crates/domains/billing` | Integration | Pencatatan pembayaran DP dengan nomor referensi transfer dan bukti pembayaran. | Record pembayaran tersimpan berstatus `recorded`; paid_amount order belum terakumulasi. |
| **TEST-502** | Billing API: Owner Payment Verification | `crates/domains/billing` | Integration | Verifikasi pembayaran oleh Owner/Finance yang membuka gerbang produksi. | Status pembayaran `verified`; event `bil.payment_verified` terbit; order beralih `in_production`. |
| **TEST-503** | Billing API: Non-Owner Verification Rejection | `crates/domains/billing` | Security | Pengujian staf biasa mencoba memverifikasi pembayaran DP. | Ditolak `403 Forbidden`; status pembayaran tetap `recorded`; produksi tidak terpicu. |
| **TEST-504** | Billing API: Overpayment Boundary Rejection | `crates/domains/billing` | Integration | Pengujian pembayaran dengan nominal melebihi sisa tagihan pesanan. | Ditolak `422 Unprocessable` dengan kode error `ERR_OVERPAYMENT_NOT_ALLOWED`. |
| **TEST-505** | Billing API: Full Payment Verification | `crates/domains/billing` | Integration | Verifikasi pembayaran sisa pelunasan pesanan (100% lunas). | Status pembayaran order beralih menjadi `paid`; kunci dispatch logistik terbuka. |
| **TEST-506** | Billing API: Concurrent Payment Race Lock | `crates/domains/billing` | Concurrency | Eksekusi paralel 10 pembayaran simultan pada satu pesanan menggunakan thread terpisah. | Row-level locking mencegah saldo minus/double record; tepat 1 transaksi valid per sisa saldo. |
| **TEST-601** | Production API: Auto SPK Job Generation | `crates/domains/production`| Integration | Verifikasi kemunculan job produksi secara otomatis setelah event pembayaran DP verified. | Job produksi terbentuk dengan 3 tahap (Cutting, Sewing, Finishing) berstatus `pending`. |
| **TEST-602** | Production API: Operator Assignment | `crates/domains/production`| Integration | Penugasan operator jahit/potong pada tahap pekerjaan tertentu oleh Manajer Produksi. | Penugasan tercatat di `prd_production_assignments`; status tahap beralih `in_progress`. |
| **TEST-603** | Production API: Stage Advancement Engine | `crates/domains/production`| Integration | Kemajuan bertahap dari Cutting $\rightarrow$ Sewing $\rightarrow$ Finishing dengan input qty & loss. | Kemajuan tahap sah tersimpan; loss terekam; stage progress bertambah persentase. |
| **TEST-604** | Production API: Illegal Stage Skip Rejection | `crates/domains/production`| Integration | Upaya memajukan tahap dari Cutting langsung melompat ke Finishing tanpa Sewing. | Ditolak `409 Conflict` dengan kode error `ERR_ILLEGAL_STAGE_TRANSITION`. |
| **TEST-605** | Production API: Blocked Job Advancement | `crates/domains/production`| Integration | Upaya memajukan tahap pada job produksi yang sedang berstatus `blocked` (mesin rusak/kain kurang). | Ditolak `409 Conflict` dengan kode error `ERR_JOB_BLOCKED`; wajib unblock terlebih dahulu. |
| **TEST-606** | Production API: Operator BOLA/IDOR Guard | `crates/domains/production`| Security | Operator A mencoba melaporkan kemajuan tahap pada penugasan milik Operator B. | Ditolak `403 Forbidden` (ABAC Guard: caller bukan assignee dari pekerjaan tersebut). |
| **TEST-701** | QC API: Inspection Record 100% Passed | `crates/domains/qc` | Integration | Pencatatan hasil inspeksi akhir di mana seluruh barang lulus kendali mutu. | `201 Created`; status inspeksi `passed`; item order ditandai `qc_passed`. |
| **TEST-702** | QC API: Defect Classification & Reject | `crates/domains/qc` | Integration | Pencatatan inspeksi dengan temuan barang cacat (cacat jahitan, noda kain, ukuran salah). | Record cacat tersimpan di `qc_defect_records`; status inspeksi ditandai `failed`. |
| **TEST-703** | QC API: Rework Disposition Loop | `crates/domains/qc` | Integration | Penugasan perbaikan (rework) barang cacat kembali ke lantai jahit (*sewing*). | SPK rework terbit; stage sewing kembali aktif dengan kuantitas perbaikan; flag `is_rework: true`. |
| **TEST-704** | QC API: Scrap Disposition Accounting | `crates/domains/qc` | Integration | Penetapan barang cacat parah menjadi scrap (rusak permanen/tidak bisa diperbaiki). | Kuantitas scrap tercatat di `qc_scrap_records`; total kuantitas akhir pesanan disesuaikan. |
| **TEST-705** | QC API: Quantity Summation Invariant | `crates/domains/qc` | Integration | Pengujian payload kuantitas: `quantity_checked != passed + failed`. | Ditolak `422 Unprocessable` dengan kode error `ERR_QC_QTY_MISMATCH`. |
| **TEST-801** | Fulfillment API: Consignment Creation | `crates/domains/fulfillment`| Integration | Pembuatan surat jalan dan pembungkusan paket (packing) untuk pesanan yang siap kirim. | `201 Created`; konsinyasi tersimpan dengan status `packed`; nomor koli tercatat. |
| **TEST-802** | Fulfillment API: Unpaid Dispatch Gate Lock | `crates/domains/fulfillment`| Security | Upaya mengeluarkan barang / dispatch pesanan yang belum lunas (status `partial`/`unpaid`). | Ditolak `422 Unprocessable` dengan kode error `ERR_PAYMENT_GATE_LOCKED`. Barang ditahan di gudang. |
| **TEST-803** | Fulfillment API: Dispatch with Tracking No | `crates/domains/fulfillment`| Integration | Penginputan nomor resi ekspedisi (JNE/J&T/Lalamove/Kurir Internal) dan pengiriman. | Status konsinyasi beralih `shipped`; status order beralih `shipped`; tracking terekam. |
| **TEST-804** | Fulfillment API: Delivery Terminal State | `crates/domains/fulfillment`| Integration | Konfirmasi penerimaan barang oleh pelanggan disertai bukti foto tanda terima. | Status konsinyasi dan pesanan beralih menjadi terminal `delivered`; pesanan tuntas. |
| **TEST-805** | Fulfillment API: Tracking No Sanitization | `crates/domains/fulfillment`| Security | Injeksi karakter XSS / kontrol terlarang pada input nomor resi kurir. | Karakter dibersihkan oleh sanitizer; payload berbahaya ternetralisir aman di database. |
| **TEST-901** | Supporting API: Direct Upload Presigning | `crates/domains/supporting` | Integration | Permintaan URL unggah langsung (S3 presigned) untuk gambar mockup dan bukti bayar. | `200 OK`; presigned URL valid terbit dengan masa aktif terbatas (900 detik); mime-type divalidasi. |
| **TEST-902** | Supporting API: Malicious File Extension | `crates/domains/supporting` | Security | Permintaan presigned URL untuk file berekstensi `.exe`, `.sh`, `.php`, atau path traversal `../`. | Ditolak `422 Unprocessable` dengan error `ERR_DISALLOWED_FILE_TYPE`. |
| **TEST-903** | Supporting API: Audit Log Immutability | `crates/domains/supporting` | Integration | Verifikasi bahwa setiap aksi mutasi sistem otomatis mencatat baris log audit terperinci. | Baris log audit terbentuk di `sup_audit_logs`; tidak ada endpoint untuk menghapus/mengubah log. |
| **TEST-904** | Supporting API: Outbox Event Dispatcher | `crates/domains/supporting` | Integration | Pengujian worker outbox: membaca event tertunda dan menerbitkannya ke subscriber lokal. | Event berpindah dari status `pending` ke `published` tanpa ada event yang terlewat. |
| **TEST-E2E-01**| E2E: Confectionery Golden Path | Cross-Domain | E2E Scenario | Skenario lengkap 500 pcs Kaos Polo dari input CRM hingga Serah Terima Kurir. | Seluruh gerbang bisnis (Desain, DP 50%, Cutting, Sewing, QC, Pelunasan, Dispatch) sukses 100%. |
| **TEST-E2E-02**| E2E: Quality Defect & Rework Cycle | Cross-Domain | E2E Scenario | Alur temuan 50 pcs jahit cacat di QC, dilempar balik ke Sewing, lolos QC ulang, lalu kirim. | Transisi bolak-balik stage terpelihara; audit rework tercatat; pesanan tuntas sempurna. |
| **TEST-E2E-03**| E2E: Payment Delinquency Block | Cross-Domain | E2E Scenario | Pesanan selesai diproduksi dan lolos QC, namun gudang menolak kirim sebelum ada verifikasi lunas. | Gerbang pelunasan menahan barang secara deterministik hingga Owner memverifikasi sisa dana. |
| **TEST-E2E-04**| E2E: Blacklisted Customer Lockout | Cross-Domain | E2E Scenario | Pelanggan berstatus macet/blacklisted mencoba memesan via sales admin. | Order langsung ditolak di gerbang domain intake dengan kode error eksplisit. |
| **TEST-PERF-01**| Concurrency: Order Number Sequence Race| `crates/domains/ordering` | Concurrency | 100 request simultan membuat pesanan pada milidetik yang sama pada pergantian bulan. | Tidak ada nomor ganda (*zero duplicate sequence*); tidak ada celah sequence melompat. |
| **TEST-PERF-02**| Concurrency: Double Billing Race | `crates/domains/billing` | Concurrency | 20 request paralel memanggil verifikasi bayar pada 1 record pembayaran yang sama. | Tepat 1 request sukses memverifikasi; 19 request lainnya ditolak state conflict `409`. |
| **TEST-PERF-03**| Security: Mass Assignment Protection | Seluruh Crates | Security | Injeksi atribut internal berbahaya (`is_admin`, `is_verified`, `paid_amount`, `id`) pada request body. | Seluruh atribut asing diabaikan oleh deserializer Serde `deny_unknown_fields`. |
| **TEST-PERF-04**| Load: P99 Latency & Allocation Gate | Server Crates | Benchmark | Pengujian stres 1.000 req/detik pada hot route query status pesanan. | P99 latency $\le 5\text{ms}$; alokasi memori proses stabil $\le 256\text{MB}$; zero memory leak. |

---

## 4. Pure Domain Unit Testing Specification (Code Logic Level)

Lapisan domain tidak memiliki ketergantungan pada I/O jaringan maupun query database eksternal. Spesifikasi berikut menetapkan aturan pengujian logika murni yang harus dievaluasi di memori (*in-memory*).

### 4.1 Specification: Deterministic Monthly Order Number Generator (`TEST-101`)

Format resmi nomor pesanan SewERP adalah `ORD-YYYYMM-XXXXX` (contoh: `ORD-202611-00001`).

```mermaid
flowchart TD
    Req["Permintaan Nomor Pesanan Baru"] --> CheckMonth{"Apakah Bulan Berubah?<br/>(YYYYMM != Current)"}
    CheckMonth -- Ya --> ResetSeq["Reset Sequence Counter = 1"]
    CheckMonth -- Tidak --> IncrSeq["Sequence Counter = Counter + 1"]
    ResetSeq --> Format["Format String: ORD-{YYYYMM}-{Sequence:05d}"]
    IncrSeq --> Format
    Format --> ValidCheck{"Validasi Regex<br/>^ORD-[0-9]{6}-[0-9]{5}$"}
    ValidCheck -- Valid --> ReturnSeq["Return OrderNumber Struct"]
    ValidCheck -- Invalid --> ErrorDomain["Throw DomainInvariantError"]
```

#### Unit Test Specifications:
1. **Normal Monotonic Increment**:
   - *Input*: Current date `2026-11-25`, previous sequence `41`.
   - *Expectation*: Menghasilkan `ORD-202611-00042`.
2. **Monthly Rollover Boundary**:
   - *Input*: Date beralih dari `2026-11-30 23:59:59` ke `2026-12-01 00:00:00`, previous sequence `999`.
   - *Expectation*: Sequence di-reset menjadi `1`, menghasilkan `ORD-202612-00001`.
3. **Sequence Overflow Invariant**:
   - *Input*: Current sequence mencapai `99999` pada bulan yang sama.
   - *Expectation*: Sistem melempar `OrderSequenceExhaustedError` (tidak boleh membungkus ke 00000 atau memotong digit).
4. **Parsing & Structural Invariant**:
   - *Valid String*: `ORD-202611-00123` $\rightarrow$ Sukses diurai menjadi Tahun 2026, Bulan 11, Sequence 123.
   - *Invalid Strings*: `ORD-2611-001`, `INV-202611-00001`, `ORD-202613-00001` (bulan 13) $\rightarrow$ Wajib ditolak dengan `InvalidOrderNumberFormatError`.

---

### 4.2 Specification: Confectionery Size Matrix & Item Calculation (`TEST-102`)

Dalam industri konveksi, pesanan kaos/jaket/kemeja dipecah ke dalam matriks ukuran standar dan custom.

#### Aturan Invariant Matriks Ukuran:
1. $\sum \text{Quantity}(\text{Size}) == \text{Item}.\text{TotalQuantity}$.
2. Nilai kuantitas setiap ukuran harus berupa bilangan cacah non-negatif ($\ge 0$).
3. Total kuantitas keseluruhan item dalam pesanan harus $\ge 1$.
4. Biaya tambahan (*surcharge*) ukuran besar (XXL, 3XL, custom) dihitung secara deterministik per potong dan ditambahkan ke subtotal.

#### Unit Test Cases:
| Test Case ID | Input Breakdown Ukuran | Total Target Input | Ekspektasi Hasil Domain | Alasan Validasi |
|:---|:---|:---:|:---:|:---|
| **UT-ORD-01** | S: 10, M: 20, L: 20, XL: 0 | 50 | **SUCCESS** | Jumlah rincian (10+20+20 = 50) sama persis dengan total target. |
| **UT-ORD-02** | S: 10, M: 20, L: 15, XL: 0 | 50 | **REJECTED** (`ERR_SIZE_SUM_MISMATCH`) | Jumlah rincian (45) kurang dari total target (50). |
| **UT-ORD-03** | S: 10, M: 20, L: 25, XL: 0 | 50 | **REJECTED** (`ERR_SIZE_SUM_MISMATCH`) | Jumlah rincian (55) melebihi total target (50). |
| **UT-ORD-04** | S: -5, M: 15, L: 0, XL: 0 | 10 | **REJECTED** (`ERR_NEGATIVE_QTY`) | Dilarang keras menggunakan kuantitas bertanda minus. |
| **UT-ORD-05** | XXL: 10 (Surcharge Rp 5.000/pcs) | 10 (Base Rp 50.000) | **SUCCESS** (Subtotal: Rp 550.000) | Kalkulasi biaya tambahan ukuran besar akurat secara deterministik. |

---

### 4.3 Specification: Down Payment 50% Gate Invariant (`TEST-103`)

Berdasarkan dokumen `001-SRS` dan resolusi `009-QA-Review (GAP-01)`, proses produksi di lantai pabrik pantang dimulai sebelum pembayaran uang muka (*Down Payment*) minimal 50% diverifikasi oleh pihak berwenang (Owner/Finance).

#### Formula Matematika Invariant:
$$\text{IsEligibleForProduction}(\text{Order}) \iff \text{Status} == \text{Confirmed} \land \frac{\text{VerifiedPaidAmount}}{\text{GrandTotal}} \ge 0.50$$

#### Unit Test Cases:
| Test Case ID | Grand Total Pesanan | Nominal Terverifikasi | Persentase | Status Eligibility Produksi |
|:---|:---:|:---:|:---:|:---:|
| **UT-BIL-01** | Rp 10.000.000 | Rp 5.000.000 | 50.00% | **ELIGIBLE (Lolos Gate)** |
| **UT-BIL-02** | Rp 10.000.000 | Rp 4.999.999 | 49.99% | **INELIGIBLE (Ditolak Gate)** |
| **UT-BIL-03** | Rp 10.000.000 | Rp 10.000.000 | 100.00% | **ELIGIBLE (Lolos Gate - Lunas)** |
| **UT-BIL-04** | Rp 33.333.333 | Rp 16.666.667 | 50.000001% | **ELIGIBLE (Pembulatan Ceiling Rupiah)** |
| **UT-BIL-05** | Rp 10.000.000 | Rp 5.000.000 (Status `recorded` belum `verified`) | - | **INELIGIBLE (Uang belum diverifikasi Owner)** |

---

### 4.4 Specification: State Machine Transition Invariants (`TEST-104`)

Setiap domain entity memiliki siklus hidup (*lifecycle*) ketat yang dimodelkan sebagai *Finite State Machine*. Setiap transisi yang tidak terdaftar dalam matriks transisi resmi wajib ditolak.

```mermaid
stateDiagram-v2
    [*] --> Draft: Buat Pesanan
    Draft --> Confirmed: Konfirmasi Admin
    Draft --> Cancelled: Batalkan Draft
    Confirmed --> InProduction: DP 50% Terverifikasi
    Confirmed --> Cancelled: Batalkan (Belum Potong)
    InProduction --> QCInProgress: Selesai Finishing
    InProduction --> Cancelled: Ditolak (Kain Terpotong)
    QCInProgress --> ReadyToShip: QC Lulus & Lunas
    QCInProgress --> InProduction: QC Cacat (Rework Jahit)
    ReadyToShip --> Shipped: Ekspedisi Pick Up
    Shipped --> Delivered: Pelanggan Menerima
    Delivered --> [*]
    Cancelled --> [*]
```

#### Unit Test Matrix Transisi State:
- **Order State Transitions**:
  - `Draft` $\rightarrow$ `Confirmed`: **LEGAL**
  - `Confirmed` $\rightarrow$ `InProduction`: **LEGAL** (jika DP $\ge 50\%$)
  - `Draft` $\rightarrow$ `InProduction`: **ILLEGAL** (Melompati konfirmasi & DP)
  - `InProduction` $\rightarrow$ `Delivered`: **ILLEGAL** (Melompati QC & Pengiriman)
  - `Delivered` $\rightarrow$ `Cancelled`: **ILLEGAL** (Pesanan telah tuntas, tidak bisa dibatalkan)
- **Production Stage Transitions**:
  - `Cutting` $\rightarrow$ `Sewing`: **LEGAL**
  - `Sewing` $\rightarrow$ `Finishing`: **LEGAL**
  - `Finishing` $\rightarrow$ `QC`: **LEGAL**
  - `Cutting` $\rightarrow$ `Finishing`: **ILLEGAL** (Melompati proses jahit)
  - `Sewing` $\rightarrow$ `Cutting`: **ILLEGAL** (Kain yang sudah dijahit tidak bisa dipotong ulang)

---

## 5. Exhaustive API Integration Test Matrix (Positive, Negative, Boundary)

Setiap endpoint API SewERP yang tercantum pada dokumen `005-api-contract.md` diuji secara integratif dengan mengeksekusi request HTTP melalui Axum Test Client, memeriksa interaksi database PostgreSQL, memvalidasi isolasi row-level, dan memeriksa format JSON respons.

### 5.1 IAM Context (`/api/v1/iam`)

| Test ID | HTTP & Route | Skenario Uji | Payload / Headers | Status HTTP | RFC 7807 Error Code | Asersi Database & Efek Samping |
|:---|:---|:---|:---|:---:|:---:|:---|
| **INT-IAM-01** | `POST /api/v1/iam/auth/login` | **Positive**: Login berhasil staf admin | Username & password valid | `200 OK` | - | Mengembalikan Access Token JWT (exp: 900s) & Refresh Token; mencatat `last_login_at` di `iam_users`. |
| **INT-IAM-02** | `POST /api/v1/iam/auth/login` | **Negative**: Password salah | Username valid, password keliru | `401 Unauthorized` | `ERR_UNAUTHENTICATED` | Gagal login; increment `failed_login_attempts`; session tidak terbentuk. |
| **INT-IAM-03** | `POST /api/v1/iam/auth/login` | **Negative**: Akun terblokir/non-aktif | User dengan status `is_active = false` | `401 Unauthorized` | `ERR_ACCOUNT_DISABLED` | Akses ditolak; mencatat security warning di log audit. |
| **INT-IAM-04** | `POST /api/v1/iam/auth/refresh` | **Positive**: Rotasi refresh token valid | Cookie/Header Refresh Token valid | `200 OK` | - | Refresh token lama dibatalkan; refresh token baru disimpan; JWT baru terbit. |
| **INT-IAM-05** | `POST /api/v1/iam/auth/refresh` | **Negative**: Refresh token kadaluarsa | Token kedaluwarsa secara waktu | `401 Unauthorized` | `ERR_TOKEN_EXPIRED` | Ditolak; sesi dihapus dari `iam_sessions`. |
| **INT-IAM-06** | `POST /api/v1/iam/auth/logout` | **Positive**: Logout dan penghapusan sesi | Bearer Token valid | `204 No Content` | - | Sesi user di `iam_sessions` ditandai revoked / dihapus seketika. |
| **INT-IAM-07** | `POST /api/v1/iam/users` | **Positive**: Pembuatan user oleh Owner | Token Owner; data user baru valid | `201 Created` | - | Record user baru tersimpan di `iam_users` dengan hash Argon2id (bukan plaintext). |
| **INT-IAM-08** | `POST /api/v1/iam/users` | **Negative**: Admin mencoba membuat Owner | Token Admin; role target: `owner` | `403 Forbidden` | `ERR_FORBIDDEN_ROLE_ELEVATION` | Ditolak oleh RBAC policy; admin dilarang mengangkat user menjadi owner. |
| **INT-IAM-09** | `POST /api/v1/iam/users/{id}/password-reset` | **Positive**: Owner mereset password staf | Token Owner; password baru valid | `200 OK` | - | Hash password terbarui; seluruh sesi aktif user target dihanguskan seketika. |
| **INT-IAM-10** | `POST /api/v1/iam/users/{id}/password-reset` | **Negative**: Staf biasa mereset password staf lain | Token Prod Staff; target: user lain | `403 Forbidden` | `ERR_UNAUTHORIZED` | Ditolak; non-owner tidak memiliki otoritas mereset kredensial. |

---

### 5.2 CRM Context (`/api/v1/crm`)

| Test ID | HTTP & Route | Skenario Uji | Payload / Headers | Status HTTP | RFC 7807 Error Code | Asersi Database & Efek Samping |
|:---|:---|:---|:---|:---:|:---:|:---|
| **INT-CRM-01** | `POST /api/v1/crm/customers` | **Positive**: Pelanggan baru dengan 1 kontak primer | Nama: "PT Maju Jaya", HP: "081234567890", `is_primary: true` | `201 Created` | - | Record tersimpan di `crm_customers`; kolom `phone_ciphertext` terenkripsi AES-256; `phone_bidx` terisi blind index HMAC. |
| **INT-CRM-02** | `POST /api/v1/crm/customers` | **Negative**: Kontak primer tidak ada | Array kontak terisi 2 orang, keduanya `is_primary: false` | `422 Unprocessable`| `ERR_PRIMARY_CONTACT_REQUIRED` | Transaksi DB di-rollback; tidak ada baris yang tersimpan. |
| **INT-CRM-03** | `POST /api/v1/crm/customers` | **Negative**: Kontak primer ganda | Array kontak terisi 2 orang, keduanya `is_primary: true` | `422 Unprocessable`| `ERR_MULTIPLE_PRIMARY_CONTACTS`| Ditolak; hanya boleh ada tepat 1 kontak primer per pelanggan. |
| **INT-CRM-04** | `GET /api/v1/crm/customers?q=081234567890` | **Positive**: Cari pelanggan via Blind Index | Parameter query nomor HP | `200 OK` | - | Backend menghitung HMAC search query; query DB mencocokkan `phone_bidx`; PII didekripsi saat direspons. |
| **INT-CRM-05** | `PATCH /api/v1/crm/customers/{id}` | **Positive**: Pembaruan alamat pengiriman | Alamat jalan & kode pos baru | `200 OK` | - | Data alamat terbarui di DB; `updated_at` bertambah; log audit mencatat perubahan. |
| **INT-CRM-06** | `PATCH /api/v1/crm/customers/{id}/status` | **Positive**: Blacklist pelanggan oleh Finance | Status: `blacklisted`, alasan valid | `200 OK` | - | Status berubah jadi `blacklisted` di `crm_customers`; event `crm.customer_blacklisted` terbit. |

---

### 5.3 Ordering Context (`/api/v1/ordering`)

| Test ID | HTTP & Route | Skenario Uji | Payload / Headers | Status HTTP | RFC 7807 Error Code | Asersi Database & Efek Samping |
|:---|:---|:---|:---|:---:|:---:|:---|
| **INT-ORD-01** | `POST /api/v1/ordering/orders` | **Positive**: Buat draft pesanan 100 pcs | Customer ID aktif, deadline H+14, breakdown S:30, M:40, L:30 | `201 Created` | - | Record tersimpan di `ord_orders` dan `ord_order_items`; status `draft`; nomor order terbit (`ORD-...`). |
| **INT-ORD-02** | `POST /api/v1/ordering/orders` | **Negative**: Pesanan untuk pelanggan blacklist | Customer ID dengan status `blacklisted` | `422 Unprocessable`| `ERR_CUSTOMER_BLACKLISTED` | Ditolak domain rule; tidak ada record yang tersimpan. |
| **INT-ORD-03** | `POST /api/v1/ordering/orders` | **Negative**: Breakdown ukuran tidak seimbang | S: 30, M: 40, L: 20 (Total 90, target 100) | `422 Unprocessable`| `ERR_SIZE_SUM_MISMATCH` | Ditolak validasi ukuran; transaksi dibatalkan. |
| **INT-ORD-04** | `POST /api/v1/ordering/orders` | **Negative**: Deadline kurang dari lead time | Deadline diisi H+1 (esok hari) | `422 Unprocessable`| `ERR_INVALID_DEADLINE` | Ditolak validasi lead time: minimal deadline konveksi adalah H+3 hari kerja. |
| **INT-ORD-05** | `POST /api/v1/ordering/orders` | **Boundary**: Total pesanan bernilai nol (0) | Items array dengan kuantitas 0 | `422 Unprocessable`| `ERR_EMPTY_ORDER_ITEMS` | Ditolak; minimal 1 item dengan kuantitas $\ge 1$ wajib ada. |
| **INT-ORD-06** | `POST /api/v1/ordering/orders` | **Positive**: Idempotency Key identik | Header `Idempotency-Key: <UUID>` dikirim 2x | 1x `201`, 1x `201` (Cached) | - | DB hanya menyimpan tepat 1 pesanan; request kedua mengembalikan payload cache yang sama. |
| **INT-ORD-07** | `POST /api/v1/ordering/orders/{id}/confirm` | **Positive**: Konfirmasi draft pesanan | Order status `draft`, catatan admin | `200 OK` | - | Status berubah `draft -> confirmed`; nilai kewajiban DP 50% dihitung dan terekam di DB. |
| **INT-ORD-08** | `POST /api/v1/ordering/orders/{id}/confirm` | **Negative**: Konfirmasi pesanan tanpa item | Order draft yang items-nya telah terhapus | `422 Unprocessable`| `ERR_CANNOT_CONFIRM_EMPTY_ORDER`| Ditolak; pesanan tanpa item tidak boleh dikonfirmasi. |
| **INT-ORD-09** | `POST /api/v1/ordering/orders/{id}/design-mockup`| **Positive**: Pengunggahan URL mockup desain | File path S3 valid, thumbnail link | `200 OK` | - | Record mockup tersimpan di `ord_design_mockups`; status desain `pending_approval`. |
| **INT-ORD-10** | `POST /api/v1/ordering/orders/{id}/design-approval`| **Positive**: Persetujuan desain oleh admin | Approval status: `approved`, proof link WA | `200 OK` | - | Status desain beralih ke `approved`; ID peninjau dan tanggal persetujuan tercatat. |
| **INT-ORD-11** | `POST /api/v1/ordering/orders/{id}/cancel` | **Positive**: Pembatalan pesanan berstatus draft | Order berstatus `draft`, alasan: ganti desain| `200 OK` | - | Status order beralih menjadi `cancelled`; pelepasan alokasi nomor order. |
| **INT-ORD-12** | `POST /api/v1/ordering/orders/{id}/cancel` | **Negative**: Pembatalan saat sudah potong kain | Order status `in_production`, stage `cutting`| `409 Conflict` | `ERR_CANNOT_CANCEL_IN_PRODUCTION` | Ditolak; pesanan yang telah memotong bahan baku tidak dapat dibatalkan via API standar. |

---

### 5.4 Billing Context (`/api/v1/billing`)

| Test ID | HTTP & Route | Skenario Uji | Payload / Headers | Status HTTP | RFC 7807 Error Code | Asersi Database & Efek Samping |
|:---|:---|:---|:---|:---:|:---:|:---|
| **INT-BIL-01** | `POST /api/v1/billing/payments` | **Positive**: Catat pembayaran DP 50% | Order confirmed, nominal = 50% total, bukti bayar | `201 Created` | - | Pembayaran tersimpan di `bil_payments` status `recorded`; paid_amount order belum naik. |
| **INT-BIL-02** | `POST /api/v1/billing/payments` | **Negative**: Nominal pembayaran 0 atau minus | Nominal: 0 atau -500000 | `422 Unprocessable`| `ERR_INVALID_PAYMENT_AMOUNT` | Ditolak; nominal pembayaran harus berupa bilangan bulat positif $> 0$. |
| **INT-BIL-03** | `POST /api/v1/billing/payments` | **Negative**: Pembayaran melebihi sisa tagihan | Total Rp 10jt, bayar diinput Rp 15jt | `422 Unprocessable`| `ERR_OVERPAYMENT_NOT_ALLOWED` | Ditolak domain rule overpayment; pembayaran tidak tercatat. |
| **INT-BIL-04** | `POST /api/v1/billing/payments/{id}/verify`| **Positive**: Owner verifikasi DP 50% | Token Owner; ID pembayaran recorded | `200 OK` | - | Status pembayaran beralih `verified`; `paid_amount` order terakumulasi; order masuk `in_production`. |
| **INT-BIL-05** | `POST /api/v1/billing/payments/{id}/verify`| **Negative**: Staf produksi mencoba verifikasi | Token role `production_staff` | `403 Forbidden` | `ERR_UNAUTHORIZED_VERIFICATION` | Ditolak oleh RBAC gate; status pembayaran tetap `recorded`. |
| **INT-BIL-06** | `POST /api/v1/billing/payments/{id}/verify`| **Negative**: Verifikasi pembayaran yang sudah batal | Pembayaran berstatus `voided` / `rejected` | `409 Conflict` | `ERR_PAYMENT_ALREADY_SETTLED` | Ditolak; state conflict. |
| **INT-BIL-07** | `POST /api/v1/billing/payments` | **Positive**: Catat pelunasan sisa 50% | Nominal = 100% sisa saldo tagihan | `201 Created` | - | Pembayaran pelunasan tersimpan status `recorded`. |
| **INT-BIL-08** | `POST /api/v1/billing/payments/{id}/verify`| **Positive**: Owner verifikasi pelunasan 100% | Token Owner; ID pembayaran pelunasan | `200 OK` | - | Status pembayaran order beralih menjadi `paid`; kunci dispatch barang terbuka. |

---

### 5.5 Production Context (`/api/v1/production`)

| Test ID | HTTP & Route | Skenario Uji | Payload / Headers | Status HTTP | RFC 7807 Error Code | Asersi Database & Efek Samping |
|:---|:---|:---|:---|:---:|:---:|:---|
| **INT-PRD-01** | `GET /api/v1/production/jobs/{id}` | **Positive**: Ambil rincian job SPK | Job ID hasil trigger DP verified | `200 OK` | - | Mengembalikan detail SPK: 3 tahap (Cutting, Sewing, Finishing) berstatus `pending`. |
| **INT-PRD-02** | `POST /api/v1/production/jobs/{id}/assignments`| **Positive**: Tugaskan operator potong | Stage: `cutting`, Operator ID aktif | `201 Created` | - | Record penugasan tersimpan di `prd_production_assignments`; status tahap jadi `in_progress`. |
| **INT-PRD-03** | `POST /api/v1/production/jobs/{id}/stage-advancements` | **Positive**: Lapor kemajuan cutting selesai | From: `cutting`, To: `sewing`, qty_done: 100 | `200 OK` | - | Stage log tercatat; tahap cutting selesai; tahap sewing berstatus `in_progress`. |
| **INT-PRD-04** | `POST /api/v1/production/jobs/{id}/stage-advancements` | **Negative**: Melompati urutan tahap sah | From: `cutting`, To: `finishing` (skip jahit)| `409 Conflict` | `ERR_ILLEGAL_STAGE_TRANSITION` | Ditolak FSM rule; urutan produksi tidak boleh dilompati. |
| **INT-PRD-05** | `POST /api/v1/production/jobs/{id}/stage-advancements` | **Boundary**: Lapor kuantitas melebihi target (101/100)| Target 100 pcs, dilaporkan 101 pcs | `422 Unprocessable`| `ERR_OVERCLAIM_REJECTED` | Ditolak overclaim boundary: kuantitas pengerjaan tidak boleh melampaui kuantitas SPK. |
| **INT-PRD-06** | `POST /api/v1/production/jobs/{id}/blocker` | **Positive**: Laporkan kendala mesin/bahan | Alasan: "Mesin potong rusak, tunggu teknisi" | `201 Created` | - | Status job berubah menjadi `blocked`; alert notifikasi Telegram terkirim ke Manajer Pabrik. |
| **INT-PRD-07** | `POST /api/v1/production/jobs/{id}/stage-advancements` | **Negative**: Majukan tahap saat job `blocked` | Advancing request pada job yang berstatus blocked | `409 Conflict` | `ERR_JOB_BLOCKED` | Ditolak; kendala harus di-resolve terlebih dahulu sebelum pekerjaan dilanjutkan. |
| **INT-PRD-08** | `DELETE /api/v1/production/jobs/{id}/blocker` | **Positive**: Selesaikan kendala (unblock job) | Resolusi: "Mesin telah diperbaiki" | `200 OK` | - | Status job kembali ke `in_progress`; pekerjaan dapat dilanjutkan. |

---

### 5.6 QC Context (`/api/v1/qc`)

| Test ID | HTTP & Route | Skenario Uji | Payload / Headers | Status HTTP | RFC 7807 Error Code | Asersi Database & Efek Samping |
|:---|:---|:---|:---|:---:|:---:|:---|
| **INT-QC-01** | `POST /api/v1/qc/inspections` | **Positive**: Inspeksi lulus 100% (Tanpa cacat) | checked: 100, passed: 100, failed: 0 | `201 Created` | - | Record tersimpan di `qc_inspections`; status `passed`; order item ditandai `qc_passed`. |
| **INT-QC-02** | `POST /api/v1/qc/inspections` | **Negative**: Penjumlahan kuantitas tidak cocok | checked: 100, passed: 90, failed: 5 (total 95)| `422 Unprocessable`| `ERR_QC_QTY_MISMATCH` | Ditolak; `quantity_checked` wajib sama persis dengan `passed + failed`. |
| **INT-QC-03** | `POST /api/v1/qc/inspections` | **Positive**: Inspeksi dengan barang cacat | checked: 100, passed: 80, failed: 20, defect: "jahitan lepas" | `201 Created` | - | Status inspeksi `failed`; rincian cacat tersimpan di `qc_defect_records`. |
| **INT-QC-04** | `POST /api/v1/qc/inspections/{id}/disposition` | **Positive**: Disposisi perbaikan jahit (Rework) | Disposition: `rework`, target_stage: `sewing`, qty: 20 | `200 OK` | - | SPK perbaikan terbit; status job produksi kembali ke sewing dengan flag `is_rework: true`. |
| **INT-QC-05** | `POST /api/v1/qc/inspections/{id}/disposition` | **Positive**: Disposisi afkir kain (Scrap) | Disposition: `scrap`, qty: 5, alasan: "kain robek parah"| `200 OK` | - | Record afkir tersimpan di `qc_scrap_records`; total kuantitas akhir pesanan disesuaikan. |

---

### 5.7 Fulfillment Context (`/api/v1/fulfillment`)

| Test ID | HTTP & Route | Skenario Uji | Payload / Headers | Status HTTP | RFC 7807 Error Code | Asersi Database & Efek Samping |
|:---|:---|:---|:---|:---:|:---:|:---|
| **INT-FLF-01** | `POST /api/v1/fulfillment/consignments` | **Positive**: Buat konsinyasi packing | Order qc_passed, input berat & dimensi paket | `201 Created` | - | Record tersimpan di `flf_consignments` status `packed`; nomor koli diterbitkan. |
| **INT-FLF-02** | `POST /api/v1/fulfillment/consignments/{id}/dispatch`| **Negative**: Dispatch saat pesanan belum lunas | Order berstatus pembayaran `partial` (baru DP) | `422 Unprocessable`| `ERR_PAYMENT_GATE_LOCKED` | Ditolak gerbang keuangan; barang ditahan di gudang sampai pelunasan lunas diverifikasi. |
| **INT-FLF-03** | `POST /api/v1/fulfillment/consignments/{id}/dispatch`| **Positive**: Dispatch pesanan yang telah lunas | Order berstatus `paid`, kurir: "JNE", resi: "JNE123456"| `200 OK` | - | Status konsinyasi `shipped`; status pesanan `shipped`; nomor resi terekam di DB. |
| **INT-FLF-04** | `POST /api/v1/fulfillment/consignments/{id}/delivered` | **Positive**: Konfirmasi serah terima kurir | Tanggal terima, nama penerima, foto bukti terima | `200 OK` | - | Status konsinyasi `delivered`; status pesanan beralih terminal `delivered`. |
| **INT-FLF-05** | `POST /api/v1/fulfillment/consignments/{id}/dispatch`| **Security**: Injeksi resi kurir dengan script XSS | Resi: `<script>alert('pwn')</script>` | `422 Unprocessable`| `ERR_INVALID_TRACKING_FORMAT` | Ditolak regex validator; input berbahaya dinetralkan sebelum menyentuh database. |

---

## 6. Comprehensive Security & Vulnerability Test Specification

Rangkaian pengujian keamanan mengevaluasi ketahanan backend terhadap celah keamanan web modern yang mengacu pada standar **OWASP API Security Top 10 (2023)** serta perlindungan data industri manufaktur.

```mermaid
graph TD
    subgraph OWASP_API["OWASP API Security Top 10 Suite"]
        A1["API1: Broken Object Level Auth (BOLA/IDOR)"]
        A2["API2: Broken Authentication & JWT Forgery"]
        A3["API3: Broken Object Property Auth (Mass Assignment)"]
        A4["API4: Unrestricted Resource Consumption (Rate Limit)"]
        A5["API5: Broken Function Level Auth (RBAC/ABAC Gate)"]
        A6["API6: Unrestricted Access to Sensitive Business Flows"]
        A7["API7: Server Side Request Forgery (SSRF) / Path Traversal"]
        A8["API8: Security Misconfiguration & Error Disclosure"]
    end
```

### 6.1 Matriks Uji Keamanan API OWASP

| Security ID | Kategori OWASP | Skenario Eksploitasi / Uji Penetrasi | Input / Vektor Serangan | Respon Ekspektasi | Mekanisme Pertahanan Backend |
|:---|:---|:---|:---|:---:|:---|
| **SEC-001** | **API1: BOLA / IDOR** | Operator pabrik A mencoba melihat atau memajukan SPK milik Operator B | Token Operator A memanggil `POST /production/jobs/{job_B}/stage-advancements` | `403 Forbidden` | Policy ABAC memeriksa kecocokan `assignment.operator_id == token.user_id`. |
| **SEC-002** | **API1: BOLA / IDOR** | Pelanggan A mencoba mengunduh invoice milik Pelanggan B | Token Customer A memanggil `GET /billing/invoices/{order_id_B}` | `404 Not Found` / `403 Forbidden` | Query database memfilter secara otomatis berdasarkan `customer_id` pemilik token. |
| **SEC-003** | **API2: Broken Auth** | Manipulasi header algoritma token JWT menjadi `none` (*Algorithm Confusion*) | JWT Header: `{"alg": "none", "typ": "JWT"}` tanpa signature rahasia | `401 Unauthorized` | Middleware Axum JWT secara eksplisit menolak algoritma selain `HS256` atau `RS256`. |
| **SEC-004** | **API2: Broken Auth** | Pemalsuan JWT signature menggunakan secret sembarang | JWT ditandatangani dengan secret palsu `"my-fake-secret"` | `401 Unauthorized` | Pengecekan cryptographic signature HMAC-SHA256 gagal memverifikasi signature. |
| **SEC-005** | **API2: Broken Auth** | Replay attack refresh token yang telah dipakai (*Token Reuse Detection*) | Mengirimkan refresh token yang telah dirotasi pada request sebelumnya | `401 Unauthorized` | Deteksi token reuse mencabut (*revoke*) seluruh sesi aktif pengguna seketika. |
| **SEC-006** | **API3: Property Auth** | Eksploitasi Mass Assignment untuk mengubah status verifikasi pembayaran | Payload create payment disisipkan field `{"is_verified": true, "verified_at": "..."}` | Field asing diabaikan | DTO Serde menggunakan anotasi `#[serde(deny_unknown_fields)]`; status dipaksa `recorded`. |
| **SEC-007** | **API3: Property Auth** | Injeksi pengangkatan hak akses role user saat pendaftaran | Payload create user memuat field `{"role": "owner"}` oleh staf admin | `403 Forbidden` | Validasi domain level memblokir elevasi hak akses role di atas hak milik caller. |
| **SEC-008** | **API4: Resource Limit** | Serangan Denial-of-Service melalui ukuran payload raksasa (*HTTP Payload Bomb*) | Mengirimkan JSON body berukuran 20MB pada endpoint pesanan | `413 Payload Too Large` | Axum `DefaultBodyLimit` membatasi ukuran request maksimum sebesar 2MB. |
| **SEC-009** | **API4: Resource Limit** | Serangan brute-force password pada endpoint login | 50 request login berturut-turut dalam 5 detik dari IP yang sama | `429 Too Many Requests` | Middleware Governor / Redis Token Bucket membatasi maks 5 percobaan per menit per IP. |
| **SEC-010** | **API5: BFLA / RBAC** | Staf QC mencoba memverifikasi pembayaran DP agar produksi bisa jalan | Token QC Inspector memanggil `POST /billing/payments/{id}/verify` | `403 Forbidden` | Role Guard Axum hanya mengizinkan role `owner` dan `finance` pada route verifikasi. |
| **SEC-011** | **API5: BFLA / RBAC** | Staf Gudang mencoba membatalkan pesanan yang sedang berjalan | Token Warehouse Staff memanggil `POST /ordering/orders/{id}/cancel` | `403 Forbidden` | Role Guard hanya mengizinkan role `admin` dan `owner` untuk pembatalan pesanan. |
| **SEC-012** | **API6: Business Flow** | Melompati gerbang pembayaran DP: Memaksa generate SPK tanpa DP verified | Mengirimkan event `prd.trigger_job` palsu atau bypass via endpoint internal | `422 Unprocessable` | Domain invariant di lapisan aplikasi memeriksa ulang status saldo DP pada database. |
| **SEC-013** | **API6: Business Flow** | Melompati gerbang pelunasan: Mengeluarkan barang dari gudang saat order unpaid | Memanggil `POST /fulfillment/consignments/{id}/dispatch` pada pesanan belum lunas | `422 Unprocessable` | Gatekeeper pembayaran memeriksa `ord_orders.payment_status == 'paid'` sebelum merilis resi. |
| **SEC-014** | **API7: Path Traversal** | Manipulasi nama file saat meminta direct upload URL | Payload filename: `../../../../etc/passwd` atau `..\\..\\windows\\system32` | `422 Unprocessable` | Path sanitizer membuang seluruh karakter separator (`/`, `\`, `..`), menyisakan basename aman. |
| **SEC-015** | **API7: SSRF** | Injeksi URL webhook internal lokal pada konfigurasi notifikasi | Webhook URL diinput: `http://169.254.169.254/latest/meta-data/` atau `http://localhost:5432` | `422 Unprocessable` | URL validator menolak IP private (RFC 1918), IP loopback (`127.0.0.1`), dan AWS metadata endpoint. |
| **SEC-016** | **API8: Misconfiguration** | Pembocoran jejak stack trace (*Stack Trace Disclosure*) saat internal server error | Mengirimkan malformed request yang memicu database panic | `500 Internal Error` | Respons memuat format RFC 7807 generik; rincian error internal hanya dicatat di log server. |
| **SEC-017** | **API8: Misconfiguration** | Pengecekan HTTP Security Headers wajib pada seluruh response | Memeriksa header response pada seluruh rute API | Headers lengkap | Memastikan header `X-Content-Type-Options: nosniff`, `X-Frame-Options: DENY`, dan `HSTS` aktif. |
| **SEC-018** | **Data Protection** | Verifikasi enkripsi data sensitif (PII) di level storage | Memeriksa kolom database `crm_customers` secara langsung via query SQL | Plaintext tidak ditemukan | Nomor telepon & alamat tersimpan dalam bentuk string terenkripsi AES-256-GCM. |
| **SEC-019** | **SQL Injection** | Uji injeksi SQL klasik dan blind SQLi pada parameter pencarian | Input: `' OR 1=1; DROP TABLE ord_orders; --` pada query filter | `200 OK` (Hasil kosong) | SQLx prepared statement memisahkan query dan parameter secara kompilatif; query aman. |
| **SEC-020** | **Concurrency Race** | Race condition eksekusi pembayaran ganda simultan | 10 thread paralel memanggil verifikasi bayar DP pada order yang sama | Tepat 1x berhasil, 9x ditolak | Row lock `SELECT ... FOR UPDATE` mengisolasi transaksi secara serializable di PostgreSQL. |

---

## 7. End-to-End Business Scenario Test Specification

Pengujian skenario bisnis mensimulasikan operasional harian pabrik konveksi secara utuh melintasi batas Bounded Context.

### 7.1 Scenario E2E-01: The Confectionery Golden Path (500 pcs Kaos Polo)

Skenario ini memvalidasi siklus hidup pesanan ideal tanpa hambatan dari awal registrasi hingga pengiriman tuntas.

```mermaid
sequenceDiagram
    autonumber
    actor Customer as Pelanggan (PT Maju)
    actor Sales as Sales Admin
    actor Owner as Owner / Finance
    actor Prod as Manajer Produksi
    actor Operator as Operator Pabrik
    actor QC as Staf QC
    actor Warehouse as Staf Gudang

    Customer->>Sales: Order 500 pcs Kaos Polo Bordir
    Sales->>Sales: 1. Input Draft Order (Breakdown S/M/L/XL)
    Sales->>Sales: 2. Konfirmasi Order (Status: Confirmed)
    Sales->>Sales: 3. Upload & Setujui Mockup Desain
    Customer->>Owner: Transfer DP 50% (Rp 25.000.000)
    Owner->>Owner: 4. Catat & Verifikasi Pembayaran DP (Verified)
    Note over Owner,Prod: Event: bil.payment_verified -> Auto Trigger SPK
    Prod->>Operator: 5. Terbitkan SPK & Tugaskan Operator Cutting
    Operator->>Operator: 6. Advance: Cutting Selesai -> Masuk Sewing
    Operator->>Operator: 7. Advance: Sewing Selesai -> Masuk Finishing
    Operator->>QC: 8. Finishing Selesai -> Serahkan ke QC
    QC->>QC: 9. Lakukan Inspeksi 100% (500 pcs Passed, 0 Defect)
    Customer->>Owner: Transfer Pelunasan Sisa 50% (Rp 25.000.000)
    Owner->>Owner: 10. Catat & Verifikasi Pelunasan (Order Status: Paid)
    Note over Owner,Warehouse: Kunci Pengiriman Gudang Terbuka
    Warehouse->>Warehouse: 11. Buat Konsinyasi & Packing 5 Koli
    Warehouse->>Warehouse: 12. Dispatch Barang & Input Resi Ekspedisi (Shipped)
    Warehouse->>Customer: 13. Konfirmasi Serah Terima Barang (Delivered)
```

#### Tahapan Verifikasi State Skenario E2E-01:
1. **Langkah 1-3 (Ordering)**: Record tersimpan di `ord_orders`, `order_status = 'confirmed'`, `design_status = 'approved'`, target DP Rp 25.000.000 tercatat.
2. **Langkah 4 (Billing Gate)**: `bil_payments` mencatat pembayaran status `verified`, `ord_orders.payment_status` beralih ke `partial`, `ord_orders.order_status` beralih ke `in_production`.
3. **Langkah 5-8 (Production Lifecycle)**: Record `prd_production_jobs` terbentuk; 3 tahapan (Cutting, Sewing, Finishing) tereksekusi dengan log perpindahan waktu dan kuantitas 500 pcs utuh.
4. **Langkah 9 (QC Inspection)**: Record `qc_inspections` berstatus `passed`; seluruh item ditandai `qc_passed`.
5. **Langkah 10 (Final Payment Gate)**: Pelunasan sisa Rp 25.000.000 diverifikasi; `ord_orders.payment_status = 'paid'`.
6. **Langkah 11-13 (Fulfillment & Delivery)**: Konsinyasi packing terbentuk di `flf_consignments`, nomor resi tervalidasi, status pesanan beralih menjadi `shipped` lalu berakhir pada status terminal `delivered`.

---

### 7.2 Scenario E2E-02: Quality Defect & Rework Loop

Skenario ini memvalidasi kemampuan sistem menangani cacat produksi di lantai pabrik tanpa merusak integritas data pelacakan.

```mermaid
flowchart TD
    FinDone["Finishing Selesai (100 pcs)"] --> QCInspect["Inspeksi QC Dilakukan"]
    QCInspect --> QCResult{"Hasil Pemeriksaan"}
    QCResult -- "80 pcs Lulus" --> PassPool["Siap Packing (80 pcs)"]
    QCResult -- "20 pcs Cacat Jahit" --> FailRecord["Catat Cacat: 20 pcs Jahitan Lepas"]
    FailRecord --> Disposisi{"Keputusan Disposisi QC"}
    Disposisi -- "Rework (Perbaikan)" --> ReworkSPK["Terbitkan SPK Rework Jahit<br/>(is_rework: true, qty: 20)"]
    ReworkSPK --> SewingBack["Operator Memperbaiki Jahitan"]
    SewingBack --> ReFinishing["Finishing Ulang"]
    ReFinishing --> ReQC["Inspeksi Ulang QC (20 pcs)"]
    ReQC --> FinalPass["Lulus QC Ulang (20 pcs)"]
    FinalPass --> TotalMerge["Total Lulus Utuh: 100 pcs"]
    TotalMerge --> ShipReady["Siap Kirim (Lunas)"]
```

#### Tahapan Verifikasi State Skenario E2E-02:
1. **Inspeksi QC Awal**: `quantity_checked = 100`, `passed = 80`, `failed = 20`. Record `qc_defect_records` mencatat jenis cacat `SEWING_STITCH_LOOSE`.
2. **Disposisi Rework**: Endpoint `POST /qc/inspections/{id}/disposition` dipanggil dengan tipe `rework`.
3. **Penerbitan SPK Rework**: Sistem secara otomatis mengaktifkan kembali tahap `sewing` pada job produksi terkait, dengan alokasi kuantitas 20 pcs dan atribut `is_rework = true`.
4. **Penyelesaian Perbaikan**: Operator menyelesaikan perbaikan 20 pcs dan memajukan tahap kembali ke `qc`.
5. **Inspeksi Ulang**: Inspeksi kedua dilakukan khusus pada 20 pcs barang perbaikan: `passed = 20`, `failed = 0`. Status inspeksi ditandai `rework_passed`.
6. **Agregasi Akhir**: Total kuantitas barang lulus pada pesanan terkalkulasi kembali menjadi 100 pcs utuh; pesanan dinyatakan siap kirim.

---

### 7.3 Scenario E2E-03: Payment Delinquency & Fulfillment Lockout

Skenario ini memvalidasi ketahanan aturan bisnis keuangan konveksi di mana barang yang telah selesai diproduksi dan lulus QC **dilarang keras dikirim** apabila sisa tagihan belum dilunasi.

#### Langkah Pengujian:
1. Pesanan 100 pcs jaket senilai Rp 20.000.000 dibuat, DP Rp 10.000.000 diverifikasi.
2. Produksi berjalan lancar hingga selesai 100% dan lolos QC. Status pesanan: `qc_in_progress -> ready_to_ship`, namun status pembayaran masih `partial`.
3. Staf gudang mencoba memanggil API pengiriman barang:
   - Request: `POST /api/v1/fulfillment/consignments/{id}/dispatch` dengan data kurir lengkap.
   - Ekspektasi Respon: Status `422 Unprocessable Entity`, RFC 7807 Problem Code: `ERR_PAYMENT_GATE_LOCKED`.
   - Asersi Database: Kolom `dispatched_at` tetap `NULL`; status konsinyasi tetap `packed`.
4. Pelanggan melakukan transfer pelunasan sisa Rp 10.000.000.
5. Owner memverifikasi pembayaran via `POST /api/v1/billing/payments/{id}/verify`. Status pembayaran order beralih menjadi `paid`.
6. Staf gudang mencoba kembali memanggil API dispatch:
   - Ekspektasi Respon: Status `200 OK`.
   - Asersi Database: Nomor resi tersimpan; status konsinyasi beralih menjadi `shipped`; status pesanan beralih menjadi `shipped`.

---

## 8. QA Quality Gates, Test Execution Protocols & CI/CD Pipeline

Untuk menjamin mutu kode sebelum dirilis ke lingkungan staging atau production, seluruh rangkaian pengujian harus lolos serangkaian gerbang mutu (*Quality Gates*) yang diotomatisasi melalui pipeline CI/CD.

### 8.1 Matriks Gerbang Mutu (Quality Gates Matrix)

```mermaid
graph LR
    Lint["Gate 1: Static Analysis<br/>(Rustfmt, Clippy, Cargo Deny)"] --> Unit["Gate 2: Pure Domain Tests<br/>(Coverage >= 95%)"]
    Unit --> Integ["Gate 3: API Integration Tests<br/>(Coverage >= 85%, Zero Flake)"]
    Integ --> Sec["Gate 4: Security & OWASP Scan<br/>(Cargo Audit, Pen-Tests)"]
    Sec --> Perf["Gate 5: Performance & Concurrency<br/>(P99 <= 5ms, Zero Deadlock)"]
```

| Tingkat Gerbang | Jenis Pemeriksaan | Perangkat Pengujian / Metrik | Standar Kelulusan (Pass Criteria) | Tindakan Bila Gagal |
|:---|:---|:---|:---|:---|
| **Gate 1: Static Analysis** | Formatting, Code Quality, License & Advisory | `cargo fmt -- --check`<br/>`cargo clippy -- -D warnings`<br/>`cargo deny check` | Zero warnings, zero formatting errors, tidak ada dependensi bermasalah/berlisensi terlarang. | Build ditolak seketika (*fail fast*). |
| **Gate 2: Domain Unit** | Logika Murni, State Machine, Invariants | `cargo test --package sewerp-domain-*` | **100% Lolos**.<br/>Line coverage domain $\ge 95\%$, branch coverage $\ge 90\%$. | Dilarang merge ke branch utama. |
| **Gate 3: API Integration** | HTTP Request, Database Transaction, RFC 7807 | `cargo test --package sewerp-server --test '*'` | **100% Lolos**.<br/>Line coverage keseluruhan $\ge 85\%$. Zero flakiness. | Developer wajib memperbaiki test atau endpoint yang regresi. |
| **Gate 4: Security Audit** | Vulnerability Scan, Dependency Audit, OWASP Tests | `cargo audit`<br/>Security Test Suite (`TEST-204` s/d `TEST-206`, `SEC-001` s/d `SEC-020`) | Zero high/critical vulnerabilities.<br/>Seluruh 20 uji keamanan OWASP lulus 100%. | Rilis diblokir total hingga celah tertambal. |
| **Gate 5: Concurrency** | Race Condition, Deadlock, Sequence Integrity | Concurrency Test Suite (`TEST-PERF-01` s/d `TEST-PERF-04`) | Zero duplicate order sequence, zero balance minus, zero DB deadlocks. | Optimasi query lock (`FOR UPDATE`). |

---

### 8.2 Defect Severity & Priority Triage Matrix

Apabila selama eksekusi rangkaian pengujian ditemukan kegagalan (*failed assertions*), temuan diklasifikasikan berdasarkan tingkat keparahan (*Severity*) dan urgensi (*Priority*):

| Tingkat Severity | Definisi Dampak Sistem | Contoh Kasus Kegagalan | Target Resolusi |
|:---|:---|:---|:---|
| **P0 (Blocker)** | Celah keamanan kritis, kehilangan dana finansial, kerusakan data permanen, kebocoran PII, atau sistem lumpuh total. | Verifikasi pembayaran bisa dibypass tanpa izin; nomor order bertabrakan duplikat; PII nomor HP bocor dalam bentuk plaintext. | Perbaikan instan; menghentikan seluruh aktivitas pengembangan lain. |
| **P1 (Critical)** | Fitur bisnis inti gagal berfungsi tanpa ada jalan keluar (*no workaround*). | SPK produksi tidak terbit setelah DP diverifikasi; transisi status pesanan macet di tengah jalan. | Wajib diselesaikan dalam waktu $< 24$ jam sebelum task berikutnya dikerjakan. |
| **P2 (Major)** | Fitur sekunder mengalami anomali atau respons error tidak mematuhi kontrak standar RFC 7807. | Error code mengembalikan `500` bukannya `422`; format cursor pagination tidak konsisten. | Diselesaikan dalam sprint yang sedang berjalan. |
| **P3 (Minor)** | Kesalahan minor pada teks pesan deskripsi error atau log notifikasi Telegram. | Typo pada pesan `detail` error RFC 7807; perbedaan urutan field JSON yang tidak memengaruhi parsing. | Diselesaikan saat refactoring berkala. |

---

## 9. Requirements Traceability Matrix

Tabel berikut menghubungkan kebutuhan hulu, rancangan backend, dan rangkaian tugas pengujian API:

| Dokumen Sumber | Kebutuhan Acuan | Task Backend Terkait (`010`) | Task Pengujian Terkait (`011`) | Matriks Kasus Uji Utama |
|:---|:---|:---|:---|:---|
| **001-SRS.md** | REQ-IAM (Autentikasi & RBAC) | `TASK-101`, `TASK-104`, `TASK-105` | `TEST-201`, `TEST-202`, `TEST-203` | `INT-IAM-01` s/d `INT-IAM-10`, `SEC-003` - `SEC-005` |
| **001-SRS.md** | REQ-CRM (Data Pelanggan & PII) | `TASK-201`, `TASK-202`, `TASK-203` | `TEST-105`, `TEST-301`, `TEST-302` | `INT-CRM-01` s/d `INT-CRM-06`, `SEC-018` |
| **001-SRS.md** | REQ-ORD (Order Intake & Size Matrix) | `TASK-301`, `TASK-303`, `TASK-306` | `TEST-101`, `TEST-102`, `TEST-401` | `UT-ORD-01` s/d `UT-ORD-05`, `INT-ORD-01` - `INT-ORD-12` |
| **001-SRS.md** | REQ-BIL (Aturan DP 50% & Verifikasi) | `TASK-401`, `TASK-402`, `TASK-406` | `TEST-103`, `TEST-501`, `TEST-502` | `UT-BIL-01` s/d `UT-BIL-05`, `INT-BIL-01` - `INT-BIL-08` |
| **001-SRS.md** | REQ-PRD (Lantai Produksi & SPK) | `TASK-501`, `TASK-502`, `TASK-506` | `TEST-104`, `TEST-601`, `TEST-603` | `INT-PRD-01` s/d `INT-PRD-08`, `SEC-001` |
| **001-SRS.md** | REQ-QC (Inspeksi & Alur Rework) | `TASK-601`, `TASK-602`, `TASK-605` | `TEST-106`, `TEST-701`, `TEST-703` | `INT-QC-01` s/d `INT-QC-05`, `TEST-E2E-02` |
| **001-SRS.md** | REQ-FLF (Packing & Kunci Dispatch) | `TASK-701`, `TASK-702`, `TASK-705` | `TEST-801`, `TEST-802`, `TEST-803` | `INT-FLF-01` s/d `INT-FLF-05`, `TEST-E2E-03` |
| **004a-Order-Number**| Atomic Monthly Sequence | `TASK-302` | `TEST-101`, `TEST-PERF-01` | `TEST-101`, `TEST-PERF-01` |
| **005-API-Contract** | RFC 7807 Envelopes & DTO Schemas | Seluruh Task Presentation | Seluruh Task Integration (`TEST-200`-`900`) | Seluruh `INT-*` Test Cases |
| **009-QA-Review** | Resolusi GAP-01 (DP Gate 50%) | `TASK-402`, `TASK-502` | `TEST-103`, `TEST-502`, `TEST-601` | `UT-BIL-01`-`05`, `INT-BIL-04`, `SEC-012` |
| **009-QA-Review** | Resolusi GAP-02 (IP Extraction) | `TASK-004`, `TASK-105` | `TEST-201` | `TC-SEC-02`, `INT-IAM-01` |
| **009-QA-Review** | Resolusi GAP-04 (Direct S3 Upload) | `TASK-303`, `TASK-404` | `TEST-003`, `TEST-901`, `TEST-902` | `INT-SUP-01`, `SEC-014` |
| **009-QA-Review** | Resolusi GAP-05 (Scrap & Rework) | `TASK-602` | `TEST-106`, `TEST-703`, `TEST-704` | `INT-QC-04`, `INT-QC-05`, `TEST-E2E-02` |
| **009-QA-Review** | Resolusi GAP-08 (Owner Reset Pass) | `TASK-104`, `TASK-105` | `TEST-202` | `INT-IAM-09`, `INT-IAM-10` |
| **009-QA-Review** | Resolusi GAP-09 (Credit Check) | `TASK-201`, `TASK-702` | `TEST-304`, `TEST-402` | `INT-ORD-02`, `TEST-E2E-04` |
| **009-QA-Review** | Resolusi API-02 (Idempotency Key) | `TASK-005`, `TASK-802` | `TEST-406` | `INT-ORD-06`, `TEST-PERF-02` |

---

## 10. Panduan Pra-Generasi Kode Pengujian (Pre-Flight Test Generation Checklist)

Sebelum memulai pembuatan kode pengujian otomatis pada sesi berikutnya, pastikan komponen berikut telah disiapkan:

- [ ] **Dokumen Acuan Tersedia**: Dokumen `001`, `003`, `004`, `004a`, `005`, `007`, `008`, `009`, `010`, dan `011` berada dalam status sinkron.
- [ ] **Isolated Test Database**: PostgreSQL 16 berjalan lokal dengan akses pembuatan database (`CREATEDB`) aktif untuk manajemen database ephemeral.
- [ ] **Test Tooling Ready**: Utilitas analisis Rust terpasang (`cargo-tarpaulin` atau `cargo-llvm-cov` untuk coverage, `cargo-audit` untuk keamanan).
- [ ] **Deterministic Seeders Configured**: Nilai seed kunci kriptografi (`AES_GCM_KEY`, `JWT_SECRET`) untuk pengetesan telah didefinisikan secara statis di modul harness.
- [ ] **No Mocking on PostgreSQL**: Pengujian integrasi API disepakati **TIDAK** menggunakan mock SQL (seperti `sqlx-mock`), melainkan query nyata ke instance PostgreSQL terisolasi guna menjamin keabsahan constraint relasional dan row locks.

---
*Dokumen ini bersifat definitif dan mengikat sebagai pedoman utama pembuatan seluruh rangkaian kode pengujian (*test suites*) backend SewERP. Seluruh pengujian yang digenerate di masa mendatang wajib mematuhi kode tugas, matriks kasus uji, dan gerbang mutu yang telah ditetapkan di atas.*
