# DropdownTrigger (`dropdown/DropdownTrigger.tsx`)

## Daftar Isi
- [1. Overview](#1-overview) | [2. Rule & Design](#2-rule--design) | [3. API Reference](#3-api-reference) | [4. Implementation & Consumption](#4-implementation--consumption) | [5. Test Scenarios](#5-test-scenarios)

## 1. Overview
Pembungkus tombol pemicu dropdown dengan `aria-expanded` dan `aria-haspopup="menu"`.

## 2. Rule & Design
- **MUST**: `aria-expanded={ctx.isOpen()}` dan `aria-haspopup="menu"`.

## 3. API Reference
| Prop | Type | Default | Description |
| :--- | :--- | :--- | :--- |
| `children` | `JSX.Element` | — | Konten tombol |

## 4. Implementation & Consumption
```tsx
import { type JSX } from 'solid-js';
import { useDropdown } from './Dropdown';

export function DropdownTrigger(props: { class?: string; children: JSX.Element }) {
  const ctx = useDropdown();
  return (
    <button type="button" aria-haspopup="menu" aria-expanded={ctx.isOpen()} onClick={() => ctx.setOpen(!ctx.isOpen())} class={props.class}>
      {props.children}
    </button>
  );
}
```

## 5. Test Scenarios
| Scenario ID | Tipe | Viewport | When | Expected Result (Then) |
| :--- | :--- | :--- | :--- | :--- |
| `TS-DRP-TRG-POS-01` | Positive | `1280x800` | Klik trigger | `aria-expanded` berubah dari `"false"` ke `"true"`. |
| `TS-DRP-TRG-NEG-01` | Negative | `360x800` | Double-click cepat trigger | State toggle konsisten (buka lalu tutup). |
