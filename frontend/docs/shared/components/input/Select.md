# Select (`input/Select.tsx`)

## Daftar Isi
- [1. Overview](#1-overview) | [2. Rule & Design](#2-rule--design) | [3. API Reference](#3-api-reference) | [4. Implementation & Consumption](#4-implementation--consumption) | [5. Test Scenarios](#5-test-scenarios)

## 1. Overview
Native `<select>` yang ramah mobile (`h-12 md:h-10`, `text-base md:text-sm`) dengan label, placeholder, dan error RFC 7807.

## 2. Rule & Design
- **MUST**: `text-base` (`16px`) di mobile agar iOS tidak auto-zoom.

## 3. API Reference
| Prop | Type | Default | Description |
| :--- | :--- | :--- | :--- |
| `label` | `string` | — | Label field |
| `options` | `Array<{ value: string; label: string; disabled?: boolean }>` | — | Daftar opsi |
| `placeholder` | `string` | — | Opsi kosong awal |
| `error` | `string` | — | Pesan error |

## 4. Implementation & Consumption
```tsx
import { splitProps, For, Show, type JSX } from 'solid-js';
import { cn } from '@/shared/utils/cn';

export interface SelectOption { value: string; label: string; disabled?: boolean }
export interface SelectProps extends JSX.SelectHTMLAttributes<HTMLSelectElement> {
  label?: string;
  options: SelectOption[];
  placeholder?: string;
  error?: string;
}

export function Select(props: SelectProps) {
  const [local, rest] = splitProps(props, ['label', 'options', 'placeholder', 'error', 'class']);
  return (
    <div class={cn('space-y-1.5 min-w-0', local.class)}>
      <Show when={local.label}><label class="block text-sm font-medium text-[#435246]">{local.label}</label></Show>
      <select {...rest} aria-invalid={local.error ? 'true' : undefined} class={cn('w-full h-12 md:h-10 px-4 md:px-3.5 rounded-xl md:rounded-lg border bg-white/90 text-base md:text-sm text-[#131B14] focus:outline-none focus:ring-2 focus:ring-matcha-500', local.error ? 'border-rose-500' : 'border-matcha-200')}>
        <Show when={local.placeholder}><option value="">{local.placeholder}</option></Show>
        <For each={local.options}>{(opt) => <option value={opt.value} disabled={opt.disabled}>{opt.label}</option>}</For>
      </select>
      <Show when={local.error}><p class="text-xs font-medium text-rose-600">{local.error}</p></Show>
    </div>
  );
}
```

## 5. Test Scenarios
| Scenario ID | Tipe | Viewport | When | Expected Result (Then) |
| :--- | :--- | :--- | :--- | :--- |
| `TS-INP-SEL-POS-01` | Positive | `360x800` | Pilih opsi kedua | `onChange` terpanggil dengan value terpilih, `height >= 48px`. |
| `TS-INP-SEL-NEG-01` | Negative | `360x800` | `options` kosong `[]` | Render tanpa crash, hanya placeholder tampil. |
