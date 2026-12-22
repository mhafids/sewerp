# SewERP — Decoupled UI/UX Sitemap & Component Wireframe (MVP v1.0)

> **Document ID**: `006-ui-ux-sitemap-wireframe.md`  
> **Version**: 2.1 (MVP Usability, Ergonomics & State Coverage Polish) · **Date**: 2026-11-20 · **Status**: Approved Foundation  
> **Architecture**: Feature-Sliced / Domain-Driven UI Architecture (SolidJS + TailwindCSS)  
> **Target Postures**: Desktop (≥1024px) = Owner/Admin Portal · Mobile/PWA (≤768px) = Factory Floor Portal (Prod/QC Staff)  
> **Cross-Reference**: [001-SRS](001-SRS.md) · [003-Business-Flow](003-business-status-flow.md) · [004-ERD](004-erd-database.md) · [005-API](005-api-contract.md) · [007-Architecture](007-technical-architecture.md)

---

## 1. Executive Summary & UX Review for MVP

SewERP digitizes garment workshop operations (konveksi UMKM) from order booking to dispatch. The user experience is intentionally designed around two distinct operating environments:
1. **Administrative & Management Hub (Desktop / Tablet ≥1024px)**: High information density, keyboard accelerators (`Ctrl+K`), composite modular views, and clear release gates (DP 50% and Pelunasan).
2. **Workshop Floor Portal (Mobile PWA ≤768px)**: Optimized for noisy, dusty factory environments. Large tactile tap targets ($\ge 48\text{px}$), high visual contrast, minimal keyboard data entry, and whole-batch stage advancements.

### Key UX Upgrades in Version 2.1:
- **Comprehensive Loading & Feedback States**: Explicit Shimmer Skeletons, empty states with clear CTAs, in-flight mutation spinners, and non-blocking toast notifications.
- **Error & Misclick Prevention**: Double-tap protection on stage advancement, confirmation modals for critical actions (voiding, blocker reporting, stage handoff), and field-level validation cues.
- **Factory Floor Ergonomics**: Thumb-accessible bottom action sheets, high-contrast badges, single-tap batch completions, and photo capture previews for QC defect logging.

---

## 2. Design System & Visual Style Guide (Tailwind-Ready)

SewERP uses a clean, modern aesthetic utilizing a neutral Slate/Zinc foundation paired with domain-specific accent palettes.

### 2.1 Color Palette & Semantic Tokens

```css
:root {
  /* Surface & Base Neutrals */
  --bg-app: #f8fafc;            /* slate-50 */
  --bg-surface: #ffffff;        /* white */
  --bg-subtle: #f1f5f9;         /* slate-100 */
  --border-default: #e2e8f0;    /* slate-200 */
  --border-strong: #cbd5e1;     /* slate-300 */
  --text-primary: #0f172a;      /* slate-900 */
  --text-secondary: #475569;    /* slate-600 */
  --text-muted: #94a3b8;        /* slate-400 */

  /* Domain Accents */
  --color-iam: #475569;         /* Slate */
  --color-customers: #0284c7;   /* Sky 600 */
  --color-ordering: #4f46e5;    /* Indigo 600 - Primary Brand */
  --color-production: #d97706;  /* Amber 600 */
  --color-qc: #7c3aed;          /* Violet 600 */
  --color-billing: #059669;     /* Emerald 600 - Money */
  --color-fulfillment: #0d9488; /* Teal 600 */

  /* Operational Feedback */
  --feedback-success: #16a34a;  /* Green 600 */
  --feedback-warning: #f59e0b;  /* Amber 500 */
  --feedback-danger: #dc2626;   /* Rose 600 */
  --feedback-info: #2563eb;     /* Blue 600 */
}
```

### 2.2 Status Badges & Pill Tokens

