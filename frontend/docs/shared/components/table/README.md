# Adaptive Data Table (`table/`)

## Daftar Isi
- [DataTable](./DataTable.md) — Root `hidden md:table` + `md:hidden` `AdaptiveCard` fallback, sorting, 4-state
- [TableHeader](./TableHeader.md) — `Thead` & `Th` (`h-11`, sticky `z-10`, sortable)
- [TableBody](./TableBody.md) — `Tbody`, `Tr` (`h-[52px]`), `Td` (`tabular-nums`)
- [TablePagination](./TablePagination.md) — Mobile compact vs Desktop pagination

## Global Table Rules
1. **NEVER** render `<table>` di mobile (`< 768px`). Setiap `<table>` **MUST** memiliki class `hidden md:table`, berpasangan dengan `<div class="md:hidden">` berisi list `AdaptiveCard`.
2. **MUST** gunakan `tabular-nums` pada seluruh kolom angka, tanggal, dan uang.
3. **MUST** dukung 4-State (`loading` -> `ShimmerSkeleton`, `empty` -> `EmptyState`, `error` -> retry card).
