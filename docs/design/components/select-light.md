# Select Component - Light Mode
> Dropdown selection input for choosing from predefined options

## 🎯 Purpose & Usage

**What it is:** Select is a dropdown input that allows users to choose one option from a predefined list. In SewERP, selects handle status filters, process type selection, payment terms, and category choices.

**When to use:**
- Single choice from list (5-50 options): payment terms, provinces, process types
- Status filters (Draft, Production, QC, Shipped)
- Category selection (Jahit, Sablon, Bordir)
- Predefined options with known values

**When NOT to use:**
- **Multiple selections** → Use checkbox group or multi-select
- **Very long lists** → Use autocomplete/combobox with search
- **Free text input** → Use text field

**ERP Context:**
- **Order Form:** Select payment term (NET 30, NET 60, COD)
- **Filter Bar:** Select status to filter orders
- **QC Form:** Select defect type from predefined list

---

## 🎨 Visual Properties

### Appearance Variants

#### Outline (Standard)
- **Visual:** Transparent background, 1px border, label above, chevron icon right
- **Purpose:** Default for all selects
- **Tokens:** `--select-border` (#D1D1D1), `--select-bg` (transparent or #FFFFFF)

### Size Options

#### Desktop Standard
- **Height:** 32px
- **Padding:** 8px horizontal, chevron icon 20px
- **Font:** 14px / 20px
- **Use case:** All desktop forms

#### Mobile Touch
- **Height:** 44px minimum
- **Padding:** 12px horizontal
- **Font:** 16px / 22px
- **Use case:** Mobile forms

### Color Tokens

| Element | Light | Dark | Description |
|---------|-------|------|-------------|
| Border (default) | #D1D1D1 | rgba(255,255,255,0.14) | Neutral stroke |
| Background | transparent or #FFFFFF | transparent or #2A332C | Surface |
| Border (hover) | #3F7D58 | #6BCB94 | Accent preview |
| Border (focus) | #3F7D58 | #6BCB94 | Accent, 2px |
| Border (error) | #C42B1C | #FF99A4 | Danger |
| Selected text | #1A1A1A | #FFFFFF | Chosen value |
| Placeholder | #6B6B6B | #A0A0A0 | Hint text |
| Chevron icon | #5C5C5C | #C7C7C7 | Dropdown indicator |
| Dropdown bg | #FFFFFF | #2A332C | Popover background |
| Option hover | #F9F9F9 | rgba(255,255,255,0.06) | Hover state |
| Option selected | #E8F5EC | rgba(107,203,148,0.14) | Matcha tint |

---

## 🔄 States & Behaviors

### Default (Closed)
- **Visual:** Closed dropdown, placeholder or selected value shown, chevron down
- **Trigger:** Initial render
- **Tokens:** `--select-border`, chevron pointing down

### Hover
- **Visual:** Border changes to accent color
- **Trigger:** Pointer enters
- **Duration:** 150ms transition
- **Tokens:** `--select-border-hover`

### Focus (Closed)
- **Visual:** 2px accent border, chevron remains down
- **Trigger:** Tab key or click
- **Duration:** Instant
- **Tokens:** `--select-border-focus`

### Open (Dropdown Visible)
- **Visual:** Dropdown panel appears below (or above if no space), chevron up
- **Trigger:** Click or Enter/Space key
- **Duration:** 200ms fade-in
- **Tokens:** Dropdown uses `--color-bg-surface`, shadow-16

### Option Hover (In Dropdown)
- **Visual:** Hovered option gets subtle background
- **Trigger:** Mouse over option or arrow key navigation
- **Duration:** 150ms transition
- **Tokens:** `--color-bg-hover`

### Option Selected
- **Visual:** Selected option shows checkmark icon, Matcha tint background
- **Trigger:** Current selection
- **Duration:** Static
- **Tokens:** Matcha tint, checkmark icon

### Error
- **Visual:** Red border, error message below
- **Trigger:** Validation fails
- **Duration:** Static until corrected
- **Tokens:** `--select-border-error`, error text below

### Disabled
- **Visual:** Muted background, low-contrast text, cursor not-allowed
- **Trigger:** Disabled attribute
- **Duration:** Static
- **Tokens:** `--select-bg-disabled`, `--color-text-disabled`

---

## 📐 Layout & Spacing

**Select Input:**
- Height: 32px desktop, 44px mobile
- Padding: 8px horizontal (desktop), 12px (mobile)
- Border: 1px default, 2px focus
- Radius: 4px
- Chevron: 20px ChevronDown icon, right-aligned, 8px from edge

**Dropdown Panel:**
- Max height: 300px (8-10 options visible), scrollable
- Width: Matches select width (or wider if needed)
- Padding: 4px vertical
- Border radius: 4px
- Shadow: 0 4px 16px rgba(0,0,0,0.12)
- Position: Below select (8px gap) or above if no space

**Option:**
- Height: 32px
- Padding: 8px 12px
- Font: 14px / 20px
- Checkmark: 16px icon, 8px gap from text

**Label:**
- Position: Above select, 4px gap
- Font: 12px / 16px SemiBold

**External Spacing:**
- Between fields: 16px vertical gap

---

## ♿ Accessibility Requirements

**Contrast:** Text must meet 4.5:1
**Screen Reader:** `role="combobox"`, `aria-expanded`, `aria-controls`, `aria-activedescendant`
**Keyboard:**
- Tab: Focus select
- Space/Enter: Open dropdown
- Arrow Up/Down: Navigate options
- Escape: Close dropdown
- Type: Search options (type-ahead)
**Touch:** 44px minimum height on mobile

---

## 🎯 Usage Rules

### Mandatory Requirements
1. **Labels required:** Every select needs visible label above
2. **Clear options:** Option text should be concise and distinct
3. **Default selection:** Consider providing sensible default

### Best Practices

**Do:**
- Use for 5-50 options (fewer → radio, more → autocomplete)
- Sort options logically (alphabetical, by frequency)
- Show selected value clearly
- Provide placeholder ("Select payment term...")
- Show checkmark on selected option
- Enable type-ahead search

**Don't:**
- Use for 2-4 options (use radio buttons instead)
- Use for >50 options without search
- Forget keyboard navigation
- Make options too long (truncate if needed)

---

## 📱 Platform-Specific Adaptations

**Mobile:** 44px height, 16px font, native picker or custom dropdown
**Desktop:** 32px height, 14px font, custom dropdown
**Dark Mode:** Light border, light text, dark dropdown background

---

## 🏭 ERP-Specific Guidelines

**Payment Term Select (Order Form):**
- Options: NET 30, NET 60, COD, Prepaid
- Default: NET 30
- Label: "Payment Term *"

**Status Filter (Order List):**
- Options: All, Draft, Production, QC, Shipped, Delivered
- Default: All
- Shows count per status (optional)

**Process Type (Production):**
- Options: Jahit, Sablon, Bordir, Kombinasi
- Multi-select variant for combination

---

## 🔗 Related Components

**Alternatives:**
- **Radio buttons:** 2-4 options, always visible
- **Checkbox group:** Multiple selections
- **Autocomplete:** >50 options, needs search
- **Combobox:** Hybrid select + text input

---

## 📊 Implementation Checklist

- [ ] Select height 32px desktop, 44px mobile
- [ ] Label above select, 4px gap
- [ ] Border 1px default, 2px focus (Matcha)
- [ ] Chevron icon 20px, right-aligned
- [ ] Dropdown max height 300px, scrollable
- [ ] Options 32px height, 8px padding
- [ ] Selected option shows checkmark
- [ ] Hover state on options
- [ ] Keyboard navigation (arrows, type-ahead)
- [ ] Screen reader: role="combobox", aria attributes
- [ ] Error state red border and message
- [ ] Disabled state muted colors
- [ ] Dark mode light borders and text
- [ ] Placeholder never used as label

---

*Theme: Matcha Primary 🍵 Light Mode | Framework-Agnostic Specification*