| Business Status | Background | Text Color | Border / Dot Indicator |
|:---|:---|:---|:---|
| `draft` | `bg-slate-100` | `text-slate-700` | `ring-slate-300` · ○ Abu-abu |
| `confirmed` / `awaiting_dp` | `bg-amber-50` | `text-amber-800` | `ring-amber-300` · ◐ Amber (Menunggu DP) |
| `in_production` | `bg-indigo-50` | `text-indigo-800` | `ring-indigo-300` · ● Indigo (Aktif) |
| `qc_in_progress` | `bg-purple-50` | `text-purple-800` | `ring-purple-300` · ● Ungu (Pemeriksaan) |
| `ready_to_ship` | `bg-teal-50` | `text-teal-800` | `ring-teal-300` · ◑ Teal (Siap Kirim) |
| `shipped` | `bg-sky-50` | `text-sky-800` | `ring-sky-300` · ✈ Biru (Dalam Kurir) |
| `delivered` | `bg-emerald-50` | `text-emerald-800` | `ring-emerald-300` · ✔ Hijau (Selesai) |
| `cancelled` | `bg-slate-200` | `text-slate-600` | `ring-slate-400` · ✕ Batal |
| `blocked` / `rework` | `bg-rose-50` | `text-rose-800` | `ring-rose-300` · ⚠ Merah (Tertahan) |

### 2.3 Component Micro-Tokens
- **Buttons**:
  - Desktop: `h-10 px-4 rounded-lg font-medium text-sm transition-all duration-150`
  - Mobile Floor: `h-12 px-6 rounded-xl font-semibold text-base min-h-[48px] active:scale-95`
- **Cards & Widgets**: `bg-white rounded-xl border border-slate-200/80 shadow-sm p-4 md:p-6`
- **Typography**: Inter / System UI font. Financial figures use `font-mono tracking-tight` for tabular number alignment.

---

## 3. Global Loading, Empty & Feedback State Guidelines

To ensure a seamless, high-performance feel in SolidJS, every data-driven component must implement four standard states without layout shift (Cumulative Layout Shift = 0).

```mermaid
stateDiagram-v2
    [*] --> Loading: Component Mount / Fetch
    Loading --> Empty: Query resolves with 0 items
    Loading --> Loaded: Query resolves with data
    Loading --> Error: Fetch fails / Network timeout
    Loaded --> InFlight: User triggers action (Submit)
    InFlight --> Loaded: Mutation success + Toast
    InFlight --> Error: Mutation fails + Toast
    Error --> Loading: User clicks "Coba Lagi" (Retry)
    Empty --> InFlight: User clicks primary CTA
```

### 3.1 Skeleton Loading Pattern (Shimmer)
Rather than a generic spinner, render pulse-animated placeholder blocks (`animate-pulse bg-slate-200 rounded`) that mirror the exact height and layout of the actual cards and tables.

```
+-----------------------------------------------------------------------------------------+
| [Skeleton Avatar]  [Skeleton Text: 240px x 16px]             [Skeleton Badge: 80px]     |
| [Skeleton Text: 140px x 12px]                                                           |
|                                                                                         |
| +-------------------------------------------------------------------------------------+ |
| | [Skeleton Table Header 1]       [Skeleton Header 2]         [Skeleton Header 3]     | |
| | [Skeleton Row Block 100% x 48px animate-pulse]                                      | |
| | [Skeleton Row Block 100% x 48px animate-pulse]                                      | |
| | [Skeleton Row Block 100% x 48px animate-pulse]                                      | |
| +-------------------------------------------------------------------------------------+ |
+-----------------------------------------------------------------------------------------+
```

### 3.2 Standard Empty State Pattern
When a table or list returns empty, provide a clean illustrated state with context and an immediate Call to Action.

```
+-----------------------------------------------------------------------------------------+
|                                                                                         |
|                                     [ 📭 Icon / Ilustrasi ]                             |
|                                                                                         |
|                                  Belum Ada Pesanan Aktif                                |
|                 Saat ini belum ada order yang masuk atau memerlukan tindakan.           |
|                                                                                         |
|                                  [ + Buat Pesanan Baru ]                                |
|                                                                                         |
+-----------------------------------------------------------------------------------------+
```

### 3.3 In-Flight Mutation & Double-Tap Prevention
When submitting forms (e.g. advance stage, record payment):
1. Button switches to `disabled={true}` and `aria-busy="true"`.
2. Button label shows an animated spinner icon: `[ ⟳ Menyimpan... ]`.
3. Optimistic UI update or instant rollback on failure with toast notification.

---

## 4. Screen Catalog by Domain Module

