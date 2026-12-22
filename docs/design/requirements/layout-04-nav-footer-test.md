# LAYOUT-04 · Navigation Footer — Test Plan

> **Document ID**: `layout-04-nav-footer-test.md`
> **Version**: 1.0 · **Date**: 2026-12-03
> **Menguji**: [`layout-04-nav-footer.md`](./layout-04-nav-footer.md)
> **Total kasus**: 26 (15 positif, 11 negatif)

---

## 1. Setup

| Item | Nilai |
|---|---|
| Frame | `Mobile` (390 px) |
| Target | `MobileBottomNav` dan turunannya |
| Mode | Light + Dark |

---

## 2. Positif (15)

| ID | Target layer | Properti | Ekspektasi | Status awal |
|---|---|---|---|---|
| NF-P-01 | `MobileBottomNav` | kotak | `390×64` di `y=1236` | PASS |
| NF-P-02 | `MobileBottomNav` | tint | Acrylic **@ 0.70** | **FAIL** |
| NF-P-03 | `MobileBottomNav` | hairline atas | `1 px` @ 0.078 | PASS |
| NF-P-04 | `Tab_Tugas` | posisi x | `0` | **FAIL** (32) |
| NF-P-05 | `Tab_Antrean` | posisi x | `97,5` | **FAIL** (124) |
| NF-P-06 | `Tab_QC` | posisi x | `195` | **FAIL** (236) |
| NF-P-07 | `Tab_Riwayat` | posisi x | `292,5` | **FAIL** (320) |
| NF-P-08 | tab | lebar | `97,5` | **FAIL** (97) |
| NF-P-09 | tab | ikon `20` | ada di setiap tab | **FAIL** (tidak ada) |
| NF-P-10 | tab | label `12` w600 | ada | PASS |
| NF-P-11 | `Tab_Tugas` | indikator | `3×16` r999 di **atas** | **FAIL** |
| NF-P-12 | tab aktif | ikon | `ClipboardTaskListLtr24Filled` | **FAIL** |
| NF-P-13 | tab aktif | warna | `#356B4B` | PASS |
| NF-P-14 | tab inactive | warna | `#5C5C5C` | PASS |
| NF-P-15 | nav | safe-area bawah | dihormati | **?** |

---

## 3. Negatif (11)

| ID | Target | Kondisi terlarang | Hasil | Status awal |
|---|---|---|---|---|
| NF-N-01 | nav | 5 tab | wajib ditolak | PASS |
| NF-N-02 | nav | lebar tab tidak rata | wajib ditolak | **FAIL** |
| NF-N-03 | `Tab_Tugas` | indikator di bawah | wajib ditolak | **FAIL** |
| NF-N-04 | nav | Acrylic jadi opak penuh | wajib ditolak | PASS |
| NF-N-05 | `Tab_Riwayat` | label wrap | wajib ditolak | PASS |
| NF-N-06 | tab | tinggi < `48` | wajib ditolak | PASS |
| NF-N-07 | Desktop | footer karangan tanpa amendemen §4 | wajib ditolak | PASS |
| NF-N-08 | nav | sticky gagal saat scroll | wajib ditolak | **?** |
| NF-N-09 | nav | tab tanpa ikon | wajib ditolak | **FAIL** |
| NF-N-10 | `Tab_QC` | gap antar tab ≠ `0` | wajib ditolak | **FAIL** |
| NF-N-11 | nav | z-index < konten | wajib ditolak | PASS |

---

## 4. Kriteria lulus

- Semua `NF-P-*` = PASS
- Semua `NF-N-*` = tidak ada pelanggaran
- Blocker: `NF-P-04`…`NF-P-09`, `NF-P-11`, `NF-N-09`

## 5. Catatan

`NF-N-07` menegakkan batasan dokumen: **footer Desktop tidak ada**. Bila kelak didefinisikan, kasus ini berubah bersama amendemen `docs/design.md` §4 — tidak boleh didahului di kanvas.
