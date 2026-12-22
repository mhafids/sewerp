# SewERP — Master QA API Contract Specification & Comprehensive Architectural Review

> **Document ID**: `009-qa-api-contract-review.md`  
> **Version**: 1.0 (Production Pre-Implementation Audit) · **Date**: 2026-11-22 · **Status**: Authoritative QA Review  
> **Audit Team**: Principal Software Architect, Senior Backend Engineer, Senior QA Engineer, Senior Security Engineer, Performance & Reliability Engineer  
> **Target Specification**: [005-api-contract.md](005-api-contract.md) (v3.0)  
> **Cross-Reference**: [001-SRS](001-SRS.md) · [002-Challenge](002-challenge-requirement.md) · [003-Business-Flow](003-business-status-flow.md) · [004-ERD](004-erd-database.md) · [007-Architecture](007-technical-architecture.md) · [008-DDD](008-ddd-bounded-contexts.md)

---

## Executive Summary & Scope

Dokumen ini merupakan hasil audit kritis komprehensif terhadap spesifikasi API SewERP yang tertuang dalam `005-api-contract.md` sebelum tahap implementasi backend (Rust Axum 0.8+) dan frontend (SolidJS) dimulai. Evaluasi ini dilakukan tanpa asumsi bahwa spesifikasi saat ini telah sempurna, melainkan menguji setiap asumsi, endpoint, transisi status, model keamanan, dan skenario kegagalan secara ofensif dan defensif.

Review ini mencakup 12 perspektif: **Product, Business, Functional, Validation, Security, Performance, Scalability, Reliability, Data Integrity, Developer Experience, Testing, dan Production Readiness**.

---

## 1. Requirement Gap Analysis

Analisis ketidaksesuaian (*gap analysis*) mengungkap 9 area kritis di mana kontrak API saat ini ambigu, kontradiktif, atau belum lengkap terhadap skenario operasional riil konveksi di Indonesia.

| No | Kategori | Temuan (Issue) | Dampak Operasional & Teknis | Pertanyaan Kritis ke Stakeholder | Rekomendasi Solusi |
|:---|:---|:---|:---|:---|:---|
| **GAP-01** | **Kontradiksi Alur Bisnis (CRITICAL)** | Pada Event 5 `bil.payment_recorded`, sistem mendeskripsikan bahwa pesanan berpindah ke `in_production` saat DP tercatat (`POST /billing/payments`). Namun pada `003-business-status-flow.md` Bagian 1.1 Phase 3, order **hanya boleh** rilis ke produksi setelah pembayaran berstatus **verified** (`POST /billing/payments/{id}/verify`). | Admin dapat menginput slip transfer palsu/fiktif, dan sistem langsung memerintahkan potong kain sebelum uang efektif masuk rekening. Risiko kerugian finansial material (*fraud* internal atau kelalaian). | Apakah pelepasan pesanan ke lantai produksi memerlukan verifikasi manual mutasi bank oleh Owner/Admin (status `verified`), atau apakah pencatatan awal (`recorded`) sudah dianggap cukup dengan resiko *chargeback*? | Rilis pesanan ke `in_production` **hanya boleh** dipicu oleh event `bil.payment_verified` (bukan `bil.payment_recorded`), kecuali jika ada *Owner Override Flag*. |
| **GAP-02** | **Celah Keamanan Payload (CRITICAL)** | Pada `POST /api/v1/iam/login`, request payload mewajibkan client mengirim `client_info.ip_address` (`"192.168.1.50"`). | Klien dapat memalsukan (*spoofing*) alamat IP untuk memanipulasi audit log keamanan, lolos dari *geo-fencing*, atau memfitnah IP pihak lain saat *brute force*. | Mengapa IP address diminta dari payload JSON klien dan bukan diekstraksi dari layer jaringan server (socket/peer address atau header reverse proxy terpercaya)? | Hapus field `ip_address` dari request payload DTO. Ekstrak IP secara eksklusif di backend Axum via `ConnectInfo<SocketAddr>` atau `X-Forwarded-For` dari trusted proxy (Nginx/Cloudflare). |
| **GAP-03** | **Spesifikasi Tidak Lengkap (HIGH)** | Katalog API mendefinisikan 36 endpoint, namun Bab 3 hanya memberikan spesifikasi request/response untuk 18 endpoint mutasi. Seluruh endpoint `GET` (kecuali contoh query order di 4.2), endpoint `POST /iam/logout`, `GET /iam/me`, `GET /iam/users`, `GET /crm/customers`, dll. tidak memiliki skema JSON eksplisit. | Frontend developer dan backend engineer akan membuat asumsi liar mengenai bentuk payload, pagination metadata, filtering parameters, dan serialisasi relasi, mengakibatkan *breaking changes* saat integrasi. | Apakah endpoint `GET` detail entitas akan memuat seluruh relasi agregat (*deep nested*) atau representasi parsial (*flat*)? | Lengkapi seluruh skema DTO `GET` (List & Detail) dengan definisi field eksplisit, field masks (`?fields=`), dan skema pagination konsisten. |
| **GAP-04** | **Missing File Upload Workflow (HIGH)** | Endpoint `POST /ordering/.../designs` dan `POST /billing/payments` menerima string `file_path` (`"uploads/designs/..."`), dengan catatan *"Content-Type: multipart/form-data or JSON with pre-uploaded storage paths"*. Tidak ada endpoint khusus upload file sementara (*pre-upload/direct upload*). | Client tidak memiliki API standar untuk mengunggah biner file desain (AI, CDR, PDF) atau slip transfer, sehingga tidak jelas bagaimana `file_path` tersebut dihasilkan secara valid dan aman dari malware. | Apakah file diunggah langsung ke server Axum via streaming multipart, atau menggunakan Pre-signed URL ke Object Storage (S3/MinIO)? | Buat endpoint terisolasi: `POST /api/v1/supporting/uploads` (multipart) yang memvalidasi Magic Bytes MIME type, ukuran file maksimal (10MB), menghasilkan hash SHA-256 dan storage key sementara yang diikat ke sesi user. |
| **GAP-05** | **Missing Business Gate: Owner Override (HIGH)** | SRS & Business Flow (`003`) menyebutkan mekanisme darurat *"Owner Override"* (misal: rilis produksi tanpa DP 50% untuk pelanggan korporat BUMN, atau rilis pengiriman sebelum lunas). Namun tidak ada endpoint API untuk mengeksekusi override ini. | Owner tidak bisa menjalankan diskresi bisnis darurat melalui sistem, memaksa admin memasukkan data pembayaran fiktif atau memanipulasi database secara langsung. | Apakah Owner Override diperlakukan sebagai endpoint terpisah atau flag khusus dengan PIN/2FA pada endpoint konfirmasi order? | Tambahkan endpoint resmi: `POST /api/v1/ordering/orders/{id}/override-gate` dengan otorisasi khusus role `OWNER`, audit log alasan bisnis wajib, dan tanda tangan kriptografis token. |
| **GAP-06** | **Ambiguitas Item Mutation pada Order Update (MEDIUM)** | Payload `PUT /api/v1/ordering/orders/{id}` mengirim array `items`. Tidak ada spesifikasi bagaimana item dihapus, ditambahkan, atau diubah parsial jika order sudah confirmed. | Potensi terhapusnya data item produksi secara tidak sengaja (*accidental truncation*) atau desinkronisasi antara `ord_order_items` dan `prd_productions` yang sudah berjalan di lantai pabrik. | Apakah `PUT` pesanan bersifat *full replacement* terhadap item, atau item memiliki lifecycle dan endpoint mutasi tersendiri (`/orders/{id}/items/{item_id}`)? | Larang mutasi item via `PUT /orders/{id}` jika pesanan telah berstatus `confirmed` ke atas. Gunakan sub-resource eksplisit: `POST /orders/{id}/amendments` untuk revisi terkontrol. |
| **GAP-07** | **Inkonsistensi Penanganan Partial QC & Scrap (HIGH)** | Pada `POST /api/v1/qc/checks`, ada metrik `quantity_failed: 2` dengan disposisi `rework`. Namun jika pakaian cacat permanen (*scrap/unrecoverable*), tidak ada alur atau status untuk pemotongan ulang (*remake*) bahan atau penyesuaian kuota order. | Pesanan akan selamanya menggantung di status produksi karena kuota `quantity_passed` tidak akan pernah mencapai target pesanan, memblokir *Shipment Release Gate*. | Bagaimana SOP bengkel konveksi jika kain rusak terbakar setrika di finishing? Apakah admin memotong kain baru (SPK suplemen) atau menurunkan target order? | Tambahkan disposisi `scrap` pada QC Check, yang secara otomatis memicu pembuatan sub-job SPK Remake atau penerbitan credit note jika disetujui Owner. |
| **GAP-08** | **Missing Password Reset & Account Recovery (MEDIUM)** | IAM hanya menyediakan `PUT /api/v1/iam/me/password` (memerlukan password lama). Tidak ada alur *forgot password*, *reset token*, atau *admin password override*. | Jika operator atau staff QC lupa password, sistem terkunci total tanpa sarana pemulihan mandiri kecuali intervensi database manual oleh teknisi DBA. | Bagaimana kebijakan keamanan akun bengkel: apakah pemulihan via email OTP, WhatsApp OTP, atau reset manual oleh Owner? | Sediakan endpoint `POST /api/v1/iam/users/{id}/reset-password` (hanya dapat dipanggil oleh `OWNER` dengan generate temporary password yang wajib diganti pada login pertama). |
| **GAP-09** | **Missing Customer Credit Terms & Outstanding Debt Tracking (MEDIUM)** | CRM hanya memiliki status `active` dan `blacklisted`. Tidak ada tracking plafon piutang atau termin pembayaran (NET 14 / NET 30). | Bisnis konveksi rentan mengalami gagal bayar (*bad debt*) dari reseller yang memesan order baru padahal invoice order sebelumnya belum lunas. | Apakah sistem perlu memblokir pembuatan pesanan baru jika pelanggan memiliki tagihan jatuh tempo yang melampaui toleransi hari? | Tambahkan komputasi dinamis status kredit pelanggan pada `GET /crm/customers/{id}` dan validasi peringatan kredit saat `POST /ordering/orders`. |

