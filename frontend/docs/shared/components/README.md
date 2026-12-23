# SewERP Shared Components — AI Quick-Lookup Index

> **Token-Saver Contract**: Baca **1 file ini saja** untuk mengetahui seluruh peta komponen, path target `.tsx`, props/callbacks/methods utama, dan kontrak layout/selector. Buka file `.md` detail komponen **hanya** saat Anda akan membuat atau memodifikasi komponen tersebut.

## 1. Global Execution Rules (10-Line Contract)
1. **SolidJS Only**: Pakai `class="..."`, `<Show when={...}>`, `<For each={...}>`, akses `props.foo` (NEVER destructure `props`), `onInput={(e) => ...}`.
2. **Icons**: Import dari `lucide-solid` saja.
3. **Customizability**: Semua komponen wajib pakai `cn()` (`clsx` + `tailwind-merge`), `mergeProps`, `splitProps`, `class`, dan `classNames?: Record<Slot, string>`.
4. **Mobile-First**: Base class untuk `360px–430px`, lalu `sm:` (`640px`), `md:` (`768px`), `lg:` (`1024px`).
5. **Zero Horizontal Overflow**: `scrollWidth <= clientWidth` di `360px`, `768px`, `1280px`; wajib `min-w-0` pada flex/grid child teks/angka.
6. **Touch Floor**: Tombol aksi lantai pabrik `>= 48px` (`h-12`); input/select mobile `>= 48px` & `text-base` (`16px` anti-zoom iOS).
7. **Dual-Posture Table**: `<table>` wajib `hidden md:table`, berpasangan dengan `md:hidden` list `AdaptiveCard`.
8. **Budget-Android Acrylic**: **NEVER** pakai `backdrop-blur-*` di dalam list berulang (`> 10` item); gunakan `.acrylic-card` (Tier 1).
9. **Numeric & Code**: Rupiah pakai `formatRupiah()` + `font-mono tabular-nums`; Order/SPK 10-char Base-36 uppercase `tracking-wider`.
10. **4-State UI + RFC 7807**: Wajib dukung `Loading` (`ShimmerSkeleton`), `Empty` (`EmptyState`), `Loaded`, `Error` (`ProblemDetails.invalid_params`).

---

## 2. Master Component Lookup Table

### A. Foundations & Test Catalog
| Doc | Tujuan |
| :--- | :--- |
| [FOUNDATIONS.md](./FOUNDATIONS.md) | `cn()`, `splitProps`/`classNames` pattern, Matcha/Sakura tokens, 5-Tier Acrylic, RFC 7807, Shared Vitest/Playwright helpers |
| [TEST_SCENARIOS.md](./TEST_SCENARIOS.md) | Katalog induk seluruh Test Scenario Positif & Negatif (UX + Tata Letak + Cross-Component) |

