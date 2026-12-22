# SewERP — Spesifikasi Lengkap UI/UX Mobile Device, Desain Sistem Sentuh & Master Testing Matrix

> **Document ID**: `013-mobile-ui-ux-specification-and-testing.md`  
> **Version**: 1.0 (Master Mobile Specification & Testing Blueprint) · **Date**: 2026-11-30 · **Status**: Approved Foundation  
> **Target Postures**: Mobile Device / Smartphone (Viewport 360px – 430px) & Tablet Workshop Pabrik (≤768px)  
> **Technology Stack**: SolidJS 1.8+ (Fine-Grained Reactivity) · TypeScript 5.4+ · TailwindCSS 3.4+ · Web App Manifest (PWA)  
> **Testing Suite**: Vitest 1.6+ (`@solidjs/testing-library`) · Playwright 1.44+ (Mobile Emulation: iPhone 14, Pixel 7)  
> **Direct Cross-References**:
> - [001-SRS](001-SRS.md) (Software Requirements Specification)
> - [002-Challenge](002-challenge-requirement.md) (Workshop Ergonomics & Operational Pain Points)
> - [003-Business-Flow](003-business-status-flow.md) (Status Invariants & Release Gates)
> - [006-UI/UX](006-ui-ux-sitemap-wireframe.md) (General Sitemap & Wireframes)
> - [012-Frontend-Plan](012-frontend-implementation-plan-and-testing.md) (Master Frontend Architecture)

---

## 1. Executive Summary & Mobile Ergonomics Philosophy

Dalam ekosistem konveksi pakaian di Indonesia (UMKM hingga pabrik skala menengah), penggunaan desktop komputer umumnya terbatas di meja admin/kasir depan. Sementara itu, **80% operasional lapangan (lantai potong, meja jahit, area sablon/bordir, dan meja finishing QC)** dijalankan oleh personel yang memegang perangkat seluler (*smartphone* pribadi Android/iOS atau tablet bengkel).

Lingkungan pabrik konveksi menghadirkan tantangan fisik unik:
1. **Debu serat kain dan tangan kotor/berminyak**: Operator sering kali mengenakan sarung tangan kain atau memiliki jari berdebu, menuntut target sentuh yang besar dan toleran terhadap sentuhan tidak presisi.
2. **Kebisingan mesin jahit/obras**: Notifikasi berbasis audio sering kali tenggelam; respons taktil (*haptic vibration*) dan umpan balik visual berkontras tinggi jauh lebih efektif.
3. **Pencahayaan ekstrem**: Pantulan cahaya neon langsung di atas meja potong atau area minim cahaya di lorong gudang mengharuskan kontras teks rasio tinggi (WCAG AAA $\ge 7:1$).
4. **Fluktuasi koneksi nirkabel**: Jaringan Wi-Fi pabrik sering terhalang tumpukan roll kain; aplikasi harus memiliki ketahanan luring (*offline-first task buffering*).

```mermaid
flowchart TD
    subgraph MobileErgonomics["Prinsip Ergonomi Mobile SewERP"]
        T["Target Sentuh ≥ 48x48px<br/>(Jarak antar tombol min 8px)"]
        TZ["Zona Jangkauan Ibu Jari (Thumb Zone)<br/>(Aksi utama di 40% area bawah layar)"]
        HC["Kontras Visual Tinggi (WCAG AAA ≥ 7:1)<br/>(Font mono tegas untuk angka)"]
        AF["Anti-Frustrasi & Anti-Typo<br/>(Stepper cepat +1, +5, Selesai Semua)"]
        HAP["Umpan Balik Taktil (Haptic Vibration)<br/>(Konfirmasi batch & barcode scan)"]
    end
```

---

## 2. Profil Persona & Kebutuhan Antarmuka Mobile