---

## 2. API Design Review

Evaluasi terhadap kepatuhan REST, semantik HTTP method, konsistensi URI, konvensi penamaan, dan penanganan idempotensi.

### 2.1 Temuan & Rekomendasi Desain API

| No | Komponen | Isu / Pelanggaran | Severity | Rekomendasi Arsitektural |
|:---|:---|:---|:---:|:---|
| **API-01** | **HTTP Verb Semantic Violation** | State machine transition menggunakan kata kerja RPC dalam path dengan method HTTP yang tidak konsisten: <br>• `PUT /ordering/orders/{id}/confirm`<br>• `POST /ordering/orders/{id}/cancel`<br>• `PUT /production/jobs/{id}/advance`<br>• `POST /production/jobs/{id}/issue`<br>• `PUT /production/jobs/{id}/resolve-issue`<br>• `POST /billing/payments/{id}/verify`<br>• `POST /billing/payments/{id}/void` | 🔴 HIGH | Gunakan pola RESTful sub-resource atau standarisasi status transition resource:<br>1. Opsi Sub-resource (Recommended): `POST /orders/{id}/confirmations`, `POST /orders/{id}/cancellations`, `POST /billing/payments/{id}/voids`.<br>2. Atau gunakan `PATCH /orders/{id}/status` dengan payload `{ "action": "confirm", "reason": "..." }`. Hindari mencampuradukkan `PUT` dan `POST` untuk RPC endpoint. |
| **API-02** | **Ketiadaan Idempotency Keys** | Endpoint transaksi finansial dan operasional kritis tidak mendukung header `Idempotency-Key`:<br>• `POST /api/v1/billing/payments`<br>• `POST /api/v1/billing/refunds`<br>• `POST /api/v1/ordering/orders` | 🔴 CRITICAL | Tambahkan middleware idempotensi di layer Axum. Wajibkan header `Idempotency-Key: <UUIDv7>` pada seluruh mutasi finansial dan order intake. Simpan hash payload dan response di Redis/Postgres selama 24 jam untuk mencegah *double billing* akibat koneksi seluler drop. |
| **API-03** | **Risiko Offset Pagination Masif** | Standar pagination menggunakan `page` dan `per_page` dengan `MAX_PAGINATION_LIMIT` hingga `1,000` data. Query `OFFSET 50000 LIMIT 1000` pada PostgreSQL memaksa database membaca 51.000 tuple dari disk/buffer cache. | 🟡 MEDIUM | Ganti atau sediakan alternatif **Keyset/Cursor-based Pagination** (`?after_id=0193...&limit=50`) untuk endpoint transaksi bervolume tinggi (`audit-logs`, `notifications`, `production-logs`), memanfaatkan sifat alami UUIDv7 yang sudah terurut secara kronologis (*time-ordered*). Batasi hard limit `per_page` maksimal 100 untuk request publik. |
| **API-04** | **Inkonsistensi Error Envelope RFC 7807** | Contoh error RFC 7807 pada Section 1.2 mencantumkan URI absolut `type: "https://sewerp.app/errors/validation_failed"`, namun Section 6 mendefinisikan kamus error tanpa kode error mesin (*machine-readable error code* seperti `ERR_INSUFFICIENT_DP` atau `ERR_QC_GATE_LOCKED`). | 🟢 LOW | Perkaya problem details RFC 7807 dengan field `code` (string konstan UPPER_SNAKE_CASE) agar frontend SolidJS dapat memetakan pesan lokalisasi bahasa Indonesia tanpa bergantung pada parsing string `detail` atau URL `type`. |
| **API-05** | **Path Parameter Redundancy & Nesting** | Endpoint `PUT /api/v1/crm/customers/{id}/contacts/{contact_id}` memiliki redundansi identifier. Contact ID sudah merupakan UUIDv7 global unik. Validasi relasi kepemilikan contact terhadap customer tetap harus diuji di application logic. | 🟢 LOW | Pertahankan path jika ingin menegaskan kepemilikan hierarki bounded context, namun pastikan backend menolak dengan `404 Not Found` (bukan `500` atau salah update) jika `contact_id` bukan milik `{id}` (mencegah IDOR crossing). |

---

## 3. Validation Review

Matriks validasi lengkap untuk seluruh field request payload API SewERP.

