# SewERP — Frontend Design System & UI/UX Specification (Fluent UI Acrylic · Matcha & Sakura)

> **Document Role**: Authoritative Frontend Design & Implementation Blueprint for SolidJS + TailwindCSS.  
> **Target Audience**: Small / Fast / Cost-Effective AI Coding Models & Frontend Engineers.  
> **Design Posture**: **Mobile-First (`360px–430px` default)** → Tablet (`≥ 768px`) → Desktop Command Center (`≥ 1024px`).  
> **Visual Language**: **Microsoft Fluent 2 Acrylic** (Light Mode MVP) with **Matcha Primary** & **Sakura Secondary**.  
> **Stack**: SolidJS `1.8+` · `@solidjs/router` `0.13+` · TailwindCSS `3.4+` · `lucide-solid` `0.394+` · TypeScript `5.4+` (`strict: true`).  
> **Cross-References**: `docs/requirements/001-SRS.md` through `013-mobile-ui-ux-specification-and-testing.md`, `004a-order-number-spec.md`, `005-api-contract.md`.

---

## 1. AI Model Execution Contract (`MUST` / `NEVER` Rules)

Read this section first. Follow every rule literally.

### 1.1 SolidJS Syntax Rules (Zero React Idioms)
- **MUST** use `class="..."` (NOT `className="..."`).
- **MUST** use `<Show when={...}>` and `<For each={...}>` (NOT `.map()` for JSX lists).
- **MUST** access props as `props.foo` (NEVER destructure `const { foo } = props` — it breaks SolidJS reactivity).
- **MUST** use `onInput={(e) => setVal(e.currentTarget.value)}` for text/number inputs so state updates on every keystroke.
- **MUST** import icons from `lucide-solid` only.

### 1.2 Mobile-First & Layout Rules
- **MUST** write base Tailwind classes for **Mobile (`360px–430px`)** first, then add `sm:` (`640px`), `md:` (`768px`), `lg:` (`1024px`), `xl:` (`1280px`).
- **MUST** guarantee **Zero Horizontal Scroll** (`document.documentElement.scrollWidth <= document.documentElement.clientWidth`) at `360px`, `390px`, `412px`, `768px`, and `1280px`.
- **MUST** put `overflow-x-hidden` on the root app wrapper and `min-w-0` on flex/grid children containing text or numbers.
- **NEVER** render a multi-column `<table>` on mobile (`< 768px`). Every `<table>` **MUST** have `hidden md:table`, paired with a `md:hidden` list of `AdaptiveCard` items.

### 1.3 Numeric, Currency & Code Formatting Rules
- **MUST** format all IDR money (`BIGINT` integer, no decimals) using `formatRupiah(amount)` (e.g., `Rp 2.550.000`) with `font-mono tabular-nums`.
- **MUST** render 10-character Base-36 Order Numbers and SPK Numbers (`[0-9A-Z]{10}`, e.g., `1ZTI8TUUYR`, `1ZTI8TVG16`) in uppercase `font-mono tabular-nums tracking-wider`.
- **MUST** set `font-size: 16px` (`text-base`) minimum on all mobile `<input>` and `<select>` elements to prevent iOS Safari auto-zoom on focus.

### 1.4 Mutation & Security Rules
- **MUST** disable submit buttons and set `aria-busy="true"` + spinner during in-flight API calls (double-tap prevention).
- **MUST** map `application/problem+json` (RFC 7807) errors to Indonesian toast messages and inline field errors (`invalid_params`).
- **NEVER** store access tokens in `localStorage` (in-memory only via `session.store.ts`).
- **NEVER** display unmasked customer PII (`phone`, `email`, `address`) in list views, audit logs, or to `production_staff` / `qc_staff`.

---

## 2. Fluent UI Acrylic Material System (Matcha + Sakura)

### 2.1 Color Palette & WCAG Contrast Tokens (Light Mode MVP)

> **Rule**: Matcha is for **Primary Actions, Active Navigation, & Brand Identity**. Sakura is for **Secondary Accents, Highlights, & Soft Tints**. Semantic colors (`Emerald`, `Amber`, `Rose`, `Sky`, `Violet`) are strictly for **Operational Statuses** so users never confuse a status badge with a primary button.

