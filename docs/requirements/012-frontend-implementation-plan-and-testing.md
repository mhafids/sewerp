# SewERP — Master Frontend Implementation Plan, Granular Tasks (WBS), Unit Tests & E2E Testing Specification

> **Document ID**: `012-frontend-implementation-plan-and-testing.md`  
> **Version**: 1.0 (Production Pre-Implementation Master Blueprint — Code-Free Execution Plan)  
> **Date**: 2026-11-28 · **Status**: Authoritative Master Plan  
> **Target Stack**: SolidJS 1.8+ (Fine-Grained Reactivity / Zero-VDOM) · TypeScript 5.4+ · TailwindCSS 3.4+ · Bun 1.4+ · Vite 5.2+  
> **Testing Stack**: Vitest 1.6+ · `@solidjs/testing-library` · `jsdom` · Playwright 1.44+ (Desktop & Mobile Floor Emulation)  
> **Direct Cross-References**:
> - [001-SRS](001-SRS.md) (Software Requirements Specification)
> - [002-Challenge](002-challenge-requirement.md) (Confectionery Production Pain Points & Edge Cases)
> - [003-Business-Flow](003-business-status-flow.md) (Authoritative State Machines & Hard Business Gates)
> - [004-ERD](004-erd-database.md) & [004a-Order-Number](004a-order-number-spec.md) (Database Schema & Base-36 Numbers)
> - [005-API](005-api-contract.md) (Hierarchical REST Contract & Problem Details RFC 7807)
> - [006-UI/UX](006-ui-ux-sitemap-wireframe.md) (Decoupled UI/UX Sitemap, Component Wireframes & Ergonomics)
> - [007-Architecture](007-technical-architecture.md) (Decoupled DDD & SolidJS Modular Architecture)
> - [008-DDD](008-ddd-bounded-contexts.md) (Bounded Context Cards & Invariants)
> - [009-QA-Review](009-qa-api-contract-review.md) (Pre-Implementation QA Audit & Security Mitigations)
> - [010-Backend-Plan](010-backend-implementation-plan-and-qc.md) (Master Backend Implementation Plan & WBS)
> - [011-API-Testing-QA](011-api-testing-plan-task-and-qa-matrix.md) (Master API Testing Plan & QA Matrix)

---

## 1. Executive Summary & Frontend Architecture Philosophy

Dokumen ini adalah **cetak biru implementasi frontend (*Frontend Implementation & Quality Engineering Master Blueprint*)** untuk platform **SewERP**. Sesuai direktif perancangan, dokumen ini disusun dengan prinsip **"No Code First, Specification-Driven Development"** — seluruh rencana struktur direktori, komponen, pengelolaan state, pengujian unit, dan pengujian end-to-end (E2E) dijabarkan secara terperinci sebelum penulisan kode dimulai.

SewERP mendigitalkan operasional bengkel konveksi pakaian (UMKM hingga skala menengah) di Indonesia. Antarmuka pengguna (UI) dirancang secara spesifik untuk melayani **dua postur operasional yang bertolak belakang (*Dual-Posture Ergonomics*)**:

```mermaid
flowchart TD
    subgraph DualPosture["Dual-Posture Ergonomics Architecture"]
        Desktop["Postur 1: Administrative & Executive Hub<br/>(Desktop / Tablet ≥ 1024px)<br/>• Role: Owner, Admin, Finance<br/>• Karakter: Kepadatan info tinggi, tabel multi-kolom, shortcut Ctrl+K<br/>• Hard Release Gates: DP 50% & Pelunasan 100%"]
        Mobile["Postur 2: Factory Floor & QC Portal<br/>(Mobile PWA ≤ 768px)<br/>• Role: Operator Potong/Jahit/Finishing, QC Inspector<br/>• Karakter: Target sentuh ≥ 48px, kontras tinggi, modal stepper numerik<br/>• Offline Caching: Buffer antrean lokal IndexedDB"]
    end

    subgraph SolidEngine["SolidJS Fine-Grained Reactive Engine"]
        Signals["createSignal: Scalar & UI Toggles"]
        Stores["createStore: Deeply Nested Reactive Matrix (Size Matrix Breakdown)"]
        Resources["createResource: Suspense Queries & Automatic Cache Revalidation"]
    end

    Desktop --> SolidEngine
    Mobile --> SolidEngine
```

### 1.1 Prinsip Fundamental Frontend SewERP

1. **Fine-Grained Reactivity (Zero Virtual DOM Overhead)**:
   Menggunakan **SolidJS** di mana update komponen langsung memanipulasi simpul DOM riil tanpa proses rekonsiliasi VDOM. Sangat krusial pada tabel matriks ukuran pakaian yang dinamis (Ukuran $\times$ Kuantiti $\times$ Subtotal), di mana perubahan kuantiti pada satu sel ukuran tidak me-render ulang baris atau komponen induk lainnya.
2. **Dual-Posture Responsive Adaptation**:
   Bukan sekadar responsif fluid biasa, melainkan diferensiasi layout fungsional:
   - **Desktop Hub**: Navigasi sidebar, tabel data rapat, dialog modal split-screen, pintasan keyboard `Ctrl+K`.
   - **Floor PWA**: Tombol aksi ibu jari (bottom action sheet), target sentuh $\ge 48\times 48\text{px}$, stepper kuantiti (`+1`, `+5`, `+10`, `Semua`), dan kamera upload bukti cacat.
3. **Resilient Network & Transparent Auth Interceptors**:
   - Access token disimpan strictly di **RAM (in-memory)** untuk mencegah eksfiltrasi kredensial via serangan XSS. Refresh token disimpan dalam `HttpOnly` Secure Cookie.
   - Menggunakan **Mutex Refresh Queue**: Jika beberapa request API paralel menerima respons `401 Unauthorized`, request ditahan dalam antrean mutex sementara 1 request refresh dieksekusi, kemudian seluruh antrean diulang secara transparan tanpa mengganggu pengguna.
   - Parsing standar respons error **RFC 7807 Problem Details** untuk menghasilkan pesan toast dan penandaan field form yang bermasalah secara visual.
   - Injeksi otomatis header `Idempotency-Key: <UUIDv7>` pada setiap mutasi finansial dan pembuatan pesanan untuk mencegah *double submit*.
4. **Offline Action Buffering (Floor Resilience)**:
   Di lantai pabrik dengan koneksi Wi-Fi/seluler yang tidak stabil, pemajuan tahapan produksi (`advance-stage`) dan pelaporan kendala (`issue`) disimpan sementara di browser (`IndexedDB` / `localStorage`). Indikator `[ ⚡ Tersimpan Offline ]` ditampilkan hingga koneksi pulih dan sistem otomatis melakukan sinkronisasi ulang.
5. **Print-Ready Physical Artifacts (`@media print`)**:
   Menyediakan tampilan cetak langsung tanpa bergantung pada library PDF eksternal yang berat:
   - **Surat Perintah Kerja (SPK) Pabrik**: A4/A5 dengan barcode Base-36 order number dan matriks ukuran per size.
   - **Faktur / Kwitansi Resmi**: Format invoice A4/A5 siap cetak dan tombol salin pesan ringkasan WA untuk penagihan instan.
   - **Surat Jalan (Delivery Note)**: Format 3 rangkap siap cetak untuk ekspedisi dan arsip gudang.

---

## 2. Directory Structure & Modular Domain Slices

Frontend disusun menggunakan arsitektur **Feature-Sliced Modular Architecture** yang memetakan langsung ke 8 Bounded Context backend:

