# Design Tokens Reference
## SewERP Design System - Complete Token Catalog

---

## 📋 Overview

Dokumen ini adalah referensi lengkap untuk semua design tokens yang digunakan dalam Fluent UI Web Components dengan SewERP Design System. Semua nilai token diambil langsung dari `docs/design.md` dan harus digunakan konsisten di seluruh komponen.

**Prinsip Penggunaan:**
- ✅ **Gunakan CSS Custom Properties** untuk semua styling
- ✅ **Jangan hardcode nilai warna, spacing, atau ukuran**
- ✅ **Import tokens di root stylesheet**
- ✅ **Fallback untuk browser lama** jika diperlukan

---

## 🎨 Color Tokens

### Primary Accent: Matcha (Product Identity)

#### Light Mode
| Token | Value | Usage |
|-------|-------|-------|
| `--color-accent-base` | `#3F7D58` | Primary CTA, active states |
| `--color-accent-hover` | `#356B4B` | Hover state |
| `--color-accent-pressed` | `#2B583D` | Pressed/active state |
| `--color-accent-tint` | `rgba(63, 125, 88, 0.12)` | Selected nav, chip active |
| `--color-accent-on` | `#FFFFFF` | Text/icon on accent background |
| `--color-accent-text` | `#356B4B` | Link text, active icon |

#### Dark Mode
| Token | Value | Usage |
|-------|-------|-------|
| `--color-accent-base` | `#6BCB94` | Primary CTA, active states |
| `--color-accent-hover` | `#7DD9A5` | Hover state |
| `--color-accent-pressed` | `#8FE0B0` | Pressed/active state |
| `--color-accent-tint` | `rgba(107, 203, 148, 0.16)` | Selected nav, chip active |
| `--color-accent-on` | `#0B120F` | Dark text on bright matcha |
| `--color-accent-text` | `#8FE0B0` | Link text, active icon |

---

### Neutral Colors

#### Light Mode
| Token | Value | Usage |
|-------|-------|-------|
| `--color-bg-canvas` | `#F3F3F3` | Application canvas |
| `--color-bg-surface` | `#FFFFFF` | Cards, panels, tables |
| `--color-bg-subtle` | `#F9F9F9` | Subtle background |
| `--color-bg-hover` | `rgba(0, 0, 0, 0.037)` | Hover overlay |
| `--color-bg-pressed` | `rgba(0, 0, 0, 0.07)` | Pressed overlay |
| `--color-stroke-subtle` | `#E5E5E5` | Subtle border |
| `--color-stroke-default` | `#D1D1D1` | Default border |
| `--color-stroke-strong` | `#BDBDBD` | Strong border |
| `--color-text-primary` | `#1A1A1A` | Primary text |
| `--color-text-secondary` | `#5C5C5C` | Secondary text |
| `--color-text-tertiary` | `#6B6B6B` | Tertiary text (WCAG AA) |
| `--color-text-disabled` | `#BDBDBD` | Disabled text |

#### Dark Mode (Matcha-tinted, NOT neutral gray)
| Token | Value | Usage |
|-------|-------|-------|
| `--color-bg-canvas` | `#1B221D` | Deep matcha canvas |
| `--color-bg-surface` | `#2A332C` | Matcha surface |
| `--color-bg-subtle` | `#2E372F` | Subtle matcha |
| `--color-bg-hover` | `rgba(255, 255, 255, 0.06)` | Hover overlay |
| `--color-bg-pressed` | `rgba(255, 255, 255, 0.10)` | Pressed overlay |
| `--color-stroke-subtle` | `#3C463E` | Subtle border |
| `--color-stroke-default` | `#5C5C5C` | Default border |
| `--color-stroke-strong` | `#757575` | Strong border |
| `--color-text-primary` | `#FFFFFF` | Primary text |
| `--color-text-secondary` | `#C7C7C7` | Secondary text |
| `--color-text-tertiary` | `#A0A0A0` | Tertiary text |
| `--color-text-disabled` | `#6E6E6E` | Disabled text |

---

### Domain Colors