| Konteks | Endpoint | Field Path | Data Type | Wajib? | Aturan Validasi (Length, Range, Regex, Enum, Uniqueness) | Respon Error & Kode |
|:---|:---|:---|:---|:---:|:---|:---|
| **IAM** | `POST /iam/login` | `credentials.identifier` | String | Ya | Min 3, max 255 char. Regex: Username alphanumeric `^[a-zA-Z0-9_.]{3,50}$` ATAU valid RFC 5322 Email format. | `422` (Invalid identifier format) |
| **IAM** | `POST /iam/login` | `credentials.password` | String | Ya | Min 8, max 128 char. Tidak boleh mengandung null byte. | `422` (Invalid password format) |
| **IAM** | `POST /iam/users` | `account.username` | String | Ya | 3-50 char. Regex: `^[a-z0-9_]{3,50}$`. Unik global pada `iam.users`. | `422` / `409` (Username already taken) |
| **IAM** | `POST /iam/users` | `account.role_ids` | Array[String]| Ya | Min 1 element. Setiap elemen harus enum valid: `['owner', 'admin', 'production_staff', 'qc_staff']`. | `422` (Unknown role specified) |
| **IAM** | `POST /iam/users` | `profile.email` | String | Ya | Max 255 char. Valid email format. Unik global pada `iam.users`. | `422` / `409` (Email already registered) |
| **IAM** | `POST /iam/users` | `profile.phone` | String | Tidak| Max 20 char. E.164 / ID phone regex: `^(\+62\|62\|0)8[1-9][0-9]{7,11}$`. | `422` (Invalid Indonesian phone format) |
| **CRM** | `POST /crm/customers` | `customer.name` | String | Ya | Min 2, max 150 char. Trimmed. Sanitasi anti-XSS. | `422` (Customer name required) |
| **CRM** | `POST /crm/customers` | `contact_info.phone` | String | Ya | Min 10, max 20 char. Regex `^(\+62\|62\|0)8[1-9][0-9]{7,11}$`. Cek duplikasi via Blind Index HMAC. | `422` / `409` (Duplicate customer phone) |
| **CRM** | `POST /crm/customers` | `contacts[].is_primary` | Boolean | Ya | Tepat 1 kontak dalam array harus bernilai `true`. | `422` (Exactly one primary contact required) |
| **CRM** | `POST /crm/customers/merge` | `merge.source_customer_id` | UUIDv7 | Ya | Harus UUID valid v7, ada di DB, tidak boleh sama dengan `target_customer_id`. Belum berstatus `is_merged=true`. | `422` / `409` (Cannot merge identical or already merged customer) |
| **Ordering** | `POST /ordering/orders` | `customer.id` | UUIDv7 | Ya | Harus merujuk ke `crm.customers` yang aktif (`status = 'active'`, `is_merged = false`). | `422` (Customer not eligible for orders) |
| **Ordering** | `POST /ordering/orders` | `schedule.deadline` | Date | Ya | Format `YYYY-MM-DD`. Nilai harus $\ge$ tanggal hari ini + 3 hari kerja (minimum lead time konveksi). | `422` (Deadline must be at least 3 business days future) |
| **Ordering** | `POST /ordering/orders` | `financials.shipping_fee`| Integer | Ya | Range: $\ge 0$, max Rp 100.000.000 (100000000). | `422` (Invalid shipping fee) |
| **Ordering** | `POST /ordering/orders` | `financials.discount_amount`| Integer | Ya | Range: $\ge 0$. Tidak boleh melebihi `items_subtotal`. | `422` (Discount cannot exceed subtotal) |
| **Ordering** | `POST /ordering/orders` | `items[].pricing.unit_price`| Integer | Ya | Min 1000 (Rp 1.000), max 100.000.000 per pcs. | `422` (Invalid item price) |
| **Ordering** | `POST /ordering/orders` | `items[].sizing.breakdown` | Object | Ya | Key harus ukuran sah (`['XS', 'S', 'M', 'L', 'XL', '2XL', '3XL', '4XL', 'CUSTOM']`), value integer $\ge 0$. | `422` (Invalid size key or negative quantity) |
| **Ordering** | `POST /ordering/orders` | `items[].sizing.total_quantity`| Integer | Ya | Harus sama persis dengan penjumlahan nilai pada `breakdown` ($\sum breakdown == total_quantity$). Min 1. | `422` (Size breakdown sum mismatch) |
| **Ordering** | `POST /ordering/orders/.../designs` | `file_path` | String | Ya | Path valid, ekstensi file diperbolehkan: `.pdf, .ai, .cdr, .png, .jpg`. Ukuran fisik file maks 10MB. | `422` (Invalid design file format or missing) |
| **Production**| `PUT /production/jobs/{id}/advance` | `stage.from` & `stage.to` | Enum | Ya | Valid stages: `['cutting', 'embellishment', 'sewing', 'finishing']`. Transisi harus mematuhi state machine graf terarah. | `409` (Invalid stage sequence transition) |
| **Production**| `PUT /production/jobs/{id}/advance` | `metrics.quantity_done` | Integer | Ya | Range: $\ge 1$. `quantity_done + loss_quantity` tidak boleh melebihi kuota tahap sebelumnya. | `422` (Quantity overclaim rejected) |
| **QC** | `POST /qc/checks` | `metrics.quantity_checked`| Integer | Ya | Harus sama persis dengan `quantity_passed + quantity_failed`. Range: $1 \le checked \le production\_target$. | `422` (QC checked count mismatch) |
| **QC** | `POST /qc/checks` | `disposition.status` | Enum | Ya | Enum: `['passed', 'rework', 'scrap']`. Jika `rework`, `rework_target_stage` wajib diisi. | `422` (Rework stage required for rework status) |
| **Billing** | `POST /billing/payments` | `transaction.amount` | Integer | Ya | Range: $1 \le amount \le remaining\_balance$. Tidak boleh overpay tanpa approval. | `422` (Amount exceeds remaining balance) |
| **Billing** | `POST /billing/payments` | `transaction.payment_type` | Enum | Ya | Enum: `['dp', 'pelunasan', 'additional']`. Jika `dp`, order belum boleh `in_production`. | `409` (Invalid payment type for current order status) |
| **Billing** | `POST /billing/payments/{id}/void` | `void.reason` | String | Ya | Min 10, max 500 char. Deskripsi alasan pembatalan akuntansi wajib detail. | `422` (Void justification required) |
| **Fulfillment**| `POST /fulfillment/shipments` | `logistics.delivery_method`| Enum | Ya | Enum: `['third_party_courier', 'workshop_driver', 'self_pickup']`. | `422` (Unknown delivery method) |
| **Fulfillment**| `POST /fulfillment/shipments` | `logistics.courier.tracking_number`| String | Kondisional| Wajib jika `delivery_method == 'third_party_courier'`. Min 5, max 50 char alphanumeric. | `422` (Tracking number required for courier) |
| **Fulfillment**| `POST /fulfillment/shipments` | `consignment.items[].quantity_shipped`| Integer | Ya | Range: $\ge 1$. $\sum quantity\_shipped \le quantity\_passed$ pada QC. | `422` (Cannot ship uninspected/failed items) |

---

## 4. Security Review

Analisis kerentanan keamanan ofensif (*OWASP API Security Top 10*) dan mitigasi arsitektur pertahanan berlapis.