| Token Name | Hex / Value | CSS Variable | Tailwind Class | Contrast & Usage |
| :--- | :--- | :--- | :--- | :--- |
| **Matcha 50** | `#F2F7F0` | `--sw-matcha-50` | `bg-matcha-50` | Subtle active row tint, light card wash |
| **Matcha 100** | `#EAF3E6` | `--sw-matcha-100` | `bg-matcha-100` | Active nav pill fill, soft badge bg |
| **Matcha 200** | `#C8E0BE` | `--sw-matcha-200` | `border-matcha-200` | Acrylic matcha border, progress track |
| **Matcha 500** | `#558B47` | `--sw-matcha-500` | `bg-matcha-500` | Progress bar fill, focus ring, icons |
| **Matcha 600** | `#3F6F34` | `--sw-matcha-600` | `bg-matcha-600` | **Primary CTA Button** (`6.1:1` vs `#FFF` AA+) |
| **Matcha 700** | `#2F5726` | `--sw-matcha-700` | `bg-matcha-700` / `text-matcha-700` | **Hover/Pressed CTA** & Matcha text (`8.3:1` AAA) |
| **Matcha 900** | `#172B13` | `--sw-matcha-900` | `text-matcha-900` | Deep matcha headings |
| **Sakura 50** | `#FFF5F7` | `--sw-sakura-50` | `bg-sakura-50` | Secondary soft card tint |
| **Sakura 100** | `#FCE4EC` | `--sw-sakura-100` | `bg-sakura-100` | Secondary pill/chip bg, rework/priority soft highlight |
| **Sakura 200** | `#FAC9D8` | `--sw-sakura-200` | `border-sakura-200` | Acrylic sakura border |
| **Sakura 400** | `#EC7FA0` | `--sw-sakura-400` | `bg-sakura-400` | Decorative ring, secondary chart series |
| **Sakura 500** | `#D9537C` | `--sw-sakura-500` | `bg-sakura-500` | **Secondary Accent CTA / Badge** (`4.55:1` vs `#FFF`) |
| **Sakura 700** | `#9B2249` | `--sw-sakura-700` | `text-sakura-700` | **High-contrast Sakura text** on `sakura-100` (`7.4:1` AAA) |
| **Canvas Bg** | `#F6F8F5` | `--sw-bg-canvas` | `bg-[#F6F8F5]` | Base page background |
| **Ink Primary** | `#131B14` | `--sw-text-primary` | `text-[#131B14]` | Body & headings (**15.8:1** AAA on white) |
| **Ink Secondary** | `#435246` | `--sw-text-secondary` | `text-[#435246]` | Labels & subtitles (**7.8:1** AAA on white) |
| **Ink Muted** | `#5F6F62` | `--sw-text-muted` | `text-[#5F6F62]` | Captions/timestamps (**5.1:1** AA+, never use lighter gray) |
| **Success** | `#059669` | `--sw-success` | `emerald-600` | QC Passed, Paid, Delivered, Online |
| **Warning** | `#D97706` | `--sw-warning` | `amber-600` | Pending DP, Revision Requested, Offline Queue |
| **Danger** | `#E11D48` | `--sw-danger` | `rose-600` | Blocked, Scrap, Overdue, Void, Delete |
| **Info** | `#0284C7` | `--sw-info` | `sky-600` | Shipped, CRM Info |
| **QC Accent** | `#7C3AED` | `--sw-qc` | `violet-600` | QC In Progress |

### 2.2 5-Tier Fluent Acrylic Surface Architecture (Budget-Android Safe)

> **Performance Rule**: `backdrop-filter: blur(...)` is GPU-expensive on low-end Android phones. **NEVER** put `backdrop-blur-*` inside repeating scrollable list cards (`> 10` items). Reserve real blur for sticky chrome, drawers, sheets, modals, and toasts.

| Tier | Class Name | Visual Spec | Where Used |
| :--- | :--- | :--- | :--- |
| **Tier 0** | `.acrylic-canvas` | `#F6F8F5` + radial Matcha Mist (top-left) & Sakura Mist (bottom-right) | Root page background (`hidden` in `@media print`) |
| **Tier 1** | `.acrylic-card` | `rgba(255, 255, 255, 0.90)` + `1px solid rgba(63,111,52,0.14)` + inner top specular highlight `inset 0 1px 0 rgba(255,255,255,0.85)` (NO blur) | Scrollable order/job/customer cards, KPI cards, widgets |
| **Tier 2** | `.acrylic-chrome` | `rgba(255, 255, 255, 0.78)` + `backdrop-filter: blur(16px) saturate(160%)` | `MobileHeader`, `MobileBottomNav`, `DesktopTopBar`, `DesktopSidebar`, `FloatingActionBar` |
| **Tier 3** | `.acrylic-overlay` | `rgba(255, 255, 255, 0.88)` + `backdrop-filter: blur(24px) saturate(180%)` + `shadow-acrylic-lg` | `AdaptiveSheetModal`, `MobileDrawer`, `CommandPalette`, `NotificationDrawer`, `Toast` |
| **Tier 4** | `.acrylic-tint-matcha` / `.acrylic-tint-sakura` | `rgba(234, 243, 230, 0.88)` / `rgba(252, 228, 236, 0.88)` + matching tinted border | Gate unlocked/locked banners, Hero KPI, Priority/Rework callouts |

### 2.3 Dark Mode Extension Hook (Post-MVP)
- MVP targets **Light Mode only**. All semantic tokens use `--sw-*` CSS variables in `:root` so `[data-theme="dark"]` can be added in v1.1 without rewriting component classes. Do NOT emit `dark:*` classes in MVP components.

---

## 3. Exact Geometry, Heights, Radii & Z-Index Matrix

Every interactive element has a fixed height. Do not invent arbitrary sizes.