| Module | Screen ID | Route | Roles | Layout Type | Primary Purpose |
|:---|:---|:---|:---|:---|:---|
| **`auth`** | `SCR-LOGIN` | `/login` | Public | Centered Card | Auth via email & password |
| **`auth`** | `SCR-PROFILE` | `/profile` | All | Standard Form | User profile & password update |
| **`auth`** | `SCR-USER-LIST` | `/users` | OWNER | Table | Staff account & role administration |
| **`dashboard`** | `SCR-DASH-OWNER` | `/dashboard` | OWNER | Grid & KPI Cards | Revenue, bottleneck & pipeline metrics |
| **`dashboard`** | `SCR-DASH-ADMIN` | `/dashboard` | ADMIN | Action Taskboard | Operational alerts, pending DP & design |
| **`customers`** | `SCR-CUST-LIST` | `/customers` | OWNER, ADMIN | Data Table | Customer list & blind-index search |
| **`customers`** | `SCR-CUST-FORM` | `/customers/new`, `/:id/edit` | OWNER, ADMIN | Modal / Form | Customer create/edit (encrypted PII) |
| **`customers`** | `SCR-CUST-DETAIL` | `/customers/:id` | OWNER, ADMIN | 2-Col Detail | Customer history & associated orders |
| **`ordering`** | `SCR-ORD-LIST` | `/orders` | OWNER, ADMIN | Data Table | Master order list with tab filters |
| **`ordering`** | `SCR-ORD-FORM` | `/orders/new` | OWNER, ADMIN | Split Screen | Order intake + size breakdown matrix |
| **`ordering`** | `SCR-ORD-DETAIL` | `/orders/:id` | All (Filtered) | Composite | Full order command center (Widgets) |
| **`ordering`** | `SCR-DES-REVIEW` | `/orders/:id/design` | OWNER, ADMIN | Visual Gallery | Mockup & WhatsApp approval gate |
| **`ordering`** | `SCR-ORD-PRINT-SPK` | `/orders/:id/print/spk` | OWNER, ADMIN, PROD_STAFF | Print View (@media print) | Surat Perintah Kerja fisik (Barcode & matriks ukuran) |
| **`production`** | `SCR-PROD-LIST` | `/production` | OWNER, ADMIN | Kanban / Table | Workshop master queue & bottleneck view |
| **`production`** | `SCR-PROD-MY` | `/production/my` | PROD_STAFF | Mobile PWA | Operator queue, numeric log & handoff |
| **`production`** | `SCR-PROD-DETAIL` | `/production/:id` | All (Filtered) | Detail Card | SPK work instruction & specs |
| **`qc`** | `SCR-QC-QUEUE` | `/qc` | QC_STAFF, ADMIN | Card List | Finished items pending inspection |
| **`qc`** | `SCR-QC-FORM` | `/qc/:id/check` | QC_STAFF | Touch Form | Pass/fail counts & defect logging |
| **`billing`** | `SCR-PAY-LIST` | `/payments` | OWNER, ADMIN | Ledger Table | Financial transaction history & reconcile |
| **`billing`** | `SCR-PAY-FORM` | Modal on Order | OWNER, ADMIN | Slide-over / Modal | Record DP 50% or Pelunasan |
| **`billing`** | `SCR-INV-PRINT` | `/orders/:id/print/invoice` | OWNER, ADMIN | Print View (@media print) | Faktur / Kwitansi tagihan resmi siap cetak A4/A5 |
| **`fulfillment`**| `SCR-SHIP-LIST` | `/shipments` | OWNER, ADMIN | Table | Dispatch history & courier tracking |
| **`fulfillment`**| `SCR-SHIP-FORM` | Modal on Order | OWNER, ADMIN | Slide-over / Modal | Dispatch package with gate verification |
| **`fulfillment`**| `SCR-SHIP-PRINT` | `/shipments/:id/print/delivery-note` | OWNER, ADMIN | Print View (@media print) | Surat Jalan 3 rangkap siap cetak dot matrix / laser |

## 5. Desktop Application Shell & Core Wireframes

### 5.1 Application Shell Wireframe (`SCR-SHELL-DESKTOP`)

```
+----------------------------------------------------------------------------------------------------+
| SewERP   | [ 🔍 Cari order, SPK, customer... (Ctrl+K) ]            | [🔔 3] [Budi Santoso (Admin) v] |
+----------+---------------------------------------------------------+-------------------------------+
| [Nav]    | Dashboard > Orders > #1ZTI8TUUYR                                                        |
|          +-----------------------------------------------------------------------------------------+
| 📊 Dash  | Order #1ZTI8TUUYR — CV Maju Garment               [ 🖨 Cetak SPK ]  [ ⋮ Aksi Lainnya v ]  |
| 👥 Cust  | Tanggal: 18 Nov 2026 · Deadline: 25 Nov 2026 (7 Hari Lagi)                                |
| 📦 Order | Status: [ IN_PRODUCTION ● ]                        Pembayaran: [ DP_PAID (50%) ◐ ]      |
| ⚙ Prod  +-----------------------------------------------------------------------------------------+
| 🔍 QC    | (Page content renders here dynamically)                                                 |
| 💰 Bayar |                                                                                         |
| 🚚 Kirim |                                                                                         |
| ⚙ Seting |                                                                                         |
+----------+-----------------------------------------------------------------------------------------+
```

