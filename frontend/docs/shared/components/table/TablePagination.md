# TablePagination (`table/TablePagination.tsx`)

## Daftar Isi
- [1. Overview](#1-overview) | [2. Rule & Design](#2-rule--design) | [3. API Reference](#3-api-reference) | [4. Implementation & Consumption](#4-implementation--consumption) | [5. Test Scenarios](#5-test-scenarios)

## 1. Overview
Kontrol paginasi adaptif dengan selector jumlah data di sisi kiri (default `10, 20, 50, 100`, configurable) dan navigasi halaman (`Sebelumnya` / `Selanjutnya`) + loading state di sisi kanan.

## 2. Rule & Design
- **MUST**: Tombol prev/next minimal `h-11 md:h-9` dan `disabled` pada batas halaman.

## 3. API Reference
| Prop | Type | Default | Description |
| :--- | :--- | :--- | :--- |
| `page` | `number` | `1` | Halaman aktif (1-based) |
| `totalPages` | `number` | `1` | Total halaman |
| `onPageChange` | `(page: number) => void \| Promise<void>` | — | Callback pindah halaman |
| `pageSize` | `number` | `10` | Jumlah data per halaman |
| `pageSizeOptions` | `number[]` | `[10, 20, 50, 100]` | Opsi dropdown jumlah data per halaman |
| `onPageSizeChange` | `(size: number) => void \| Promise<void>` | — | Callback ubah jumlah data per halaman |
| `showPageSizeSelector` | `boolean` | `true` (jika `onPageSizeChange` ada) | Tampilkan selector jumlah data di sisi kiri |
| `nextLabel` / `prevLabel` | `string` | `'Selanjutnya'` / `'Sebelumnya'` | Label tombol navigasi |
| `loading` | `boolean` | `false` | Nonaktifkan kontrol & tampilkan loading |

## 4. Implementation & Consumption
```tsx
import { Button } from '@/shared/components/ui/Button';

export function TablePagination(props: { page: number; totalPages: number; onPageChange: (p: number) => void }) {
  return (
    <div class="flex items-center justify-between gap-2 pt-3">
      <span class="text-xs text-[#5F6F62] tabular-nums">Halaman {props.page} dari {props.totalPages}</span>
      <div class="flex items-center gap-2">
        <Button variant="outline" size="sm" disabled={props.page <= 1} onClick={() => props.onPageChange(props.page - 1)}>Sebelumnya</Button>
        <Button variant="outline" size="sm" disabled={props.page >= props.totalPages} onClick={() => props.onPageChange(props.page + 1)}>Berikutnya</Button>
      </div>
    </div>
  );
}
```

## 5. Test Scenarios
| Scenario ID | Tipe | Viewport | When | Expected Result (Then) |
| :--- | :--- | :--- | :--- | :--- |
| `TS-TBL-PAG-POS-01` | Positive | `360x800` | `page={2}`, `totalPages={5}`, klik `Berikutnya` | `onPageChange(3)` terpanggil. |
| `TS-TBL-PAG-NEG-01` | Negative | `360x800` | `page={1}`, klik `Sebelumnya` | Tombol `disabled`, `onPageChange` tidak terpanggil. |