| No | Kerentanan (Vulnerability) | Skenario Risiko (Risk) | Severity | Mitigasi Wajib (Mitigation) |
|:---|:---|:---|:---:|:---|
| **SEC-01** | **Client IP Spoofing via Payload (API1:2023)** | Field `client_info.ip_address` pada `POST /iam/login` dikontrol langsung oleh penyerang. Penyerang dapat memalsukan IP asal untuk melewati blokir fail2ban, mencemari audit log forensik, atau menipu session geolocation. | 🔴 CRITICAL | Tolak pembacaan IP dari JSON body. Ekstrak IP address murni dari layer TCP socket via Axum `ConnectInfo<SocketAddr>`. Jika berada di belakang Reverse Proxy/Load Balancer, baca header `X-Forwarded-For` HANYA jika berasal dari subnet proxy tepercaya (Trusted Proxy Middleware). |
| **SEC-02** | **BOLA / IDOR pada Queue & Job Advance (API1:2023)** | Operator produksi `PROD_STAFF` dapat memanggil `PUT /api/v1/production/jobs/{id}/advance` atau `POST /api/v1/production/jobs/{id}/issue` dengan sembarang UUID `{id}`, meskipun job tersebut ditugaskan ke operator lain di shift berbeda. | 🔴 HIGH | Terapkan *Attribute-Based Access Control* (ABAC) pada domain handler: Validasi `WHERE id = $job_id AND (assigned_operator_id = $auth_user_id OR $auth_role IN ('owner', 'admin'))`. Tolak dengan `403 Forbidden` jika operator mencoba mengutak-atik tugas operator lain. |
| **SEC-03** | **Privilege Escalation via User Role Mutation (API5:2023)** | Endpoint `PUT /api/v1/iam/users/{id}` menerima `role_ids`. Jika validasi otorisasi di handler hanya memeriksa status login tanpa memastikan pemanggil adalah `OWNER`, staf admin biasa dapat menaikkan hak aksesnya sendiri menjadi `OWNER`. | 🔴 CRITICAL | Proteksi ketat rute `/iam/users/**` hanya untuk role `OWNER` melalui Axum Middleware Guard. Di tingkat domain service, cegah modifikasi akun bertipe `OWNER` oleh non-owner, dan tolak mutasi role jika target akun adalah dirinya sendiri (*self-privilege-elevation lock*). |
| **SEC-04** | **Replay Attack & Refresh Token Theft (API2:2023)** | Refresh token pada `POST /iam/refresh` jika tidak menggunakan *Automatic Reuse Detection* (RFC 6749) dapat dicuri dari local storage / network sniff dan digunakan berulang kali untuk menerbitkan access token baru. | 🔴 HIGH | Terapkan **Refresh Token Family & Rotation**: Setiap kali token disegarkan, token lama langsung diinvalidasi dan token baru diterbitkan dalam satu transaksi database. Jika token lama yang sudah dirotasi dicoba digunakan kembali, sistem mendeteksi pencurian token dan **seketika menghanguskan seluruh session family** user tersebut. |
| **SEC-05** | **Sensitive PII Exposure via Direct File Download (API3:2023)** | Desain dan slip transfer disimpan di path statis (misal: `uploads/payments/slip_bca.jpg`). Jika web server menyajikan file secara langsung tanpa autentikasi (*unprotected static file serving*), nomor rekening bank, bukti mutasi, dan desain rahasia klien dapat diunduh siapa saja melalui brute-force path. | 🔴 HIGH | Jangan ekspos folder upload via static file server. Sajikan file privat secara eksklusif melalui route terautentikasi (contoh: `GET /api/v1/ordering/designs/{id}/file`) yang memverifikasi JWT dan hak akses sebelum melakukan streaming biner file atau menghasilkan Time-Limited Pre-signed URL (exp: 5 menit). |
| **SEC-06** | **Brute-Force & Credential Stuffing pada Login (API4:2023)** | Kontrak API tidak mendefinisikan batasan laju (*rate limiting*) pada endpoint otentikasi `/api/v1/iam/login` dan `/api/v1/iam/refresh`. | 🔴 HIGH | Pasang *Governor Rate Limiter* pada level Axum middleware: Maksimal 5 percobaan gagal per IP per menit untuk `/iam/login`. Terapkan *Account Lockout* sementara (15 menit) setelah 5 kegagalan login berturut-turut pada username/email yang sama. |
| **SEC-07** | **Insecure Direct Object Reference pada Customer Contacts (API1:2023)** | Pada `PUT /api/v1/crm/customers/{id}/contacts/{contact_id}`, penyerang dapat memasukkan `customer_id` A tetapi `contact_id` milik Customer B. Jika query SQL hanya melakukan `UPDATE crm_customer_contacts WHERE id = $contact_id`, kontak Customer B akan terupdate dan terasosiasi secara ilegal. | 🟡 MEDIUM | Query SQL wajib menggunakan kriteria majemuk: `UPDATE crm.customer_contacts SET ... WHERE id = $contact_id AND customer_id = $customer_id`. Jika `rows_affected == 0`, kembalikan `404 Not Found`. |
| **SEC-08** | **Cross-Site Scripting (Stored XSS) pada Catatan & Dokumen Cetak (API8:2023)** | Input seperti `specifications.notes`, `customer.name`, dan `audit.notes` dirender ke dalam HTML SPK, Invoice, dan Surat Jalan (`GET /.../print/spk`, `@media print`). Jika backend tidak melakukan sanitasi input dan template engine merender raw HTML, injeksi script tersimpan dapat mengeksekusi kode berbahaya saat browser admin mencetak dokumen. | 🟡 MEDIUM | Terapkan sanitasi input di application layer. Pada template HTML printable dokumen, gunakan engine yang melakukan *contextual auto-escaping* secara default (misal: Askama / Tera) dan terapkan *Content Security Policy* (CSP) ketat yang melarang `unsafe-inline` script. |
| **SEC-09** | **Mass Assignment Vulnerability pada Hierarchical Payloads (API6:2023)** | Penggunaan nested payload rentan terhadap *mass assignment* jika mapper DTO ke entitas domain menyalin field tanpa seleksi ketat (misal: menyalin field `is_voided`, `paid_amount`, atau `status`). | 🟡 MEDIUM | Larang penggunaan generic deserialization langsung ke persistence model. Gunakan *Strict Typed DTOs* pada Axum handler (`#[derive(Deserialize)]` tanpa default catch-all). Domain constructor bertanggung jawab menginisialisasi status invariabel secara internal. |

---

## 5. Business Logic Attack Review

Eksplorasi skenario serangan logika bisnis oleh pelaku internal (*rogue employee*) atau eksternal yang mengeksploitasi celah alur transaksi.

### 5.1 Skenario Serangan Logika Bisnis & Mitigasinya

```mermaid
sequenceDiagram
    autonumber
    actor Attacker as Rogue User / Concurrency Script
    participant API as Axum API Gateway
    participant DB as PostgreSQL 16
    participant Gate as Business Gate Engine

    Note over Attacker,DB: Skenario 1: Double-Submit Race Condition on Payment
    Par Parallel POST Requests
        Attacker->>API: POST /billing/payments (DP Rp 2.500.000) [Req 1]
        Attacker->>API: POST /billing/payments (DP Rp 2.500.000) [Req 2]
    End
    API->>DB: Begin Tx 1 & Tx 2 (Tanpa Row Lock)
    DB-->>API: Tx 1 & Tx 2 Keduanya Sukses!
    Note over DB: Hasil: paid_amount tercatat ganda Rp 5.000.000 (Data Rusak!)

    Note over Attacker,Gate: Skenario 2: Production Release Gate Bypass via Fake Payment
    Attacker->>API: POST /billing/payments (Input Slip Palsu)
    API->>Gate: Trigger bil.payment_recorded
    Gate->>DB: Update order_status = 'in_production' (Kain Dipotong!)
    Note over Gate: Pembayaran belum diverifikasi mutasi bank!
```

| Attack Scenario | Vektor Serangan | Dampak Bisnis | Pencegahan Arsitektural (Pencegahan Mutlak) |
|:---|:---|:---|:---|
| **BLA-01: Double Submit / Payment Race Condition** | Menembakkan dua request `POST /api/v1/billing/payments` secara paralel dalam rentang waktu milidetik dengan nominal yang sama untuk satu order. | Dua record pembayaran tersimpan ganda di database. `paid_amount` melonjak melebihi nilai riil yang ditransfer pelanggan. Saldo kas bengkel menjadi tidak sinkron dengan rekening bank. | 1. Gunakan PostgreSQL Row-Level Lock: `SELECT * FROM ord_orders WHERE id = $order_id FOR UPDATE` di dalam transaksi database pembayaran.<br>2. Terapkan tabel idempotensi dengan unique constraint `(order_id, idempotency_key)` atau hash slip bukti transfer. |
| **BLA-02: Quantity Overclaim Floor Fraud** | Operator jahit yang dibayar borongan (*piece-rate*) mengirim `quantity_done: 100` pada `PUT /production/jobs/{id}/advance` padahal kain yang dipotong dari tahap cutting hanya 80 pcs. | Manipulasi capaian kerja, pemborosan biaya upah tenaga kerja, dan hilangnya akurasi inventaris barang dalam proses (WIP). | Terapkan validasi rantai kuota ketat: `quantity_done(stage_N) + loss(stage_N) <= quantity_done(stage_N-1)`. Tolak secara otomatis dengan RFC 7807 problem details `overclaim_rejected` (422) jika ada kelebihan kuota. |
| **BLA-03: Post-Delivery Payment Voiding** | Admin berkolusi dengan pelanggan: Setelah barang dikirim dan diterima pelanggan (`delivered`), admin memanggil `POST /billing/payments/{id}/void` dengan alasan salah input. | Uang pelunasan dihapus dari sistem buku kas, barang sudah berada di tangan pelanggan, bisnis merugi 100% tanpa ada sisa piutang tercatat. | Aturan domain mutlak: **Pembayaran dilarang di-void jika order telah memasuki status `ready_to_ship`, `shipped`, atau `delivered`**, KECUALI disetujui secara bersama oleh `OWNER` dengan melampirkan Berita Acara Retur Fisik. |
| **BLA-04: DP Evasion via Order Amendment** | Pelanggan memesan pesanan Rp 10.000.000 (Target DP 50% = Rp 5.000.000). Admin mengubah order via `PUT /orders/{id}` menjadi Rp 4.000.000. Pelanggan membayar DP Rp 2.000.000 (memicu order rilis ke produksi). Setelah rilis, admin mengedit kembali pesanan menjadi Rp 10.000.000. | Pelanggan berhasil meloloskan produksi pesanan 10 juta hanya dengan modal DP 2 juta, melanggar batas risiko finansial bengkel. | Jika order sudah berstatus `confirmed` atau `in_production`, setiap perubahan item atau harga melalui `amendment` yang menaikkan nilai pesanan wajib **mengunci ulang produksi (*hold*)** jika sisa akumulasi pembayaran kurang dari 50% dari total nilai baru. |
| **BLA-05: QC Gate Bypass via Direct Shipment Dispatch** | Staf ekspedisi/admin langsung memanggil `POST /api/v1/fulfillment/shipments` untuk order yang baru selesai jahit tanpa melalui pemeriksaan QC atau saat status QC masih `rework`. | Pakaian cacat/rusak terkirim ke pelanggan korporat, merusak reputasi bengkel dan memicu klaim ganti rugi masif. | DB Constraint & Service Assertion: Query pembuatan konsinyasi pengiriman wajib melakukan join ke `qc_checks` dan memastikan `COUNT(items WHERE qc_status != 'passed') == 0`. Tolak dengan `422 payment_gate_locked / qc_gate_locked`. |
| **BLA-06: Customer PII De-Anonymization via Blind Index Brute Force** | Penyerang internal dengan akses read-only ke database mengekstrak seluruh `phone_blind_index` dan menjalankan offline brute-force attack terhadap nomor telepon Indonesia (`08xxxxxxxxxx` = ~100 juta kemungkinan). | Kebocoran data pribadi nomor HP seluruh pelanggan VIP konveksi, pelanggaran UU PDP (Perlindungan Data Pribadi). | Gunakan HMAC-SHA256 dengan server-side secret key berkekuatan tinggi (min 256-bit) yang disimpan di AWS Secrets Manager / HashiCorp Vault (bukan di database), dikombinasikan dengan key derivation (HKDF). |

