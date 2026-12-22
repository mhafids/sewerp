# Toolbar (Dark Mode)
> Horizontal container grouping related action buttons and controls in dark theme

## 🎯 Purpose & Usage

**What it is:** A Toolbar groups related action buttons, toggle buttons, dropdowns, and controls for quick access. Dark mode variant optimized for low-light environments.

**When to use:** Group related actions; persistent action bar; editor controls; data table operations; page-level actions; filter controls; 24/7 operations; night shift interfaces.

**When NOT to use:** Primary navigation; form submission; single action; vertical action list; bright environments (use light mode).

**ERP Context:** Night shift invoice actions, 24/7 monitoring controls, after-hours report toolbars.

## 🎨 Visual Properties

### Appearance Variants
- **Standard Toolbar:** mochi-soft-dark background, 1px mochi-border-dark enhanced, groups separated by dividers at 20% opacity
- **Elevated Toolbar:** anmitsu-elevated background, mochi-shadow-dark-md, 2px border
- **Transparent Toolbar:** transparent background, no border, minimal style
- **Sticky Toolbar:** Sticks to top on scroll, enhanced mochi-shadow-dark-lg

### Size Options
- **Small:** 32px height, compact buttons, 4px padding
- **Medium:** 48px height, standard buttons, 8px padding (default)
- **Large:** 64px height, large buttons, 12px padding

### Color Tokens
| Element | Light Token | Dark Token |
|---------|-------------|------------|
| Background | mochi-soft | mochi-soft-dark |
| Border | mochi-border | mochi-border-dark |
| Divider | mochi-border | mochi-border-dark (20% opacity) |
| Shadow (elevated) | mochi-shadow-md | mochi-shadow-dark-md |
| Button background | transparent | transparent |
| Button hover | mochi-hover | mochi-hover-dark |
| Button glow | none | matcha-glow-dark (on hover) |

## 🔄 States & Behaviors

**Default:** Horizontal layout, 8px padding, buttons with 4px gap, dividers between groups at 20% opacity
**Overflow:** Buttons wrap or collapse into overflow menu (•••) on narrow screens
**Sticky:** Sticks to top on scroll, shadow increases, enhanced glow
**Responsive:** Collapses to hamburger menu on mobile with anmitsu-backdrop

## 📐 Layout & Spacing

**Padding:** Small 4px, Medium 8px, Large 12px
**Button gap:** 4px between buttons
**Group gap:** 8px between groups, divider in between
**Divider height:** 60% of toolbar height, 20% opacity
**Icon size:** Match button size (20px medium, 16px small, 24px large)
**Glow offset:** 2px for button hover glow

## ♿ Accessibility Requirements

**Contrast:** 7:1 button text/icons (WCAG AAA dark mode), 10:1 target for night shift
**Keyboard:** Tab through buttons with glowing focus rings, Enter/Space activates
**Screen Reader:** `<nav role="toolbar" aria-label="[Toolbar Name]">`, buttons have descriptive labels
**Touch:** 44×44px minimum button targets on mobile
**Glow:** Enhancement only, does not replace contrast

## 🎯 Usage Rules

**Mandatory:** Group related actions, provide aria-label, responsive overflow, 7:1 contrast in dark mode

**Do:** Enhanced button contrast, subtle glow on hover, 20% opacity dividers, consistent button sizes, icons with enhanced visibility, tooltips with anmitsu-elevated background

**Don't:** Pure white icons (use matcha-primary-light), rely on glow alone, reduce contrast below 7:1, too many actions without overflow

## 📱 Platform-Specific Adaptations

**Mobile:** Collapses to hamburger menu, essential actions visible, overflow with anmitsu-backdrop, 48px minimum height, haptic feedback
**Desktop:** Full toolbar visible, hover with glow, 48px height, keyboard shortcuts in tooltips
**Dark Mode:** mochi-soft-dark background, enhanced borders, 20% opacity dividers, button hover glow, 0.6 disabled opacity, focus rings with glow

## 🏭 ERP-Specific Guidelines

**Night Shift Invoice Toolbar:** Save, Print, Email, Void (with confirmation) | Duplicate, Attach | Help - Enhanced contrast (10:1) for warehouse tablets
**24/7 Monitoring Toolbar:** Refresh, Filter, Alert Settings | Export, Print - Icons with glow on hover, real-time status indicators
**After-Hours Report Toolbar:** Date Range, Refresh | Download PDF, Excel, Email | Print - Enhanced visibility for financial review
**Evening Editor Toolbar:** Bold, Italic, Underline | Align Left, Center, Right | Undo, Redo - Glow effects on active formatting states

## 🔗 Related Components

Button (Dark), Icon Button (Dark), Toggle Button (Dark), Dropdown (Dark), Divider (Dark), Menu Button (Dark)

## 📊 Implementation Checklist

- [ ] Horizontal layout with groups
- [ ] Dividers at 20% opacity between groups
- [ ] 4px button gaps
- [ ] Responsive overflow menu
- [ ] role="toolbar" with aria-label
- [ ] 7:1 contrast for buttons (WCAG AAA)
- [ ] Subtle glow on button hover
- [ ] 44×44px touch targets mobile
- [ ] Tooltips with anmitsu-elevated background
- [ ] Consistent button sizes
- [ ] Night shift enhanced contrast (10:1)
- [ ] Focus rings with glow
