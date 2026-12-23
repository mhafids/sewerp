# Text Field Component - Dark Mode
> Single-line text input for capturing short user data

## 🎯 Purpose & Usage

**What it is:** Text Field is a single-line input control that allows users to enter and edit text data. In SewERP, text fields capture order details, search queries, customer information, and form data.

**When to use:**
- Short text entry: customer names, order codes, item descriptions (1-2 words)
- Numeric input: quantities, prices, measurements (with appropriate input type)
- Search fields: filtering tables, searching orders, finding customers

**When NOT to use:**
- **Multi-line text** → Use text-area for addresses, notes, comments (more than one line)
- **Predefined options** → Use select dropdown for choosing from fixed lists

**ERP Context:**
- **Order Form (Desktop/Mobile):** Customer name, PO number, delivery address (single line), quantity fields
- **Search Bar (Desktop):** Search orders by code, customer name, or item description
- **Filter Panel (Desktop/Mobile):** Text-based filters (customer name contains, order code starts with)

---

## 🎨 Visual Properties

### Appearance Variants

#### Outline (Standard)
- **Visual:** Transparent or dark surface background, 1px light border, label above input, helper text below
- **Purpose:** Default for all text fields, clear boundaries on dark surface
- **Tokens:** `--textfield-border` (rgba(255,255,255,0.14)), `--textfield-bg` (transparent or #2A332C)
- **Priority:** Standard visual weight, familiar form input

#### Filled
- **Visual:** Subtle dark background fill, bottom border only, label above
- **Purpose:** Alternative style for dense forms or specific contexts
- **Tokens:** `--textfield-bg-filled` (#2E372F), `--textfield-border-bottom` (rgba(255,255,255,0.14))
- **Priority:** Slightly reduced visual weight, more compact

### Size Options

#### Desktop Standard
- **Height:** 32px input area
- **Padding:** 8px horizontal, 6px vertical
- **Font:** 14px / 20px input text, 12px / 16px label (Caption 1 Strong)
- **Icon:** 20px for start/end slots
- **Use case:** All desktop forms, standard keyboard input

#### Mobile Touch
- **Height:** 44px input area (minimum WCAG touch target)
- **Padding:** 12px horizontal, 10px vertical
- **Font:** 16px / 22px input text (prevents iOS zoom), 12px / 16px label
- **Icon:** 20px for start/end slots
- **Use case:** Mobile forms, factory floor data entry

### Color Tokens

| Element | Light Token | Dark Token | Description |
|---------|-------------|------------|--------------|
| Border (default) | `--textfield-border` (#D1D1D1) | `--textfield-border` (rgba(255,255,255,0.14)) | Light stroke on dark, 1px |
| Background | `--textfield-bg` (transparent or #FFFFFF) | `--textfield-bg` (transparent or #2A332C) | Transparent or dark surface |
| Border (hover) | `--textfield-border-hover` (#3F7D58) | `--textfield-border-hover` (#6BCB94) | Light accent preview |
| Border (focus) | `--textfield-border-focus` (#3F7D58) | `--textfield-border-focus` (#6BCB94) | Light accent, 2px width |
| Border (error) | `--textfield-border-error` (#C42B1C) | `--textfield-border-error` (#FF99A4) | Light red danger |
| Input text | `--color-text-primary` (#1A1A1A) | `--color-text-primary` (#FFFFFF) | White user-entered text |
| Label text | `--color-text-secondary` (#5C5C5C) | `--color-text-secondary` (#C7C7C7) | Light field label above |
| Placeholder | `--color-text-tertiary` (#6B6B6B) | `--color-text-tertiary` (#A0A0A0) | Light hint text |
| Helper text | `--color-text-secondary` (#5C5C5C) | `--color-text-secondary` (#C7C7C7) | Light below input |
| Error text | `--textfield-error-text` (#C42B1C) | `--textfield-error-text` (#FF99A4) | Light red error message |
| Disabled background | `--textfield-bg-disabled` (#F0F0F0) | `--textfield-bg-disabled` (#2E372F) | Dark muted fill |
| Disabled text | `--color-text-disabled` (#BDBDBD) | `--color-text-disabled` (#6E6E6E) | Low contrast |
| Icon color | `--color-text-secondary` (#5C5C5C) | `--color-text-secondary` (#C7C7C7) | Light start/end icons |

---

## 🔄 States & Behaviors

### Default (Empty)
- **Visual:** Light border 1px, light placeholder text visible, light label above input
- **Trigger:** Initial render, cleared input
- **Duration:** Static
- **Tokens:** `--textfield-border` (rgba(255,255,255,0.14)), `--color-text-tertiary` for placeholder

### Filled (With Value)
- **Visual:** Light border 1px, white user text visible, light label above input
- **Trigger:** User types text
- **Duration:** Static
- **Tokens:** `--textfield-border`, `--color-text-primary` (#FFFFFF) for input text

### Hover
- **Visual:** Border changes to light accent color
- **Trigger:** Pointer enters input bounds
- **Duration:** 150ms transition
- **Tokens:** `--textfield-border-hover` (#6BCB94)

### Focus (Active)
- **Visual:** Border thickens to 2px light accent color, white cursor blinking in input
- **Trigger:** Click/tap input, Tab navigation
- **Duration:** Instant, persists until blur
- **Tokens:** `--textfield-border-focus` (#6BCB94), 2px width

### Error
- **Visual:** Light red border, error message below in light red text, error icon (optional)
- **Trigger:** Validation fails (required field empty, invalid format, server error)
- **Duration:** Static until corrected
- **Tokens:** `--textfield-border-error` (#FF99A4), `--textfield-error-text`

### Disabled
- **Visual:** Dark muted background, low-contrast text, cursor not-allowed, no hover/focus
- **Trigger:** Disabled attribute set
- **Duration:** Static
- **Tokens:** `--textfield-bg-disabled` (#2E372F), `--color-text-disabled` (#6E6E6E)

### Loading
- **Visual:** Spinner icon in end slot, input disabled during async validation
- **Trigger:** Async validation in progress (checking order code uniqueness)
- **Duration:** Until validation completes
- **Tokens:** Spinner inherits light icon color, 16px size

---

## 📐 Layout & Spacing

**Input Area Height:**
- Desktop: 32px
- Mobile: 44px minimum

**Padding:**
- Desktop: 8px horizontal, 6px vertical
- Mobile: 12px horizontal, 10px vertical

**Label:**
- Position: Above input, 4px gap
- Font: 12px / 16px SemiBold (Caption 1 Strong)
- Required indicator: Red asterisk (*) after label text

**Helper Text:**
- Position: Below input, 4px gap
- Font: 12px / 16px Regular (Caption 1)
- Color: Light secondary text or light error color

**Icons:**
- Size: 20px (start or end slot)
- Gap: 8px between icon and input text
- Position: Vertically centered in input area

**External Spacing:**
- Minimum 16px vertical spacing between stacked text fields
- In forms: consistent left alignment of labels and inputs

**Width:**
- Desktop: varies by field purpose (200px for codes, 300px for names, 100% for search bars)
- Mobile: typically 100% width for easier input

---

## ♿ Accessibility Requirements

**Contrast Ratios:**
- Input text: 4.5:1 minimum (White #FFFFFF on dark #1B221D = 15.8:1 ✅)
- Label text: 4.5:1 minimum (Light #C7C7C7 on dark #1B221D = 9.8:1 ✅)
- Placeholder: 4.5:1 minimum (Light #A0A0A0 on dark #1B221D = 6.2:1 ✅)
- Error text: 4.5:1 minimum (Light red #FF99A4 on dark #1B221D = 6.9:1 ✅)

**Keyboard Navigation:**
- **Focus:** Tab key focuses input, visible 2px light accent border
- **Typing:** Standard text input behavior
- **Escape:** Clears input or cancels edit (optional)
- **Enter:** Submits form if in form context

**Screen Reader:**
- **Label:** Associated via label element wrapping or `for` attribute
- **Placeholder:** Not announced as label (use proper label element)
- **Helper text:** Linked via `aria-describedby`
- **Error message:** Linked via `aria-describedby`, announced with `aria-invalid="true"`
- **Required:** Indicate with `aria-required="true"` and visual asterisk

**Touch Targets:**
- Desktop: 32px height sufficient
- Mobile: 44px minimum height for WCAG AA

---

## 🎯 Usage Rules

### Mandatory Requirements
1. **Labels are required:** Every text field must have a visible label above (never use placeholder as label)
2. **Error messages must be specific:** "This field is required" or "Order code must be 10 characters" (not just "Error")
3. **Required fields marked:** Red asterisk (*) after label for required fields

### Best Practices

**Do:**
- Use specific, concise labels ("Customer Name", "PO Number", "Quantity")
- Provide helpful placeholder examples ("e.g., #1ZTI8TUUYR" for order code)
- Show inline validation feedback (checkmark for valid, error for invalid)
- Use appropriate input types (type="email", type="number", inputmode="numeric")
- Provide helper text for complex formats ("Format: YYYY-MM-DD" for dates)
- Clear error messages on user correction attempt

**Don't:**
- Use placeholder as the only label (accessibility violation)
- Validate on every keystroke (too aggressive; validate on blur or submit)
- Use vague error messages ("Invalid input" doesn't help users)
- Make text fields too narrow (truncated input is confusing)
- Disable autocomplete without reason (browser autocomplete helps users)

### Decision Matrix

| Scenario | Component | Reason |
|----------|-----------|--------|
| Customer name (1-2 words) | Text field | Short single-line text |
| Delivery instructions (paragraph) | Text area | Multi-line text |
| Quantity (numbers only) | Text field (type="number") | Short numeric input |
| Province/state selection | Select dropdown | Predefined list of options |
| Order code search | Text field | Short search query |
| Product description (long) | Text area | Multi-line descriptive text |

---

## 📱 Platform-Specific Adaptations

### Mobile (≤768px viewport)
- **Height:** 44px minimum (WCAG touch target)
- **Font:** 16px input text (prevents iOS auto-zoom on focus)
- **Width:** 100% container width for easier typing
- **Padding:** 12px horizontal for comfortable text display
- **Keyboard:** Appropriate inputmode (numeric, email, url) triggers mobile keyboard

### Desktop (>768px viewport)
- **Height:** 32px standard
- **Font:** 14px input text
- **Width:** Varies by field purpose (responsive or fixed)
- **Padding:** 8px horizontal
- **Hover:** Border color change to light accent

### Dark Mode Specific
- **Border:** Light color (rgba(255,255,255,0.14)) for visibility on dark surface
- **Input text:** White (#FFFFFF)
- **Background:** Transparent or dark surface (#2A332C)
- **Focus border:** Light Matcha (#6BCB94), 2px
- **Error border:** Light red (#FF99A4)
- **Label, helper, placeholder:** Light colors (#C7C7C7, #A0A0A0)

---

## 🏭 ERP-Specific Guidelines

### Order Form (Desktop)
- **Variant:** Outline text fields
- **Size:** 32px height, 300px width for names, 150px for codes
- **Placement:** Vertical stack, 16px gap, labels above
- **Quantity:** 5-10 per form section
- **Notes:** Required fields marked with red asterisk; inline validation on blur; white text on dark surface

### Mobile Data Entry (Factory Floor)
- **Variant:** Outline text fields
- **Size:** 44px height, 100% width
- **Placement:** Vertical stack, 20px gap, labels above
- **Quantity:** 3-5 per screen
- **Notes:** Large touch targets, 16px input font to prevent zoom, numeric keyboard for quantities, light borders visible

### Search Bar (Desktop)
- **Variant:** Outline with search icon in start slot
- **Size:** 32px height, 300-400px width
- **Placement:** Top right of table or toolbar
- **Quantity:** 1 per screen
- **Notes:** Search20Regular icon, placeholder "Search orders...", live filtering on input, light borders and text

---

## 🔗 Related Components

**Often paired with:**
- **Button:** Submit button after form fields
- **Text Area:** Multi-line text input below text field
- **Select:** Dropdown fields mixed with text fields in forms

**Component alternatives:**
- **Text Area:** Use for multi-line text (addresses, notes, descriptions)
- **Select:** Use for predefined option lists
- **Date Picker:** Use for date selection (better UX than manual text entry)

---

## 📊 Implementation Checklist

- [ ] Text field height is 32px on desktop, 44px on mobile
- [ ] All text fields have visible labels above (never placeholder-only)
- [ ] Required fields marked with red asterisk (*) after label
- [ ] Labels use Caption 1 Strong (12px SemiBold), light color (#C7C7C7)
- [ ] Input text is 14px desktop, 16px mobile, white color (#FFFFFF)
- [ ] Focus state shows 2px light accent border (#6BCB94)
- [ ] Error state shows light red border (#FF99A4) and specific error message below
- [ ] Disabled state shows dark muted background (#2E372F) and low-contrast text
- [ ] Placeholder text uses tertiary light color (#A0A0A0), never as label replacement
- [ ] Icons are 20px, light color, 8px gap from input text
- [ ] Helper text is 4px below input, 12px font size, light color
- [ ] Mobile fields use appropriate inputmode (numeric, email)
- [ ] Hover state changes border to light accent color (#6BCB94)
- [ ] Border uses light translucent color (rgba(255,255,255,0.14)) by default

---

*Theme: Matcha Primary 🍵 Dark Mode | Framework-Agnostic Specification | Aligned with docs/design.md*