---

## 6. Database Impact Review

Analisis kecukupan skema basis data PostgreSQL 16 terhadap kebutuhan API kontraktual.

| Kategori | Entitas / Tabel Terkait | Isu / Kekurangan Skema Saat Ini | Dampak Database | Rekomendasi Solusi DDL |
|:---|:---|:---|:---|:---|
| **Missing Table** | `bil_payment_voids` vs Audit | Tabel `bil_payment_voids` menampung alasan void, namun tidak ada tabel `bil_payment_expectations` (faktur/tagihan termin). | Status pembayaran `payment_status` (`unpaid`, `partial`, `paid`) dihitung secara dinamis dari agregasi pembayaran, rentan desinkronisasi saat concurrency tinggi. | Buat tabel `bil_invoices` atau `bil_payment_expectations` yang merekam snapshot tagihan resmi (DP 50%, Pelunasan 50%) dengan kolom `due_date`. |
| **Missing History** | `ord_order_items` | Jika item order diubah saat amendment, ukuran atau kain yang lama tertimpa (*overwritten*). | Kehilangan riwayat perubahan spesifikasi jika terjadi perselisihan dengan penjahit: *"Dulu mintanya ukuran L 20 pcs, kenapa sekarang jadi 30 pcs?"*. | Buat tabel `ord_order_item_revisions` yang menyimpan snapshot `(revision_number, item_data, amended_by, amended_at)` setiap kali terjadi perubahan item. |
| **Missing Index** | `prd_productions` | Query filter `GET /api/v1/production/jobs?status=in_progress&stage=sewing` dan `/my-queue`. | Table scan menyeluruh (*Seq Scan*) pada tabel `prd_productions` seiring bertambahnya ribuan SPK job. | Tambahkan composite partial index:<br>`CREATE INDEX idx_prd_queue ON prd.productions(assigned_operator_id, current_stage) WHERE status = 'in_progress';` |
| **Missing Index** | `ord_orders` | Full-text / Trigram search pada `GET /ordering/orders?q=...`. | Query `WHERE order_number ILIKE '%...%'` membebani CPU dan I/O disk. | Tambahkan index Trigram GIN:<br>`CREATE INDEX idx_ord_number_trgm ON ordering.ord_orders USING gin (order_number gin_trgm_ops);` |
| **Missing Table** | Idempotency Store | Tidak ada tabel untuk melacak token idempotensi transaksi. | Sistem tidak memiliki memori persisten untuk membedakan request baru dari request retry jaringan. | Buat tabel `sup.idempotency_keys`:<br>`(key VARCHAR(64) PRIMARY KEY, user_id UUID, endpoint VARCHAR(100), response_code INT, response_body JSONB, created_at TIMESTAMPTZ);` |
| **Potential Bottleneck** | `sup_audit_logs` | Seluruh aktivitas sistem dicatat ke dalam satu tabel monolitik `sup_audit_logs`. | Tabel audit tumbuh hingga jutaan baris dalam hitungan bulan, memperlambat query baca Owner dan memakan storage database utama. | Terapkan **Declarative Table Partitioning** pada PostgreSQL berdasarkan rentang waktu bulanan (`PARTITION BY RANGE (created_at)`). |

---

## 7. Performance Review

Analisis potensi *bottleneck*, N+1 query, dan optimasi latency pada API SewERP.

| Masalah Performa | Komponen / Endpoint | Dampak Terhadap Latency & Resource | Rekomendasi Solusi Teknis |
|:---|:---|:---|:---|
| **N+1 Query pada Order Retrieval** | `GET /api/v1/ordering/orders/{id}` dan list orders. Mengambil 1 order, lalu mengambil items, sizing breakdown, dan active design secara sekuensial. | Latency melonjak dari 15ms menjadi 250ms+ per order. Beban koneksi pool database tinggi (*connection pool starvation*). | Gunakan fitur PostgreSQL `jsonb_agg` dan `jsonb_build_object` dalam satu single query terkompilasi via `sqlx`, atau gunakan join terstruktur dengan Rust mapper yang mengumpulkan relasi dalam satu kali round-trip. |
| **Overhead Dekripsi PII Massal pada List Customer** | `GET /api/v1/crm/customers?per_page=50`. Mendekripsi `phone`, `email`, dan `address` untuk 50 pelanggan sekaligus. | 50 baris × 3 field = 150 operasi AES-256-GCM decryption per HTTP request. Menghabiskan siklus CPU backend dan memperlambat throughput. | 1. Terapkan pemisahan field: Pada endpoint list (`GET /crm/customers`), jangan dekripsi alamat lengkap (`address_encrypted`). Cukup dekripsi nama dan mask telepon (`0812****890`).<br>2. Alamat lengkap hanya didekripsi pada endpoint detail `GET /crm/customers/{id}`. |
| **Unbounded Payload Memory Spike** | `MAX_PAGINATION_LIMIT = 1,000` data. Pengambilan 1.000 data order lengkap dengan item dan sizing breakdown. | Ukuran response payload JSON mencapai 20MB-50MB. Menyebabkan alokasi heap besar di Axum/Serde, memicu garbage collection di client SolidJS, dan memicu OOM pada koneksi mobile. | Turunkan batas atas absolut pagination: default 20, batas maksimal hard-limit `per_page = 100`. Untuk kebutuhan reporting/ekspor data ke Excel/PDF, sediakan endpoint streaming async terpisah (`/reports/export`). |
| **In-Memory File Buffering** | Upload file desain 10MB via multipart langsung dibaca ke RAM (`axum::extract::Multipart`). | Jika 20 pengguna mengunggah file desain berbarengan, memory server melonjak 200MB+ secara instan, berisiko memicu OOM Killer pada VPS tier rendah (2GB RAM). | Gunakan streaming I/O langsung ke disk sementara atau pipe langsung ke S3-compatible storage menggunakan chunk streaming buffer kecil (64KB). |

---

## 8. Scalability Review (Pertumbuhan 100x Lipat)

Ketika volume transaksi bengkel tumbuh 100x lipat (misal: 100.000 order aktif, 500 bengkel cabang, 2.000 operator floor simultan):