#### Light Mode
| Domain | Token | Value | Usage |
|--------|-------|-------|-------|
| IAM | `--color-iam` | `#5C5C5C` | IAM/Auth |
| CRM | `--color-crm` | `#0F6CBD` | CRM/Customers |
| Ordering | `--color-ordering` | `#3F7D58` | Ordering (sama dengan accent) |
| Production | `--color-production` | `#9A5B00` | Production |
| QC | `--color-qc` | `#B8325C` | QC (Sakura secondary) |
| Billing | `--color-billing` | `#3F7D58` | Billing |
| Fulfillment | `--color-fulfillment` | `#0F6E6A` | Fulfillment/Shipping |

**Domain Fill Backgrounds (Decorative):**
| Token | Value |
|-------|-------|
| `--color-iam-fill` | `#F0F0F0` |
| `--color-crm-fill` | `#EAF4FD` |
| `--color-ordering-fill` | `#E8F5EC` |
| `--color-production-fill` | `#FFF4CE` |
| `--color-qc-fill` | `#FCE8EF` |
| `--color-billing-fill` | `#E8F5EC` |
| `--color-fulfillment-fill` | `#E6F7F5` |

#### Dark Mode
| Domain | Token | Value | Usage |
|--------|-------|-------|-------|
| IAM | `--color-iam` | `#C7C7C7` | IAM/Auth |
| CRM | `--color-crm` | `#6CB8F6` | CRM/Customers |
| Ordering | `--color-ordering` | `#6BCB94` | Ordering |
| Production | `--color-production` | `#F2C94C` | Production |
| QC | `--color-qc` | `#F48FB1` | QC (Sakura) |
| Billing | `--color-billing` | `#6BCB94` | Billing |
| Fulfillment | `--color-fulfillment` | `#5FD3C8` | Fulfillment |

**Domain Fill Backgrounds (Decorative):**
| Token | Value |
|-------|-------|
| `--color-iam-fill` | `#2E372F` |
| `--color-crm-fill` | `#102A3D` |
| `--color-ordering-fill` | `#152920` |
| `--color-production-fill` | `#2D2410` |
| `--color-qc-fill` | `#2D1722` |
| `--color-billing-fill` | `#152920` |
| `--color-fulfillment-fill` | `#102A28` |

---

### Semantic Colors (Operational Feedback)

#### Light Mode
| Semantic | Base | Background | Border |
|----------|------|------------|--------|
| Success | `#0F7B3F` | `#E8F7EE` | `#9ADBB4` |
| Warning | `#9A5B00` | `#FFF4CE` | `#F2C94C` |
| Danger | `#C42B1C` | `#FDECEA` | `#F1A7A0` |
| Info | `#0F6CBD` | `#EAF4FD` | `#9CCBEF` |

#### Dark Mode
| Semantic | Base | Background | Border |
|----------|------|------------|--------|
| Success | `#6BCB94` | `rgba(107, 203, 148, 0.14)` | `rgba(107, 203, 148, 0.38)` |
| Warning | `#F2C94C` | `rgba(242, 201, 76, 0.14)` | `rgba(242, 201, 76, 0.35)` |
| Danger | `#FF99A4` | `rgba(255, 153, 164, 0.14)` | `rgba(255, 153, 164, 0.38)` |
| Info | `#6CB8F6` | `rgba(108, 184, 246, 0.14)` | `rgba(108, 184, 246, 0.35)` |

---

### Status Badge Colors

Sesuai `design.md` section 1.4 (complete with text, bg, border, icon):

#### Draft
| Mode | Background | Text | Border | Icon |
|------|------------|------|--------|------|
| Light | `#F5F5F5` | `#5C5C5C` | `#D1D1D1` | Circle12Regular |
| Dark | `rgba(255,255,255,0.06)` | `#C7C7C7` | `rgba(255,255,255,0.14)` | Circle12Regular |

