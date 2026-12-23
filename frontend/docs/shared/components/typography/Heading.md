# Heading (`typography/Heading.tsx`)

## Daftar Isi
- [1. Overview](#1-overview) | [2. Rule & Design](#2-rule--design) | [3. API Reference](#3-api-reference) | [4. Implementation & Consumption](#4-implementation--consumption) | [5. Test Scenarios](#5-test-scenarios)

## 1. Overview
Menampilkan judul halaman/section (`h1`–`h6`) dengan skala responsif mobile-first dan `min-w-0` anti-overflow.

## 2. Rule & Design
- **MUST**: Setiap halaman punya tepat satu `<h1>` sesuai kontrak `design.md` §9 & §10 (mis. `"Manajemen Pesanan"`, `"Lantai Pabrik SewERP"`).
- Level: `h1` (`text-xl md:text-2xl font-bold`), `h2` (`text-lg md:text-xl font-semibold`), `h3` (`text-base font-semibold`), `h4` (`text-sm font-semibold`).

## 3. API Reference
| Prop | Type | Default | Description |
| :--- | :--- | :--- | :--- |
| `level` | `1 \| 2 \| 3 \| 4 \| 5 \| 6` | `1` | Tag HTML heading |
| `as` | `'h1' \| 'h2' \| 'h3' \| 'h4' \| 'h5' \| 'h6' \| 'p'` | Sesuai `level` | Override tag semantik |
| `tone` | `'primary' \| 'matcha' \| 'sakura'` | `'primary'` | Warna teks |
| `truncate` | `boolean` | `false` | Potong teks 1 baris |
| `class` | `string` | — | Custom class (`cn()`) |

## 4. Implementation & Consumption
```tsx
import { Dynamic } from 'solid-js/web';
import { mergeProps, splitProps, type JSX } from 'solid-js';
import { cn } from '@/shared/utils/cn';

const LEVEL_CLS = { 1: 'text-xl md:text-2xl font-bold', 2: 'text-lg md:text-xl font-semibold', 3: 'text-base font-semibold', 4: 'text-sm font-semibold', 5: 'text-xs font-semibold', 6: 'text-xs font-medium' };
const TONE_CLS = { primary: 'text-[#131B14]', matcha: 'text-matcha-900', sakura: 'text-sakura-700' };

export function Heading(rawProps: { level?: 1 | 2 | 3 | 4 | 5 | 6; as?: string; tone?: keyof typeof TONE_CLS; truncate?: boolean; class?: string; children: JSX.Element }) {
  const props = mergeProps({ level: 1 as const, tone: 'primary' as const }, rawProps);
  const [local, rest] = splitProps(props, ['level', 'as', 'tone', 'truncate', 'class', 'children']);
  return <Dynamic component={local.as ?? `h${local.level}`} {...rest} class={cn('tracking-tight min-w-0', LEVEL_CLS[local.level], TONE_CLS[local.tone], local.truncate && 'truncate', local.class)}>{local.children}</Dynamic>;
}
```
```tsx
<Heading level={1}>Manajemen Pesanan</Heading>
```

## 5. Test Scenarios
| Scenario ID | Tipe | Viewport | When | Expected Result (Then) |
| :--- | :--- | :--- | :--- | :--- |
| `TS-TYP-HDG-POS-01` | Positive | `360x800` | Render `<Heading level={1}>Manajemen Pesanan</Heading>` | Tag `<h1>` terender dengan `text-xl font-bold` dan `scrollWidth <= clientWidth`. |
| `TS-TYP-HDG-NEG-01` | Negative | `360x800` | Render judul 120 karakter tanpa spasi dengan `truncate` | Teks terpotong `...` tanpa mendorong lebar viewport. |
