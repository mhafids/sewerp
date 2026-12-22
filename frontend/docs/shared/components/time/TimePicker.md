# TimePicker (`time/TimePicker.tsx`)

## Daftar Isi
- [1. Overview](#1-overview) | [2. Rule & Design](#2-rule--design) | [3. API Reference](#3-api-reference) | [4. Implementation & Consumption](#4-implementation--consumption) | [5. Test Scenarios](#5-test-scenarios)

## 1. Overview
Pemilih waktu 24-jam (`HH:mm`) dengan `<input type="time">` + quick preset chips (`08:00`, `12:00`, `17:00`).

## 2. Rule & Design
- **MUST**: `h-12 md:h-10 text-base md:text-sm font-mono tabular-nums`.

## 3. API Reference
| Prop | Type | Default | Description |
| :--- | :--- | :--- | :--- |
| `label` | `string` | — | Label |
| `value` | `string` | `'08:00'` | Format `HH:mm` |
| `presets` | `string[]` | `['08:00', '12:00', '17:00']` | Chip cepat |
| `onChange` | `(time: string) => void` | — | Callback ubah waktu |

## 4. Implementation & Consumption
```tsx
import { mergeProps, For, Show } from 'solid-js';

export function TimePicker(rawProps: { label?: string; value: string; presets?: string[]; onChange: (t: string) => void }) {
  const props = mergeProps({ presets: ['08:00', '12:00', '17:00'] }, rawProps);
  return (
    <div class="space-y-1.5">
      <Show when={props.label}><label class="block text-sm font-medium text-[#435246]">{props.label}</label></Show>
      <input type="time" value={props.value} onInput={(e) => props.onChange(e.currentTarget.value)} class="w-full h-12 md:h-10 px-3.5 rounded-xl md:rounded-lg border border-matcha-200 bg-white/90 text-base md:text-sm font-mono tabular-nums" />
      <div class="flex flex-wrap gap-1.5">
        <For each={props.presets}>{(p) => (
          <button type="button" onClick={() => props.onChange(p)} class="h-9 px-3 rounded-lg bg-matcha-100 text-matcha-800 font-mono text-xs font-semibold">{p}</button>
        )}</For>
      </div>
    </div>
  );
}
```

## 5. Test Scenarios
| Scenario ID | Tipe | Viewport | When | Expected Result (Then) |
| :--- | :--- | :--- | :--- | :--- |
| `TS-TIM-PKR-POS-01` | Positive | `360x800` | Klik chip `12:00` | `onChange('12:00')` terpanggil, input `height >= 48px`. |
| `TS-TIM-PKR-NEG-01` | Negative | `360x800` | `value` kosong `""` | Input render aman tanpa error. |
