# Tab (`tablist/Tab.tsx`)

## Daftar Isi
- [1. Overview](#1-overview) | [2. Rule & Design](#2-rule--design) | [3. API Reference](#3-api-reference) | [4. Implementation & Consumption](#4-implementation--consumption) | [5. Test Scenarios](#5-test-scenarios)

## 1. Overview
Tombol tab individual dengan ikon, badge counter, dan state `aria-selected`.

## 2. Rule & Design
- **MUST**: `role="tab"`, `aria-selected={isActive()}`, tinggi minimal `h-10` (`40px`) dan `whitespace-nowrap`.

## 3. API Reference
| Prop | Type | Default | Description |
| :--- | :--- | :--- | :--- |
| `value` | `string` | — | ID tab |
| `count` | `number` | — | Badge angka opsional |
| `disabled` | `boolean` | `false` | Nonaktifkan tab |

## 4. Implementation & Consumption
```tsx
import { Show, type JSX } from 'solid-js';
import { useTabs } from './TabList';
import { cn } from '@/shared/utils/cn';

export function Tab(props: { value: string; count?: number; disabled?: boolean; class?: string; children: JSX.Element }) {
  const ctx = useTabs();
  const isActive = () => ctx.active() === props.value;
  return (
    <button
      type="button"
      role="tab"
      aria-selected={isActive()}
      disabled={props.disabled}
      onClick={() => !props.disabled && ctx.setActive(props.value)}
      class={cn('h-10 px-3.5 rounded-full text-xs font-semibold whitespace-nowrap inline-flex items-center gap-1.5 transition-colors', isActive() ? 'bg-matcha-600 text-white' : 'bg-white/80 text-[#435246] border border-matcha-200 hover:bg-matcha-50', props.class)}
    >
      <span>{props.children}</span>
      <Show when={props.count !== undefined}><span class="px-1.5 py-0.5 rounded-full text-[10px] bg-black/10 tabular-nums">{props.count}</span></Show>
    </button>
  );
}
```

## 5. Test Scenarios
| Scenario ID | Tipe | Viewport | When | Expected Result (Then) |
| :--- | :--- | :--- | :--- | :--- |
| `TS-TAB-ITM-POS-01` | Positive | `360x800` | Klik tab `"Menunggu DP"` | `aria-selected="true"` pindah ke tab tersebut, `onChange` terpanggil. |
| `TS-TAB-ITM-NEG-01` | Negative | `360x800` | Klik tab dengan `disabled={true}` | `aria-selected` tidak berubah, `onChange` tidak terpanggil. |
