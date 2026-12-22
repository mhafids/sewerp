# TableHeader (`table/TableHeader.tsx`)

## Daftar Isi
- [1. Overview](#1-overview) | [2. Rule & Design](#2-rule--design) | [3. API Reference](#3-api-reference) | [4. Implementation & Consumption](#4-implementation--consumption) | [5. Test Scenarios](#5-test-scenarios)

## 1. Overview
Header tabel composable (`TableHeader`, `Th`) dengan sticky `z-10`, tinggi `44px` (`h-11`), dan indikator arah sort (`ArrowUpDown` / `ArrowUp` / `ArrowDown`).

## 2. Rule & Design
- **MUST**: Tinggi `h-11` (`44px`), `sticky top-0 z-10`.

## 3. API Reference
| Prop | Type | Default | Description |
| :--- | :--- | :--- | :--- |
| `sortable` | `boolean` | `false` | Aktifkan klik sort |
| `sortDir` | `'asc' \| 'desc' \| null` | `null` | Arah sort aktif |
| `onSort` | `() => void` | — | Callback sort |

## 4. Implementation & Consumption
```tsx
import { Show, type JSX } from 'solid-js';
import { ArrowUp, ArrowDown, ArrowUpDown } from 'lucide-solid';
import { cn } from '@/shared/utils/cn';

export function Th(props: { sortable?: boolean; sortDir?: 'asc' | 'desc' | null; onSort?: () => void; class?: string; children: JSX.Element }) {
  return (
    <th onClick={() => props.sortable && props.onSort?.()} class={cn('h-11 px-4 text-xs font-semibold text-[#435246] whitespace-nowrap', props.sortable && 'cursor-pointer select-none', props.class)}>
      <span class="inline-flex items-center gap-1">
        {props.children}
        <Show when={props.sortable}>
          {props.sortDir === 'asc' ? <ArrowUp class="w-3.5 h-3.5" /> : props.sortDir === 'desc' ? <ArrowDown class="w-3.5 h-3.5" /> : <ArrowUpDown class="w-3.5 h-3.5 opacity-40" />}
        </Show>
      </span>
    </th>
  );
}
```

## 5. Test Scenarios
| Scenario ID | Tipe | Viewport | When | Expected Result (Then) |
| :--- | :--- | :--- | :--- | :--- |
| `TS-TBL-HDR-POS-01` | Positive | `1280x800` | Klik `Th` dengan `sortable={true}` | `onSort` terpanggil dan ikon arah sort berubah. |
| `TS-TBL-HDR-NEG-01` | Negative | `1280x800` | Klik `Th` dengan `sortable={false}` | `onSort` tidak terpanggil. |
