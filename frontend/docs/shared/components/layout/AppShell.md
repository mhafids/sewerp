# AppShell (`layout/AppShell.tsx`)

## Daftar Isi
- [1. Overview](#1-overview) | [2. Rule & Design](#2-rule--design) | [3. API Reference](#3-api-reference) | [4. Implementation & Consumption](#4-implementation--consumption) | [5. Test Scenarios](#5-test-scenarios)

## 1. Overview
Orchestrator layout utama yang menggabungkan `.acrylic-canvas`, `MobileHeader`, `MobileDrawer`, `MobileBottomNav`, `DesktopSidebar`, `DesktopTopBar`, dan area konten `pb-24 md:pb-6`.

## 2. Rule & Design
- **MUST**: `min-h-screen overflow-x-hidden acrylic-canvas flex flex-col md:flex-row`.

## 3. API Reference
| Prop | Type | Default | Description |
| :--- | :--- | :--- | :--- |
| `children` | `JSX.Element` | — | Konten halaman |
| `isOnline` | `boolean` | `true` | Status koneksi untuk `MobileHeader` |
| `onOpenScanner` | `() => void` | — | Callback tombol scan barcode |
| `sidebarConfig` | `SidebarNavInput` | `DEFAULT_SIDEBAR_CONFIG` | Diteruskan ke `DesktopSidebar` dan `MobileDrawer` |
| `userRoles` | `string[]` | — | Role aktif user untuk memfilter item navigasi |
| `sidebarCollapsed` | `boolean` | — | Controlled state untuk collapse `DesktopSidebar` |
| `defaultSidebarCollapsed` | `boolean` | `false` | State awal collapse jika belum ada di `localStorage` |
| `onSidebarCollapsedChange` | `(collapsed: boolean) => void` | — | Callback saat `DesktopSidebar` di-toggle |
| `unreadCount` | `number` | — | Diteruskan ke `DesktopTopBar` untuk badge jumlah notifikasi unread |
| `onMarkAllRead` | `() => void` | — | Diteruskan ke `NotificationDrawer` untuk aksi tandai semua dibaca |

## 4. Implementation & Consumption
```tsx
import { createSignal, type JSX } from 'solid-js';
import { MobileHeader } from './MobileHeader';
import { MobileDrawer } from './MobileDrawer';
import { MobileBottomNav } from './MobileBottomNav';
import { DesktopSidebar } from './DesktopSidebar';
import { DesktopTopBar } from './DesktopTopBar';

export function AppShell(props: { children: JSX.Element }) {
  const [drawerOpen, setDrawerOpen] = createSignal(false);
  return (
    <div class="min-h-screen overflow-x-hidden acrylic-canvas flex flex-col md:flex-row">
      <DesktopSidebar />
      <div class="flex-1 flex flex-col min-w-0">
        <MobileHeader onOpenMenu={() => setDrawerOpen(true)} />
        <DesktopTopBar />
        <main class="flex-1 p-4 md:p-6 pb-24 md:pb-6 min-w-0">{props.children}</main>
      </div>
      <MobileBottomNav onOpenMenu={() => setDrawerOpen(true)} />
      <MobileDrawer isOpen={drawerOpen()} onClose={() => setDrawerOpen(false)} />
    </div>
  );
}
```

## 5. Test Scenarios
| Scenario ID | Tipe | Viewport | When | Expected Result (Then) |
| :--- | :--- | :--- | :--- | :--- |
| `TS-LAY-SHL-POS-01` | Positive | `360x800` | Render `AppShell` | `MobileHeader` & `MobileBottomNav` visible; `DesktopSidebar` hidden. |
| `TS-LAY-SHL-NEG-01` | Negative | `360x800` | Konten child melebar | `overflow-x-hidden` & `min-w-0` mencegah horizontal scroll. |
