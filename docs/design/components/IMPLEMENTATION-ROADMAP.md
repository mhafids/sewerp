# Implementation Roadmap
## Step-by-Step Guide to Building SewERP UI

---

## 📋 Overview

Dokumen ini memberikan roadmap praktis untuk mengimplementasikan SewERP UI menggunakan Fluent UI Web Components dan design system yang sudah didokumentasikan.

**Estimated Timeline:** 4-6 weeks untuk 1 developer full-time

---

## 🎯 Prerequisites

### Skills Required
- ✅ HTML5, CSS3, JavaScript (ES6+)
- ✅ Web Components / Shadow DOM basics
- ✅ Responsive design (mobile-first)
- ✅ Git version control
- ⭐ TypeScript (nice to have)
- ⭐ Build tools (Vite/Webpack) familiarity

### Environment Setup
```bash
# Node.js 18+ required
node --version  # Should be v18 or higher

# Install project dependencies
npm install

# Install Fluent UI Web Components
npm install @fluentui/web-components
```

---

## 📅 Phase-by-Phase Implementation

---

## 🏗️ PHASE 1: Foundation Setup (Week 1)

### Day 1: Project Structure

**Goal:** Set up project scaffolding and design tokens

**Tasks:**
```bash
# 1. Create directory structure
mkdir -p src/{styles,scripts,components,assets/{fonts,icons}}

# 2. Download Plus Jakarta Sans
# From: https://fonts.google.com/specimen/Plus+Jakarta+Sans
# Place in: src/assets/fonts/
# Files needed: PlusJakartaSans-Regular.woff2 (400)
#               PlusJakartaSans-Medium.woff2 (500)
#               PlusJakartaSans-SemiBold.woff2 (600)

# 3. Create base files
touch src/styles/design-tokens.css
touch src/styles/global.css
touch src/styles/fonts.css
touch src/scripts/main.js
touch src/scripts/theme.js
```

**Deliverables:**
- ✅ `design-tokens.css` - All tokens from DESIGN-TOKENS.md
- ✅ `fonts.css` - Plus Jakarta Sans @font-face declarations
- ✅ `global.css` - Reset, base styles, utility classes
- ✅ `theme.js` - Dark/light mode toggle logic

**Reference:**
- [DESIGN-TOKENS.md](./DESIGN-TOKENS.md)
- [TYPOGRAPHY.md](./TYPOGRAPHY.md)
- [GETTING-STARTED.md](./GETTING-STARTED.md)

**Time:** 4-6 hours

---

### Day 2-3: Component Registration & Base Layout

**Goal:** Register Fluent components and build application shell

**Tasks:**

1. **Register Components** (`src/scripts/main.js`)
```javascript
import { 
  provideFluentDesignSystem,
  fluentButton,
  fluentTextField,
  fluentCheckbox,
  fluentSwitch,
  fluentBadge,
  fluentCard,
  fluentTabs,
  fluentTab,
  fluentTabPanel,
  fluentMenu,
  fluentMenuItem
} from '@fluentui/web-components';

provideFluentDesignSystem()
  .register(
    fluentButton(),
    fluentTextField(),
    fluentCheckbox(),
    fluentSwitch(),
    fluentBadge(),
    fluentCard(),
    fluentTabs(),
    fluentTab(),
    fluentTabPanel(),
    fluentMenu(),
    fluentMenuItem()
  );
```

2. **Build Application Shell**
```html
<!-- Desktop: Topbar + Sidebar + Content -->
<div class="app-shell">
  <header class="topbar acrylic-surface"><!-- Topbar --></header>
  <nav class="sidebar acrylic-surface"><!-- Sidebar --></nav>
  <main class="content"><!-- Dynamic content --></main>
</div>
```

**Deliverables:**
- ✅ Topbar with theme toggle, notifications, profile
- ✅ Sidebar with navigation menu
- ✅ Acrylic material working (blur + noise + borders)
- ✅ Responsive layout (1440px desktop)