| Persona | Perangkat Utama | Kondisi Lingkungan | Kebutuhan Utama UI/UX |
|:---|:---|:---|:---|
| **Operator Produksi (`PROD_STAFF`)**<br/>(Tukang Potong, Penjahit, Finishing) | Smartphone Android (Redmi/Samsung 360–412px) | Berdiri/duduk dekat mesin, tangan kotor, bising | • Tombol aksi besar $\ge 48\text{px}$<br/>• Scan barcode SPK fisik via kamera HP<br/>• Stepper kuantiti cepat (`+1`, `+5`, `+10`, `Semua`)<br/>• Bottom sheet kendala (*blocker sheet*) 1-ketuk |
| **Inspektur Mutu (`QC_STAFF`)** | Smartphone / Tablet 7–8" | Berdiri di meja sortir pakaian jadi, pegang HP 1 tangan | • Input cacat dengan tombol *tally counter* (+/-)<br/>• Validasi otomatis: `Lolos + Cacat == Total`<br/>• Ambil bukti foto cacat langsung via kamera HP<br/>• Tombol segregasi: Lolos, Rework, Scrap |
| **Owner / Supervisor (`OWNER`, `ADMIN`)** | Smartphone (iPhone / Android) | Di luar kantor, belanja bahan kain, rapat pelanggan | • Kartu pesanan responsif (tanpa tabel horizontal)<br/>• Ringkasan eksekutif & botol leher (*bottlenecks*)<br/>• 1-ketuk kirim tagihan via WhatsApp deep-link<br/>• Drawer navigasi lengkap untuk modul sekunder |

---

## 3. Arsitektur Shell Aplikasi Mobile

Pada perangkat bergerak ($\le 768\text{px}$), SewERP mengadopsi **Dual-Layer Mobile Navigation Shell** yang memadukan akses cepat ibu jari di bagian bawah dengan menu ekspansi lengkap di bagian atas:

```
+-------------------------------------------------------------+
| [≡ Menu]   SewERP  [STAFF]             [📷 Scan]  [👤 Joko] | <- MobileHeader (Sticky 56px)
+-------------------------------------------------------------+
|                                                             |
|                    AREA KONTEN HALAMAN                      |
|          (Tersaji dalam format kartu adaptif &              |
|           komponen sentuh berorientasi vertikal)            |
|                                                             |
+-------------------------------------------------------------+
| [ ⚡ Tersimpan Offline: 2 Aksi Mengantre ]                  | <- Floating Sync Pill (Kondisional)
+-------------------------------------------------------------+
| [ 🏠 Tugas ]  [ 📦 Antrean ]  [ 🔍 QC ]  [ 📋 Riwayat ]     | <- MobileBottomNav (Sticky 64px + pb-safe)
+-------------------------------------------------------------+
```

### 3.1 Komponen `MobileHeader`
- **Posisi**: Sticky di puncak layar (`sticky top-0 z-30 h-14 bg-white border-b border-slate-200 px-4 flex items-center justify-between`).
- **Elemen**:
  1. *Hamburger Button*: Membuka `MobileDrawer` dengan sentuhan sekali ketuk.
  2. *Brand & Role Indicator*: Teks "SewERP" dengan badge warna peran aktif (`PROD`, `QC`, `OWNER`).
  3. *Quick Camera Barcode Trigger*: Tombol pemindai barcode SPK fisik via kamera ponsel.
  4. *User Avatar*: Inisial staf dengan tautan cepat ke profil.

### 3.2 Komponen `MobileDrawer` (Navigasi Sekunder Lengkap)
- Menyelesaikan batasan ruang pada Bottom Nav dengan menyediakan menu laci geser (*slide-over sheet*) dari kiri:
  - Ringkasan Dashboard
  - Katalog Pesanan
  - CRM Data Pelanggan
  - Antrean Lantai Produksi
  - Pemeriksaan Mutu (QC)
  - Keuangan & Pencatatan Kasir (Billing)
  - Logistik & Surat Jalan Pengiriman
  - Administrasi Staf (Khusus Owner)
  - Keluar Akun (Logout)
- Dilengkapi penutup otomatis saat latar belakang diketuk atau tombol *Escape/Back* ditekan.

### 3.3 Komponen `MobileBottomNav` (Dinamis Berbasis Peran)
- Terpasang permanen di bawah layar dengan dukungan padding area aman (*safe area insets* `pb-safe` untuk iPhone dengan *home bar*).
- Konfigurasi tab spesifik per peran:
  - **Operator Pabrik (`PROD_STAFF`)**: `[Tugas Saya]` · `[Antrean]` · `[Scan SPK]` · `[Riwayat]` · `[Profil]`
  - **Inspektur Mutu (`QC_STAFF`)**: `[Antrean QC]` · `[Inspeksi]` · `[Scan SPK]` · `[Laporan]` · `[Profil]`
  - **Owner / Administrator (`OWNER`, `ADMIN`)**: `[Dashboard]` · `[Pesanan]` · `[Pabrik]` · `[Tagihan]` · `[Menu (Drawer)]`

---

## 4. Komponen Sentuh & Pola Interaksi Adaptif