### 3.1 Breakpoints (Mobile-First)
- **Base (`< 640px`)**: Mobile Portrait (`360px–430px` primary target). Bottom sheets, `AdaptiveCard` lists, `48px` floor buttons.
- **`sm:` (`≥ 640px`)**: Large Mobile / Small Tablet. `AdaptiveSheetModal` transitions from bottom sheet (`rounded-t-3xl`) to centered dialog (`sm:rounded-2xl`).
- **`md:` (`≥ 768px`)**: **Dual-Posture Switch**. `MobileHeader` & `MobileBottomNav` hide (`md:hidden`); `DesktopSidebar` & `DesktopTopBar` show (`hidden md:flex`); `<table>` shows (`hidden md:table`) and mobile cards hide (`md:hidden`).
- **`lg:` (`≥ 1024px`)**: Full Desktop Command Center (multi-column split forms, 4-column KPI grids).

### 3.2 Component Height & Size Matrix

| Component | Mobile Height (`< 768px`) | Desktop Height (`≥ 768px`) | Exact Tailwind / CSS Rule |
| :--- | :--- | :--- | :--- |
| **`MobileHeader`** | **`56px`** (`h-14`) | Hidden (`md:hidden`) | `sticky top-0 z-30 h-14 px-4 acrylic-chrome` |
| **`MobileBottomNav`** | **`64px`** + safe area | Hidden (`md:hidden`) | `fixed bottom-0 inset-x-0 z-30 min-h-[64px] pb-safe acrylic-chrome` |
| **Bottom Nav Tab Item** | **`52px`** (`h-[52px]`) | — | `min-w-[48px] h-[52px] flex-1 flex flex-col items-center justify-center` |
| **`FloatingActionBar`** | **`64px`** (`h-16`) | Hidden (`md:hidden`) | `fixed bottom-16 inset-x-0 z-20 h-16 px-4 acrylic-chrome` |
| **`FloatingSyncPill`** | **`36px`** (`h-9`) | **`36px`** (`h-9`) | `h-9 px-3.5 rounded-full text-xs font-semibold` |
| **`DesktopTopBar`** | Hidden | **`64px`** (`h-16`) | `hidden md:flex sticky top-0 z-30 h-16 px-6 acrylic-chrome` |
| **`DesktopSidebar`** | Hidden | `100dvh` (`w-60` = `240px`) | `hidden md:flex w-60 shrink-0 flex-col acrylic-chrome` |
| **Sidebar Nav Item** | — | **`44px`** (`h-11`) | `h-11 px-3 rounded-xl flex items-center gap-3 text-sm font-medium` |
| **Floor Primary / Danger CTA** | **`48px`** (`min-h-[48px] h-12`) | **`40px`** (`h-10`) | `min-h-[48px] h-12 px-5 rounded-xl text-base font-semibold` (gap `>= 8px`) |
| **Mobile Standard Button** | **`44px–48px`** (`h-11` / `h-12`) | **`40px`** (`h-10`) | `h-11 md:h-10 px-4 rounded-xl md:rounded-lg` |
| **Desktop Compact Table Btn** | — | **`32px`** (`h-8`) | `h-8 px-3 rounded-lg text-xs font-medium` |
| **Quick Stepper Chips (`+1`, `+5`)** | **`48px`** (`h-12`) | **`40px`** (`h-10`) | `h-12 min-w-[64px] px-4 rounded-xl font-mono font-bold` |
| **Input / Select** | **`48px`** (`h-12`, `text-base`) | **`40px`** (`h-10`, `text-sm`) | `h-12 md:h-10 px-4 md:px-3.5 rounded-xl md:rounded-lg text-base md:text-sm` |
| **Search Bar** | **`44px`** (`h-11`) | **`40px`** (`h-10`) | `h-11 md:h-10 rounded-full md:rounded-xl` |
| **`StatusBadge`** | **`28px`** (`h-7`) floor / **`24px`** (`h-6`) | **`24px`** (`h-6`) | `inline-flex items-center gap-1.5 h-6 px-2.5 rounded-full text-xs font-semibold` |
| **Desktop Table Header / Row** | — | Header `44px` (`h-11`) / Row `52px` (`h-[52px]`) | `tabular-nums` on all numeric/date/money cells |
| **`MobileDrawer`** | `w-72 max-w-[85vw] h-[100dvh]` | — | `fixed inset-y-0 left-0 z-50 w-72 max-w-[85vw] acrylic-overlay` |
| **`AdaptiveSheetModal`** | `max-h-[90dvh] rounded-t-3xl` | `max-h-[85vh] sm:rounded-2xl` | Drag pill: `w-12 h-1.5 bg-slate-300 rounded-full mx-auto my-2` |

### 3.3 Border Radius & Z-Index Scale
- **Nested Radius Rule**: Outer card `rounded-2xl` (`16px`) → inner input/button `rounded-xl` (`12px`) → inner chip/badge `rounded-lg` (`8px`) or `rounded-full`. Bottom sheet `rounded-t-3xl` (`24px`).
- **Z-Index Stack**: `z-0` Canvas → `z-10` Sticky table header → `z-20` Floating action bar (`bottom-16`) & Sync pill → `z-30` Header, BottomNav, Sidebar → `z-40` Popovers & NotificationDrawer → `z-50` MobileDrawer, AdaptiveSheetModal, CommandPalette, BarcodeScanner → `z-60` ToastContainer.

---

## 4. Copy-Pasteable Configuration Recipes

