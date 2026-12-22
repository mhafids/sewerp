# CurrencyText (`typography/CurrencyText.tsx`)

## Daftar Isi
- [1. Overview](#1-overview) | [2. Rule & Design](#2-rule--design) | [3. API Reference](#3-api-reference) | [4. Implementation & Consumption](#4-implementation--consumption) | [5. Test Scenarios](#5-test-scenarios)

## 1. Overview
Menampilkan nominal Rupiah (`BIGINT` integer tanpa desimal) dengan `formatRupiah()` dan `font-mono tabular-nums`.

## 2. Rule & Design
- **MUST**: Format IDR tanpa desimal (`Rp 2.550.000`), gunakan `font-mono tabular-nums` agar kolom angka sejajar.

## 3. API Reference
| Prop | Type | Default | Description |
| :--- | :--- | :--- | :--- |
| `amount` | `number` | — | Nominal integer IDR |
| `showSign` | `boolean` | `false` | Tampilkan `+` / `-` |
| `tone` | `'default' \| 'positive' \| 'danger'` | `'default'` | Warna semantik |

## 4. Implementation & Consumption
```tsx
import { mergeProps } from 'solid-js';
import { cn } from '@/shared/utils/cn';

export function formatRupiah(amount: number): string {
  return `Rp ${Math.trunc(amount).toLocaleString('id-ID')}`;
}

export function CurrencyText(rawProps: { amount: number; showSign?: boolean; tone?: 'default' | 'positive' | 'danger'; class?: string }) {
  const props = mergeProps({ showSign: false, tone: 'default' as const }, rawProps);
  const formatted = () => {
    const abs = formatRupiah(Math.abs(props.amount));
    if (!props.showSign) return props.amount < 0 ? `-${abs}` : abs;
    return props.amount > 0 ? `+${abs}` : props.amount < 0 ? `-${abs}` : abs;
  };
  return <span class={cn('font-mono tabular-nums whitespace-nowrap', props.tone === 'positive' && 'text-emerald-600', props.tone === 'danger' && 'text-rose-600', props.class)}>{formatted()}</span>;
}
```

## 5. Test Scenarios
| Scenario ID | Tipe | Viewport | When | Expected Result (Then) |
| :--- | :--- | :--- | :--- | :--- |
| `TS-TYP-CUR-POS-01` | Positive | `1280x800` | Render `<CurrencyText amount={2550000} />` | Tampil `Rp 2.550.000` dengan `font-mono tabular-nums`. |
| `TS-TYP-CUR-NEG-01` | Negative | `360x800` | Input `amount={NaN}` | Ditangani aman tanpa crash UI (`Rp NaN` dicegah via `Number.isFinite` guard jika diperlukan). |
