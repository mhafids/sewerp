# Layout-Component Mapping Guide
## SewERP Screen Layouts & Component Usage

---

## 📋 Overview

Dokumen ini memetakan setiap layar dalam SewERP dengan komponen Fluent UI yang digunakan. Gunakan sebagai referensi untuk memahami komponen mana yang dibutuhkan untuk setiap fitur.

**Source Layouts:** `docs/requirements/006-ui-ux-sitemap-wireframe.md`

---

## 🖥️ DESKTOP LAYOUTS (1440px)

### 1. Application Shell (`SCR-SHELL-DESKTOP`)

**Components Used:**

#### Topbar (Header Global)
- ✅ **[Button](./button-dark.md)** - Theme toggle (icon-only, 32×32px)
- ✅ **[Button](./button-dark.md)** - Notification button (icon-only, 32×32px)
- ✅ **[Badge](./badge-dark.md)** - Notification counter ("3" badge on notification icon)
- ✅ **[Avatar](./avatar-dark.md)** - User profile (28×28px, initials "BS")
- ✅ **[Menu](./menu-dark.md)** - Profile dropdown (triggered by avatar + chevron)
- ✅ **[Menu](./menu-dark.md)** - Notification dropdown (320px wide, 276px tall)
- ✅ **[Divider](./divider-dark.md)** - Separator in dropdown menus
- 🎨 **Material:** Acrylic surface (blur 60px, shadow-2)

**Code Reference:**
```html
<header class="topbar acrylic-surface">
  <!-- Logo area -->
  <div class="brand">SewERP</div>
  
  <!-- Right actions -->
  <fluent-button appearance="subtle" aria-label="Toggle theme">
    <svg width="20" height="20"><!-- WeatherSunny icon --></svg>
  </fluent-button>
  
  <fluent-button appearance="subtle" aria-label="Notifications">
    <svg width="20" height="20"><!-- Alert icon --></svg>
    <fluent-badge>3</fluent-badge>
  </fluent-button>
  
  <fluent-avatar name="Budi Santoso" initials="BS"></fluent-avatar>
</header>
```

---

#### Sidebar Navigation
- ✅ **[Button](./button-dark.md)** - Nav items (216×36px, with icons)
- ✅ **[Divider](./divider-dark.md)** - Section separator
- 🎨 **Material:** Acrylic surface (blur 60px, shadow-2)
- 🎨 **Icons:** Fluent UI System Icons 20px

**Code Reference:**
```html
<nav class="sidebar acrylic-surface">
  <ul class="nav-menu">
    <li class="nav-item active">
      <svg width="20" height="20"><!-- Home24Filled --></svg>
      <span>Dashboard</span>
    </li>
    <li class="nav-item">
      <svg width="20" height="20"><!-- ShoppingBag24Regular --></svg>
      <span>Pesanan (Orders)</span>
    </li>
    <!-- More items -->
  </ul>
</nav>
```

---

### 2. Dashboard (`SCR-DASH-OWNER` - Executive Command Center)

**Components Used:**

#### Header Section
- ✅ **[Select](./select-dark.md)** - Period filter ("30 Hari Terakhir", 184px wide)
- ✅ **[Button](./button-dark.md)** - Export actions

#### KPI Cards (4 cards)
- ✅ **[Card](./card-dark.md)** - Container (272×132px each, SOLID surface)
- ✅ **[Badge](./badge-dark.md)** - Trend indicators ("+14% vs bln lalu")
- ✅ **[Button](./button-dark.md)** - Card action links ("Cek Bottleneck", "Lihat Piutang")
- 📊 Typography: Title 3 (24px) for values, Caption 1 Strong (12px) for labels

**Code Reference:**
```html
<fluent-card class="kpi-card">
  <span class="kpi-label">OMSET BULAN INI</span>
  <span class="kpi-value">Rp 142.500.000</span>
  <fluent-badge appearance="success">+14% vs bln lalu</fluent-badge>
</fluent-card>
```

---

#### Funnel Pipeline
- ✅ **[Card](./card-dark.md)** - Container (1136×104px, SOLID)
- ✅ **[Badge](./badge-dark.md)** - Stage badges (5 stages with status colors)
- ✅ **[Progress](./progress-dark.md)** - Optional bar between stages
- 🎨 Icons: ArrowRight24Regular between stages

**Code Reference:**
```html
<fluent-card class="funnel-pipeline">
  <h3>PERJALANAN PRODUKSI (FUNNEL PIPELINE)</h3>
  <div class="stages">
    <fluent-badge>Draft: 3</fluent-badge>
    <svg width="16" height="16"><!-- ArrowRight --></svg>
    <fluent-badge>Menunggu DP: 4</fluent-badge>
    <!-- More stages -->
  </div>
</fluent-card>
```

