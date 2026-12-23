# ModalFooter (`modal/ModalFooter.tsx`)

## Daftar Isi
- [1. Overview](#1-overview) | [2. Rule & Design](#2-rule--design) | [3. API Reference](#3-api-reference) | [4. Implementation & Consumption](#4-implementation--consumption) | [5. Test Scenarios](#5-test-scenarios)

## 1. Overview
Footer aksi modal dengan jarak antar tombol `>= 8px` (`gap-2` / `gap-3`).

## 2. Rule & Design
- **MUST**: `gap-2` (`>= 8px`) antar tombol CTA agar tidak salah pencet di mobile.

## 3. API Reference
| Prop | Type | Default | Description |
| :--- | :--- | :--- | :--- |
| `class` | `string` | — | Custom class |

## 4. Implementation & Consumption
```tsx
import { type JSX } from 'solid-js';
import { cn } from '@/shared/utils/cn';

export function ModalFooter(props: { class?: string; children: JSX.Element }) {
  return <div class={cn('px-4 sm:px-6 py-3 border-t border-matcha-100 flex items-center justify-end gap-2', props.class)}>{props.children}</div>;
}
```

## 5. Test Scenarios
| Scenario ID | Tipe | Viewport | When | Expected Result (Then) |
| :--- | :--- | :--- | :--- | :--- |
| `TS-MDL-FTR-POS-01` | Positive | `360x800` | 2 tombol (`Batal` + `Simpan`) | Jarak antar tombol `>= 8px`. |
| `TS-MDL-FTR-NEG-01` | Negative | `360x800` | 3 tombol lebar | Gunakan `flex-wrap` jika perlu agar tidak overflow `360px`. |
