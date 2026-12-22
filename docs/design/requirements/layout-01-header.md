# LAYOUT-01 · Header (Topbar)

> **Document ID**: `layout-01-header.md`
> **Version**: 1.0 · **Date**: 2026-12-03 · **Status**: Approved
> **Region**: Topbar global (Desktop)
> **Sumber acuan**: `docs/design.md` §1.1 (Acrylic), §1.3 (aksen), §1.6 (ikon), §2.A.1, §1.9 (elevasi)
> **Pasangan tes**: [`layout-01-header-test.md`](./layout-01-header-test.md)

---

## 1. Tujuan

`Topbar` adalah chrome navigasi paling atas. Isinya **hanya** identitas brand dan aksi global pengguna. Ia adalah satu-satunya tempat logo SewERP muncul di Desktop.

**Topbar tidak memiliki kotak pencarian.** Global search diakses lewat shortcut keyboard (`Ctrl+K`) bila fitur itu diaktifkan, bukan sebagai input permanen di header. Ini keputusan desain yang tegas di §2.A.1, bukan kelalaian.

---

## 2. Anatomi

```
0                                                                      1416  1440
┌────────────────────────────────────────────────────────────────────────┐
│ [S] SewERP                          [☀] [🔔3] [BS Budi Santoso (Admin) ▾] │  48
└────────────────────────────────────────────────────────────────────────┘
 24  68                                                              1216
└─ area brand (240) ─┘                                    └─ aksi ─┘
```

---

## 3. Ukuran & posisi

| Properti | Nilai | Token |
|---|---|---|
| Ukuran | `1440 × 48` | — |
| Origin | `x=0, y=0` | — |
| Padding kiri/kanan | `24` | — |
| Batas tepi kanan aksi | `x=1416` | — |
| Material | Acrylic tint `#FCFDFC` **@ 0.70** | `--acrylic-tint` |
| Backdrop blur | `60` | — |
| Inner stroke | `1 px` `#FFFFFF` @ 0.72 | `--acrylic-inner-border` |
| Outer hairline | `1 px` `#000000` @ 0.078 | — |
| Shadow | `--shadow-2` | — |

---

## 4. Elemen

### 4.1 Brand (kiri)

| Elemen | Kotak | Posisi | Detail |
|---|---|---|---|
| `LogoIcon` | `32×32` r8 | `x=24, y=8` | fill `#3F7D58` |
| `LogoLetter` | — | center | `"S"`, 16, w700, `#FFFFFF` |
| `BrandText` | hug | `x=68, y=10` | `"SewERP"`, 20/28, w600, `#1A1A1A` |

Gutter logo→teks = `68 − (24+32) = 12`.

**Catatan bobot 700:** §1.5 mengizinkan w700 **hanya** untuk wordmark brand dan angka hero. Huruf `S` di kotak logo adalah wordmark, sehingga w700 sah.

### 4.2 Aksi (kanan)

Dari kanan ke kiri, semua kotak `32×32` r4, ikon Fluent 20 px tercenter:

| Elemen | x | Ikon | Warna |
|---|---|---|---|
| `UserProfile` | `1216` (w=200) | `ChevronDown24Regular` 16 | `#5C5C5C` |
| `NotificationBtn` | `1176` | `Alert24Regular` 20 | `#5C5C5C` |
| `ThemeToggle` | `1136` | `WeatherSunny24Regular` / `WeatherMoon24Regular` | `#5C5C5C` |

**Gap antar kontrol = 8 px** (1136+32=1168 → 1176; 1176+32=1208 → 1216).

#### `NotificationBtn`

- Badge `NotifBadge`: `16×16` r999, fill `#C42B1C`, posisi `x=16, y=0` (kanan atas).
- `NotifCount`: teks `"3"`, 12 w600, `#FFFFFF`, center.

#### `UserProfile`

- `Avatar`: `28×28` r999, fill `#E8F5EC`, `x=2, y=2`.
- `AvatarText`: `"BS"`, 12 w600, `#356B4B`.
- `UserName`: `"Budi Santoso (Admin)"`, 14/20 w600, `#1A1A1A`, `x=34`.
- Chevron di `x=184,66` (rata kanan).

---

## 5. State

| State | Light | Dark |
|---|---|---|
| Default | transparan | transparan |
| Hover | `rgba(0,0,0,0.037)` | `rgba(255,255,255,0.06)` |
| Pressed | `rgba(0,0,0,0.07)` | `rgba(255,255,255,0.10)` |
| Focus-visible | ring accent 2 px, offset 2 | sama |

Waktu: hover `150ms`, pressed `100ms`, easing `cubic-bezier(0.33,0,0.67,1)`.

---

## 6. Dropdown turunan

Keduanya Acrylic + `--shadow-16` + radius 8, `visible=false` secara default.

| Dropdown | Posisi | Ukuran |
|---|---|---|
| `NotificationDropdown` | `x=888, y=52` | `320 × 276` |
| `ProfileDropdown` | `x=1216, y=52` | `200 × 216` |

---

## 7. Kontrak reuse

Topbar dipakai ulang di setiap frame Desktop. Yang **boleh** berubah hanya:

1. Ikon tema (Sunny ↔ Moon) mengikuti mode.
2. `NotifCount` mengikuti data.
3. `UserName` / `AvatarText` mengikuti pengguna.
4. Isi dropdown.

Yang **tidak boleh** berubah: tinggi 48, tint 0.70, blur 60, posisi ketiga kontrol, ukuran kotak kontrol, ukuran ikon, dan **ketiadaan kotak pencarian**.

---

## 8. Rujukan

- `docs/design.md` §1.1, §1.3, §1.6, §1.9, §2.A.1
- `docs/requirements/006-ui-ux-sitemap-wireframe.md` §5.1
