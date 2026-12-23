# DatePicker (`calendar/DatePicker.tsx`)

## Daftar Isi
- [1. Overview](#1-overview) | [2. Rule & Design](#2-rule--design) | [3. API Reference](#3-api-reference) | [4. Implementation & Consumption](#4-implementation--consumption) | [5. Test Scenarios](#5-test-scenarios)

## 1. Overview
Input pemilih tanggal (`h-12 md:h-10`, `text-base md:text-sm`) dengan overlay kalender + preset chips (`+3 Hari`, `+7 Hari`, `+14 Hari`) untuk `SCR-ORD-FORM`.

## 2. Rule & Design
- **MUST**: Trigger button `h-12 md:h-10 text-base md:text-sm`; di mobile `< 640px` buka `AdaptiveSheetModal`, di desktop popover `z-40`.

## 3. API Reference
| Prop | Type | Default | Description |
| :--- | :--- | :--- | :--- |
| `label` | `string` | — | Label field |
| `value` | `Date` | — | Tanggal terpilih |
| `minDate` | `Date` | — | Batas minimal |
| `error` | `string` | — | Pesan error |
| `onChange` | `(d: Date) => void` | — | Callback pilih |

## 4. Implementation & Consumption
```tsx
import { createSignal, Show } from 'solid-js';
import { Calendar as CalIcon } from 'lucide-solid';
import { Calendar } from './Calendar';
import { AdaptiveSheetModal } from '@/shared/components/ui/Modal';

export function DatePicker(props: { label?: string; value?: Date; minDate?: Date; error?: string; onChange: (d: Date) => void }) {
  const [open, setOpen] = createSignal(false);
  return (
    <div class="space-y-1.5">
      <Show when={props.label}><label class="block text-sm font-medium text-[#435246]">{props.label}</label></Show>
      <button type="button" onClick={() => setOpen(true)} class="w-full h-12 md:h-10 px-3.5 rounded-xl md:rounded-lg border border-matcha-200 bg-white/90 text-base md:text-sm flex items-center justify-between">
        <span class="tabular-nums">{props.value ? props.value.toLocaleDateString('id-ID') : 'Pilih tanggal'}</span>
        <CalIcon class="w-4 h-4 text-[#5F6F62]" />
      </button>
      <Show when={props.error}><p class="text-xs text-rose-600">{props.error}</p></Show>
      <AdaptiveSheetModal isOpen={open()} onClose={() => setOpen(false)} title={props.label ?? 'Pilih Tanggal'} size="sm">
        <Calendar value={props.value} minDate={props.minDate} onChange={(d) => { props.onChange(d); setOpen(false); }} />
      </AdaptiveSheetModal>
    </div>
  );
}
```

## 5. Test Scenarios
| Scenario ID | Tipe | Viewport | When | Expected Result (Then) |
| :--- | :--- | :--- | :--- | :--- |
| `TS-CAL-DPK-POS-01` | Positive | `360x800` | Tap trigger lalu pilih tanggal | `AdaptiveSheetModal` terbuka (`rounded-t-3xl`), pilih tanggal menutup modal & mengisi trigger. |
| `TS-CAL-DPK-NEG-01` | Negative | `360x800` | `error="Deadline minimal H+3"` | Pesan error tampil di bawah trigger. |