### 4.1 `frontend/tailwind.config.cjs`
```js
/** @type {import('tailwindcss').Config} */
module.exports = {
  content: ['./index.html', './src/**/*.{js,ts,jsx,tsx}'],
  theme: {
    extend: {
      colors: {
        matcha: {
          50: '#F2F7F0',
          100: '#EAF3E6',
          200: '#C8E0BE',
          300: '#9FC890',
          400: '#74AC62',
          500: '#558B47',
          600: '#3F6F34',
          700: '#2F5726',
          800: '#23421D',
          900: '#172B13',
        },
        sakura: {
          50: '#FFF5F7',
          100: '#FCE4EC',
          200: '#FAC9D8',
          300: '#F5A3BD',
          400: '#EC7FA0',
          500: '#D9537C',
          600: '#BE3862',
          700: '#9B2249',
          800: '#7D1D3D',
          900: '#5C142C',
        },
        domain: {
          iam: '#435246',
          crm: '#0284C7',
          ordering: '#3F6F34',
          production: '#D97706',
          qc: '#7C3AED',
          billing: '#059669',
          fulfillment: '#0D9488',
        },
      },
      fontFamily: {
        sans: ['"Plus Jakarta Sans"', 'Inter', '-apple-system', 'BlinkMacSystemFont', '"Segoe UI"', 'sans-serif'],
        mono: ['"JetBrains Mono"', 'ui-monospace', 'SFMono-Regular', 'Menlo', 'Monaco', 'Consolas', 'monospace'],
      },
      minHeight: {
        floor: '48px',
      },
      minWidth: {
        floor: '48px',
      },
      boxShadow: {
        'acrylic-sm': 'inset 0 1px 0 rgba(255,255,255,0.85), 0 2px 10px rgba(23,43,19,0.05)',
        'acrylic-md': 'inset 0 1px 0 rgba(255,255,255,0.9), 0 8px 24px rgba(23,43,19,0.08)',
        'acrylic-lg': 'inset 0 1px 0 rgba(255,255,255,0.95), 0 20px 44px rgba(23,43,19,0.14)',
      },
    },
  },
  plugins: [],
};
```

### 4.2 `frontend/src/index.css`
```css
@tailwind base;
@tailwind components;
@tailwind utilities;

:root {
  --sw-bg-canvas: #f6f8f5;
  --sw-text-primary: #131b14;
  --sw-text-secondary: #435246;
  --sw-text-muted: #5f6f62;

  --sw-matcha-600: #3f6f34;
  --sw-matcha-700: #2f5726;
  --sw-matcha-100: #eaf3e6;
  --sw-sakura-500: #d9537c;
  --sw-sakura-700: #9b2249;
  --sw-sakura-100: #fce4ec;

  --sw-border-acrylic: rgba(63, 111, 52, 0.14);
  --sw-specular-top: rgba(255, 255, 255, 0.85);
}

body {
  font-family: "Plus Jakarta Sans", Inter, -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif;
  background-color: var(--sw-bg-canvas);
  color: var(--sw-text-primary);
  margin: 0;
  padding: 0;
  overflow-x: hidden;
  -webkit-tap-highlight-color: transparent;
}

.acrylic-canvas {
  background-color: var(--sw-bg-canvas);
  background-image:
    radial-gradient(at 0% 0%, rgba(200, 224, 190, 0.42) 0px, transparent 52%),
    radial-gradient(at 100% 100%, rgba(250, 201, 216, 0.34) 0px, transparent 50%);
  background-attachment: fixed;
}

.acrylic-card {
  background: rgba(255, 255, 255, 0.9);
  border: 1px solid var(--sw-border-acrylic);
  box-shadow: inset 0 1px 0 var(--sw-specular-top), 0 2px 10px rgba(23, 43, 19, 0.05);
}

.acrylic-chrome {
  background: rgba(255, 255, 255, 0.78);
  backdrop-filter: blur(16px) saturate(160%);
  -webkit-backdrop-filter: blur(16px) saturate(160%);
  border-color: rgba(255, 255, 255, 0.68);
}

.acrylic-overlay {
  background: rgba(255, 255, 255, 0.88);
  backdrop-filter: blur(24px) saturate(180%);
  -webkit-backdrop-filter: blur(24px) saturate(180%);
  border: 1px solid rgba(255, 255, 255, 0.75);
}

.acrylic-tint-matcha {
  background: rgba(234, 243, 230, 0.88);
  border: 1px solid rgba(63, 111, 52, 0.22);
}

.acrylic-tint-sakura {
  background: rgba(252, 228, 236, 0.88);
  border: 1px solid rgba(217, 83, 124, 0.24);
}

.pb-safe {
  padding-bottom: env(safe-area-inset-bottom, 0px);
}

@media (prefers-reduced-transparency: reduce) {
  .acrylic-chrome,
  .acrylic-overlay {
    backdrop-filter: none;
    -webkit-backdrop-filter: none;
    background: #ffffff;
  }
}

@media print {
  body,
  .acrylic-canvas {
    background: #ffffff !important;
    background-image: none !important;
    color: #000000 !important;
  }
  .acrylic-card,
  .acrylic-chrome,
  .acrylic-overlay {
    background: #ffffff !important;
    backdrop-filter: none !important;
    box-shadow: none !important;
    border-color: #cbd5e1 !important;
  }
  .no-print {
    display: none !important;
  }
}
```