```
frontend/
├── bunfig.toml
├── package.json
├── tsconfig.json
├── vite.config.ts
├── tailwind.config.cjs
├── postcss.config.cjs
├── index.html
├── public/
│   ├── favicon.ico
│   ├── manifest.json                          # PWA Web App Manifest
│   └── icons/                                 # PWA app icons (192px, 512px)
│
├── tests/                                     # ── Playwright E2E Test Suite ──
│   ├── playwright.config.ts
│   ├── fixtures/                              # Auth state, mock backend API, seed data
│   │   ├── auth.fixture.ts
│   │   └── seed-data.ts
│   └── e2e/
│       ├── e2e-01-golden-path.spec.ts         # Full Lifecycle Intake -> Delivery
│       ├── e2e-02-qc-rework-loop.spec.ts      # QC defect & sewing rework
│       ├── e2e-03-release-gates.spec.ts       # Hard gates: DP 50% & Full Payment
│       ├── e2e-04-floor-offline.spec.ts       # Mobile Floor PWA offline sync
│       └── e2e-05-rbac-security.spec.ts       # Role-based route & action guards
│
└── src/
    ├── index.tsx                              # Application entry point & router mount
    ├── App.tsx                                # Root shell, Toast container, Global Layout
    │
    ├── assets/                                # SVG logos, static illustrations
    │
    ├── shared/                                # ── Domain-Agnostic Primitives ──
    │   ├── api/
    │   │   ├── client.ts                      # Fetch wrapper with interceptors & RFC 7807
    │   │   ├── endpoints.ts                   # Centralized API URI dictionary
    │   │   └── types.ts                       # RFC 7807 ProblemDetails, Pagination meta
    │   ├── components/
    │   │   ├── ui/                            # Button, Input, Modal, Badge, Dropdown, Tabs
    │   │   ├── feedback/                      # ShimmerSkeleton, EmptyState, ToastAlert
    │   │   ├── layout/                        # DesktopHeader, SidebarNav, MobileBottomNav
    │   │   ├── print/                         # PrintLayout, BarcodeSvg
    │   │   └── guards/                        # ProtectedRoute, RoleGuard
    │   ├── hooks/
    │   │   ├── useAuth.ts                     # Auth context & reactive session accessor
    │   │   ├── useToast.ts                    # Imperative toast dispatcher
    │   │   ├── useMediaQuery.ts               # Viewport detection (isDesktop, isMobile)
    │   │   └── useOfflineQueue.ts             # IndexedDB mutation buffer & auto-sync
    │   └── utils/
    │       ├── currency.ts                    # formatRupiah(amount: number | bigint)
    │       ├── date.ts                        # formatDateIndo(dateStr), formatRelativeDeadline
    │       ├── orderNumber.ts                 # validateOrderNumber(base36Str)
    │       └── waTemplates.ts                 # generateWaBillingText, generateWaSpkSummary
    │
    └── modules/                               # ── Domain Feature Slices (1:1 with Backend) ──
        ├── auth/                              # IAM: Login, Profile, User Admin
        │   ├── components/                    # LoginForm, UserTable, UserCreateModal
        │   ├── pages/                         # LoginPage, ProfilePage, UsersAdminPage
        │   ├── services/                      # auth.service.ts
        │   └── stores/                        # session.store.ts
        │
        ├── crm/                               # Customer Management & Encrypted Lookups
        │   ├── components/                    # CustomerTable, CustomerModal, ContactList
        │   ├── pages/                         # CustomerListPage, CustomerDetailPage
        │   ├── services/                      # customer.service.ts
        │   └── types/                         # customer.types.ts
        │
        ├── ordering/                          # Sales Orders, Size Matrix, Design Approval
        │   ├── components/                    # SizeMatrixGrid, OrderItemCard, DesignModal,
        │   │                                  # GateOverrideModal, SpkPrintPreview
        │   ├── pages/                         # OrderListPage, OrderCreatePage,
        │   │                                  # OrderDetailPage, PrintSpkPage
        │   ├── services/                      # order.service.ts, design.service.ts
        │   ├── stores/                        # order-form.store.ts (Reactive Matrix Store)
        │   └── types/                         # order.types.ts
        │
        ├── production/                        # Floor Management, Work Orders & Stage FSM
        │   ├── components/                    # FloorTaskCard, QuickStepperModal,
        │   │                                  # BlockerReportSheet, BarcodeScannerModal
        │   ├── pages/                         # FloorQueuePage (Mobile), ProductionMasterPage
        │   ├── services/                      # production.service.ts
        │   └── types/                         # production.types.ts
        │
        ├── qc/                                # Quality Control Inspection & Defect Logging
        │   ├── components/                    # DefectTallyWidget, CameraUploadPreview,
        │   │                                  # ReworkDispositionModal
        │   ├── pages/                         # QCQueuePage, QCCheckPage
        │   ├── services/                      # qc.service.ts
        │   └── types/                         # qc.types.ts
        │
        ├── billing/                           # Invoices, Payments, DP 50% & Kwitansi
        │   ├── components/                    # PaymentRecordModal, PaymentLedgerTable,
        │   │                                  # InvoicePrintPreview, VoidPaymentModal
        │   ├── pages/                         # PaymentListPage, PrintInvoicePage
        │   ├── services/                      # billing.service.ts
        │   └── types/                         # billing.types.ts
        │
        ├── fulfillment/                       # Shipments, Courier Tracking, Surat Jalan
        │   ├── components/                    # DispatchGateModal, CourierSelect,
        │   │                                  # DeliveryNotePrintPreview
        │   ├── pages/                         # ShipmentListPage, PrintDeliveryNotePage
        │   ├── services/                      # fulfillment.service.ts
        │   └── types/                         # fulfillment.types.ts
        │
        └── dashboard/                         # Executive & Operations Command Centers
            ├── components/                    # KpiCard, FunnelPipelineWidget,
            │                                  # UrgentOrdersWidget, CommandPalette (Ctrl+K)
            ├── pages/                         # OwnerDashboardPage, AdminDashboardPage
            └── services/                      # dashboard.service.ts
```

---

## 3. Work Breakdown Structure (WBS): Frontend Implementation Tasks

Berikut adalah katalog tugas implementasi frontend yang terbagi dalam **9 Fase Terstruktur (Phase F-0 hingga Phase F-8)**:

```mermaid
graph TD
    F0["Phase F-0: Workspace Foundation & Design System<br/>(`TASK-F001` - `TASK-F006`)"] --> F1["Phase F-1: Auth & IAM Module<br/>(`TASK-F101` - `TASK-F105`)"]
    F0 --> F2["Phase F-2: CRM & Customer Module<br/>(`TASK-F201` - `TASK-F204`)"]
    F1 --> F3["Phase F-3: Sales & Ordering Module<br/>(`TASK-F301` - `TASK-F307`)"]
    F2 --> F3
    F3 --> F4["Phase F-4: Production Floor Mobile Module<br/>(`TASK-F401` - `TASK-F406`)"]
    F3 --> F5["Phase F-5: Billing & Financial Module<br/>(`TASK-F501` - `TASK-F505`)"]
    F4 --> F6["Phase F-6: Quality Control Module<br/>(`TASK-F601` - `TASK-F605`)"]
    F5 --> F7["Phase F-7: Fulfillment & Logistics Module<br/>(`TASK-F701` - `TASK-F705`)"]
    F6 --> F7
    F1 --> F8["Phase F-8: Dashboard, Command Palette & Hardening<br/>(`TASK-F801` - `TASK-F806`)"]
    F7 --> F8
```

### Phase F-0: Project Setup, Tooling & Design System Foundation

| Task ID | Nama Tugas | Prasyarat | Target File / Direktori | Deskripsi & Ruang Lingkup | Kriteria Keberhasilan (Definition of Done) |
|:---|:---|:---:|:---|:---|:---|
| **TASK-F001** | **Vite + Bun + SolidJS + TypeScript Setup** | - | `frontend/`, `package.json`, `vite.config.ts`, `tsconfig.json` | Inisialisasi template SolidJS + TypeScript dengan runtime Bun. Konfigurasi path aliases (`@/` mengarah ke `src/`), Vite chunk splitting, dan bundle visualizer. | `bun run build` sukses; server dev `bun run dev` berjalan tanpa warning. |
| **TASK-F002** | **TailwindCSS & Design Tokens Configuration** | TASK-F001 | `tailwind.config.cjs`, `src/index.css` | Konfigurasi palette warna domain (Slate, Indigo 600, Amber 600, Violet 600, Emerald 600, Teal 600), font monospace angka finansial, dan utility class untuk mobile tap target ($\ge 48\text{px}$). | Seluruh utility class token warna domain dan status badge ter-render sempurna. |
| **TASK-F003** | **API Client with Mutex Refresh & RFC 7807 Parser** | TASK-F001 | `src/shared/api/client.ts`, `src/shared/api/types.ts` | Bangun wrapper HTTP `fetch` dengan penanganan header `Authorization: Bearer`, antrean mutex token refresh transparan saat 401, injeksi `Idempotency-Key: <UUIDv7>`, dan parser respons error RFC 7807 (`ProblemDetails`). | Unit test: token refresh terpanggil tepat 1 kali saat 5 request paralel 401; RFC 7807 terurai otomatis. |
| **TASK-F004** | **Shared UI Primitives (Button, Modal, Input, Badge)** | TASK-F002 | `src/shared/components/ui/` | Bangun komponen atomic UI: `Button` (dengan variant desktop/floor dan in-flight spinner), `Input`, `Select`, `Modal`, `StatusBadge` (dengan dot indicator sesuai tabel 2.2 `006`), `Tabs`. | Komponen memiliki aksesibilitas keyboard (`aria-busy`, `focus-visible`), disabled state, dan animasi transisi halus. |
| **TASK-F005** | **Feedback Primitives (ShimmerSkeleton, EmptyState, Toast)** | TASK-F004 | `src/shared/components/feedback/` | Bangun `ShimmerSkeleton` (mirror layout card/tabel tanpa layout shift / CLS = 0), `EmptyState` (ilustrasi + judul + CTA kontekstual), dan sistem `Toast` notifikasi non-blocking. | Skeleton meniru layout tabel; toast muncul di pojok kanan atas (desktop) atau bawah (mobile). |
| **TASK-F006** | **Print Layout Framework (`@media print`)** | TASK-F002 | `src/shared/components/print/` | Bangun `PrintLayout` yang menyembunyikan sidebar, header, dan navigasi browser saat `@media print`, serta utilitas render barcode Base-36 SVG untuk SPK dan Surat Jalan. | Preview print di Chrome/Firefox mencetak dokumen bersih ukuran A4/A5 tanpa elemen UI web. |

