# Select Component - Dark Mode
> Dropdown selection input for choosing from predefined options

## 🎯 Purpose & Usage

**What it is:** Select is a dropdown input in dark mode that allows users to choose one option from a predefined list with high contrast. In SewERP, selects handle status filters, process type selection, and category choices during night operations.

**When to use:**
- Single choice from list during night shift
- Status filters in dark mode
- Category selection in evening operations
- Predefined options with high visibility

**When NOT to use:**
- **Multiple selections** → Use checkbox group
- **Very long lists** → Use autocomplete with search
- **Free text** → Use text field

**ERP Context:**
- **Night Order Form:** Select payment term with high contrast
- **Evening Filter Bar:** Select status to filter orders
- **QC Form After Hours:** Select defect type from list

---

## 🎨 Visual Properties

### Appearance Variants

#### Outline (Standard)
- **Visual:** Transparent background, 1px light border, label above, light chevron
- **Purpose:** Default for all selects in dark mode
- **Tokens:** `--select-border` (rgba(255,255,255,0.14)), `--select-bg` (transparent or #2A332C)

### Size Options

#### Desktop Standard
- **Height:** 32px
- **Padding:** 8px horizontal
- **Font:** 14px / 20px white text
- **Use case:** All desktop forms

#### Mobile Touch
- **Height:** 44px minimum
- **Padding:** 12px horizontal
- **Font:** 16px / 22px white text
- **Use case:** Mobile forms, night shift

### Color Tokens

| Element | Light | Dark | Description |
|---------|-------|------|-------------|
| Border (default) | #D1D1D1 | rgba(255,255,255,0.14) | Light stroke |
| Background | transparent or #FFFFFF | transparent or #2A332C | Dark surface |
| Border (hover) | #3F7D58 | #6BCB94 | Light accent |
| Border (focus) | #3F7D58 | #6BCB94 | Light accent, 2px |
| Border (error) | #C42B1C | #FF99A4 | Light red |
| Selected text | #1A1A1A | #FFFFFF | White chosen value |
| Placeholder | #6B6B6B | #A0A0A0 | Light hint |
| Chevron icon | #5C5C5C | #C7C7C7 | Light indicator |
| Dropdown bg | #FFFFFF | #2A332C | Dark popover |
| Option hover | #F9F9F9 | rgba(255,255,255,0.06) | Light overlay |
| Option selected | #E8F5EC | rgba(107,203,148,0.14) | Light Matcha tint |

---

## 🔄 States & Behaviors

### Default (Closed)
- **Visual:** Closed dropdown, white text, light chevron down
- **Trigger:** Initial render
- **Tokens:** Light border, light chevron

### Hover
- **Visual:** Border changes to light accent
- **Trigger:** Pointer enters
- **Duration:** 150ms transition
- **Tokens:** Light Matcha border

### Focus (Closed)
- **Visual:** 2px light accent border
- **Trigger:** Tab key or click
- **Duration:** Instant
- **Tokens:** Light Matcha focus

### Open (Dropdown Visible)
- **Visual:** Dark dropdown panel appears, light chevron up
- **Trigger:** Click or Enter/Space
- **Duration:** 200ms fade-in
- **Tokens:** Dark surface background, shadow

### Option Hover
- **Visual:** Light overlay on hovered option
- **Trigger:** Mouse or arrow keys
- **Duration:** 150ms transition
- **Tokens:** Light hover overlay

### Option Selected
- **Visual:** Light Matcha tint, checkmark icon
- **Trigger:** Current selection
- **Duration:** Static
- **Tokens:** Light Matcha tint, light checkmark

### Error
- **Visual:** Light red border, error message below
- **Trigger:** Validation fails
- **Duration:** Static until corrected
- **Tokens:** Light red border and text

### Disabled
- **Visual:** Dark muted background, low-contrast text
- **Trigger:** Disabled attribute
- **Duration:** Static
- **Tokens:** Dark muted colors

---

## 📐 Layout & Spacing

**Select Input:**
- Height: 32px desktop, 44px mobile
- Padding: 8px horizontal (desktop), 12px (mobile)
- Border: 1px light default, 2px light focus
- Radius: 4px
- Chevron: 20px light ChevronDown icon, right-aligned

**Dropdown Panel:**
- Max height: 300px, scrollable
- Width: Matches select width
- Padding: 4px vertical
- Border radius: 4px
- Shadow: Stronger for dark mode
- Position: Below select (8px gap) or above

**Option:**
- Height: 32px
- Padding: 8px 12px
- Font: 14px / 20px white text
- Checkmark: 16px light icon

**Label:**
- Position: Above select, 4px gap
- Font: 12px / 16px SemiBold, light color

**External Spacing:**
- Between fields: 16px vertical gap

---

## ♿ Accessibility Requirements

**Contrast:** White text on dark background = 15.8:1 ✅ WCAG AAA
**Screen Reader:** `role="combobox"`, `aria-expanded`, `aria-controls`
**Keyboard:** Tab, Space/Enter, Arrows, Escape, Type-ahead
**Touch:** 44px minimum height

---

## 🎯 Usage Rules

### Mandatory Requirements
1. **Labels required:** Visible label above with light color
2. **Clear options:** White text for readability
3. **High contrast:** Light borders and text on dark backgrounds

### Best Practices

**Do:**
- Use light borders (rgba(255,255,255,0.14))
- Show white text for selected value
- Light chevron icon for visibility
- Dark dropdown background with light text
- Light Matcha for focus and selection

**Don't:**
- Use dark borders on dark backgrounds
- Use low-contrast colors
- Forget keyboard navigation

---

## 📱 Platform-Specific Adaptations

**Mobile:** 44px height, 16px white font, high contrast
**Desktop:** 32px height, 14px white font
**Dark Mode:** Light borders, light text, dark dropdown, high contrast

---

## 🏭 ERP-Specific Guidelines

**Night Payment Term Select:**
- Options with white text
- Light border and chevron
- Dark dropdown with light options

**Evening Status Filter:**
- High contrast for night shift
- Light Matcha for selected
- White text throughout

**QC Form After Hours:**
- Large 44px mobile select
- Light colors for visibility
- Dark dropdown panel

---

## 🔗 Related Components

**Alternatives:**
- **Radio buttons:** 2-4 options
- **Checkbox group:** Multiple selections
- **Autocomplete:** >50 options

---

## 📊 Implementation Checklist

- [ ] Select height 32px desktop, 44px mobile
- [ ] Light label above select (light gray #C7C7C7)
- [ ] Light border 1px default, 2px focus (light Matcha)
- [ ] Light chevron icon 20px, right-aligned
- [ ] Dark dropdown background (#2A332C)
- [ ] White text for options
- [ ] Light hover overlay on options
- [ ] Light Matcha tint for selected option
- [ ] Light checkmark icon on selected
- [ ] Keyboard navigation functional
- [ ] Screen reader: role="combobox", aria attributes
- [ ] Error state light red border and message
- [ ] Disabled state dark muted colors
- [ ] High contrast verified for night operations
- [ ] Placeholder uses light color (#A0A0A0)

---

*Theme: Matcha Primary 🍵 Dark Mode | Framework-Agnostic Specification*
*High contrast light borders and text for night shift operations*
