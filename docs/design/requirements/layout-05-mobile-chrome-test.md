# LAYOUT-05 · Mobile Chrome — Test Plan

> **Document ID**: `layout-05-mobile-chrome-test.md`
> **Version**: 1.0 · **Date**: 2026-12-03
> **Menguji**: [`layout-05-mobile-chrome.md`](./layout-05-mobile-chrome.md)
> **Total kasus**: 28 (16 positif, 12 negatif)

---

## 1. Setup

| Item | Nilai |
|---|---|
| Frame | `Mobile` (390 px) |
| Target | `MobileHeader`, area konten, interaksi antar band |
| Mode | Light + Dark |

---

## 2. Positif (16)

| ID | Target layer | Properti | Ekspektasi | Status awal |
|---|---|---|---|---|
| MC-P-01 | `MobileHeader` | kotak | `390×56` di `y=0` | PASS |
| MC-P-02 | `MobileHeader` | tint | Acrylic **@ 0.70** | **FAIL** |
| MC-P-03 | `MH_Brand` | tipografi | `20/28` w600 | PASS |
| MC-P-04 | `MH_RoleBadge` | kotak | `56×24` r4 | PASS |
| MC-P-05 | `MH_RoleBadge` | isi | `"PROD"` `#6B4A00` / `#FFF4CE` | PASS (teks `"PROD"`; warna belum terverifikasi) |
| MC-P-06 | `MH_Avatar` | kotak | `36×36` r999 `#E8F5EC` | PASS |
| MC-P-07 | `FloorTaskboard` | padding | `16` | PASS |
| MC-P-08 | `ScanBanner` | kotak | `358×52` di `y=72` | PASS |
| MC-P-09 | `ActiveSPKCard` | kotak | `358×380` di `y=164` | PASS |
| MC-P-10 | `QueueCard` | kotak | `358×76` | PASS |
| MC-P-11 | `QCCheck` | kotak | `390×560` di `y=676` | PASS |
| MC-P-12 | `MobileHeader` | urutan elemen | hamburger→brand→badge→kamera→avatar | PASS |
| MC-P-13 | header | sticky saat scroll | tetap di y=0 | **?** |
| MC-P-14 | aksi header | jarak | ≥ `8` | PASS |
| MC-P-15 | `FT_SectionTitle` | tipografi | `12` w600 uppercase | PASS |
| MC-P-16 | konten | area scroll | antara `y=56` dan `y=1236` | **?** |

---

## 3. Negatif (12)

| ID | Target | Kondisi terlarang | Hasil | Status awal |
|---|---|---|---|---|
| MC-N-01 | `MH_Hamburger` | **emoji `"☰"` sebagai ikon** | wajib ditolak | **FAIL** |
| MC-N-02 | `MH_Cam` | **emoji `"📷"` sebagai ikon** | wajib ditolak | **FAIL** |
| MC-N-03 | `Lucide_Menu` | **layer bernama Lucide** | wajib ditolak | **FAIL** |
| MC-N-04 | `Lucide_Camera` | **layer bernama Lucide** | wajib ditolak | **FAIL** |
| MC-N-05 | `Ambient_MatchaGlow` | glow berwarna dekoratif | wajib ditolak | **FAIL** |
| MC-N-06 | `Ambient_SakuraGlow` | glow berwarna dekoratif | wajib ditolak | **FAIL** |
| MC-N-07 | header | tinggi ≠ `56` | wajib ditolak | PASS |
| MC-N-08 | aksi header | target < `48` | wajib ditolak | PASS |
| MC-N-09 | area konten | Acrylic pada konten | wajib ditolak | PASS |
| MC-N-10 | header | elemen saling menumpuk | wajib ditolak | PASS |
| MC-N-11 | mobile | safe-area diabaikan | wajib ditolak | **?** |
| MC-N-12 | `MobileHeader` | emoji **dan** Lucide dobel | wajib ditolak | **FAIL** |

---

## 4. Kriteria lulus

- Semua `MC-P-*` = PASS
- Semua `MC-N-*` = tidak ada pelanggaran
- Blocker: `MC-N-01`…`MC-N-06`, `MC-N-12`

## 5. Catatan

`MC-N-01`/`MC-N-02` (emoji) dan `MC-N-03`/`MC-N-04` (Lucide) adalah **dua cacat berbeda** pada elemen yang sama: `MH_Hamburger` adalah layer teks berisi emoji, sementara `Lucide_Menu` adalah path vector terpisah di posisi yang sama. Keduanya harus nol.