### 4.3 `frontend/index.html` & `frontend/public/manifest.webmanifest`
- Set `<meta name="theme-color" content="#3F6F34" />` in `index.html`.
- Set `"background_color": "#F6F8F5"`, `"theme_color": "#3F6F34"` in `manifest.webmanifest`.

---

## 5. Status Dictionary, State Lifecycle & RFC 7807 Error Mapping

### 5.1 Complete Status Badge Tokens

| Domain | Enum Value | Indonesian Label | Badge Classes (`bg`, `text`, `ring`) |
| :--- | :--- | :--- | :--- |
| **Order** | `draft` | `Draft` | `bg-slate-100 text-slate-700 ring-1 ring-slate-300` |
| **Order** | `confirmed` | `Menunggu DP` | `bg-amber-50 text-amber-800 ring-1 ring-amber-300` |
| **Order** | `in_production` | `Dalam Produksi` | `bg-matcha-100 text-matcha-800 ring-1 ring-matcha-300` |
| **Order** | `on_hold` (flag) | `Tertahan` | `bg-rose-50 text-rose-800 ring-1 ring-rose-300` |
| **Order** | `qc_in_progress` | `Inspeksi QC` | `bg-violet-50 text-violet-800 ring-1 ring-violet-300` |
| **Order** | `ready_to_ship` | `Siap Kirim` | `bg-teal-50 text-teal-800 ring-1 ring-teal-300` |
| **Order** | `shipped` | `Dikirim` | `bg-sky-50 text-sky-800 ring-1 ring-sky-300` |
| **Order** | `delivered` | `Selesai` | `bg-emerald-50 text-emerald-800 ring-1 ring-emerald-300` |
| **Order** | `cancelled` | `Dibatalkan` | `bg-slate-200 text-slate-600 ring-1 ring-slate-300` |
| **Payment** | `unpaid` | `Belum Bayar` | `bg-rose-50 text-rose-800 ring-1 ring-rose-300` |
| **Payment** | `partial` | `DP Sebagian` | `bg-amber-50 text-amber-800 ring-1 ring-amber-300` |
| **Payment** | `paid` | `Lunas 100%` | `bg-emerald-50 text-emerald-800 ring-1 ring-emerald-300` |
| **Payment** | `refunded` | `Refund` | `bg-sakura-100 text-sakura-700 ring-1 ring-sakura-300` |
| **Pay Record**| `recorded` / `verified` / `voided` | `Tercatat` / `Terverifikasi` / `Dibatalkan` | `amber-50` / `emerald-50` / `slate-200` |
| **Production**| `queued` / `in_progress` / `blocked` / `completed` | `Antre` / `Dikerjakan` / `Kendala` / `Selesai` | `slate-100` / `matcha-100` / `rose-50` / `emerald-50` |
| **QC** | `in_inspection` / `passed` / `rework` / `scrap` | `Diperiksa` / `Lolos QC` / `Rework` / `Scrap` | `violet-50` / `emerald-50` / `sakura-100` / `rose-100` |
| **Design** | `draft` / `revision_requested` / `approved` / `rejected` | `Review` / `Revisi` / `ACC Disetujui` / `Ditolak` | `slate-100` / `amber-50` / `emerald-50` / `rose-50` |
| **Priority** | `urgent` / `high` / `normal` / `low` | `Mendesak` / `Tinggi` / `Normal` / `Rendah` | `rose-100` / `sakura-100` / `slate-100` / `slate-50` |
| **Customer** | `active` / `blacklisted` | `Aktif` / `Blacklist` | `matcha-100` / `rose-100` |
| **Network** | `online` / `offline` | `Online` / `Offline` | `bg-emerald-50 text-emerald-800` / `bg-amber-50 text-amber-800` |

### 5.2 4-State UI Lifecycle & RFC 7807 Error Handling
Every data-driven view **MUST** implement:
1. **Loading**: `<ShimmerSkeleton />` matching the exact card/row height (`CLS = 0`).
2. **Empty**: `<EmptyState icon={...} title="..." description="..." actionLabel="..." onAction={...} />`.
3. **Loaded**: Data cards (mobile) or table (desktop).
4. **Error**: Inline retry card (`"Coba Lagi"`) or Toast Alert. Parse `ProblemDetails` (`status`, `code`, `detail`, `invalid_params`) and bind `invalid_params[i].name` to matching form field errors.

---

## 6. Mobile-First Ergonomics & PWA Interaction Patterns

1. **Thumb-Zone Layout (Mobile `360px–430px`)**:
   - **Top 30%**: `MobileHeader` (`56px`) + Page Title (`h1`) + Search/Filter Pills.
   - **Middle 35%**: Scrollable `AdaptiveCard` stack (`gap-3`, `p-4`).
   - **Bottom 35%**: Primary `48px` action buttons, `FloatingActionBar` (`bottom-16`), and `MobileBottomNav` (`64px`).
