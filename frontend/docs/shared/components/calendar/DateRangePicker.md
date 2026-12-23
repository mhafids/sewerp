# DateRangePicker (`calendar/DateRangePicker.tsx`)

## Daftar Isi
- [1. Overview](#1-overview) | [2. Rule & Design](#2-rule--design) | [3. API Reference](#3-api-reference) | [4. Implementation & Consumption](#4-implementation--consumption) | [5. Test Scenarios](#5-test-scenarios)

## 1. Overview
Pemilih rentang tanggal (`start`, `end`) dengan preset cepat (`Hari Ini`, `7 Hari`, `Bulan Ini`) untuk `SCR-DASH-OWNER`, `SCR-RPT-LIST`, dan `SCR-AUDIT`.

## 2. Rule & Design
- **MUST**: `end >= start`; jika user memilih `end < start`, otomatis swap atau reset `start`.

## 3. API Reference
| Prop | Type | Default | Description |
| :--- | :--- | :--- | :--- |
| `value` | `{ start?: Date; end?: Date }` | `{}` | Rentang terpilih |
| `onChange` | `(range: { start: Date; end: Date }) => void` | — | Callback rentang |

## 4. Implementation & Consumption
```tsx
import { createSignal } from 'solid-js';
import { Calendar } from './Calendar';
import { AdaptiveSheetModal } from '@/shared/components/ui/Modal';

export function DateRangePicker(props: { value: { start?: Date; end?: Date }; onChange: (r: { start: Date; end: Date }) => void }) {
  const [open, setOpen] = createSignal(false);
  const applyPreset = (days: number) => {
    const end = new Date();
    const start = new Date();
    start.setDate(end.getDate() - days);
    props.onChange({ start, end });
    setOpen(false);
  };
  return (
    <>
      <button type="button" onClick={() => setOpen(true)} class="h-11 md:h-10 px-3.5 rounded-xl border border-matcha-200 bg-white/90 text-sm tabular-nums">
        {props.value.start ? `${props.value.start.toLocaleDateString('id-ID')} - ${props.value.end?.toLocaleDateString('id-ID') ?? '...'}` : 'Pilih Rentang Tanggal'}
      </button>
      <AdaptiveSheetModal isOpen={open()} onClose={() => setOpen(false)} title="Rentang Tanggal" size="sm">
        <div class="flex flex-wrap gap-2 mb-3">
          <button type="button" onClick={() => applyPreset(0)} class="h-9 px-3 rounded-lg bg-matcha-100 text-matcha-800 text-xs font-semibold">Hari Ini</button>
          <button type="button" onClick={() => applyPreset(7)} class="h-9 px-3 rounded-lg bg-matcha-100 text-matcha-800 text-xs font-semibold">7 Hari</button>
          <button type="button" onClick={() => applyPreset(30)} class="h-9 px-3 rounded-lg bg-matcha-100 text-matcha-800 text-xs font-semibold">30 Hari</button>
        </div>
        <Calendar value={props.value.start} onChange={(d) => props.onChange({ start: d, end: props.value.end ?? d })} />
      </AdaptiveSheetModal>
    </>
  );
}
```

## 5. Test Scenarios
| Scenario ID | Tipe | Viewport | When | Expected Result (Then) |
| :--- | :--- | :--- | :--- | :--- |
| `TS-CAL-RNG-POS-01` | Positive | `360x800` | Klik preset `7 Hari` | `onChange` terpanggil dengan rentang 7 hari terakhir dan modal menutup. |
| `TS-CAL-RNG-NEG-01` | Negative | `360x800` | `value` kosong `{}` | Menampilkan `"Pilih Rentang Tanggal"` tanpa crash. |