**Reference:**
- [LAYOUT-COMPONENT-MAPPING.md](./LAYOUT-COMPONENT-MAPPING.md) - Application Shell
- [ACRYLIC-MATERIAL.md](./ACRYLIC-MATERIAL.md)
- [button-dark.md](./button-dark.md)
- [avatar-dark.md](./avatar-dark.md)
- [menu-dark.md](./menu-dark.md)

**Time:** 12-16 hours

---

### Day 4-5: Theme System & Testing

**Goal:** Implement dark/light theme toggle and test foundation

**Tasks:**

1. **Theme Toggle** (`src/scripts/theme.js`)
```javascript
function initTheme() {
  const saved = localStorage.getItem('theme') || 'light';
  document.documentElement.setAttribute('data-theme', saved);
}

function toggleTheme() {
  const current = document.documentElement.getAttribute('data-theme');
  const next = current === 'dark' ? 'light' : 'dark';
  document.documentElement.setAttribute('data-theme', next);
  localStorage.setItem('theme', next);
}

initTheme();
```

2. **Testing Checklist:**
- [ ] Theme toggle works
- [ ] Font loads correctly (Plus Jakarta Sans)
- [ ] Acrylic blur visible
- [ ] Topbar sticky
- [ ] Sidebar navigation clickable
- [ ] Focus indicators visible (keyboard tab)
- [ ] Dark mode colors correct
- [ ] No console errors

**Deliverables:**
- ✅ Working theme system
- ✅ All foundation tests passing
- ✅ No layout shifts on theme change

**Time:** 8-12 hours

---

## 📊 PHASE 2: Dashboard (Week 2)

### Day 1-2: KPI Cards

**Goal:** Build 4 KPI cards with real data binding

**Components Needed:**
- Card (container)
- Badge (trend indicators)
- Button (action links)

**Tasks:**

1. **HTML Structure**
```html
<div class="kpi-grid">
  <fluent-card class="kpi-card">
    <span class="kpi-label">OMSET BULAN INI</span>
    <span class="kpi-value">Rp 142.500.000</span>
    <fluent-badge appearance="success">+14% vs bln lalu</fluent-badge>
  </fluent-card>
  <!-- 3 more cards -->
</div>
```

2. **JavaScript Data Binding**
```javascript
async function loadKPIData() {
  const response = await fetch('/api/dashboard/kpis');
  const data = await response.json();
  updateKPICards(data);
}
```

**Deliverables:**
- ✅ 4 KPI cards with correct styling
- ✅ Solid surfaces (NOT Acrylic)
- ✅ Monospace for financial numbers
- ✅ Responsive layout (4 columns, 272px each)
- ✅ Skeleton loading state

**Reference:**
- [card-dark.md](./card-dark.md)
- [badge-dark.md](./badge-dark.md)
- [skeleton-dark.md](./skeleton-dark.md)
- [LAYOUT-COMPONENT-MAPPING.md](./LAYOUT-COMPONENT-MAPPING.md) - Dashboard

**Time:** 12-16 hours

---

### Day 3: Funnel Pipeline & Progress Bars

**Goal:** Build production funnel with stage badges

**Components Needed:**
- Card (container)
- Badge (stage indicators)
- Progress (optional bars)

**Tasks:**
```html
<fluent-card class="funnel-pipeline">
  <h3>PERJALANAN PRODUKSI (FUNNEL PIPELINE)</h3>
  <div class="stages">
    <fluent-badge class="stage-draft">Draft: 3</fluent-badge>
    <svg class="arrow"><!-- ArrowRight --></svg>
    <fluent-badge class="stage-awaiting">Menunggu DP: 4</fluent-badge>
    <!-- More stages -->
  </div>
</fluent-card>
```

**Deliverables:**
- ✅ Funnel with 5 stages
- ✅ Correct status colors from design.md
- ✅ Responsive overflow (horizontal scroll on mobile)
- ✅ Icons: Fluent ArrowRight24Regular

**Time:** 6-8 hours

---

### Day 4-5: Chart Integration & Activity Feed