---

### 5.2 Wireframe: `SCR-LOGIN` (Authentication)

Clean, high-trust authentication screen with instant feedback and loading state.

```
+-----------------------------------------------------------------------------------------+
|                                                                                         |
|                                  +-----------------------------+                        |
|                                  |           SewERP            |                        |
|                                  |   Sistem Operasional Pabrik |                        |
|                                  +-----------------------------+                        |
|                                  |                             |                        |
|                                  |  Email                      |                        |
|                                  |  [ admin@sewerp.com       ] |                        |
|                                  |                             |                        |
|                                  |  Password                   |                        |
|                                  |  [ ••••••••••••••••     👁 ] |                        |
|                                  |                             |                        |
|                                  |  [ ⟳ Masuk ke Sistem...   ] | <- State: In-Flight    |
|                                  |                             |                        |
|                                  |  * Sesi aman terenkripsi    |                        |
|                                  +-----------------------------+                        |
|                                                                                         |
+-----------------------------------------------------------------------------------------+
```

---

### 5.3 Wireframe: `SCR-DASH-OWNER` (Executive Command Center)

High-visibility executive dashboard highlighting financial health and factory bottlenecks.

```
+-----------------------------------------------------------------------------------------+
| RINGKASAN BISNIS (Bulan Ini: November 2026)                      [ Filter: 30 Hari Terakhir v ] |
+-----------------------------------------------------------------------------------------+
| +---------------------+ +---------------------+ +--------------------+ +--------------------+ |
| | OMSET BULAN INI     | | ORDER AKTIF         | | BOTTLENECK WORKSHOP| | PIUTANG BELUM LUNAS  | |
| | Rp 142.500.000      | | 18 Pesanan          | | 3 SPK Tertahan     | | Rp 38.200.000        | |
| | [↗ +14% vs bln lalu]| | (8 Jahit, 4 Sablon) | | [⚠ Cek Bottleneck] | | [💳 Lihat Piutang]   | |
| +---------------------+ +---------------------+ +--------------------+ +--------------------+ |
|                                                                                         |
| PERJALANAN PRODUKSI (FUNNEL PIPELINE)                                                   |
| [ Draft: 3 ] ➔ [ Menunggu DP: 4 ] ➔ [ Produksi: 8 ] ➔ [ QC: 3 ] ➔ [ Siap Kirim: 2 ]     |
|                                                                                         |
| +---------------------------------------------------+---------------------------------+ |
| | PESANAN MENDESAK (DEADLINE < 3 HARI)              | AKTIVITAS TERBARU & AUDIT       | |
| +---------------------------------------------------+---------------------------------+ |
| | #1ZTI8TUUYR · CV Maju Garment · Sisa 2 Hari       | 10:45 Joko menyelesaikan Jahit  | |
| |  Progress: [=================>     ] 75% (Jahit)  |       SPK #1ZTI8TUUYR (60 Pcs)  | |
| |                                                   | 09:30 Pembayaran DP dicatat:    | |
| | #1ZTI8ABCDE · PT Sinar Abadi · Sisa 1 Hari [MDSK] |       Rp 5.000.000 (Order #992) | |
| |  Progress: [===========>           ] 50% (Sablon) | 08:15 QC Lolos: Kaos Olahraga   | |
| +---------------------------------------------------+---------------------------------+ |
+-----------------------------------------------------------------------------------------+
```

---

### 5.4 Wireframe: `SCR-ORD-LIST` (Order Catalog & Multi-Filter)

Data table with instant search, quick-filter tabs, and loading skeleton states.

