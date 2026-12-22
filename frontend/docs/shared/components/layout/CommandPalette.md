# CommandPalette (`layout/CommandPalette.tsx`)

## Daftar Isi
- [1. Overview](#1-overview) | [2. Rule & Design](#2-rule--design) | [3. API Reference](#3-api-reference) | [4. Implementation & Consumption](#4-implementation--consumption) | [5. Test Scenarios](#5-test-scenarios)

## 1. Overview
Pencarian cepat `Ctrl+K` (`z-50`, `.acrylic-overlay`) untuk lompat ke halaman atau aksi utama.

## 2. Rule & Design
- **MUST**: `z-50`, tutup dengan `Escape`.

## 3. API Reference
| Prop | Type | Default | Description |
| :--- | :--- | :--- | :--- |
| `isOpen` | `boolean` | — | Status buka |
| `onClose` | `() => void` | — | Callback tutup |

## 4. Implementation & Consumption
```tsx
import { Show } from 'solid-js';

export function CommandPalette(props: { isOpen: boolean; onClose: () => void }) {
  return (
    <Show when={props.isOpen}>
      <div class="fixed inset-0 z-50 bg-black/40 flex items-start justify-center pt-20 p-4" onClick={(e) => e.target === e.currentTarget && props.onClose()}>
        <div role="dialog" aria-modal="true" class="w-full max-w-lg acrylic-overlay rounded-2xl p-4 shadow-acrylic-lg">
          <input type="text" autofocus placeholder="Ketik perintah atau halaman..." class="w-full h-11 px-3 rounded-xl border border-matcha-200 bg-white text-base md:text-sm" />
        </div>
      </div>
    </Show>
  );
}
```

## 5. Test Scenarios
| Scenario ID | Tipe | Viewport | When | Expected Result (Then) |
| :--- | :--- | :--- | :--- | :--- |
| `TS-LAY-CMD-POS-01` | Positive | `1280x800` | Tekan `Ctrl+K` | Dialog `z-50` terbuka dan input otomatis terfokus. |
| `TS-LAY-CMD-NEG-01` | Negative | `360x800` | Tekan `Escape` / klik luar | Palette menutup bersih. |
