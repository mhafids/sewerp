# MobileHeader (`layout/MobileHeader.tsx`)

## Daftar Isi
- [1. Overview](#1-overview) | [2. Rule & Design](#2-rule--design) | [3. API Reference](#3-api-reference) | [4. Implementation & Consumption](#4-implementation--consumption) | [5. Test Scenarios](#5-test-scenarios)

## 1. Overview
Header sticky mobile (`56px`, `h-14`) dengan tombol hamburger (`aria-label="Buka Menu Navigasi"`), brand `"SewERP"`, tombol kamera barcode, dan status `"Online"`/`"Offline"`.

## 2. Rule & Design
- **MUST**: `<header class="md:hidden sticky top-0 z-30 h-14 px-4 acrylic-chrome flex items-center justify-between">`.

## 3. API Reference
| Prop | Type | Default | Description |
| :--- | :--- | :--- | :--- |
| `onOpenMenu` | `() => void` | — | Buka `MobileDrawer` |
| `onOpenScanner` | `() => void` | — | Buka `BarcodeScannerModal` |

## 4. Implementation & Consumption
```tsx
import { Menu, QrCode } from 'lucide-solid';
import { StatusBadge } from '@/shared/components/ui/StatusBadge';

export function MobileHeader(props: { onOpenMenu: () => void; onOpenScanner?: () => void; isOnline?: boolean }) {
  return (
    <header class="md:hidden sticky top-0 z-30 h-14 px-4 acrylic-chrome border-b border-matcha-100 flex items-center justify-between gap-2">
      <div class="flex items-center gap-2">
        <button type="button" aria-label="Buka Menu Navigasi" onClick={props.onOpenMenu} class="p-2 rounded-xl hover:bg-matcha-50"><Menu class="w-5 h-5" /></button>
        <span class="font-bold text-matcha-900">SewERP</span>
      </div>
      <div class="flex items-center gap-2">
        <button type="button" aria-label="Scan Barcode" onClick={props.onOpenScanner} class="p-2 rounded-xl hover:bg-matcha-50"><QrCode class="w-5 h-5" /></button>
        <StatusBadge domain="network" status={props.isOnline !== false ? 'online' : 'offline'} />
      </div>
    </header>
  );
}
```

## 5. Test Scenarios
| Scenario ID | Tipe | Viewport | When | Expected Result (Then) |
| :--- | :--- | :--- | :--- | :--- |
| `TS-LAY-MHD-POS-01` | Positive | `360x800` | Render `MobileHeader` | `header.md:hidden` visible, memuat `"SewERP"` dan `button[aria-label="Buka Menu Navigasi"]`. |
| `TS-LAY-MHD-NEG-01` | Negative | `1280x800` | Buka di desktop | `header.md:hidden` tersembunyi (`display: none`). |
