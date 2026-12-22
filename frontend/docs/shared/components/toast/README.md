# Toast Notification System (`toast/`)

## Daftar Isi
- [ToastContainer](./ToastContainer.md) — Fixed viewport container (`z-60`)
- [ToastItem](./ToastItem.md) — `.acrylic-overlay` item + semantic accent + action

## Global Toast Rules
1. **MUST** berada di `z-60` (di atas `Modal` `z-50`).
2. **MUST** sediakan `toast.fromProblemDetails(err)` untuk memetakan error RFC 7807 ke pesan Bahasa Indonesia.
