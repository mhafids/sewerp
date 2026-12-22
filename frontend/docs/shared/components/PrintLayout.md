# PrintLayout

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
- **Target**: `src/shared/components/print/PrintLayout.tsx`
- **Fungsi**: Pembungkus dokumen cetak (SPK, Faktur/Kwitansi, Surat Jalan) untuk ukuran kertas `A4` / `A5` dengan toolbar `.no-print`.

## 2. Rule & Kontrak
- **MUST**: Sembunyikan toolbar aksi dengan class `.no-print` saat `@media print`.
- **MUST**: Paksa latar `#ffffff` dan teks `#000000` agar hasil cetak thermal/laser tajam.

## 3. Design Specification
- `A4`: `max-w-[210mm]`; `A5`: `max-w-[148mm]`.

## 4. Customizability Architecture
- `paperSize`, `header`, `footer`, `actions` slot, `onPrint` callback.

## 5. API Reference
| Prop | Type | Default | Required | Description |
| :--- | :--- | :--- | :--- | :--- |
| `title` | `string` | — | Yes | Judul dokumen cetak |
| `paperSize` | `'A4' \| 'A5'` | `'A4'` | No | Ukuran kertas |
| `actions` | `JSX.Element` | — | No | Slot tombol tambahan di toolbar |
| `onPrint` | `() => void` | `() => window.print()` | No | Callback cetak |

## 6. Implementation Walkthrough
```tsx
import { mergeProps, type JSX } from 'solid-js';
import { Printer } from 'lucide-solid';
import { Button } from '@/shared/components/ui/Button';
import { cn } from '@/shared/utils/cn';

export function PrintLayout(rawProps: { title: string; paperSize?: 'A4' | 'A5'; actions?: JSX.Element; onPrint?: () => void; children: JSX.Element; class?: string }) {
  const props = mergeProps({ paperSize: 'A4' as const }, rawProps);
  return (
    <div class="min-h-screen bg-slate-100 p-4 print:bg-white print:p-0">
      <div class="no-print max-w-4xl mx-auto mb-4 flex items-center justify-between gap-2">
        <h1 class="text-lg font-bold text-[#131B14]">{props.title}</h1>
        <div class="flex items-center gap-2">
          {props.actions}
          <Button variant="primary" leftIcon={<Printer class="w-4 h-4" />} onClick={() => (props.onPrint ? props.onPrint() : window.print())}>Cetak</Button>
        </div>
      </div>
      <main class={cn('mx-auto bg-white text-black p-6 shadow-sm print:shadow-none print:p-0', props.paperSize === 'A5' ? 'max-w-[148mm]' : 'max-w-[210mm]', props.class)}>
        {props.children}
      </main>
    </div>
  );
}
```

## 7. Consumption Walkthrough
```tsx
<PrintLayout title="Surat Perintah Kerja" paperSize="A4">
  <SpkContent />
</PrintLayout>
```

## 8. Test Scenarios — UX, Tata Letak & Accessibility

| Scenario ID | Tipe | Kategori | Viewport & Precondition | Langkah / Trigger (When) | Hasil yang Diharapkan (Then) |
| :--- | :--- | :--- | :--- | :--- | :--- |
| `TS-PRT-POS-01` | Positive | Tata Letak | `1280x800` + `emulateMedia({ media: 'print' })` | Aktifkan mode print | Elemen `.no-print` tersembunyi (`display: none`), background putih bersih. |
| `TS-PRT-NEG-01` | Negative | Tata Letak | `360x800` | Buka halaman print di HP | `scrollWidth <= clientWidth`, tombol Cetak tetap mudah diklik. |
