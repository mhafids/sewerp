# Checkbox (`input/Checkbox.tsx`)

## Daftar Isi
- [1. Overview](#1-overview) | [2. Rule & Design](#2-rule--design) | [3. API Reference](#3-api-reference) | [4. Implementation & Consumption](#4-implementation--consumption) | [5. Test Scenarios](#5-test-scenarios)

## 1. Overview
Checkbox aksesibel dengan wrapper sentuh `min-h-[44px]` untuk filter, persetujuan, dan pemilihan baris tabel.

## 2. Rule & Design
- **MUST**: Area klik label minimal `44px` tinggi di mobile.

## 3. API Reference
| Prop | Type | Default | Description |
| :--- | :--- | :--- | :--- |
| `label` | `string` | — | Teks label |
| `checked` | `boolean` | `false` | Status centang |
| `onChange` | `(checked: boolean) => void` | — | Callback perubahan |

## 4. Implementation & Consumption
```tsx
import { Show } from 'solid-js';
import { cn } from '@/shared/utils/cn';

export function Checkbox(props: { label?: string; checked: boolean; onChange: (checked: boolean) => void; disabled?: boolean; class?: string }) {
  return (
    <label class={cn('inline-flex items-center gap-2.5 min-h-[44px] cursor-pointer select-none', props.disabled && 'opacity-50 pointer-events-none', props.class)}>
      <input type="checkbox" checked={props.checked} disabled={props.disabled} onChange={(e) => props.onChange(e.currentTarget.checked)} class="w-5 h-5 rounded border-matcha-300 text-matcha-600 focus:ring-matcha-500" />
      <Show when={props.label}><span class="text-sm text-[#131B14]">{props.label}</span></Show>
    </label>
  );
}
```

## 5. Test Scenarios
| Scenario ID | Tipe | Viewport | When | Expected Result (Then) |
| :--- | :--- | :--- | :--- | :--- |
| `TS-INP-CHK-POS-01` | Positive | `360x800` | Tap label checkbox | `onChange(true)` terpanggil, tinggi area sentuh `>= 44px`. |
| `TS-INP-CHK-NEG-01` | Negative | `360x800` | `disabled={true}` | Tap diabaikan, `onChange` tidak terpanggil. |