---

#### Pesanan Mendesak & Aktivitas
- ✅ **[Card](./card-dark.md)** - 2 cards side by side (664×200px, 448×200px)
- ✅ **[Progress](./progress-dark.md)** - Task progress bars (75%, 50%)
- ✅ **[Badge](./badge-dark.md)** - "MENDESAK" warning badge

---

#### Tren Chart
- ✅ **[Card](./card-dark.md)** - Container (1136×208px, SOLID)
- 📊 Chart.js (external library)
- ✅ **[Skeleton](./skeleton-dark.md)** - Loading state for chart

---

### 3. Order List (`SCR-ORD-LIST` - Katalog Manajemen Pesanan)

**Components Used:**

#### Header
- ✅ **[Button](./button-dark.md)** - "+ Buat Pesanan Baru" (primary, 184×32px)

#### Tab Filter
- ✅ **[Tabs](./tabs-dark.md)** - Status tabs ("Semua (24)", "Menunggu DP (4)", etc.)
- ✅ **[Badge](./badge-dark.md)** - Count badges in tab labels

**Code Reference:**
```html
<fluent-tabs>
  <fluent-tab>Semua <fluent-badge>24</fluent-badge></fluent-tab>
  <fluent-tab>Menunggu DP <fluent-badge>4</fluent-badge></fluent-tab>
  <fluent-tab>Dalam Produksi <fluent-badge>12</fluent-badge></fluent-tab>
</fluent-tabs>
```

---

#### Toolbar
- ✅ **[Text Field](./text-field-dark.md)** - Search ("Cari no order / pelanggan...", 400px)
- ✅ **[Select](./select-dark.md)** - Filter deadline (180px)
- ✅ **[Select](./select-dark.md)** - Sort options ("Urutkan: Terdekat", 180px)
- 🎨 Icons: Search24Regular

---

#### Data Table
- ⏳ **Data Grid** (not yet documented) - Main table
- ✅ **[Card](./card-dark.md)** - Table container (1136px wide, SOLID)
- ✅ **[Badge](./badge-dark.md)** - Status column (PRODUKSI, MENUNGGU DP, SIAP KIRIM)
- ✅ **[Badge](./badge-dark.md)** - Payment status (DP 50%, LUNAS, BELUM BAYAR)
- ✅ **[Button](./button-dark.md)** - Action buttons ("Detail", "Kirim")
- ✅ **[Avatar](./avatar-dark.md)** - Customer avatar (optional)
- ✅ **[Skeleton](./skeleton-dark.md)** - Loading state for table rows

**Code Reference:**
```html
<fluent-card class="data-table">
  <table>
    <thead>
      <tr>
        <th>No. Order</th>
        <th>Pelanggan</th>
        <th>Qty</th>
        <th>Deadline</th>
        <th>Status</th>
        <th>Bayar</th>
        <th>Aksi</th>
      </tr>
    </thead>
    <tbody>
      <tr>
        <td>#1ZTI8TUUYR</td>
        <td>CV Maju Garment</td>
        <td>60 Pcs</td>
        <td>25 Nov 2026</td>
        <td><fluent-badge>PRODUKSI</fluent-badge></td>
        <td><fluent-badge>DP 50%</fluent-badge></td>
        <td><fluent-button size="small">Detail</fluent-button></td>
      </tr>
    </tbody>
  </table>
</fluent-card>
```

---

### 4. Order Detail (`SCR-ORD-DETAIL` - Pusat Kendali Pesanan)

**Components Used:**

#### Header
- ✅ **[Breadcrumb](./breadcrumb-dark.md)** - Navigation trail ("Dashboard > Orders > #1ZTI8TUUYR")
- ✅ **[Button](./button-dark.md)** - Secondary actions ("Cetak SPK", "Cetak Invoice", "Salin WA")
- 🎨 Icons: Print24Regular, Receipt24Regular, Chat24Regular

---

#### Status Stepper
- ✅ **[Card](./card-dark.md)** - Stepper container (1136×64px, SOLID)
- ✅ **[Progress](./progress-dark.md)** - Progress indicator (optional)
- 🎨 Custom stepper component (not standard Fluent)
- 🎨 Icons: CheckmarkCircle12Filled, Circle12Filled, Circle12Regular