### B. Atomic Components
| Component | Doc | Target `.tsx` (`src/shared/components/...`) | Key Props / Callbacks / Methods | Mandatory Layout & Selector Contract |
| :--- | :--- | :--- | :--- | :--- |
| `Button` | [Button.md](./Button.md) | `ui/Button.tsx` | `variant`, `size` (`floor`/`md`/`sm`), `loading`, `leftIcon`, `rightIcon`, `classNames`, `onClick` | `loading` -> `disabled` + `aria-busy="true"`; `floor` -> `min-h-[48px] h-12` |
| `StatusBadge` | [StatusBadge.md](./StatusBadge.md) | `ui/StatusBadge.tsx` | `domain`, `status`, `size` (`sm`/`floor`), `dot`, `label`, `classNames` | Enum §5.1 `design.md`; `h-6` / `h-7` floor |
| `AdaptiveCard` | [AdaptiveCard.md](./AdaptiveCard.md) | `ui/AdaptiveCard.tsx` | `interactive`, `header`, `footer`, `actions`, `onClick`, `classNames` | `.acrylic-card rounded-2xl p-4 min-w-0` (NO blur) |
| `ShimmerSkeleton` | [ShimmerSkeleton.md](./ShimmerSkeleton.md) | `feedback/ShimmerSkeleton.tsx` | `variant` (`card`/`table-row`/`kpi`/`text`), `count`, `height` | `CLS = 0` exact height match |
| `EmptyState` | [EmptyState.md](./EmptyState.md) | `feedback/EmptyState.tsx` | `icon`, `title`, `description`, `actionLabel`, `onAction`, `secondaryAction` | Centered, `min-h-[48px]` CTA on mobile |
| `GateStepper` | [GateStepper.md](./GateStepper.md) | `ui/GateStepper.tsx` | `steps`, `currentStep`, `orientation`, `renderStep`, `onStepClick` | Default `"Alur Gerbang Rilis"` (`1. Konfirmasi`..`5. Pengiriman`) |
| `PrintLayout` | [PrintLayout.md](./PrintLayout.md) | `print/PrintLayout.tsx` | `title`, `paperSize` (`A4`/`A5`), `header`, `footer`, `onPrint` | `.no-print` hidden on print; `#000` on `#fff` |
| `BarcodeScannerModal` | [BarcodeScannerModal.md](./BarcodeScannerModal.md) | `scanner/CameraBarcodeScannerModal.tsx` | `isOpen`, `onScan`, `onClose`, `ref.startCamera()`, `ref.stopCamera()` | Rear camera + 10-char Base-36 manual + Enter gun |
| `FileCaptureInput` | [FileCaptureInput.md](./FileCaptureInput.md) | `ui/FileCaptureInput.tsx` | `accept`, `capture`, `maxSizeKb`, `onCapture`, `onRemove` | `capture="environment"`, client resize `< 1MB` |

