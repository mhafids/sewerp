# Spin Button (Light Mode)
> Numeric input with increment/decrement buttons for adjusting values within a range

## 🎯 Purpose & Usage

**What it is:** A Spin Button (also called Number Input or Stepper) is a form control that allows users to enter numeric values or adjust them using increment (+) and decrement (-) buttons. It enforces numeric input within a defined range.

**When to use:**
- When users need to enter or adjust numeric values (quantities, prices, percentages)
- When values have clear min/max boundaries
- For small incremental changes where precision matters (quantity: 1, 2, 3...)
- When users might prefer clicking buttons over typing (mobile, touch interfaces)
- For values with specific step increments (by 1, by 5, by 10, by 0.5)
- In forms where numeric input validation is critical
- When showing the numeric range helps users make decisions

**When NOT to use:**
- For very large ranges (1-10000) → Use text input with validation
- For non-numeric values → Use dropdown or text input
- When precise typing is faster than clicking (long numbers, decimals)
- For single-digit selections (0-9) → Consider dropdown or segmented control
- When space is severely limited → Use compact text input
- For read-only numeric display → Use text component

**ERP Context:**
- **Order Quantity:** Adjust product quantity from 1 to 999 in order line items
- **Discount Percentage:** Set discount from 0% to 100% with 5% increments
- **Days Until Due:** Set payment terms from 0 to 120 days with 30-day increments

## 🎨 Visual Properties

### Appearance Variants

#### Standard Spin Button
- **Visual:** Rectangular input field with numeric value, increment (+) button on right top, decrement (-) button on right bottom, stacked vertically
- **Purpose:** Default for all numeric inputs with spin controls
- **Tokens:** Border mochi-border 1px, background sakura-primary, text matcha-primary 14px, buttons mochi-soft background, icons matcha-secondary 16px
- **Priority:** Standard - use for all spin button implementations

#### Spin Button with Unit Label
- **Visual:** Standard spin button with unit label ("kg", "%", "days") displayed inside or after the input
- **Purpose:** When numeric value has associated unit that aids understanding
- **Tokens:** Unit label matcha-secondary 14px, positioned right of value with 4px gap or as suffix
- **Priority:** Use when unit clarifies the value meaning

#### Compact Spin Button (Inline)
- **Visual:** Smaller spin button with horizontal layout: decrement button, value, increment button in a row
- **Purpose:** Space-constrained layouts like table cells or inline forms
- **Tokens:** Height 32px, buttons on left/right of value, compact 8px padding
- **Priority:** Use in dense tables or compact interfaces

### Size Options

#### Small (Compact)
- **Height:** 32px
- **Input width:** 60px (accommodates 3-4 digits)
- **Padding:** 8px horizontal, 6px vertical
- **Font:** 13px regular
- **Button size:** 16px square (8px each when stacked)
- **Icon:** 12px plus/minus symbols
- **Use case:** Dense forms, table cells, compact layouts

#### Medium (Default)
- **Height:** 40px
- **Input width:** 80px (accommodates 4-5 digits)
- **Padding:** 12px horizontal, 10px vertical
- **Font:** 14px regular
- **Button size:** 20px square (10px each when stacked)
- **Icon:** 16px plus/minus symbols
- **Use case:** Standard forms, most numeric inputs

#### Large (Prominent)
- **Height:** 48px
- **Input width:** 100px (accommodates 5-6 digits)
- **Padding:** 16px horizontal, 12px vertical
- **Font:** 15px medium
- **Button size:** 24px square (12px each when stacked)
- **Icon:** 20px plus/minus symbols
- **Use case:** Touch interfaces, mobile forms, primary numeric inputs

### Color Tokens