**Code Reference:**
```html
<fluent-card class="status-stepper">
  <div class="step completed">
    <svg width="12" height="12"><!-- CheckmarkCircle12Filled --></svg>
    <span>1. Konfirmasi</span>
  </div>
  <div class="step completed">
    <svg width="12" height="12"><!-- CheckmarkCircle12Filled --></svg>
    <span>2. Desain ACC</span>
  </div>
  <div class="step active">
    <svg width="12" height="12"><!-- Circle12Filled --></svg>
    <span>4. Produksi</span>
  </div>
  <!-- More steps -->
</fluent-card>
```

---

#### Widget Grid (4 widgets)

**OrderItemsWidget:**
- ✅ **[Card](./card-dark.md)** - Container (664×192px)
- ✅ **[Badge](./badge-dark.md)** - Design approval status
- ✅ **[Button](./button-dark.md)** - "Cetak Lembar SPK Pabrik"
- 🎨 Icons: DocumentPdf24Regular

**OrderBillingWidget:**
- ✅ **[Card](./card-dark.md)** - Container (448×192px)
- ✅ **[Badge](./badge-dark.md)** - Payment status ("DP LUNAS 50%")
- ✅ **[Button](./button-dark.md)** - "+ Catat Pelunasan" (primary)
- 📊 Monospace font for financial numbers

**OrderProductionWidget:**
- ✅ **[Card](./card-dark.md)** - Container (664×184px)
- ✅ **[Progress](./progress-dark.md)** - Production progress (35/60 Pcs, 58%)
- ✅ **[Badge](./badge-dark.md)** - Stage badge ("JAHIT (SEWING)")

**OrderFulfillmentWidget:**
- ✅ **[Card](./card-dark.md)** - Container (448×184px)
- ✅ **[Badge](./badge-dark.md)** - Ready status
- 🎨 Icons: CheckmarkCircle12Filled, DismissCircle12Filled for checklist

---

## 📱 MOBILE LAYOUTS (390px)

### 1. Mobile Header (`MobileHeader` - Sticky Top)

**Components Used:**
- ✅ **[Button](./button-dark.md)** - Hamburger menu (40×40px icon-only)
- ✅ **[Badge](./badge-dark.md)** - Role badge ("PROD", 12px caption)
- ✅ **[Button](./button-dark.md)** - Scan camera (40×40px)
- ✅ **[Avatar](./avatar-dark.md)** - User avatar (36×36px)
- 🎨 **Material:** Acrylic surface (height 56px)
- 🎨 **Icons:** Navigation24Regular, Camera24Regular

**Code Reference:**
```html
<header class="mobile-header acrylic-surface">
  <fluent-button appearance="subtle" aria-label="Menu">
    <svg width="20" height="20"><!-- Navigation24Regular --></svg>
  </fluent-button>
  
  <div class="brand">
    <span>SewERP</span>
    <fluent-badge>PROD</fluent-badge>
  </div>
  
  <fluent-button appearance="subtle" aria-label="Scan barcode">
    <svg width="20" height="20"><!-- Camera24Regular --></svg>
  </fluent-button>
  
  <fluent-avatar name="Joko" initials="J"></fluent-avatar>
</header>
```

---

### 2. Floor Taskboard (`SCR-PROD-MY` - Tugas Operator Lantai Pabrik)

**Components Used:**

