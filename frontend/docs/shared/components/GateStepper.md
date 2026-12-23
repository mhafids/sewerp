# GateStepper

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
- **Target**: `src/shared/components/ui/GateStepper.tsx`
- **Fungsi**: Menampilkan progres gerbang rilis pesanan (`"Alur Gerbang Rilis"`: `1. Konfirmasi`, `2. Desain ACC`, `3. DP 50%`, `4. Produksi`, `5. Pengiriman`) atau langkah workflow kustom.

## 2. Rule & Kontrak
- **MUST**: Teks heading/kontainer memuat `"Alur Gerbang Rilis"`, `"3. DP 50%"`, `"5. Pengiriman"` untuk kontrak E2E `e2e-03`.
- **MUST**: Vertikal di mobile (`< 768px`) atau horizontal scrollable aman tanpa `scrollWidth > clientWidth`.

## 3. Design Specification
- Completed step: `bg-matcha-600 text-white`; Active step: `ring-2 ring-matcha-500 bg-matcha-100 text-matcha-900`; Locked/Pending: `bg-slate-100 text-slate-500`; Blocked/Hold: `bg-rose-50 text-rose-700 ring-1 ring-rose-300`.

## 4. Customizability Architecture
- `steps` array dapat dioverride, `renderStep` render prop, `onStepClick` callback, `orientation` (`responsive` | `vertical` | `horizontal`), `classNames`.

## 5. API Reference
| Prop | Type | Default | Required | Description |
| :--- | :--- | :--- | :--- | :--- |
| `title` | `string` | `'Alur Gerbang Rilis'` | No | Judul stepper |
| `steps` | `GateStep[]` | 5 gate default | No | Daftar langkah |
| `orientation` | `'responsive' \| 'vertical' \| 'horizontal'` | `'responsive'` | No | Arah tata letak |
| `renderStep` | `(step: GateStep, idx: number) => JSX.Element` | — | No | Custom renderer |
| `onStepClick` | `(step: GateStep) => void` | — | No | Callback klik step |

## 6. Implementation Walkthrough
```tsx
import { mergeProps, For, Show, type JSX } from 'solid-js';
import { Check, Lock } from 'lucide-solid';
import { cn } from '@/shared/utils/cn';

export interface GateStep {
  id: string;
  label: string;
  status: 'completed' | 'active' | 'pending' | 'blocked';
  description?: string;
}

export function GateStepper(rawProps: { title?: string; steps: GateStep[]; orientation?: 'responsive' | 'vertical' | 'horizontal'; renderStep?: (s: GateStep, i: number) => JSX.Element; onStepClick?: (s: GateStep) => void; class?: string }) {
  const props = mergeProps({ title: 'Alur Gerbang Rilis', orientation: 'responsive' as const }, rawProps);
  return (
    <section class={cn('acrylic-card rounded-2xl p-4 min-w-0', props.class)}>
      <h2 class="text-sm font-semibold text-[#131B14] mb-3">{props.title}</h2>
      <ol class={cn('flex gap-3', props.orientation === 'vertical' ? 'flex-col' : props.orientation === 'horizontal' ? 'flex-row overflow-x-auto' : 'flex-col md:flex-row md:items-start')}>
        <For each={props.steps}>
          {(step, idx) => (
            <Show when={!props.renderStep} fallback={props.renderStep!(step, idx())}>
              <li onClick={() => props.onStepClick?.(step)} class={cn('flex items-center gap-2.5 flex-1 min-w-0', props.onStepClick && 'cursor-pointer')}>
                <span class={cn('w-7 h-7 rounded-full flex items-center justify-center text-xs font-bold shrink-0',
                  step.status === 'completed' ? 'bg-matcha-600 text-white' : step.status === 'active' ? 'bg-matcha-100 text-matcha-800 ring-2 ring-matcha-500' : step.status === 'blocked' ? 'bg-rose-100 text-rose-700' : 'bg-slate-100 text-slate-500')}>
                  <Show when={step.status === 'completed'} fallback={step.status === 'blocked' ? <Lock class="w-3.5 h-3.5" /> : idx() + 1}>
                    <Check class="w-3.5 h-3.5" />
                  </Show>
                </span>
                <span class="text-xs font-medium text-[#131B14] truncate">{step.label}</span>
              </li>
            </Show>
          )}
        </For>
      </ol>
    </section>
  );
}
```

## 7. Consumption Walkthrough
```tsx
<GateStepper steps={[
  { id: '1', label: '1. Konfirmasi', status: 'completed' },
  { id: '2', label: '2. Desain ACC', status: 'completed' },
  { id: '3', label: '3. DP 50%', status: 'active' },
  { id: '4', label: '4. Produksi', status: 'pending' },
  { id: '5', label: '5. Pengiriman', status: 'pending' },
]} />
```

## 8. Test Scenarios — UX, Tata Letak & Accessibility

| Scenario ID | Tipe | Kategori | Viewport & Precondition | Langkah / Trigger (When) | Hasil yang Diharapkan (Then) |
| :--- | :--- | :--- | :--- | :--- | :--- |
| `TS-GTE-POS-01` | Positive | Tata Letak | `360x800` vs `1280x800` | Render `GateStepper` | Vertikal di `360px`, horizontal di `1280px`, `scrollWidth <= clientWidth`. |
| `TS-GTE-NEG-01` | Negative | UX | `steps` kosong `[]` | Render `GateStepper` dengan array kosong | Tidak crash; menampilkan judul tanpa error. |
