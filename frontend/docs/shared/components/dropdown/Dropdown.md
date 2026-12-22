# Dropdown (`dropdown/Dropdown.tsx`)

## Daftar Isi
- [1. Overview](#1-overview) | [2. Rule & Design](#2-rule--design) | [3. API Reference](#3-api-reference) | [4. Implementation & Consumption](#4-implementation--consumption) | [5. Test Scenarios](#5-test-scenarios)

## 1. Overview
Root provider `Dropdown` yang mengelola state `isOpen`, `closeOnSelect`, outside-click, dan `ref` methods (`open()`, `close()`, `toggle()`).

## 2. Rule & Design
- **MUST**: `onCleanup` membersihkan listener `click` dan `keydown` (`Escape`).

## 3. API Reference
| Prop / Method | Type | Default | Description |
| :--- | :--- | :--- | :--- |
| `onOpenChange` | `(open: boolean) => void` | — | Callback perubahan buka/tutup |
| `ref.open() / close() / toggle()` | `() => void` | — | Imperative control |

## 4. Implementation & Consumption
```tsx
import { createContext, createSignal, onCleanup, onMount, useContext, type JSX } from 'solid-js';

export interface DropdownRef { open: () => void; close: () => void; toggle: () => void }
const DropdownCtx = createContext<{ isOpen: () => boolean; setOpen: (v: boolean) => void }>();
export const useDropdown = () => useContext(DropdownCtx)!;

export function Dropdown(props: { ref?: (r: DropdownRef) => void; onOpenChange?: (v: boolean) => void; children: JSX.Element }) {
  const [isOpen, setIsOpen] = createSignal(false);
  let rootRef!: HTMLDivElement;
  const setOpen = (v: boolean) => { setIsOpen(v); props.onOpenChange?.(v); };

  props.ref?.({ open: () => setOpen(true), close: () => setOpen(false), toggle: () => setOpen(!isOpen()) });

  onMount(() => {
    const onDocClick = (e: MouseEvent) => { if (isOpen() && !rootRef.contains(e.target as Node)) setOpen(false); };
    const onKey = (e: KeyboardEvent) => { if (e.key === 'Escape' && isOpen()) setOpen(false); };
    document.addEventListener('click', onDocClick);
    document.addEventListener('keydown', onKey);
    onCleanup(() => { document.removeEventListener('click', onDocClick); document.removeEventListener('keydown', onKey); });
  });

  return <DropdownCtx.Provider value={{ isOpen, setOpen }}><div ref={rootRef} class="relative inline-block">{props.children}</div></DropdownCtx.Provider>;
}
```

## 5. Test Scenarios
| Scenario ID | Tipe | Viewport | When | Expected Result (Then) |
| :--- | :--- | :--- | :--- | :--- |
| `TS-DRP-ROT-POS-01` | Positive | `1280x800` | Tekan `Escape` saat menu terbuka | Menu tertutup, `onOpenChange(false)` terpanggil. |
| `TS-DRP-ROT-NEG-01` | Negative | `360x800` | Klik di luar area dropdown | Menu tertutup otomatis tanpa memicu aksi item. |
