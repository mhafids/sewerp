# Text (`typography/Text.tsx`)

## Daftar Isi
- [1. Overview](#1-overview) | [2. Rule & Design](#2-rule--design) | [3. API Reference](#3-api-reference) | [4. Implementation & Consumption](#4-implementation--consumption) | [5. Test Scenarios](#5-test-scenarios)

## 1. Overview
Komponen teks serbaguna (`body`, `label`, `caption`, `muted`, `error`) dengan kontras WCAG AA+/AAA.

## 2. Rule & Design
- **NEVER** gunakan warna teks lebih terang dari `#5F6F62` (Ink Muted).

## 3. API Reference
| Prop | Type | Default | Description |
| :--- | :--- | :--- | :--- |
| `variant` | `'body' \| 'label' \| 'caption' \| 'muted' \| 'error'` | `'body'` | Gaya teks |
| `as` | `'p' \| 'span' \| 'div' \| 'label'` | `'p'` | Elemen HTML |
| `tabular` | `boolean` | `false` | Aktifkan `font-mono tabular-nums` |
| `truncate` | `boolean` | `false` | Potong teks 1 baris |

## 4. Implementation & Consumption
```tsx
import { Dynamic } from 'solid-js/web';
import { mergeProps, splitProps, type JSX } from 'solid-js';
import { cn } from '@/shared/utils/cn';

const VARIANTS = {
  body: 'text-sm text-[#131B14]',
  label: 'text-sm font-medium text-[#435246]',
  caption: 'text-xs text-[#435246]',
  muted: 'text-xs text-[#5F6F62]',
  error: 'text-xs font-medium text-rose-600',
};

export function Text(rawProps: { variant?: keyof typeof VARIANTS; as?: string; tabular?: boolean; truncate?: boolean; class?: string; children: JSX.Element }) {
  const props = mergeProps({ variant: 'body' as const, as: 'p' }, rawProps);
  const [local, rest] = splitProps(props, ['variant', 'as', 'tabular', 'truncate', 'class', 'children']);
  return <Dynamic component={local.as} {...rest} class={cn('min-w-0', VARIANTS[local.variant], local.tabular && 'font-mono tabular-nums', local.truncate && 'truncate', local.class)}>{local.children}</Dynamic>;
}
```

## 5. Test Scenarios
| Scenario ID | Tipe | Viewport | When | Expected Result (Then) |
| :--- | :--- | :--- | :--- | :--- |
| `TS-TYP-TXT-POS-01` | Positive | `360x800` | Render `<Text variant="muted">Diperbarui 5m lalu</Text>` | Warna `#5F6F62` kontras >= 5.1:1. |
| `TS-TYP-TXT-NEG-01` | Negative | `360x800` | Render teks panjang di flex container | `min-w-0` + `truncate` mencegah horizontal overflow. |