```
+-----------------------------------------------------------------------------------------+
| Manajemen Pesanan                                              [ + Buat Pesanan Baru ]  |
|                                                                                         |
| [ Semua (24) ] [ Menunggu DP (4) ] [ Dalam Produksi (12) ] [ QC (3) ] [ Siap Kirim (5) ]|
|                                                                                         |
| [ 🔍 Cari no order / pelanggan... ]  [ Filter Deadline v ]   [ Urutkan: Terdekat v ]     |
+-----------------------------------------------------------------------------------------+
| No. Order    | Pelanggan       | Qty     | Deadline    | Status       | Bayar  | Aksi   |
+--------------+-----------------+---------+-------------+--------------+--------+--------+
| #1ZTI8TUUYR  | CV Maju Garment | 60 Pcs  | 25 Nov 2026 | [PRODUKSI ●] | [DP ◐] | [Detail|
| #1ZTI8ABC12  | SMA Negeri 1    | 120 Pcs | 28 Nov 2026 | [MENUNGGU DP]| [UNP ○]| [Detail|
| #1ZTI8XYZ89  | Komunitas Gowes | 35 Pcs  | 20 Nov 2026 | [SIAP KIRIM] | [LUNAS]| [Kirim |
+--------------+-----------------+---------+-------------+--------------+--------+--------+
| Halaman 1 dari 3                     [ < Sebelumnya ] [ 1 ] [ 2 ] [ 3 ] [ Selanjutnya > ]|
+-----------------------------------------------------------------------------------------+
```

---

### 5.5 Wireframe: `SCR-ORD-FORM` (Order Intake with Size Matrix)

Allows entering multi-item garment orders with matrix breakdowns without leaving the form.

```
+-----------------------------------------------------------------------------------------+
| Form Pesanan Baru                                                [ Batal ] [ Simpan Draft]
+-----------------------------------------------------------------------------------------+
| INFORMASI UTAMA                                                                         |
| Pelanggan: [ CV Maju Garment (0812-3456-7890)          v]  [ + Pelanggan Baru ]         |
| Deadline : [ 25/11/2026 📅 ]   Catatan: [ Packing plastik per pcs, hangtag terpasang  ] |
+-----------------------------------------------------------------------------------------+
| ITEM PESANAN #1                                                    [ 🗑 Hapus Item ]    |
| Nama Produk : [ Kaos Polo Bordir Lacoste CVC 24s                              ]        |
| Warna Bahan : [ Navy Blue               ]  Harga Satuan: [ Rp 85.000          ]        |
|                                                                                         |
| MATRIKS UKURAN (SIZE BREAKDOWN):                                                        |
| +--------+--------+--------+--------+---------+-----------+---------------------------+ |
| | S      | M      | L      | XL     | XXL     | TOTAL QTY | SUBTOTAL                  | |
| +--------+--------+--------+--------+---------+-----------+---------------------------+ |
| | [ 10 ] | [ 25 ] | [ 20 ] | [ 5  ] | [ 0   ] | 60 Pcs    | Rp 5.100.000              | |
| +--------+--------+--------+--------+---------+-----------+---------------------------+ |
|                                                                                         |
| [ + Tambah Item Produk Lain ]                                                           |
+-----------------------------------------------------------------------------------------+
| RINGKASAN BIAYA                                                                         |
| Total Quantity : 60 Pcs               Total Nilai Order : Rp 5.100.000                  |
| Down Payment Min (50%) : Rp 2.550.000                                                   |
|                                                                                         |
|                                         [ Simpan Sebagai Draft ] [ Konfirmasi Order ➔ ] |
+-----------------------------------------------------------------------------------------+
```

---

### 5.6 Wireframe: `SCR-ORD-DETAIL` (Composite Order Command Center)