2. **Quick Numeric Stepper (`QuickStepperModal`)**: `[-]` and `[+]` (`48px`), preset chips (`+1`, `+5`, `+10`, `Selesaikan Sisa (N Pcs)`), auto-clamped to `<= remaining`.
3. **1-Tap Blocker Preset Chips (`BlockerReportSheet`)**: `"Bahan Kurang"`, `"Mesin Rusak"`, `"Jarum Patah"`, `"Kain Cacat"`, `"Listrik Padam"`.
4. **Camera Barcode Scanner + USB/Bluetooth Gun**: Rear camera stream (`facingMode: 'environment'`) using `BarcodeDetector` + manual 10-char Base-36 input (auto-captures Enter key from hardware barcode guns).
5. **Camera Defect Photo Capture**: `<input type="file" accept="image/*" capture="environment" />` + client-side canvas resize (`max 1200px`, `< 1MB`) before `POST /api/v1/supporting/uploads` (or `/api/v1/assets/uploads`).
6. **Haptic Feedback (`haptics.ts`)**: Tap `20ms`, Success `[40, 20, 40]`, Warning `[60, 40, 60]` (guarded with `navigator.vibrate?.(...)`).
7. **Offline Queue (`useOfflineQueue.ts`)**: Buffers `advanceStage` and `reportIssue` in IndexedDB when `!navigator.onLine`, shows `"Offline"` / `"[ ⚡ Tersimpan Offline ]"` pill, auto-syncs on `online` event.
8. **1-Tap WhatsApp Deep-Link**: `https://wa.me/?text=${encodeURIComponent(message)}` for billing & order status updates.

---

## 7. Shared Atomic UI Component Specifications

| Component | Path | Key Props | Exact Rules |
| :--- | :--- | :--- | :--- |
| **`Button`** | `shared/components/ui/Button.tsx` | `variant` (`primary`, `secondary`, `outline`, `ghost`, `danger`, `success`), `size` (`floor`, `md`, `sm`), `loading`, `disabled` | `primary` = `bg-matcha-600 hover:bg-matcha-700 text-white`; `secondary` = `bg-sakura-500 hover:bg-sakura-600 text-white`; `floor` = `min-h-[48px] h-12 rounded-xl text-base`; `loading` sets `disabled` + `aria-busy="true"`. |
| **`Input` / `Select`** | `shared/components/ui/Input.tsx` | `label`, `error`, `type`, `value`, `onInput` | `h-12 md:h-10 text-base md:text-sm rounded-xl md:rounded-lg border-matcha-200 focus:ring-2 focus:ring-matcha-500`. |
| **`StatusBadge`** | `shared/components/ui/StatusBadge.tsx` | `status`, `size` (`sm`, `floor`) | Renders colored dot + Indonesian label from Section 5.1. |
| **`AdaptiveSheetModal`** | `shared/components/ui/Modal.tsx` | `isOpen`, `onClose`, `title`, `size` (`sm`, `md`, `lg`, `xl`) | `< 640px`: `items-end`, `div[role="dialog"]` has `rounded-t-3xl` + drag handle `<div class="w-12 h-1.5 bg-slate-300 rounded-full mx-auto my-2 sm:hidden" />` + close button `aria-label="Tutup"`. `>= 640px`: centered `sm:rounded-2xl`. |
| **`AdaptiveCard`** | `shared/components/ui/AdaptiveCard.tsx` | `class`, `onClick`, `children` | `.acrylic-card rounded-2xl p-4 min-w-0`. |
| **`GateStepper`** | `shared/components/ui/GateStepper.tsx` | `steps` (5 gates) | Displays `"Alur Gerbang Rilis"`: `1. Konfirmasi`, `2. Desain ACC`, `3. DP 50%`, `4. Produksi`, `5. Pengiriman`. |
| **`PrintLayout`** | `shared/components/print/PrintLayout.tsx` | `title`, `paperSize` (`A4`, `A5`) | Hides `.no-print` chrome; crisp `#000` on `#fff` tables + `BarcodeSvg`. |

---

## 8. Dual-Posture Application Shells (Mobile First → Desktop)

### 8.1 Mobile Shell (`< 768px`, `md:hidden`)
```text
+------------------------------------------+
| [≡] SewERP [ROLE]       [📷] [● Online]  | <- header.md:hidden (56px, acrylic-chrome)
+------------------------------------------+
|                                          |
|   Scrollable Content (pb-24)             |
|                                          |
+------------------------------------------+
| [🏠]    [📦]    [📷]    [💰]    [≡ Menu] | <- nav.md:hidden (64px + pb-safe, acrylic-chrome)
+------------------------------------------+
```
- **`MobileHeader`**: Must be `<header class="md:hidden ...">`, contain `"SewERP"`, hamburger button `aria-label="Buka Menu Navigasi"`, camera barcode button, and `"Online"` / `"Offline"` badge.
- **`MobileDrawer`**: `div[role="dialog"]`, `w-72`, header `"SewERP Mobile"`, role-filtered links including `"Pelanggan (CRM)"` (`/customers`) and `"Keuangan & Tagihan"` (`/payments`).
- **`MobileBottomNav`**: Must be `<nav class="md:hidden ...">`. Tabs adapt by highest role:
  - **`owner` / `admin`**: `Dashboard` (`/dashboard`), `Pesanan` (`/orders`), `Pabrik` (`/production`), `Tagihan` (`/payments`), `Menu` (opens drawer).
  - **`production_staff`**: `Tugas Saya` (`/production/my`), `Scan SPK` (opens scanner), `Profil` (`/profile`).
  - **`qc_staff`**: `Antrean QC` (`/qc`), `Scan SPK` (opens scanner), `Profil` (`/profile`).