**Goal:** Add Chart.js trend chart and activity list

**Tasks:**

1. **Install Chart.js**
```bash
npm install chart.js
```

2. **Trend Chart**
```javascript
import Chart from 'chart.js/auto';

const ctx = document.getElementById('trend-chart');
const chart = new Chart(ctx, {
  type: 'line',
  data: { /* ... */ },
  options: { /* Matcha colors */ }
});
```

3. **Activity Feed**
- Simple card with list items
- Timestamps + descriptions
- Icons: Fluent System Icons

**Deliverables:**
- ✅ Working Chart.js with Matcha colors
- ✅ Activity feed with real-time updates (optional)
- ✅ Skeleton loading for chart

**Time:** 10-14 hours

---

## 📋 PHASE 3: Order Management (Week 3)

### Day 1-2: Order List with Tabs & Filters

**Goal:** Build order list screen with filtering

**Components Needed:**
- Tabs (status filters)
- Text Field (search)
- Select (dropdowns)
- Badge (counts)
- Button (actions)

**Tasks:**

1. **Tab Filters**
```html
<fluent-tabs>
  <fluent-tab>Semua <fluent-badge>24</fluent-badge></fluent-tab>
  <fluent-tab>Menunggu DP <fluent-badge>4</fluent-badge></fluent-tab>
  <!-- More tabs -->
</fluent-tabs>
```

2. **Search & Filters**
```html
<div class="toolbar">
  <fluent-text-field placeholder="Cari no order / pelanggan...">
    <svg slot="start"><!-- Search icon --></svg>
  </fluent-text-field>
  <fluent-select><!-- Filter options --></fluent-select>
</div>
```

**Deliverables:**
- ✅ Tab navigation with badge counts
- ✅ Search input (debounced)
- ✅ Filter dropdowns
- ✅ Tab state persistence (localStorage)

**Reference:**
- [tabs-dark.md](./tabs-dark.md)
- [text-field-dark.md](./text-field-dark.md)
- [select-dark.md](./select-dark.md)

**Time:** 12-16 hours

---

### Day 3-4: Data Table

**Goal:** Build order table with status badges

**Tasks:**

1. **Table Structure**
```html
<fluent-card class="data-table">
  <table>
    <thead>
      <tr>
        <th>No. Order</th>
        <th>Pelanggan</th>
        <th>Status</th>
        <th>Aksi</th>
      </tr>
    </thead>
    <tbody id="order-table-body">
      <!-- Dynamic rows -->
    </tbody>
  </table>
</fluent-card>
```

2. **Dynamic Rows with JavaScript**
```javascript
function renderOrderRow(order) {
  return `
    <tr>
      <td>${order.id}</td>
      <td>${order.customer}</td>
      <td><fluent-badge>${order.status}</fluent-badge></td>
      <td><fluent-button size="small">Detail</fluent-button></td>
    </tr>
  `;
}
```

**Deliverables:**
- ✅ Sortable columns
- ✅ Status badges with correct colors
- ✅ Row actions (detail, edit)
- ✅ Pagination (10 rows per page)
- ✅ Skeleton loading for rows
- ✅ Empty state

**Time:** 14-18 hours

---

### Day 5: Order Detail Page

**Goal:** Build order detail with widgets

**Components Needed:**
- Breadcrumb (navigation)
- Card (widgets)
- Badge (status)
- Progress (production)
- Button (actions)

**Tasks:**

1. **Header with Breadcrumb**
```html
<fluent-breadcrumb>
  <fluent-breadcrumb-item href="#/dashboard">Dashboard</fluent-breadcrumb-item>
  <fluent-breadcrumb-item href="#/orders">Orders</fluent-breadcrumb-item>
  <fluent-breadcrumb-item>Order #1ZTI8TUUYR</fluent-breadcrumb-item>
</fluent-breadcrumb>
```

2. **Widget Grid (2×2)**
- OrderItemsWidget
- OrderBillingWidget
- OrderProductionWidget
- OrderFulfillmentWidget

