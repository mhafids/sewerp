# AdaptiveCard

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
- **Target**: `src/shared/components/ui/AdaptiveCard.tsx`
- **Fungsi**: Kartu data Tier-1 (`.acrylic-card`) untuk daftar pesanan, pelanggan, pembayaran, pengiriman, dan widget KPI.

## 2. Rule & Kontrak
- **NEVER** gunakan `backdrop-blur-*` pada `AdaptiveCard` (menjaga FPS di Android budget saat list > 10 item).
- **MUST** menyertakan `min-w-0` agar konten teks/angka di dalam flex/grid tidak mendorong lebar layar.

## 3. Design Specification
- `.acrylic-card rounded-2xl p-4 min-w-0` (`rgba(255,255,255,0.90)` + `1px solid rgba(63,111,52,0.14)`).
- Jika `interactive={true}`: `cursor-pointer active:scale-[0.99] transition-transform`.

## 4. Customizability Architecture
- Slot `header`, `footer`, `actions`, `class`, `classNames?: { root?: string; header?: string; body?: string; footer?: string }`, serta `onClick` opsional.

## 5. API Reference
| Prop | Type | Default | Required | Description |
| :--- | :--- | :--- | :--- | :--- |
| `interactive` | `boolean` | `false` | No | Efek tekan & cursor pointer |
| `header` | `JSX.Element` | — | No | Slot header atas |
| `footer` | `JSX.Element` | — | No | Slot footer bawah |
| `classNames` | `{ root?: string; header?: string; body?: string; footer?: string }` | — | No | Override class per-slot |
| `onClick` | `JSX.EventHandlerUnion<HTMLDivElement, MouseEvent>` | — | No | Callback klik kartu |

## 6. Implementation Walkthrough
```tsx
import { splitProps, Show, type JSX } from 'solid-js';
import { cn } from '@/shared/utils/cn';

export interface AdaptiveCardProps extends JSX.HTMLAttributes<HTMLDivElement> {
  interactive?: boolean;
  header?: JSX.Element;
  footer?: JSX.Element;
  classNames?: { root?: string; header?: string; body?: string; footer?: string };
}

export function AdaptiveCard(props: AdaptiveCardProps) {
  const [local, rest] = splitProps(props, ['interactive', 'header', 'footer', 'class', 'classNames', 'children']);
  return (
    <div
      {...rest}
      class={cn(
        'acrylic-card rounded-2xl p-4 min-w-0',
        local.interactive && 'cursor-pointer active:scale-[0.99] transition-transform',
        local.class,
        local.classNames?.root
      )}
    >
      <Show when={local.header}><div class={cn('mb-3 min-w-0', local.classNames?.header)}>{local.header}</div></Show>
      <div class={cn('min-w-0', local.classNames?.body)}>{local.children}</div>
      <Show when={local.footer}><div class={cn('mt-3 pt-3 border-t border-matcha-100 min-w-0', local.classNames?.footer)}>{local.footer}</div></Show>
    </div>
  );
}
```

## 7. Consumption Walkthrough
```tsx
<AdaptiveCard class="mobile-order-card" interactive onClick={() => navigate(`/orders/${order.id}`)}>
  <div class="flex justify-between gap-2 min-w-0">
    <MonoCode code={order.order_number} />
    <StatusBadge domain="order" status={order.status} />
  </div>
</AdaptiveCard>
```

## 8. Test Scenarios — UX, Tata Letak & Accessibility

| Scenario ID | Tipe | Kategori | Viewport & Precondition | Langkah / Trigger (When) | Hasil yang Diharapkan (Then) |
| :--- | :--- | :--- | :--- | :--- | :--- |
| `TS-CRD-POS-01` | Positive | Tata Letak | `360x800`, 15 `AdaptiveCard` di `/orders` | Scroll daftar kartu | Semua kartu render mulus tanpa `backdrop-filter: blur(...)`, `scrollWidth <= clientWidth`. |
| `TS-CRD-NEG-01` | Negative | Tata Letak | `360x800`, judul 100 karakter tanpa spasi | Render teks panjang di dalam `AdaptiveCard` | `min-w-0` mencegah kartu melebar keluar viewport `360px`. |
