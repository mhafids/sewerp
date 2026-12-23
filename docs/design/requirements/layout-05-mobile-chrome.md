# LAYOUT-05 · Mobile Chrome

> **Document ID**: `layout-05-mobile-chrome.md`
> **Version**: 1.0 · **Date**: 2026-12-03 · **Status**: Approved
> **Region**: Chrome Mobile (header + bottom nav + area scroll)
> **Sumber acuan**: `docs/design.md` §1.1, §1.6, §2.B.1, §2.B.4, §4, §6
> **Pasangan tes**: [`layout-05-mobile-chrome-test.md`](./layout-05-mobile-chrome-test.md)

---

## 1. Tujuan

Mobile Chrome adalah kontrak gabungan: header lengket di atas, navigasi lengket di bawah, konten menggulir di antaranya. Ketiganya bekerja sebagai satu unit.

---

## 2. Band vertikal

```
y=0    ┌──────────────────────────┐
       │ MobileHeader      56     │  Acrylic + hairline
  56   ├──────────────────────────┤
       │                          │
       │ Konten (scroll)          │  solid canvas
       │ FloorTaskboard + QCCheck │
1236   ├──────────────────────────┤
       │ MobileBottomNav   64     │  Acrylic + hairline
1300   └──────────────────────────┘
```

| Band | Tinggi | Material |
|---|---|---|
| `MobileHeader` | `56` | Acrylic + hairline |
| Area konten | `1180` | solid canvas |
| `MobileBottomNav` | `64` | Acrylic + hairline |

`56 + 1180 + 64 = 1300`

---

## 3. MobileHeader

| Properti | Nilai |
|---|---|
| Ukuran | `390 × 56` |
| Padding kiri/kanan | `16` |
| Material | Acrylic **@ 0.70** + blur 60 |
| Border bawah | `1 px` @ 0.078 |

### 3.1 Isi, kiri ke kanan

| Elemen | Kotak | Posisi | Ikon |
|---|---|---|---|
| `MH_Hamburger` | `40×40` r4 | `x=16` | `Navigation24Regular` 20 |
| `MH_Brand` | hug | `x=56` | teks `"SewERP"` 20/28 w600 |
| `MH_RoleBadge` | `56×24` r4 | `x=138` | teks `"PROD"` 12 w600 |
| `MH_Cam` | `40×40` r4 | `x=294` | `Camera24Regular` 20 `#3F7D58` |
| `MH_Avatar` | `36×36` r999 | `x=338` | teks `"J"` |

Badge peran: bg `#FFF4CE`, teks `#6B4A00`, border `#F2C94C`.

Avatar: bg `#E8F5EC`, teks `#356B4B` w600.

---

## 4. Area konten Mobile

| Properti | Nilai |
|---|---|
| Padding kiri/kanan | `16` |
| Lebar isi | `358` |
| Fill | `#F3F3F3` |
| Material | **solid** — bukan Acrylic |

Isi area konten dijelaskan di `docs/design.md` §2.B.2 (`FloorTaskboard`) dan §2.B.3 (`QCCheck`).

---

## 5. Aturan ikon Mobile

Ikon Mobile **wajib** Fluent UI System Icons. Emoji (`☰`, `📷`) dan path Lucide dilarang (§1.6, §5.3, §6).

Semua ikon memakai `IconBox` sesuai [`layout-06-icon-optical-box.md`](./layout-06-icon-optical-box.md).

---

## 6. Ergonomi

| Aturan | Nilai |
|---|---|
| Target sentuh | ≥ `48×48` |
| Jarak antar aksi | ≥ `8` |
| Kontras teks kritis | ≥ `7:1` (AAA) |

---

## 7. Larangan material

- **Acrylic pada area konten** — dilarang.
- **Glow berwarna dekoratif** — dilarang (§6).
- **Emoji atau ikon Lucide** — dilarang.
- **Elemen header saling menumpuk** — dilarang.

---

## 8. Kontrak reuse

Yang boleh berubah: label badge peran, inisial avatar, ikon tema.

Yang tidak boleh berubah: tinggi header 56, padding 16, urutan elemen, ukuran kotak aksi 40/36, tint 0.70, area konten solid.

---

## 9. Rujukan

- `docs/design.md` §1.1, §1.6, §2.B.1, §2.B.4, §4, §6
- `docs/requirements/013-mobile-ui-ux-specification-and-testing.md`
