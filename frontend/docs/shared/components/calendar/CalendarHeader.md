# CalendarHeader (`calendar/CalendarHeader.tsx`)

## Daftar Isi
- [1. Overview](#1-overview) | [2. Rule & Design](#2-rule--design) | [3. API Reference](#3-api-reference) | [4. Implementation & Consumption](#4-implementation--consumption) | [5. Test Scenarios](#5-test-scenarios)

## 1. Overview
Header navigasi bulan/tahun (`<` / `>`) dengan label `Intl.DateTimeFormat('id-ID', { month: 'long', year: 'numeric' })`.

## 2. Rule & Design
- **MUST**: Tombol prev/next minimal `w-10 h-10` (`40px`).

## 3. API Reference
| Prop | Type | Default | Description |
| :--- | :--- | :--- | :--- |
| `viewDate` | `Date` | — | Bulan yang sedang ditampilkan |
| `onChangeMonth` | `(offset: number) => void` | — | Callback `-1` / `+1` |

## 4. Implementation & Consumption
```tsx
import { ChevronLeft, ChevronRight } from 'lucide-solid';

export function CalendarHeader(props: { viewDate: Date; onChangeMonth: (offset: number) => void }) {
  const label = () => props.viewDate.toLocaleDateString('id-ID', { month: 'long', year: 'numeric' });
  return (
    <div class="flex items-center justify-between mb-3">
      <button type="button" aria-label="Bulan sebelumnya" onClick={() => props.onChangeMonth(-1)} class="w-10 h-10 rounded-xl hover:bg-matcha-50 flex items-center justify-center"><ChevronLeft class="w-4 h-4" /></button>
      <span class="text-sm font-semibold text-[#131B14] capitalize">{label()}</span>
      <button type="button" aria-label="Bulan berikutnya" onClick={() => props.onChangeMonth(1)} class="w-10 h-10 rounded-xl hover:bg-matcha-50 flex items-center justify-center"><ChevronRight class="w-4 h-4" /></button>
    </div>
  );
}
```

## 5. Test Scenarios
| Scenario ID | Tipe | Viewport | When | Expected Result (Then) |
| :--- | :--- | :--- | :--- | :--- |
| `TS-CAL-HDR-POS-01` | Positive | `360x800` | Klik `Bulan berikutnya` | `onChangeMonth(1)` terpanggil dan label bulan berubah. |
| `TS-CAL-HDR-NEG-01` | Negative | `360x800` | Label bulan panjang (e.g. `September 2026`) | Tetap 1 baris di antara dua tombol tanpa overflow. |
