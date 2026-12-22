# LAYOUT-03 · Content Region — Test Plan

> **Document ID**: `layout-03-content-region-test.md`
> **Version**: 1.0 · **Date**: 2026-12-03
> **Menguji**: [`layout-03-content-region.md`](./layout-03-content-region.md)
> **Total kasus**: 26 (15 positif, 11 negatif)

---

## 1. Setup

| Item | Nilai |
|---|---|
| Frame | `Desktop` (1440 px) |
| Target | Kolom konten `x=240…1440` |
| Mode | Light + Dark |

---

## 2. Positif (15)

| ID | Target layer | Properti | Ekspektasi | Status awal |
|---|---|---|---|---|
| CR-P-01 | konten | padding | `32` | PASS |
| CR-P-02 | isi efektif | rentang | `272` … `1408` | PASS |
| CR-P-03 | `DashTitle` | posisi | `x=32, y=32` | PASS |
| CR-P-04 | `DashTitle` | tipografi | `24/32` w600 | PASS |
| CR-P-05 | `DashSubtitle` | warna | `#5C5C5C` | PASS |
| CR-P-06 | `DateFilter` | tepi kanan | `x=1168` | PASS |
| CR-P-07 | KPI row | posisi x | `32 / 320 / 608 / 896` | PASS |
| CR-P-08 | KPI row | gap | `16` | PASS |
| CR-P-09 | `KPI_Omset` | kotak | `272×132` r8 | PASS |
| CR-P-10 | `KPI_Omset` | padding | `20` | PASS |
| CR-P-11 | `FunnelPipeline` | kotak | `1136×104` di y=260 | PASS |
| CR-P-12 | `PesananMendesak` | kotak | `664×200` di y=388 | PASS |
| CR-P-13 | `AktivitasTerbaru` | kotak | `448×200` di `x=720` | PASS |
| CR-P-14 | `ChartJS` | kotak | `1136×208` di y=612 | PASS |
| CR-P-15 | semua elemen | grid | x/y kelipatan `4` | PASS |

---

## 3. Negatif (11)

| ID | Target | Kondisi terlarang | Hasil | Status awal |
|---|---|---|---|---|
| CR-N-01 | `KPI_Piutang` | x ≠ `896` | wajib ditolak | PASS |
| CR-N-02 | `FunnelPipeline` | lebar ≠ `1136` | wajib ditolak | PASS |
| CR-N-03 | kartu | radius `16` | wajib ditolak | PASS |
| CR-N-04 | kartu | shadow > shadow-2 | wajib ditolak | PASS |
| CR-N-05 | teks | menempel tepi kartu | wajib ditolak | PASS |
| CR-N-06 | `PesananMendesak`↔`AktivitasTerbaru` | overlap | wajib ditolak | PASS |
| CR-N-07 | gap kartu | ≠ `16`/`24` | wajib ditolak | PASS |
| CR-N-08 | `Dashboard` | tinggi ≠ `844` | wajib ditolak | PASS |
| CR-N-09 | elemen | melewati `x=1408` | wajib ditolak | PASS |
| CR-N-10 | `ChartJS` | Acrylic pada chart | wajib ditolak | PASS |
| CR-N-11 | `KPI_Omset` | kartu KPI memakai blur | wajib ditolak | PASS |

---

## 4. Kriteria lulus

- Semua `CR-P-*` = PASS
- Semua `CR-N-*` = tidak ada pelanggaran
- Tidak ada blocker — region ini sudah bersih

## 5. Catatan

Region konten adalah bagian paling sehat dari kanvas. Skor tinggi di sini tidak melegitimasi cacat di region lain; kriteria lulus dihitung per region.
