# Checkbox Component - Dark Mode
> Multi-select control for enabling multiple independent binary options

## 🎯 Purpose & Usage

**What it is:** Checkbox is a selection control that allows users to select zero, one, or multiple options from a list. Each checkbox operates independently, enabling non-exclusive choices. In SewERP, checkboxes handle bulk operations and multi-criteria filtering.

**When to use:**
- Bulk selection: selecting multiple orders for batch printing, mass status updates
- Multi-option filters: filtering by multiple process types (Jahit + Sablon + Bordir simultaneously)
- Feature toggles: enabling multiple notification channels, selecting multiple export formats

**When NOT to use:**
- **Single exclusive choice from list** → Use radio buttons when only one option can be selected
- **Binary on/off setting** → Use switch component for immediate-effect toggles (enable notifications, dark mode)

**ERP Context:**
- **Order List (Desktop):** Checkbox in table header for "select all", individual row checkboxes for bulk operations (print SPK for 5 selected orders)
- **Filter Panel (Desktop/Mobile):** Multiple process type checkboxes (□ Jahit □ Sablon □ Bordir), multiple status filters
- **Settings (Desktop/Mobile):** Notification preferences (□ Email □ WhatsApp □ SMS), export format options

---

## 🎨 Visual Properties

### Appearance Variants