---

### Phase F-1: Identity & Access Management (IAM) Module

| Task ID | Nama Tugas | Prasyarat | Target File / Direktori | Deskripsi & Ruang Lingkup | Kriteria Keberhasilan (Definition of Done) |
|:---|:---|:---:|:---|:---|:---|
| **TASK-F101** | **Reactive Session Store & Auth Context** | TASK-F003 | `src/modules/auth/stores/session.store.ts`, `src/shared/hooks/useAuth.ts` | Bangun reactive store SolidJS untuk menyimpan token JWT in-memory, profil user aktif (`id`, `username`, `full_name`, `email`, `roles`), serta helper permission evaluator (`hasRole('owner')`, `canAccessFloor()`). | Store reaktif memicu update UI saat user login/logout; token hilang dari RAM saat refresh tanpa cookie. |
| **TASK-F102** | **Login Page (`SCR-LOGIN`)** | TASK-F004, TASK-F101 | `src/modules/auth/pages/LoginPage.tsx`, `src/modules/auth/components/LoginForm.tsx` | Implementasikan wireframe `SCR-LOGIN` dengan input identifier (email/username), password, toggle visibilitas password, validasi sintaksis, in-flight spinner, dan penanganan error kredensial RFC 7807. | Login berhasil menyimpan token di store dan mengarahkan user sesuai rolenya (`/dashboard` atau `/production/my`). |
| **TASK-F103** | **Protected Route & Role Guard Components** | TASK-F101 | `src/shared/components/guards/ProtectedRoute.tsx`, `RoleGuard.tsx` | Buat komponen pembungkus rute yang memblokir akses ke halaman terproteksi jika user belum login, atau jika role user tidak memenuhi kriteria izin (contoh: hanya `OWNER` untuk manajemen user). | Navigasi tidak sah otomatis me-redirect ke `/login` atau menampilkan halaman `403 Forbidden`. |
| **TASK-F104** | **User Profile & Password Update Page (`SCR-PROFILE`)** | TASK-F104 | `src/modules/auth/pages/ProfilePage.tsx` | Halaman pengaturan profil mandiri: lihat data diri, ubah nama lengkap/telepon, dan ganti password dengan input password lama + konfirmasi password baru. | Validasi form menolak konfirmasi password yang tidak cocok; toast sukses saat password terbarui. |
| **TASK-F105** | **User Management Admin Table (`SCR-USER-LIST`)** | TASK-F103, TASK-F005 | `src/modules/auth/pages/UsersAdminPage.tsx`, `UserCreateModal.tsx` | Khusus role `OWNER`: tabel daftar staf konveksi, pagination, filter role, tombol aktifkan/nonaktifkan user, dan modal buat user baru dengan multi-role assignment. | Owner dapat membuat akun operator baru dengan role jamak (`['production_staff', 'qc_staff']`). |

---

### Phase F-2: CRM & Customer Management Module

| Task ID | Nama Tugas | Prasyarat | Target File / Direktori | Deskripsi & Ruang Lingkup | Kriteria Keberhasilan (Definition of Done) |
|:---|:---|:---:|:---|:---|:---|
| **TASK-F201** | **Customer Table & Blind-Index Search (`SCR-CUST-LIST`)** | TASK-F004, TASK-F005 | `src/modules/crm/pages/CustomerListPage.tsx`, `CustomerTable.tsx` | Tabel master pelanggan dengan debounced search input (mencari nama atau nomor telepon via blind index backend), badge status (`active`, `blacklisted`), pagination, dan skeleton loading. | Input pencarian nomor telepon `0812...` mengirim query blind index ke backend dan menampilkan hasil instan. |
| **TASK-F202** | **Customer Create/Edit Modal (`SCR-CUST-FORM`)** | TASK-F201 | `src/modules/crm/components/CustomerModal.tsx` | Modal form tambah/ubah pelanggan: nama pelanggan, telepon, email, alamat lengkap, dan daftar kontak person sekunder dengan penanda tepat 1 kontak primer. | Form memvalidasi format nomor HP Indonesia (`08...`); mencegah submit ganda saat in-flight. |
| **TASK-F203** | **Customer Detail & Order History (`SCR-CUST-DETAIL`)** | TASK-F201 | `src/modules/crm/pages/CustomerDetailPage.tsx` | Tampilan 2 kolom: profil pelanggan terdekripsi di sisi kiri, dan riwayat pesanan (LTV, total pesanan, outstanding balance) di sisi kanan. | Data PII terdekripsi ditampilkan aman; riwayat order terhubung ke detail order. |
| **TASK-F204** | **Customer Duplicate Detection & Merge UI** | TASK-F202 | `src/modules/crm/components/CustomerMergeModal.tsx` | Peringatan visual jika nomor telepon yang diinput sudah ada di sistem. Fitur khusus Owner untuk menggabungkan dua record pelanggan duplikat (`surviving_id`). | Menampilkan dialog konfirmasi dampak penggabungan order sebelum mengeksekusi merge. |

---

### Phase F-3: Sales & Ordering Module

