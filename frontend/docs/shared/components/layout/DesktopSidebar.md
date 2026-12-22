# DesktopSidebar (`layout/DesktopSidebar.tsx`)

## Daftar Isi
- [1. Overview](#1-overview) | [2. Rule & Design](#2-rule--design) | [3. API Reference](#3-api-reference) | [4. Implementation & Consumption](#4-implementation--consumption) | [5. Test Scenarios](#5-test-scenarios)

## 1. Overview
Sidebar desktop **fixed di sisi kiri layar** (`hidden md:flex fixed inset-y-0 left-0 z-30 flex-col acrylic-chrome`) dengan tombol burger icon (`Menu`) di header untuk hide/show:
- **Expanded (`w-60` / `240px`)**: Menampilkan brand title (`SewERP`), section title, ikon, label menu (`h-11`), dan badge.
- **Collapsed / Icon Rail (`w-[72px]` / `72px`)**: Menyembunyikan label, section title, badge, dan brand text; menyisakan tombol burger di atas, seluruh ikon menu, tooltip `title` saat hover, serta mempertahankan highlight menu aktif (`bg-matcha-100 text-matcha-800 font-semibold`). State tersimpan otomatis di `localStorage` (`sewerp-sidebar-collapsed`).

## 2. Rule & Design
- **MUST**: `hidden md:flex fixed inset-y-0 left-0 z-30` (`w-60` expanded, `w-[72px]` collapsed).
- **MUST**: Active item tetap ter-highlight (`bg-matcha-100 text-matcha-800 font-semibold`) pada mode expanded maupun collapsed.

## 3. API Reference
| Prop | Type | Default | Description |
| :--- | :--- | :--- | :--- |
| `class` | `string` | — | Custom class |
| `config` | `SidebarNavInput` | `DEFAULT_SIDEBAR_CONFIG` | Flat array, section array, object config, atau JSON string |
| `brandTitle` | `string` | `'SewERP'` | Override judul brand di atas sidebar |
| `userRoles` | `string[]` | — | Filter menu berdasarkan role (union semantics) |
| `collapsed` | `boolean` | — | Controlled state untuk mode icon-rail / hidden |
| `defaultCollapsed` | `boolean` | `false` | State awal jika belum ada nilai di `localStorage` |
| `collapseMode` | `'rail' \| 'hidden'` | `'rail'` | Mode collapse: mengecil ke `72px` (`'rail'`) atau geser keluar layar (`'hidden'`) |
| `onToggleCollapse` | `(collapsed: boolean) => void` | — | Callback saat tombol burger diklik |
| `storageKey` | `string` | `'sewerp-sidebar-collapsed'` | Key `localStorage` untuk persistensi |
| `classNames` | `{ root?: string; header?: string; brand?: string; toggleButton?: string; nav?: string; sectionTitle?: string; item?: string; activeItem?: string }` | — | Override class per-slot |

## 4. Implementation & Consumption
```tsx
import { DesktopSidebar } from '@/shared/components/layout';

export function LayoutPreview() {
  return <DesktopSidebar defaultCollapsed={false} />;
}
```

## 5. Test Scenarios
| Scenario ID | Tipe | Viewport | When | Expected Result (Then) |
| :--- | :--- | :--- | :--- | :--- |
| `TS-LAY-DSB-POS-01` | Positive | `1280x800` | Render di desktop | Sidebar `fixed left-0 w-60` (`240px`) tampil, item aktif memiliki `bg-matcha-100`. |
| `TS-LAY-DSB-POS-02` | Positive | `1280x800` | Klik tombol burger di header sidebar | Sidebar mengecil menjadi `w-[72px]`, label disembunyikan, ikon & active highlight `bg-matcha-100` tetap tampil, `localStorage` terupdate. |
| `TS-LAY-DSB-NEG-01` | Negative | `360x800` | Render di mobile | Tersembunyi (`hidden md:flex`). |