#### Confirmed / Awaiting DP
| Mode | Background | Text | Border | Icon |
|------|------------|------|--------|------|
| Light | `#FFF4CE` | `#6B4A00` | `#F2C94C` | CircleHalfFill12Regular |
| Dark | `rgba(242,201,76,0.14)` | `#F2C94C` | `rgba(242,201,76,0.35)` | CircleHalfFill12Regular |

#### In Production
| Mode | Background | Text | Border | Icon |
|------|------------|------|--------|------|
| Light | `#E8F5EC` | `#245C3C` | `#A7D3B8` | Circle12Filled |
| Dark | `rgba(107,203,148,0.14)` | `#8FE0B0` | `rgba(107,203,148,0.38)` | Circle12Filled |

#### QC In Progress
| Mode | Background | Text | Border | Icon |
|------|------------|------|--------|------|
| Light | `#FCE8EF` | `#8A2447` | `#F0A9C0` | Circle12Filled |
| Dark | `rgba(244,143,177,0.14)` | `#F9B4CB` | `rgba(244,143,177,0.38)` | Circle12Filled |

#### Ready to Ship
| Mode | Background | Text | Border | Icon |
|------|------------|------|--------|------|
| Light | `#E6F7F5` | `#0B5A56` | `#8FD9D3` | CircleHalfFill12Regular |
| Dark | `rgba(95,211,200,0.14)` | `#5FD3C8` | `rgba(95,211,200,0.35)` | CircleHalfFill12Regular |

#### Shipped
| Mode | Background | Text | Border | Icon |
|------|------------|------|--------|------|
| Light | `#EAF4FD` | `#0B4F7A` | `#9CCBEF` | Airplane12Filled |
| Dark | `rgba(108,184,246,0.14)` | `#9CCBEF` | `rgba(108,184,246,0.35)` | Airplane12Filled |

#### Delivered
| Mode | Background | Text | Border | Icon |
|------|------------|------|--------|------|
| Light | `#E8F7EE` | `#0B5B33` | `#9ADBB4` | CheckmarkCircle12Filled |
| Dark | `rgba(107,203,148,0.14)` | `#8FE0B0` | `rgba(107,203,148,0.35)` | CheckmarkCircle12Filled |

#### Cancelled
| Mode | Background | Text | Border | Icon |
|------|------------|------|--------|------|
| Light | `#F0F0F0` | `#616161` | `#C7C7C7` | DismissCircle12Filled |
| Dark | `rgba(255,255,255,0.06)` | `#A0A0A0` | `rgba(255,255,255,0.12)` | DismissCircle12Filled |

#### Blocked / Rework
| Mode | Background | Text | Border | Icon |
|------|------------|------|--------|------|
| Light | `#FDECEA` | `#8E1B12` | `#F1A7A0` | Warning12Filled |
| Dark | `rgba(255,153,164,0.14)` | `#FF99A4` | `rgba(255,153,164,0.38)` | Warning12Filled |

---

## 🔤 Typography Tokens

### Font Family
| Token | Value | Usage |
|-------|-------|-------|
| `--font-ui` | `"Plus Jakarta Sans", "Segoe UI", system-ui, -apple-system, "Inter", sans-serif` | UI text and display |
| `--font-display` | `"Plus Jakarta Sans", "Segoe UI", system-ui, -apple-system, "Inter", sans-serif` | Display headings |
| `--font-mono` | `"Cascadia Mono", "Cascadia Code", Consolas, ui-monospace, "SFMono-Regular", monospace` | Code and numbers |

### Font Weights
| Token | Value | Usage |
|-------|-------|-------|
| `--weight-regular` | `400` | Body text |
| `--weight-medium` | `500` | Caption (Plus Jakarta Sans specific) |
| `--weight-semibold` | `600` | Headings, buttons, labels |
| `--weight-bold` | `700` | Brand wordmark, hero numbers only |

### Type Scale (Fluent)

#### Caption 1
| Property | Value |
|----------|-------|
| Font size | 12px |
| Line height | 16px |
| Font weight | 500 (Medium - khusus Plus Jakarta Sans) |

#### Caption 1 Strong
| Property | Value |
|----------|-------|
| Font size | 12px |
| Line height | 16px |
| Font weight | 600 |