| Task ID | Nama Tugas | Prasyarat | Target File / Direktori | Deskripsi & Ruang Lingkup | Kriteria Keberhasilan (Definition of Done) |
|:---|:---|:---:|:---|:---|:---|
| **TASK-F301** | **Reactive Nested Size Matrix Store** | TASK-F001 | `src/modules/ordering/stores/order-form.store.ts` | Bangun `createStore` SolidJS untuk mengelola state pesanan berjenjang: items $\times$ spesifikasi bahan $\times$ matriks ukuran (`XS, S, M, L, XL, 2XL, 3XL, 4XL, CUSTOM`). Menyediakan derived computations murni: total kuantiti per item, subtotal item, grand total order, dan target DP 50%. | Mutasi kuantiti ukuran `L` pada item 1 langsung memperbarui subtotal tanpa re-render item 2; DP 50% terkalkulasi otomatis. |
| **TASK-F302** | **Order Intake Split-Screen Form (`SCR-ORD-FORM`)** | TASK-F301, TASK-F202 | `src/modules/ordering/pages/OrderCreatePage.tsx`, `SizeMatrixGrid.tsx` | Wireframe `SCR-ORD-FORM`: Dropdown pelanggan (dengan quick-create pelanggan baru), pemilih deadline (validasi $\ge 3$ hari ke depan), tabel dinamis matriks ukuran, kalkulasi harga satuan, dan tombol simpan draft / konfirmasi pesanan. | User dapat menambah multi-item pesanan (Kaos Polo + Jaket) dengan rincian ukuran berbeda dalam 1 formulir. |
| **TASK-F303** | **Order Catalog & Filter Tabs (`SCR-ORD-LIST`)** | TASK-F004, TASK-F005 | `src/modules/ordering/pages/OrderListPage.tsx` | Tabel katalog pesanan dengan tab filter cepat (`Semua`, `Menunggu DP`, `Produksi`, `QC`, `Siap Kirim`), sorting deadline terdekat, indikator status bisnis, dan kolom nomor order Base-36 10 karakter (`1ZTI8TUUYR`). | Filter tab memicu query backend dengan parameter status yang tepat; shimmer skeleton tampil saat loading. |
| **TASK-F304** | **Composite Order Command Center (`SCR-ORD-DETAIL`)** | TASK-F303 | `src/modules/ordering/pages/OrderDetailPage.tsx` | Dashboard pesanan terpadu dengan status gate stepper (`1. Konfirmasi` $\rightarrow$ `2. Desain ACC` $\rightarrow$ `3. DP 50%` $\rightarrow$ `4. Produksi` $\rightarrow$ `5. Kirim`), serta 4 widget modular: `OrderItemsWidget`, `OrderBillingWidget`, `OrderProductionWidget`, `OrderFulfillmentWidget`. | Status gate stepper menampilkan visual hijau untuk gate yang lolos dan visual gembok terkunci untuk gate tertahan. |
| **TASK-F305** | **Design Review & WhatsApp ACC Upload Modal (`SCR-DES-REVIEW`)** | TASK-F304 | `src/modules/ordering/components/DesignModal.tsx` | Galeri mockup desain per item pesanan, histori versi desain (`v1, v2`), upload bukti ACC WhatsApp pelanggan (gambar screenshot/PDF), dan form persetujuan desain oleh Admin/Owner. | Desain tidak dapat diubah ke `approved` jika bukti screenshot ACC WhatsApp belum diunggah. |
| **TASK-F306** | **Printable Physical SPK Work Order (`SCR-ORD-PRINT-SPK`)** | TASK-F006, TASK-F304 | `src/modules/ordering/pages/PrintSpkPage.tsx` | Tampilan cetak Surat Perintah Kerja fisik ukuran A4/A5: Barcode Base-36 order number, instruksi potong, spesifikasi kain/sablon/bordir, dan tabel matriks ukuran per size yang jelas untuk operator lantai pabrik. | Layout cetak mematuhi standar printer laser dan dot matrix; barcode terbaca oleh scanner optik. |
| **TASK-F307** | **Owner Emergency Gate Override Modal** | TASK-F304 | `src/modules/ordering/components/GateOverrideModal.tsx` | Dialog khusus Owner untuk membuka gembok produksi (tanpa DP 50%) atau gembok pengiriman (tanpa pelunasan) dengan input alasan bisnis wajib dan konfirmasi keamanan. | Aksi override mencatat alasan ke audit log dan seketika membuka status order ke fase berikutnya. |

---

### Phase F-4: Production Workshop Floor Module (Mobile PWA & Desktop)

| Task ID | Nama Tugas | Prasyarat | Target File / Direktori | Deskripsi & Ruang Lingkup | Kriteria Keberhasilan (Definition of Done) |
|:---|:---|:---:|:---|:---|:---|
| **TASK-F401** | **Floor Operator Mobile Taskboard (`SCR-PROD-MY`)** | TASK-F004, TASK-F103 | `src/modules/production/pages/FloorQueuePage.tsx`, `FloorTaskCard.tsx` | Tampilan mobile khusus operator (≤768px): Card pekerjaan aktif berukuran besar, label tahapan (`Potong`, `Sablon`, `Jahit`, `Finishing`), progress bar, dan 3 tombol aksi utama dengan tinggi $\ge 48\text{px}$ di area jangkauan ibu jari. | Operator hanya melihat SPK yang ditugaskan kepada dirinya; UI responsif dan nyaman digunakan dengan satu tangan. |
| **TASK-F402** | **Tactile Quick Numeric Stepper Bottom Sheet** | TASK-F401 | `src/modules/production/components/QuickStepperModal.tsx` | Modal bottom sheet untuk mencatat kuantiti selesai: Tombol cepat `+1`, `+5`, `+10`, dan `Selesaikan Sisa (N Pcs)` dengan perlindungan *double-tap prevention* dan konfirmasi visual haptik/animasi. | Mencegah input kuantiti melebihi target pesanan; tombol submit berubah loading saat request dikirim. |
| **TASK-F403** | **Floor Blocker / Issue Reporting Sheet** | TASK-F401 | `src/modules/production/components/BlockerReportSheet.tsx` | Bottom sheet pelaporan kendala lantai pabrik: Chip preset (`Bahan Kurang`, `Mesin Rusak`, `Jarum Patah`, `Kain Cacat`), input catatan kendala, dan tombol "Lapor Kendala Sekarang". | Mengubah status SPK menjadi `blocked` dengan badge merah mencolok dan mengirim notifikasi ke Supervisor/Owner. |
| **TASK-F404** | **Floor Barcode Scanner Modal** | TASK-F401 | `src/modules/production/components/BarcodeScannerModal.tsx` | Fitur scan barcode fisik SPK menggunakan kamera HP (menggunakan library ringan `@zxing/browser` atau HTML5 Video Stream) untuk langsung membuka pekerjaan terkait tanpa mengetik nomor order. | Scanner membaca barcode Base-36 dalam $< 500\text{ms}$ dan otomatis mengarahkan ke SPK terkait. |
| **TASK-F405** | **Offline Mutation Buffer with IndexedDB** | TASK-F401, TASK-F003 | `src/shared/hooks/useOfflineQueue.ts` | Mekanisme buffering offline: Jika jaringan lantai pabrik terputus, aksi pemajuan tahapan disimpan ke IndexedDB dengan status `pending_sync` dan indikator `[ ⚡ Tersimpan Offline ]`. Saat online kembali, antrean disinkronkan otomatis. | Aksi operator tidak hilang saat koneksi internet mati; tersinkronisasi mulus saat online kembali. |
| **TASK-F406** | **Desktop Workshop Master Kanban / Queue (`SCR-PROD-LIST`)** | TASK-F004, TASK-F303 | `src/modules/production/pages/ProductionMasterPage.tsx` | Tampilan desktop untuk Manajer Produksi/Admin: Papan Kanban atau tabel matriks seluruh SPK yang aktif di workshop, visualisasi bottleneck antrean jahit/sablon, dan form reassign operator. | Manajer dapat memindahkan tugas antar-operator dan melihat akumulasi SPK yang tertahan. |

---

### Phase F-5: Quality Control (QC) Module

| Task ID | Nama Tugas | Prasyarat | Target File / Direktori | Deskripsi & Ruang Lingkup | Kriteria Keberhasilan (Definition of Done) |
|:---|:---|:---:|:---|:---|:---|
| **TASK-F501** | **QC Queue Card List (`SCR-QC-QUEUE`)** | TASK-F004, TASK-F103 | `src/modules/qc/pages/QCQueuePage.tsx` | Daftar tumpukan batch pakaian yang telah menyelesaikan tahap finishing dan menunggu inspeksi mutu. Menampilkan kuantiti batch, nomor SPK, dan foto spesifikasi desain. | Staf QC dapat memilih batch yang siap diperiksa; filter status `pending_inspection`, `rework_queue`. |
| **TASK-F502** | **QC Touch Inspection Form (`SCR-QC-FORM`)** | TASK-F501 | `src/modules/qc/pages/QCCheckPage.tsx`, `DefectTallyWidget.tsx` | Formulir inspeksi mutu ramah sentuh: Input kuantiti lulus (*pass*) dan cacat (*failed*), kalkulator otomatis penyeimbang kuantiti ($pass + failed = total$), dan selektor taksonomi cacat (jahitan, ukuran, noda kain, warna). | Validasi matematis menolak submit jika $\sum(pass + failed) \ne total\_batch$. |
| **TASK-F503** | **Defect Photo Capture & Preview Widget** | TASK-F502 | `src/modules/qc/components/CameraUploadPreview.tsx` | Tombol akses langsung ke kamera tablet/HP untuk memotret bagian pakaian yang cacat, kompresi gambar di sisi klien (canvas resizing maks 1200px), dan preview thumbnail foto cacat sebelum dikirim. | Foto terkompresi $< 1\text{MB}$ dan berhasil diunggah ke backend upload endpoint. |
| **TASK-F504** | **QC Rework Disposition & Routing Workflow** | TASK-F502 | `src/modules/qc/components/ReworkDispositionModal.tsx` | Dialog disposisi hasil QC: Jika ada pakaian cacat, tentukan target perbaikan (kirim ulang ke penjahit Joko / bagian gosok finishing), atau tandai sebagai *scrap* jika rusak permanen. | Memicu penerbitan SPK Rework otomatis dan mengembalikan kuantiti cacat ke antrean lantai produksi. |
| **TASK-F505** | **Order QC History & Inspection Trail View** | TASK-F502, TASK-F304 | `src/modules/qc/components/QCHistoryDrawer.tsx` | Panel drawer riwayat seluruh inspeksi yang pernah dilakukan pada order item, termasuk catatan revisi rework sebelumnya dan bukti foto inspeksi. | Memberikan transparansi penuh mengenai riwayat cacat dan perbaikan pesanan. |