#### Scan Banner
- ✅ **[Button](./button-dark.md)** - Scan button (358×52px, full width, 48px min height)
- 🎨 Icons: QrCode24Regular
- 🎨 Style: Matcha tint background (#E8F5EC)

---

#### Active Task Card
- ✅ **[Card](./card-dark.md)** - Task container (358×380px, SOLID)
- ✅ **[Badge](./badge-dark.md)** - Stage badge ("JAHIT (SEWING)")
- ✅ **[Progress](./progress-dark.md)** - Task progress (35/60, 58%)
- ✅ **[Button](./button-dark.md)** - 3 action buttons (358×48px each, 8px gap)
  - Primary: "+ CATAT PROGRES CEPAT"
  - Warning: "LAPOR KENDALA MESIN/BAHAN"
  - Success: "SELESAIKAN SEMUA & KIRIM KE QC"
- 📊 Typography: Display (32px) for large counters
- 🎨 Icons: Add24Regular, Warning24Regular, CheckmarkCircle24Regular

**Code Reference:**
```html
<fluent-card class="task-card">
  <h2>SPK #1ZTI8TUUYR - Item 1</h2>
  <h1>Kaos Polo Bordir Lacoste Navy</h1>
  <p>Target: 60 Pcs (S:10, M:25, L:20, XL:5)</p>
  
  <fluent-badge>JAHIT (SEWING)</fluent-badge>
  <span class="progress-text">35 / 60 Selesai (58%)</span>
  <fluent-progress value="58" max="100"></fluent-progress>
  
  <div class="actions">
    <fluent-button appearance="primary" style="height: 48px; width: 100%;">
      <svg slot="start"><!-- Add icon --></svg>
      + CATAT PROGRES CEPAT
    </fluent-button>
    
    <fluent-button appearance="outline" style="height: 48px; width: 100%; margin-top: 8px;">
      <svg slot="start"><!-- Warning icon --></svg>
      LAPOR KENDALA MESIN/BAHAN
    </fluent-button>
    
    <fluent-button appearance="primary" style="height: 48px; width: 100%; margin-top: 8px;">
      <svg slot="start"><!-- Checkmark icon --></svg>
      SELESAIKAN SEMUA & KIRIM KE QC
    </fluent-button>
  </div>
</fluent-card>
```

---

#### Queue Cards
- ✅ **[Card](./card-dark.md)** - Queue item (358×76px, compact)
- ✅ **[Badge](./badge-dark.md)** - Status indicator

---

### 3. QC Check (`SCR-QC-FORM` - Inspeksi Mutu Sentuh)

**Components Used:**

#### Inspection Card
- ✅ **[Card](./card-dark.md)** - Main container (358px wide, SOLID)
- ✅ **[Badge](./badge-dark.md)** - QC badge (Sakura color #F48FB1)

#### Counter Boxes (2 side by side)
- ✅ **[Card](./card-dark.md)** - 2 counter cards (159×88px each, 8px gap)
  - Pass counter: Success background (#E8F7EE)
  - Defect counter: Danger background (#FDECEA)
- 📊 Typography: Display (32px) for large numbers
- 🎨 Style: High contrast (WCAG AAA 7:1+)

**Code Reference:**
```html
<fluent-card class="qc-inspection">
  <fluent-badge class="badge-qc">INSPEKSI KUALITAS (QC)</fluent-badge>
  <h2>SPK #1ZTI8TUUYR - Kaos Polo Bordir</h2>
  <p>Total Batch: 60 Pcs</p>
  
  <div class="counters">
    <fluent-card class="counter pass">
      <span class="label">Jumlah Lolos (Pass)</span>
      <span class="value">58 Pcs</span>
    </fluent-card>
    
    <fluent-card class="counter defect">
      <span class="label">Jumlah Cacat</span>
      <span class="value">2 Pcs</span>
    </fluent-card>
  </div>
</fluent-card>
```

---

#### Defect Details
- ✅ **[Text Area](./text-area-dark.md)** - Defect notes
- ✅ **[Button](./button-dark.md)** - "+ Tambah Foto" (48×48px)
- 🎨 Placeholder: Image thumbnail (96×96px)
- 🎨 Icons: Camera24Regular

---

#### Submit Button
- ✅ **[Button](./button-dark.md)** - Validation button (326×52px, primary Sakura)
- 🎨 Icons: CheckmarkCircle24Regular
- 📊 Text: Body 2 (16px), SemiBold, uppercase

---

### 4. Mobile Bottom Nav (`MobileBottomNav` - Sticky Bottom)

**Components Used:**
- ✅ **[Tabs](./tabs-dark.md)** - 4 navigation tabs (custom styled)
- 🎨 **Material:** Acrylic surface (height 64px, shadow-2)
- 🎨 **Icons:** Fluent UI System Icons 20px
  - Tugas: ClipboardTaskListLtr24Filled (active) / Regular
  - Antrean: Clock24Regular
  - QC: ShieldCheckmark24Regular
  - Riwayat: History24Regular
- 📊 Typography: Caption 1 Strong (12px)
- 🎨 Active indicator: 3×16px pill, radius 999px, Matcha color

**Code Reference:**
```html
<nav class="mobile-bottom-nav acrylic-surface">
  <fluent-button class="nav-tab active" aria-label="Tugas">
    <svg width="20" height="20"><!-- ClipboardTaskListLtr24Filled --></svg>
    <span>Tugas</span>
  </fluent-button>
  
  <fluent-button class="nav-tab" aria-label="Antrean">
    <svg width="20" height="20"><!-- Clock24Regular --></svg>
    <span>Antrean</span>
  </fluent-button>
  
  <fluent-button class="nav-tab" aria-label="QC">
    <svg width="20" height="20"><!-- ShieldCheckmark24Regular --></svg>
    <span>QC</span>
  </fluent-button>
  
  <fluent-button class="nav-tab" aria-label="Riwayat">
    <svg width="20" height="20"><!-- History24Regular --></svg>
    <span>Riwayat</span>
  </fluent-button>
</nav>
```

---

## 🎨 Material Usage Summary

### Acrylic Surfaces (Navigation & Transient)
- ✅ Topbar (Desktop)
- ✅ Sidebar (Desktop)
- ✅ Mobile Header
- ✅ Mobile Bottom Nav
- ✅ Dropdown menus
- ✅ Dialog/Modal backdrop
- ✅ Tooltip (subtle)

### Solid Surfaces (Content & Data)
- ✅ KPI Cards
- ✅ Order Cards
- ✅ Task Cards
- ✅ Data Tables
- ✅ Form Containers
- ✅ Widget Panels
- ✅ Counter Cards
- ✅ Chart Containers

---

## 📊 Component Usage Frequency

### Most Used (Every Screen)
1. **Button** - 50+ instances across all screens
2. **Card** - 30+ instances (containers, widgets, items)
3. **Badge** - 25+ instances (status, counts, labels)
4. **Icons** - 100+ instances (navigation, actions, status)

### Frequently Used
5. **Progress** - 10+ instances (task progress, completion)
6. **Avatar** - 8+ instances (user identity)
7. **Tabs** - 5+ instances (content organization)
8. **Menu** - 5+ instances (dropdowns, context menus)

### Occasionally Used
9. **Select** - 4+ instances (filters, dropdowns)
10. **Text Field** - 4+ instances (search, input)
11. **Checkbox** - QC checklist
12. **Switch** - Settings toggle
13. **Slider** - Filters (optional)
14. **Breadcrumb** - Detail pages
15. **Divider** - Section separators
16. **Tooltip** - Help hints
17. **Skeleton** - Loading states
18. **Spinner** - Page loads
19. **Text Area** - Notes, descriptions
20. **Accordion** - FAQ, settings (optional)

---

## 🔗 Quick Reference by Screen

### Desktop
| Screen | Primary Components |
|--------|-------------------|
| **Dashboard** | Card, Badge, Progress, Button, Select, Skeleton |
| **Order List** | Tabs, Badge, Text Field, Select, Button, Card, Skeleton |
| **Order Detail** | Breadcrumb, Card, Badge, Progress, Button |

### Mobile
| Screen | Primary Components |
|--------|-------------------|
| **Floor Taskboard** | Card, Badge, Progress, Button (48px) |
| **QC Check** | Card, Badge, Button (48px), Text Area |
| **Bottom Nav** | Tabs (custom), Avatar |

---

## 📋 Implementation Checklist

Saat membangun setiap screen, pastikan:

- [ ] Gunakan komponen dari dokumentasi (bukan custom)
- [ ] Follow exact color tokens dari DESIGN-TOKENS.md
- [ ] Desktop buttons: 32px height
- [ ] Mobile buttons: 48px height minimum
- [ ] Acrylic ONLY untuk nav & transient surfaces
- [ ] Solid surfaces untuk tables, forms, cards
- [ ] Icons dari Fluent UI System Icons
- [ ] Typography: Plus Jakarta Sans
- [ ] Loading states: Skeleton untuk konten, Spinner untuk actions
- [ ] Accessibility: ARIA labels, keyboard nav, WCAG AA/AAA

---

## 🚀 Getting Started

### Build Desktop Dashboard:
```bash
# 1. Read layout spec
open docs/requirements/006-ui-ux-sitemap-wireframe.md

# 2. Get component docs
open docs/design/components/card-dark.md
open docs/design/components/badge-dark.md
open docs/design/components/progress-dark.md

# 3. Get design tokens
open docs/design/components/DESIGN-TOKENS.md

# 4. Build with examples from docs
# Copy-paste HTML/CSS from component docs
```

### Build Mobile Taskboard:
```bash
# 1. Read mobile spec
open docs/requirements/013-mobile-ui-ux-specification-and-testing.md

# 2. Get mobile-optimized components
open docs/design/components/button-light.md  # Check mobile section
open docs/design/components/card-light.md     # 48px touch targets
open docs/design/components/progress-light.md

# 3. Build mobile-first
# All buttons: height 48px, spacing 8px
```

---

## 📚 Related Documentation

- [Screen Wireframes](../../../docs/requirements/006-ui-ux-sitemap-wireframe.md)
- [Mobile Specification](../../../docs/requirements/013-mobile-ui-ux-specification-and-testing.md)
- [Design System](../../../docs/design.md)
- [Components Index](./COMPONENTS-INDEX.md)
- [Design Tokens](./DESIGN-TOKENS.md)

---

*Layout-Component Mapping | SewERP Design System | Last updated: December 2026*
