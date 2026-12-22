# Calendar & DatePicker (`calendar/`)

## Daftar Isi
- [Calendar](./Calendar.md) — Grid kalender `single` / `range` / `multiple`, `minDate` (`H+3`), `renderDay` slot
- [CalendarHeader](./CalendarHeader.md) — Navigasi bulan/tahun + shortcut `Hari Ini`
- [DatePicker](./DatePicker.md) — Input trigger (`h-12 md:h-10`, `16px`) + adaptive overlay + presets (`+3/+7/+14 Hari`)
- [DateRangePicker](./DateRangePicker.md) — Pemilih rentang tanggal + presets (`Hari Ini`, `7 Hari`, `Bulan Ini`)

## Global Calendar Rules
1. **MUST** gunakan locale `id-ID` dengan awal minggu **Senin** (`Sen`, `Sel`, `Rab`, `Kam`, `Jum`, `Sab`, `Min`).
2. **MUST** gunakan `tabular-nums` pada angka tanggal agar kolom grid 7-kolom sejajar.
3. **MUST** adaptif: popover `z-40` di desktop (`>= 640px`), `AdaptiveSheetModal` bottom sheet di mobile (`< 640px`).