### C. Compound Components (Folder = Parent + Children)
| Folder | Doc Index | Child Docs | Target Folder (`src/shared/components/...`) | Key API & Mandatory Contract |
| :--- | :--- | :--- | :--- | :--- |
| `typography/` | [README.md](./typography/README.md) | [Heading](./typography/Heading.md), [Text](./typography/Text.md), [CurrencyText](./typography/CurrencyText.md), [MonoCode](./typography/MonoCode.md) | `typography/` | `Plus Jakarta Sans` & `JetBrains Mono`, `tabular-nums`, Base-36 `[0-9A-Z]{10}` |
| `input/` | [README.md](./input/README.md) | [TextInput](./input/TextInput.md), [Select](./input/Select.md), [Textarea](./input/Textarea.md), [SearchInput](./input/SearchInput.md), [NumberStepper](./input/NumberStepper.md), [Checkbox](./input/Checkbox.md), [RadioGroup](./input/RadioGroup.md) | `ui/input/` | `h-12 md:h-10`, `text-base md:text-sm` (16px iOS), `onInput`, RFC 7807 `error`, `48px` stepper |
| `table/` | [README.md](./table/README.md) | [DataTable](./table/DataTable.md), [TableHeader](./table/TableHeader.md), [TableBody](./table/TableBody.md), [TablePagination](./table/TablePagination.md) | `ui/table/` | `hidden md:table` + `md:hidden` `renderMobileCard`, sticky `z-10`, `h-[52px]` row |
| `tablist/` | [README.md](./tablist/README.md) | [TabList](./tablist/TabList.md), [Tab](./tablist/Tab.md), [TabPanel](./tablist/TabPanel.md) | `ui/tablist/` | `role="tablist|tab|tabpanel"`, keyboard arrows, `variant` (`pill`/`underline`/`segment`) |
| `dropdown/` | [README.md](./dropdown/README.md) | [Dropdown](./dropdown/Dropdown.md), [DropdownTrigger](./dropdown/DropdownTrigger.md), [DropdownMenu](./dropdown/DropdownMenu.md), [DropdownItem](./dropdown/DropdownItem.md) | `ui/dropdown/` | `z-40` `.acrylic-overlay` (desktop) / bottom sheet (mobile), `ref.open()/close()` |
| `modal/` | [README.md](./modal/README.md) | [Modal](./modal/Modal.md), [ModalHeader](./modal/ModalHeader.md), [ModalBody](./modal/ModalBody.md), [ModalFooter](./modal/ModalFooter.md) | `ui/Modal.tsx` | `div[role="dialog"]`, `<640px` `rounded-t-3xl` + `.w-12.h-1.5.bg-slate-300`, `aria-label="Tutup"` |
| `calendar/` | [README.md](./calendar/README.md) | [Calendar](./calendar/Calendar.md), [CalendarHeader](./calendar/CalendarHeader.md), [DatePicker](./calendar/DatePicker.md), [DateRangePicker](./calendar/DateRangePicker.md) | `ui/calendar/` | Locale `id-ID` (Senin start), `minDate` (`H+3`), `single`/`range`/`multiple`, `renderDay` |
| `time/` | [README.md](./time/README.md) | [TimePicker](./time/TimePicker.md), [DateTimePicker](./time/DateTimePicker.md), [TimeDisplay](./time/TimeDisplay.md) | `ui/time/` | 24h `HH:mm` WIB, `tabular-nums`, step chips, relative deadline badge |
| `toast/` | [README.md](./toast/README.md) | [ToastContainer](./toast/ToastContainer.md), [ToastItem](./toast/ToastItem.md) | `feedback/ToastContainer.tsx` | `z-60`, `useToast()` (`success`/`error`/`fromProblemDetails`), `.acrylic-overlay` |
| `layout/` | [README.md](./layout/README.md) | [AppShell](./layout/AppShell.md), [MobileHeader](./layout/MobileHeader.md), [MobileDrawer](./layout/MobileDrawer.md), [MobileBottomNav](./layout/MobileBottomNav.md), [FloatingActionBar](./layout/FloatingActionBar.md), [DesktopSidebar](./layout/DesktopSidebar.md), [DesktopTopBar](./layout/DesktopTopBar.md), [NotificationDrawer](./layout/NotificationDrawer.md), [CommandPalette](./layout/CommandPalette.md) | `layout/` | `header.md:hidden`, `nav.md:hidden`, `aria-label="Buka Menu Navigasi"`, `.fixed.bottom-16` |
| `charts/` | [README.md](./charts/README.md) | [Legends](./charts/Legends.md), [ChartHoverCard](./charts/ChartHoverCard.md), [LineChart](./charts/LineChart.md), [AreaChart](./charts/AreaChart.md), [VerticalBarChart](./charts/VerticalBarChart.md), [GroupedVerticalBarChart](./charts/GroupedVerticalBarChart.md), [VerticalStackedBarChart](./charts/VerticalStackedBarChart.md), [HorizontalBarChart](./charts/HorizontalBarChart.md), [DonutChart](./charts/DonutChart.md), [GaugeChart](./charts/GaugeChart.md), [Sparkline](./charts/Sparkline.md) | `charts/` | Zero-dep Pure SVG, `ResizeObserver`, `tabular-nums`, 4-State UI |
| `guards/` | [README.md](./guards/README.md) | [ProtectedRoute](./guards/ProtectedRoute.md), [RoleGuard](./guards/RoleGuard.md) | `guards/` | In-memory `session.store.ts`, role-union check, `/login` & `/403` |

---

## 3. Universal UX & Layout Test Assertions (Quick Check)
1. `document.documentElement.scrollWidth <= document.documentElement.clientWidth` at `360px`, `768px`, `1280px`.
2. Floor buttons & mobile inputs: `boundingBox().height >= 48`.
3. Mobile `< 768px`: `table` has `hidden`; `header.md:hidden` & `nav.md:hidden` visible.
4. Modal `< 640px`: `div[role="dialog"]` has `rounded-t-3xl`, `.w-12.h-1.5.bg-slate-300`, `button[aria-label="Tutup"]`.
5. Submit in-flight: `disabled === true` and `aria-busy="true"`.