#### Body 1
| Property | Value |
|----------|-------|
| Font size | 14px |
| Line height | 20px |
| Font weight | 400 |

#### Body 1 Strong
| Property | Value |
|----------|-------|
| Font size | 14px |
| Line height | 20px |
| Font weight | 600 |

#### Body 2
| Property | Value |
|----------|-------|
| Font size | 16px |
| Line height | 22px |
| Font weight | 400 |

#### Subtitle 2
| Property | Value |
|----------|-------|
| Font size | 16px |
| Line height | 22px |
| Font weight | 600 |

#### Subtitle 1
| Property | Value |
|----------|-------|
| Font size | 20px |
| Line height | 28px |
| Font weight | 600 |

#### Title 3
| Property | Value |
|----------|-------|
| Font size | 24px |
| Line height | 32px |
| Font weight | 600 |

#### Title 2
| Property | Value |
|----------|-------|
| Font size | 28px |
| Line height | 36px |
| Font weight | 600 |

#### Display
| Property | Value |
|----------|-------|
| Font size | 32px |
| Line height | 40px |
| Font weight | 600 |

### Letter Spacing
| Token | Value | Usage |
|-------|-------|-------|
| `--tracking-display` | `-0.01em` | Display, Title 2, Title 3 |
| `--tracking-subtitle` | `0` | Subtitle 1, Subtitle 2 |
| `--tracking-body` | `0` | Body 1, Body 2 |
| `--tracking-caption-uppercase` | `0.04em` | Caption uppercase |
| `--tracking-mono` | `-0.01em` | Monospace numbers |

---

## 📐 Spacing Tokens

### Base Scale (4px grid)
| Token | Value |
|-------|-------|
| `--space-4` | 4px |
| `--space-8` | 8px |
| `--space-12` | 12px |
| `--space-16` | 16px |
| `--space-24` | 24px |
| `--space-32` | 32px |
| `--space-48` | 48px |

### Component Spacing
| Token | Value | Usage |
|-------|-------|-------|
| `--padding-card` | 24px | Card interior padding |
| `--padding-card-compact` | 16px | Compact card |
| `--padding-content-desktop` | 32px | Page content padding |
| `--padding-content-mobile` | 16px | Mobile content padding |
| `--gap-icon-text` | 8px | Icon to text |
| `--gap-button-group` | 8px | Between buttons |
| `--gap-card-grid` | 16px | Between cards (desktop) |
| `--gap-card-grid-mobile` | 12px | Between cards (mobile) |
| `--gap-form-field` | 12px | Between form fields |

---

## 🔲 Radius Tokens

### Windows 11 Radius Scale
| Token | Value | Usage |
|-------|-------|-------|
| `--radius-button` | 4px | Button, input, tab, icon button, badge |
| `--radius-card` | 8px | Card, panel, table, widget, dropdown, dialog |
| `--radius-sheet` | 12px | Bottom sheet top corners |
| `--radius-pill` | 999px | Avatar, pill, progress bar |
| `--radius-thumbnail` | 8px | Photo thumbnails |

---

## 📏 Sizing Tokens

### Component Heights

#### Desktop
| Token | Value | Usage |
|-------|-------|-------|
| `--height-button-desktop` | 32px | Standard button |
| `--height-input-desktop` | 32px | Text field, select |
| `--height-tab-desktop` | 32px | Tab button |
| `--height-toolbar` | 48px | Toolbar bar |
| `--height-topbar` | 48px | Application topbar |
| `--height-table-row` | 48px | Data table row |
| `--height-table-header` | 40px | Table header |

#### Mobile (Factory Floor)
| Token | Value | Usage |
|-------|-------|-------|
| `--height-button-mobile` | 48px | Minimum touch target |
| `--height-input-mobile` | 48px | Touch-friendly input |
| `--height-mobile-header` | 56px | Mobile header bar |
| `--height-mobile-bottom-nav` | 64px | Bottom navigation |

#### Widths
| Token | Value | Usage |
|-------|-------|-------|
| `--width-sidebar` | 240px | Sidebar navigation |
| `--width-icon-only-button` | 32px | Icon-only button |

