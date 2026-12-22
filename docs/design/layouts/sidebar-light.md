# Sidebar Layout - Light Mode

## Overview
Sidebar navigasi untuk Desktop dalam light mode dengan glassmorphism effect.

## Screen Reference
- **Source**: Desktop screen (Light Mode)
- **Frame ID**: 22 (Sidebar)
- **Dimensions**: 240×1924px
- **Position**: x=0, y=48 (di bawah header)

## Visual Specifications

### Container
- **Width**: 240px (fixed)
- **Height**: 1924px (full page height minus header)
- **Background**: 
  - Base: `#FCFDFC` @ 80% opacity
  - Border: `#FFFFFF` @ 72% opacity, 1px solid on all sides
  - Overlay: `#FFFFFF` @ 3.5% opacity (noise texture)
- **Effects**:
  - Backdrop blur: 60px radius
  - Drop shadow #1: `rgba(0,0,0,0.14)`, offset 0,1px, blur 2px
  - Drop shadow #2: `rgba(0,0,0,0.12)`, offset 0,0px, blur 2px
- **Right border**: 
  - Hairline: 1px solid `rgba(0,0,0,0.078)`
  - Position: x=239 (right edge)

## Menu Structure

### Active Menu Item (Dashboard)
**Position**: x=12, y=12
**Size**: 216×36px

- **Container**:
  - Background: `#3F7D58` @ 12% opacity
  - Border radius: 4px
  - Padding: 8px horizontal

- **Active Indicator**:
  - Size: 3×16px
  - Background: `#3F7D58` (solid)
  - Border radius: 999px
  - Position: x=0, y=10 (relative to container)

- **Icon**:
  - Size: 15×15.83px
  - Color: `#356B4B`
  - Position: x=14.5, y=10 (relative to container)

- **Label**:
  - Text: "Dashboard"
  - Font: Plus Jakarta Sans Semi Bold 14px
  - Color: `#356B4B`
  - Position: x=40, y=8 (relative to container)
  - Width: 160px

### Inactive Menu Items
**Vertical spacing**: 40px between items
**Items** (from top to bottom):

1. **Pelanggan (CRM)** - y=60
2. **Pesanan (Orders)** - y=100
3. **Produksi (SPK)** - y=140
4. **Inspeksi (QC)** - y=180
5. **Pembayaran** - y=220
6. **Pengiriman** - y=260

**Style per item**:
- **Icon**: 
  - Size: varies (13-17px range)
  - Color: `#5C5C5C`
  - Position: x=25-27 (centered in 42px space)

- **Label**:
  - Font: Plus Jakarta Sans Semi Bold 14px
  - Color: `#5C5C5C`
  - Position: x=52
  - Width: 160px
  - Height: 20px

### Divider
**Position**: y=296
**Size**: 216×1px
**Color**: `#E5E5E5`
**Horizontal margin**: 12px

### Bottom Section (After Divider)
**Pengguna & Peran** - y=313
- Icon: 16.85×16.61px, `#5C5C5C`
- Label: Semi Bold 14px, `#5C5C5C`

## Icon Reference

All icons from design:
- Dashboard: 15×15.83px (home grid icon)
- CRM: 16.67×14.17px (users icon)
- Orders: 13.33×16.67px (document icon)
- Production: 15×15px (factory/gear icon)
- QC: 16.67×17.5px (check shield icon)
- Billing: 16.67×11.67px (credit card icon)
- Fulfillment: 15×15.83px (truck/delivery icon)
- Users: 16.85×16.61px (user group icon)

## Spacing System

- **Container padding**: 12px horizontal
- **Menu item height**: 36px (active), 20px (text only for inactive)
- **Vertical spacing**: 40px between menu items
- **Icon-to-text spacing**: ~26px (icon center at ~26px, text at 52px)
- **Active indicator offset**: 10px from top of container
- **Divider position**: 296px from sidebar top

## Collapsible Behavior

### States

1. **Expanded (Default)**: 240px width
   - Shows full labels
   - Shows active indicator
   - All text visible

2. **Collapsed (Icon-only)**: 56-60px width recommended
   - Icons centered
   - Labels hidden
   - Active indicator visible
   - Tooltip on hover shows label

3. **Hidden**: 0px width
   - Completely off-screen
   - Toggle button in header or main area

### Animation Specs

**Transition properties**:
- Property: `width`, `opacity`, `transform`
- Duration: `300ms`
- Easing: `cubic-bezier(0.4, 0, 0.2, 1)` or `ease-out`
- Transform origin: `left center`

**States**:
- Hidden: `width: 0`, `opacity: 0`, `translateX(-100%)`
- Icon-only: `width: 56px`, `opacity: 1`, `translateX(0)`
- Full: `width: 240px`, `opacity: 1`, `translateX(0)`

**Content fade**:
- Menu text: `opacity: 0 → 1`, delay `150ms` after width animation starts
- Active indicator: `scale: 0 → 1`, synchronized with container

### Interaction States

**Hover** (inactive items):
- Background: `#3F7D58` @ 6% opacity
- Transition: `150ms ease-out`
- Cursor: pointer

**Active click**:
- Scale: `0.98`
- Duration: `100ms`

**Focus** (keyboard navigation):
- Outline: 2px solid `#3F7D58`
- Outline offset: 2px

## Typography

- **Font family**: Plus Jakarta Sans
- **Weight**: Semi Bold (600)
- **Size**: 14px
- **Line height**: Auto
- **Letter spacing**: 0%

## Colors

**Background**:
- Container: `#FCFDFC` @ 80%
- Active item: `#3F7D58` @ 12%

**Text**:
- Active: `#356B4B`
- Inactive: `#5C5C5C`

**Accents**:
- Active indicator: `#3F7D58` (solid)
- Divider: `#E5E5E5`
- Border/hairline: `rgba(0,0,0,0.078)`

**Icons**:
- Active: `#356B4B`
- Inactive: `#5C5C5C`

## Accessibility

- **Keyboard navigation**: Tab/Shift+Tab through menu items
- **Focus indicators**: Visible outline on focused items
- **ARIA labels**: 
  - `role="navigation"` on sidebar
  - `aria-label="Main navigation"` on nav container
  - `aria-current="page"` on active item
- **Screen reader**: Announce current page and total items
- **Collapsed state**: Icons need `aria-label` with full text

## Implementation Notes

1. **Fixed positioning**: Sidebar fixed to left side of viewport
2. **z-index**: Below header, above main content
3. **Overflow**: Hidden when collapsed, auto when expanded
4. **Backdrop blur**: May need fallback for older browsers
5. **Active state**: Managed by router or state management
6. **Icons**: Use Lucide icons or inline SVG
7. **Responsive**: Desktop only (≥1440px), mobile uses different pattern
8. **Persistence**: Save collapsed state to localStorage

## Toggle Implementation

**Toggle button options**:
1. In header (hamburger icon)
2. At top of sidebar (collapse icon)
3. At edge of sidebar (drag handle)

**Recommended**: Edge handle or header button

## Related Documentation

- [Sidebar Layout - Dark Mode](./sidebar-dark.md)
- [Header Layout - Light Mode](./header-light.md)
- [Main Content Layout - Light Mode](./main-light.md)
