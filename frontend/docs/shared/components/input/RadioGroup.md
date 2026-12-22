# RadioGroup (`input/RadioGroup.tsx`)

## Daftar Isi
- [1. Overview](#1-overview) | [2. Rule & Design](#2-rule--design) | [3. API Reference](#3-api-reference) | [4. Implementation & Consumption](#4-implementation--consumption) | [5. Test Scenarios](#5-test-scenarios)

## 1. Overview
Pemilih opsi tunggal dalam bentuk radio list atau segmented pill (`variant="pill"`).

## 2. Rule & Design
- **MUST**: Gunakan `role="radiogroup"` dan tinggi item `min-h-[44px]`.

## 3. API Reference
| Prop | Type | Default | Description |
| :--- | :--- | :--- | :--- |
| `name` | `string` | — | Nama grup |
| `value` | `string` | — | Nilai terpilih |
| `options` | `Array<{ value: string; label: string }>` | — | Daftar opsi |
| `variant` | `'list' \| 'pill'` | `'list'` | Gaya tampilan |
| `onChange` | `(val: string) => void` | — | Callback pilih |

## 4. Implementation & Consumption
```tsx
import { mergeProps, For } from 'solid-js';
import { cn } from '@/shared/utils/cn';

export function RadioGroup(rawProps: { name: string; value: string; options: Array<{ value: string; label: string }>; variant?: 'list' | 'pill'; onChange: (v: string) => void; class?: string }) {
  const props = mergeProps({ variant: 'list' as const }, rawProps);
  return (
    <div role="radiogroup" class={cn(props.variant === 'pill' ? 'flex flex-wrap gap-2' : 'space-y-1', props.class)}>
      <For each={props.options}>{(opt) => (
        <label class={cn('inline-flex items-center gap-2 min-h-[44px] px-3 rounded-xl cursor-pointer text-sm', props.variant === 'pill' && (props.value === opt.value ? 'bg-matcha-600 text-white font-semibold' : 'bg-white border border-matcha-200 text-[#435246]'))}>
          <input type="radio" name={props.name} value={opt.value} checked={props.value === opt.value} onChange={() => props.onChange(opt.value)} class={props.variant === 'pill' ? 'sr-only' : 'w-4 h-4 text-matcha-600'} />
          <span>{opt.label}</span>
        </label>
      )}</For>
    </div>
  );
}
```

## 5. Test Scenarios
| Scenario ID | Tipe | Viewport | When | Expected Result (Then) |
| :--- | :--- | :--- | :--- | :--- |
| `TS-INP-RAD-POS-01` | Positive | `360x800` | Tap opsi pill kedua | Opsi aktif berubah ke `bg-matcha-600 text-white`. |
| `TS-INP-RAD-NEG-01` | Negative | `360x800` | `value` tidak cocok dengan opsi manapun | Tidak crash; tidak ada opsi yang tersorot aktif. |