```mermaid
graph TD
    subgraph Client_Layer["Edge / Client Layer"]
        PWA["SolidJS Mobile Floor & Desktop PWA"]
        LB["Cloudflare Edge / Nginx Reverse Proxy"]
    end

    subgraph Compute_Layer["Stateless Compute Pods (Rust Axum 0.8)"]
        Pod1["Axum Instance 1 (Core API)"]
        Pod2["Axum Instance 2 (Core API)"]
        Worker1["Async Outbox Worker Pod"]
    end

    subgraph Data_Layer["Storage & Message Layer"]
        PgBouncer["PgBouncer Connection Pooler (Transaction Mode)"]
        PgPrimary["PostgreSQL 16 Primary (Writes)"]
        PgReplica["PostgreSQL 16 Read Replica (Queries & Reports)"]
        Redis["Redis 7 Cluster (Sessions, Cache, Rate Limits)"]
        S3["Cloudflare R2 / MinIO (Design Assets & Receipts)"]
    end

    PWA --> LB
    LB --> Pod1
    LB --> Pod2
    Pod1 --> Redis
    Pod2 --> Redis
    Pod1 --> S3
    Pod1 --> PgBouncer
    Pod2 --> PgBouncer
    PgBouncer --> PgPrimary
    PgBouncer -.->|Read Traffic| PgReplica
    Worker1 --> PgPrimary
    Worker1 --> Redis
```

### Analisis Kerusakan & Solusi Arsitektur 100x

1. **Apa yang Rusak Pertama Kali?**
   - **PostgreSQL Connection Exhaustion**: Koneksi langsung dari setiap worker/thread Axum akan melampaui `max_connections` (biasanya 100 pada Postgres). Solusi: Pasang **PgBouncer** di depan Postgres dengan mode `transaction pooling`.
   - **In-Memory Governor Rate Limiter**: Rate limiter in-memory saat ini tidak tersinkronisasi jika backend di-deploy dalam multiple container/pod. Penyerang dapat melakukan rotasi hit antar pod. Solusi: Migrasikan rate limiter ke **Redis Token Bucket (Redisson/Redis Cell)**.

2. **Apa yang Menjadi Sangat Lambat?**
   - **Pencarian Trigram Pelanggan & Pesanan**: Operator mencari nomor HP atau nama di tengah 10 juta baris data. Trigram GIN index pada Postgres akan memakan RAM besar dan lambat ditulis. Solusi: Gunakan read replica terdedikasi atau offload search engine ke Quickwit / Meilisearch.
   - **Outbox Polling Worker**: Polling berkala `SELECT * FROM outbox WHERE processed = false FOR UPDATE SKIP LOCKED` pada 100x traffic akan menghasilkan write amplification dan vacuum overhead masif pada PostgreSQL. Solusi: Migrasi event distribution ke NATS JetStream atau Apache Kafka.

3. **Rekomendasi Arsitektur Target (Scale-Ready)**:
   - **Stateless Compute**: Pastikan seluruh service Axum 100% stateless (session JWT & Redis).
   - **CQRS Read-Write Split**: Manfaatkan abstraksi `DatabasePools` yang telah disiapkan di `crates/shared` untuk memisahkan jalur mutasi (Writer Pool) dan jalur pencarian/reporting (Reader Replica Pool).
   - **Asset Offloading**: Semua file fisik (desain dan bukti bayar) wajib diisolasi ke Object Storage eksternal (AWS S3 atau Cloudflare R2 dengan zero egress fee).

---

## 9. Comprehensive Testing Strategy

Strategi pengujian menyeluruh mencakup **40 Test Cases** terstruktur untuk memvalidasi fungsionalitas positif, penolakan negatif, batasan nilai (*boundary*), ketahanan keamanan, performa beban, dan integrasi antar-konteks.

### 9.1 Matriks 40 Test Cases