### 4.1 Transformasi Dialog: `AdaptiveSheetModal`
Dialog konvensional yang melayang di tengah layar desktop tidak ergonomis di ponsel karena sulit dijangkau satu tangan. `Modal` diubah menjadi **Adaptive Bottom Sheet**:
- Desktop ($\ge 640\text{px}$): Dialog di tengah layar dengan margin otomatis.
- Mobile ($< 640\text{px}$): Meluncur dari dasar layar (*slide-up from bottom*), sudut atas membulat (`rounded-t-3xl`), dilengkapi pegangan geser (*drag handle* `w-12 h-1.5 bg-slate-300 rounded-full mx-auto my-2`), dan seluruh tombol aksi utama diposisikan di baris bawah.

### 4.2 Eliminasi Tabel Horizontal: `MobileDataCard` (Adaptive Cards)
Tabel multi-kolom yang memerlukan *horizontal scroll* diganti secara otomatis pada mobile menjadi kartu data:
- **`MobileOrderCard`**:
  - Baris atas: `#ORDER_NUMBER` (font mono tebal) + `Status Badge` (Produksi & Pembayaran).
  - Baris tengah: Nama Pelanggan, Total Qty, Nilai Order, dan *Relative Deadline Pill* (cth: *"Sisa 2 Hari"* berwarna merah jika $< 3$ hari).
  - Baris bawah: Tombol aksi sentuh cepat (Salin WA Tagihan, Cetak SPK, Lihat Rincian).
- **`MobileCustomerCard`**:
  - Nama pelanggan, inisial avatar, total order aktif, dan tombol 1-ketuk telepon (`tel:...`) atau chat WhatsApp (`https://wa.me/...`).
- **`MobilePaymentCard`**:
  - Nomor referensi pembayaran, nominal Rupiah tebal, metode pembayaran (Transfer BCA, Tunai), dan status verifikasi gerbang rilis.
- **`MobileShipmentCard`**:
  - Nomor resi pengiriman, kurir logistik (JNE Cargo, Lalamove), alamat tujuan ringkas, dan status Surat Jalan.

### 4.3 Pemindai Barcode Kamera In-App (`CameraBarcodeScannerModal`)
- Membuka aliran video kamera belakang ponsel (`facingMode: 'environment'`).
- Menggunakan API peramban modern `BarcodeDetector` (mendukung Code 128 SPK dan QR Code) dengan visual *laser scan overlay*.
- Menghasilkan getaran haptic konfirmasi (`navigator.vibrate?.([40, 20, 40])`) saat barcode berhasil terbaca, lalu seketika mengarahkan pengguna ke SPK atau Order terkait.

### 4.4 Matriks Ukuran Sentuh (`MobileSizeBreakdownCard`)
- Pada desktop: Tabel baris tunggal (`XS | S | M | L | XL | 2XL | 3XL`).
- Pada mobile: Berubah menjadi grid kartu sentuh 2 kolom atau 4 baris, di mana setiap ukuran memiliki tombol stepper sentuh `[-]` dan `[+]` berukuran minimal $44\times 44\text{px}$, dengan perhitungan *live subtotal* dan *total kuantiti* seketika tanpa *keyboard overlap*.

### 4.5 Formulir Pemeriksaan QC Ponsel (`MobileQCCheckForm`)
- Dua kotak angka besar untuk `Lolos` dan `Cacat` dengan tombol *tally* satu ketuk (`+1`, `+5`, `Semua`).
- Indikator kesetaraan matematis: Tombol submit terkunci warna merah jika `Lolos + Cacat != Total Batch`, dan otomatis hijau aktif jika cocok 100%.
- Ambil foto bukti cacat kain/jahitan langsung via kamera perangkat (`<input type="file" accept="image/*" capture="environment" />`) lengkap dengan pratinjau thumbnail.

### 4.6 1-Tap WhatsApp Deep Linking
- Tombol penagihan dan pembagian status di mobile langsung memicu skema URL `whatsapp://send?text=...` atau `https://wa.me/?text=...`, membuka aplikasi resmi WhatsApp di ponsel staf dengan draf pesan berbahasa Indonesia yang telah terformat rapi.

---

## 5. Master Mobile UI & UX Testing Matrix

Untuk menjamin keandalan, stabilitas visual, dan ergonomi sentuhan pada seluruh varian perangkat, disusun matriks pengujian komprehensif yang mencakup 5 dimensi evaluasi:

```mermaid
flowchart LR
    A["Dimensi 1:<br/>Responsivitas & Viewport"] --> Matrix["Master Mobile Test Suite"]
    B["Dimensi 2:<br/>Ergonomi & Ukuran Target Sentuh"] --> Matrix
    C["Dimensi 3:<br/>Navigasi & Transisi Bottom Sheet"] --> Matrix
    D["Dimensi 4:<br/>Integrasi Sensor & Kamera"] --> Matrix
    E["Dimensi 5:<br/>Ketahanan Offline & PWA"] --> Matrix
```

### 5.1 Matriks Dimensi Pengujian

| ID Pengujian | Dimensi Evaluasi | Metrik / Toleransi Kegagalan | Metode Pengujian | Target Perangkat / Emulator |
|:---|:---|:---|:---|:---|
| **TC-MOB-01** | *Viewport Responsiveness* | Zero Horizontal Scroll (`scrollWidth == clientWidth`), CLS = 0 | Playwright Visual & Geometry Audit | iPhone 14 (390×844), Pixel 7 (412×915), Galaxy S20 (360×800) |
| **TC-MOB-02** | *Touch Target Ergonomics* | Luas elemen interaktif $\ge 48\times 48\text{px}$, jarak antar tombol $\ge 8\text{px}$ | DOM Bounding Box Automated Assertion | Seluruh komponen tombol di mobile |
| **TC-MOB-03** | *Adaptive Bottom Sheet* | Tampil meluncur dari bawah pada $< 640\text{px}$, modal tengah pada $\ge 640\text{px}$ | Vitest Component Test & Playwright | Viewport 375px vs Viewport 1280px |
| **TC-MOB-04** | *Drawer & Shell Navigation* | Buka drawer via hamburger, navigasi ke CRM/Billing, tutup via backdrop click | Playwright E2E Navigation Spec | Mobile Emulation (hasTouch: true) |
| **TC-MOB-05** | *Role-Based Bottom Nav* | Operator hanya melihat tab pabrik; Owner melihat tab transaksi & drawer | Vitest Role Guard & Playwright E2E | Role PROD_STAFF vs OWNER |
| **TC-MOB-06** | *Adaptive Cards Listing* | Tabel disembunyikan (`hidden md:table`), kartu ditampilkan (`block md:hidden`) | Playwright Selector Visibility Check | Halaman `/orders`, `/customers`, `/payments` |
| **TC-MOB-07** | *Touch Stepper Size Matrix* | Kuantiti bertambah via tombol `+` tanpa memicu zoom layar pada iOS | Vitest Unit Test & Playwright Touch | Komponen `SizeMatrixGrid` |
| **TC-MOB-08** | *QC Mobile Math Reconciliation* | Submit diblokir jika `Lolos + Cacat != Total`; tombol hijau jika valid | Vitest Logic Test & Playwright Form | Halaman `/qc/:id/check` |
| **TC-MOB-09** | *Camera Barcode Scanner Flow* | Video stream termuat, simulasi deteksi barcode memicu haptic & navigasi | Vitest Mock API & Playwright Mock | Kamera emulator MediaDevices |
| **TC-MOB-10** | *1-Tap WhatsApp Deep Link* | URL terenkode valid (`https://wa.me/?text=...`) dan memicu navigasi | Vitest Template Unit Test | Utilitas `waTemplates.ts` |
| **TC-MOB-11** | *Offline Queue & Sync Pill* | Transisi offline memunculkan pill peringatan; mutasi tersimpan di buffer lokal | Vitest Hook Test & Playwright Offline | Simulasi Network Offline di browser |
| **TC-MOB-12** | *PWA Manifest & Safe Area* | `manifest.webmanifest` valid, meta viewport `user-scalable=no`, padding `pb-safe` | Static Manifest Audit & CSS Check | `index.html` & CSS Inspection |

---

## 6. Spesifikasi Rinci Test Suite Mobile

### 6.1 Unit & Component Tests (Vitest + `@solidjs/testing-library`)

File-file pengujian unit berlokasi di `frontend/tests/unit/mobile/`:

1. **`tests/unit/mobile/AdaptiveCard.test.tsx` (UT-MOB-01)**:
   - Memvalidasi perenderan header, konten anak, dan slot footer kartu.
   - Memastikan kelas padding sentuh dan border kontras diterapkan.

2. **`tests/unit/mobile/MobileDrawer.test.tsx` (UT-MOB-02)**:
   - Memvalidasi bahwa drawer tidak dirender saat `isOpen={false}`.
   - Memvalidasi pemicuan callback `onClose` saat tombol tutup atau area backdrop diklik.
   - Memvalidasi filter menu berdasarkan peran pengguna aktif (`isOwner`).

