# Field (Light Mode)
> Form field wrapper that combines label, input control, and validation feedback into a single component

## 🎯 Purpose & Usage

**What it is:** A Field component is a container that wraps form input controls (text input, dropdown, checkbox, etc.) with their associated label, helper text, error messages, and validation states into a cohesive, accessible unit.

**When to use:**
- For all form inputs to ensure consistent layout and accessibility
- When an input needs a label, description, or validation feedback
- To standardize form field spacing and alignment across the application
- When building forms that require WCAG compliance
- To automatically handle label-input associations and error announcements
- When helper text or character counts are needed
- For consistent required field indication across forms

**When NOT to use:**
- For standalone buttons that aren't form inputs
- For layouts that aren't forms (use appropriate layout components)
- When the input is self-explanatory and doesn't need a label (rare)
- For custom layouts that break standard form patterns

**ERP Context:**
- **Invoice Form:** Wrap customer dropdown, invoice date, payment terms in field components
- **Product Entry:** Wrap SKU input, name, price, stock quantity fields
- **User Registration:** Wrap email, password, role selection with validation feedback

## 🎨 Visual Properties

### Appearance Variants

#### Standard Field
- **Visual:** Vertical layout with label above input, optional helper text below label, optional error message below input
- **Purpose:** Default for most form inputs
- **Tokens:** Label matcha-primary 14px semibold, helper text matcha-secondary 13px, error text waffle-error 13px, spacing 8px between elements
- **Priority:** Standard - use for all form fields

#### Field with Character Count
- **Visual:** Standard field with character count displayed in top-right ("24/100") or bottom-right of input
- **Purpose:** When input has max length and users need to track remaining characters
- **Tokens:** Count text matcha-secondary 12px, turns waffle-error when limit approached
- **Priority:** Use for text inputs with max length (descriptions, comments, names)

#### Field with Required Indicator
- **Visual:** Label has asterisk (*) in waffle-error color, or "Required" text in parentheses
- **Purpose:** Indicate mandatory fields to users
- **Tokens:** Asterisk waffle-error, positioned after label text with 2px gap
- **Priority:** Use for all required form fields

#### Horizontal Field (Inline)
- **Visual:** Label on left, input on right, side-by-side layout
- **Purpose:** Compact forms where vertical space is limited
- **Tokens:** Label 30-40% width, input 60-70% width, 12px gap between
- **Priority:** Use sparingly, primarily for settings forms with short labels

### Size Options

#### Small (Compact)
- **Label font:** 13px semibold
- **Helper text font:** 12px regular
- **Spacing:** 6px between label and input, 4px between input and helper/error
- **Input height:** 32px (small input variant)
- **Use case:** Dense forms, compact settings, space-constrained layouts

#### Medium (Default)
- **Label font:** 14px semibold
- **Helper text font:** 13px regular
- **Spacing:** 8px between label and input, 4px between input and helper/error
- **Input height:** 40px (medium input variant)
- **Use case:** Standard forms, most use cases

#### Large (Prominent)
- **Label font:** 15px bold
- **Helper text font:** 14px regular
- **Spacing:** 10px between label and input, 6px between input and helper/error
- **Input height:** 48px (large input variant)
- **Use case:** Touch interfaces, mobile forms, accessibility needs

### Color Tokens

| Element | Light Token | Dark Token | Description |
|---------|-------------|------------|-------------|
| Label text | matcha-primary | matcha-primary-light | Field label |
| Required asterisk | waffle-error | waffle-error-light | Required indicator |
| Helper text | matcha-secondary | matcha-secondary-light | Description text |
| Error text | waffle-error | waffle-error-light | Validation error message |
| Error icon | waffle-error | waffle-error-light | Error indicator icon |
| Character count (normal) | matcha-secondary | matcha-secondary-light | Count display |
| Character count (warning) | waffle-warning | waffle-warning-light | Approaching limit |
| Character count (error) | waffle-error | waffle-error-light | At or over limit |
| Disabled label | matcha-disabled | matcha-disabled-dark | Inactive field label |
| Field background | transparent | transparent | Container background |