| Element | Light Token | Dark Token | Description |
|---------|-------------|------------|-------------|
| Input border | mochi-border | mochi-border-dark | Field outline |
| Input background | sakura-primary | anmitsu-elevated | Field interior |
| Input text | matcha-primary | matcha-primary-light | Numeric value |
| Unit label | matcha-secondary | matcha-secondary-light | Unit text (%, kg, etc) |
| Button background | mochi-soft | mochi-soft-dark | Increment/decrement buttons |
| Button border | mochi-border | mochi-border-dark | Button outlines |
| Button icon | matcha-secondary | matcha-secondary-light | Plus/minus symbols |
| Button hover background | mochi-hover | mochi-hover-dark | Button hover state |
| Button pressed background | mochi-pressed | mochi-pressed-dark | Button pressed state |
| Button disabled | mochi-disabled | mochi-disabled-dark | Inactive button |
| Focus ring | waffle-focus | waffle-focus-dark | Keyboard focus |
| Input disabled background | mochi-disabled | mochi-disabled-dark | Inactive field |
| Input disabled text | matcha-disabled | matcha-disabled-dark | Inactive value |
| Error border | waffle-error | waffle-error-dark | Validation error |
| Error text | waffle-error | waffle-error-light | Error message |
| Min/max indicator | matcha-secondary | matcha-secondary-light | Range limits hint |

## 🔄 States & Behaviors

### Default State
- **Visual change:** Input field with current numeric value, two stacked buttons on right (+ on top, - on bottom), border mochi-border, buttons mochi-soft background
- **Trigger:** Component initialization with default or current value
- **Duration:** Persistent until interaction
- **Tokens:** Border mochi-border 1px, background sakura-primary, text matcha-primary, buttons mochi-soft, icons matcha-secondary

### Input Focus State
- **Visual change:** 3px waffle-focus ring around entire component (input + buttons), border may strengthen to matcha-primary, cursor appears in input
- **Trigger:** Click on input field, Tab key navigation
- **Duration:** Persistent until blur, allows typing numeric values, ArrowUp/ArrowDown adjust value
- **Tokens:** Outline 3px solid waffle-focus, offset 2px, border matcha-primary optional

### Input Hover State
- **Visual change:** Border darkens to mochi-border-hover, cursor becomes text cursor over input
- **Trigger:** Mouse enters input field area
- **Duration:** Instantaneous (0ms), persists while hovering
- **Tokens:** Border mochi-border-hover, cursor text

### Increment Button Hover State
- **Visual change:** Increment (+) button background changes to mochi-hover, cursor becomes pointer
- **Trigger:** Mouse enters increment button
- **Duration:** Instantaneous (0ms), persists while hovering
- **Tokens:** Button background mochi-hover, cursor pointer

### Increment Button Pressed State
- **Visual change:** Button background darkens to mochi-pressed, value increments by step amount (default 1), brief scale reduction (98%)
- **Trigger:** Mouse down on increment button
- **Duration:** 100ms press feedback, value updates immediately, auto-repeat after 500ms hold
- **Tokens:** Background mochi-pressed, transform scale(0.98), value += step

### Decrement Button Hover State
- **Visual change:** Decrement (-) button background changes to mochi-hover, cursor becomes pointer
- **Trigger:** Mouse enters decrement button
- **Duration:** Instantaneous (0ms), persists while hovering
- **Tokens:** Button background mochi-hover, cursor pointer

### Decrement Button Pressed State
- **Visual change:** Button background darkens to mochi-pressed, value decrements by step amount (default 1), brief scale reduction (98%)
- **Trigger:** Mouse down on decrement button
- **Duration:** 100ms press feedback, value updates immediately, auto-repeat after 500ms hold
- **Tokens:** Background mochi-pressed, transform scale(0.98), value -= step

### At Maximum Value State
- **Visual change:** Increment (+) button disabled, shows mochi-disabled background, icon matcha-disabled, cursor not-allowed
- **Trigger:** Current value equals maximum allowed value
- **Duration:** Persistent until value decreases below maximum
- **Tokens:** Increment button background mochi-disabled, icon matcha-disabled, opacity 0.5, cursor not-allowed