| Test Case ID | Konteks | Tipe Pengujian | Skenario Uji / Deskripsi | Payload / Input | Ekspektasi Status HTTP | Ekspektasi State & Verifikasi Bisnis |
|:---|:---|:---|:---|:---|:---:|:---|
| **TC-POS-01** | IAM | Positive | Login sukses dengan kredensial valid | Identifier email valid & password benar | `200 OK` | Mengembalikan access token JWT valid (exp: 900s) dan refresh token hash di DB. |
| **TC-POS-02** | IAM | Positive | Rotasi refresh token sukses | Refresh token valid dalam masa aktif | `200 OK` | Token lama dihanguskan, token baru diterbitkan, session updated_at bertambah. |
| **TC-POS-03** | CRM | Positive | Pembuatan pelanggan baru dengan kontak primer | Nama PT valid, HP valid, 1 kontak `is_primary: true` | `201 Created` | PII terenkripsi AES-256 di DB, blind index terhitung, kontak tersimpan. |
| **TC-POS-04** | Ordering | Positive | Pembuatan draft pesanan dengan breakdown ukuran valid | Customer ID aktif, deadline H+10, breakdown S:10, M:20 (total: 30) | `201 Created` | Order number 10-char Base-36 ter-generate, status `draft`, subtotal terhitung akurat. |
| **TC-POS-05** | Ordering | Positive | Konfirmasi pesanan draft ke confirmed | Catatan konfirmasi valid dari Admin | `200 OK` | Status order beralih `draft -> confirmed`, DP target 50% terkalkulasi di DB. |
| **TC-POS-06** | Ordering | Positive | Upload dan review desain disetujui | Mockup file path valid & proof screenshot WhatsApp dilampirkan | `200 OK` | Status desain beralih `draft -> approved`, mencatat reviewer user ID. |
| **TC-POS-07** | Billing | Positive | Pencatatan pembayaran DP 50% | Order ID confirmed, nominal = 50% total order, bukti transfer ada | `201 Created` | Record pembayaran tersimpan status `recorded`, order paid_amount belum terakumulasi. |
| **TC-POS-08** | Billing | Positive | Verifikasi pembayaran DP oleh Owner | Payment ID status recorded | `200 OK` | Status bayar `verified`, akumulasi paid_amount naik, order beralih ke `in_production`. |
| **TC-POS-09** | Production| Positive | Penugasan operator pada tahap cutting | Production ID valid, operator ID aktif role prod_staff | `201 Created` | Record penugasan tersimpan di `prd_production_assignments`. |
| **TC-POS-10** | Production| Positive | Kemajuan tahap dari cutting ke sewing | Stage from: cutting, to: sewing, quantity_done: 30, loss: 0 | `200 OK` | Stage log tersimpan, current_stage beralih ke `sewing`, progress terbarui. |
| **TC-POS-11** | QC | Positive | Inspeksi QC lulus 100% | quantity_checked: 30, passed: 30, failed: 0, status: passed | `201 Created` | Record QC check tersimpan, item order ditandai `qc_passed`. |
| **TC-POS-12** | Billing | Positive | Pembayaran pelunasan sisa 50% | Nominal persis sisa tagihan (remaining balance) | `201 Created` | Setelah diverifikasi, payment_status order beralih menjadi `paid`. |
| **TC-POS-13** | Fulfillment| Positive | Pembuatan pengiriman kurir pihak ketiga | Order sudah qc_passed dan paid, input kurir & resi valid | `201 Created` | Konsinyasi tersimpan status `packed`, nomor resi terekam. |
| **TC-POS-14** | Fulfillment| Positive | Transisi status pengiriman ke delivered | Update status: delivered, timeline terbarui | `200 OK` | Status order beralih menjadi terminal `delivered`, pesanan selesai. |
| **TC-NEG-01** | IAM | Negative | Login gagal dengan password salah | Identifier valid, password sembarang | `401 Unauthorized` | Problem type `unauthenticated`, increment failed login counter. |
| **TC-NEG-02** | IAM | Negative | Akses endpoint terproteksi tanpa Bearer token | Header Authorization dihilangkan | `401 Unauthorized` | Problem type `unauthenticated`, request ditolak di layer middleware. |
| **TC-NEG-03** | IAM | Negative | Staff produksi mencoba membuat user baru | Token role `production_staff` memanggil `POST /iam/users` | `403 Forbidden` | Problem type `unauthorized`, aksi dicegah role guard. |
| **TC-NEG-04** | CRM | Negative | Pembuatan pelanggan tanpa kontak primer | Kontak array berisi 2 kontak, keduanya `is_primary: false` | `422 Unprocessable` | Problem type `validation_failed`, detail: exactly one primary contact required. |
| **TC-NEG-05** | Ordering | Negative | Pembuatan order untuk pelanggan blacklisted | Customer ID dengan status `blacklisted` | `422 Unprocessable` | Ditolak domain invariant: customer tidak eligible untuk order baru. |
| **TC-NEG-06** | Ordering | Negative | Konfirmasi order tanpa item terdaftar | Payload order tanpa array `items` | `422 Unprocessable` | Problem type `validation_failed`, minimal 1 item diperlukan. |
| **TC-NEG-07** | Ordering | Negative | Deadline pesanan kurang dari lead time minimum | Deadline diinput H+1 (esok hari) | `422 Unprocessable` | Ditolak validasi: deadline harus minimal H+3 hari kerja. |
| **TC-NEG-08** | Production| Negative | Memajukan tahap melompati urutan sah | Stage from: cutting, to: finishing (tanpa sewing) | `409 Conflict` | Problem type `state_conflict`, transisi urutan tahap tidak valid. |
| **TC-NEG-09** | Production| Negative | Memajukan tahap saat job berstatus blocked | Advance dipanggil pada job dengan `status = 'blocked'` | `409 Conflict` | Problem type `state_conflict`, wajib resolve blocker terlebih dahulu. |
| **TC-NEG-10** | QC | Negative | Penjumlahan kuantitas QC tidak cocok | checked: 50, passed: 40, failed: 5 (total hanya 45) | `422 Unprocessable` | Ditolak validasi: `quantity_checked != passed + failed`. |
| **TC-NEG-11** | Billing | Negative | Pembayaran melebihi sisa tagihan (overpay) | Sisa tagihan Rp 1.000.000, nominal bayar diinput Rp 1.500.000 | `422 Unprocessable` | Ditolak validasi: amount exceeds remaining balance. |
| **TC-NEG-12** | Fulfillment| Negative | Rilis pengiriman saat pesanan belum lunas | Order berstatus `unpaid` atau `partial` | `422 Unprocessable` | Problem type `payment_gate_locked`, barang ditahan sampai lunas. |
| **TC-BND-01** | Ordering | Boundary | Breakdown ukuran batas kuantitas minimum | Total quantity = 1 pcs (S: 1) | `201 Created` | Lolos batas kuantitas minimum pesanan satuan/sampel. |
| **TC-BND-02** | Ordering | Boundary | Breakdown ukuran batas kuantitas nol | S: 0, M: 0, total_quantity = 0 | `422 Unprocessable` | Ditolak validasi: kuantitas item pesanan minimal 1. |
| **TC-BND-03** | Billing | Boundary | Pembayaran nominal terkecil yang sah | Nominal transaksi = 1 (Rp 1) | `201 Created` | Diterima sebagai pembayaran valid terkecil pada tipe data BIGINT. |
| **TC-BND-04** | Billing | Boundary | Pembayaran nominal nol atau negatif | Nominal transaksi = 0 atau -50000 | `422 Unprocessable` | Ditolak validasi: amount harus bilangan bulat positif > 0. |
| **TC-BND-05** | Production| Boundary | Overclaim kuantitas produksi batas atas | Target order = 100, kuantitas dilaporkan = 101 | `422 Unprocessable` | Problem type `overclaim_rejected`, ditolak tepat pada n+1. |
| **TC-SEC-01** | IAM | Security | SQL Injection pada form login identifier | Input: `' OR 1=1; --` pada identifier | `401 Unauthorized` | Ditangani aman oleh parameter binding `sqlx`, tidak ada error syntax SQL. |
| **TC-SEC-02** | IAM | Security | Manipulasi IP address via client payload | Client mengirim `ip_address: "10.0.0.1"` | `200 OK` (Ignored) | Backend mengabaikan field payload dan mencatat real IP dari socket. |
| **TC-SEC-03** | Production| Security | IDOR advance job milik operator lain | Operator A memajukan job yang ditugaskan ke Operator B | `403 Forbidden` | Ditolak oleh ABAC policy: user bukan assignee dari job. |
| **TC-SEC-04** | Billing | Security | Replay attack refresh token kadaluarsa | Menggunakan refresh token yang telah dirotasi | `401 Unauthorized` | Deteksi token reuse terpicu, seluruh sesi user otomatis dihanguskan. |
| **TC-SEC-05** | Supporting| Security | Path traversal pada nama file upload | file_name: `../../../../etc/passwd` | `422 Unprocessable` | Sanitasi path membuang karakter separator, hanya mengambil basename aman. |
| **TC-LOD-01** | Ordering | Load Test | 1.000 concurrent request pembuatan pesanan | 1.000 thread paralel memanggil `POST /ordering/orders` | `201 Created` | P95 latency < 150ms, zero deadlocks, order number tetap unik tanpa tabrakan. |
| **TC-LOD-02** | Billing | Load Test | Race condition ganda pada pembayaran yang sama | 20 request paralel memanggil bayar DP pada 1 order | 1x `201`, 19x `409/422` | Row lock `FOR UPDATE` menjamin saldo paid_amount tidak overpaid. |
| **TC-INT-01** | Cross-Domain| Integration | Siklus lengkap Pesanan -> DP -> Produksi SPK | Flow: Confirm Order -> Pay DP -> Verify DP | `200 OK` | Event `bil.payment_verified` sukses men-trigger SPK cutting otomatis. |
| **TC-INT-02** | Cross-Domain| Integration | Siklus QC Rework kembali ke Lantai Jahit | Flow: QC Check failed -> Rework -> Stage sewing | `200 OK` | SPK produksi kembali aktif di tahap sewing dengan flag `is_rework: true`. |
| **TC-UAT-01** | End-to-End| UAT | Pemesanan Kaos Polo 100 pcs hingga Serah Terima | Flow lengkap dari input CRM hingga Delivered Kurir | `200/201` | Seluruh gate (Desain, DP, QC, Pelunasan, Surat Jalan) tereksekusi mulus. |

---

## 10. Production Readiness Checklist

Checklist kesiapan operasional sebelum aplikasi SewERP dapat dideploy ke lingkungan *production*.

### 10.1 Observabilitas & Monitoring
- [ ] **Structured JSON Logging**: Seluruh log backend Axum diformat dalam JSON standar (timestamp, level, trace_id, span_id, context, message) via crate `tracing-subscriber`.
- [ ] **PII Masking Filter**: Middleware logging secara otomatis menyamarkan string sensitif (`password`, `access_token`, `refresh_token`, `phone`, `email`).
- [ ] **Prometheus Metrics Exporter**: Endpoint `/metrics` mengekspos metrik performa: HTTP request duration histogram (P50, P95, P99), active database connections, outbox lag, dan memory consumption.
- [ ] **Sentry Error Tracking**: Tangkap unhandled panic dan internal server error 500 secara real-time dengan melampirkan context stacktrace.

### 10.2 Keamanan & Proteksi Runtime
- [ ] **OWASP Secure HTTP Headers**: Set `Content-Security-Policy`, `X-Frame-Options: DENY`, `X-Content-Type-Options: nosniff`, `Strict-Transport-Security: max-age=31536000`.
- [ ] **CORS Hardening**: Konfigurasi CORS hanya mengizinkan origin domain resmi (larang `Access-Control-Allow-Origin: *`).
- [ ] **Rate Limiting Engine**: Terapkan rate limit bertingkat: Publik Auth (5 req/menit), Operasional Standar (100 req/menit), Print PDF/HTML (20 req/menit).
- [ ] **Payload Size Clamping**: Batasi ukuran body request JSON maksimal 2MB, dan upload multipart maksimal 10MB via `DefaultBodyLimit`.

### 10.3 Ketahanan Data & Pemulihan Bencana (Backup & DR)
- [ ] **Continuous WAL Archiving**: Aktifkan Write-Ahead Logging (WAL) archiving ke Cloud Storage eksternal untuk kapabilitas *Point-in-Time Recovery* (PITR) hingga ketelitian menit.
- [ ] **Automated Daily Backups**: Cron job snapshot PostgreSQL harian dengan enkripsi GPG dan retensi 30 hari.
- [ ] **Disaster Recovery Target**: Tetapkan target SLO pemulihan: **RPO (Recovery Point Objective) $\le$ 15 menit**, **RTO (Recovery Time Objective) $\le$ 2 jam**.
- [ ] **Database Connection Resilience**: Konfigurasi pool SQLx: `max_connections: 50`, `min_connections: 5`, `acquire_timeout: 3s`, `idle_timeout: 10m`.

