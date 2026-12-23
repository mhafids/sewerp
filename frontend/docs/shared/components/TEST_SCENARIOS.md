# Master Test Scenarios Catalog (UX & Tata Letak — Positive & Negative)

## Daftar Isi
- [1. Cara Menggunakan Katalog Ini](#1-cara-menggunakan-katalog-ini)
- [2. Cross-Component Layout & Z-Index Scenarios](#2-cross-component-layout--z-index-scenarios)
- [3. Indeks Test Scenario Seluruh Komponen](#3-indeks-test-scenario-seluruh-komponen)

---

## 1. Cara Menggunakan Katalog Ini
Setiap komponen (atomic maupun setiap child component di dalam folder) memiliki **Test Scenarios Positif (`TS-*-POS-*`)** dan **Negatif (`TS-*-NEG-*`)** untuk memverifikasi UX, tata letak responsif (`360x800`, `768x1024`, `1280x800`), aksesibilitas, dan *guardrails*.

---

## 2. Cross-Component Layout & Z-Index Scenarios

| Scenario ID | Tipe | Viewport | Skenario (When) | Expected Layout & UX Result (Then) |
| :--- | :--- | :--- | :--- | :--- |
| `TS-XCOMP-POS-01` | Positive | `360x800` | `AppShell` + `MobileHeader` + `FloatingActionBar` + `MobileBottomNav` aktif bersamaan di `/orders/:id` | `MobileHeader` (`z-30`, `56px`) di top, `MobileBottomNav` (`z-30`, `64px`) di bottom, `FloatingActionBar` (`z-20`, `bottom-16`) tepat di atas nav tanpa menumpuk konten utama (`pb-36`). |
| `TS-XCOMP-POS-02` | Positive | `360x800` | `Modal` (`z-50`) terbuka lalu memicu `ToastItem` (`z-60`) | `ToastContainer` tampil di atas `Modal` (`z-60 > z-50`), tidak tertutup backdrop modal. |
| `TS-XCOMP-POS-03` | Positive | `1280x800` | `DataTable` + `DropdownMenu` (`z-40`) dibuka pada baris paling bawah | `DropdownMenu` muncul di atas sticky header (`z-40 > z-10`) dan tidak terpotong `overflow-hidden`. |
| `TS-XCOMP-NEG-01` | Negative | `360x800` | Konten di dalam `AdaptiveCard` memiliki Order Number + nama pelanggan 80 karakter tanpa spasi | Karena `min-w-0` dan `truncate`, `scrollWidth <= clientWidth` tetap terjaga (tidak ada horizontal scroll). |
| `TS-XCOMP-NEG-02` | Negative | `360x800` | `DatePicker` dibuka di dalam `AdaptiveSheetModal` | Tidak terjadi double-backdrop yang mengunci scroll permanen; menutup `DatePicker` tidak ikut menutup `Modal` induk. |

---

## 3. Indeks Test Scenario Seluruh Komponen

| Group / Component | Prefix ID | Lokasi Detail Skenario |
| :--- | :--- | :--- |
| **Button** | `TS-BTN-POS-*` / `TS-BTN-NEG-*` | [Button.md](./Button.md#9-test-scenarios--ux-tata-letak--accessibility) |
| **StatusBadge** | `TS-BDG-POS-*` / `TS-BDG-NEG-*` | [StatusBadge.md](./StatusBadge.md#9-test-scenarios--ux-tata-letak--accessibility) |
| **AdaptiveCard** | `TS-CRD-POS-*` / `TS-CRD-NEG-*` | [AdaptiveCard.md](./AdaptiveCard.md#9-test-scenarios--ux-tata-letak--accessibility) |
| **ShimmerSkeleton** | `TS-SKL-POS-*` / `TS-SKL-NEG-*` | [ShimmerSkeleton.md](./ShimmerSkeleton.md#9-test-scenarios--ux-tata-letak--accessibility) |
| **EmptyState** | `TS-EMP-POS-*` / `TS-EMP-NEG-*` | [EmptyState.md](./EmptyState.md#9-test-scenarios--ux-tata-letak--accessibility) |
| **GateStepper** | `TS-GTE-POS-*` / `TS-GTE-NEG-*` | [GateStepper.md](./GateStepper.md#9-test-scenarios--ux-tata-letak--accessibility) |
| **PrintLayout** | `TS-PRT-POS-*` / `TS-PRT-NEG-*` | [PrintLayout.md](./PrintLayout.md#9-test-scenarios--ux-tata-letak--accessibility) |
| **BarcodeScannerModal** | `TS-SCN-POS-*` / `TS-SCN-NEG-*` | [BarcodeScannerModal.md](./BarcodeScannerModal.md#9-test-scenarios--ux-tata-letak--accessibility) |
| **FileCaptureInput** | `TS-FIL-POS-*` / `TS-FIL-NEG-*` | [FileCaptureInput.md](./FileCaptureInput.md#9-test-scenarios--ux-tata-letak--accessibility) |
| **Typography** (`Heading`, `Text`, `CurrencyText`, `MonoCode`) | `TS-TYP-*` | [typography/README.md](./typography/README.md) & masing-masing child doc |
| **Input** (`TextInput`, `Select`, `Textarea`, `SearchInput`, `NumberStepper`, `Checkbox`, `RadioGroup`) | `TS-INP-*` | [input/README.md](./input/README.md) & masing-masing child doc |
| **Table** (`DataTable`, `TableHeader`, `TableBody`, `TablePagination`) | `TS-TBL-*` | [table/README.md](./table/README.md) & masing-masing child doc |
| **TabList** (`TabList`, `Tab`, `TabPanel`) | `TS-TAB-*` | [tablist/README.md](./tablist/README.md) & masing-masing child doc |
| **Dropdown** (`Dropdown`, `DropdownTrigger`, `DropdownMenu`, `DropdownItem`) | `TS-DRP-*` | [dropdown/README.md](./dropdown/README.md) & masing-masing child doc |
| **Modal** (`Modal`, `ModalHeader`, `ModalBody`, `ModalFooter`) | `TS-MDL-*` | [modal/README.md](./modal/README.md) & masing-masing child doc |
| **Calendar** (`Calendar`, `CalendarHeader`, `DatePicker`, `DateRangePicker`) | `TS-CAL-*` | [calendar/README.md](./calendar/README.md) & masing-masing child doc |
| **Time** (`TimePicker`, `DateTimePicker`, `TimeDisplay`) | `TS-TIM-*` | [time/README.md](./time/README.md) & masing-masing child doc |
| **Toast** (`ToastContainer`, `ToastItem`) | `TS-TST-*` | [toast/README.md](./toast/README.md) & masing-masing child doc |
| **Layout** (`AppShell`, `MobileHeader`, `MobileDrawer`, `MobileBottomNav`, `FloatingActionBar`, `DesktopSidebar`, `DesktopTopBar`, `NotificationDrawer`, `CommandPalette`) | `TS-LAY-*` | [layout/README.md](./layout/README.md) & masing-masing child doc |
| **Charts** (`LineChart`, `AreaChart`, `VerticalBarChart`, `GroupedVerticalBarChart`, `VerticalStackedBarChart`, `HorizontalBarChart`, `DonutChart`, `GaugeChart`, `Sparkline`, `Legends`) | `TS-CHT-*` | [charts/README.md](./charts/README.md) & masing-masing child doc |
| **Guards** (`ProtectedRoute`, `RoleGuard`) | `TS-GRD-*` | [guards/README.md](./guards/README.md) & masing-masing child doc |