### Icon Sizes
| Token | Value | Usage |
|-------|-------|-------|
| `--icon-12` | 12px | Status icons in badges |
| `--icon-16` | 16px | Small buttons, inputs |
| `--icon-20` | 20px | Sidebar, topbar, default |
| `--icon-24` | 24px | Mobile header, primary actions |

---

## 🌟 Elevation & Shadow Tokens

### Light Mode
| Token | Value |
|-------|-------|
| `--shadow-0` | none |
| `--shadow-2` | `0 1px 2px rgba(0,0,0,0.14), 0 0 2px rgba(0,0,0,0.12)` |
| `--shadow-4` | `0 2px 4px rgba(0,0,0,0.14), 0 0 2px rgba(0,0,0,0.12)` |
| `--shadow-8` | `0 4px 8px rgba(0,0,0,0.14), 0 0 2px rgba(0,0,0,0.12)` |
| `--shadow-16` | `0 8px 16px rgba(0,0,0,0.14), 0 0 2px rgba(0,0,0,0.12)` |
| `--shadow-28` | `0 14px 28px rgba(0,0,0,0.24), 0 0 8px rgba(0,0,0,0.20)` |
| `--shadow-64` | `0 32px 64px rgba(0,0,0,0.24), 0 0 8px rgba(0,0,0,0.20)` |

### Dark Mode (increased opacity)
| Token | Value |
|-------|-------|
| `--shadow-0` | none |
| `--shadow-2` | `0 1px 2px rgba(0,0,0,0.40), 0 0 2px rgba(0,0,0,0.40)` |
| `--shadow-4` | `0 2px 4px rgba(0,0,0,0.40), 0 0 2px rgba(0,0,0,0.40)` |
| `--shadow-8` | `0 4px 8px rgba(0,0,0,0.40), 0 0 2px rgba(0,0,0,0.40)` |
| `--shadow-16` | `0 8px 16px rgba(0,0,0,0.40), 0 0 2px rgba(0,0,0,0.40)` |
| `--shadow-28` | `0 14px 28px rgba(0,0,0,0.55), 0 0 8px rgba(0,0,0,0.55)` |
| `--shadow-64` | `0 32px 64px rgba(0,0,0,0.55), 0 0 8px rgba(0,0,0,0.55)` |

### Usage Mapping
| Shadow Level | Usage |
|--------------|-------|
| shadow-0 | Canvas, flat tables |
| shadow-2 | Cards, topbar, sidebar, mobile nav |
| shadow-4 | Card hover, input focus |
| shadow-8 | Tooltip, floating chip |
| shadow-16 | Dropdown, popover, notification |
| shadow-28 | Dialog, modal, bottom sheet |
| shadow-64 | Command palette full-screen |

---

## 🪟 Acrylic Material Tokens

### Light Mode Acrylic
| Token | Value | Purpose |
|-------|-------|--------|
| `--acrylic-tint-light` | `rgba(252, 253, 252, 0.70)` | Base tint |
| `--acrylic-luminosity-light` | `rgba(255, 255, 255, 0.42)` | Luminosity layer |
| `--acrylic-blur` | `60px` | Backdrop blur |
| `--acrylic-saturation` | `125%` | Saturation boost |
| `--acrylic-noise-light` | `0.035` | Noise opacity |
| `--acrylic-inner-border-light` | `rgba(255, 255, 255, 0.72)` | Specular highlight |
| `--acrylic-outer-stroke-light` | `rgba(0, 0, 0, 0.08)` | Outer stroke |
| `--acrylic-scrim-light` | `rgba(0, 0, 0, 0.24)` | Modal scrim |

