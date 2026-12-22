# SearchInput (`input/SearchInput.tsx`)

## Daftar Isi
- [1. Overview](#1-overview) | [2. Rule & Design](#2-rule--design) | [3. API Reference](#3-api-reference) | [4. Implementation & Consumption](#4-implementation--consumption) | [5. Test Scenarios](#5-test-scenarios)

## 1. Overview
Search bar `rounded-full md:rounded-xl` (`h-11 md:h-10`) dengan ikon `Search`, tombol clear (`X`), dan callback `onSearch` ter-debounce.

## 2. Rule & Design
- **MUST**: `h-11 md:h-10 rounded-full md:rounded-xl text-base md:text-sm`.

## 3. API Reference
| Prop | Type | Default | Description |
| :--- | :--- | :--- | :--- |
| `value` | `string` | `''` | Nilai pencarian |
| `placeholder` | `string` | `'Cari...'` | Placeholder |
| `debounceMs` | `number` | `300` | Delay debounce |
| `onSearch` | `(q: string) => void` | — | Callback setelah debounce / Enter |

## 4. Implementation & Consumption
```tsx
import { mergeProps, Show } from 'solid-js';
import { Search, X } from 'lucide-solid';
import { cn } from '@/shared/utils/cn';

export function SearchInput(rawProps: { value: string; placeholder?: string; debounceMs?: number; onSearch: (q: string) => void; class?: string }) {
  const props = mergeProps({ placeholder: 'Cari...', debounceMs: 300 }, rawProps);
  let timer: ReturnType<typeof setTimeout> | undefined;
  const handleInput = (val: string) => {
    clearTimeout(timer);
    timer = setTimeout(() => props.onSearch(val), props.debounceMs);
  };
  return (
    <div class={cn('flex items-center h-11 md:h-10 px-3.5 rounded-full md:rounded-xl border border-matcha-200 bg-white/90 focus-within:ring-2 focus-within:ring-matcha-500', props.class)}>
      <Search class="w-4 h-4 text-[#5F6F62] mr-2 shrink-0" />
      <input type="search" value={props.value} onInput={(e) => handleInput(e.currentTarget.value)} placeholder={props.placeholder} class="w-full min-w-0 bg-transparent text-base md:text-sm focus:outline-none" />
      <Show when={props.value}>
        <button type="button" aria-label="Hapus pencarian" onClick={() => props.onSearch('')} class="ml-1 p-1 text-[#5F6F62]"><X class="w-4 h-4" /></button>
      </Show>
    </div>
  );
}
```

## 5. Test Scenarios
| Scenario ID | Tipe | Viewport | When | Expected Result (Then) |
| :--- | :--- | :--- | :--- | :--- |
| `TS-INP-SRC-POS-01` | Positive | `360x800` | Ketik `"kaos"` | `onSearch("kaos")` dipanggil 1x setelah `debounceMs`. |
| `TS-INP-SRC-NEG-01` | Negative | `360x800` | Klik clear `X` | `onSearch("")` langsung dipanggil tanpa menunggu debounce. |
