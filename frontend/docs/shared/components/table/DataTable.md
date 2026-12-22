# DataTable (`table/DataTable.tsx`)

## Daftar Isi
- [1. Overview](#1-overview) | [2. Rule & Design](#2-rule--design) | [3. API Reference](#3-api-reference) | [4. Implementation & Consumption](#4-implementation--consumption) | [5. Test Scenarios](#5-test-scenarios)

## 1. Overview
Komponen tabel utama yang otomatis beralih dari `AdaptiveCard` list di mobile (`< 768px`) menjadi `<table>` di desktop (`>= 768px`), dengan sorting, selection, dan custom cell renderer.

## 2. Rule & Design
- **MUST**: `<table class="hidden md:table w-full text-left border-collapse">`.
- **MUST**: `<div class="md:hidden space-y-3">` merender `props.renderMobileCard(row)`.

## 3. API Reference
| Prop / Callback | Type | Default | Description |
| :--- | :--- | :--- | :--- |
| `data` | `T[]` | — | Array data |
| `columns` | `ColumnDef<T>[]` | — | Definisi kolom (`key`, `header`, `cell`, `sortable`, `align`) |
| `renderMobileCard` | `(row: T, idx: number) => JSX.Element` | — | Renderer kartu mobile (`md:hidden`) |
| `loading` | `boolean` | `false` | Tampilkan `TableSkeleton` (desktop table + mobile card skeletons) |
| `loadingMore` | `boolean` | `false` | Tampilkan skeleton rows/cards tambahan di bagian bawah |
| `searchable` | `boolean` | `false` | Tampilkan `SearchInput` di toolbar |
| `columnToggle` | `boolean` | `false` | Tampilkan dropdown toggle visibilitas kolom |
| `selectable` | `boolean` | `false` | Aktifkan checkbox multi-select baris |
| `expandable` | `boolean` | `false` | Aktifkan ekspansi detail baris |
| `density` | `'compact' \| 'comfortable' \| 'spacious'` | `'comfortable'` | Kepadatan tinggi baris |
| `pagination` | `boolean \| DataTablePaginationConfig` | — | Paginasi terintegrasi (selector `10, 20, 50, 100` di kiri, auto-slice atau async fetch dengan `TableSkeleton`) |
| `infiniteScroll` | `DataTableInfiniteScrollConfig` | — | Integrasi infinite scroll + bottom skeleton |
| `empty` | `JSX.Element` | `<EmptyState />` | Slot state kosong |
| `sortBy` / `sortDir` | `string` / `'asc' \| 'desc'` | — | State sorting |
| `onSort` | `(key: string) => void` | — | Callback klik header sortable |
| `onRowClick` | `(row: T) => void` | — | Callback klik baris |

## 4. Implementation & Consumption
```tsx
import { For, Show, type JSX } from 'solid-js';
import { ShimmerSkeleton } from '@/shared/components/feedback/ShimmerSkeleton';
import { cn } from '@/shared/utils/cn';

export interface ColumnDef<T> {
  key: string;
  header: string;
  sortable?: boolean;
  align?: 'left' | 'right' | 'center';
  cell: (row: T) => JSX.Element;
}

export function DataTable<T>(props: {
  data: T[];
  columns: ColumnDef<T>[];
  renderMobileCard: (row: T, idx: number) => JSX.Element;
  loading?: boolean;
  empty?: JSX.Element;
  onSort?: (key: string) => void;
  onRowClick?: (row: T) => void;
  class?: string;
}) {
  return (
    <div class={cn('min-w-0', props.class)}>
      <Show when={!props.loading} fallback={<ShimmerSkeleton variant="table-row" count={5} />}>
        <Show when={props.data.length > 0} fallback={props.empty}>
          <div class="md:hidden space-y-3">
            <For each={props.data}>{(row, i) => props.renderMobileCard(row, i())}</For>
          </div>
          <div class="hidden md:block acrylic-card rounded-2xl overflow-x-auto">
            <table class="hidden md:table w-full text-left border-collapse">
              <thead class="sticky top-0 z-10 bg-matcha-50/90 border-b border-matcha-200 h-11">
                <tr>
                  <For each={props.columns}>{(col) => (
                    <th onClick={() => col.sortable && props.onSort?.(col.key)} class={cn('px-4 text-xs font-semibold text-[#435246]', col.sortable && 'cursor-pointer select-none', col.align === 'right' && 'text-right')}>
                      {col.header}
                    </th>
                  )}</For>
                </tr>
              </thead>
              <tbody class="divide-y divide-matcha-100">
                <For each={props.data}>{(row) => (
                  <tr onClick={() => props.onRowClick?.(row)} class={cn('h-[52px] hover:bg-matcha-50/50', props.onRowClick && 'cursor-pointer')}>
                    <For each={props.columns}>{(col) => <td class={cn('px-4 text-sm text-[#131B14] tabular-nums', col.align === 'right' && 'text-right')}>{col.cell(row)}</td>}</For>
                  </tr>
                )}</For>
              </tbody>
            </table>
          </div>
        </Show>
      </Show>
    </div>
  );
}
```

## 5. Test Scenarios
| Scenario ID | Tipe | Viewport | When | Expected Result (Then) |
| :--- | :--- | :--- | :--- | :--- |
| `TS-TBL-DAT-POS-01` | Positive | `360x800` | Buka `/orders` | `table` memiliki class `hidden` (tidak terlihat); kartu `md:hidden` tampil; `scrollWidth <= clientWidth`. |
| `TS-TBL-DAT-POS-02` | Positive | `1280x800` | Buka `/orders` | `table` terlihat (`md:table`), kartu mobile tersembunyi. |
| `TS-TBL-DAT-NEG-01` | Negative | `360x800` | `data` kosong `[]` | `EmptyState` tampil, tidak ada header tabel yatim di mobile. |