#### Standard Checkbox
- **Visual:** 16px square box with 1px light border, 4px radius, dark checkmark on light Matcha background when selected
- **Purpose:** Default for all checkbox use cases
- **Tokens:** `--checkbox-border` (rgba(255,255,255,0.14)), `--checkbox-bg-checked` (#6BCB94), `--checkbox-check` (#0B120F)
- **Priority:** Standard visual weight, clear interactive affordance on dark surface

### Size Options

#### Desktop Standard (16px)
- **Height:** 16px box
- **Padding:** N/A (box is fixed size)
- **Font:** 14px / 20px label text, 400 Regular weight
- **Icon:** 12px Checkmark12Regular icon inside box
- **Use case:** All desktop interfaces, tables, forms, filter panels

#### Mobile Touch (20px)
- **Height:** 20px box (larger tap target)
- **Padding:** N/A (box is fixed size)
- **Font:** 16px / 22px label text, 400 Regular weight
- **Icon:** 16px Checkmark16Regular icon inside box
- **Use case:** Mobile forms, mobile filter panels, touch-optimized contexts

### Color Tokens

| Element | Light Token | Dark Token | Description |
|---------|-------------|------------|--------------|
| Box border (unchecked) | `--checkbox-border` (#D1D1D1) | `--checkbox-border` (rgba(255,255,255,0.14)) | Light stroke visible on dark, 1px |
| Box background (unchecked) | `transparent` or `--color-bg-surface` (#FFFFFF) | `transparent` or `--color-bg-surface` (#2A332C) | Transparent or dark surface fill |
| Box background (checked) | `--checkbox-bg-checked` (#3F7D58) | `--checkbox-bg-checked` (#6BCB94) | Light Matcha accent fill |
| Checkmark icon | `--checkbox-check` (#FFFFFF) | `--checkbox-check` (#0B120F) | Dark mark contrasts with light Matcha |
| Box hover border | `--checkbox-border-hover` (#3F7D58) | `--checkbox-border-hover` (#6BCB94) | Light accent preview |
| Box hover background | `--color-bg-hover` (rgba(0,0,0,0.037)) | `--color-bg-hover` (rgba(255,255,255,0.06)) | Subtle light overlay |
| Box pressed background | `--color-bg-pressed` (rgba(0,0,0,0.07)) | `--color-bg-pressed` (rgba(255,255,255,0.10)) | Stronger light overlay |
| Focus ring | `--checkbox-focus-ring` (#3F7D58) | `--checkbox-focus-ring` (#6BCB94) | Light Matcha accent, 2px width, 2px offset |
| Disabled box border | `--checkbox-border-disabled` (#E5E5E5) | `--checkbox-border-disabled` (rgba(255,255,255,0.08)) | Very muted light stroke |
| Disabled box background (checked) | `--checkbox-bg-disabled` (#F0F0F0) | `--checkbox-bg-disabled` (#2E372F) | Dark muted fill |
| Disabled checkmark | `--checkbox-check-disabled` (#BDBDBD) | `--checkbox-check-disabled` (#6E6E6E) | Low contrast |
| Label text | `--color-text-primary` (#1A1A1A) | `--color-text-primary` (#FFFFFF) | Light text on dark canvas |
| Label text (disabled) | `--color-text-disabled` (#BDBDBD) | `--color-text-disabled` (#6E6E6E) | Muted light text |

---

## 🔄 States & Behaviors

### Unchecked (Default)
- **Visual:** Empty box with 1px light border, no checkmark inside
- **Trigger:** Initial render, user deselects checked checkbox
- **Duration:** Static
- **Tokens:** `--checkbox-border` (rgba(255,255,255,0.14)), transparent or dark surface background

### Checked
- **Visual:** Light Matcha accent filled box, dark checkmark icon centered inside
- **Trigger:** User clicks/taps box or presses Space when focused
- **Duration:** Instant transition (or 100ms subtle fade-in)
- **Tokens:** `--checkbox-bg-checked` (#6BCB94), `--checkbox-check` (#0B120F)

### Indeterminate (Mixed)
- **Visual:** Light Matcha accent filled box, horizontal dash (minus) icon instead of checkmark
- **Trigger:** Programmatically set when parent checkbox represents mixed state of children (some checked, some not)
- **Duration:** Static
- **Tokens:** `--checkbox-bg-checked` (#6BCB94), dark dash icon `--checkbox-check` (#0B120F)
- **Use case:** "Select All" checkbox in table header when only some rows selected

### Hover (Unchecked)
- **Visual:** Border changes to light accent color, subtle light background overlay appears
- **Trigger:** Pointer enters checkbox bounds
- **Duration:** 150ms transition cubic-bezier(0.33, 0, 0.67, 1)
- **Tokens:** `--checkbox-border-hover` (#6BCB94), `--color-bg-hover` (rgba(255,255,255,0.06))

### Hover (Checked)
- **Visual:** Background lightens slightly
- **Trigger:** Pointer enters checkbox bounds while checked
- **Duration:** 150ms transition
- **Tokens:** Lighten `--checkbox-bg-checked` by ~10% (#7DD9A5)

### Pressed
- **Visual:** Stronger light background overlay (unchecked) or further lightened fill (checked)
- **Trigger:** Pointer down / touch start
- **Duration:** 100ms transition, instant on release
- **Tokens:** `--color-bg-pressed` (rgba(255,255,255,0.10)) or adjusted accent fill

### Focus (Keyboard)
- **Visual:** 2px solid light accent ring, 2px offset around checkbox box
- **Trigger:** Tab key navigation, focus() method
- **Duration:** Instant appearance, persists until blur
- **Tokens:** `--checkbox-focus-ring` (#6BCB94), 2px width, 2px offset

### Disabled (Unchecked)
- **Visual:** Very muted light border, no hover/press feedback, cursor not-allowed
- **Trigger:** Disabled attribute/property set
- **Duration:** Static
- **Tokens:** `--checkbox-border-disabled` (rgba(255,255,255,0.08)), label `--color-text-disabled` (#6E6E6E)

### Disabled (Checked)
- **Visual:** Dark muted background fill, low-contrast checkmark, no hover/press feedback
- **Trigger:** Disabled attribute/property set while checked
- **Duration:** Static
- **Tokens:** `--checkbox-bg-disabled` (#2E372F), `--checkbox-check-disabled` (#6E6E6E), label `--color-text-disabled`

---

## 📐 Layout & Spacing

**Checkbox Box Size:**
- Desktop: 16px × 16px
- Mobile: 20px × 20px

**Label Spacing:**
- 8px gap between checkbox box and label text

**Internal Icon:**
- Desktop: 12px Checkmark12Regular centered in 16px box
- Mobile: 16px Checkmark16Regular centered in 20px box
- Indeterminate: 12px or 16px dash (Subtract icon)

**External Spacing:**
- Minimum 16px vertical spacing between stacked checkboxes (desktop)
- Minimum 20px vertical spacing between stacked checkboxes (mobile, for easier tap)
- In forms: align checkbox boxes vertically, labels aligned to text baseline

**Touch Target (Mobile):**
- Entire row (checkbox + label) should be tappable, minimum 44px height for WCAG AA (48px for AAA)

**Min/Max Constraints:**
- Checkbox box size is fixed (16px desktop, 20px mobile)
- Label can wrap to multiple lines if needed, maintains 8px gap from box on all lines

---

## ♿ Accessibility Requirements

**Contrast Ratios:**
- Desktop/Mobile: Border must meet 3:1 against background (UI component contrast)
  - Light border rgba(255,255,255,0.14) on dark surface #2A332C = sufficient for UI components
  - Checked light Matcha #6BCB94 on dark canvas #1B221D = 7.8:1 ✅
- Label text must meet 4.5:1 for normal text
  - White text #FFFFFF on dark canvas #1B221D = 15.8:1 ✅

**Keyboard Navigation:**
- **Focus:** Tab key must reveal visible focus indicator (2px light Matcha ring, 2px offset)
- **Activation:** Space key toggles checked/unchecked state
- **Arrow keys:** N/A (checkboxes are independent, not grouped navigation like radio buttons)

**Screen Reader:**
- **Role:** Implicit `checkbox` role
- **Label:** Associated label text via label element wrapping or `aria-labelledby`
- **State:** `aria-checked="true"` / `"false"` / `"mixed"` for indeterminate
- **Disabled:** `aria-disabled="true"` when disabled
- **Announcement:** "[Label], checkbox, checked/unchecked" on focus; state change announced on toggle

**Touch Targets:**
- Desktop: 16px box itself, but entire label row should be clickable (minimum 32px height row)
- Mobile: 20px box, entire label row tappable, minimum 44px height (WCAG AA), 48px preferred (WCAG AAA)

---

## 🎯 Usage Rules

### Mandatory Requirements
1. **Labels are required:** Every checkbox must have an associated visible text label (icon-only checkboxes not allowed)
2. **Independent operation:** Checking one checkbox must not automatically check/uncheck others (unless explicitly "Select All" pattern)
3. **Indeterminate only programmatic:** Users cannot directly set indeterminate state; it represents mixed child states

### Best Practices

**Do:**
- Use for multi-select scenarios (bulk actions, multi-criteria filters)
- Associate label with checkbox (wrap checkbox in label element or use explicit `for` attribute)
- Provide clear, concise label text ("Email notifications", "Include archived orders")
- Use indeterminate state for "Select All" when only some items selected
- Stack checkboxes vertically with 16-20px spacing for better scannability
- Make entire label row clickable/tappable, not just the checkbox box

**Don't:**
- Use for mutually exclusive choices (use radio buttons instead)
- Use for immediate on/off actions (use switch for settings that apply immediately)
- Create checkbox-only columns without labels (accessibility violation)
- Nest checkboxes more than 2 levels deep (creates confusion)
- Use checkbox as a button to trigger actions (checkboxes select, buttons act)

### Decision Matrix

| Scenario | Component | Reason |
|----------|-----------|--------|
| Select multiple orders for batch print | Checkbox | Multi-select, independent choices |
| Select one shipping method | Radio button | Single exclusive choice |
| Toggle dark mode on/off | Switch | Immediate-effect binary setting |
| Filter by multiple process types | Checkbox | Multi-criteria, additive filtering |
| Select all items in table | Checkbox (indeterminate) | Bulk selection with mixed state |
| Choose payment term (NET 30 or NET 60) | Radio button | Mutually exclusive options |
| Enable/disable email notifications | Switch | Binary setting with immediate effect |

---

## 📱 Platform-Specific Adaptations

### Mobile (≤768px viewport)
- **Box size:** 20px × 20px (up from 16px)
- **Label font:** 16px / 22px (up from 14px / 20px)
- **Row height:** Minimum 44px for WCAG AA, 48px preferred
- **Touch target:** Entire row is tappable, not just box
- **Spacing:** 20px vertical gap between stacked checkboxes
- **Icon:** 16px Checkmark16Regular

### Desktop (>768px viewport)
- **Box size:** 16px × 16px
- **Label font:** 14px / 20px
- **Row height:** Minimum 32px
- **Click target:** Entire label row clickable
- **Spacing:** 16px vertical gap between stacked checkboxes
- **Icon:** 12px Checkmark12Regular
- **Hover states:** Fully expressed (border color change to light accent, light background overlay)

### Dark Mode Specific
- **Border:** Light color (rgba(255,255,255,0.14)) for visibility on dark surface (#2A332C)
- **Checked background:** Light Matcha (#6BCB94) instead of dark Matcha for contrast
- **Checkmark:** Dark text (#0B120F) for contrast on light Matcha background
- **Hover overlay:** Light overlay (rgba(255,255,255,0.06)) instead of dark
- **Focus ring:** Light Matcha (#6BCB94) for high visibility
- **Disabled:** Very muted border (rgba(255,255,255,0.08)), dark muted fill (#2E372F) when checked

---

## 🏭 ERP-Specific Guidelines

### Order Table Bulk Selection (Desktop)
- **Variant:** Standard 16px checkboxes
- **Size:** 16px box, 14px label text
- **Placement:** First column in table, header checkbox for "Select All" (indeterminate when partial selection)
- **Quantity:** 1 per row + 1 header checkbox
- **Notes:** Header checkbox shows indeterminate state (dash icon) when 1+ but not all rows selected; individual row checkboxes always checked or unchecked; light borders visible on dark table surface

### Filter Panel Multi-Select (Desktop/Mobile)
- **Variant:** Standard checkboxes (16px desktop, 20px mobile)
- **Size:** Responsive based on viewport
- **Placement:** Vertical stack in filter sidebar or bottom sheet, grouped by category (Process Types, Status, Priority)
- **Quantity:** 3-8 per group
- **Notes:** Category headers use Caption 1 Strong (12px SemiBold uppercase); checkboxes update filter results live or on "Apply" button press; light Matcha accent stands out on dark surface

### Notification Preferences (Settings, Desktop/Mobile)
- **Variant:** Standard checkboxes (16px desktop, 20px mobile)
- **Size:** Responsive based on viewport
- **Placement:** Vertical stack in settings form, minimum 44px row height on mobile
- **Quantity:** 3-6 per notification category
- **Notes:** Labels describe what happens when checked ("Send email when order status changes", "WhatsApp alerts for urgent issues"); white label text on dark canvas

---

## 🔗 Related Components

**Often paired with:**
- **Button:** Bulk action buttons enabled when checkboxes selected ("Print Selected", "Update Status")
- **Table:** Checkboxes in first column for row selection
- **Form:** Checkboxes for multi-option fields in forms

**Component alternatives:**
- **Radio Button:** Use for mutually exclusive single-choice scenarios
- **Switch:** Use for binary on/off settings with immediate effect
- **Select (multi-select):** Use for choosing from large lists (10+ options) where checkboxes would be unwieldy

**When to choose checkbox vs alternatives:**
- Checkbox → Multi-select, independent choices, explicit submission/confirmation
- Radio → Single choice, mutually exclusive, explicit submission
- Switch → Binary toggle, immediate effect without submission
- Multi-select dropdown → Large option lists (10+), space-constrained UI

---

## 📊 Implementation Checklist

- [ ] Checkbox boxes are 16px on desktop, 20px on mobile
- [ ] All checkboxes have associated visible text labels (white text #FFFFFF)
- [ ] Labels are clickable/tappable (entire row is interactive area)
- [ ] Checked state shows light Matcha accent background (#6BCB94) with dark checkmark icon (#0B120F)
- [ ] Indeterminate state shows dark dash icon instead of checkmark (for "Select All" mixed states)
- [ ] Unchecked state shows 1px light border (rgba(255,255,255,0.14)) with transparent or dark surface background
- [ ] Focus ring visible on keyboard navigation (2px solid light Matcha, 2px offset)
- [ ] Hover state changes border to light accent (#6BCB94) and adds subtle light overlay (rgba(255,255,255,0.06))
- [ ] Disabled state shows very muted colors (rgba(255,255,255,0.08) border, #6E6E6E text), no hover feedback
- [ ] Space key toggles checked/unchecked when focused
- [ ] Minimum 16px vertical spacing between checkboxes on desktop, 20px on mobile
- [ ] Mobile rows are minimum 44px height (WCAG AA) for touch targets
- [ ] Icons use Fluent UI System Icons (Checkmark12Regular desktop, Checkmark16Regular mobile)
- [ ] Transitions are 150ms hover, 100ms pressed, cubic-bezier(0.33, 0, 0.67, 1)
- [ ] Contrast ratios meet WCAG AA (light Matcha #6BCB94 on dark canvas = 7.8:1)

---

*Theme: Matcha Primary 🍵 Dark Mode | Framework-Agnostic Specification | Aligned with docs/design.md*
