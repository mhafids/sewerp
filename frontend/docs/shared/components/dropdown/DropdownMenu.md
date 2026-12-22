# DropdownMenu (`dropdown/DropdownMenu.tsx`)

## Daftar Isi
- [1. Overview](#1-overview) | [2. Rule & Design](#2-rule--design) | [3. API Reference](#3-api-reference) | [4. Implementation & Consumption](#4-implementation--consumption) | [5. Test Scenarios](#5-test-scenarios)

## 1. Overview
Panel menu `.acrylic-overlay` (`z-40`) dengan opsi `align` (`start` | `end`).

## 2. Rule & Design
- **MUST**: `role="menu"`, `z-40`, `.acrylic-overlay rounded-xl shadow-acrylic-lg`.

## 3. API Reference
| Prop | Type | Default | Description |
| :--- | :--- | :--- | :--- |
| `align` | `'start' \| 'end'` | `'start'` | Posisi horizontal menu |

## 4. Implementation & Consumption
```tsx
import { mergeProps, Show, type JSX } from 'solid-js';
import { useDropdown } from './Dropdown';
import { cn } from '@/shared/utils/cn';

export function DropdownMenu(rawProps: { align?: 'start' | 'end'; class?: string; children: JSX.Element }) {
  const props = mergeProps({ align: 'start' as const }, rawProps);
  const ctx = useDropdown();
  return (
    <Show when={ctx.isOpen()}>
      <div role="menu" class={cn('absolute mt-1.5 min-w-[180px] z-40 acrylic-overlay rounded-xl p-1.5 shadow-acrylic-lg', props.align === 'end' ? 'right-0' : 'left-0', props.class)}>
        {props.children}
      </div>
    </Show>
  );
}
```

## 5. Test Scenarios
| Scenario ID | Tipe | Viewport | When | Expected Result (Then) |
| :--- | :--- | :--- | :--- | :--- |
| `TS-DRP-MNU-POS-01` | Positive | `1280x800` | Buka menu di sisi kanan dengan `align="end"` | Menu rata kanan (`right-0`), tidak terpotong tepi layar. |
| `TS-DRP-MNU-NEG-01` | Negative | `360x800` | Buka menu dengan banyak item | Menu tidak menyebabkan `scrollWidth > clientWidth`. |
