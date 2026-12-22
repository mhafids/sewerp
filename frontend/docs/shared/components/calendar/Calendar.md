# Calendar (`calendar/Calendar.tsx`)

## Daftar Isi
- [1. Overview](#1-overview) | [2. Rule & Design](#2-rule--design) | [3. API Reference](#3-api-reference) | [4. Implementation & Consumption](#4-implementation--consumption) | [5. Test Scenarios](#5-test-scenarios)

## 1. Overview
Grid kalender interaktif dengan mode `single`, `range`, `multiple`, `minDate`/`maxDate`, `disabledDates`, dan custom `renderDay` slot.

## 2. Rule & Design
- **MUST**: Touch target sel tanggal minimal `min-h-[40px]` (`44px` di mobile).

## 3. API Reference
| Prop / Method | Type | Default | Description |
| :--- | :--- | :--- | :--- |
| `mode` | `'single' \| 'range' \| 'multiple'` | `'single'` | Mode seleksi |
| `value` | `Date \| { start?: Date; end?: Date } \| Date[]` | — | Tanggal terpilih |
| `minDate` / `maxDate` | `Date` | — | Batas tanggal (mis. `H+3`) |
| `renderDay` | `(date: Date, state: DayState) => JSX.Element` | — | Custom slot sel |
| `onChange` | `(val: any) => void` | — | Callback pilih tanggal |

## 4. Implementation & Consumption
```tsx
import { createSignal, For } from 'solid-js';
import { CalendarHeader } from './CalendarHeader';
import { cn } from '@/shared/utils/cn';

const DAYS = ['Sen', 'Sel', 'Rab', 'Kam', 'Jum', 'Sab', 'Min'];

export function Calendar(props: { value?: Date; minDate?: Date; onChange: (d: Date) => void; class?: string }) {
  const [viewDate, setViewDate] = createSignal(props.value ?? new Date());
  const daysInMonth = () => {
    const y = viewDate().getFullYear(), m = viewDate().getMonth();
    const count = new Date(y, m + 1, 0).getDate();
    return Array.from({ length: count }, (_, i) => new Date(y, m, i + 1));
  };
  const isDisabled = (d: Date) => (props.minDate ? d < new Date(props.minDate.toDateString()) : false);

  return (
    <div class={cn('p-3 select-none', props.class)}>
      <CalendarHeader viewDate={viewDate()} onChangeMonth={(offset) => setViewDate((d) => new Date(d.getFullYear(), d.getMonth() + offset, 1))} />
      <div class="grid grid-cols-7 gap-1 text-center text-[11px] font-semibold text-[#5F6F62] mb-1">
        <For each={DAYS}>{(d) => <span>{d}</span>}</For>
      </div>
      <div class="grid grid-cols-7 gap-1">
        <For each={daysInMonth()}>{(d) => (
          <button
            type="button"
            disabled={isDisabled(d)}
            onClick={() => props.onChange(d)}
            class={cn('h-10 rounded-xl text-sm font-mono tabular-nums disabled:opacity-30', props.value?.toDateString() === d.toDateString() ? 'bg-matcha-600 text-white font-bold' : 'hover:bg-matcha-50 text-[#131B14]')}
          >
            {d.getDate()}
          </button>
        )}</For>
      </div>
    </div>
  );
}
```

## 5. Test Scenarios
| Scenario ID | Tipe | Viewport | When | Expected Result (Then) |
| :--- | :--- | :--- | :--- | :--- |
| `TS-CAL-GRD-POS-01` | Positive | `360x800` | Pilih tanggal valid `>= H+3` | Sel aktif berubah ke `bg-matcha-600 text-white`, `onChange` terpanggil. |
| `TS-CAL-GRD-NEG-01` | Negative | `360x800` | Klik tanggal `< minDate` (`H+1`) | Tombol `disabled`, `onChange` tidak terpanggil. |
