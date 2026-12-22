# EmptyState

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
- **Target**: `src/shared/components/feedback/EmptyState.tsx`
- **Fungsi**: State kosong (State 2 dari 4-State UI Lifecycle) dengan ikon Lucide, judul, deskripsi, dan CTA opsional.

## 2. Rule & Kontrak
- **MUST**: Gunakan bahasa Indonesia yang jelas dan tombol CTA minimal `44px–48px` di mobile.

## 3. Design Specification
- Centered container `acrylic-card rounded-2xl p-8 text-center flex flex-col items-center justify-center gap-3`.

## 4. Customizability Architecture
- `icon` (Lucide component), `title`, `description`, `actionLabel`, `onAction`, `secondaryAction` slot, `classNames`.

## 5. API Reference
| Prop | Type | Default | Required | Description |
| :--- | :--- | :--- | :--- | :--- |
| `icon` | `JSX.Element` | — | No | Ikon Lucide |
| `title` | `string` | — | Yes | Judul kondisi kosong |
| `description` | `string` | — | No | Penjelasan singkat |
| `actionLabel` | `string` | — | No | Label tombol CTA |
| `onAction` | `() => void` | — | No | Callback tombol CTA |
| `secondaryAction` | `JSX.Element` | — | No | Slot aksi tambahan |

## 6. Implementation Walkthrough
```tsx
import { Show, type JSX } from 'solid-js';
import { Button } from '@/shared/components/ui/Button';
import { cn } from '@/shared/utils/cn';

export interface EmptyStateProps {
  icon?: JSX.Element;
  title: string;
  description?: string;
  actionLabel?: string;
  onAction?: () => void;
  secondaryAction?: JSX.Element;
  class?: string;
}

export function EmptyState(props: EmptyStateProps) {
  return (
    <div class={cn('acrylic-card rounded-2xl p-8 text-center flex flex-col items-center justify-center gap-3', props.class)}>
      <Show when={props.icon}><div class="w-12 h-12 rounded-2xl bg-matcha-100 text-matcha-700 flex items-center justify-center">{props.icon}</div></Show>
      <h3 class="text-base font-semibold text-[#131B14]">{props.title}</h3>
      <Show when={props.description}><p class="text-sm text-[#435246] max-w-sm">{props.description}</p></Show>
      <Show when={props.actionLabel && props.onAction}>
        <Button variant="primary" size="floor" onClick={props.onAction}>{props.actionLabel}</Button>
      </Show>
      {props.secondaryAction}
    </div>
  );
}
```

## 7. Consumption Walkthrough
```tsx
<EmptyState icon={<Package class="w-6 h-6" />} title="Belum Ada Pesanan" description="Buat pesanan pertama Anda." actionLabel="Buat Pesanan" onAction={() => navigate('/orders/new')} />
```

## 8. Test Scenarios — UX, Tata Letak & Accessibility

| Scenario ID | Tipe | Kategori | Viewport & Precondition | Langkah / Trigger (When) | Hasil yang Diharapkan (Then) |
| :--- | :--- | :--- | :--- | :--- | :--- |
| `TS-EMP-POS-01` | Positive | Tata Letak | `360x800` | Render `EmptyState` dengan CTA | Konten terpusat rapi, tombol CTA `>= 48px`, `scrollWidth <= clientWidth`. |
| `TS-EMP-NEG-01` | Negative | UX | `actionLabel` diisi tanpa `onAction` | Render tanpa callback | Tombol tidak dirender sehingga tidak ada tombol mati yang membingungkan user. |
