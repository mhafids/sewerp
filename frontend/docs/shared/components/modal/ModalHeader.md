# ModalHeader (`modal/ModalHeader.tsx`)

## Daftar Isi
- [1. Overview](#1-overview) | [2. Rule & Design](#2-rule--design) | [3. API Reference](#3-api-reference) | [4. Implementation & Consumption](#4-implementation--consumption) | [5. Test Scenarios](#5-test-scenarios)

## 1. Overview
Header modal dengan drag handle pill (`.w-12.h-1.5.bg-slate-300`) khusus mobile dan tombol tutup `aria-label="Tutup"`.

## 2. Rule & Design
- **MUST**: `<div class="w-12 h-1.5 bg-slate-300 rounded-full mx-auto my-2 sm:hidden" />` & `<button aria-label="Tutup">`.

## 3. API Reference
| Prop | Type | Default | Description |
| :--- | :--- | :--- | :--- |
| `title` | `string` | — | Judul modal |
| `onClose` | `() => void` | — | Callback tutup |

## 4. Implementation & Consumption
```tsx
import { X } from 'lucide-solid';

export function ModalHeader(props: { title: string; onClose: () => void }) {
  return (
    <div class="border-b border-matcha-100 px-4 sm:px-6 pb-3 pt-1 sm:pt-4">
      <div class="w-12 h-1.5 bg-slate-300 rounded-full mx-auto my-2 sm:hidden" />
      <div class="flex items-center justify-between gap-2">
        <h2 class="text-base sm:text-lg font-bold text-[#131B14] truncate">{props.title}</h2>
        <button type="button" aria-label="Tutup" onClick={props.onClose} class="p-2 rounded-lg text-[#435246] hover:bg-matcha-50">
          <X class="w-5 h-5" />
        </button>
      </div>
    </div>
  );
}
```

## 5. Test Scenarios
| Scenario ID | Tipe | Viewport | When | Expected Result (Then) |
| :--- | :--- | :--- | :--- | :--- |
| `TS-MDL-HDR-POS-01` | Positive | `360x800` | Cek drag pill & tombol tutup | `.w-12.h-1.5.bg-slate-300` visible; klik `button[aria-label="Tutup"]` menutup modal. |
| `TS-MDL-HDR-NEG-01` | Negative | `1280x800` | Cek drag pill di desktop | Drag pill tersembunyi (`sm:hidden`). |
