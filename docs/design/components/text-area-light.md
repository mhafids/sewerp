# Text Area Component - Light Mode
> Multi-line text input for capturing longer user content

## 🎯 Purpose & Usage

**What it is:** Text Area is a multi-line input control that allows users to enter and edit longer text content. In SewERP, text areas capture addresses, notes, comments, and detailed descriptions.

**When to use:**
- Multi-line text: delivery addresses, special instructions, internal notes
- Long descriptions: product specifications, defect descriptions, work orders
- Comments and feedback: QC rejection reasons, production notes, customer requests

**When NOT to use:**
- **Short single-line text** → Use text field for names, codes, quantities (1-2 words)
- **Formatted content** → Use rich text editor for content needing bold, lists, links

**ERP Context:**
- **Order Form (Desktop/Mobile):** Delivery address, special instructions, custom design notes
- **QC Form (Mobile):** Defect description, rejection reason, inspector comments
- **Production Notes (Desktop/Mobile):** Work order details, machine settings, material specifications

---

## 🎨 Visual Properties

### Appearance Variants

#### Outline (Standard)
- **Visual:** Transparent background, 1px border, label above, resizable vertically
- **Purpose:** Default for all text areas, clear boundaries
- **Tokens:** `--textarea-border` (#D1D1D1), `--textarea-bg` (transparent or #FFFFFF)
- **Priority:** Standard visual weight, familiar form input

### Size Options

#### Desktop Standard
- **Min Height:** 80px (approximately 4 lines)
- **Padding:** 8px horizontal, 8px vertical
- **Font:** 14px / 20px input text, 12px / 16px label
- **Resize:** Vertical only (user can drag to expand)
- **Use case:** All desktop forms, standard keyboard input

#### Mobile Touch
- **Min Height:** 96px (approximately 4 lines at 16px font)
- **Padding:** 12px horizontal, 12px vertical
- **Font:** 16px / 22px input text (prevents iOS zoom), 12px / 16px label
- **Resize:** Disabled on mobile (fixed height or auto-expand)
- **Use case:** Mobile forms, factory floor notes

### Color Tokens

| Element | Light Token | Dark Token | Description |
|---------|-------------|------------|--------------|
| Border (default) | `--textarea-border` (#D1D1D1) | `--textarea-border` (rgba(255,255,255,0.14)) | Neutral stroke, 1px |
| Background | `--textarea-bg` (transparent or #FFFFFF) | `--textarea-bg` (transparent or #2A332C) | Transparent or surface |
| Border (hover) | `--textarea-border-hover` (#3F7D58) | `--textarea-border-hover` (#6BCB94) | Accent preview |
| Border (focus) | `--textarea-border-focus` (#3F7D58) | `--textarea-border-focus` (#6BCB94) | Accent, 2px width |
| Border (error) | `--textarea-border-error` (#C42B1C) | `--textarea-border-error` (#FF99A4) | Danger color |
| Input text | `--color-text-primary` (#1A1A1A) | `--color-text-primary` (#FFFFFF) | User-entered text |
| Label text | `--color-text-secondary` (#5C5C5C) | `--color-text-secondary` (#C7C7C7) | Field label above |
| Placeholder | `--color-text-tertiary` (#6B6B6B) | `--color-text-tertiary` (#A0A0A0) | Hint text |
| Character count | `--color-text-secondary` (#5C5C5C) | `--color-text-secondary` (#C7C7C7) | Below input, right-aligned |
| Error text | `--textarea-error-text` (#C42B1C) | `--textarea-error-text` (#FF99A4) | Error message |
| Disabled background | `--textarea-bg-disabled` (#F0F0F0) | `--textarea-bg-disabled` (#2E372F) | Muted fill |
| Disabled text | `--color-text-disabled` (#BDBDBD) | `--color-text-disabled` (#6E6E6E) | Low contrast |
| Resize handle | `--color-stroke-default` (#D1D1D1) | `--color-stroke-default` (rgba(255,255,255,0.14)) | Bottom-right corner |

---

## 🔄 States & Behaviors

### Default (Empty)
- **Visual:** Border 1px, placeholder text visible, label above, resize handle visible (desktop)
- **Trigger:** Initial render, cleared input
- **Duration:** Static
- **Tokens:** `--textarea-border`, `--color-text-tertiary` for placeholder

### Filled (With Value)
- **Visual:** Border 1px, user text visible, label above, scrollbar if content exceeds height
- **Trigger:** User types text
- **Duration:** Static
- **Tokens:** `--textarea-border`, `--color-text-primary` for input text

### Hover
- **Visual:** Border changes to accent color
- **Trigger:** Pointer enters textarea bounds
- **Duration:** 150ms transition
- **Tokens:** `--textarea-border-hover`

### Focus (Active)
- **Visual:** Border thickens to 2px accent color, cursor blinking in textarea
- **Trigger:** Click/tap textarea, Tab navigation
- **Duration:** Instant, persists until blur
- **Tokens:** `--textarea-border-focus`, 2px width

### Error
- **Visual:** Red border, error message below in red text
- **Trigger:** Validation fails (required field empty, exceeds max length)
- **Duration:** Static until corrected
- **Tokens:** `--textarea-border-error`, `--textarea-error-text`

### Disabled
- **Visual:** Muted background, low-contrast text, cursor not-allowed, no hover/focus, no resize
- **Trigger:** Disabled attribute set
- **Duration:** Static
- **Tokens:** `--textarea-bg-disabled`, `--color-text-disabled`

---

## 📐 Layout & Spacing

**Min Height:**
- Desktop: 80px (approximately 4 lines of 14px/20px text)
- Mobile: 96px (approximately 4 lines of 16px/22px text)

**Padding:**
- Desktop: 8px horizontal, 8px vertical
- Mobile: 12px horizontal, 12px vertical

**Label:**
- Position: Above textarea, 4px gap
- Font: 12px / 16px SemiBold (Caption 1 Strong)
- Required indicator: Red asterisk (*) after label text

**Character Count:**
- Position: Below textarea, right-aligned, 4px gap
- Font: 12px / 16px Regular (Caption 1)
- Format: "45 / 500" (current / maximum)

**Error Message:**
- Position: Below textarea, left-aligned, 4px gap
- Font: 12px / 16px Regular (Caption 1)
- Color: Error red

**External Spacing:**
- Minimum 16px vertical spacing between stacked form fields

**Width:**
- Desktop: 100% container width or fixed (e.g., 500px)
- Mobile: 100% container width

**Resize:**
- Desktop: Vertical resize only (resize: vertical)
- Mobile: No resize (resize: none), consider auto-expand

---

## ♿ Accessibility Requirements

**Contrast Ratios:**
- Input text: 4.5:1 minimum (#1A1A1A on #FFFFFF = 17.4:1 ✅)
- Label text: 4.5:1 minimum (#5C5C5C on #FFFFFF = 6.7:1 ✅)
- Placeholder: 4.5:1 minimum (#6B6B6B on #FFFFFF = 5.9:1 ✅)

**Keyboard Navigation:**
- **Focus:** Tab key focuses textarea
- **Typing:** Standard multi-line text input behavior
- **Tab key in focused textarea:** Inserts tab character (optional) or moves to next field
- **Enter:** Inserts new line (not form submission)

**Screen Reader:**
- **Label:** Associated via label element wrapping or `for` attribute
- **Placeholder:** Not announced as label (use proper label element)
- **Character count:** Linked via `aria-describedby`, announced as "45 of 500 characters"
- **Error message:** Linked via `aria-describedby`, announced with `aria-invalid="true"`
- **Required:** Indicate with `aria-required="true"` and visual asterisk

**Touch Targets:**
- Desktop: 80px minimum height sufficient
- Mobile: 96px minimum height for comfortable typing

---

## 🎯 Usage Rules

### Mandatory Requirements
1. **Labels are required:** Every textarea must have a visible label above
2. **Character limits shown:** If maxlength is set, display character count "current / max"
3. **Appropriate min height:** Minimum 4 visible lines to indicate multi-line input

### Best Practices

**Do:**
- Use specific labels ("Delivery Address", "Special Instructions", "Defect Description")
- Provide helpful placeholders ("Include landmarks and contact number")
- Show character count for fields with limits
- Allow vertical resize on desktop (users can expand if needed)
- Set reasonable maxlength (500 for notes, 2000 for descriptions)
- Use auto-expand on mobile instead of resize handle

**Don't:**
- Use for single-line input (use text field instead)
- Make textarea too small (<4 lines visible)
- Disable resize on desktop without good reason
- Use vague labels ("Comments" is better than "Notes")
- Forget to handle overflow (scrollbar should appear)

### Decision Matrix

| Scenario | Component | Reason |
|----------|-----------|--------|
| Delivery address (multi-line) | Text area | Multi-line text |
| Customer name | Text field | Short single-line |
| Special delivery instructions | Text area | Paragraph-length text |
| Product code | Text field | Short code |
| QC defect description | Text area | Detailed explanation |
| Quantity | Text field (number) | Single numeric value |

---

## 📱 Platform-Specific Adaptations

### Mobile (≤768px viewport)
- **Min Height:** 96px (approximately 4 lines at 16px font)
- **Font:** 16px / 22px (prevents iOS auto-zoom)
- **Width:** 100% container width
- **Resize:** Disabled (resize: none), consider auto-expand based on content
- **Padding:** 12px for comfortable text entry

### Desktop (>768px viewport)
- **Min Height:** 80px (approximately 4 lines at 14px font)
- **Font:** 14px / 20px
- **Width:** 100% or fixed (500px common)
- **Resize:** Vertical only (resize: vertical)
- **Padding:** 8px

### Dark Mode
- **Border:** Light color (rgba(255,255,255,0.14))
- **Input text:** White (#FFFFFF)
- **Background:** Transparent or dark surface (#2A332C)
- **Focus border:** Light Matcha (#6BCB94)

---

## 🏭 ERP-Specific Guidelines

### Order Form (Desktop)
- **Variant:** Outline textarea
- **Size:** 80px min height, 500px width, vertical resize
- **Placement:** After single-line fields, 16px gap
- **Quantity:** 1-3 per form
- **Notes:** Label "Delivery Address" or "Special Instructions", 500 character limit with counter

### QC Inspection Form (Mobile)
- **Variant:** Outline textarea
- **Size:** 96px min height, 100% width, no resize
- **Placement:** Bottom of inspection checklist
- **Quantity:** 1-2 per form
- **Notes:** Label "Defect Description" or "Rejection Reason", 1000 character limit, auto-expand on typing

### Production Notes (Desktop/Mobile)
- **Variant:** Outline textarea
- **Size:** 120px min height (desktop), 144px (mobile), full width
- **Placement:** Dedicated notes section
- **Quantity:** 1 primary notes field
- **Notes:** Label "Production Notes" or "Work Order Details", 2000 character limit, vertical resize (desktop)

---

## 🔗 Related Components

**Often paired with:**
- **Text Field:** Single-line fields above/below textarea
- **Button:** Submit button after form fields
- **Character Counter:** Below textarea showing current/max

**Component alternatives:**
- **Text Field:** Use for single-line short text
- **Rich Text Editor:** Use for formatted content (bold, lists, links)
- **Code Editor:** Use for code or structured data entry

---

## 📊 Implementation Checklist

- [ ] Textarea min height is 80px desktop, 96px mobile
- [ ] All textareas have visible labels above
- [ ] Required fields marked with red asterisk (*) after label
- [ ] Labels use Caption 1 Strong (12px SemiBold)
- [ ] Input text is 14px desktop, 16px mobile
- [ ] Focus state shows 2px accent border
- [ ] Error state shows red border and specific error message
- [ ] Character counter displayed for fields with maxlength ("45 / 500")
- [ ] Desktop allows vertical resize (resize: vertical)
- [ ] Mobile disables resize (resize: none)
- [ ] Scrollbar appears when content exceeds height
- [ ] Placeholder never used as label replacement
- [ ] Dark mode uses light border and white text
- [ ] Padding is 8px desktop, 12px mobile (all sides)

---

*Theme: Matcha Primary 🍵 Light Mode | Framework-Agnostic Specification | Aligned with docs/design.md*