### Dark Mode Acrylic
| Token | Value | Purpose |
|-------|-------|--------|
| `--acrylic-tint-dark` | `rgba(34, 43, 37, 0.74)` | Matcha-tinted base (#222B25) |
| `--acrylic-luminosity-dark` | `rgba(255, 255, 255, 0.045)` | Subtle luminosity |
| `--acrylic-blur` | `60px` | Backdrop blur |
| `--acrylic-saturation` | `125%` | Saturation boost |
| `--acrylic-noise-dark` | `0.045` | Noise opacity |
| `--acrylic-inner-border-dark` | `rgba(255, 255, 255, 0.09)` | Subtle specular |
| `--acrylic-outer-stroke-dark` | `rgba(0, 0, 0, 0.45)` | Strong outer stroke |
| `--acrylic-scrim-dark` | `rgba(0, 0, 0, 0.48)` | Modal scrim |

---

## ⏱️ Animation Tokens

### Duration
| Token | Value | Usage |
|-------|-------|-------|
| `--duration-hover` | `150ms` | Hover transitions |
| `--duration-pressed` | `100ms` | Press feedback |
| `--duration-flyout` | `200ms` | Dropdown, popover |
| `--duration-dialog` | `250ms` | Dialog, bottom sheet |
| `--duration-skeleton` | `1200ms` | Skeleton shimmer |

### Easing
| Token | Value | Usage |
|-------|-------|-------|
| `--easing-standard` | `cubic-bezier(0.33, 0, 0.67, 1)` | Fluent standard |
| `--easing-decelerate` | `cubic-bezier(0.1, 0.9, 0.2, 1)` | Enter |
| `--easing-accelerate` | `cubic-bezier(0.9, 0.1, 1, 0.2)` | Exit |

---

## 🧪 Loading Skeleton Tokens

### Light Mode
| Token | Value | Usage |
|-------|-------|-------|
| `--skeleton-base-light` | `#EDEDED` | Base skeleton color |
| `--skeleton-highlight-light` | `#F7F7F7` | Shimmer highlight |
| `--skeleton-secondary-light` | `#E0E0E0` | Secondary elements |

### Dark Mode
| Token | Value | Usage |
|-------|-------|-------|
| `--skeleton-base-dark` | `#2E372F` | Matcha-tinted skeleton |
| `--skeleton-highlight-dark` | `#404B42` | Shimmer highlight |
| `--skeleton-secondary-dark` | `#354037` | Secondary elements |

---

## 🎯 Usage Examples

### Token Application Pattern

Tokens are applied using CSS custom properties with the `var()` function:

**Button styling pattern:**
- Background: accent base token
- Text color: accent on-color token
- Border radius: button radius token
- Height: button desktop height token
- Padding: horizontal spacing token
- Font: UI font family token
- Font size and weight: body strong tokens
- Transition: hover duration with standard easing
- Shadow: elevation level 2

**Hover state:**
- Background: accent hover token
- Shadow: elevation level 4

**Focus state:**
- Outline: 2px solid accent base
- Offset: 2px from edge

### Mobile Override Pattern

Media query at max-width 768px applies mobile-specific tokens:
- Height: mobile button height (48px)
- Font size: body 2 size (16px)
- Padding: larger horizontal spacing

---

## ✅ Token Checklist

Sebelum menggunakan token, pastikan:

- [ ] Token imported di root stylesheet
- [ ] Dark mode tokens defined dalam `:root[data-theme="dark"]`
- [ ] Tidak ada hardcoded colors, sizes, atau spacing
- [ ] Mobile overrides menggunakan token mobile
- [ ] Acrylic hanya untuk navigasi dan transient surfaces
- [ ] Status badges menggunakan token dari `design.md` section 1.4
- [ ] Typography menggunakan Plus Jakarta Sans (bukan Segoe sebagai primary)
- [ ] Monospace untuk semua angka finansial dan order IDs

---

## 📚 Related Documentation

- [SewERP design.md](../../../docs/design.md) - Source of truth
- [ACRYLIC-MATERIAL.md](./ACRYLIC-MATERIAL.md) - Acrylic implementation
- [TYPOGRAPHY.md](./TYPOGRAPHY.md) - Font usage guide
- [ACCESSIBILITY.md](./ACCESSIBILITY.md) - WCAG compliance
- [README.md](./README.md) - Main documentation index

---

*Complete Token Reference | SewERP Design System | Last updated: December 2026*