### At Minimum Value State
- **Visual change:** Decrement (-) button disabled, shows mochi-disabled background, icon matcha-disabled, cursor not-allowed
- **Trigger:** Current value equals minimum allowed value
- **Duration:** Persistent until value increases above minimum
- **Tokens:** Decrement button background mochi-disabled, icon matcha-disabled, opacity 0.5, cursor not-allowed

### Disabled State
- **Visual change:** Entire component disabled: input shows mochi-disabled background, text matcha-disabled, both buttons disabled, opacity 0.5, cursor not-allowed
- **Trigger:** Programmatic disabled attribute, dependent field not met, insufficient permissions
- **Duration:** Persistent until enabled
- **Tokens:** Input background mochi-disabled, text matcha-disabled, buttons mochi-disabled, opacity 0.5, cursor not-allowed

### Error State
- **Visual change:** Border changes to waffle-error (2px), error message appears below in waffle-error text, error icon may appear
- **Trigger:** Validation fails (value out of range, non-numeric input, required field empty)
- **Duration:** Persists until valid value entered
- **Tokens:** Border waffle-error 2px, error text waffle-error 13px below component, icon waffle-error

### Loading State (Rare)
- **Visual change:** Spinner appears in input field, buttons disabled, value may show as placeholder
- **Trigger:** Async validation or server-side value calculation
- **Duration:** Persists until value loaded or error
- **Tokens:** Spinner matcha-primary 20px in input, buttons disabled

## 📐 Layout & Spacing

### Internal Spacing
- **Input horizontal padding:** Small 8px, Medium 12px, Large 16px (left side only, right side reserved for buttons)
- **Input vertical padding:** Small 6px, Medium 10px, Large 12px
- **Button width:** Small 16px, Medium 20px, Large 24px
- **Button height (stacked):** Half of input height each
- **Button internal padding:** 2px for icon centering
- **Unit label gap:** 4px between value and unit label

### External Spacing
- **Bottom margin:** 16px below spin button before next form element
- **Label spacing:** 8px above spin button from label
- **Error message spacing:** 4px above error message from component
- **Min/max hint spacing:** 4px below component for range hint text

### Sizing Constraints
- **Input min-width:** Small 60px, Medium 80px, Large 100px
- **Input max-width:** 200px (wider inputs accommodate more digits but consider usability)
- **Component total width:** Input width + button width
- **Value display:** Right-aligned in input, truncates if exceeds width
- **Buttons:** Fixed width, always visible and accessible

## ♿ Accessibility Requirements

### Contrast Requirements
- **Desktop minimum:** 4.5:1 for numeric value text (WCAG AA)
- **Desktop target:** 7:1 for optimal readability (WCAG AAA)
- **Mobile minimum:** 4.5:1 for numeric value text (WCAG AA)
- **Mobile target:** 7:1 for enhanced visibility
- **Focus indicator:** 3:1 minimum contrast against background
- **Border:** 3:1 minimum contrast against page background
- **Button icons:** 4.5:1 contrast against button background
- **Error state:** 4.5:1 contrast for error message

### Keyboard Navigation
- **Tab:** Focus moves to spin button input field
- **ArrowUp:** Increment value by step amount
- **ArrowDown:** Decrement value by step amount
- **PageUp:** Increment by larger step (10x step, if applicable)
- **PageDown:** Decrement by larger step (10x step, if applicable)
- **Home:** Jump to minimum value
- **End:** Jump to maximum value
- **Type numbers:** Directly enter numeric value
- **Enter:** Submit or move to next field (depends on form context)

### Screen Reader Support
- **Input ARIA:** `<input type="number" role="spinbutton" aria-valuemin="0" aria-valuemax="100" aria-valuenow="50" aria-valuetext="50 percent">`
- **State announcement:** Screen reader announces "[Label], spin button, [Value] [Unit], between [Min] and [Max]"
- **Value change:** Announces new value when incremented/decremented
- **Button labels:** `aria-label="Increase [Label]"` and `aria-label="Decrease [Label]"`
- **Required field:** `aria-required="true"` on input
- **Error state:** `aria-invalid="true"` and `aria-describedby` linking to error message
- **Disabled state:** `aria-disabled="true"` with announcement "[Label], spin button, disabled"
- **Unit label:** Include unit in `aria-valuetext` ("50 percent", "10 kilograms")

