# LAYOUT-00 · Application Shell — Test Plan

> **Document ID**: `layout-00-app-shell-test.md`
> **Version**: 1.0 · **Date**: 2026-12-03
> **Menguji**: [`layout-00-app-shell.md`](./layout-00-app-shell.md)
> **Total kasus**: 24 (14 positif, 10 negatif)

---

## 1. Setup

| Item | Nilai |
|---|---|
| Kanvas Desktop | 1440 px |
| Kanvas Mobile | 390 px |
| Mode | Light (default) + Dark |
| Tool | FigCraft `inspect_document`, `get_node` |

**Cara menjalankan:** pilih frame root → panel properties → bandingkan dengan tabel. Untuk kasus negatif, lihat apakah kondisi terlarang **ada** di kanvas.

---

## 2. Positif (14)

| ID | Target layer | Properti | Ekspektasi | Status awal |
|---|---|---|---|---|
| AS-P-01 | `Desktop` | ukuran | `1440 × 1972` di (0,0) | PASS |
| AS-P-02 | `Desktop` | fill | `#F3F3F3` | PASS |
| AS-P-03 | grid root | kolom | `240 + 1200` | PASS |
| AS-P-04 | `Sidebar` | tinggi | `1924` (y=48 → 1972) | PASS |
| AS-P-05 | area konten | origin x | `240` | PASS |
| AS-P-06 | `Mobile` | ukuran | `390 × 1300` | PASS |
| AS-P-07 | band Mobile | Σ tinggi | `56+620+560+64 = 1300` | PASS |
| AS-P-08 | `Mobile` | fill | `#F3F3F3` | PASS |
| AS-P-09 | `Desktop (Dark)` | ukuran | `1440 × 1972` | **FAIL** (1988) |
| AS-P-10 | `Desktop (Dark)` | fill | `#1B221D` | PASS |
| AS-P-11 | `AppShell` | keberadaan | layer ada, membungkus `Topbar`+`Sidebar` | **FAIL** (0/2504) |
| AS-P-12 | 17 frame root | nama region | persis §4 | PASS |
| AS-P-13 | konten | overflow | tepi kanan ≤ x=1408 | PASS |
| AS-P-14 | band | z-order | canvas < content < chrome < transient | PASS |

---

## 3. Negatif (10)

| ID | Target | Kondisi terlarang | Hasil yang diharapkan | Status awal |
|---|---|---|---|---|
| AS-N-01 | `Dashboard`↔`OrderList` | overlap | 0 px tumpang tindih | PASS |
| AS-N-02 | band Mobile | celah antar band | 0 px | PASS |
| AS-N-03 | root | `AppShell` absen | wajib ditolak | **FAIL** |
| AS-N-04 | area konten | lebar > 1200 | wajib ditolak | PASS |
| AS-N-05 | `Sidebar` | tidak sampai dasar | wajib ditolak | PASS |
| AS-N-06 | region | nama di luar §4 | wajib ditolak | PASS |
| AS-N-07 | band Mobile | Σ ≠ 1300 | wajib ditolak | PASS |
| AS-N-08 | `Desktop (Dark)` | tinggi ≠ 1972 | wajib ditolak | **FAIL** |
| AS-N-09 | Light↔Dark | paritas node | jumlah & nama layer identik | **FAIL** |
| AS-N-10 | frame root | nama di luar konvensi | wajib ditolak | PASS |

---

## 4. Kriteria lulus

- Semua `AS-P-*` = PASS
- Semua `AS-N-*` = tidak ada pelanggaran
- Blocker: `AS-P-11`, `AS-N-03`, `AS-N-08`, `AS-N-09`

## 5. Catatan

`AS-P-11` dan `AS-N-03` menguji hal yang sama dari dua polaritas — keduanya wajib nol karena `AppShell` adalah prasyarat struktural, bukan preferensi visual.