**Deliverables:**
- ✅ Breadcrumb navigation
- ✅ 4 widgets with real data
- ✅ Status stepper (custom component)
- ✅ Action buttons

**Reference:**
- [breadcrumb-dark.md](./breadcrumb-dark.md)
- [LAYOUT-COMPONENT-MAPPING.md](./LAYOUT-COMPONENT-MAPPING.md) - Order Detail

**Time:** 10-12 hours

---

## 📱 PHASE 4: Mobile Views (Week 4)

### Day 1-2: Mobile Shell

**Goal:** Build mobile header and bottom navigation

**Components Needed:**
- Button (hamburger, scan, tabs)
- Avatar (user)
- Badge (role)

**Tasks:**

1. **Mobile Header**
```html
<header class="mobile-header acrylic-surface">
  <fluent-button appearance="subtle"><!-- Hamburger --></fluent-button>
  <div class="brand">SewERP <fluent-badge>PROD</fluent-badge></div>
  <fluent-button appearance="subtle"><!-- Camera --></fluent-button>
  <fluent-avatar initials="J"></fluent-avatar>
</header>
```

2. **Bottom Navigation**
```html
<nav class="mobile-bottom-nav acrylic-surface">
  <fluent-button class="nav-tab active"><!-- Icon + Label --></fluent-button>
  <!-- 3 more tabs -->
</nav>
```

**Deliverables:**
- ✅ Mobile header (56px height)
- ✅ Bottom nav (64px height)
- ✅ Tab switching
- ✅ Safe area padding (iOS notch)

**Reference:**
- [LAYOUT-COMPONENT-MAPPING.md](./LAYOUT-COMPONENT-MAPPING.md) - Mobile Header

**Time:** 10-12 hours

---

### Day 3-4: Floor Taskboard

**Goal:** Build production floor task view

**Components Needed:**
- Card (task container)
- Badge (stage)
- Progress (completion)
- Button (3 actions - 48px height)

**Tasks:**

1. **Scan Banner**
```html
<fluent-button class="scan-banner" style="height: 52px; width: 100%;">
  <svg slot="start"><!-- QrCode icon --></svg>
  Scan Barcode SPK Lembar Kerja Fisik
</fluent-button>
```

2. **Task Card**
```html
<fluent-card class="task-card">
  <h2>SPK #1ZTI8TUUYR</h2>
  <h1>Kaos Polo Bordir Lacoste Navy</h1>
  <fluent-progress value="58"></fluent-progress>
  
  <div class="actions">
    <fluent-button style="height: 48px; width: 100%;">CATAT PROGRES</fluent-button>
    <fluent-button style="height: 48px; width: 100%; margin-top: 8px;">LAPOR KENDALA</fluent-button>
    <fluent-button style="height: 48px; width: 100%; margin-top: 8px;">SELESAIKAN</fluent-button>
  </div>
</fluent-card>
```

**Deliverables:**
- ✅ Scan banner functional
- ✅ Active task card
- ✅ 3 action buttons (48px, 8px spacing)
- ✅ Queue cards
- ✅ Pull-to-refresh (optional)

**Time:** 12-16 hours

---

### Day 5: QC Check Form

**Goal:** Build QC inspection form

**Components Needed:**
- Card (containers)
- Badge (QC badge)
- Button (submit - 52px)
- Text Area (notes)

**Tasks:**

1. **Counter Cards**
```html
<div class="counters">
  <fluent-card class="counter pass">
    <span class="value" style="font-size: 32px;">58 Pcs</span>
  </fluent-card>
  <fluent-card class="counter defect">
    <span class="value" style="font-size: 32px;">2 Pcs</span>
  </fluent-card>
</div>
```

2. **Photo Upload**
```html
<fluent-button style="height: 48px;">
  <svg slot="start"><!-- Camera --></svg>
  + Tambah Foto
</fluent-button>
```

**Deliverables:**
- ✅ Counter cards (high contrast AAA)
- ✅ Defect notes (text area)
- ✅ Photo upload
- ✅ Submit button (Sakura color)

