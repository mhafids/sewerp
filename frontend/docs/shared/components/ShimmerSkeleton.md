# ShimmerSkeleton

## Daftar Isi
- [1. Overview & File Target](#1-overview--file-target)
- [2. Rule & Kontrak](#2-rule--kontrak)
- [3. Design Specification](#3-design-specification)
- [4. Customizability Architecture](#4-customizability-architecture)
- [5. API Reference](#5-api-reference)
- [6. Implementation Walkthrough](#6-implementation-walkthrough)
- [7. Consumption Walkthrough](#7-consumption-walkthrough)
- [8. Test Scenarios — UX, Tata Letak & Accessibility](#8-test-scenarios--ux-tata-letak--accessibility)

---

## 1. Overview & File Target
- **Target**: `src/shared/components/feedback/ShimmerSkeleton.tsx`
- **Fungsi**: Placeholder loading (State 1 dari 4-State UI Lifecycle) untuk menjaga `CLS = 0`.

## 2. Rule & Kontrak
- **MUST**: Tinggi skeleton harus menyamai tinggi komponen asli (`card`, `table-row` `52px`, `kpi`, `text`).
- **MUST**: Gunakan `<For each={...}>` untuk mengulang skeleton berdasarkan `count`.

## 3. Design Specification
- `animate-pulse bg-matcha-100/70 rounded-2xl` (card) / `rounded-lg` (baris/teks).

## 4. Customizability Architecture
- `variant` preset, `count`, `height`/`width` override, `class`.

## 5. API Reference
| Prop | Type | Default | Required | Description |
| :--- | :--- | :--- | :--- | :--- |
| `variant` | `'card' \| 'table-row' \| 'kpi' \| 'text' \| 'custom'` | `'card'` | No | Bentuk preset |
| `count` | `number` | `1` | No | Jumlah pengulangan |
| `class` | `string` | — | No | Custom class |

## 6. Implementation Walkthrough
```tsx
import { mergeProps, For } from 'solid-js';
import { cn } from '@/shared/utils/cn';

const PRESETS = {
  card: 'h-32 w-full rounded-2xl',
  'table-row': 'h-[52px] w-full rounded-lg',
  kpi: 'h-24 w-full rounded-2xl',
  text: 'h-4 w-3/4 rounded',
  custom: '',
};

export function ShimmerSkeleton(rawProps: { variant?: keyof typeof PRESETS; count?: number; class?: string }) {
  const props = mergeProps({ variant: 'card' as const, count: 1 }, rawProps);
  const items = () => Array.from({ length: props.count });
  return (
    <div class="space-y-3" aria-busy="true" aria-label="Memuat data">
      <For each={items()}>{() => <div class={cn('animate-pulse bg-matcha-100/70', PRESETS[props.variant], props.class)} />}</For>
    </div>
  );
}
```

## 7. Consumption Walkthrough
```tsx
<Show when={!orders.loading} fallback={<ShimmerSkeleton variant="card" count={4} />}>
  <OrderList data={orders()} />
</Show>
```

## 8. Test Scenarios — UX, Tata Letak & Accessibility

| Scenario ID | Tipe | Kategori | Viewport & Precondition | Langkah / Trigger (When) | Hasil yang Diharapkan (Then) |
| :--- | :--- | :--- | :--- | :--- | :--- |
| `TS-SKL-POS-01` | Positive | Tata Letak | `360x800`, `variant="card" count={3}` | Render saat loading | 3 blok `h-32` tampil dengan `aria-busy="true"`, `CLS = 0` saat data masuk. |
| `TS-SKL-NEG-01` | Negative | UX | `count={0}` | Render dengan `count={0}` | Tidak crash; merender container kosong tanpa error. |
