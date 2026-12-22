# Textarea (`input/Textarea.tsx`)

## Daftar Isi
- [1. Overview](#1-overview) | [2. Rule & Design](#2-rule--design) | [3. API Reference](#3-api-reference) | [4. Implementation & Consumption](#4-implementation--consumption) | [5. Test Scenarios](#5-test-scenarios)

## 1. Overview
Input teks multiline untuk catatan order, alasan kendala, atau deskripsi cacat QC dengan penghitung karakter opsional.

## 2. Rule & Design
- **MUST**: `text-base md:text-sm` (`16px` mobile) dan `min-h-[96px]`.

## 3. API Reference
| Prop | Type | Default | Description |
| :--- | :--- | :--- | :--- |
| `label` | `string` | — | Label |
| `error` | `string` | — | Pesan error |
| `maxLength` | `number` | — | Batas karakter + counter |

## 4. Implementation & Consumption
```tsx
import { splitProps, Show, type JSX } from 'solid-js';
import { cn } from '@/shared/utils/cn';

export function Textarea(props: JSX.TextareaHTMLAttributes<HTMLTextAreaElement> & { label?: string; error?: string }) {
  const [local, rest] = splitProps(props, ['label', 'error', 'class']);
  return (
    <div class={cn('space-y-1.5 min-w-0', local.class)}>
      <Show when={local.label}><label class="block text-sm font-medium text-[#435246]">{local.label}</label></Show>
      <textarea {...rest} class={cn('w-full min-h-[96px] p-3.5 rounded-xl border bg-white/90 text-base md:text-sm text-[#131B14] focus:outline-none focus:ring-2 focus:ring-matcha-500', local.error ? 'border-rose-500' : 'border-matcha-200')} />
      <Show when={local.error}><p class="text-xs font-medium text-rose-600">{local.error}</p></Show>
    </div>
  );
}
```

## 5. Test Scenarios
| Scenario ID | Tipe | Viewport | When | Expected Result (Then) |
| :--- | :--- | :--- | :--- | :--- |
| `TS-INP-TXA-POS-01` | Positive | `360x800` | Ketik catatan panjang | Textarea tidak menyebabkan horizontal scroll. |
| `TS-INP-TXA-NEG-01` | Negative | `360x800` | `error` aktif | Border rose-500 & pesan error tampil. |