3. **`tests/unit/mobile/MobileBottomNav.test.tsx` (UT-MOB-03)**:
   - Memvalidasi bahwa staf produksi mendapatkan rute `/production/my` dan tab scan barcode.
   - Memvalidasi bahwa akun admin/owner mendapatkan tab `/dashboard`, `/orders`, `/payments`.

4. **`tests/unit/mobile/haptics.test.ts` (UT-MOB-04)**:
   - Melakukan mock terhadap `navigator.vibrate`.
   - Menguji pemanggilan getaran pola ringan (`20ms`), sukses (`[40, 20, 40]ms`), dan peringatan (`[60, 40, 60]ms`).
   - Memastikan tidak melempar error pada peramban yang tidak mendukung API getaran.

5. **`tests/unit/mobile/waDeepLink.test.ts` (UT-MOB-05)**:
   - Memvalidasi pembangkitan URL WhatsApp resmi (`https://wa.me/?text=...`).
   - Memvalidasi penanganan karakter khusus Indonesia, spasi, dan rincian harga berformat Rupiah.

---

### 6.2 Playwright Mobile Device Emulation E2E Specs

File-file pengujian integrasi berlokasi di `frontend/tests/e2e/mobile/`:

#### File 1: `tests/e2e/mobile/e2e-m01-shell-and-navigation.spec.ts`
- **Konfigurasi Emulasi**: `devices['iPhone 14']` (`width: 390, height: 844, isMobile: true, hasTouch: true`).
- **Skenario**:
  1. Login sebagai Admin / Owner.
  2. Verifikasi visibilitas `MobileHeader` dan `MobileBottomNav`.
  3. Buka `MobileDrawer` via tombol hamburger, pastikan opsi "Pelanggan (CRM)" dan "Keuangan (Billing)" terlihat.
  4. Klik menu "Pelanggan (CRM)", verifikasi perpindahan rute ke `/customers` dan drawer otomatis tertutup.
  5. Periksa ketiadaan scrollbar horizontal di seluruh viewport (`window.innerWidth === document.documentElement.clientWidth`).

#### File 2: `tests/e2e/mobile/e2e-m02-order-adaptive-cards.spec.ts`
- **Konfigurasi Emulasi**: `devices['Pixel 7']` (`width: 412, height: 915, isMobile: true, hasTouch: true`).
- **Skenario**:
  1. Masuk ke halaman `/orders`.
  2. Pastikan tabel desktop berstatus tersembunyi (`table.hidden.md\\:table`).
  3. Verifikasi kemunculan elemen kartu adaptif (`.mobile-order-card`).
  4. Uji interaksi tombol "Salin WA" pada kartu pertama dan periksa clipboard atau pesan konfirmasi toast.
  5. Buka detail pesanan (`/orders/:id`), pastikan bilah aksi mengambang (*Floating Action Bar*) muncul di dasar layar.

#### File 3: `tests/e2e/mobile/e2e-m03-floor-operator-ergonomics.spec.ts`
- **Konfigurasi Emulasi**: `devices['Pixel 7']`.
- **Skenario**:
  1. Login sebagai Operator Lantai Pabrik (`PROD_STAFF`).
  2. Buka halaman tugas saya `/production/my`.
  3. Verifikasi ukuran tombol "Catat Progres" dan "Lapor Kendala" memiliki tinggi minimal $48\text{px}$.
  4. Buka modal stepper cepat, tekan tombol preset `+5 Pcs`, dan simpan progres.
  5. Verifikasi pembaruan kuantiti progres secara instan tanpa re-render yang mengganggu.

#### File 4: `tests/e2e/mobile/e2e-m04-qc-inspector-touch.spec.ts`
- **Konfigurasi Emulasi**: `devices['iPhone 14']`.
- **Skenario**:
  1. Login sebagai Staf QC (`QC_STAFF`).
  2. Buka antrean `/qc` dan masuk ke form inspeksi `/qc/1/check`.
  3. Uji tombol *tally counter* untuk kuantiti cacat: ubah angka dan amati indikator rekonsiliasi.
  4. Saat `Lolos + Cacat != Total`, pastikan tombol submit berstatus disabled atau memicu toast validasi.
  5. Sesuaikan kuantiti hingga pas $100\%$, pastikan tombol submit aktif dan data berhasil terkirim.

