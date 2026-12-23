# Toolbar (Light Mode)
> Horizontal container grouping related action buttons and controls

## 🎯 Purpose & Usage

**What it is:** A Toolbar is a horizontal container that groups related action buttons, toggle buttons, dropdowns, and other controls for quick access.

**When to use:** Group related actions (formatting, view controls, table actions); persistent action bar; editor controls; data table operations; page-level actions; filter controls.

**When NOT to use:** Primary navigation (use nav menu); form submission (use form buttons); single action (use standalone button); vertical action list (use menu).

**ERP Context:** Invoice actions toolbar (Save, Print, Email, Void), data table toolbar (Export, Filter, Search), report toolbar (Date Range, Refresh, Download).

## 🎨 Visual Properties

### Appearance Variants
- **Standard Toolbar:** mochi-soft background, 1px mochi-border, groups separated by dividers
- **Elevated Toolbar:** sakura-primary background, mochi-shadow-md, no border
- **Transparent Toolbar:** transparent background, no border, minimal style
- **Sticky Toolbar:** Sticks to top on scroll, mochi-shadow-lg

### Size Options
- **Small:** 32px height, compact buttons, 4px padding
- **Medium:** 48px height, standard buttons, 8px padding (default)
- **Large:** 64px height, large buttons, 12px padding

### Color Tokens
| Element | Light Token | Dark Token |
|---------|-------------|------------|
| Background | mochi-soft | mochi-soft-dark |
| Border | mochi-border | mochi-border-dark |
| Divider | mochi-border | mochi-border-dark |
| Shadow (elevated) | mochi-shadow-md | mochi-shadow-dark-md |
| Button background | transparent | transparent |
| Button hover | mochi-hover | mochi-hover-dark |

## 🔄 States & Behaviors

**Default:** Horizontal layout, 8px padding, buttons with 4px gap, dividers between groups
**Overflow:** Buttons wrap or collapse into overflow menu (•••) on narrow screens
**Sticky:** Sticks to top on scroll, shadow increases
**Responsive:** Collapses to hamburger menu on mobile

## 📐 Layout & Spacing

**Padding:** Small 4px, Medium 8px, Large 12px
**Button gap:** 4px between buttons
**Group gap:** 8px between groups, divider in between
**Divider height:** 60% of toolbar height
**Icon size:** Match button size (20px medium, 16px small, 24px large)

## ♿ Accessibility Requirements

**Contrast:** 4.5:1 button text/icons
**Keyboard:** Tab through buttons, Enter/Space activates
**Screen Reader:** `<nav role="toolbar" aria-label="[Toolbar Name]">`, buttons have descriptive labels
**Touch:** 44×44px minimum button targets on mobile

## 🎯 Usage Rules

**Mandatory:** Group related actions, provide aria-label, responsive overflow

**Do:** Group logically, dividers between groups, consistent button sizes, icons for quick recognition, tooltips for icon-only buttons

**Don't:** Too many actions (use overflow menu), unrelated actions grouped, different button sizes, toolbar for navigation

## 📱 Platform-Specific Adaptations

**Mobile:** Collapses to hamburger menu, essential actions visible, overflow menu for rest, 48px minimum height
**Desktop:** Full toolbar visible, hover states, 48px height, keyboard shortcuts in tooltips

## 🏭 ERP-Specific Guidelines

**Invoice Toolbar:** Save, Print, Email, Void (destructive) | Duplicate, Attach | Help
**Data Table Toolbar:** Export, Filter, Search | Refresh, Settings
**Report Toolbar:** Date Range, Refresh | Download PDF, Download Excel, Email | Print
**Editor Toolbar:** Bold, Italic, Underline | Align Left, Center, Right | Undo, Redo

## 🔗 Related Components

Button, Icon Button, Toggle Button, Dropdown, Divider, Menu Button

## 📊 Implementation Checklist

- [ ] Horizontal layout with groups
- [ ] Dividers between groups
- [ ] 4px button gaps
- [ ] Responsive overflow menu
- [ ] role="toolbar" with aria-label
- [ ] 44×44px touch targets mobile
- [ ] Tooltips for icon-only buttons
- [ ] Consistent button sizes
