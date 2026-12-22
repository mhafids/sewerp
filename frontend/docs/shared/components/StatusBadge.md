# StatusBadge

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
- **Target**: `src/shared/components/ui/StatusBadge.tsx`
- **Fungsi**: Menampilkan status bisnis (Order, Payment, Production, QC, Design, Priority, Customer, Network) dengan titik indikator + label Bahasa Indonesia baku dari [design.md](../../../design.md) §5.1.

## 2. Rule & Kontrak
- **MUST**: Gunakan mapping enum resmi §5.1 (`Menunggu DP`, `Dalam Produksi`, `Lolos QC`, `Online`, `Offline`, dll.).
- **MUST**: Gunakan warna semantik (bukan `bg-matcha-600` solid) agar tidak tertukar dengan tombol CTA.

## 3. Design Specification
- `sm` (default): `inline-flex items-center gap-1.5 h-6 px-2.5 rounded-full text-xs font-semibold whitespace-nowrap`
- `floor`: `inline-flex items-center gap-1.5 h-7 px-3 rounded-full text-xs font-semibold whitespace-nowrap`

## 4. Customizability Architecture
- Mendukung override `label` (teks kustom), `tone` (override warna ring/bg), `dot={false}` untuk sembunyikan dot, serta `class` dan `classNames?: { root?: string; dot?: string; label?: string }`.

## 5. API Reference
| Prop | Type | Default | Required | Description |
| :--- | :--- | :--- | :--- | :--- |
| `domain` | `'order' \| 'payment' \| 'payment_record' \| 'production' \| 'qc' \| 'design' \| 'priority' \| 'customer' \| 'network'` | `'order'` | No | Domain enum status |
| `status` | `string` | — | Yes | Nilai enum status |
| `size` | `'sm' \| 'floor'` | `'sm'` | No | Tinggi badge (`24px` vs `28px`) |
| `dot` | `boolean` | `true` | No | Tampilkan dot indikator |
| `label` | `string` | — | No | Override label default |
| `classNames` | `{ root?: string; dot?: string; label?: string }` | — | No | Override class per-slot |

## 6. Implementation Walkthrough
```tsx
import { mergeProps, splitProps, Show, type JSX } from 'solid-js';
import { cn } from '@/shared/utils/cn';

const STATUS_MAP: Record<string, { label: string; cls: string; dot: string }> = {
  'order:draft': { label: 'Draft', cls: 'bg-slate-100 text-slate-700 ring-1 ring-slate-300', dot: 'bg-slate-500' },
  'order:confirmed': { label: 'Menunggu DP', cls: 'bg-amber-50 text-amber-800 ring-1 ring-amber-300', dot: 'bg-amber-500' },
  'order:in_production': { label: 'Dalam Produksi', cls: 'bg-matcha-100 text-matcha-800 ring-1 ring-matcha-300', dot: 'bg-matcha-600' },
  'order:qc_in_progress': { label: 'Inspeksi QC', cls: 'bg-violet-50 text-violet-800 ring-1 ring-violet-300', dot: 'bg-violet-500' },
  'order:ready_to_ship': { label: 'Siap Kirim', cls: 'bg-teal-50 text-teal-800 ring-1 ring-teal-300', dot: 'bg-teal-500' },
  'order:delivered': { label: 'Selesai', cls: 'bg-emerald-50 text-emerald-800 ring-1 ring-emerald-300', dot: 'bg-emerald-500' },
  'payment:paid': { label: 'Lunas 100%', cls: 'bg-emerald-50 text-emerald-800 ring-1 ring-emerald-300', dot: 'bg-emerald-500' },
  'qc:rework': { label: 'Rework', cls: 'bg-sakura-100 text-sakura-700 ring-1 ring-sakura-300', dot: 'bg-sakura-500' },
  'network:online': { label: 'Online', cls: 'bg-emerald-50 text-emerald-800 ring-1 ring-emerald-300', dot: 'bg-emerald-500' },
  'network:offline': { label: 'Offline', cls: 'bg-amber-50 text-amber-800 ring-1 ring-amber-300', dot: 'bg-amber-500' },
};

export interface StatusBadgeProps extends JSX.HTMLAttributes<HTMLSpanElement> {
  domain?: string;
  status: string;
  size?: 'sm' | 'floor';
  dot?: boolean;
  label?: string;
  classNames?: { root?: string; dot?: string; label?: string };
}

export function StatusBadge(rawProps: StatusBadgeProps) {
  const props = mergeProps({ domain: 'order', size: 'sm' as const, dot: true }, rawProps);
  const [local, rest] = splitProps(props, ['domain', 'status', 'size', 'dot', 'label', 'class', 'classNames']);
  const meta = () => STATUS_MAP[`${local.domain}:${local.status}`] ?? { label: local.status, cls: 'bg-slate-100 text-slate-700 ring-1 ring-slate-300', dot: 'bg-slate-400' };

  return (
    <span {...rest} class={cn('inline-flex items-center gap-1.5 rounded-full text-xs font-semibold whitespace-nowrap', local.size === 'floor' ? 'h-7 px-3' : 'h-6 px-2.5', meta().cls, local.class, local.classNames?.root)}>
      <Show when={local.dot}><span class={cn('w-1.5 h-1.5 rounded-full shrink-0', meta().dot, local.classNames?.dot)} /></Show>
      <span class={local.classNames?.label}>{local.label ?? meta().label}</span>
    </span>
  );
}
```

## 7. Consumption Walkthrough
```tsx
<StatusBadge domain="order" status="in_production" />
<StatusBadge domain="network" status={isOnline() ? 'online' : 'offline'} size="floor" />
```

## 8. Test Scenarios — UX, Tata Letak & Accessibility

| Scenario ID | Tipe | Kategori | Viewport & Precondition | Langkah / Trigger (When) | Hasil yang Diharapkan (Then) |
| :--- | :--- | :--- | :--- | :--- | :--- |
| `TS-BDG-POS-01` | Positive | UX | `360x800`, `domain="order" status="confirmed"` | Render badge | Tampil `"Menunggu DP"` dengan dot amber dan tinggi `24px` (`h-6`). |
| `TS-BDG-POS-02` | Positive | Tata Letak | `360x800`, 2 badge sejajar di header card | Render 2 `StatusBadge` dalam `flex flex-wrap gap-1.5` | Badge wrap rapi jika ruang sempit tanpa overflow. |
| `TS-BDG-NEG-01` | Negative | UX / Fallback | `status="unknown_xyz"` | Render `<StatusBadge status="unknown_xyz" />` | Tidak crash; fallback ke slate badge dengan teks `"unknown_xyz"`. |
| `TS-BDG-NEG-02` | Negative | Tata Letak | `360x800`, teks custom `label` sangat panjang | Render badge di dalam flex row sempit | `whitespace-nowrap` terjaga di badge, parent harus memberi `flex-wrap` agar tidak overflow. |
