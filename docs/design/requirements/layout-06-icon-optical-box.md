# LAYOUT-06 · Icon Optical Box

> **Document ID**: `layout-06-icon-optical-box.md`
> **Version**: 1.0 · **Date**: 2026-12-03 · **Status**: Approved
> **Region**: Primitif lintas-region (semua ikon)
> **Sumber acuan**: `docs/design.md` §1.6 (ikonografi), §1.8 (radius), §6 (stop conditions)
> **Pasangan tes**: [`layout-06-icon-optical-box-test.md`](./layout-06-icon-optical-box-test.md)

---

## 1. Masalah yang diselesaikan

Pada kanvas saat ini, ikon dibuat sebagai `VECTOR` dengan bounding-box **ketat mengikuti batas tinta glyph**. Akibatnya:

| Ikon | Ukuran terukur |
|---|---|
| `Icon_QC` | `16,67 × 17,50` |
| `Icon_Billing` | `16,67 × 11,67` |
| `Icon_Orders` | `13,33 × 16,67` |
| `Icon_CRM` | `16,67 × 14,17` |
| `Icon_DateChevron` | `10,68 × 5,85` |

Semuanya **berpusat di titik yang sama** (x=34 di sidebar, dy=0 di tombol), sehingga uji centering bounding-box selalu lulus. Namun karena tinggi dan lebar tinta berbeda-beda, **tepi kiri/kanan glyph menyebar** — terukur `1,75 px` pada kolom sidebar. Itulah yang terbaca mata sebagai "ikon tidak center".

**Diagnosis:** centering bbox benar, centering **optik** salah. Kotak optiknya tidak ada.

---

## 2. Prinsip

> **IconBox adalah primitif perataan. Glyph tidak pernah menjadi primitif.**

```
┌──────── IconBox 20 ────────┐
│      ┌── glyph ──┐         │
│      │    16     │         │   glyph: x=(20−gw)/2
│      │           │         │          y=(20−gh)/2
│      └───────────┘         │
└────────────────────────────┘
 x=24                        x=44
```

Karena kotak selalu persegi dan posisinya identik, tepi luar kotak menjadi acuan perataan — bukan tepi tinta.

---

## 3. Skala box

| Box | Pemakaian |
|---|---|
| `12` | ikon status di dalam badge |
| `16` | tombol kecil, chevron, input, panah |
| `20` | menu sidebar, topbar, tab bottom nav, ikon tombol 32/40 |
| `24` | header mobile, tombol aksi utama, empty state |

**Ukuran di luar `{12, 16, 20, 24}` dilarang.** Termasuk 10 (`StepIcon` saat ini) dan 14,97 / 16,67 (glyph mentah).

---

## 4. Aturan penempatan

1. Glyph selalu di dalam `IconBox` persegi.
2. Glyph di-center di dalam box: `x = (box − gw) / 2`, `y = (box − gh) / 2`.
3. `IconBox` di-center di dalam kontrol induk bila kontrol simetris (tombol 32, 40, tab).
4. `IconBox` menjadi awal perataan terhadap teks: gutter = jarak dari tepi kanan box ke awal teks.

---

## 5. Pemetaan per region

### 5.1 Sidebar

| Properti | Nilai |
|---|---|
| Box | `20` |
| Posisi box | `x=24, y=8` (dalam item 216×36) |
| Pusat box | `x=34` |
| Gutter ke label | `8` (box 44 → label 52) |

### 5.2 Topbar

| Kontrol | Box | Posisi |
|---|---|---|
| `ThemeToggle` (32×32) | 20 | center → `x=6, y=6` |
| `NotificationBtn` (32×32) | 20 | center → `x=6, y=6` |
| Chevron di `UserProfile` | 16 | rata kanan → `x=180` |

### 5.3 Konten

| Ikon | Box | Catatan |
|---|---|---|
| `Icon_DateChevron` | 16 | di `DateFilter` 184×32, rata kanan `x=156` |
| `Icon_BottleneckArrow` | 16 | setelah link teks |
| `Icon_PiutangArrow` | 16 | setelah link teks |
| `Icon_StageArrow_*` | 16 | di-center pada gap antar stage |
| `Icon_Urgent` | 12 | di dalam badge 24, `x=9, y=6` |
| `StepIcon1..5` | 12 | `CheckmarkCircle12Filled` / `Circle12Filled` |
| `Icon_AddOrder` | 16 | di CTA 184×32 |
| `Icon_DesignACC` | 12 | sebelum teks status |
| `Icon_QCPass` | 12 | di W4, `x=20, y=60` |
| `Icon_PaymentFail` | 12 | di W4, `x=20, y=90` |
| `Icon_FooterArrow` | 16 | di footer dropdown |

