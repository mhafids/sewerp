# Modal (`modal/Modal.tsx`)

## Daftar Isi
- [1. Overview](#1-overview) | [2. Rule & Design](#2-rule--design) | [3. API Reference](#3-api-reference) | [4. Implementation & Consumption](#4-implementation--consumption) | [5. Test Scenarios](#5-test-scenarios)

## 1. Overview
Root `AdaptiveSheetModal` yang otomatis berubah dari bottom sheet di mobile (`< 640px`) menjadi centered dialog di tablet/desktop (`>= 640px`).

## 2. Rule & Design
- **MUST**: `div[role="dialog"]`, `rounded-t-3xl sm:rounded-2xl`, `z-50`, `Escape` menutup modal.

## 3. API Reference
| Prop | Type | Default | Description |
| :--- | :--- | :--- | :--- |
| `isOpen` | `boolean` | — | Status buka |
| `onClose` | `() => void` | — | Callback tutup |
| `title` | `string` | — | Judul default header |
| `size` | `'sm' \| 'md' \| 'lg' \| 'xl'` | `'md'` | Lebar maksimal desktop |

## 4. Implementation & Consumption
```tsx
import { mergeProps, Show, type JSX } from 'solid-js';
import { ModalHeader } from './ModalHeader';
import { cn } from '@/shared/utils/cn';

const SIZES = { sm: 'sm:max-w-sm', md: 'sm:max-w-lg', lg: 'sm:max-w-2xl', xl: 'sm:max-w-4xl' };

export function AdaptiveSheetModal(rawProps: { isOpen: boolean; onClose: () => void; title?: string; size?: keyof typeof SIZES; class?: string; children: JSX.Element }) {
  const props = mergeProps({ size: 'md' as const }, rawProps);
  return (
    <Show when={props.isOpen}>
      <div class="fixed inset-0 z-50 flex items-end sm:items-center justify-center bg-black/40 p-0 sm:p-4" onClick={(e) => e.target === e.currentTarget && props.onClose()}>
        <div role="dialog" aria-modal="true" class={cn('w-full acrylic-overlay rounded-t-3xl sm:rounded-2xl max-h-[90dvh] sm:max-h-[85vh] flex flex-col overflow-hidden shadow-acrylic-lg', SIZES[props.size], props.class)}>
          <Show when={props.title}><ModalHeader title={props.title!} onClose={props.onClose} /></Show>
          <div class="p-4 sm:p-6 overflow-y-auto flex-1">{props.children}</div>
        </div>
      </div>
    </Show>
  );
}
```

## 5. Test Scenarios
| Scenario ID | Tipe | Viewport | When | Expected Result (Then) |
| :--- | :--- | :--- | :--- | :--- |
| `TS-MDL-ROT-POS-01` | Positive | `360x800` | Buka modal pelanggan | `div[role="dialog"]` punya class `rounded-t-3xl`, menempel di bawah layar. |
| `TS-MDL-ROT-POS-02` | Positive | `1280x800` | Buka modal yang sama | Dialog terpusat di tengah layar dengan `sm:rounded-2xl`. |
| `TS-MDL-ROT-NEG-01` | Negative | `360x800` | Konten modal sangat panjang | Body scroll internal (`overflow-y-auto`), tinggi dialog tidak melebihi `90dvh`. |
