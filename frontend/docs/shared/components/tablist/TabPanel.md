# TabPanel (`tablist/TabPanel.tsx`)

## Daftar Isi
- [1. Overview](#1-overview) | [2. Rule & Design](#2-rule--design) | [3. API Reference](#3-api-reference) | [4. Implementation & Consumption](#4-implementation--consumption) | [5. Test Scenarios](#5-test-scenarios)

## 1. Overview
Kontainer konten tab dengan `role="tabpanel"` dan opsi `keepMounted`.

## 2. Rule & Design
- **MUST**: `role="tabpanel"`.

## 3. API Reference
| Prop | Type | Default | Description |
| :--- | :--- | :--- | :--- |
| `value` | `string` | — | ID tab yang cocok |
| `keepMounted` | `boolean` | `false` | Tetap mount di DOM saat tidak aktif |

## 4. Implementation & Consumption
```tsx
import { Show, type JSX } from 'solid-js';
import { useTabs } from './TabList';

export function TabPanel(props: { value: string; keepMounted?: boolean; class?: string; children: JSX.Element }) {
  const ctx = useTabs();
  const isActive = () => ctx.active() === props.value;
  return (
    <Show when={props.keepMounted || isActive()}>
      <div role="tabpanel" hidden={!isActive()} class={props.class}>{props.children}</div>
    </Show>
  );
}
```

## 5. Test Scenarios
| Scenario ID | Tipe | Viewport | When | Expected Result (Then) |
| :--- | :--- | :--- | :--- | :--- |
| `TS-TAB-PNL-POS-01` | Positive | `1280x800` | Pindah tab aktif | Panel lama ter-unmount (atau `hidden` jika `keepMounted`), panel baru tampil. |
| `TS-TAB-PNL-NEG-01` | Negative | `360x800` | Panel berisi tabel lebar | `min-w-0` menjaga tidak ada overflow. |
