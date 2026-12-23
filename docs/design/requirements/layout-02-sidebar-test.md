# LAYOUT-02 · Sidebar — Test Plan

> **Document ID**: `layout-02-sidebar-test.md`
> **Version**: 1.0 · **Date**: 2026-12-03
> **Menguji**: [`layout-02-sidebar.md`](./layout-02-sidebar.md)
> **Total kasus**: 30 (19 positif, 11 negatif)

---

## 1. Setup

| Item | Nilai |
|---|---|
| Frame | `Desktop` (1440 px) |
| Target | `Sidebar` dan turunannya |
| Mode | Light + Dark |

---

## 2. Positif (19)

| ID | Target layer | Properti | Ekspektasi | Status awal |
|---|---|---|---|---|
| SB-P-01 | `Sidebar` | lebar | `240`, padding `12` | PASS |
| SB-P-02 | `Sidebar` | tint | `#FCFDFC` **@ 0.70** | **FAIL** (0.80) |
| SB-P-03 | `Sidebar_Noise_Overlay` | opacity | `0.035` blend overlay | PASS |
| SB-P-04 | `Sidebar_Hairline` | hairline | `1 px` @ 0.078 di x=239 | PASS |
| SB-P-05 | `Menu_Dashboard` | kotak | `216×36` r4 di (12,12) | PASS |
| SB-P-06 | jarak item | gap | `4` | PASS |
| SB-P-07 | `Icon_CRM` | **IconBox 20** | `20×20` di `x=24, y=8` | **FAIL** (16,67×14,17) |
| SB-P-08 | `Label_Dashboard` | posisi | `x=52` | PASS |
| SB-P-09 | `ActiveIndicator` | geometri | `3×16` r999 di `x=0, y=10` | PASS |
| SB-P-10 | `Menu_Dashboard` | bg aktif | accent tint @ 0.12 | PASS |
| SB-P-11 | `Icon_Dashboard` | varian | `Home24Filled` | **FAIL** (vector manual) |
| SB-P-12 | `Label_Dashboard` | warna | `#356B4B` | PASS |
| SB-P-13 | `Menu_CRM` | warna/w | `#5C5C5C` w600 | PASS |
| SB-P-14 | `SidebarDivider` | geometri | `1 px`, `margin 8` | PASS |
| SB-P-15 | daftar menu | jumlah | 8 item sesuai §2.A.1 | PASS |
| SB-P-16 | `Menu_Users` | posisi | setelah divider | PASS |
| SB-P-17 | `Label_Dashboard` | tipografi | `14/20` w600 | PASS |
| SB-P-18 | `Icon_Orders` | tepi kiri | `25,67` (seragam kolom) | **FAIL** (27,33) |
| SB-P-19 | `Icon_QC` | rasio | persegi | **FAIL** (16,67×17,5) |

---

## 3. Negatif (11)

| ID | Target | Kondisi terlarang | Hasil | Status awal |
|---|---|---|---|---|
| SB-N-01 | kolom ikon | 2 ukuran box berbeda | wajib ditolak | **FAIL** |
| SB-N-02 | kolom ikon | sebaran tepi kiri > 0,5 px | wajib ditolak | **FAIL** (1,75) |
| SB-N-03 | gutter ikon→label | ≠ 8 px | wajib ditolak | **FAIL** (9,57–11,34) |
| SB-N-04 | `Menu_Fulfillment` | label terpotong | wajib ditolak | PASS |
| SB-N-05 | label | font dikecilkan agar muat | wajib ditolak | PASS |
| SB-N-06 | `Menu_Dashboard` | aktif tanpa indikator kiri | wajib ditolak | PASS |
| SB-N-07 | `Menu_QC` | emoji sebagai ikon | wajib ditolak | PASS |
| SB-N-08 | baris item | Acrylic pada item | wajib ditolak | PASS |
| SB-N-09 | `Menu_CRM` | tinggi ≠ 36 | wajib ditolak | PASS |
| SB-N-10 | `SidebarDivider` | warna/margin salah | wajib ditolak | PASS |
| SB-N-11 | `Icon_Billing` | rasio > 1,2 | wajib ditolak | **FAIL** (1,43) |

---

## 4. Kriteria lulus

- Semua `SB-P-*` = PASS
- Semua `SB-N-*` = tidak ada pelanggaran
- Blocker: `SB-P-07`, `SB-N-02`, `SB-N-03`

## 5. Catatan

`SB-P-08` menguji posisi **label**; `SB-N-02` menguji **sebaran tepi glyph**. Keduanya berbeda objek: label sudah benar di x=52, sedangkan glyph ikon yang bergerigi.