```
+-----------------------------------------------------------------------------------------+
| [← Kembali ke Daftar]  Order #1ZTI8TUUYR — CV Maju Garment   [ 🖨 SPK ] [ 🖨 Inv ] [ 📋 WA ]|
| Dibuat: 18 Nov 2026 · Deadline: 25 Nov 2026 (7 Hari Lagi)        [ ✏ Edit ] [ ⋮ Lainnya ] |
+-----------------------------------------------------------------------------------------+
| STATUS GATE & INTEGRASI                                                                 |
| [✔ 1. Konfirmasi] ➔ [✔ 2. Desain ACC] ➔ [✔ 3. DP 50%] ➔ [● 4. Produksi] ➔ [○ 5. Kirim] |
+-----------------------------------------------------------------------------------------+
|                                                                                         |
|  +---------------------------------------------------+-------------------------------+  |
|  | [OrderItemsWidget]                                | [OrderBillingWidget]          |  |
|  | Item 1: Kaos Polo Bordir Lacoste (60 Pcs)         | Total Order:  Rp 5.100.000    |  |
|  | Spesifikasi: Lacoste CVC 24s · Navy · Bordir Komp | Terbayar:     Rp 2.550.000    |  |
|  | Rincian: S:10, M:25, L:20, XL:5                   | Sisa Tagihan: Rp 2.550.000    |  |
|  | Desain : [ polo-navy-v2.pdf ] [✔ ACC Konsumen]    | Status: [ DP LUNAS (50%) ◐ ]  |  |
|  |                                                   |                               |  |
|  | Status Item: [ SEDANG DIJAHIT ● ]                 | [ + Catat Pelunasan ]         |  |
|  |                                                   | [ 📋 Salin Tagihan WA ]       |  |
|  | [ 🖨 Cetak Lembar SPK Pabrik ]                     | [ 🖨 Cetak Faktur / Kwitansi ]|  |
|  +---------------------------------------------------+-------------------------------+  |
|                                                                                         |
|  +---------------------------------------------------+-------------------------------+  |
|  | [OrderProductionWidget]                           | [OrderFulfillmentWidget]      |  |
|  | SPK #1ZTI8TUUYR-1 (Kaos Polo)                     | Status Kirim: [ BELUM SIAP ]  |  |
|  | Tahap Saat Ini: [ JAHIT (SEWING) ]                | Syarat Kirim:                 |  |
|  | Operator      : Joko Supriyanto                   | [✔] QC Lolos 100% (58 Pass)   |  |
|  | Progres       : [===========>        ] 35/60 Pcs  | [✗] Pelunasan Tagihan (50%)   |  |
|  | Kendala       : Tidak ada kendala aktif           |                               |  |
|  |                                                   | * Lunasi pembayaran untuk     |  |
|  | [ 📋 Lihat Riwayat SPK ]                          |   membuka cetak Surat Jalan.  |  |
|  +---------------------------------------------------+-------------------------------+  |
|                                                                                         |
+-----------------------------------------------------------------------------------------+
```

---

## 6. Workshop Floor Mobile PWA Wireframes (≤768px)

Factory operators work with fabric, scissors, and machines. The mobile interface enforces:
- Large tactile cards with single-finger thumb reach.
- Button height $\ge 48\text{px}$ with tap ripple/scale animation.
- Quick numeric steppers (`+1`, `+5`, `+10`, `Semua`).
- Blocker / issue report sheet with preset chips (`Bahan Kurang`, `Mesin Rusak`, `Jarum Patah`).

### 6.1 Wireframe: `SCR-PROD-MY` (Floor Operator Taskboard)

```
+------------------------------------------+
| SewERP Floor     [ 📷 Scan ] [👤 Joko(J)]|
+------------------------------------------+
| [ 📷 Scan Barcode SPK Lembar Kerja Fisik ]|
+------------------------------------------+
| TUGAS AKTIF HARI INI                     |
|                                          |
| +--------------------------------------+ |
| | SPK #1ZTI8TUUYR - Item 1             | |
| | Kaos Polo Bordir Lacoste Navy        | |
| | Target: 60 Pcs (S:10, M:25, L:20, XL:5)|
| |                                      | |
| | Tahapan : [ 🧵 JAHIT ]                | |
| | Progres : 35 / 60 Selesai (58%)      | |
| | [=============>          ]           | |
| |                                      | |
| | [ + CATAT PROGRES CEPAT ]            | |
| | [ ⚠ LAPOR KENDALA MESIN/BAHAN ]      | |
| | [ ✔ SELESAIKAN SEMUA & KIRIM KE QC ] | |
| +--------------------------------------+ |
|                                          |
| ANTREAN BERIKUTNYA (2 SPK Menunggu)      |
| +--------------------------------------+ |
| | SPK #1ZTI8ABCDE · Kemeja Drill (40 Pcs)|
| | Siap Jahit setelah potong selesai     |
| +--------------------------------------+ |
|                                          |
| [ 🏠 Tugas Saya ]       [ 📋 Riwayat ]   |
+------------------------------------------+
```

#### Bottom Sheet: Catat Progres Cepat (Modal Stepper)

```
+------------------------------------------+
| Catat Jumlah Jahit Selesai           [X] |
+------------------------------------------+
| SPK: #1ZTI8TUUYR (Kaos Polo Bordir)      |
| Saat ini: 35 / 60 Pcs                    |
|                                          |
| Tambah Jumlah Selesai:                   |
| [ - ]          [  10 Pcs  ]        [ + ] |
|                                          |
| Tombol Cepat:                            |
| [ +1 Pcs ]  [ +5 Pcs ]  [ +10 Pcs ]      |
| [ Selesaikan Sisa (25 Pcs) ]             |
|                                          |
| Total Baru: 45 / 60 Pcs                  |
|                                          |
| [ SIMPAN PROGRES SEKARANG (48px) ]       |
+------------------------------------------+
```

