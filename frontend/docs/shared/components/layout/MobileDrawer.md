# MobileDrawer (`layout/MobileDrawer.tsx`)

## Daftar Isi
- [1. Overview](#1-overview) | [2. Rule & Design](#2-rule--design) | [3. API Reference](#3-api-reference) | [4. Implementation & Consumption](#4-implementation--consumption) | [5. Test Scenarios](#5-test-scenarios)

## 1. Overview
Drawer navigasi mobile (`w-72 max-w-[85vw]`) dengan header `"SewERP Mobile"` dan link terfilter role (termasuk `"Pelanggan (CRM)"` `/customers` dan `"Keuangan & Tagihan"` `/payments`).

## 2. Rule & Design
- **MUST**: `div[role="dialog"]`, `z-50`, `.acrylic-overlay`.

## 3. API Reference
| Prop | Type | Default | Description |
| :--- | :--- | :--- | :--- |
| `isOpen` | `boolean` | — | Status buka |
| `onClose` | `() => void` | — | Callback tutup |
| `config` | `SidebarNavInput` | `DEFAULT_SIDEBAR_CONFIG` | Konfigurasi menu JSON (mendukung `mobileLabel`) |
| `brandTitle` | `string` | `'SewERP Mobile'` | Override judul header drawer |
| `userRoles` | `string[]` | — | Filter menu berdasarkan role (union semantics) |
| `showIcons` | `boolean` | `true` | Tampilkan ikon di samping label |
| `classNames` | `{ backdrop?: string; dialog?: string; brand?: string; sectionTitle?: string; item?: string; activeItem?: string }` | — | Override class per-slot |

## 4. Implementation & Consumption
```tsx
import { Show } from 'solid-js';
import { A } from '@solidjs/router';

export function MobileDrawer(props: { isOpen: boolean; onClose: () => void }) {
  return (
    <Show when={props.isOpen}>
      <div class="fixed inset-0 z-50 bg-black/40" onClick={(e) => e.target === e.currentTarget && props.onClose()}>
        <div role="dialog" aria-modal="true" class="fixed inset-y-0 left-0 w-72 max-w-[85vw] h-[100dvh] acrylic-overlay p-4 flex flex-col gap-2">
          <div class="font-bold text-lg text-matcha-900 pb-3 border-b border-matcha-100">SewERP Mobile</div>
          <A href="/customers" onClick={props.onClose} class="h-11 px-3 rounded-xl flex items-center text-sm font-medium hover:bg-matcha-50">Pelanggan (CRM)</A>
          <A href="/payments" onClick={props.onClose} class="h-11 px-3 rounded-xl flex items-center text-sm font-medium hover:bg-matcha-50">Keuangan & Tagihan</A>
        </div>
      </div>
    </Show>
  );
}
```

## 5. Test Scenarios
| Scenario ID | Tipe | Viewport | When | Expected Result (Then) |
| :--- | :--- | :--- | :--- | :--- |
| `TS-LAY-MDR-POS-01` | Positive | `360x800` | Klik hamburger lalu klik `"Pelanggan (CRM)"` | Drawer `div[role="dialog"]` tampil, navigasi ke `/customers`. |
| `TS-LAY-MDR-NEG-01` | Negative | `360x800` | Klik backdrop di luar drawer | Drawer menutup tanpa navigasi. |
