# Dual-Posture Application Shells (`layout/`)

## Daftar Isi
- [AppShell](./AppShell.md) — Master layout orchestrator (`.acrylic-canvas`, `overflow-x-hidden`)
- [MobileHeader](./MobileHeader.md) — `header.md:hidden` (`56px`), `"SewERP"`, hamburger, barcode, sync pill
- [MobileDrawer](./MobileDrawer.md) — `div[role="dialog"]`, `w-72`, `"SewERP Mobile"`, role-filtered links
- [MobileBottomNav](./MobileBottomNav.md) — `nav.md:hidden` (`64px + pb-safe`), role-adaptive tabs
- [FloatingActionBar](./FloatingActionBar.md) — `.fixed.bottom-16` (`64px`), mobile detail quick actions
- [DesktopSidebar](./DesktopSidebar.md) — `w-60` (`240px`), `h-11` nav items
- [DesktopTopBar](./DesktopTopBar.md) — `h-16` (`64px`), Notification Bell, User Profile + foto lingkaran
- [NotificationDrawer](./NotificationDrawer.md) — `z-40` alert drawer
- [CommandPalette](./CommandPalette.md) — `Ctrl+K` quick jump (`z-50`)

## Global Layout Rules
1. **MUST** switch dual-posture pada breakpoint `md:` (`768px`).
2. **MUST** jaga `overflow-x-hidden` pada root wrapper (`Zero Horizontal Scroll`).
