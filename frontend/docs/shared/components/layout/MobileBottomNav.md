# MobileBottomNav (`layout/MobileBottomNav.tsx`)

## Daftar Isi
- [1. Overview](#1-overview) | [2. Rule & Design](#2-rule--design) | [3. API Reference](#3-api-reference) | [4. Implementation & Consumption](#4-implementation--consumption) | [5. Test Scenarios](#5-test-scenarios)

## 1. Overview
Navigasi bawah mobile (`nav.md:hidden`, `min-h-[64px] pb-safe`) dengan tab adaptif berdasarkan role tertinggi user.

## 2. Rule & Design
- **MUST**: `<nav class="md:hidden fixed bottom-0 inset-x-0 z-30 min-h-[64px] pb-safe acrylic-chrome">`.

## 3. API Reference
| Prop | Type | Default | Description |
| :--- | :--- | :--- | :--- |
| `onOpenMenu` | `() => void` | — | Buka `MobileDrawer` |

## 4. Implementation & Consumption
```tsx
import { A } from '@solidjs/router';

export function MobileBottomNav(props: { onOpenMenu: () => void }) {
  return (
    <nav class="md:hidden fixed bottom-0 inset-x-0 z-30 min-h-[64px] pb-safe acrylic-chrome border-t border-matcha-100 flex items-center">
      <A href="/dashboard" class="min-w-[48px] h-[52px] flex-1 flex flex-col items-center justify-center text-xs">Dashboard</A>
      <A href="/orders" class="min-w-[48px] h-[52px] flex-1 flex flex-col items-center justify-center text-xs">Pesanan</A>
      <A href="/production" class="min-w-[48px] h-[52px] flex-1 flex flex-col items-center justify-center text-xs">Pabrik</A>
      <button type="button" onClick={props.onOpenMenu} class="min-w-[48px] h-[52px] flex-1 flex flex-col items-center justify-center text-xs">Menu</button>
    </nav>
  );
}
```

## 5. Test Scenarios
| Scenario ID | Tipe | Viewport | When | Expected Result (Then) |
| :--- | :--- | :--- | :--- | :--- |
| `TS-LAY-MBN-POS-01` | Positive | `360x800` | Render di mobile | `nav.md:hidden` visible, setiap tab `>= 48px` lebar & `52px` tinggi. |
| `TS-LAY-MBN-NEG-01` | Negative | `1280x800` | Render di desktop | `nav.md:hidden` tersembunyi. |
