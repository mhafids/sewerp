# LAYOUT-02 · Sidebar

> **Document ID**: `layout-02-sidebar.md`
> **Version**: 1.0 · **Date**: 2026-12-03 · **Status**: Approved
> **Region**: Navigasi vertikal (Desktop)
> **Sumber acuan**: `docs/design.md` §1.1, §1.6, §1.8, §1.10, §2.A.1
> **Pasangan tes**: [`layout-02-sidebar-test.md`](./layout-02-sidebar-test.md)

---

## 1. Tujuan

`Sidebar` adalah rail navigasi tetap di kiri. Ia adalah **chrome**, sehingga memakai Acrylic, bukan permukaan solid. Ia tidak pernah bergulir bersama konten.

---

## 2. Anatomi item

```
 x=12                                  x=228
┌──────────────────────────────────────┐
│ ▌  [icon 20]  Dashboard              │  36
└──────────────────────────────────────┘
 0   12  24   44  52
          └box┘ └─ gutter 8 ─┘label
```

---

## 3. Ukuran & posisi

| Properti | Nilai | Token |
|---|---|---|
| Lebar | `240` | — |
| Origin | `x=0, y=48` | — |
| Tinggi | `1924` (sampai dasar kanvas) | — |
| Padding | `12` | — |
| Material | Acrylic tint **@ 0.70** | `--acrylic-tint` |
| Border kanan | `1 px` @ 0.078 di x=239 | — |

---

## 4. Item menu

| Properti | Nilai |
|---|---|
| Kotak item | `216 × 36` |
| Radius | `4` |
| Jarak antar item | `4` |
| Posisi item 1 | `x=12, y=12` |
| **IconBox** | `20 × 20` di `x=24, y=8` |
| Label | `x=52` |
| **Gutter ikon→label** | `8` |

### 4.1 Kolom ikon — aturan kritis

Semua ikon dalam kolom ini **wajib** memakai `IconBox 20`. Karena box persegi dan posisinya identik untuk semua item, tepi kiri setiap glyph selalu `x=24` dan pusatnya selalu `x=34`.

Ini yang membuat kolom ikon tampak lurus. Tanpa box, glyph di-crop ke batas tinta dan tepi kirinya menyebar (terukur `1,75 px` pada kanvas saat ini).

Lihat [`layout-06-icon-optical-box.md`](./layout-06-icon-optical-box.md) untuk spesifikasi lengkap.

---

## 5. Daftar menu

| # | Label | Ikon (Regular) | Ikon (Filled, aktif) |
|---|---|---|---|
| 1 | Dashboard | `Home24Regular` | `Home24Filled` |
| 2 | Pelanggan (CRM) | `People24Regular` | `People24Filled` |
| 3 | Pesanan (Orders) | `ShoppingBag24Regular` | `ShoppingBag24Filled` |
| 4 | Produksi (SPK) | `Board24Regular` | `Board24Filled` |
| 5 | Inspeksi (QC) | `ShieldCheckmark24Regular` | `ShieldCheckmark24Filled` |
| 6 | Pembayaran | `Payment24Regular` | `Payment24Filled` |
| 7 | Pengiriman | `VehicleTruck24Regular` | `VehicleTruck24Filled` |
| — | *divider* | — | — |
| 8 | Pengguna & Peran | `PersonSettings20Regular` | `PersonSettings20Filled` |

Divider: `1 px` `#E5E5E5`, lebar `216`, `margin vertikal 8`.

---

## 6. State

### 6.1 Aktif

| Properti | Nilai |
|---|---|
| Background | accent tint @ 0.12 |
| Teks | `#356B4B`, w600 |
| Ikon | varian **Filled**, `#356B4B` |
| Indikator kiri | `3 × 16`, radius `999`, `#3F7D58`, di `x=0, y=10` |

Indikator vertikal di kiri — bukan garis bawah, bukan shadow berwarna (§1.10).

### 6.2 Default / Hover / Pressed / Focus

| State | Nilai |
|---|---|
| Default | transparan, teks `#5C5C5C` |
| Hover | `rgba(0,0,0,0.037)` |
| Pressed | `rgba(0,0,0,0.07)` |
| Focus-visible | ring accent 2 px, offset 2 |

---

## 7. Aturan label

Label memakai `14/20` w600. Karena Plus Jakarta Sans lebih lebar dari Segoe, label yang tidak muat di lebar `160` **wajib dipendekkan**, bukan dikecilkan fontnya.

Contoh sah: `"Pengiriman (Logistik)"` → `"Pengiriman"`.

---

## 8. Kontrak reuse

Yang boleh berubah antar layar: item mana yang aktif.

Yang tidak boleh berubah: lebar 240, item 216×36, radius 4, gap 4, **IconBox 20 di x=24**, label di x=52, indikator 3×16, tint 0.70.

---

## 9. Rujukan

- `docs/design.md` §1.1, §1.6, §1.8, §1.10, §2.A.1, §1.5
- `docs/requirements/006-ui-ux-sitemap-wireframe.md` §5.1