### 5.4 Mobile

| Ikon | Box |
|---|---|
| `Navigation24Regular` | 20 |
| `Camera24Regular` | 20 |
| tab bottom nav | 20 |

---

## 6. Tabel pemetaan Fluent (25 ikon)

Setiap ikon kanvas **wajib** punya padanan Fluent. Yang tidak punya padanan dipetakan ke ikon terdekat sesuai §1.6 (mis. pabrik → `Board`).

| Nama layer | Fluent Regular | Filled (aktif) | Box |
|---|---|---|---|
| `Icon_Dashboard` | `Home24Regular` | `Home24Filled` | 20 |
| `Icon_CRM` | `People24Regular` | `People24Filled` | 20 |
| `Icon_Orders` | `ShoppingBag24Regular` | `ShoppingBag24Filled` | 20 |
| `Icon_Production` | `Board24Regular` | `Board24Filled` | 20 |
| `Icon_QC` | `ShieldCheckmark24Regular` | `ShieldCheckmark24Filled` | 20 |
| `Icon_Billing` | `Payment24Regular` | `Payment24Filled` | 20 |
| `Icon_Fulfillment` | `VehicleTruck24Regular` | `VehicleTruck24Filled` | 20 |
| `Icon_Users` | `PersonSettings20Regular` | `PersonSettings20Filled` | 20 |
| `Icon_Theme` | `WeatherSunny24Regular` | `WeatherMoon24Regular` | 20 |
| `Icon_Notifications` | `Alert24Regular` | `Alert24Filled` | 20 |
| `Icon_ProfileChevron` | `ChevronDown24Regular` | — | 16 |
| `Icon_DateChevron` | `ChevronDown24Regular` | — | 16 |
| `Icon_Search` | `Search24Regular` | — | 16 |
| `Icon_BottleneckArrow` | `ArrowRight24Regular` | — | 16 |
| `Icon_PiutangArrow` | `ArrowRight24Regular` | — | 16 |
| `Icon_StageArrow_222` | `ArrowRight24Regular` | — | 16 |
| `Icon_StageArrow_446` | `ArrowRight24Regular` | — | 16 |
| `Icon_StageArrow_670` | `ArrowRight24Regular` | — | 16 |
| `Icon_StageArrow_894` | `ArrowRight24Regular` | — | 16 |
| `Icon_Urgent` | `Warning12Filled` | — | 12 |
| `Icon_AddOrder` | `Add24Regular` | — | 16 |
| `Icon_DesignACC` | `CheckmarkCircle12Filled` | — | 12 |
| `Icon_QCPass` | `CheckmarkCircle12Filled` | — | 12 |
| `Icon_PaymentFail` | `DismissCircle12Filled` | — | 12 |
| `Icon_FooterArrow` | `ArrowRight24Regular` | — | 16 |

---

## 7. Aturan visual

- Ikon **mewarisi** `currentColor`; tidak ada fill warna sendiri kecuali status.
- Tidak boleh ada stroke manual — ikon Fluent adalah path terisi.
- Varian `Filled` **hanya** untuk kondisi aktif/terpilih.
- Ikon dekoratif: `aria-hidden="true"`.
- Tombol ikon-saja: wajib `aria-label`.

---

## 8. Larangan

- Glyph tanpa IconBox (bbox ketat).
- Dua ukuran box dalam satu kolom.
- Ukuran di luar `12/16/20/24`.
- Glyph tidak persegi sebagai layer akhir.
- Emoji sebagai ikon.
- Path Lucide / FontAwesome / Material.
- Stroke manual pada ikon.

---

## 9. Dampak penerapan

Perbaikan ini **tidak menggeser layout**. Di sidebar: item `x=12`, padding `12` → box `x=24…44`, gutter `8`, label `x=52` — persis posisi teks yang sudah ada. Yang berubah hanya glyph masuk ke kotak persegi.

---

## 10. Rujukan

- `docs/design.md` §1.6, §1.8, §5.3, §6
- `@fluentui/svg-icons`
