# TimeDisplay (`time/TimeDisplay.tsx`)

## Daftar Isi
- [1. Overview](#1-overview) | [2. Rule & Design](#2-rule--design) | [3. API Reference](#3-api-reference) | [4. Implementation & Consumption](#4-implementation--consumption) | [5. Test Scenarios](#5-test-scenarios)

## 1. Overview
Menampilkan tanggal/waktu `tabular-nums` atau badge hitung mundur deadline (`"Sisa 2 Hari"`, `"Terlambat 1 Hari"`).

## 2. Rule & Design
- **MUST**: Deadline `< 3 hari` berwarna amber/rose untuk urgensi.

## 3. API Reference
| Prop | Type | Default | Description |
| :--- | :--- | :--- | :--- |
| `isoDate` | `string` | — | Tanggal ISO |
| `mode` | `'date' \| 'datetime' \| 'deadline'` | `'date'` | Mode tampilan |

## 4. Implementation & Consumption
```tsx
import { cn } from '@/shared/utils/cn';

export function TimeDisplay(props: { isoDate: string; mode?: 'date' | 'datetime' | 'deadline'; class?: string }) {
  const d = () => new Date(props.isoDate);
  const diffDays = () => Math.ceil((d().getTime() - Date.now()) / 86400000);
  return (
    <span class={cn('font-mono tabular-nums text-xs', props.mode === 'deadline' && diffDays() < 0 ? 'text-rose-600 font-semibold' : props.mode === 'deadline' && diffDays() <= 3 ? 'text-amber-700 font-semibold' : 'text-[#435246]', props.class)}>
      {props.mode === 'deadline' ? (diffDays() < 0 ? `Terlambat ${Math.abs(diffDays())} Hari` : `Sisa ${diffDays()} Hari`) : d().toLocaleDateString('id-ID')}
    </span>
  );
}
```

## 5. Test Scenarios
| Scenario ID | Tipe | Viewport | When | Expected Result (Then) |
| :--- | :--- | :--- | :--- | :--- |
| `TS-TIM-DSP-POS-01` | Positive | `1280x800` | `mode="deadline"` dengan `H+2` | Tampil `"Sisa 2 Hari"` berwarna amber. |
| `TS-TIM-DSP-NEG-01` | Negative | `360x800` | `isoDate` lewat 1 hari | Tampil `"Terlambat 1 Hari"` berwarna `text-rose-600`. |
