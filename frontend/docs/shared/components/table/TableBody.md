# TableBody (`table/TableBody.tsx`)

## Daftar Isi
- [1. Overview](#1-overview) | [2. Rule & Design](#2-rule--design) | [3. API Reference](#3-api-reference) | [4. Implementation & Consumption](#4-implementation--consumption) | [5. Test Scenarios](#5-test-scenarios)

## 1. Overview
Baris (`Tr` `h-[52px]`) dan sel (`Td` `tabular-nums`) untuk tabel composable.

## 2. Rule & Design
- **MUST**: Tinggi baris `h-[52px]`, gunakan `tabular-nums` pada angka/uang/tanggal.

## 3. API Reference
| Prop | Type | Default | Description |
| :--- | :--- | :--- | :--- |
| `selected` | `boolean` | `false` | Highlight baris terpilih (`bg-matcha-50`) |
| `onClick` | `() => void` | — | Callback klik baris |

## 4. Implementation & Consumption
```tsx
import { type JSX } from 'solid-js';
import { cn } from '@/shared/utils/cn';

export function Tr(props: { selected?: boolean; onClick?: () => void; class?: string; children: JSX.Element }) {
  return <tr onClick={props.onClick} class={cn('h-[52px] hover:bg-matcha-50/50 transition-colors', props.selected && 'bg-matcha-50', props.onClick && 'cursor-pointer', props.class)}>{props.children}</tr>;
}
export function Td(props: { numeric?: boolean; class?: string; children: JSX.Element }) {
  return <td class={cn('px-4 text-sm text-[#131B14]', props.numeric && 'font-mono tabular-nums text-right', props.class)}>{props.children}</td>;
}
```

## 5. Test Scenarios
| Scenario ID | Tipe | Viewport | When | Expected Result (Then) |
| :--- | :--- | :--- | :--- | :--- |
| `TS-TBL-BDY-POS-01` | Positive | `1280x800` | Render `Tr` dengan `selected={true}` | Background `bg-matcha-50` aktif, tinggi `52px`. |
| `TS-TBL-BDY-NEG-01` | Negative | `1280x800` | Sel berisi teks panjang | Tidak merusak tinggi baris secara ekstrem atau menyebabkan horizontal overflow halaman. |