### Touch Targets
- **Desktop minimum:** 32px height for small, 40px for medium
- **Mobile minimum:** 48px height (large size)
- **Button touch area:** Each button (increment/decrement) must meet minimum separately
- **Input touch area:** Entire input field is tappable
- **Spacing:** Buttons are adjacent (no gap), but each has distinct touch target

## 🎯 Usage Rules

### Mandatory Rules

1. **Define min and max:** Always specify minimum and maximum values to prevent out-of-range entries
2. **Set appropriate step:** Step increment should match the precision needed (1 for integers, 0.1 for one decimal, 5 for multiples of 5)
3. **Disable buttons at limits:** Increment button disabled at max value, decrement button disabled at min value

### Best Practices

#### Do:
- **Do** set sensible min/max boundaries (quantity: 1-999, percentage: 0-100)
- **Do** use appropriate step increments (quantity: 1, discount: 5, days: 30)
- **Do** show unit labels when they clarify meaning (%, kg, days, hrs)
- **Do** pre-fill with sensible default value (quantity: 1, percentage: 0)
- **Do** provide visual feedback on button press
- **Do** support direct typing for faster input of known values
- **Do** show min/max hint text below component for guidance
- **Do** implement auto-repeat on button hold (after 500ms delay)
- **Do** validate on blur and show errors clearly

#### Don't:
- **Don't** use spin button for very large ranges (1-10000) → Use text input
- **Don't** make step increment too large (users lose fine control)
- **Don't** make step increment too small (too many clicks needed)
- **Don't** allow buttons to push value beyond min/max → Disable at limits
- **Don't** hide the numeric value → Always show current value
- **Don't** make input too narrow → Ensure digits fit comfortably
- **Don't** use for non-numeric values → Wrong component
- **Don't** forget to show validation errors clearly

### Decision Matrix

| Scenario | Use Spin Button | Alternative | Reason |
|----------|----------------|-------------|--------|
| Order quantity 1-999 | ✅ Yes | - | Clear range, small increments |
| Discount percentage 0-100% | ✅ Yes (step 5) | Slider | Precise values needed |
| Year selection 1900-2024 | ❌ No | Date picker or dropdown | Large range, specific values |
| Single digit 0-9 | ⚠️ Maybe | Dropdown or segmented control | Few options, consider UI |
| Price with decimals $0.00-$999.99 | ⚠️ Maybe | Text input with validation | Typing may be faster |
| Days until due 0-120 | ✅ Yes (step 30) | - | Clear range, logical steps |
| Temperature -50 to 150°C | ✅ Yes | - | Numeric range with unit |
| Quantity in table cell | ✅ Yes (compact) | - | Inline editing |
| Read-only quantity display | ❌ No | Text component | No editing needed |
| Priority level 1-5 | ⚠️ Maybe | Radio buttons or dropdown | Few discrete options |

## 📱 Platform-Specific Adaptations

### Mobile Adaptations (≤768px)
- **Size:** Default to Large (48px) for adequate touch target
- **Button size:** 24px square (12px each when stacked) for touch comfort
- **Input width:** May expand to available width minus buttons
- **Haptic feedback:** Light tap feedback on button press
- **Auto-repeat:** Longer initial delay (700ms) before auto-repeat on mobile
- **Keyboard:** May trigger numeric keyboard on input focus
- **Touch gestures:** Consider swipe up/down on input to increment/decrement

### Desktop Adaptations (>768px)
- **Size:** Default to Medium (40px) for optimal density
- **Button size:** 20px square (10px each when stacked)
- **Hover states:** Show hover background on buttons and input border
- **Mouse wheel:** Support mouse wheel scroll over input to increment/decrement
- **Auto-repeat:** Fast auto-repeat (500ms initial delay, 100ms repeat rate)
- **Keyboard shortcuts:** PageUp/PageDown for large steps, Home/End for min/max

