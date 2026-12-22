# NotificationDrawer (`layout/NotificationDrawer.tsx`)

## Daftar Isi
- [1. Overview](#1-overview) | [2. Rule & Design](#2-rule--design) | [3. API Reference](#3-api-reference) | [4. Implementation & Consumption](#4-implementation--consumption) | [5. Test Scenarios](#5-test-scenarios)

## 1. Overview
Panel notifikasi (`z-40`, `.acrylic-overlay`) dengan daftar alert operasional, tombol `"Tandai semua dibaca"`, serta auto-close saat klik di luar card atau menekan tombol `Escape`.

## 2. Rule & Design
- **MUST**: `z-40`, `.acrylic-overlay`.

## 3. API Reference
| Prop | Type | Default | Description |
| :--- | :--- | :--- | :--- |
| `isOpen` | `boolean` | — | Status buka |
| `onClose` | `() => void` | — | Callback tutup |
| `onMarkAllRead` | `() => void` | — | Callback tandai dibaca |
| `ignoreOutsideRef` | `() => HTMLElement \| undefined` | — | Elemen pemicu (mis. tombol lonceng) yang dikecualikan dari outside-click |

## 4. Implementation & Consumption
```tsx
import { Show } from 'solid-js';

export function NotificationDrawer(props: { isOpen: boolean; onClose: () => void; onMarkAllRead?: () => void }) {
  return (
    <Show when={props.isOpen}>
      <div class="fixed right-4 top-16 z-40 w-80 max-w-[90vw] acrylic-overlay rounded-2xl p-4 shadow-acrylic-lg">
        <div class="flex items-center justify-between mb-3">
          <h3 class="text-sm font-bold">Notifikasi</h3>
          <button type="button" onClick={props.onMarkAllRead} class="text-xs text-matcha-700 font-semibold">Tandai semua dibaca</button>
        </div>
        <p class="text-xs text-[#5F6F62]">Belum ada notifikasi baru.</p>
      </div>
    </Show>
  );
}
```

## 5. Test Scenarios
| Scenario ID | Tipe | Viewport | When | Expected Result (Then) |
| :--- | :--- | :--- | :--- | :--- |
| `TS-LAY-NTF-POS-01` | Positive | `1280x800` | Klik lonceng notifikasi | Drawer `z-40` terbuka di kanan atas tanpa tombol close `X`. |
| `TS-LAY-NTF-POS-02` | Positive | `1280x800` | Klik di luar card atau tekan `Escape` saat drawer terbuka | Drawer otomatis tertutup (`onClose` terpanggil). |
| `TS-LAY-NTF-NEG-01` | Negative | `360x800` | Drawer terbuka di layar sempit | `max-w-[90vw]` mencegah overflow keluar layar. |