---

### Phase F-6: Billing & Financial Module

| Task ID | Nama Tugas | Prasyarat | Target File / Direktori | Deskripsi & Ruang Lingkup | Kriteria Keberhasilan (Definition of Done) |
|:---|:---|:---:|:---|:---|:---|
| **TASK-F601** | **Payment Recording Slide-over Modal (`SCR-PAY-FORM`)** | TASK-F004, TASK-F304 | `src/modules/billing/components/PaymentRecordModal.tsx` | Formulir pencatatan pembayaran: Tombol cepat `[ Bayar DP 50% ]` dan `[ Lunasi 100% ]`, input nominal Rupiah terformat, dropdown bank tujuan (BCA, Mandiri, BRI, Kas), tanggal bayar, nomor referensi, dan upload bukti transfer. | Menolak nominal pembayaran yang melebihi sisa tagihan pesanan; mewajibkan upload bukti transfer. |
| **TASK-F602** | **Payment Ledger & Transaction Table (`SCR-PAY-LIST`)** | TASK-F004, TASK-F005 | `src/modules/billing/pages/PaymentListPage.tsx`, `PaymentLedgerTable.tsx` | Tabel buku kas transaksi pembayaran masuk: Tanggal, nomor pesanan, nama pelanggan, nominal Rupiah monospace, status verifikasi (`recorded`, `verified`, `voided`), dan tombol verifikasi bagi Owner. | Angka nominal tampil rapi dengan alignment kanan format Rupiah; Owner dapat memverifikasi pembayaran. |
| **TASK-F603** | **Payment Verification Action (Production Gate Trigger)** | TASK-F602 | `src/modules/billing/components/PaymentVerifyAction.tsx` | Aksi verifikasi pembayaran oleh Owner/Finance yang secara resmi memicu event pelepasan gembok produksi jika akumulasi pembayaran telah mencapai $\ge 50\%$. | Menampilkan alert konfirmasi bahwa verifikasi DP 50% akan membuka izin kerja lantai pabrik. |
| **TASK-F604** | **Payment Void Modal with Audit Reason (`SCR-PAY-VOID`)** | TASK-F602 | `src/modules/billing/components/VoidPaymentModal.tsx` | Khusus Owner: Form pembatalan catatan pembayaran (akibat salah ketik/mutasi tidak masuk). Tidak menghapus data lama, melainkan mencatat record void dengan alasan formal wajib. | Saldo terbayar pesanan otomatis berkurang kembali; mutasi void tercatat di buku kas. |
| **TASK-F605** | **Printable Official Invoice & WA Billing Generator (`SCR-INV-PRINT`)** | TASK-F006, TASK-F304 | `src/modules/billing/pages/PrintInvoicePage.tsx`, `src/shared/utils/waTemplates.ts` | 1. Tampilan cetak Faktur / Kwitansi resmi siap cetak A4/A5.<br>2. Tombol `[ 📋 Salin Tagihan WA ]` yang otomatis menyalin teks template penagihan WhatsApp lengkap dengan rincian DP/Pelunasan dan nomor rekening transfer konveksi. | Tombol salin WA memberikan notifikasi toast "Rincian tagihan disalin!"; layout kwitansi tercetak rapi. |

---

### Phase F-7: Fulfillment & Logistics Module

| Task ID | Nama Tugas | Prasyarat | Target File / Direktori | Deskripsi & Ruang Lingkup | Kriteria Keberhasilan (Definition of Done) |
|:---|:---|:---:|:---|:---|:---|
| **TASK-F701** | **Shipment Dispatch Modal with Dual-Gate Verification (`SCR-SHIP-FORM`)** | TASK-F004, TASK-F304 | `src/modules/fulfillment/components/DispatchGateModal.tsx` | Modal pembuatan pengiriman dengan verifikasi otomatis dua gembok mutlak:<br>1. 100% Item Lolos QC.<br>2. Tagihan Lunas 100% (atau ada Owner Credit Waiver).<br>Jika syarat belum terpenuhi, tombol dispatch terkunci dengan pesan edukatif. | Mencegah pengiriman pakaian yang belum lolos QC atau belum lunas pembayarannya. |
| **TASK-F702** | **Logistics Details Input (Courier, Resi, Delivery Method)** | TASK-F701 | `src/modules/fulfillment/components/CourierSelect.tsx` | Pilihan metode kirim: Ekspedisi Eksternal (JNE, J&T, SiCepat, Indah Cargo, Lalamove), Kurir Internal Pabrik, atau Ambil Sendiri (Self-Pickup). Input nomor resi waybill dan ongkos kirim. | Nomor resi wajib diisi jika memilih ekspedisi eksternal; divalidasi terhadap format alfanumerik. |
| **TASK-F703** | **Shipment History & Tracking List (`SCR-SHIP-LIST`)** | TASK-F004, TASK-F005 | `src/modules/fulfillment/pages/ShipmentListPage.tsx` | Tabel riwayat pengiriman: Tanggal kirim, nomor pesanan, kurir, nomor resi, ongkir, status konsinyasi (`packed`, `shipped`, `delivered`), dan tombol update status serah terima. | Admin dapat memantau seluruh paket yang sedang dalam perjalanan dengan kurir. |
| **TASK-F704** | **Printable Surat Jalan 3 Rangkap (`SCR-SHIP-PRINT`)** | TASK-F006, TASK-F703 | `src/modules/fulfillment/pages/PrintDeliveryNotePage.tsx` | Format cetak Surat Jalan resmi 3 rangkap (Lembar 1: Pelanggan, Lembar 2: Arsip Bengkel, Lembar 3: Ekspedisi) memuat rincian koli/paket, tanda tangan pengirim, sopir, dan penerima. | Dokumen siap dicetak langsung via printer dot matrix / laser; mematuhi batas halaman cetak. |
| **TASK-F705** | **Delivery Handover Confirmation & Order Completed Trigger** | TASK-F703 | `src/modules/fulfillment/components/DeliveryConfirmModal.tsx` | Aksi konfirmasi bahwa paket telah diterima pelanggan (dengan upload foto bukti serah terima paket), yang secara resmi menutup siklus hidup order menjadi `delivered` (terminal state). | Order status beralih menjadi `delivered` dan siklus pesanan resmi selesai di seluruh sistem. |

---

### Phase F-8: Dashboard, Command Palette & Hardening

| Task ID | Nama Tugas | Prasyarat | Target File / Direktori | Deskripsi & Ruang Lingkup | Kriteria Keberhasilan (Definition of Done) |
|:---|:---|:---:|:---|:---|:---|
| **TASK-F801** | **Owner Executive Command Center (`SCR-DASH-OWNER`)** | TASK-F303, TASK-F502, TASK-F602 | `src/modules/dashboard/pages/OwnerDashboardPage.tsx` | Dashboard visual pimpinan: Kartu KPI Omset Bulan Ini, Pesanan Aktif, Bottleneck Workshop, Piutang Belum Lunas, Funnel Pipeline pesanan (`Draft` $\rightarrow$ `DP` $\rightarrow$ `Produksi` $\rightarrow$ `QC` $\rightarrow$ `Kirim`), dan daftar pesanan mendesak (deadline $< 3$ hari). | Menampilkan metrik bisnis real-time secara visual dan akurat; filter rentang waktu dinamis. |
| **TASK-F802** | **Admin Operations Taskboard (`SCR-DASH-ADMIN`)** | TASK-F303, TASK-F602 | `src/modules/dashboard/pages/AdminDashboardPage.tsx` | Dashboard operasional admin: Antrean pesanan menunggu DP, pesanan menunggu ACC desain, pesanan siap packing, dan log aktivitas operasional harian. | Membantu admin memprioritaskan tindakan intake dan koordinasi dengan pelanggan. |
| **TASK-F803** | **Global Command Palette (`Ctrl+K`)** | TASK-F004, TASK-F303 | `src/modules/dashboard/components/CommandPalette.tsx` | Dialog pencarian instan via shortcut `Ctrl+K` atau `Cmd+K`: Cari nomor order Base-36, nama pelanggan, SPK, atau navigasi cepat ke menu sistem tanpa menggunakan mouse. | Dialog terbuka instan $< 50\text{ms}$; navigasi keyboard panah atas/bawah dan `Enter` bekerja mulus. |
| **TASK-F804** | **Notification Drawer & Real-Time Alert Polling** | TASK-F004 | `src/shared/components/layout/NotificationDrawer.tsx` | Panel notifikasi popover di header: Daftar notifikasi aktivitas penting (pesanan baru, DP diverifikasi, kendala mesin dilaporkan, barang siap kirim), badge unread count, dan tombol tandai semua dibaca. | Badge unread count ter-update; notifikasi dapat diklik untuk langsung menuju halaman terkait. |
| **TASK-F805** | **Audit Trail Diff Viewer (`SCR-AUDIT-DETAIL`)** | TASK-F004 | `src/modules/dashboard/pages/AuditLogPage.tsx`, `AuditDiffModal.tsx` | Khusus Owner: Tabel audit log sistem dengan modal penampil perbandingan data sebelum dan sesudah perubahan (*before/after JSON diff viewer*), terproteksi dari eksposur data pribadi (PII redacted). | Owner dapat mengaudit setiap perubahan status dan data yang dilakukan staf bengkel. |
| **TASK-F806** | **PWA Manifest, Service Worker Caching & Performance Polish** | TASK-F001 | `public/manifest.json`, `src/sw.ts` | Konfigurasi Web App Manifest (nama aplikasi, icon 192/512, standalone mode), service worker caching untuk aset statis (HTML/CSS/JS), dan optimasi performa Core Web Vitals (LCP $< 1.2\text{s}$, CLS = 0). | Aplikasi dapat di-"Add to Home Screen" di Android/iOS dan berjalan responsif seperti native app. |