**Reference:**
- [text-area-dark.md](./text-area-dark.md)
- [LAYOUT-COMPONENT-MAPPING.md](./LAYOUT-COMPONENT-MAPPING.md) - QC Check

**Time:** 10-12 hours

---

## ✅ PHASE 5: Polish & Testing (Week 5-6)

### Week 5: Refinement

**Day 1-2: Loading States**
- Add skeleton loaders to all data-loading components
- Add spinners to async button actions
- Handle error states

**Day 3-4: Accessibility Audit**
- Run axe DevTools on all pages
- Fix WCAG AA/AAA issues
- Test keyboard navigation
- Add missing ARIA labels

**Day 5: Responsive Testing**
- Test 1440px desktop
- Test 390px mobile
- Test tablet sizes (768px, 1024px)
- Fix any layout breaks

---

### Week 6: Final Testing & Optimization

**Day 1-2: Cross-Browser Testing**
- Chrome 90+
- Firefox 88+
- Safari 15+
- Edge 90+
- Mobile browsers (iOS Safari, Chrome Android)

**Day 3-4: Performance Optimization**
- Optimize font loading
- Lazy load components
- Code splitting
- Image optimization
- Bundle size analysis

**Day 5: Documentation & Handoff**
- Write implementation notes
- Document known issues
- Create deployment guide
- Team demo

---

## 📊 Progress Tracking

### Checklist Template

```markdown
## Phase 1: Foundation ✅
- [x] Project setup
- [x] Design tokens
- [x] Font loading
- [x] Application shell
- [x] Theme system

## Phase 2: Dashboard ⏳
- [ ] KPI cards
- [ ] Funnel pipeline
- [ ] Charts
- [ ] Activity feed

## Phase 3: Order Management ⏳
- [ ] Order list
- [ ] Filters & search
- [ ] Data table
- [ ] Order detail

## Phase 4: Mobile Views ⏳
- [ ] Mobile shell
- [ ] Floor taskboard
- [ ] QC check form

## Phase 5: Polish ⏳
- [ ] Loading states
- [ ] Accessibility
- [ ] Testing
- [ ] Optimization
```

---

## 🚨 Common Pitfalls & Solutions

### Issue: Acrylic not blurring
**Solution:** Check browser support for `backdrop-filter`
```css
@supports (backdrop-filter: blur(60px)) {
  .acrylic-surface {
    backdrop-filter: blur(60px);
  }
}
```

### Issue: Plus Jakarta Sans not loading
**Solution:** Check font paths and CORS headers
```html
<link rel="preload" href="/fonts/PlusJakartaSans-Regular.woff2" as="font" type="font/woff2" crossorigin>
```

### Issue: Mobile buttons too small
**Solution:** Enforce 48px minimum
```css
@media (max-width: 768px) {
  fluent-button {
    min-height: 48px !important;
  }
}
```

### Issue: Theme toggle not persisting
**Solution:** Use localStorage
```javascript
localStorage.setItem('theme', theme);
```

---

## 📚 Resources

### Documentation
- [Getting Started](./GETTING-STARTED.md)
- [Design Tokens](./DESIGN-TOKENS.md)
- [Layout Mapping](./LAYOUT-COMPONENT-MAPPING.md)
- [Components Index](./COMPONENTS-INDEX.md)

### Tools
- [Fluent UI Storybook](https://storybooks.fluentui.dev/web-components/)
- [Chrome DevTools](https://developers.google.com/web/tools/chrome-devtools)
- [axe DevTools](https://www.deque.com/axe/devtools/)

---

## 🎯 Success Criteria

### By End of Week 4:
- ✅ All desktop screens functional
- ✅ All mobile screens functional
- ✅ Theme toggle works
- ✅ All essential components integrated

### By End of Week 6:
- ✅ WCAG AA compliant
- ✅ Works on all target browsers
- ✅ 60 FPS performance
- ✅ No console errors
- ✅ Ready for staging deployment

---

*Implementation Roadmap | 4-6 Week Timeline | Last updated: December 2026*