### 8.2 Desktop Shell (`≥ 768px`, `hidden md:flex`)
- **`DesktopSidebar`**: `w-60` (`240px`), `acrylic-chrome`, Matcha-tinted active item (`bg-matcha-100 text-matcha-800 font-semibold`), role-union menu (`001-SRS` §14).
- **`DesktopTopBar`**: `h-16` (`64px`), `Ctrl+K` Command Palette trigger, Notification Bell (`NotificationDrawer`), User Profile menu.

---

## 9. Screen-by-Screen Blueprints (All Domains)

| Screen ID | Route | Roles | `h1` Heading | Mobile (`< 768px`) & Desktop (`≥ 768px`) Layout Rules |
| :--- | :--- | :--- | :--- | :--- |
| **`SCR-LOGIN`** | `/login` | Public | `SewERP` | Centered `.acrylic-overlay` card on `.acrylic-canvas`. **Identifier `<input type="text">`**, password `<input type="password">` with eye toggle, `48px` Matcha submit button. |
| **`SCR-PROFILE`** | `/profile` | All | `Profil Saya` | User info card + Change Password form (`current_password`, `new_password`, `confirm`). |
| **`SCR-USER-LIST`** | `/users` | `owner` | `Manajemen Staf` | Mobile staff cards / Desktop table. Multi-role badges, active toggle, Create User modal, Owner Password Reset action. |
| **`SCR-403`** | `/403` | All | `Akses Ditolak (403)` | Centered Sakura-tinted card with `"Kembali ke Beranda"` button. |
| **`SCR-DASH-OWNER`** | `/dashboard` | `owner` | `Ringkasan Bisnis` | 2-col (mobile) / 4-col (desktop) KPI cards (Omset, Order Aktif, Bottleneck, Piutang), Funnel Pipeline, Urgent Orders (`< 3 hari`), Audit Feed. |
| **`SCR-DASH-ADMIN`** | `/dashboard` | `admin` | `Dashboard Operasional` | Pending Design ACC, Pending DP 50%, Ready to Ship, Recent Payments. |
| **`SCR-CUST-LIST`** | `/customers` | `owner`, `admin` | `Manajemen Pelanggan` | `"Tambah Pelanggan"` button, debounced search (name + blind-index phone), `MobileCustomerCard` (`tel:` / `wa.me/`) vs `hidden md:table`, masked phone. |
| **`SCR-CUST-FORM`** | Modal | `owner`, `admin` | `Tambah Pelanggan` | `AdaptiveSheetModal` with contacts list enforcing **exactly 1 `is_primary`** + duplicate phone alert. |
| **`SCR-CUST-DETAIL`** | `/customers/:id` | `owner`, `admin` | `{customer.name}` | Decrypted PII card, LTV/Repeat badge, order history, Owner-only Blacklist & Merge modal. |
| **`SCR-ORD-LIST`** | `/orders` | `owner`, `admin` | `Manajemen Pesanan` | Filter tabs (`Semua`, `Menunggu DP`, `Produksi`, `QC`, `Siap Kirim`), `.mobile-order-card` (`"Salin WA"`, `"Rincian"`) vs `hidden md:table`. |
| **`SCR-ORD-FORM`** | `/orders/new` | `owner`, `admin` | `Formulir Pesanan Baru` | Customer select, deadline (`>= H+3`), **`Matriks Ukuran`** (`SizeMatrixGrid`: mobile `[-]/[+]` `48px` steppers vs desktop `<table>`), live `tabular-nums` total & DP 50%. |
| **`SCR-ORD-DETAIL`** | `/orders/:id` | All (filtered) | `Order #{order_number}` | **`Alur Gerbang Rilis`** (`1. Konfirmasi` .. `3. DP 50%` .. `5. Pengiriman`), 4 modular widgets, Owner `GateOverrideModal`, Mobile **`.fixed.bottom-16`** bar (`"Kirim WA"`, `"+ Catat Bayar"`). |
| **`SCR-DES-REVIEW`** | Modal | `owner`, `admin` | `Review Desain` | Per-item mockup upload, version history, mandatory **WhatsApp ACC proof** before `approved`. |
| **`SCR-ORD-PRINT-SPK`** | `/orders/:id/print/spk` | `owner`, `admin`, `production_staff` | `Surat Perintah Kerja` | `PrintLayout` A4/A5, Base-36 `BarcodeSvg`, fabric/color/embellishment specs, size matrix. |
| **`SCR-PROD-MY`** | `/production/my` | `production_staff` | `Lantai Pabrik SewERP` | Mobile-first hero! `"Online"`/`"Offline"` pill, `FloorTaskCard` with **3 `48px` buttons**: `"Catat Progres"`, `"Lapor Kendala"`, `"Selesaikan Tahap"`. |
| **`SCR-PROD-LIST`** | `/production` | `owner`, `admin` | `Antrean Produksi` | Stage Kanban/Table, bottleneck (`blocked`) highlight, operator assignment modal. |
| **`SCR-QC-QUEUE`** | `/qc` | `qc_staff`, `admin` | `Antrean Inspeksi Mutu` | Cards with SPK, order number, target qty, rework attempt badge. |
| **`SCR-QC-FORM`** | `/qc/:id/check` | `qc_staff` | `Form Inspeksi Mutu` | `"JUMLAH LOLOS (PASS)"` & `"JUMLAH CACAT (FAIL)"` `number` inputs + tally buttons, `"Cocok 100%"` vs `"Harus Pas {N} Pcs"` (disables submit), `"Ambil Foto via Kamera HP"`, defect taxonomy, `rework`/`scrap` disposition. |
| **`SCR-PAY-LIST`** | `/payments` | `owner`, `admin` | `Buku Kas & Pembayaran` | `MobilePaymentCard` vs `hidden md:table`, Verify button, Owner Void (`SCR-PAY-VOID`) & Refund (`SCR-REFUND-FORM`). |
| **`SCR-PAY-FORM`** | Modal | `owner`, `admin` | `Catat Pembayaran` | `AdaptiveSheetModal`: `"Bayar DP 50%"` & `"Lunasi 100%"` quick chips, Rupiah input, method/bank, transfer slip upload. |
| **`SCR-INV-PRINT`** | `/orders/:id/print/invoice` | `owner`, `admin` | `Faktur / Kwitansi` | `PrintLayout` A4/A5 + `"Salin Tagihan WA"`. |
| **`SCR-SHIP-LIST`** | `/shipments` | `owner`, `admin` | `Daftar Pengiriman` | `MobileShipmentCard` vs `hidden md:table`, status update & Delivery Handover modal. |
| **`SCR-SHIP-FORM`** | Modal | `owner`, `admin` | `Buat Pengiriman` | Dual-Gate panel (100% QC + 100% Paid), method tabs (`third_party_courier`, `workshop_driver`, `self_pickup`). |
| **`SCR-SHIP-PRINT`** | `/shipments/:id/print/delivery-note` | `owner`, `admin` | `Surat Jalan` | `PrintLayout` 3-Rangkap delivery note. |
| **`SCR-RPT-LIST` / `SCR-AUDIT`** | `/reports`, `/audit` | `owner`, (`admin` rpt) | `Laporan` / `Audit Log` | Report filters + PDF/CSV export; Owner-only Audit Log diff viewer (PII redacted). |