---

### 6.2 Wireframe: `SCR-QC-FORM` (QC Inspection Mobile/Tablet)

QC staff inspect finished batches. Quantities must match 100% of the input before release.

```
+------------------------------------------+
| INSPEKSI KUALITAS (QC)     [👤 Siti (QC)]|
+------------------------------------------+
| SPK: #1ZTI8TUUYR · Kaos Polo Bordir      |
| Total Batch Diperiksa: 60 Pcs            |
+------------------------------------------+
| HASIL PEMERIKSAAN                        |
|                                          |
|  Jumlah Lolos (Pass)     Jumlah Cacat    |
|  [     58 Pcs     ]      [   2 Pcs   ]   |
|                                          |
| RINCIAN CACAT (Jika Ada):                |
| Kategori: [ Jahitan / Obras           v] |
| Tingkat : [ ( ) Ringan  (•) Perlu Rework]|
| Catatan : Obras bagian ketiak lepas 2 pcs|
|                                          |
| BUKTI FOTO CACAT:                        |
| +-------------------+                    |
| | [📷 Foto 1]       |  [ + Tambah Foto ] |
| | defect_obras.jpg  |                    |
| +-------------------+                    |
|                                          |
| Rekomendasi Alur:                        |
| [ 58 Pcs Lanjut Packing ]                |
| [  2 Pcs Rework ke Penjahit (Joko) ]     |
|                                          |
| [ ✔ SIMPAN & VALIDASI HASIL QC (48px) ]  |
+------------------------------------------+
```

---

### 6.3 Wireframe: `SCR-PAY-FORM` (Payment Recording Slide-over / Modal)

Financial state transitions are append-only. Down payment releases production; pelunasan releases shipping.

```
+---------------------------------------------------------+
| Catat Pembayaran Order #1ZTI8TUUYR                  [X] |
+---------------------------------------------------------+
| RINCIAN TAGIHAN                                         |
| Total Tagihan      : Rp 5.100.000                       |
| Sudah Dibayar      : Rp 0                               |
| Sisa Tagihan       : Rp 5.100.000                       |
|                                                         |
| PILIHAN CEPAT:                                          |
| [ Bayar DP 50% (Rp 2.550.000) ]  [ Lunasi 100% ]        |
|                                                         |
| Nominal Diterima : [ Rp 2.550.000                     ] |
| Metode Transfer  : [ Transfer Bank BCA (123-456-789) v] |
| Tanggal Bayar    : [ 18/11/2026 14:30 📅              ] |
| Referensi / Resi : [ MBCA-TRX-98231920                 ] |
|                                                         |
| BUKTI TRANSFER (GAMBAR):                                |
| [ 📎 Unggah Bukti Transfer (bukti_dp_bca.jpg)         ] |
|                                                         |
| [ Batal ]            [ ⟳ Simpan & Buka Gate Produksi ]  |
+---------------------------------------------------------+
```

---

### 6.4 Wireframe: `SCR-SHIP-FORM` (Shipment & Dispatch Modal)

Enforces strict release gate check before generating courier resi or shipping label.

```
+---------------------------------------------------------+
| Buat Pengiriman Order #1ZTI8TUUYR                   [X] |
+---------------------------------------------------------+
| VERIFIKASI SYARAT PENGIRIMAN:                           |
| [✔] 100% Item Lolos QC (60 Pcs siap dipacking)          |
| [✔] Tagihan Lunas 100% (Rp 5.100.000 terverifikasi)     |
| Gate Status: SIAP DIKIRIM (GATE OPEN)                   |
+---------------------------------------------------------+
| INFORMASI PENGIRIMAN                                    |
| Alamat Tujuan : CV Maju Garment, Jl. Sudirman No. 45,   |
|                 Bandung, Jawa Barat (0812-3456-7890)    |
|                                                         |
| Kurir Logistik: [ JNE Cargo                         v]  |
| Layanan       : [ Trucking (JTR)                    v]  |
| Nomor Resi    : [ JNECG-982100293129                  ] |
| Ongkos Kirim  : [ Rp 120.000                          ] |
|                                                         |
| [ Batal ]                   [ 🚚 Terbitkan Surat Jalan ]|
+---------------------------------------------------------+
```

