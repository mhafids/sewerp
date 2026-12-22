# MonoCode (`typography/MonoCode.tsx`)

## Daftar Isi
- [1. Overview](#1-overview) | [2. Rule & Design](#2-rule--design) | [3. API Reference](#3-api-reference) | [4. Implementation & Consumption](#4-implementation--consumption) | [5. Test Scenarios](#5-test-scenarios)

## 1. Overview
Menampilkan 10-karakter Base-36 Order Number / SPK Number (`1ZTI8TUUYR`) dalam `font-mono uppercase tracking-wider` dengan tombol salin opsional.

## 2. Rule & Design
- **MUST**: Selalu uppercase `font-mono tabular-nums tracking-wider`.

## 3. API Reference
| Prop | Type | Default | Description |
| :--- | :--- | :--- | :--- |
| `code` | `string` | — | Kode 10-char Base-36 |
| `prefix` | `string` | `'#'` | Prefix opsional |
| `copyable` | `boolean` | `false` | Tampilkan tombol salin |
| `onCopy` | `(code: string) => void` | — | Callback setelah disalin |

## 4. Implementation & Consumption
```tsx
import { mergeProps, Show } from 'solid-js';
import { Copy } from 'lucide-solid';
import { cn } from '@/shared/utils/cn';

export function MonoCode(rawProps: { code: string; prefix?: string; copyable?: boolean; onCopy?: (code: string) => void; class?: string }) {
  const props = mergeProps({ prefix: '#', copyable: false }, rawProps);
  const copy = () => {
    navigator.clipboard?.writeText(props.code.toUpperCase());
    props.onCopy?.(props.code.toUpperCase());
  };
  return (
    <span class={cn('inline-flex items-center gap-1.5 font-mono tabular-nums uppercase tracking-wider font-semibold text-[#131B14]', props.class)}>
      <span>{props.prefix}{props.code}</span>
      <Show when={props.copyable}>
        <button type="button" onClick={copy} aria-label={`Salin ${props.code}`} class="p-1 rounded hover:bg-matcha-100 text-[#435246]">
          <Copy class="w-3.5 h-3.5" />
        </button>
      </Show>
    </span>
  );
}
```

## 5. Test Scenarios
| Scenario ID | Tipe | Viewport | When | Expected Result (Then) |
| :--- | :--- | :--- | :--- | :--- |
| `TS-TYP-COD-POS-01` | Positive | `360x800` | Render `<MonoCode code="1zti8tuuyr" copyable />` | Tampil `#1ZTI8TUUYR` uppercase; klik tombol salin memanggil `onCopy`. |
| `TS-TYP-COD-NEG-01` | Negative | `360x800` | `navigator.clipboard` tidak tersedia (HTTP non-HTTPS) | Menggunakan `?.` sehingga tidak throw `TypeError`. |
