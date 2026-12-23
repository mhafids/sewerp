# ToastItem (`toast/ToastItem.tsx`)

## Daftar Isi
- [1. Overview](#1-overview) | [2. Rule & Design](#2-rule--design) | [3. API Reference](#3-api-reference) | [4. Implementation & Consumption](#4-implementation--consumption) | [5. Test Scenarios](#5-test-scenarios)

## 1. Overview
Kartu notifikasi `.acrylic-overlay` individual dengan indikator warna semantik dan tombol tutup.

## 2. Rule & Design
- **MUST**: `pointer-events-auto acrylic-overlay rounded-xl p-3.5 shadow-acrylic-lg`.

## 3. API Reference
| Prop | Type | Default | Description |
| :--- | :--- | :--- | :--- |
| `toast` | `ToastData` | — | Data toast |
| `onDismiss` | `() => void` | — | Callback tutup |

## 4. Implementation & Consumption
```tsx
import { X } from 'lucide-solid';
import { cn } from '@/shared/utils/cn';
import type { ToastData } from './ToastContainer';

const ACCENT = { success: 'border-l-4 border-l-emerald-500', error: 'border-l-4 border-l-rose-500', warning: 'border-l-4 border-l-amber-500', info: 'border-l-4 border-l-sky-500' };

export function ToastItem(props: { toast: ToastData; onDismiss: () => void }) {
  return (
    <div role="status" class={cn('pointer-events-auto acrylic-overlay rounded-xl p-3.5 shadow-acrylic-lg flex items-start justify-between gap-2', ACCENT[props.toast.tone])}>
      <p class="text-sm font-medium text-[#131B14] min-w-0">{props.toast.message}</p>
      <button type="button" aria-label="Tutup notifikasi" onClick={props.onDismiss} class="text-[#5F6F62] shrink-0"><X class="w-4 h-4" /></button>
    </div>
  );
}
```

## 5. Test Scenarios
| Scenario ID | Tipe | Viewport | When | Expected Result (Then) |
| :--- | :--- | :--- | :--- | :--- |
| `TS-TST-ITM-POS-01` | Positive | `360x800` | Klik tombol tutup notifikasi | `onDismiss` terpanggil dan item hilang. |
| `TS-TST-ITM-NEG-01` | Negative | `360x800` | Pesan error 150 karakter | Teks wrap rapi di dalam `sm:w-96` tanpa memotong tombol tutup. |
