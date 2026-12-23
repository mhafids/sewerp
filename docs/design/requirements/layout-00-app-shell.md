# LAYOUT-00 · Application Shell

> **Document ID**: `layout-00-app-shell.md`
> **Version**: 1.0 · **Date**: 2026-12-03 · **Status**: Approved
> **Region**: Root canvas — membungkus seluruh region lain
> **Sumber acuan**: `docs/design.md` §0.1 (hierarki material), §1.7 (spacing), §2.A.1, §4 (struktur frame)
> **Pasangan tes**: [`layout-00-app-shell-test.md`](./layout-00-app-shell-test.md)

---

## 1. Tujuan

`AppShell` adalah satu-satunya region yang memegang grid root. Ia tidak menggambar konten apa pun; ia hanya:

1. Menetapkan ukuran kanvas dan warna dasar.
2. Membagi kanvas menjadi **kolom navigasi** dan **kolom konten**.
3. Menetapkan urutan tumpuk (z-order) antar lapisan material.
4. Menjadi induk langsung `Topbar`, `Sidebar`, dan seluruh region konten.

Tanpa region ini, `Topbar` dan `Sidebar` menjadi anak langsung frame `Desktop`. Itu pelanggaran §4 dan §2.A.1.

---

## 2. Kanvas

### 2.1 Desktop

| Properti | Nilai | Token |
|---|---|---|
| Lebar | `1440` | — |
| Tinggi | `1972` | Σ band (lihat §2.3) |
| Origin | `x=0, y=0` | — |
| Fill | `#F3F3F3` | `--color-bg-canvas` |
| Layout | vertikal, clip content | — |

### 2.2 Mobile

| Properti | Nilai | Token |
|---|---|---|
| Lebar | `390` | — |
| Tinggi | `1300` | Σ band (lihat §2.3) |
| Origin | `x=0, y=0` | — |
| Fill | `#F3F3F3` | `--color-bg-canvas` |
| Layout | vertikal, clip content | — |

### 2.3 Rekonsiliasi tinggi

```
Desktop  = Topbar 48 + Dashboard 844 + OrderList 460 + OrderDetail 620 = 1972
Mobile   = MobileHeader 56 + FloorTaskboard 620 + QCCheck 560 + MobileBottomNav 64 = 1300
```

**Aturan:** tinggi frame root **wajib** sama dengan jumlah tinggi band. Tidak boleh ada celah dan tidak boleh ada sisa.

---

## 3. Grid kolom

```
┌────────────┬──────────────────────────────────────────┐
│            │                                          │
│  Sidebar   │            Area Konten                   │
│   240      │              1200                        │
│            │                                          │
└────────────┴──────────────────────────────────────────┘
 0         240                                        1440
```

| Kolom | Lebar | Mulai x | Isi |
|---|---|---|---|
| Navigasi | `240` | `0` | `Sidebar` |
| Konten | `1200` | `240` | `Dashboard`, `OrderList`, `OrderDetail` |

Kolom navigasi **tidak** ikut bergulir bersama konten. `Sidebar` membentang dari `y=48` sampai dasar kanvas (`1924`).

---

## 4. Peta region

| Region | Dokumen | Desktop | Mobile |
|---|---|---|---|
| `Topbar` | `layout-01-header.md` | ✔ | — |
| `MobileHeader` | `layout-05-mobile-chrome.md` | — | ✔ |
| `Sidebar` | `layout-02-sidebar.md` | ✔ | — |
| Area konten | `layout-03-content-region.md` | ✔ | ✔ (scroll) |
| `MobileBottomNav` | `layout-04-nav-footer.md` | — | ✔ |

**Desktop tidak memiliki region footer.** `docs/design.md` §4 hanya mendefinisikan `MobileBottomNav`. Menambah footer desktop berarti mengamendemen §4, bukan membuat token baru (§6).

---

## 5. Urutan tumpuk (z-order)

Dari bawah ke atas:

| Band | Anggota | Material |
|---|---|---|
| 0 | Kanvas | solid |
| 1 | Konten | solid |
| 2 | Chrome | Acrylic + shadow-2 |
| 3 | Transient | Acrylic + shadow-16/28 + scrim |

**Aturan:** maksimal **3 lapisan Acrylic** terlihat bersamaan (§0.2). Transient wajib punya scrim bila menutupi konten.

---

## 6. Aturan penamaan layer

Nama frame root dan region **wajib** persis seperti §4:

```
Desktop · Mobile
AppShell · Topbar · Sidebar
Dashboard · OrderList · OrderDetail
MobileHeader · FloorTaskboard · QCCheck · MobileBottomNav
```

Varian tema memakai sufiks: `Desktop (Dark)`, `Mobile (Dark)`.

---

## 7. Kontrak reuse

Sebuah file layar baru boleh memakai `AppShell` apa adanya dengan syarat:

1. Lebar kanvas = 1440 (desktop) atau 390 (mobile).
2. Region konten mengisi kolom 1200 (desktop) atau lebar penuh dikurangi padding 16 (mobile).
3. Tidak menambah region baru di luar §4 tanpa amendemen `design.md`.
4. Tidak mengubah tinggi `Topbar`/`Sidebar`/`MobileHeader`/`MobileBottomNav`.

---

## 8. Rujukan

- `docs/design.md` §0.1 — hierarki material
- `docs/design.md` §1.7 — spacing
- `docs/design.md` §2.A.1 — AppShell
- `docs/design.md` §4 — struktur frame
- `docs/design.md` §6 — stop conditions
- `docs/requirements/006-ui-ux-sitemap-wireframe.md` §5.1