### Dark Mode Adaptations
- **Input background:** anmitsu-elevated for elevated appearance
- **Input border:** mochi-border-dark with enhanced opacity
- **Input text:** matcha-primary-light for high contrast
- **Button background:** mochi-soft-dark for button base
- **Button hover:** mochi-hover-dark with 12% white overlay
- **Button pressed:** mochi-pressed-dark with enhanced feedback
- **Focus ring:** waffle-focus-dark with higher contrast
- **Disabled state:** 0.6 opacity instead of 0.5

## 🏭 ERP-Specific Guidelines

### Order Line Item Quantity
- **Variant:** Standard spin button with compact inline variant for tables
- **Size:** Medium (40px) in order forms, Small (32px) in table cells
- **Placement:** Quantity column in order entry forms and tables
- **Range:** Min 1, Max 999 (or product-specific max), Step 1
- **Quantity:** One per line item
- **Notes:** Pre-filled with 1; validation shows error if exceeds stock quantity; auto-calculates line total on change; compact variant in dense tables; large touch targets on mobile; shows "In Stock: X" hint below

### Discount Percentage
- **Variant:** Spin button with "%" unit label
- **Size:** Medium (40px) in pricing forms
- **Placement:** Discount field in invoice/quote forms
- **Range:** Min 0%, Max 100%, Step 5%
- **Quantity:** One per discount field
- **Notes:** "%" symbol shown as suffix; step of 5% for quick adjustments; shows calculated discount amount below; validation ensures doesn't create negative total; can type precise values like 7.5%

### Payment Terms (Days)
- **Variant:** Spin button with "days" unit label
- **Size:** Medium (40px) in invoice settings
- **Placement:** Payment terms section of invoice form
- **Range:** Min 0, Max 120 days, Step 30 (common terms: 0, 30, 60, 90, 120)
- **Quantity:** Single field
- **Notes:** "days" shown as suffix; step of 30 for Net 30/60/90 standards; shows due date preview below; can type exact values; common values: 0 (COD), 15, 30, 60, 90

### Production Batch Size
- **Variant:** Standard spin button with unit label
- **Size:** Medium (40px) in production order form
- **Placement:** Batch size field in production planning
- **Range:** Min 1, Max 10000, Step 10 or 100 (depends on product)
- **Quantity:** One per production order
- **Notes:** Step varies by product type (small parts: 10, large items: 1); shows material requirements calculation below; validates against equipment capacity; large steps for efficiency

### Reorder Point (Inventory)
- **Variant:** Spin button with "units" label
- **Size:** Medium (40px) in inventory settings
- **Placement:** Reorder point field in product inventory configuration
- **Range:** Min 0, Max 9999, Step 1 or 10
- **Quantity:** One per product
- **Notes:** Shows current stock level for reference; validation warns if reorder point > stock; step of 10 for high-volume items; calculates reorder quantity automatically

### Tax Rate Configuration
- **Variant:** Spin button with ".00%" precision
- **Size:** Medium (40px) in tax settings
- **Placement:** Tax rate field in company configuration
- **Range:** Min 0.00%, Max 99.99%, Step 0.25%
- **Quantity:** Multiple fields for different tax rates
- **Notes:** Two decimal precision for exact rates (like 20.50%); step of 0.25% or allow free typing; shows example calculation below; common rates have quick-select buttons above

## 🔗 Related Components

### Often Used Together
- **Label:** Field label above or beside spin button
- **Field:** Wrapper component with label, spin button, and error/hint messages
- **Form:** Spin button within form submission flows
- **Button:** Submit button to confirm form with spin button values
- **Tooltip:** Additional context on hover for complex ranges or units
- **Slider:** Alternative for approximate value selection (can use together)
- **Text Input:** Fallback when spin button range is too large