---

## 4. Comprehensive Unit Testing Plan (Vitest + Testing Library)

Unit testing difokuskan pada pengujian logika reaktif murni (*pure reactive stores*), utilitas matematika finansial, pemilah pesan error RFC 7807, dan komponen UI kritis.

### 4.1 Testing Setup & Tools
- **Runner**: `Vitest` (eksekusi cepat berbasis Vite dengan instant HMR).
- **DOM Environment**: `jsdom` atau `happy-dom`.
- **Testing Utilities**: `@solidjs/testing-library` untuk me-render komponen SolidJS secara fine-grained.
- **Assertion Library**: Built-in Vitest `expect` + `@testing-library/jest-dom`.

```mermaid
graph LR
    subgraph UnitTests["Vitest Unit Testing Suites (Coverage Target: ≥ 85%)"]
        U1["UT-01: Reactive Size Matrix Store<br/>(Kalkulasi breakdown, subtotal, DP 50%)"]
        U2["UT-02: API Client & RFC 7807 Interceptor<br/>(401 Mutex queue, Idempotency-Key)"]
        U3["UT-03: Currency & Number Formatter<br/>(Rupiah minor units, Base-36 order no)"]
        U4["UT-04: Double-Tap & Stepper Safeguards<br/>(In-flight disabled state, max claim limits)"]
        U5["UT-05: RBAC RoleGuard Primitives<br/>(Union role permission evaluation)"]
    end
```

### 4.2 Unit Test Specifications Catalog

| Test ID | Modul / Target | File Uji | Skenario Pengujian | Hasil yang Diharapkan (Assertion) |
|:---|:---|:---|:---|:---|
| **UT-01** | `order-form.store.ts` | `tests/unit/stores/order-form.store.test.ts` | 1. Input kuantiti matriks ukuran: S=10, M=25, L=20, XL=5.<br>2. Harga satuan Rp 85.000.<br>3. Tambah ongkos kirim Rp 120.000 dan diskon Rp 50.000. | • `total_quantity` = 60 pcs.<br>• `subtotal` = Rp 5.100.000.<br>• `grand_total` = Rp 5.170.000.<br>• `dp_target_amount` = Rp 2.585.000 (tepat 50%). |
| **UT-02** | `order-form.store.ts` | `tests/unit/stores/order-form.store.test.ts` | Ubah kuantiti ukuran M dari 25 menjadi 30. | Hanya sel M dan derived total yang terbarui; tidak ada mutasi state liar pada item lain. |
| **UT-03** | `currency.ts` | `tests/unit/utils/currency.test.ts` | 1. `formatRupiah(50000)`<br>2. `formatRupiah(2550000)`<br>3. `formatRupiah(0)`<br>4. `formatRupiah(-1000)` | 1. `"Rp 50.000"`<br>2. `"Rp 2.550.000"`<br>3. `"Rp 0"`<br>4. `"-Rp 1.000"` |
| **UT-04** | `orderNumber.ts` | `tests/unit/utils/orderNumber.test.ts` | 1. Validasi string Base-36 valid: `"1ZTI8TUUYR"`.<br>2. Validasi string invalid: `"1ZTI8TUUY"`, `"1ZTI8TUUYRZ"`, `"lowercase12"`. | 1. Mengembalikan `true`.<br>2. Mengembalikan `false` (harus tepat 10 karakter alfanumerik huruf besar). |
| **UT-05** | `client.ts` (RFC 7807) | `tests/unit/api/client.test.ts` | Mock respons server 422 dengan payload RFC 7807 Problem Details memuat 2 invalid params. | Client melempar instance `ProblemDetailsException` dengan properti `title`, `status`, dan array `invalid_params` yang siap dipetakan ke field form. |
| **UT-06** | `client.ts` (Mutex 401) | `tests/unit/api/client.test.ts` | Eksekusi 4 request fetch paralel yang semuanya menghasilkan 401 Unauthorized. | Mock endpoint `/iam/refresh` dipanggil tepat 1 kali; ke-4 request di-replay setelah refresh berhasil dan mengembalikan data sukses. |
| **UT-07** | `Button.tsx` | `tests/unit/components/Button.test.tsx` | Render tombol dengan properti `loading={true}`. | Tombol berstatus `disabled={true}`, atribut `aria-busy="true"`, dan teks label digantikan dengan elemen animasi spinner. |
| **UT-08** | `QuickStepperModal.tsx`| `tests/unit/components/QuickStepperModal.test.tsx`| Klik tombol `+10` berulang kali saat sisa pekerjaan hanya 5 pcs. | Nilai kuantiti di-clamp secara otomatis pada angka maksimal 5 pcs; tombol simpan memvalidasi kuantiti valid. |
| **UT-09** | `DefectTallyWidget.tsx`| `tests/unit/components/DefectTallyWidget.test.tsx`| Total batch 60 pcs. Input lolos = 58 pcs, cacat = 2 pcs. Kemudian ubah cacat = 5 pcs. | Jumlah total $58 + 5 = 63 > 60$ memicu indikator error visual merah; tombol validasi QC terkunci (*disabled*). |
| **UT-10** | `RoleGuard.tsx` | `tests/unit/guards/RoleGuard.test.tsx` | 1. User dengan role `["production_staff"]` merender komponen admin.<br>2. User dengan role `["owner"]` merender komponen admin. | 1. Komponen fallback / kosong di-render.<br>2. Konten anak berhasil di-render tanpa halangan. |

---

## 5. Comprehensive End-to-End (E2E) Testing Plan (Playwright)

Pengujian End-to-End (E2E) memvalidasi seluruh siklus bisnis konveksi dari awal hingga akhir (*end-to-end user journeys*) melintasi batas komponen UI, integrasi HTTP, dan state browser nyata.

### 5.1 Playwright Multi-Device Configuration
Pengujian dijalankan pada dua profil postur perangkat:
1. **Desktop Chrome & Firefox (`1280x800`)**: Memvalidasi antarmuka administratif Owner & Admin.
2. **Mobile Chrome Emulation (`Pixel 7` / `393x851`)**: Memvalidasi antarmuka lantai pabrik (Operator Produksi) dan QC Staff.