---

## 7. Factory Floor Ergonomics & Usability Standards

### 7.1 Workshop Ergonomic Checklist
1. **Touch Target Sizing**: All interactive touch targets on `SCR-PROD-MY` and `SCR-QC-FORM` must measure at least **$48\times 48\text{px}$** with minimum 8px margin spacing to prevent accidental taps when wearing work gloves or with dirty hands.
2. **High-Contrast Typography**: Body text contrast against background exceeds WCAG AAA standard ($\ge 7:1$) to ensure readability under flickering fluorescent tubes or direct skylights in garment workshops.
3. **One-Thumb Interaction**: Primary actions (`Catat Progres`, `Lapor Kendala`, `Selesaikan`) sit within the natural thumb arc on mobile screens (bottom 40% of viewport).
4. **Resilient Offline Caching**: If workshop WiFi or cellular data drops, task advancement is buffered locally in `IndexedDB`/`localStorage` and automatically synced when connectivity resumes, marked with a subtle `[ ⚡ Tersimpan Offline ]` badge.

---

## 8. Frontend Implementation Architecture (SolidJS + TailwindCSS)

```
web/
├── src/
│   ├── modules/
│   │   ├── auth/
│   │   │   ├── components/       # LoginCard, ProfileForm
│   │   │   └── pages/            # LoginPage
│   │   ├── ordering/
│   │   │   ├── components/       # OrderItemTable, SizeMatrixGrid, DesignModal, WhatsAppCopyBtn
│   │   │   └── pages/            # OrderListPage, OrderDetailPage, OrderCreatePage, PrintSpkPage
│   │   ├── production/
│   │   │   ├── components/       # FloorTaskCard, QuickStepperModal, BlockerSheet, BarcodeScannerModal
│   │   │   └── pages/            # FloorMyPage, ProductionMasterPage
│   │   ├── qc/
│   │   │   ├── components/       # DefectTallyWidget, CameraUploadPreview
│   │   │   └── pages/            # QCQueuePage, QCCheckPage
│   │   ├── billing/
│   │   │   ├── components/       # PaymentModal, LedgerTable, BalanceSummary
│   │   │   └── pages/            # PaymentLedgerPage, PrintInvoicePage
│   │   └── fulfillment/
│   │       ├── components/       # DispatchGateModal, CourierSelect
│   │       └── pages/            # ShipmentListPage, PrintDeliveryNotePage
│   ├── shared/
│   │   ├── components/           # ShimmerSkeleton, EmptyState, Button, Badge, Modal, PrintLayout
│   │   └── utils/                # formatCurrency (IDR), formatTabularDate, generateWaBillingText
```

---

## 9. Alignment & Validation Matrix

| Screen / Feature | SRS Requirement | Business Flow Gate | Status Invariance |
|:---|:---|:---|:---|
| `SCR-LOGIN` | US-AUTH-01 | Pre-Authentication | Protected JWT |
| `SCR-ORD-FORM` | US-ORD-01, 02 | Phase 1 (Booking) | `draft` $\rightarrow$ `confirmed` |
| `SCR-DES-REVIEW`| US-DES-01, 02 | Phase 2 (Design Gate) | ACC WhatsApp Upload |
| `SCR-ORD-PRINT-SPK` | FR-ORD-11 | Phase 3 (Handoff Pabrik) | Lembar kerja fisik + Barcode Base-36 |
| `SCR-PAY-FORM` | US-PAY-01, 02 | Phase 3 & Gate 4 | DP $\ge 50\%$ required to release |
| `SCR-INV-PRINT` | FR-PAY-07 | Phase 3 & Gate 4 | Salin WA Tagihan + Kwitansi resmi |
| `SCR-PROD-MY` | US-PROD-02, 03 | Phase 4 (Production) | Whole-batch stage advancement + Barcode scan |
| `SCR-QC-FORM` | US-QC-01, 02, 03 | Phase 5 (QC Gate) | Defect rework / scrap SOP loop |
| `SCR-SHIP-FORM`| US-SHIP-01, 02 | Phase 6 (Logistics) | Dual Gate: 100% QC + 100% Paid |
| `SCR-SHIP-PRINT`| FR-SHIP-06 | Phase 6 (Dispatch) | Cetak Surat Jalan 3 rangkap |
