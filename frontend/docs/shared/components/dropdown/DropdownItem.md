# DropdownItem (`dropdown/DropdownItem.tsx`)

## Daftar Isi
- [1. Overview](#1-overview) | [2. Rule & Design](#2-rule--design) | [3. API Reference](#3-api-reference) | [4. Implementation & Consumption](#4-implementation--consumption) | [5. Test Scenarios](#5-test-scenarios)

## 1. Overview
Item aksi di dalam `DropdownMenu` dengan dukungan ikon, tone `danger`, `disabled`, dan auto-close.

## 2. Rule & Design
- **MUST**: `role="menuitem"`, tinggi minimal `h-10` (`40px`) agar mudah disentuh.

## 3. API Reference
| Prop | Type | Default | Description |
| :--- | :--- | :--- | :--- |
| `tone` | `'default' \| 'danger'` | `'default'` | Warna teks |
| `icon` | `JSX.Element` | — | Ikon kiri |
| `disabled` | `boolean` | `false` | Nonaktifkan item |
| `onSelect` | `() => void` | — | Callback saat dipilih |

## 4. Implementation & Consumption
```tsx
import { Show, type JSX } from 'solid-js';
import { useDropdown } from './Dropdown';
import { cn } from '@/shared/utils/cn';

export function DropdownItem(props: { tone?: 'default' | 'danger'; icon?: JSX.Element; disabled?: boolean; onSelect?: () => void; class?: string; children: JSX.Element }) {
  const ctx = useDropdown();
  return (
    <button
      type="button"
      role="menuitem"
      disabled={props.disabled}
      onClick={() => { if (!props.disabled) { props.onSelect?.(); ctx.setOpen(false); } }}
      class={cn('w-full h-10 px-3 rounded-lg text-sm flex items-center gap-2 text-left transition-colors disabled:opacity-40', props.tone === 'danger' ? 'text-rose-600 hover:bg-rose-50' : 'text-[#131B14] hover:bg-matcha-50', props.class)}
    >
      <Show when={props.icon}><span class="shrink-0">{props.icon}</span></Show>
      <span class="truncate">{props.children}</span>
    </button>
  );
}
```

## 5. Test Scenarios
| Scenario ID | Tipe | Viewport | When | Expected Result (Then) |
| :--- | :--- | :--- | :--- | :--- |
| `TS-DRP-ITM-POS-01` | Positive | `1280x800` | Klik `DropdownItem` | `onSelect` terpanggil dan menu otomatis tertutup. |
| `TS-DRP-ITM-NEG-01` | Negative | `1280x800` | Klik item `disabled={true}` | `onSelect` tidak terpanggil dan menu tetap terbuka. |