```mermaid
sequenceDiagram
    autonumber
    actor Admin as Admin (Desktop)
    actor Owner as Owner (Desktop)
    actor Prod as Operator Jahit (Mobile)
    actor QC as Inspector (Tablet)
    participant UI as SewERP SolidJS App
    participant API as Axum Backend Engine

    Note over Admin,API: 1. Intake & Order Booking
    Admin->>UI: Buat Pesanan Baru (60 Pcs Kaos Polo Bordir)
    UI->>API: POST /api/v1/ordering/orders
    Admin->>UI: Unggah Mockup Desain & ACC WhatsApp Pelanggan
    UI->>API: PUT /api/v1/ordering/designs/{id}/review (Status: Approved)

    Note over Admin,Owner: 2. Down Payment (DP 50%) Gate
    Admin->>UI: Catat Pembayaran DP Rp 2.550.000 + Bukti Transfer
    UI->>API: POST /api/v1/billing/payments (Status: recorded)
    Note over UI: Gate Produksi Masih TERKUNCI!
    Owner->>UI: Verifikasi Pembayaran DP
    UI->>API: POST /api/v1/billing/payments/{id}/verify (Status: verified)
    Note over UI: Gate Produksi TERBUKA! Order: in_production

    Note over Prod,API: 3. Production Floor Execution (Mobile PWA)
    Prod->>UI: Buka Floor Taskboard (SPK #1ZTI8TUUYR)
    Prod->>UI: Catat Potong Selesai (60 Pcs) -> Maju ke Bordir
    Prod->>UI: Catat Bordir Selesai (60 Pcs) -> Maju ke Jahit
    Prod->>UI: Catat Jahit Selesai (60 Pcs) -> Maju ke Finishing
    Prod->>UI: Selesaikan Finishing -> Serahkan ke QC

    Note over QC,API: 4. Quality Control Gate
    QC->>UI: Buka Form QC: Periksa 60 Pcs
    QC->>UI: Hasil: 58 Lolos, 2 Cacat Jahitan (Rework ke Penjahit)
    Prod->>UI: Jahit Ulang 2 Pcs Cacat -> Selesai
    QC->>UI: Inspeksi Ulang: 60 Pcs Lolos 100% (Status: passed)

    Note over Admin,API: 5. Pelunasan & Logistics Dispatch Gate
    Admin->>UI: Coba Buka Dispatch Pengiriman
    Note over UI: Gate Pengiriman TERKUNCI (Belum Lunas)!
    Admin->>UI: Catat Pelunasan Sisa Rp 2.550.000 + Verifikasi
    Note over UI: Gate Pengiriman TERBUKA!
    Admin->>UI: Input Ekspedisi JNE + Resi JNECG-982100293129
    UI->>API: POST /api/v1/fulfillment/shipments (Status: shipped)
    Admin->>UI: Konfirmasi Diterima Pelanggan (Status: delivered)
    Note over UI: Order Lifecycle Selesai Sempurna!
```

### 5.2 E2E Test Scenarios Catalog

| Scenario ID | File Test E2E | Emulasi Perangkat | Peran / Aktor | Skenario Alur Pengujian | Kriteria Lolos (Assertion Checkpoints) |
|:---|:---|:---|:---|:---|:---|
| **E2E-01** | `e2e-01-golden-path.spec.ts` | Desktop Chrome & Mobile Pixel 7 | Multi-Role (Admin, Owner, Prod, QC) | **The Confectionery Golden Path (Alur Emas Konveksi)**:<br>1. Admin login dan buat order 60 pcs Kaos Polo Lacoste.<br>2. Upload mockup desain & tandai approved dengan bukti WA.<br>3. Catat bayar DP 50% dan Owner verifikasi pembayaran.<br>4. Operator buka mobile web, selesaikan cutting $\rightarrow$ bordir $\rightarrow$ sewing $\rightarrow$ finishing.<br>5. QC verifikasi 60 pcs lolos.<br>6. Admin catat pelunasan sisa dan Owner verifikasi lunas.<br>7. Admin buat pengiriman dengan resi JNE.<br>8. Konfirmasi penerimaan barang. | • Nomor order Base-36 terbit.<br>• Seluruh gate transisi status berubah tepat waktu.<br>• Saldo terbayar menjadi Rp 5.100.000 (Lunas).<br>• Status akhir order berstatus `delivered`. |
| **E2E-02** | `e2e-02-qc-rework-loop.spec.ts` | Mobile / Tablet (1024x768) | QC Staff & Prod Staff | **Siklus Cacat Mutu & Rework Jahitan**:<br>1. Batch 100 kemeja tiba di QC.<br>2. QC input 90 pass, 10 cacat jahitan obras.<br>3. Upload foto bukti cacat lewat file picker/kamera.<br>4. Pilih disposisi "Rework ke Penjahit".<br>5. Di akun operator, muncul kartu SPK Rework 10 pcs.<br>6. Operator selesaikan perbaikan.<br>7. QC periksa ulang: 100 pcs lulus. | • SPK Rework terbentuk dengan flag `is_rework: true`.<br>• Riwayat inspeksi pertama tidak terhapus.<br>• Order berhasil melanjutkan ke fase packing setelah lulus 100%. |
| **E2E-03** | `e2e-03-release-gates.spec.ts` | Desktop Chrome | Admin & Owner | **Pengujian Integritas Gerbang Rilis (Hard Gates)**:<br>1. Order confirmed tanpa DP: Verifikasi bahwa tombol cetak SPK pabrik dan tombol mulai potong kain terkunci.<br>2. Order bayar DP hanya 20%: Verifikasi bahwa produksi tetap terkunci.<br>3. Order selesai QC tapi baru bayar DP 50%: Buka modal pengiriman, verifikasi tombol "Terbitkan Surat Jalan" dinonaktifkan dengan peringatan piutang. | • Pesan error edukatif muncul di layar.<br>• Tidak ada celah bagi admin untuk mengeluarkan barang sebelum lunas tanpa otorisasi tertulis Owner. |
| **E2E-04** | `e2e-04-floor-offline.spec.ts`| Mobile Chrome (Pixel 7) | Production Staff | **Resiliensi Mode Offline Lantai Pabrik**:<br>1. Operator buka antrean tugas `/production/my`.<br>2. Putus jaringan internet browser (`context.setOffline(true)`).<br>3. Operator tap "+10 pcs Selesai" dan "Selesaikan Jahit".<br>4. Verifikasi muncul badge `[ ⚡ Tersimpan Offline ]`.<br>5. Hubungkan kembali jaringan (`context.setOffline(false)`).<br>6. Tunggu sinkronisasi latar belakang. | • UI tidak hang/crash saat offline.<br>• Indikator offline berubah menjadi `[ Terhubung ]`.<br>• Data kemajuan tahapan berhasil tersimpan di server backend. |
| **E2E-05** | `e2e-05-rbac-security.spec.ts` | Desktop & Mobile | Production Staff, Admin, Owner | **Validasi Keamanan Hak Akses (RBAC & Guard)**:<br>1. Operator produksi login, coba akses `/billing/payments` dan `/users`.<br>2. Admin coba akses menu `/users` (manajemen akun).<br>3. Verifikasi token kadaluarsa: Picu 401 dan verifikasi refresh token mutex bekerja mulus tanpa logout paksa. | • Akses ditolak dengan halaman `403 Forbidden` atau redirect aman.<br>• Session refresh berjalan transparan bagi pengguna. |

---

## 6. Proposed Files & Implementation Strategy

Ketika eksekusi dimulai, struktur file frontend berikut akan dibangun secara bertahap sesuai urutan fase WBS:

```
frontend/
├── [NEW] bunfig.toml
├── [NEW] package.json
├── [NEW] tsconfig.json
├── [NEW] vite.config.ts
├── [NEW] tailwind.config.cjs
├── [NEW] postcss.config.cjs
├── [NEW] index.html
├── [NEW] public/manifest.json
│
├── [NEW] src/index.tsx
├── [NEW] src/index.css
├── [NEW] src/App.tsx
│
├── [NEW] src/shared/api/client.ts
├── [NEW] src/shared/api/endpoints.ts
├── [NEW] src/shared/api/types.ts
├── [NEW] src/shared/components/ui/Button.tsx
├── [NEW] src/shared/components/ui/Input.tsx
├── [NEW] src/shared/components/ui/Modal.tsx
├── [NEW] src/shared/components/ui/StatusBadge.tsx
├── [NEW] src/shared/components/ui/Tabs.tsx
├── [NEW] src/shared/components/feedback/ShimmerSkeleton.tsx
├── [NEW] src/shared/components/feedback/EmptyState.tsx
├── [NEW] src/shared/components/feedback/ToastContainer.tsx
├── [NEW] src/shared/components/layout/DesktopHeader.tsx
├── [NEW] src/shared/components/layout/SidebarNav.tsx
├── [NEW] src/shared/components/layout/MobileBottomNav.tsx
├── [NEW] src/shared/components/layout/NotificationDrawer.tsx
├── [NEW] src/shared/components/print/PrintLayout.tsx
├── [NEW] src/shared/components/guards/ProtectedRoute.tsx
├── [NEW] src/shared/components/guards/RoleGuard.tsx
├── [NEW] src/shared/hooks/useAuth.ts
├── [NEW] src/shared/hooks/useToast.ts
├── [NEW] src/shared/hooks/useMediaQuery.ts
├── [NEW] src/shared/hooks/useOfflineQueue.ts
├── [NEW] src/shared/utils/currency.ts
├── [NEW] src/shared/utils/date.ts
├── [NEW] src/shared/utils/orderNumber.ts
├── [NEW] src/shared/utils/waTemplates.ts
│
├── [NEW] src/modules/auth/stores/session.store.ts
├── [NEW] src/modules/auth/services/auth.service.ts
├── [NEW] src/modules/auth/components/LoginForm.tsx
├── [NEW] src/modules/auth/components/UserCreateModal.tsx
├── [NEW] src/modules/auth/pages/LoginPage.tsx
├── [NEW] src/modules/auth/pages/ProfilePage.tsx
├── [NEW] src/modules/auth/pages/UsersAdminPage.tsx
│
├── [NEW] src/modules/crm/services/customer.service.ts
├── [NEW] src/modules/crm/components/CustomerTable.tsx
├── [NEW] src/modules/crm/components/CustomerModal.tsx
├── [NEW] src/modules/crm/components/CustomerMergeModal.tsx
├── [NEW] src/modules/crm/pages/CustomerListPage.tsx
├── [NEW] src/modules/crm/pages/CustomerDetailPage.tsx
│
├── [NEW] src/modules/ordering/stores/order-form.store.ts
├── [NEW] src/modules/ordering/services/order.service.ts
├── [NEW] src/modules/ordering/components/SizeMatrixGrid.tsx
├── [NEW] src/modules/ordering/components/DesignModal.tsx
├── [NEW] src/modules/ordering/components/GateOverrideModal.tsx
├── [NEW] src/modules/ordering/pages/OrderListPage.tsx
├── [NEW] src/modules/ordering/pages/OrderCreatePage.tsx
├── [NEW] src/modules/ordering/pages/OrderDetailPage.tsx
├── [NEW] src/modules/ordering/pages/PrintSpkPage.tsx
│
├── [NEW] src/modules/production/services/production.service.ts
├── [NEW] src/modules/production/components/FloorTaskCard.tsx
├── [NEW] src/modules/production/components/QuickStepperModal.tsx
├── [NEW] src/modules/production/components/BlockerReportSheet.tsx
├── [NEW] src/modules/production/components/BarcodeScannerModal.tsx
├── [NEW] src/modules/production/pages/FloorQueuePage.tsx
├── [NEW] src/modules/production/pages/ProductionMasterPage.tsx
│
├── [NEW] src/modules/qc/services/qc.service.ts
├── [NEW] src/modules/qc/components/DefectTallyWidget.tsx
├── [NEW] src/modules/qc/components/CameraUploadPreview.tsx
├── [NEW] src/modules/qc/components/ReworkDispositionModal.tsx
├── [NEW] src/modules/qc/pages/QCQueuePage.tsx
├── [NEW] src/modules/qc/pages/QCCheckPage.tsx
│
├── [NEW] src/modules/billing/services/billing.service.ts
├── [NEW] src/modules/billing/components/PaymentRecordModal.tsx
├── [NEW] src/modules/billing/components/PaymentLedgerTable.tsx
├── [NEW] src/modules/billing/components/VoidPaymentModal.tsx
├── [NEW] src/modules/billing/pages/PaymentListPage.tsx
├── [NEW] src/modules/billing/pages/PrintInvoicePage.tsx
│
├── [NEW] src/modules/fulfillment/services/fulfillment.service.ts
├── [NEW] src/modules/fulfillment/components/DispatchGateModal.tsx
├── [NEW] src/modules/fulfillment/components/CourierSelect.tsx
├── [NEW] src/modules/fulfillment/components/DeliveryConfirmModal.tsx
├── [NEW] src/modules/fulfillment/pages/ShipmentListPage.tsx
├── [NEW] src/modules/fulfillment/pages/PrintDeliveryNotePage.tsx
│
├── [NEW] src/modules/dashboard/services/dashboard.service.ts
├── [NEW] src/modules/dashboard/components/CommandPalette.tsx
├── [NEW] src/modules/dashboard/pages/OwnerDashboardPage.tsx
├── [NEW] src/modules/dashboard/pages/AdminDashboardPage.tsx
├── [NEW] src/modules/dashboard/pages/AuditLogPage.tsx
│
├── [NEW] tests/playwright.config.ts
├── [NEW] tests/fixtures/auth.fixture.ts
├── [NEW] tests/fixtures/seed-data.ts
├── [NEW] tests/e2e/e2e-01-golden-path.spec.ts
├── [NEW] tests/e2e/e2e-02-qc-rework-loop.spec.ts
├── [NEW] tests/e2e/e2e-03-release-gates.spec.ts
├── [NEW] tests/e2e/e2e-04-floor-offline.spec.ts
└── [NEW] tests/e2e/e2e-05-rbac-security.spec.ts
```

---

## 7. Verification Plan & Execution Commands

### 7.1 Automated Verification Commands

Setiap tahapan implementasi wajib diverifikasi dengan perintah-perintah berikut:

1. **Linting & Type Checking**:
   ```bash
   cd /home/hikuga/SewERP/frontend
   bun run typecheck
   # Memastikan 0 error TypeScript dengan konfigurasi "strict": true
   ```

2. **Unit Test Execution (Vitest)**:
   ```bash
   cd /home/hikuga/SewERP/frontend
   bun run test:unit
   # Menjalankan seluruh test suite unit (target pass: 100%, coverage ≥ 85%)
   ```

3. **End-to-End Test Execution (Playwright)**:
   ```bash
   cd /home/hikuga/SewERP/frontend
   # Jalankan E2E terhadap backend test container / mock server
   bun run test:e2e
   # Menjalankan E2E pada Desktop Chrome, Firefox, dan Mobile Pixel 7
   ```

4. **Production Build Verification**:
   ```bash
   cd /home/hikuga/SewERP/frontend
   bun run build
   # Memverifikasi bundle chunks, visual assets, dan zero compilation error
   ```

### 7.2 Manual Verification Checklist
- [ ] Buka `http://localhost:3000/login` pada Desktop: login Owner, periksa dashboard metrik dan funnel pipeline.
- [ ] Buka Chrome DevTools Mobile View (iPhone/Pixel 7) pada `/production/my`: login sebagai operator jahit, pastikan tombol berukuran $\ge 48\text{px}$, lakukan pencatatan progres bertahap, dan periksa bottom sheet stepper.
- [ ] Buat pesanan baru Kaos Polo dengan variasi ukuran (S, M, L, XL), upload mockup desain, simpan, dan periksa pratinjau cetak SPK fisik (`Ctrl+P`).
- [ ] Simulasikan pembayaran DP $< 50\%$ dan pastikan gembok produksi tetap aktif; lakukan pelunasan penuh dan pastikan tombol penerbitan Surat Jalan terbuka.
- [ ] Buka mode inspeksi QC di tablet: catat 2 cacat obras, unggah foto sampel cacat, dan verifikasi alur rework kembali ke penjahit.

---

## 8. Open Questions & User Review Required

> [!IMPORTANT]
> **Poin Konfirmasi Kritis untuk User Sebelum Coding Dimulai:**
> 1. **Pustaka Ikon**: Direkomendasikan menggunakan `lucide-solid` (ringan, konsisten dengan antarmuka modern). Apakah ada preferensi pustaka ikon lain (misal: FontAwesome / Heroicons)?
> 2. **Kamera & Barcode Scanner Lantai Pabrik**:
>    - Scanner barcode menggunakan kamera bawaan HP via HTML5 Canvas / `@zxing/browser` (cocok untuk HP Android operator konveksi tanpa alat khusus).
>    - Apakah bengkel juga menggunakan *Hardware USB/Bluetooth Barcode Gun* (yang bertindak sebagai keyboard input biasa)? Arsitektur saat ini sudah mendukung keduanya.
> 3. **Format Layout Cetak Fisik SPK & Kwitansi**:
>    - Format default adalah `@media print` CSS standar web ke ukuran A4 & A5 (otomatis menyesuaikan printer inkjet, laser, atau dot matrix tanpa plugin eksternal).
>    - Apakah ada printer struk kasir thermal (58mm/80mm) yang perlu didukung untuk kwitansi pembayaran di toko depan?

---

**End of Frontend Implementation Plan & Testing Specification (v1.0)**
