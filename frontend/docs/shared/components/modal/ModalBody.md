# ModalBody (`modal/ModalBody.tsx`)

## Daftar Isi
- [1. Overview](#1-overview) | [2. Rule & Design](#2-rule--design) | [3. API Reference](#3-api-reference) | [4. Implementation & Consumption](#4-implementation--consumption) | [5. Test Scenarios](#5-test-scenarios)

## 1. Overview
Area konten utama modal yang mendukung scroll internal (`overflow-y-auto flex-1`).

## 2. Rule & Design
- **MUST**: `min-w-0 overflow-y-auto`.

## 3. API Reference
| Prop | Type | Default | Description |
| :--- | :--- | :--- | :--- |
| `class` | `string` | — | Custom padding/spacing |

## 4. Implementation & Consumption
```tsx
import { type JSX } from 'solid-js';
import { cn } from '@/shared/utils/cn';

export function ModalBody(props: { class?: string; children: JSX.Element }) {
  return <div class={cn('p-4 sm:p-6 overflow-y-auto flex-1 min-w-0', props.class)}>{props.children}</div>;
}
```

## 5. Test Scenarios
| Scenario ID | Tipe | Viewport | When | Expected Result (Then) |
| :--- | :--- | :--- | :--- | :--- |
| `TS-MDL-BDY-POS-01` | Positive | `360x800` | Konten melebihi tinggi layar | Body dapat di-scroll vertikal tanpa menggeser `ModalHeader`/`ModalFooter`. |
| `TS-MDL-BDY-NEG-01` | Negative | `360x800` | Input panjang di dalam body | Tidak memicu horizontal scroll. |
