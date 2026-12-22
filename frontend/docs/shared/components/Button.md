# Button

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
- **Target**: `src/shared/components/ui/Button.tsx`
- **Fungsi**: Tombol aksi utama yang mendukung ukuran standar desktop, ukuran lantai pabrik (`floor >= 48px`), state `loading` anti-double-tap, ikon kiri/kanan, dan polymorphic `as`.

## 2. Rule & Kontrak
- **MUST**: `loading={true}` wajib men-set `disabled={true}` dan `aria-busy="true"` serta menampilkan spinner `Loader2` (`lucide-solid`).
- **MUST**: Akses `props.variant`, `props.loading`, dll. secara langsung (NEVER destructure `props`).
- **MUST**: Tombol aksi lantai pabrik (`size="floor"`) wajib memiliki `min-h-[48px] h-12`.
- **NEVER**: Gunakan warna selain `matcha-600` untuk CTA primer agar tidak tertukar dengan status badge.

## 3. Design Specification
- **Variants**:
  - `primary`: `bg-matcha-600 hover:bg-matcha-700 text-white shadow-acrylic-sm`
  - `secondary`: `bg-sakura-500 hover:bg-sakura-600 text-white`
  - `outline`: `border border-matcha-200 bg-white/80 text-matcha-700 hover:bg-matcha-50`
  - `ghost`: `text-[#435246] hover:bg-matcha-50`
  - `danger`: `bg-rose-600 hover:bg-rose-700 text-white`
  - `success`: `bg-emerald-600 hover:bg-emerald-700 text-white`
- **Sizes**:
  - `floor`: `min-h-[48px] h-12 px-5 rounded-xl text-base font-semibold`
  - `md`: `h-11 md:h-10 px-4 rounded-xl md:rounded-lg text-sm font-semibold`
  - `sm`: `h-8 px-3 rounded-lg text-xs font-medium`

## 4. Customizability Architecture
- Mendukung `class`, `classNames?: { root?: string; icon?: string; label?: string; spinner?: string }`, `unstyled?: boolean`, `leftIcon`, `rightIcon`, serta `splitProps` untuk meneruskan `type`, `aria-*`, `data-*`, `onClick`.

## 5. API Reference
| Prop | Type | Default | Required | Description |
| :--- | :--- | :--- | :--- | :--- |
| `variant` | `'primary' \| 'secondary' \| 'outline' \| 'ghost' \| 'danger' \| 'success'` | `'primary'` | No | Gaya visual tombol |
| `size` | `'floor' \| 'md' \| 'sm'` | `'md'` | No | Tinggi & padding tombol |
| `loading` | `boolean` | `false` | No | Mengunci klik & tampilkan spinner |
| `fullWidth` | `boolean` | `false` | No | `w-full` |
| `leftIcon` | `JSX.Element` | — | No | Slot ikon kiri |
| `rightIcon` | `JSX.Element` | — | No | Slot ikon kanan |
| `classNames` | `{ root?: string; label?: string; spinner?: string }` | — | No | Override class per-slot |
| `onClick` | `JSX.EventHandlerUnion<HTMLButtonElement, MouseEvent>` | — | No | Callback klik |

## 6. Implementation Walkthrough
```tsx
import { mergeProps, splitProps, Show, type JSX } from 'solid-js';
import { Loader2 } from 'lucide-solid';
import { cn } from '@/shared/utils/cn';

export interface ButtonProps extends JSX.ButtonHTMLAttributes<HTMLButtonElement> {
  variant?: 'primary' | 'secondary' | 'outline' | 'ghost' | 'danger' | 'success';
  size?: 'floor' | 'md' | 'sm';
  loading?: boolean;
  fullWidth?: boolean;
  leftIcon?: JSX.Element;
  rightIcon?: JSX.Element;
  unstyled?: boolean;
  classNames?: { root?: string; label?: string; spinner?: string };
}

const VARIANT_CLS = {
  primary: 'bg-matcha-600 hover:bg-matcha-700 text-white shadow-acrylic-sm',
  secondary: 'bg-sakura-500 hover:bg-sakura-600 text-white',
  outline: 'border border-matcha-200 bg-white/80 text-matcha-700 hover:bg-matcha-50',
  ghost: 'text-[#435246] hover:bg-matcha-50',
  danger: 'bg-rose-600 hover:bg-rose-700 text-white',
  success: 'bg-emerald-600 hover:bg-emerald-700 text-white',
};

const SIZE_CLS = {
  floor: 'min-h-[48px] h-12 px-5 rounded-xl text-base font-semibold',
  md: 'h-11 md:h-10 px-4 rounded-xl md:rounded-lg text-sm font-semibold',
  sm: 'h-8 px-3 rounded-lg text-xs font-medium',
};

export function Button(rawProps: ButtonProps) {
  const props = mergeProps({ variant: 'primary' as const, size: 'md' as const, loading: false, type: 'button' as const }, rawProps);
  const [local, rest] = splitProps(props, ['variant', 'size', 'loading', 'fullWidth', 'leftIcon', 'rightIcon', 'unstyled', 'class', 'classNames', 'children', 'disabled']);

  return (
    <button
      {...rest}
      disabled={local.disabled || local.loading}
      aria-busy={local.loading ? 'true' : undefined}
      class={local.unstyled ? local.class : cn(
        'inline-flex items-center justify-center gap-2 transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-matcha-500 disabled:opacity-50 disabled:pointer-events-none select-none',
        VARIANT_CLS[local.variant],
        SIZE_CLS[local.size],
        local.fullWidth && 'w-full',
        local.class,
        local.classNames?.root
      )}
    >
      <Show when={local.loading} fallback={local.leftIcon}>
        <Loader2 class={cn('w-4 h-4 animate-spin', local.classNames?.spinner)} />
      </Show>
      <span class={cn('truncate', local.classNames?.label)}>{local.children}</span>
      <Show when={!local.loading}>{local.rightIcon}</Show>
    </button>
  );
}
```

## 7. Consumption Walkthrough
```tsx
<Button variant="primary" size="floor" loading={isSubmitting()} onClick={handleSave}>
  Catat Progres
</Button>
```

## 8. Test Scenarios — UX, Tata Letak & Accessibility

| Scenario ID | Tipe | Kategori | Viewport & Precondition | Langkah / Trigger (When) | Hasil yang Diharapkan (Then) |
| :--- | :--- | :--- | :--- | :--- | :--- |
| `TS-BTN-POS-01` | Positive | Tata Letak | `360x800`, `size="floor"` | Render `<Button size="floor">Catat Progres</Button>` | `boundingBox().height >= 48`, teks tidak terpotong di luar container. |
| `TS-BTN-POS-02` | Positive | UX / State | Desktop/Mobile, `loading={true}` | Klik tombol saat `loading={true}` | Tombol memiliki `disabled`, `aria-busy="true"`, spinner tampil, `onClick` tidak terpanggil. |
| `TS-BTN-NEG-01` | Negative | UX | `360x800`, double-tap cepat | User menekan tombol 2x dalam 100ms saat mutasi berjalan | Karena `loading` langsung `true`, klik kedua diabaikan (zero duplicate API call). |
| `TS-BTN-NEG-02` | Negative | Tata Letak | `360x800`, label 60 karakter di container sempit | Render `<Button fullWidth>` dengan label panjang | `truncate` aktif, tombol tidak melebarkan `scrollWidth > clientWidth`. |