---

## 10. Playwright & Vitest Selector Contracts (DO NOT BREAK)

Any generated code **MUST** preserve these exact selectors, classes, and Indonesian text strings:

| Test File | Required Selector / Class / Text Contract |
| :--- | :--- |
| `e2e-01`, `e2e-m01`–`m06` | `/login`: `h1` contains `"SewERP"`, identifier `<input type="text">`, `<input type="password">`, `<button type="submit">`. |
| `e2e-m01` | Mobile shell: `header.md:hidden` (contains `"SewERP"`), `nav.md:hidden`, `button[aria-label="Buka Menu Navigasi"]`, `div[role="dialog"]` containing `"SewERP Mobile"`, `"Pelanggan (CRM)"`, `"Keuangan & Tagihan"`. |
| `e2e-m02` | `/orders`: `h1` `"Manajemen Pesanan"`, `table` has `hidden`, `.mobile-order-card` with `"Salin WA"` & `"Rincian"`. `/orders/:id`: `.fixed.bottom-16` with `"Kirim WA"` & `"+ Catat Bayar"`. |
| `e2e-m03`, `e2e-04`, `e2e-m06` | `/production/my`: `h1` `"Lantai Pabrik SewERP"`, button `"Catat Progres"` (`height >= 48px`), stepper `div[role="dialog"]` with `"+5"`, `"Online"` / `"Offline"` badge. |
| `e2e-m04`, `e2e-02` | `/qc`: `h1` `"Antrean Inspeksi Mutu"`. `/qc/:id/check`: `h1` `"Form Inspeksi Mutu"`, `"JUMLAH LOLOS (PASS)"`, `"JUMLAH CACAT (FAIL)"`, two `input[type="number"]`, `"Cocok 100%"`, `"Harus Pas 60 Pcs"`, `"Ambil Foto via Kamera HP"`, `button[type="submit"]`. |
| `e2e-m05` | `/customers`: `h1` `"Manajemen Pelanggan"`, `"Tambah Pelanggan"`, `div[role="dialog"]` with `rounded-t-3xl`, drag pill `.w-12.h-1.5.bg-slate-300`, close button `button[aria-label="Tutup"]`. |
| `e2e-01`, `e2e-03`, `e2e-05` | `/orders/new`: `h1` `"Formulir Pesanan Baru"`, `table`, `"Matriks Ukuran"`. `/orders/:id`: `"Alur Gerbang Rilis"`, `"3. DP 50%"`, `"5. Pengiriman"`. `/users` (non-owner): `"Akses Ditolak (403)"`. |