#### File 5: `tests/e2e/mobile/e2e-m05-bottom-sheet-dialogs.spec.ts`
- **Konfigurasi Emulasi**: `devices['iPhone 14']`.
- **Skenario**:
  1. Buka modal laporan kendala atau modal pencatatan pembayaran di layar ponsel.
  2. Pastikan dialog menempel di bagian bawah layar (`items-end`) dengan sudut membulat atas.
  3. Verifikasi adanya pegangan geser (*drag handle pill*).
  4. Ketuk area gelap luar (*backdrop*) dan pastikan bottom sheet tertutup rapi.

#### File 6: `tests/e2e/mobile/e2e-m06-offline-resilience.spec.ts`
- **Konfigurasi Emulasi**: `devices['Pixel 7']`.
- **Skenario**:
  1. Masuk ke `/production/my`.
  2. Simulasikan mode offline peramban (`context.setOffline(true)`).
  3. Catat progres pekerjaan; pastikan aksi berhasil diterima secara lokal dan indikator `[ Offline (1 Tersimpan) ]` muncul.
  4. Pulihkan koneksi (`context.setOffline(false)`).
  5. Amati antrean otomatis tersinkronisasi kembali ke backend dan badge kembali hijau `Online`.

---

## 7. Rincian Pekerjaan Implementasi (Granular Work Breakdown)

```
[Phase 1: Foundation & Shell]
├── T1.1: Pembuatan utilitas haptic feedback (frontend/src/shared/utils/haptics.ts)
├── T1.2: Pembuatan komponen MobileHeader (frontend/src/shared/components/layout/MobileHeader.tsx)
├── T1.3: Pembuatan komponen MobileDrawer (frontend/src/shared/components/layout/MobileDrawer.tsx)
├── T1.4: Pembaruan MobileBottomNav dengan peran dinamis (frontend/src/shared/components/layout/MobileBottomNav.tsx)
└── T1.5: Integrasi shell di frontend/src/App.tsx

[Phase 2: Adaptive Touch Primitives]
├── T2.1: Transformasi Modal menjadi Adaptive Bottom Sheet (frontend/src/shared/components/ui/Modal.tsx)
├── T2.2: Pembuatan komponen AdaptiveCard (frontend/src/shared/components/ui/AdaptiveCard.tsx)
├── T2.3: Pembuatan CameraBarcodeScannerModal (frontend/src/shared/components/scanner/CameraBarcodeScannerModal.tsx)
└── T2.4: Konfigurasi Web App Manifest & meta viewport (frontend/public/manifest.webmanifest & index.html)

[Phase 3: Domain Screen Mobile Adaptation]
├── T3.1: Adaptasi kartu mobile pada OrderListPage & OrderDetailPage
├── T3.2: Adaptasi grid sentuh pada SizeMatrixGrid (XS-3XL touch counters)
├── T3.3: Adaptasi formulir sentuh & kamera bukti cacat pada QCCheckPage
├── T3.4: Adaptasi kartu mobile pada CustomerListPage
├── T3.5: Adaptasi kartu mobile pada PaymentListPage
└── T3.6: Adaptasi kartu mobile pada ShipmentListPage

[Phase 4: Testing & Verification]
├── T4.1: Penulisan unit test suite mobile (tests/unit/mobile/*.test.tsx)
├── T4.2: Konfigurasi emulasi mobile di tests/playwright.config.ts
├── T4.3: Penulisan skenario Playwright E2E mobile (tests/e2e/mobile/*.spec.ts)
└── T4.4: Eksekusi pengujian vitest, playwright, typecheck, dan production build
```

---

## 8. Verifikasi Kualitas Akhir

Sebelum pekerjaan implementasi dinyatakan selesai, rangkaian pengujian berikut wajib lulus $100\%$ tanpa toleransi kesalahan:

```bash
# 1. Pengecekan tipe statis TypeScript
cd /home/hikuga/SewERP/frontend && bun run typecheck

# 2. Eksekusi seluruh Unit Test (termasuk modul sentuh & mobile)
cd /home/hikuga/SewERP/frontend && bun run test:unit

# 3. Eksekusi E2E Test dengan emulasi peramban seluler (iPhone & Pixel)
cd /home/hikuga/SewERP/frontend && bun run test:e2e

# 4. Kompilasi bundle produksi Vite
cd /home/hikuga/SewERP/frontend && bun run build
```
Semua artefak pengujian dan tangkapan layar responsif akan didokumentasikan di `walkthrough.md`.
