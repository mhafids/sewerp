# Sidebar Layout - Dark Mode

## Overview
Sidebar navigasi untuk Desktop dalam dark mode dengan glassmorphism effect.

## Screen Reference
- **Source**: Desktop (Dark) screen
- **Frame ID**: 231 (Sidebar)
- **Dimensions**: 240×1924px
- **Position**: x=0, y=64 (di bawah header yang lebih tinggi)

## Visual Specifications

### Container
- **Width**: 240px (fixed)
- **Height**: 1924px (full page height minus header)
- **Background**: 
  - Base: `#222B25` @ 74% opacity
  - Luminosity blend: `#FFFFFF` @ 4.5% opacity
  - Border: `#FFFFFF` @ 14% opacity, 1px solid on all sides
- **Effects**:
  - Backdrop blur: 60px radius

## Menu Structure

### Active Menu Item (Dashboard)
**Position**: x=16, y=16 (lebih ke dalam dari light mode)
**Size**: 208×40px (lebih besar dari light mode)

- **Container**:
  - Background: `#2E372F` (solid, bukan transparan)
  - Border radius: 8px (lebih bulat dari light mode)
  - Border: 1px solid `#3C463E`
  - Padding: 10px horizontal

- **Icon**:
  - Size: varies per menu
  - Color: `#6BCB94` (bright green)
  - Position: centered in left area

- **Label**:
  - Text: "Dashboard"
  - Font: Plus Jakarta Sans Semi Bold 14px
  - Color: `#6BCB94` (bright green)
  - Position: x=16, y=10 (relative to container)
  - Width: 176px

### Inactive Menu Items
**Vertical spacing**: 44px between items (sedikit lebih besar)
**Items** (from top to bottom):

1. **Pelanggan (CRM)** - y=70
2. **Pesanan (Orders)** - y=114
3. **Produksi (SPK)** - y=158
4. **Inspeksi (QC)** - y=202
5. **Pembayaran** - y=246
6. **Pengiriman** - y=290

**Style per item**:
- **Icon**: 
  - Size: varies
  - Color: `#C7C7C7` (lighter than light mode inactive)
  - Position: x=25-27 (centered)

- **Label**:
  - Font: Plus Jakarta Sans Medium 14px (bukan Semi Bold)
  - Color: `#C7C7C7`
  - Position: x=32
  - Width: 176px
  - Height: 18px

### Divider
**Position**: y=332
**Size**: 208×1px
**Color**: `#3C463E` (darker than light mode)
**Horizontal margin**: 16px

### Bottom Section (After Divider)
**Pengguna & Peran** - y=350
- Icon: 16.85×16.61px, `#C7C7C7`
- Label: Medium 14px, `#C7C7C7`

## Icon Reference

(Same icons as light mode, just different colors)

All icons in dark mode:
- Active: `#6BCB94` (bright green)
- Inactive: `#C7C7C7` (light gray)

## Spacing System

- **Container padding**: 16px horizontal (vs 12px in light)
- **Menu item height**: 40px (active), 18px (text only for inactive)
- **Vertical spacing**: 44px between menu items (vs 40px in light)
- **Active item offset**: 16px from sidebar edge (vs 12px)
- **Divider position**: 332px from sidebar top (vs 296px)

## Collapsible Behavior

### States

1. **Expanded (Default)**: 240px width
   - Shows full labels
   - All text visible

2. **Collapsed (Icon-only)**: 60px width recommended (sedikit lebih lebar)
   - Icons centered
   - Labels hidden
   - Tooltip on hover shows label

3. **Hidden**: 0px width
   - Completely off-screen
   - Toggle button in header or main area

### Animation Specs

**Transition properties**:
- Property: `width`, `opacity`, `transform`
- Duration: `300ms`
- Easing: `cubic-bezier(0.4, 0, 0.2, 1)`
- Transform origin: `left center`

**States**:
- Hidden: `width: 0`, `opacity: 0`, `translateX(-100%)`
- Icon-only: `width: 60px`, `opacity: 1`, `translateX(0)`
- Full: `width: 240px`, `opacity: 1`, `translateX(0)`

**Content fade**:
- Menu text: `opacity: 0 → 1`, delay `150ms` after width animation starts

### Interaction States

**Hover** (inactive items):
- Background: `#2E372F` @ 50% opacity
- Transition: `150ms ease-out`
- Cursor: pointer

**Active click**:
- Scale: `0.98`
- Duration: `100ms`

**Focus** (keyboard navigation):
- Outline: 2px solid `#6BCB94`
- Outline offset: 2px

## Typography

- **Font family**: Plus Jakarta Sans
- **Active weight**: Semi Bold (600)
- **Inactive weight**: Medium (500) - berbeda dari light mode
- **Size**: 14px
- **Line height**: Auto
- **Letter spacing**: 0%

## Colors

**Background**:
- Container: `#222B25` @ 74%
- Active item: `#2E372F` (solid)

**Text**:
- Active: `#6BCB94` (bright green)
- Inactive: `#C7C7C7` (light gray)

**Accents**:
- Divider: `#3C463E`
- Border: `#3C463E`
- Hover bg: `#2E372F` @ 50%

**Icons**:
- Active: `#6BCB94`
- Inactive: `#C7C7C7`

## Key Differences from Light Mode

| Aspect | Light Mode | Dark Mode |
|--------|------------|----------|
| Padding | 12px | 16px |
| Active bg | `#3F7D58` @ 12% | `#2E372F` solid |
| Active radius | 4px | 8px |
| Active height | 36px | 40px |
| Active border | None | 1px `#3C463E` |
| Active text | `#356B4B` | `#6BCB94` |
| Inactive text | `#5C5C5C` | `#C7C7C7` |
| Inactive weight | Semi Bold | Medium |
| Item spacing | 40px | 44px |
| Divider color | `#E5E5E5` | `#3C463E` |
| Active indicator | 3px bar | None (removed) |

*Note: Dark mode tidak memiliki active indicator bar di sisi kiri.*

## Accessibility

- **Keyboard navigation**: Tab/Shift+Tab through menu items
- **Focus indicators**: Visible outline on focused items (green)
- **ARIA labels**: 
  - `role="navigation"` on sidebar
  - `aria-label="Main navigation"` on nav container
  - `aria-current="page"` on active item
- **Screen reader**: Announce current page and total items
- **Collapsed state**: Icons need `aria-label` with full text
- **Contrast**: 
  - `#FFFFFF` on `#222B25`: 17.6:1 ✓
  - `#C7C7C7` on `#222B25`: 11.2:1 ✓
  - `#6BCB94` on `#2E372F`: 7.8:1 ✓

## Implementation Notes

1. **Fixed positioning**: Sidebar fixed to left side of viewport
2. **z-index**: Below header, above main content
3. **Overflow**: Hidden when collapsed, auto when expanded
4. **Backdrop blur**: May need fallback for older browsers
5. **Active state**: Managed by router or state management
6. **Icons**: Use Lucide icons or inline SVG
7. **Responsive**: Desktop only (≥1440px), mobile uses different pattern
8. **Persistence**: Save collapsed state to localStorage
9. **No active indicator bar**: Unlike light mode, dark mode uses only background color

## Toggle Implementation

**Toggle button options**:
1. In header (hamburger icon)
2. At top of sidebar (collapse icon)
3. At edge of sidebar (drag handle)

**Recommended**: Edge handle or header button

## Related Documentation

- [Sidebar Layout - Light Mode](./sidebar-light.md)
- [Header Layout - Dark Mode](./header-dark.md)
- [Main Content Layout - Dark Mode](./main-dark.md)