### Component Alternatives

**Use Spin Button when:**
- Numeric input with clear min/max boundaries
- Small incremental adjustments (quantity, percentage)
- Values have specific step increments
- Users benefit from visual increment/decrement
- Touch interfaces where clicking is easier than typing
- Range is 2-100 options with numeric progression

**Use Text Input instead when:**
- Very large numeric ranges (1-10000)
- Free-form numeric entry preferred
- Precision typing is faster than clicking
- No clear step increments
- Complex numeric formats (phone, credit card)

**Use Slider instead when:**
- Approximate values acceptable (not precise)
- Visual representation of range is important
- Continuous range without discrete steps
- Quick adjustment more important than precision

**Use Dropdown instead when:**
- Specific discrete values only (not continuous range)
- Non-numeric labels associated with values
- 5-15 predefined options
- Options need descriptions

**Use Radio Buttons instead when:**
- 2-6 discrete numeric options
- Each option needs label/description
- All options should be visible simultaneously

## 📊 Implementation Checklist

### Component-Specific Checks
- [ ] Min and max values defined and enforced
- [ ] Step increment set appropriately for use case
- [ ] Increment button disabled when value = max
- [ ] Decrement button disabled when value = min
- [ ] Value updates immediately on button click
- [ ] Auto-repeat implemented on button hold (500ms delay, 100ms repeat)
- [ ] Direct typing supported in input field
- [ ] Numeric validation on blur
- [ ] ArrowUp/ArrowDown keys increment/decrement value
- [ ] PageUp/PageDown keys do large steps (if applicable)
- [ ] Home/End keys jump to min/max values
- [ ] Unit label shown when applicable (%, kg, days)
- [ ] Default value pre-filled (typically min or common value)
- [ ] Error message appears if validation fails
- [ ] Min/max hint text shown below for guidance

### Accessibility Checks
- [ ] Input has role="spinbutton"
- [ ] aria-valuemin, aria-valuemax, aria-valuenow attributes set
- [ ] aria-valuetext includes unit ("50 percent", "10 days")
- [ ] Tab moves focus to input field
- [ ] ArrowUp/Down adjust value from keyboard
- [ ] Screen reader announces value changes
- [ ] Buttons have descriptive aria-labels ("Increase quantity", "Decrease quantity")
- [ ] Focus ring visible and meets 3:1 contrast
- [ ] Required field has aria-required="true"
- [ ] Error state uses aria-invalid and aria-describedby
- [ ] Touch targets meet 48px on mobile, 32px minimum on desktop
- [ ] Numeric value meets 4.5:1 contrast (target 7:1)
- [ ] Button icons meet 4.5:1 contrast

### Cross-Platform Checks
- [ ] Mobile uses Large size (48px) by default
- [ ] Desktop uses Medium size (40px) by default
- [ ] Mobile buttons are 24px square (12px each when stacked)
- [ ] Desktop buttons are 20px square (10px each when stacked)
- [ ] Hover states function on desktop
- [ ] Haptic feedback implemented on mobile
- [ ] Mouse wheel scroll supported on desktop
- [ ] Numeric keyboard triggered on mobile
- [ ] Dark mode uses appropriate token variants
- [ ] Component tested in Safari, Chrome, Firefox, Edge
- [ ] Auto-repeat timing appropriate for platform

### ERP Integration Checks
- [ ] Default value appropriate for use case (quantity: 1, discount: 0)
- [ ] Validation errors shown clearly (exceeds stock, out of range)
- [ ] Related calculations update on value change (line total, due date)
- [ ] Stock availability checked for quantity inputs
- [ ] Min/max values appropriate for business rules
- [ ] Step increments match business workflows (Net 30 terms, batch sizes)
- [ ] Unit labels clarify meaning (%, days, units, kg)
- [ ] Hints show derived information (due date, discount amount, stock level)
- [ ] Compact variant used in dense tables
- [ ] Required fields indicated and validated
