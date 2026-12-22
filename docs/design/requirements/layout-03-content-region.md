# LAYOUT-03 · Content Region

> **Document ID**: `layout-03-content-region.md`
> **Version**: 1.0 · **Date**: 2026-12-03 · **Status**: Approved
> **Region**: Area konten (Desktop)
> **Sumber acuan**: `docs/design.md` §1.2, §1.7, §1.8, §2.A.2–§2.A.4, §4
> **Pasangan tes**: [`layout-03-content-region-test.md`](./layout-03-content-region-test.md)

---

## 1. Tujuan

Region konten adalah tempat seksi layar ditumpuk secara vertikal. Ia bukan komponen visual; ia kontrak padding dan grid.

---

## 2. Kotak

| Properti | Nilai |
|---|---|
| Origin | `x=240, y=48` |
| Lebar | `1200` |
| Padding | `32` |
| Isi efektif | `x=272` … `x=1408` (lebar `1136`) |
| Fill | `#F3F3F3` |

```
240 ─────────────────────────────────────── 1440
    ┌─ pad 32 ──────────────────── pad 32 ─┐
    │ 272                            1408   │
    │      isi 1136                          │
    └───────────────────────────────────────┘
```

---

## 3. Tumpukan seksi

| Seksi | Tinggi | y mulai | y akhir |
|---|---|---|---|
| `Dashboard` | `844` | `48` | `892` |
| `OrderList` | `460` | `892` | `1352` |
| `OrderDetail` | `620` | `1352` | `1972` |

**Aturan:** Σ tinggi = `1924` (dari y=48 sampai 1972). Tidak boleh ada celah, tidak boleh ada overlap 1 px pun.

---

## 4. Grid internal

| Aturan | Nilai |
|---|---|
| Semua x/y | kelipatan `4` |
| Gap kartu | `16` atau `24` |
| Padding kartu | `20` |
| Radius kartu | `8` |
| Shadow kartu | `--shadow-2` |
| Border kartu | `1 px` `#E5E5E5` |

### 4.1 Grid Dashboard (contoh acuan)

| Seksi | x | y | w | h |
|---|---|---|---|---|
| `DashTitle` | 32 | 32 | hug | 32 |
| `DateFilter` | 984 | 32 | 184 | 32 |
| KPI row | 32/320/608/896 | 104 | 272 | 132 |
| `FunnelPipeline` | 32 | 260 | 1136 | 104 |
| `PesananMendesak` | 32 | 388 | 664 | 200 |
| `AktivitasTerbaru` | 720 | 388 | 448 | 200 |
| `ChartJS` | 32 | 612 | 1136 | 208 |

KPI row: `4 × 272 + 3 × 16 = 1136` ✔

---

## 5. Aturan material

Konten **tidak pernah** memakai Acrylic. Tabel, form, kartu KPI, kartu order, dan blok teks padat wajib solid `#FFFFFF` (Light) / `#2A332C` (Dark).

Acrylic hanya untuk chrome (header, sidebar, nav) dan transient (dropdown, modal, sheet).

---

## 6. Kontrak reuse

Sebuah seksi baru cukup:

1. Duduk di kolom 1200 dengan padding 32.
2. Menumpuk tepat di bawah seksi sebelumnya (tanpa gap, tanpa overlap).
3. Menetapkan tinggi eksplisit.
4. Memakai grid 8pt internal.

Tidak perlu menyentuh `AppShell` atau region lain.

---

## 7. Rujukan

- `docs/design.md` §1.2, §1.7, §1.8, §2.A.2–§2.A.4, §4
- `docs/requirements/006-ui-ux-sitemap-wireframe.md` §5.3–§5.6
