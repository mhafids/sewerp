# FloatingActionBar (`layout/FloatingActionBar.tsx`)

## Daftar Isi
- [1. Overview](#1-overview) | [2. Rule & Design](#2-rule--design) | [3. API Reference](#3-api-reference) | [4. Implementation & Consumption](#4-implementation--consumption) | [5. Test Scenarios](#5-test-scenarios)

## 1. Overview
Bar aksi cepat sticky di atas `MobileBottomNav` (`.fixed.bottom-16`, `h-16`, `z-20`) untuk halaman detail mobile seperti `/orders/:id` (`"Kirim WA"`, `"+ Catat Bayar"`).

## 2. Rule & Design
- **MUST**: `md:hidden fixed bottom-16 inset-x-0 z-20 h-16 px-4 acrylic-chrome flex items-center gap-2`.

## 3. API Reference
| Prop | Type | Default | Description |
| :--- | :--- | :--- | :--- |
| `children` | `JSX.Element` | — | Tombol aksi |

## 4. Implementation & Consumption
```tsx
import { type JSX } from 'solid-js';
import { cn } from '@/shared/utils/cn';

export function FloatingActionBar(props: { class?: string; children: JSX.Element }) {
  return <div class={cn('md:hidden fixed bottom-16 inset-x-0 z-20 h-16 px-4 acrylic-chrome border-t border-matcha-100 flex items-center gap-2', props.class)}>{props.children}</div>;
}
```

## 5. Test Scenarios
| Scenario ID | Tipe | Viewport | When | Expected Result (Then) |
| :--- | :--- | :--- | :--- | :--- |
| `TS-LAY-FAB-POS-01` | Positive | `360x800` | Buka `/orders/:id` | `.fixed.bottom-16` visible, memuat `"Kirim WA"` dan `"+ Catat Bayar"`, tidak menimpa `MobileBottomNav`. |
| `TS-LAY-FAB-NEG-01` | Negative | `1280x800` | Buka di desktop | Tersembunyi (`md:hidden`). |
