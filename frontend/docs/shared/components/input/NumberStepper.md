# NumberStepper (`input/NumberStepper.tsx`)

## Daftar Isi
- [1. Overview](#1-overview) | [2. Rule & Design](#2-rule--design) | [3. API Reference](#3-api-reference) | [4. Implementation & Consumption](#4-implementation--consumption) | [5. Test Scenarios](#5-test-scenarios)

## 1. Overview
Stepper kuantiti lantai pabrik & `SizeMatrixGrid` dengan tombol `[-]`/`[+]` `48px` (`h-12 min-w-[48px]`) serta preset chips opsional (`+1`, `+5`, `+10`) yang otomatis di-clamp ke `[min, max]`.

## 2. Rule & Design
- **MUST**: Tinggi tombol `[-]`/`[+]` dan preset chip `>= 48px` (`h-12`) di mobile.
- **MUST**: Auto-clamp nilai agar tidak pernah melebihi `max` (sisa pekerjaan) atau kurang dari `min` (`0`).

## 3. API Reference
| Prop | Type | Default | Description |
| :--- | :--- | :--- | :--- |
| `value` | `number` | `0` | Nilai saat ini |
| `min` | `number` | `0` | Batas bawah |
| `max` | `number` | `Infinity` | Batas atas (auto-clamp) |
| `presets` | `number[]` | `[]` | Chip cepat mis. `[1, 5, 10]` |
| `onChange` | `(val: number) => void` | — | Callback perubahan nilai |

## 4. Implementation & Consumption
```tsx
import { mergeProps, For, Show } from 'solid-js';
import { cn } from '@/shared/utils/cn';

export function NumberStepper(rawProps: { value: number; min?: number; max?: number; presets?: number[]; onChange: (v: number) => void; class?: string }) {
  const props = mergeProps({ min: 0, max: Infinity, presets: [] as number[] }, rawProps);
  const update = (next: number) => props.onChange(Math.min(props.max, Math.max(props.min, next)));

  return (
    <div class={cn('space-y-2', props.class)}>
      <div class="flex items-center gap-2">
        <button type="button" onClick={() => update(props.value - 1)} disabled={props.value <= props.min} class="h-12 md:h-10 min-w-[48px] rounded-xl border border-matcha-200 bg-white font-bold text-lg disabled:opacity-40">-</button>
        <input type="number" value={props.value} onInput={(e) => update(Number(e.currentTarget.value) || 0)} class="h-12 md:h-10 w-20 text-center font-mono tabular-nums text-base md:text-sm rounded-xl border border-matcha-200" />
        <button type="button" onClick={() => update(props.value + 1)} disabled={props.value >= props.max} class="h-12 md:h-10 min-w-[48px] rounded-xl border border-matcha-200 bg-white font-bold text-lg disabled:opacity-40">+</button>
      </div>
      <Show when={props.presets.length > 0}>
        <div class="flex flex-wrap gap-2">
          <For each={props.presets}>{(step) => (
            <button type="button" onClick={() => update(props.value + step)} class="h-12 md:h-10 min-w-[64px] px-4 rounded-xl bg-matcha-100 text-matcha-800 font-mono font-bold">+{step}</button>
          )}</For>
        </div>
      </Show>
    </div>
  );
}
```

## 5. Test Scenarios
| Scenario ID | Tipe | Viewport | When | Expected Result (Then) |
| :--- | :--- | :--- | :--- | :--- |
| `TS-INP-STP-POS-01` | Positive | `360x800` | Klik chip `+5` | Nilai bertambah 5, tinggi tombol `>= 48px`. |
| `TS-INP-STP-NEG-01` | Negative | `360x800` | `max={5}`, `value={3}`, klik `+10` | Nilai ter-clamp ke `5` (tidak menjadi `13`). |
