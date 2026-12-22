# LAYOUT-06 · Icon Optical Box — Test Plan

> **Document ID**: `layout-06-icon-optical-box-test.md`
> **Version**: 1.0 · **Date**: 2026-12-03
> **Menguji**: [`layout-06-icon-optical-box.md`](./layout-06-icon-optical-box.md)
> **Total kasus**: 34 (20 positif, 14 negatif)

---

## 1. Setup

| Item | Nilai |
|---|---|
| Frame | `Desktop` + `Mobile` |
| Target | Semua layer `Icon_*`, `StepIcon*`, `StepArrow*`, `Lucide_*`, `MH_*` |
| Mode | Light + Dark |
| Jumlah ikon kanvas | 25 |

**Cara mengukur:** ambil `x`, `y`, `width`, `height` layer ikon dan parent kotaknya. Hitung pusat dan sebaran tepi.

---

## 2. Positif (20)

| ID | Target layer | Properti | Ekspektasi | Status awal |
|---|---|---|---|---|
| ICO-P-01 | semua ikon | IconBox eksplisit | ada | **FAIL** |
| ICO-P-02 | semua ikon | ukuran box | ∈ `{12,16,20,24}` | **FAIL** (14 di luar) |
| ICO-P-03 | semua ikon | box persegi | `w = h` | **FAIL** (17 non-square) |
| ICO-P-04 | semua glyph | center dalam box | ≤ `0,5 px` | — (belum ada box) |
| ICO-P-05 | `Icon_CRM` | box sidebar | `20` di `x=24, y=8` | **FAIL** |
| ICO-P-06 | `Icon_Theme` | box di kontrol 32 | `20`, center | PASS |
| ICO-P-07 | `Icon_DateChevron` | box chevron | `16` di `x=156` | **FAIL** (10,68×5,85) |
| ICO-P-08 | `Icon_Urgent` | box badge | `12` dalam badge 24 | **FAIL** (9,98×9) |
| ICO-P-09 | `Icon_StageArrow_222` | box panah stage | `16`, center gap | **FAIL** (12×10,68) |
| ICO-P-10 | `Icon_BottleneckArrow` | box panah link | `16` | **FAIL** (12×10,68) |
| ICO-P-11 | `StepIcon1` | box stepper | `12`, `CheckmarkCircle12Filled` | **FAIL** (10×10) |
| ICO-P-12 | `Icon_AddOrder` | box CTA | `16`, center | **FAIL** (11,67) |
| ICO-P-13 | `Icon_DesignACC` | box widget | `12` di `x=195, y=87` | **FAIL** |
| ICO-P-14 | `Icon_QCPass` | box W4 | `12` di `x=20, y=60` | **FAIL** |
| ICO-P-15 | `Icon_PaymentFail` | box W4 | `12` di `x=20, y=90` | **FAIL** |
| ICO-P-16 | `Icon_FooterArrow` | box dropdown | `16` | **FAIL** (12×10,68) |
| ICO-P-17 | semua ikon | mewarisi `currentColor` | ya | PASS |
| ICO-P-18 | semua ikon | tanpa stroke manual | ya | PASS |
| ICO-P-19 | 25 ikon | tabel pemetaan Fluent | lengkap | **FAIL** |
| ICO-P-20 | ikon dekoratif | `aria-hidden` | ya | **?** |

---

## 3. Negatif (14)

| ID | Target | Kondisi terlarang | Hasil | Status awal |
|---|---|---|---|---|
| ICO-N-01 | glyph | bbox ketat tanpa box | wajib ditolak | **FAIL** |
| ICO-N-02 | satu kolom | 2 ukuran box berbeda | wajib ditolak | **FAIL** |
| ICO-N-03 | ikon | ukuran `15` (luar skala) | wajib ditolak | **FAIL** |
| ICO-N-04 | `Icon_Orders` | `13,33×16,67` | wajib ditolak | **FAIL** |
| ICO-N-05 | glyph | off-center > `0,5 px` | wajib ditolak | PASS |
| ICO-N-06 | gutter | ≠ `8 px` | wajib ditolak | **FAIL** (9,57–11,34) |
| ICO-N-07 | kolom ikon | sebaran tepi > `0,5 px` | wajib ditolak | **FAIL** (1,75) |
| ICO-N-08 | `ThemeToggle` | kontrol 32 tanpa ikon box 20 | wajib ditolak | PASS |
| ICO-N-09 | ikon | path Lucide (`Lucide_Menu`, `Lucide_Camera`) | wajib ditolak | **FAIL** |
| ICO-N-10 | ikon | stroke manual | wajib ditolak | PASS |
| ICO-N-11 | ikon | emoji (`☰`, `📷`) | wajib ditolak | **FAIL** |
| ICO-N-12 | ikon | `Filled` saat non-aktif | wajib ditolak | **?** |
| ICO-N-13 | ikon | ukuran pecahan (`16,67`) | wajib ditolak | **FAIL** |
| ICO-N-14 | `Icon_Billing` | rasio > `1,2` | wajib ditolak | **FAIL** (1,43) |

---

## 4. Kriteria lulus

- Semua `ICO-P-*` = PASS
- Semua `ICO-N-*` = tidak ada pelanggaran
- Blocker: `ICO-N-01`, `ICO-N-09`, `ICO-N-11`

## 5. Catatan

`ICO-N-05` sudah PASS karena centering **bbox** memang benar sejak awal. Yang gagal adalah `ICO-N-04`, `ICO-N-07`, `ICO-N-14` — geometri box, bukan titik tengahnya. Ini membuktikan cacatnya bersifat optik, bukan aritmetik.

`ICO-N-09` dan `ICO-N-11` adalah dua jalur berbeda masuknya ikon non-Fluent: path vector bernama Lucide, dan layer teks berisi emoji.
