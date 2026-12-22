# LAYOUT-01 · Header (Topbar) — Test Plan

> **Document ID**: `layout-01-header-test.md`
> **Version**: 1.0 · **Date**: 2026-12-03
> **Menguji**: [`layout-01-header.md`](./layout-01-header.md)
> **Total kasus**: 28 (18 positif, 10 negatif)

---

## 1. Setup

| Item | Nilai |
|---|---|
| Frame | `Desktop` (1440 px) |
| Target | `Topbar` dan turunannya |
| Mode | Light + Dark |

---

## 2. Positif (18)

| ID | Target layer | Properti | Ekspektasi | Status awal |
|---|---|---|---|---|
| HD-P-01 | `Topbar` | ukuran | `1440 × 48` di (0,0) | PASS |
| HD-P-02 | `Topbar` | tint | `#FCFDFC` **@ 0.70** | **FAIL** (0.80) |
| HD-P-03 | `Topbar` | backdropBlur | radius `60` | PASS |
| HD-P-04 | `Topbar_Noise_Overlay` | opacity | `0.035`, blend overlay | PASS |
| HD-P-05 | `Topbar` | inner stroke | `1 px` `#FFFFFF` @ 0.72 | PASS |
| HD-P-06 | `Topbar_Hairline` | hairline | `1 px` @ 0.078 di y=47 | PASS |
| HD-P-07 | `Topbar` | shadow | tepat 2 dropShadow (shadow-2) | PASS |
| HD-P-08 | `LogoIcon` | kotak | `32×32` r8 `#3F7D58` di (24,8) | PASS |
| HD-P-09 | `LogoLetter` | tipografi | `"S"` 16 w700 putih, center | PASS |
| HD-P-10 | `BrandText` | posisi | `x=68` | PASS |
| HD-P-11 | `BrandText` | ukuran | `20/28` w600 `#1A1A1A` | PASS |
| HD-P-12 | `ThemeToggle` | kotak | `32×32` r4 di x=1136 y=8 | PASS |
| HD-P-13 | `NotificationBtn` | kotak | `32×32` r4 di x=1176 y=8 | PASS |
| HD-P-14 | `NotifBadge` | geometri | `16×16` r999 `#C42B1C` | PASS |
| HD-P-15 | `NotifCount` | isi | `"3"` 12 w600 putih | PASS (terverifikasi `"3"`) |
| HD-P-16 | `UserProfile` | kotak | `200×32` di x=1216 y=8 | PASS |
| HD-P-17 | `Avatar` | kotak | `28×28` r999 `#E8F5EC` | PASS |
| HD-P-18 | `AvatarText` | isi | `"BS"` 12 w600 `#356B4B` | PASS |

---

## 3. Negatif (10)

| ID | Target | Kondisi terlarang | Hasil | Status awal |
|---|---|---|---|---|
| HD-N-01 | `GlobalSearch` | kotak pencarian di Topbar | **wajib tidak ada** | **FAIL** (480×32, 8/8 frame) |
| HD-N-02 | `Topbar` | tint di luar token (0.80) | wajib ditolak | **FAIL** |
| HD-N-03 | `Topbar` | Acrylic di atas Acrylic tanpa scrim | wajib ditolak | PASS |
| HD-N-04 | `Topbar` | shadow lebih berat dari shadow-2 | wajib ditolak | PASS |
| HD-N-05 | `Icon_Notifications` | ikon `14,97×16,33` non-square | wajib ditolak | **FAIL** |
| HD-N-11 | `ThemeIcon` | **emoji `"☀"` pengganti ikon tema** | wajib ditolak | **FAIL** (8/8 frame) |
| HD-N-06 | `BrandText` | menabrak `LogoIcon` | wajib ditolak | PASS |
| HD-N-07 | `Topbar` | teks transparan di atas Acrylic | wajib ditolak | PASS |
| HD-N-08 | aksi kanan | tepi melewati x=1416 | wajib ditolak | PASS |
| HD-N-09 | `NotificationBtn` | ikon off-center | wajib ditolak | PASS (dy=0) |
| HD-N-10 | `UserProfile` | chevron off-center horizontal | wajib ditolak | PASS (x=184,66) |

---

## 4. Kriteria lulus

- Semua `HD-P-*` = PASS
- Semua `HD-N-*` = tidak ada pelanggaran
- Blocker: `HD-N-01`, `HD-P-15`

## 5. Catatan

`HD-N-01` adalah blocker rilis. Kotak pencarian di Topbar bukan sekadar tidak rapi — ia bertentangan langsung dengan §2.A.1 dan muncul di **8 dari 8** frame Desktop, sehingga cacatnya sistemik.