### 10.4 Pola Arsitektur Resilien & Versioning
- [ ] **Transactional Outbox Worker**: Pengiriman domain event antar context dijamin menggunakan pola *Transactional Outbox* di dalam commit transaksi database yang sama (menjamin *at-least-once delivery*).
- [ ] **Dead Letter Queue (DLQ)**: Event yang gagal diproses setelah 5x percobaan retry dialihkan ke tabel DLQ untuk investigasi teknis tanpa memblokir antrean.
- [ ] **Circuit Breaker**: Pasang circuit breaker pada integrasi layanan eksternal (WA Gateway, S3 Storage) agar kegagalan pihak ketiga tidak membuat server Axum hang.
- [ ] **SemVer & Path Versioning**: Base URL terisolasi `/api/v1/`. Setiap perubahan *breaking change* di masa depan wajib menginkremen prefix ke `/api/v2/` tanpa memutus klien lawas.

---

## 11. Final Verdict & Actionable Roadmap

### 11.1 Kesiapan Sistem (Scorecard)

| Dimensi Arsitektural | Skor (/10) | Evaluasi & Catatan Kritis |
|:---|:---:|:---|
| **Business Readiness** | **8.0 / 10** | Konsep alur bisnis konveksi dan DDD Bounded Context sangat solid dan selaras dengan realitas UMKM pakaian. Celah utama adalah belum adanya alur resmi Owner Override dan penanganan scrap kain permanen. |
| **API Design** | **7.5 / 10** | Hierarchical payload sangat terstruktur dan deskriptif. Namun penggunaan kata kerja RPC bercampur method PUT/POST perlu dirapikan, ketiadaan Idempotency Key harus segera ditambal, dan dokumentasi GET endpoint harus dilengkapi. |
| **Security** | **6.5 / 10** | Konsep enkripsi PII dan Blind Index sangat maju. Namun celah fatal seperti client-supplied IP address pada login, ketiadaan ABAC assignee check pada floor advance, dan potensi BOLA contact IDOR harus diperbaiki total sebelum rilis. |
| **Scalability** | **8.5 / 10** | Pemilihan stack Rust Axum + PostgreSQL 16 + UUIDv7 sangat tepat dan siap melayani puluhan ribu RPS. Diperlukan penyesuaian limit pagination dan isolasi penyimpanan file ke Object Storage untuk kesiapan jangka panjang. |
| **Maintainability** | **9.0 / 10** | Pemisahan Cargo Workspace modular monorepo dengan batasan dependensi compile-time sangat luar biasa. Mencegah spageti dependensi dan sangat memudahkan refactoring atau migrasi ke microservices. |
| **TOTAL KELAYAKAN** | **7.9 / 10** | **APPROVED WITH MANDATORY FIXES (Layak dikembangkan setelah revisi P0 diselesaikan)** |

---

### 11.2 Top 10 Critical Issues (Ranked by Risk)

1. **[CRITICAL] Penyerahan IP Address oleh Client pada Login Payload (`GAP-02 / SEC-01`)**: Potensi manipulasi audit trail, bypass security rate limit, dan impersonasi network.
2. **[CRITICAL] Kontradiksi Event Rilis Produksi vs Pembayaran Terverifikasi (`GAP-01`)**: Rilis jahit/potong kain terpicu oleh `payment_recorded` bukan `payment_verified`, membuka celah penipuan internal via slip transfer fiktif.
3. **[CRITICAL] Ketiadaan Mekanisme Idempotensi pada Pembayaran & Pemesanan (`API-02 / BLA-01`)**: Risiko double submit pada koneksi buruk yang menyebabkan pencatatan dobel DP atau duplikasi order.
4. **[HIGH] IDOR / BOLA pada Eksekusi Antrean Kerja Lantai Produksi (`SEC-02`)**: Ketiadaan verifikasi kepemilikan operator saat memajukan status pekerjaan memungkinkan staf memanipulasi metrik rekan kerja.
5. **[HIGH] Ketiadaan Endpoint & Kontrak Resmi File Upload (`GAP-04`)**: Ketidakjelasan cara pembuatan `file_path` desain dan slip transfer memicu risiko LFI dan upload file berbahaya.
6. **[HIGH] Ketiadaan Endpoint Owner Gate Override (`GAP-05`)**: Sistem terkunci total jika terjadi kebutuhan bisnis darurat (misal: rilis order VIP tanpa DP 50%) tanpa jalur audit resmi.
7. **[HIGH] Inkonsistensi Dokumentasi Endpoint `GET` (`GAP-03`)**: Mayoritas endpoint pengambilan data tidak memiliki kontrak skema JSON terstandarisasi.
8. **[HIGH] Risiko Replay Attack pada Rotasi Refresh Token (`SEC-04`)**: Ketiadaan family reuse detection membuka peluang pemalsuan sesi jangka panjang.
9. **[MEDIUM] Potensi Overclaim Kuantitas Produksi Borongan (`BLA-02`)**: Ketiadaan validasi akumulasi output antar-tahap memungkinkan klaim kuantitas palsu oleh penjahit.
10. **[MEDIUM] Masifnya Ukuran Payload akibat Pagination 1.000 Data (`PERF-03`)**: Alokasi memori berlebih yang dapat menyebabkan lonjakan konsumsi RAM di server dan mobile client.

---

### 11.3 Prioritas Perbaikan (Implementation Roadmap)

```mermaid
pie title Alokasi Prioritas Remediasi
    "P0 - Blocker (Pra-Development)" : 4
    "P1 - High (Pra-Production)" : 4
    "P2 - Medium (Post-Release / v1.1)" : 2
```

#### P0: Wajib Diselesaikan Sebelum Coding Backend Dimulai (Blocker)
- [ ] **P0-1**: Hapus field `client_info.ip_address` dari DTO `POST /iam/login`. Ubah implementasi untuk mengekstrak socket peer IP dari Axum `ConnectInfo`.
- [ ] **P0-2**: Koreksi definisi event `bil.payment_recorded`: Pastikan event yang memicu rilis order ke `in_production` secara eksklusif adalah `bil.payment_verified`.
- [ ] **P0-3**: Definisikan header wajib `Idempotency-Key` pada `POST /billing/payments`, `POST /billing/refunds`, dan `POST /ordering/orders`. Rancang tabel idempotensi di schema `supporting`.
- [ ] **P0-4**: Tambahkan endpoint upload file terpusat: `POST /api/v1/supporting/uploads` (multipart/form-data) dengan validasi MIME magic bytes, size cap 10MB, dan penyimpanan hash SHA-256.

#### P1: Wajib Diselesaikan Sebelum Rilis ke Production Staging
- [ ] **P1-1**: Terapkan *Attribute-Based Access Control* (ABAC) pada seluruh endpoint `/production/jobs/{id}/*` untuk memvalidasi operator assignment ID.
- [ ] **P1-2**: Bangun endpoint resmi Owner Override: `POST /api/v1/ordering/orders/{id}/override-gate` dengan audit trail ketat.
- [ ] **P1-3**: Lengkapi seluruh skema response JSON endpoint `GET` (List & Detail) di dokumen kontrak API.
- [ ] **P1-4**: Terapkan *Refresh Token Family Rotation* dengan deteksi token reuse otomatis pada konteks IAM.
- [ ] **P1-5**: Pasang validasi anti-overclaim pada handler produksi: `quantity_done(N) + loss(N) <= quantity_done(N-1)`.
- [ ] **P1-6**: Turunkan limit pagination dari 1.000 menjadi maksimal 100 data per halaman.

#### P2: Boleh Disempurnakan Pasca Rilis MVP (Roadmap v1.1)
- [ ] **P2-1**: Migrasi pagination pada tabel riwayat audit dan notifikasi ke *Keyset / Cursor-based Pagination*.
- [ ] **P2-2**: Implementasikan pemulihan akun mandiri (Self-service Password Reset via WhatsApp OTP).
- [ ] **P2-3**: Ekspor laporan keuangan dan operasional berkala via asynchronous background worker ke format Excel/PDF.
