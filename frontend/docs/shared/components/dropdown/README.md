# Dropdown & Action Menu (`dropdown/`)

## Daftar Isi
- [Dropdown](./Dropdown.md) — Root state provider + imperative `ref` (`open()`, `close()`, `toggle()`)
- [DropdownTrigger](./DropdownTrigger.md) — Custom trigger slot + `aria-expanded`
- [DropdownMenu](./DropdownMenu.md) — `.acrylic-overlay` (`z-40`) menu container
- [DropdownItem](./DropdownItem.md) — Item, Divider, danger tone

## Global Dropdown Rules
1. **MUST** tutup menu saat `Escape` ditekan atau klik di luar menu.
2. **MUST** gunakan `z-40` `.acrylic-overlay` di desktop.
