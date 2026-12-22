# LAYOUT-04 · Navigation Footer (MobileBottomNav)

> **Document ID**: `layout-04-nav-footer.md`
> **Version**: 1.0 · **Date**: 2026-12-03 · **Status**: Approved
> **Region**: Navigasi bawah (Mobile saja)
> **Sumber acuan**: `docs/design.md` §1.1, §1.6, §1.10, §2.B.4, §4
> **Pasangan tes**: [`layout-04-nav-footer-test.md`](./layout-04-nav-footer-test.md)

---

## 1. Lingkup dan batasan

Region ini **hanya ada di Mobile**. `docs/design.md` §4 mendefinisikan footer tunggal, yaitu `MobileBottomNav` pada kanvas 390 px.

**Desktop tidak memiliki region footer.** Menambahkannya — misalnya status bar 48 px — bukan bagian dari spesifikasi saat ini dan memerlukan amendemen `docs/design.md` §4 lebih dulu. Membuatnya tanpa amendemen melanggar §6 ("jangan membuat nilai baru di luar token").

---

## 2. Kotak

| Properti | Nilai |
|---|---|
| Ukuran | `390 × 64` |
| Origin | `x=0, y=1236` |
| Posisi | menempel dasar frame (sticky) |
| Material | Acrylic tint **@ 0.70** + blur 60 |
| Border atas | `1 px` @ 0.078 |
| Safe area | inset bawah dihormati |

---

## 3. Tab

```
0        97.5      195      292.5     390
┌─────────┬─────────┬─────────┬─────────┐
│  Tugas  │ Antrean │   QC    │ Riwayat │  64
└─────────┴─────────┴─────────┴─────────┘
```

| Properti | Nilai |
|---|---|
| Jumlah tab | `4` |
| Lebar tab | `97,5` (= 390 / 4) |
| Tinggi tab | `64` |
| Isi | ikon `20` + label `12` w600 |
| Gap antar tab | `0` |

**Posisi x:** `0`, `97,5`, `195`, `292,5`.

---

## 4. Daftar tab

| # | Label | Ikon Regular | Ikon Filled (aktif) |
|---|---|---|---|
| 1 | Tugas | `ClipboardTaskListLtr24Regular` | `ClipboardTaskListLtr24Filled` |
| 2 | Antrean | `ClipboardTaskListLtr24Regular` | — |
| 3 | QC | `ShieldCheckmark24Regular` | — |
| 4 | Riwayat | `History24Regular` | — |

---

## 5. State

| State | Nilai |
|---|---|
| Aktif | teks `#356B4B` w600, ikon Filled |
| Inactive | teks `#5C5C5C`, ikon Regular |
| Indikator aktif | `3 × 16` r999 `#3F7D58` di **atas** tab, bukan di bawah |
| Focus-visible | ring accent 2 px |

---

## 6. Ergonomi

| Aturan | Nilai |
|---|---|
| Target sentuh | ≥ `48 × 48` |
| Jarak antar target | ≥ `8` |
| Zona jangkauan | area bawah layar (thumb zone) |

---

## 7. Kontrak reuse

Yang boleh berubah: tab mana yang aktif.

Yang tidak boleh berubah: tinggi 64, 4 tab, lebar 97,5, posisi x, ikon 20 + label 12, indikator di atas, tint 0.70.

---

## 8. Rujukan

- `docs/design.md` §1.1, §1.6, §1.10, §2.B.4, §4, §6
- `docs/requirements/013-mobile-ui-ux-specification-and-testing.md`
