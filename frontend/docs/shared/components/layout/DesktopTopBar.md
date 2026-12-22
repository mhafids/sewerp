# DesktopTopBar (`layout/DesktopTopBar.tsx`)

## Daftar Isi
- [1. Overview](#1-overview) | [2. Rule & Design](#2-rule--design) | [3. API Reference](#3-api-reference) | [4. Implementation & Consumption](#4-implementation--consumption) | [5. Test Scenarios](#5-test-scenarios)

## 1. Overview
Top bar desktop (`hidden md:flex sticky top-0 z-30 h-16 px-6 acrylic-chrome`) berisi Notification Bell (`NotificationDrawer`) dan menu profil user dengan foto profil lingkaran. Shortcut keyboard `Ctrl+K` untuk `CommandPalette` tetap ditangani oleh `AppShell`.

## 2. Rule & Design
- **MUST**: `hidden md:flex h-16 z-30`.

## 3. API Reference
| Prop | Type | Default | Description |
| :--- | :--- | :--- | :--- |
| `onOpenNotif` | `() => void` | — | Toggle `NotificationDrawer` |
| `notifOpen` | `boolean` | `false` | Status buka `NotificationDrawer` untuk `aria-expanded` |
| `notifTriggerRef` | `(el: HTMLButtonElement) => void` | — | Ref tombol lonceng untuk pengecualian outside-click |
| `unreadCount` | `number` | `0` | Jumlah notifikasi belum dibaca; badge Sakura 500 tampil jika `> 0` (`99+` jika `> 99`) |
| `user` | `DesktopTopBarUser \| null` | `useAuth().user()` | Data user untuk nama, role, dan foto lingkaran |
| `onProfileClick` | `() => void` | Navigasi `/profile` | Callback saat menu `Profil Saya` dipilih |
| `onLogout` | `() => void` | `useAuth().logout` | Callback saat menu `Keluar` dipilih |

## 4. Implementation & Consumption
```tsx
import { Bell, Search } from 'lucide-solid';

export function DesktopTopBar(props: { onOpenCommand?: () => void; onOpenNotif?: () => void }) {
  return (
    <header class="hidden md:flex sticky top-0 z-30 h-16 px-6 acrylic-chrome border-b border-matcha-100 items-center justify-between">
      <button type="button" onClick={props.onOpenCommand} class="h-10 px-3.5 rounded-xl border border-matcha-200 bg-white/80 text-sm text-[#5F6F62] flex items-center gap-2">
        <Search class="w-4 h-4" /><span>Cari cepat... (Ctrl+K)</span>
      </button>
      <button type="button" aria-label="Notifikasi" onClick={props.onOpenNotif} class="p-2 rounded-xl hover:bg-matcha-50"><Bell class="w-5 h-5" /></button>
    </header>
  );
}
```

## 5. Test Scenarios
| Scenario ID | Tipe | Viewport | When | Expected Result (Then) |
| :--- | :--- | :--- | :--- | :--- |
| `TS-LAY-DTB-POS-01` | Positive | `1280x800` | Render di desktop | Tinggi `64px` (`h-16`), sticky `z-30`. |
| `TS-LAY-DTB-POS-02` | Positive | `1280x800` | `unreadCount={5}` / `unreadCount={120}` | Badge Sakura 500 (`bg-sakura-500`) tampil di atas ikon lonceng dengan teks `"5"` / `"99+"`. |
| `TS-LAY-DTB-NEG-01` | Negative | `360x800` | Render di mobile | Tersembunyi (`hidden md:flex`). |
| `TS-LAY-DTB-NEG-02` | Negative | `1280x800` | `unreadCount={0}` atau negatif / `undefined` | Badge tidak dirender dan `aria-label` tetap `"Notifikasi"`. |
