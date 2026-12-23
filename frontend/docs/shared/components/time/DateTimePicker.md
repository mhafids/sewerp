# DateTimePicker (`time/DateTimePicker.tsx`)

## Daftar Isi
- [1. Overview](#1-overview) | [2. Rule & Design](#2-rule--design) | [3. API Reference](#3-api-reference) | [4. Implementation & Consumption](#4-implementation--consumption) | [5. Test Scenarios](#5-test-scenarios)

## 1. Overview
Komposisi `DatePicker` + `TimePicker` dalam grid responsif (`grid-cols-1 sm:grid-cols-2 gap-3`) untuk pencatatan pembayaran (`SCR-PAY-FORM`) dan serah terima pengiriman (`SCR-SHIP-FORM`).

## 2. Rule & Design
- **MUST**: Stack vertikal di mobile `< 640px`, 2 kolom di `sm:`.

## 3. API Reference
| Prop | Type | Default | Description |
| :--- | :--- | :--- | :--- |
| `date` / `time` | `Date` / `string` | — | Nilai tanggal & jam |
| `onChange` | `(val: { date: Date; time: string }) => void` | — | Callback gabungan |

## 4. Implementation & Consumption
```tsx
import { DatePicker } from '@/shared/components/ui/calendar/DatePicker';
import { TimePicker } from './TimePicker';

export function DateTimePicker(props: { date?: Date; time: string; onChange: (v: { date: Date; time: string }) => void }) {
  return (
    <div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
      <DatePicker label="Tanggal" value={props.date} onChange={(d) => props.onChange({ date: d, time: props.time })} />
      <TimePicker label="Waktu (WIB)" value={props.time} onChange={(t) => props.onChange({ date: props.date ?? new Date(), time: t })} />
    </div>
  );
}
```

## 5. Test Scenarios
| Scenario ID | Tipe | Viewport | When | Expected Result (Then) |
| :--- | :--- | :--- | :--- | :--- |
| `TS-TIM-DTP-POS-01` | Positive | `360x800` vs `768x1024` | Render `DateTimePicker` | 1 kolom di `360px`, 2 kolom sejajar di `768px`. |
| `TS-TIM-DTP-NEG-01` | Negative | `360x800` | `date` undefined saat `time` diubah | Fallback ke `new Date()` agar tidak mengirim `undefined`. |
