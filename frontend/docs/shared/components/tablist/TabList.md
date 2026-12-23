# TabList (`tablist/TabList.tsx`)

## Daftar Isi
- [1. Overview](#1-overview) | [2. Rule & Design](#2-rule--design) | [3. API Reference](#3-api-reference) | [4. Implementation & Consumption](#4-implementation--consumption) | [5. Test Scenarios](#5-test-scenarios)

## 1. Overview
Root provider `Tabs` (controlled/uncontrolled) dan container `TabList` dengan varian `pill` (Matcha), `underline`, dan `segment`.

## 2. Rule & Design
- **MUST**: `role="tablist"`, `overflow-x-auto` agar tab panjang tidak memicu horizontal scroll halaman.

## 3. API Reference
| Prop | Type | Default | Description |
| :--- | :--- | :--- | :--- |
| `value` / `defaultValue` | `string` | — | Tab aktif (controlled/uncontrolled) |
| `variant` | `'pill' \| 'underline' \| 'segment'` | `'pill'` | Gaya visual |
| `onChange` | `(val: string) => void` | — | Callback ganti tab |

## 4. Implementation & Consumption
```tsx
import { createContext, createSignal, useContext, type JSX } from 'solid-js';
import { cn } from '@/shared/utils/cn';

const TabsCtx = createContext<{ active: () => string; setActive: (v: string) => void; variant: () => string }>();
export const useTabs = () => useContext(TabsCtx)!;

export function Tabs(props: { value?: string; defaultValue?: string; variant?: 'pill' | 'underline' | 'segment'; onChange?: (v: string) => void; children: JSX.Element }) {
  const [internal, setInternal] = createSignal(props.defaultValue ?? '');
  const active = () => props.value ?? internal();
  const setActive = (v: string) => { setInternal(v); props.onChange?.(v); };
  return <TabsCtx.Provider value={{ active, setActive, variant: () => props.variant ?? 'pill' }}>{props.children}</TabsCtx.Provider>;
}

export function TabList(props: { class?: string; children: JSX.Element }) {
  return <div role="tablist" class={cn('flex items-center gap-1.5 overflow-x-auto pb-1', props.class)}>{props.children}</div>;
}
```

## 5. Test Scenarios
| Scenario ID | Tipe | Viewport | When | Expected Result (Then) |
| :--- | :--- | :--- | :--- | :--- |
| `TS-TAB-LST-POS-01` | Positive | `360x800` | Render 6 tab filter di `/orders` | `TabList` scroll internal tanpa `documentElement.scrollWidth > clientWidth`. |
| `TS-TAB-LST-NEG-01` | Negative | `360x800` | `value` tidak cocok dengan tab manapun | Tidak crash; tidak ada tab dengan `aria-selected="true"`. |
