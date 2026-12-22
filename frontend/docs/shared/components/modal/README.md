# AdaptiveSheetModal (`modal/`)

## Daftar Isi
- [Modal](./Modal.md) — `AdaptiveSheetModal` root + `ModalRef` (`open()`, `close()`)
- [ModalHeader](./ModalHeader.md) — Drag pill (`.w-12.h-1.5.bg-slate-300`) + title + close (`aria-label="Tutup"`)
- [ModalBody](./ModalBody.md) — Scrollable content area
- [ModalFooter](./ModalFooter.md) — Sticky action bar (`48px` mobile CTA, `gap >= 8px`)

## Global Modal Rules (Playwright `e2e-m05` Contract)
1. **MUST**: `< 640px` wrapper `items-end`, `div[role="dialog"]` memiliki `rounded-t-3xl` + `max-h-[90dvh]`.
2. **MUST**: `>= 640px` (`sm:`) wrapper `sm:items-center`, `div[role="dialog"]` memiliki `sm:rounded-2xl max-h-[85vh]`.
3. **MUST**: Drag pill `<div class="w-12 h-1.5 bg-slate-300 rounded-full mx-auto my-2 sm:hidden" />` dan tombol tutup `button[aria-label="Tutup"]`.
4. **MUST**: `z-50`, `.acrylic-overlay`.