## 🔄 States & Behaviors

### Default State
- **Visual change:** Label above input, helper text below label (if present), input in default state, all elements aligned left
- **Trigger:** Component initialization
- **Duration:** Persistent until interaction or validation
- **Tokens:** Label matcha-primary 14px semibold, helper matcha-secondary 13px, 8px spacing

### Focus State
- **Visual change:** Input control shows focus state (focus ring), label may darken or emphasize, field container may show subtle highlight
- **Trigger:** User clicks into input or tabs to field
- **Duration:** Persistent until blur
- **Tokens:** Input shows waffle-focus ring, label may darken to matcha-primary-dark

### Filled State
- **Visual change:** Input contains user-entered value, label remains in position (doesn't float)
- **Trigger:** User enters value in input
- **Duration:** Persistent while value exists
- **Tokens:** Input shows filled appearance per input component specs

### Error State
- **Visual change:** Error message appears below input in waffle-error color, error icon may appear, input shows error border, label may show error color
- **Trigger:** Validation fails (blur, submit attempt, real-time validation)
- **Duration:** Persists until valid input provided
- **Tokens:** Error text waffle-error 13px, error icon waffle-error 16px, input border waffle-error

### Disabled State
- **Visual change:** Label shows matcha-disabled color, opacity 0.5, input disabled, helper text disabled, entire field non-interactive
- **Trigger:** Programmatic disabled attribute, insufficient permissions, dependent field not met
- **Duration:** Persistent until enabled
- **Tokens:** Label matcha-disabled, opacity 0.5, input disabled state

### Required State
- **Visual change:** Asterisk (*) appears after label in waffle-error color, or "Required" text in parentheses
- **Trigger:** Field marked as required programmatically
- **Duration:** Persistent while field is required
- **Tokens:** Asterisk waffle-error, 2px gap after label

### Character Count Warning State
- **Visual change:** Character count changes from matcha-secondary to waffle-warning when 80-90% of limit reached
- **Trigger:** User types approaching character limit
- **Duration:** While character count is in warning range
- **Tokens:** Count text waffle-warning, may pulse or animate

### Character Count Error State
- **Visual change:** Character count changes to waffle-error when at or over limit, input may prevent further entry
- **Trigger:** User reaches or exceeds character limit
- **Duration:** While at or over limit
- **Tokens:** Count text waffle-error, input border may also show error

## 📐 Layout & Spacing

### Internal Spacing (Vertical Layout)
- **Label-helper text gap:** 4px
- **Helper text-input gap:** 8px (medium), 6px (small), 10px (large)
- **Input-error message gap:** 4px
- **Input-character count gap:** 4px (if count below input)
- **Required asterisk gap:** 2px after label text

### Internal Spacing (Horizontal Layout)
- **Label-input gap:** 12px horizontal
- **Label width:** 30-40% of field width
- **Input width:** 60-70% of field width
- **Helper text position:** Below input or beside label

### External Spacing
- **Bottom margin:** 20px between fields in vertical forms (medium), 16px (small), 24px (large)
- **Horizontal form margin:** 16px between fields in horizontal layout
- **Section spacing:** 32px between form sections

### Sizing Constraints
- **Minimum width:** 200px for field container
- **Maximum width:** 600px for optimal readability (labels and inputs)
- **Typical width:** 100% of form container or 400-500px
- **Label max-width:** No hard limit, should wrap if too long
- **Helper text max-width:** Matches input width

## ♿ Accessibility Requirements

### Contrast Requirements
- **Desktop minimum:** 4.5:1 for label text (WCAG AA)
- **Desktop target:** 7:1 for label text (WCAG AAA)
- **Mobile minimum:** 4.5:1 for label text (WCAG AA)
- **Mobile target:** 7:1 for all text elements
- **Helper text:** 4.5:1 minimum contrast
- **Error text:** 4.5:1 minimum contrast (usually meets this easily)
- **Required asterisk:** Must be visible and distinct

### Keyboard Navigation
- **Tab:** Focus moves to input control within field
- **Input-specific keys:** Handled by input component (text entry, arrow keys, etc.)
- **Field wrapper:** Not directly focusable, focus goes to input

### Screen Reader Support
- **Label association:** `<label for="inputId">` properly associates label with input, or input wrapped by label
- **Helper text:** `aria-describedby="helperId"` on input links to helper text
- **Error message:** `aria-describedby="errorId"` and `aria-invalid="true"` on input when error present
- **Required field:** `aria-required="true"` on input, asterisk announced as "required"
- **Character count:** `aria-live="polite"` region announces count changes
- **Field announcement:** Screen reader announces "[Label], [Input Type], [Helper Text], [Required/Optional], [Error if present]"
- **Disabled state:** `aria-disabled="true"` on input with announcement "[Label], disabled"

### Touch Targets
- **Label touch:** Clicking label focuses associated input (native label behavior)
- **Helper text:** Not interactive, no touch target requirement
- **Input touch target:** Handled by input component (minimum 44×44px on mobile)

## 🎯 Usage Rules

### Mandatory Rules

1. **Always associate label with input:** Use `for` attribute linking label to input `id`, or wrap input in label
2. **Link helper text with aria-describedby:** Helper text must be programmatically associated with input
3. **Link error message with aria-describedby and aria-invalid:** Errors must be announced to screen readers

### Best Practices

#### Do:
- **Do** use field component for all form inputs to ensure consistency
- **Do** place labels above inputs (vertical) for better mobile compatibility
- **Do** use sentence case for labels ("Customer name" not "Customer Name")
- **Do** keep labels concise (1-5 words) but descriptive
- **Do** use helper text for additional context or examples
- **Do** show required fields with asterisk (*) or "Required" text
- **Do** display validation errors immediately below input
- **Do** include clear error messages that explain how to fix the issue
- **Do** use character counts for inputs with max length
- **Do** maintain consistent spacing between fields

#### Don't:
- **Don't** use placeholder text as the only label → Accessibility issue
- **Don't** make labels too long → Keep concise, use helper text for details
- **Don't** use vague error messages ("Invalid input") → Be specific ("Email must include @")
- **Don't** hide required indicators → Always visible before user interacts
- **Don't** use color alone to indicate errors → Include icon and text
- **Don't** place helper text below input → Goes between label and input or beside label
- **Don't** use horizontal layout for long labels → Breaks layout on mobile
- **Don't** forget to disable both label and input together

### Decision Matrix

| Scenario | Use Field Component | Alternative | Reason |
|----------|---------------------|-------------|--------|
| Text input in form | ✅ Yes | - | Standard form pattern |
| Dropdown in form | ✅ Yes | - | Needs label and structure |
| Checkbox in form | ✅ Yes | - | Needs label association |
| Standalone button | ❌ No | Button component alone | Not a form input |
| Search input in toolbar | ⚠️ Maybe | Standalone search | Depends on label needs |
| Hidden input | ❌ No | Input only | No visible field needed |
| Multi-field composite (phone) | ✅ Yes | Field wraps all parts | Group related inputs |
| Form in tight space | ✅ Yes (horizontal) | - | Compact variant |
| Login form | ✅ Yes | - | Standard form fields |
| Filter controls | ⚠️ Maybe | Depends on layout | Consider if labels needed |

## 📱 Platform-Specific Adaptations

### Mobile Adaptations (≤768px)
- **Layout:** Always vertical (label above input), never horizontal
- **Spacing:** May increase to 24px between fields for easier scrolling
- **Label font:** May increase to 15px for better readability
- **Touch targets:** Input must meet 48px minimum height
- **Helper text:** May wrap to multiple lines on narrow screens
- **Character count:** Position below input (not floating right)
- **Error messages:** May be more prominent with larger font

### Desktop Adaptations (>768px)
- **Layout:** Vertical default, horizontal acceptable for compact forms
- **Spacing:** Standard 20px between fields
- **Label font:** 14px standard
- **Multi-column:** Fields can be arranged in 2-3 columns with adequate width
- **Character count:** Can float top-right or bottom-right of input
- **Helper text:** Can be more compact

### Dark Mode Adaptations
- **Label text:** matcha-primary-light for high contrast
- **Helper text:** matcha-secondary-light for readability
- **Error text:** waffle-error-light for visibility
- **Required asterisk:** waffle-error-light
- **Disabled label:** matcha-disabled-dark at 0.6 opacity
- **Background:** Transparent, container uses anmitsu-elevated if needed

## 🏭 ERP-Specific Guidelines

### Invoice Customer Selection
- **Variant:** Standard field with dropdown input
- **Size:** Medium (40px input)
- **Label:** "Customer" with required asterisk
- **Helper text:** "Search by name or customer ID"
- **Error message:** "Please select a customer" or "Customer is required"
- **Notes:** Helper text guides search; validation on blur; customer search dropdown inside field

### Product SKU Entry
- **Variant:** Field with text input and character count
- **Size:** Medium (40px input)
- **Label:** "SKU" with required asterisk
- **Helper text:** "Must be unique, 8-20 characters"
- **Character count:** "8/20" displayed top-right
- **Error messages:** "SKU is required", "SKU must be at least 8 characters", "SKU already exists"
- **Notes:** Real-time uniqueness validation; character count warns at 18+

### Quantity Input
- **Variant:** Field with spin button input
- **Size:** Small (32px input) in table rows, Medium (40px) in forms
- **Label:** "Quantity" with required asterisk
- **Helper text:** "In stock: 150 units" (dynamic)
- **Error messages:** "Quantity must be at least 1", "Only 150 units available"
- **Notes:** Helper shows current stock; validates against stock on blur; auto-calculates line total

### Payment Terms Selection
- **Variant:** Standard field with radio group or dropdown
- **Size:** Medium (40px for dropdown)
- **Label:** "Payment Terms" with required asterisk
- **Helper text:** "Affects invoice due date"
- **Error message:** "Please select payment terms"
- **Notes:** Helper explains impact; selection updates due date preview; common values: Net 30, Net 60, COD

### Order Notes
- **Variant:** Field with text area and character count
- **Size:** Text area 120px height
- **Label:** "Notes" (optional field, no asterisk)
- **Helper text:** "Add special instructions or comments"
- **Character count:** "0/500" bottom-right of text area
- **Error message:** "Notes cannot exceed 500 characters"
- **Notes:** Optional field; character count turns orange at 450+, red at 490+

### User Email Registration
- **Variant:** Field with email input and real-time validation
- **Size:** Medium (40px input)
- **Label:** "Email Address" with required asterisk
- **Helper text:** "Use your work email address"
- **Error messages:** "Email is required", "Please enter a valid email address", "Email already registered"
- **Notes:** Validates format on blur; checks uniqueness on blur with debounce; shows checkmark icon when valid

### Password with Strength Indicator
- **Variant:** Field with password input and strength meter
- **Size:** Medium (40px input)
- **Label:** "Password" with required asterisk
- **Helper text:** "At least 8 characters with uppercase, lowercase, and number" + strength bar below
- **Error messages:** "Password is required", "Password must be at least 8 characters", "Password must include uppercase, lowercase, and number"
- **Notes:** Real-time strength indicator (weak/medium/strong); helper text explains requirements; show/hide password toggle

### Tax Rate Configuration
- **Variant:** Field with spin button, unit label ("%")
- **Size:** Medium (40px input)
- **Label:** "Tax Rate" with required asterisk
- **Helper text:** "Standard rate for this region: 20.00%"
- **Error messages:** "Tax rate is required", "Tax rate must be between 0% and 100%"
- **Notes:** Helper shows regional default; spin button step 0.25%; validates range; shows example calculation

### Date Picker Field
- **Variant:** Field with date picker input
- **Size:** Medium (40px input)
- **Label:** "Invoice Date" with required asterisk
- **Helper text:** "Date the invoice was issued"
- **Error messages:** "Invoice date is required", "Invoice date cannot be in the future", "Invoice date must be after order date"
- **Notes:** Date picker opens on click; validates date logic; shows calendar icon; format example in placeholder

### File Upload Field
- **Variant:** Field with file upload input
- **Size:** Medium (40px button/input)
- **Label:** "Attach Documents" (optional)
- **Helper text:** "PDF, JPG, PNG up to 10MB each. Max 5 files."
- **Error messages:** "File size exceeds 10MB", "Only PDF, JPG, PNG files allowed", "Maximum 5 files"
- **Notes:** Shows selected file names below input; individual remove buttons; validates file type and size; shows upload progress

## 🔗 Related Components

### Often Used Together
- **Label:** Core part of field, always present
- **Text Input:** Most common input within field
- **Dropdown:** Selection input within field
- **Checkbox:** Boolean input within field
- **Radio Group:** Mutually exclusive selection within field
- **Text Area:** Multi-line input within field
- **Date Picker:** Date selection input within field
- **Button:** Submit button typically below field group
- **Form:** Field components within form container

### Component Alternatives

**Use Field Component when:**
- Any form input that needs a label
- Input requires helper text or validation
- Building accessible, standard forms
- Need consistent field spacing and layout
- Validation feedback required

**Use standalone input without Field when:**
- Button in toolbar (not form input)
- Search in navigation (self-explanatory)
- Filter control with inline label
- Custom layout breaks standard pattern

**Use Form Component when:**
- Grouping multiple fields together
- Need form-level validation
- Building complete form workflows

## 📊 Implementation Checklist

### Component-Specific Checks
- [ ] Label properly associated with input (for/id or wrapper)
- [ ] Helper text linked with aria-describedby
- [ ] Error message linked with aria-describedby and aria-invalid
- [ ] Required fields show asterisk (*) or "Required" text
- [ ] Required input has aria-required="true"
- [ ] Label is concise but descriptive (1-5 words)
- [ ] Helper text provides additional context when needed
- [ ] Error messages are specific and actionable
- [ ] Character count shown for inputs with max length
- [ ] Character count updates in real-time
- [ ] Spacing consistent between fields (20px default)
- [ ] Vertical layout used (label above input)

### Accessibility Checks
- [ ] Label text meets 4.5:1 contrast (target 7:1)
- [ ] Helper text meets 4.5:1 contrast
- [ ] Error text meets 4.5:1 contrast
- [ ] Required asterisk is visible and distinct
- [ ] Clicking label focuses associated input
- [ ] Screen reader announces label, input type, helper text, required status
- [ ] Error messages announced with aria-invalid and aria-describedby
- [ ] Character count changes announced (aria-live)
- [ ] Disabled state announced correctly
- [ ] Input touch target meets 44×44px on mobile

### Cross-Platform Checks
- [ ] Mobile uses vertical layout exclusively
- [ ] Desktop can use horizontal layout for compact forms
- [ ] Mobile spacing may be increased to 24px
- [ ] Label font scales appropriately (13-15px)
- [ ] Helper text wraps on narrow screens
- [ ] Character count positions appropriately per platform
- [ ] Dark mode uses appropriate token variants
- [ ] Component tested in Safari, Chrome, Firefox, Edge

### ERP Integration Checks
- [ ] Required fields indicated before user interaction
- [ ] Validation triggers on appropriate events (blur, submit)
- [ ] Real-time validation for critical fields (email uniqueness, SKU)
- [ ] Stock levels shown in helper text for quantity inputs
- [ ] Default values pre-filled when appropriate
- [ ] Dynamic helper text updates (stock, due dates, calculations)
- [ ] Error messages specific to business rules
- [ ] Character counts turn warning/error at thresholds
- [ ] File upload validation immediate and clear
- [ ] Password strength indicators real-time
