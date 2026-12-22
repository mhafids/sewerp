# Spin Button (Dark Mode)
> Numeric input with increment/decrement buttons for adjusting values within a range in dark theme

## 🎯 Purpose & Usage

**What it is:** A Spin Button (also called Number Input or Stepper) is a form control that allows users to enter numeric values or adjust them using increment (+) and decrement (-) buttons. It enforces numeric input within a defined range. Dark mode variant optimized for low-light environments with enhanced contrast and visibility.

**When to use:**
- When users need to enter or adjust numeric values (quantities, prices, percentages)
- When values have clear min/max boundaries
- For small incremental changes where precision matters (quantity: 1, 2, 3...)
- When users might prefer clicking buttons over typing (mobile, touch interfaces)
- For values with specific step increments (by 1, by 5, by 10, by 0.5)
- In forms where numeric input validation is critical
- When showing the numeric range helps users make decisions
- In low-light environments where dark mode reduces eye strain during extended use

**When NOT to use:**
- For very large ranges (1-10000) → Use text input with validation
- For non-numeric values → Use dropdown or text input
- When precise typing is faster than clicking (long numbers, decimals)
- For single-digit selections (0-9) → Consider dropdown or segmented control
- When space is severely limited → Use compact text input
- For read-only numeric display → Use text component
- In bright environments → Use light mode variant for better visibility

**ERP Context:**
- **Night Shift Orders:** Adjust product quantity during evening warehouse order processing
- **24/7 Production:** Set batch sizes on production planning dashboards across all shifts
- **After-Hours Inventory:** Configure reorder points during evening system maintenance

## 🎨 Visual Properties

### Appearance Variants

#### Standard Spin Button
- **Visual:** Rectangular input field with numeric value in matcha-primary-light, increment (+) button on right top, decrement (-) button on right bottom, stacked vertically, enhanced border visibility
- **Purpose:** Default for all numeric inputs with spin controls in dark mode
- **Tokens:** Border mochi-border-dark 1px, background anmitsu-elevated, text matcha-primary-light 14px with 0.015em letter-spacing, buttons mochi-soft-dark background, icons matcha-secondary-light 16px
- **Priority:** Standard - use for all dark mode spin button implementations

#### Spin Button with Unit Label
- **Visual:** Standard spin button with unit label ("kg", "%", "days") displayed inside or after the input in matcha-secondary-light
- **Purpose:** When numeric value has associated unit that aids understanding in dark interface
- **Tokens:** Unit label matcha-secondary-light 14px, positioned right of value with 4px gap or as suffix
- **Priority:** Use when unit clarifies the value meaning

#### Compact Spin Button (Inline)
- **Visual:** Smaller spin button with horizontal layout: decrement button, value, increment button in a row, enhanced button visibility
- **Purpose:** Space-constrained layouts like table cells or inline forms in dark mode
- **Tokens:** Height 32px, buttons on left/right of value, compact 8px padding, enhanced contrast
- **Priority:** Use in dense tables or compact interfaces

### Size Options

#### Small (Compact)
- **Height:** 32px
- **Input width:** 60px (accommodates 3-4 digits)
- **Padding:** 8px horizontal, 6px vertical
- **Font:** 13px regular with 0.01em letter-spacing
- **Button size:** 16px square (8px each when stacked)
- **Icon:** 12px plus/minus symbols with enhanced contrast
- **Use case:** Dense forms, table cells, compact layouts in dark mode

#### Medium (Default)
- **Height:** 40px
- **Input width:** 80px (accommodates 4-5 digits)
- **Padding:** 12px horizontal, 10px vertical
- **Font:** 14px regular with 0.015em letter-spacing
- **Button size:** 20px square (10px each when stacked)
- **Icon:** 16px plus/minus symbols
- **Use case:** Standard forms, most numeric inputs in dark theme

#### Large (Prominent)
- **Height:** 48px
- **Input width:** 100px (accommodates 5-6 digits)
- **Padding:** 16px horizontal, 12px vertical
- **Font:** 15px medium with 0.02em letter-spacing
- **Button size:** 24px square (12px each when stacked)
- **Icon:** 20px plus/minus symbols with enhanced visibility
- **Use case:** Touch interfaces, mobile forms, primary numeric inputs in dark mode

### Color Tokens

| Element | Light Token | Dark Token | Description |
|---------|-------------|------------|-------------|
| Input border | mochi-border | mochi-border-dark | Enhanced opacity outline |
| Input background | sakura-primary | anmitsu-elevated | Elevated field interior |
| Input text | matcha-primary | matcha-primary-light | High contrast numeric value |
| Unit label | matcha-secondary | matcha-secondary-light | Enhanced unit text |
| Button background | mochi-soft | mochi-soft-dark | Increment/decrement buttons |
| Button border | mochi-border | mochi-border-dark | Button outlines, enhanced |
| Button icon | matcha-secondary | matcha-secondary-light | Brightened plus/minus |
| Button hover background | mochi-hover | mochi-hover-dark | 12% white overlay |
| Button pressed background | mochi-pressed | mochi-pressed-dark | 20% white overlay |
| Button disabled | mochi-disabled | mochi-disabled-dark | Inactive button |
| Focus ring | waffle-focus | waffle-focus-dark | High contrast keyboard focus |
| Focus glow | none | waffle-glow-dark | Enhanced visibility |
| Input disabled background | mochi-disabled | mochi-disabled-dark | Inactive field |
| Input disabled text | matcha-disabled | matcha-disabled-dark | 60% opacity |
| Error border | waffle-error | waffle-error-dark | Validation error |
| Error text | waffle-error | waffle-error-light | Error message, enhanced |
| Min/max indicator | matcha-secondary | matcha-secondary-light | Range limits hint |

## 🔄 States & Behaviors

### Default State
- **Visual change:** Input field with current numeric value in matcha-primary-light with enhanced letter-spacing, two stacked buttons on right (+ on top, - on bottom), border mochi-border-dark, buttons mochi-soft-dark background
- **Trigger:** Component initialization with default or current value
- **Duration:** Persistent until interaction
- **Tokens:** Border mochi-border-dark 1px, background anmitsu-elevated, text matcha-primary-light, buttons mochi-soft-dark, icons matcha-secondary-light

### Input Focus State
- **Visual change:** 3px waffle-focus-dark ring with enhanced glow around entire component (input + buttons), border may strengthen to matcha-primary-dark, cursor appears in input, ring pulses subtly
- **Trigger:** Click on input field, Tab key navigation
- **Duration:** Persistent until blur, allows typing numeric values, ArrowUp/ArrowDown adjust value, ring pulses every 2s
- **Tokens:** Outline 3px solid waffle-focus-dark, offset 2px, glow waffle-glow-dark, border matcha-primary-dark optional

### Input Hover State
- **Visual change:** Border brightens to mochi-border-hover-dark, background shows subtle 8% white overlay, cursor becomes text cursor over input
- **Trigger:** Mouse enters input field area
- **Duration:** Instantaneous (0ms), persists while hovering, 150ms glow transition
- **Tokens:** Border mochi-border-hover-dark, background anmitsu-elevated + rgba(255,255,255,0.08), cursor text

### Increment Button Hover State
- **Visual change:** Increment (+) button background changes to mochi-hover-dark with 12% white overlay, cursor becomes pointer
- **Trigger:** Mouse enters increment button
- **Duration:** Instantaneous (0ms), persists while hovering
- **Tokens:** Button background mochi-hover-dark + rgba(255,255,255,0.12), cursor pointer

### Increment Button Pressed State
- **Visual change:** Button background lightens to mochi-pressed-dark (20% white overlay), value increments by step amount (default 1), brief scale reduction (98%)
- **Trigger:** Mouse down on increment button
- **Duration:** 100ms press feedback, value updates immediately, auto-repeat after 500ms hold
- **Tokens:** Background mochi-pressed-dark + rgba(255,255,255,0.20), transform scale(0.98), value += step

### Decrement Button Hover State
- **Visual change:** Decrement (-) button background changes to mochi-hover-dark with 12% white overlay, cursor becomes pointer
- **Trigger:** Mouse enters decrement button
- **Duration:** Instantaneous (0ms), persists while hovering
- **Tokens:** Button background mochi-hover-dark + rgba(255,255,255,0.12), cursor pointer

### Decrement Button Pressed State
- **Visual change:** Button background lightens to mochi-pressed-dark (20% white overlay), value decrements by step amount (default 1), brief scale reduction (98%)
- **Trigger:** Mouse down on decrement button
- **Duration:** 100ms press feedback, value updates immediately, auto-repeat after 500ms hold
- **Tokens:** Background mochi-pressed-dark + rgba(255,255,255,0.20), transform scale(0.98), value -= step

### At Maximum Value State
- **Visual change:** Increment (+) button disabled, shows mochi-disabled-dark background, icon matcha-disabled-dark, opacity 0.6 (higher than light mode), cursor not-allowed
- **Trigger:** Current value equals maximum allowed value
- **Duration:** Persistent until value decreases below maximum
- **Tokens:** Increment button background mochi-disabled-dark, icon matcha-disabled-dark, opacity 0.6, cursor not-allowed

### At Minimum Value State
- **Visual change:** Decrement (-) button disabled, shows mochi-disabled-dark background, icon matcha-disabled-dark, opacity 0.6, cursor not-allowed
- **Trigger:** Current value equals minimum allowed value
- **Duration:** Persistent until value increases above minimum
- **Tokens:** Decrement button background mochi-disabled-dark, icon matcha-disabled-dark, opacity 0.6, cursor not-allowed

### Disabled State
- **Visual change:** Entire component disabled: input shows mochi-disabled-dark background, text matcha-disabled-dark, both buttons disabled, opacity 0.6 (higher than light mode), cursor not-allowed, no glow
- **Trigger:** Programmatic disabled attribute, dependent field not met, insufficient permissions
- **Duration:** Persistent until enabled
- **Tokens:** Input background mochi-disabled-dark, text matcha-disabled-dark, buttons mochi-disabled-dark, opacity 0.6, cursor not-allowed

### Error State
- **Visual change:** Border changes to waffle-error-dark (2px), error message appears below in waffle-error-light text with enhanced contrast, error icon may appear
- **Trigger:** Validation fails (value out of range, non-numeric input, required field empty)
- **Duration:** Persists until valid value entered
- **Tokens:** Border waffle-error-dark 2px, error text waffle-error-light 13px below component, icon waffle-error-light

### Loading State (Rare)
- **Visual change:** Spinner with glow appears in input field, buttons disabled, value may show as placeholder
- **Trigger:** Async validation or server-side value calculation
- **Duration:** Persists until value loaded or error
- **Tokens:** Spinner sakura-primary with glow 20px in input, buttons disabled

## 📐 Layout & Spacing

### Internal Spacing
- **Input horizontal padding:** Small 8px, Medium 12px, Large 16px (left side only, right side reserved for buttons)
- **Input vertical padding:** Small 6px, Medium 10px, Large 12px
- **Button width:** Small 16px, Medium 20px, Large 24px
- **Button height (stacked):** Half of input height each
- **Button internal padding:** 2px for icon centering
- **Unit label gap:** 4px between value and unit label
- **Glow offset:** 2px for subtle glow effect around focused component

### External Spacing
- **Bottom margin:** 16px below spin button before next form element
- **Label spacing:** 8px above spin button from label
- **Error message spacing:** 4px above error message from component
- **Min/max hint spacing:** 4px below component for range hint text
- **Glow consideration:** Additional 2px clearance for glow effect

### Sizing Constraints
- **Input min-width:** Small 60px, Medium 80px, Large 100px
- **Input max-width:** 200px (wider inputs accommodate more digits but consider usability)
- **Component total width:** Input width + button width
- **Value display:** Right-aligned in input, truncates if exceeds width
- **Buttons:** Fixed width, always visible and accessible

## ♿ Accessibility Requirements

### Contrast Requirements
- **Desktop minimum:** 7:1 for numeric value text against dark background (WCAG AAA)
- **Desktop target:** 10:1 for optimal readability in dark environments
- **Mobile minimum:** 7:1 for numeric value text (WCAG AAA enforced)
- **Mobile target:** 12:1 for enhanced visibility
- **Focus indicator:** 4.5:1 minimum contrast against dark background
- **Border:** 3:1 minimum contrast against anmitsu-elevated background
- **Button icons:** 7:1 contrast against button background
- **Error state:** 7:1 contrast for error message
- **Glow enhancement:** Glow effects enhance but do not replace contrast requirements

### Keyboard Navigation
- **Tab:** Focus moves to spin button input field with glowing focus ring
- **ArrowUp:** Increment value by step amount with brief visual feedback
- **ArrowDown:** Decrement value by step amount with brief visual feedback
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
- **Dark mode:** No special announcements needed; screen readers are theme-agnostic

### Touch Targets
- **Desktop minimum:** 32px height for small, 40px for medium
- **Mobile minimum:** 48px height (large size)
- **Button touch area:** Each button (increment/decrement) must meet minimum separately
- **Input touch area:** Entire input field is tappable
- **Spacing:** Buttons are adjacent (no gap), but each has distinct touch target
- **Glow consideration:** Glow is visual only, does not affect touch target size

## 🎯 Usage Rules

### Mandatory Rules

1. **Define min and max:** Always specify minimum and maximum values to prevent out-of-range entries
2. **Set appropriate step:** Step increment should match the precision needed (1 for integers, 0.1 for one decimal, 5 for multiples of 5)
3. **Enhanced contrast in dark mode:** All text must meet WCAG AAA (7:1) minimum contrast in dark mode environments

### Best Practices

#### Do:
- **Do** use enhanced letter-spacing (0.015-0.02em) for better readability in dark mode
- **Do** apply subtle glow effects to focus state for enhanced visibility
- **Do** use brighter hover overlays (12% white) compared to light mode (4% black)
- **Do** test contrast ratios specifically for dark backgrounds
- **Do** provide glow effects on focus rings for enhanced visibility
- **Do** use 60% opacity for disabled states (not 50% like light mode)
- **Do** enhance border opacity for clear definition against dark backgrounds
- **Do** show min/max hint text with enhanced visibility

#### Don't:
- **Don't** use pure white text (matcha-primary-light maintains balanced brightness)
- **Don't** rely solely on glow effects to indicate state → Maintain contrast requirements
- **Don't** reduce contrast below 7:1 for any text elements
- **Don't** use dark mode spin button on light backgrounds → Ensure theme consistency
- **Don't** make glow effects too intense → Keep subtle for professionalism
- **Don't** forget to test in actual low-light conditions, not just simulated dark mode
- **Don't** use for very large ranges even in dark mode → Use text input
- **Don't** apply same disabled opacity as light mode → Use 0.6 instead of 0.5

### Decision Matrix

| Scenario | Use Spin Button (Dark) | Alternative | Reason |
|----------|------------------------|-------------|--------|
| Night shift order quantity | ✅ Yes | - | Clear range, enhanced visibility |
| Evening discount percentage | ✅ Yes (step 5) | Slider | Precise values needed |
| Year selection 1900-2024 | ❌ No | Date picker or dropdown | Large range |
| Bright office environment | ❌ No | Light mode variant | Poor contrast in bright light |
| User prefers light theme | ❌ No | Light mode variant | Respect user preference |
| 24/7 days until due | ✅ Yes (step 30) | - | Works across all shifts |
| After-hours batch size | ✅ Yes | - | Clear range with units |
| Table cell inline editing | ✅ Yes (compact) | - | Space-efficient |
| OLED display optimization | ✅ Yes | - | Reduces burn-in risk |
| Print or PDF export | ❌ No | Light mode variant | Better print quality |

## 📱 Platform-Specific Adaptations

### Mobile Adaptations (≤768px)
- **Size:** Default to Large (48px) for adequate touch target in dark mode
- **Button size:** 24px square (12px each when stacked) for touch comfort
- **Input width:** May expand to available width minus buttons
- **Haptic feedback:** Medium tap feedback on button press
- **Auto-repeat:** Longer initial delay (700ms) before auto-repeat on mobile
- **Keyboard:** May trigger numeric keyboard on input focus
- **Touch gestures:** Consider swipe up/down on input to increment/decrement
- **Night mode optimization:** Reduce overall brightness by 10% for OLED displays

### Desktop Adaptations (>768px)
- **Size:** Default to Medium (40px) for optimal density
- **Button size:** 20px square (10px each when stacked)
- **Hover states:** Show hover background with enhanced visibility on buttons and input border
- **Mouse wheel:** Support mouse wheel scroll over input to increment/decrement
- **Auto-repeat:** Fast auto-repeat (500ms initial delay, 100ms repeat rate)
- **Keyboard shortcuts:** PageUp/PageDown for large steps, Home/End for min/max
- **Glow effects:** Subtle glow on focus for better tracking

### Dark Mode Specific Considerations
- **OLED optimization:** Use true black (anmitsu-base) where appropriate
- **Brightness adaptation:** Reduce luminosity by 15% if system brightness below 30%
- **Blue light reduction:** Warm color temperature applied to all bright elements after 10 PM
- **Glow intensity:** Auto-adjust glow based on ambient light sensor (if available)
- **Text rendering:** Increase font weight by one step (regular→medium) for better anti-aliasing
- **Border visibility:** Always use enhanced opacity borders for definition
- **Focus persistence:** Maintain focus indicators longer (3s vs 2s) for better tracking in dark
- **Animation smoothness:** Use longer transitions (200ms vs 150ms) for perceived smoothness
- **Contrast presets:** Provide "High Contrast Dark" mode that increases all contrasts to 10:1+

## 🏭 ERP-Specific Guidelines

### Night Shift Order Quantity
- **Variant:** Standard spin button with enhanced visibility
- **Size:** Large (48px) for warehouse tablets
- **Placement:** Quantity column in night shift order entry
- **Range:** Min 1, Max 999, Step 1
- **Quantity:** One per line item
- **Notes:** Enhanced contrast (10:1) for warehouse lighting; pre-filled with 1; validation shows error if exceeds stock; auto-calculates line total; shows "In Stock: X" hint with high visibility; large touch targets for gloved hands

### 24/7 Production Batch Size
- **Variant:** Spin button with unit label and enhanced borders
- **Size:** Medium (40px) in production interface
- **Placement:** Batch size field in production planning dashboard
- **Range:** Min 1, Max 10000, Step 10 or 100
- **Quantity:** One per production order
- **Notes:** Step varies by product type; "units" shown as suffix; shows material requirements below with enhanced visibility; validates against equipment capacity; works across all shifts with consistent contrast

### After-Hours Discount Configuration
- **Variant:** Spin button with "%" unit label
- **Size:** Medium (40px) in pricing forms
- **Placement:** Discount field during evening price updates
- **Range:** Min 0%, Max 100%, Step 5%
- **Quantity:** One per discount field
- **Notes:** "%" symbol shown as suffix with enhanced visibility; step of 5% for quick adjustments; shows calculated discount amount below; validation ensures doesn't create negative total; can type precise values; enhanced contrast for financial review

### Evening Inventory Reorder Point
- **Variant:** Standard spin button with stock level indicator
- **Size:** Medium (40px) in inventory settings
- **Placement:** Reorder point configuration during system maintenance
- **Range:** Min 0, Max 9999, Step 1 or 10
- **Quantity:** One per product
- **Notes:** Shows current stock level with color-coded indicator (green=healthy, yellow=low, red=critical) and glow; validation warns if reorder point > stock; step of 10 for high-volume items; enhanced visibility for evening data entry

### Mobile Night Mode Payment Terms
- **Variant:** Spin button with "days" unit label
- **Size:** Large (48px) for mobile order app
- **Placement:** Payment terms in mobile invoice form
- **Range:** Min 0, Max 120 days, Step 30
- **Quantity:** Single field
- **Notes:** "days" shown as suffix; step of 30 for Net 30/60/90 standards; shows due date preview below; can type exact values; enhanced contrast for evening mobile use; common values: 0 (COD), 15, 30, 60, 90

### Control Room Temperature Settings
- **Variant:** Spin button with unit label and precision
- **Size:** Medium (40px) in control system interface
- **Placement:** Temperature setpoint in 24/7 monitoring dashboard
- **Range:** Min -50°C, Max 150°C, Step 0.5°C
- **Quantity:** Multiple setpoints per zone
- **Notes:** "°C" shown as suffix; decimal precision for exact control; shows current temperature vs setpoint with color-coded difference and glow; validation warns if outside safe range; works across all shifts with high visibility

## 🔗 Related Components

### Often Used Together
- **Label (Dark):** Field label above or beside spin button in dark forms
- **Field (Dark):** Wrapper component with label, spin button, error/hint messages
- **Form (Dark):** Spin button within dark-themed form submission flows
- **Button (Dark):** Submit button to confirm form with spin button values
- **Tooltip (Dark):** Additional context with anmitsu-elevated background for complex ranges
- **Slider (Dark):** Alternative for approximate value selection
- **Text Input (Dark):** Fallback when spin button range is too large

### Component Alternatives

**Use Spin Button (Dark) when:**
- Operating in low-light environment (evening/night)
- User has enabled dark mode preference
- Numeric input with clear min/max boundaries
- Small incremental adjustments needed
- 24/7 operations spanning day/night shifts
- Touch interfaces where clicking is easier
- Working on OLED displays (reduces burn-in)

**Use Spin Button (Light) instead when:**
- Operating in bright office environment
- User prefers light theme
- Printing or exporting to PDF
- Presenting on projector

**Use Text Input (Dark) instead when:**
- Very large numeric ranges
- Free-form numeric entry preferred
- Precision typing is faster
- Complex numeric formats

**Use Slider (Dark) instead when:**
- Approximate values acceptable
- Visual range representation important
- Continuous range without discrete steps

**Use Dropdown (Dark) instead when:**
- Specific discrete values only
- Non-numeric labels associated
- 5-15 predefined options

## 📊 Implementation Checklist

### Component-Specific Checks
- [ ] Min and max values defined and enforced
- [ ] Step increment set appropriately for use case
- [ ] Increment button disabled when value = max
- [ ] Decrement button disabled when value = min
- [ ] Value updates immediately on button click
- [ ] Auto-repeat implemented on button hold (500ms delay)
- [ ] Direct typing supported in input field
- [ ] Numeric validation on blur
- [ ] ArrowUp/ArrowDown keys increment/decrement
- [ ] PageUp/PageDown keys do large steps
- [ ] Home/End keys jump to min/max
- [ ] Unit label shown when applicable with enhanced visibility
- [ ] Default value pre-filled
- [ ] Error message appears if validation fails
- [ ] Min/max hint text shown with enhanced contrast

### Dark Mode Specific Checks
- [ ] Numeric value meets 7:1 minimum contrast (WCAG AAA)
- [ ] Critical inputs meet 10:1 contrast for maximum visibility
- [ ] Glow effects applied to focus state for enhanced visibility
- [ ] Enhanced letter-spacing (0.015-0.02em) for all text
- [ ] Hover overlays use 12% white (not 4% black)
- [ ] Disabled state uses 0.6 opacity (not 0.5)
- [ ] Border opacity enhanced for clear definition
- [ ] Button icons meet 7:1 contrast
- [ ] Focus ring includes enhanced glow
- [ ] Component tested in actual dark environment

### Accessibility Checks
- [ ] Input has role="spinbutton"
- [ ] aria-valuemin, aria-valuemax, aria-valuenow set
- [ ] aria-valuetext includes unit
- [ ] Tab moves focus to input with glowing focus ring
- [ ] ArrowUp/Down adjust value from keyboard
- [ ] Screen reader announces value changes
- [ ] Buttons have descriptive aria-labels
- [ ] Focus ring contrast meets 4.5:1 against dark background
- [ ] Required field has aria-required="true"
- [ ] Error state uses aria-invalid and aria-describedby
- [ ] Touch targets meet 48px on mobile
- [ ] Numeric value meets 7:1 contrast

### Cross-Platform Checks
- [ ] Mobile defaults to Large size (48px)
- [ ] Desktop uses Medium size (40px) with appropriate contrast
- [ ] Mobile buttons are 24px square (12px each when stacked)
- [ ] Desktop buttons are 20px square (10px each when stacked)
- [ ] Hover states function without sticky hover on mobile
- [ ] Haptic feedback implemented on mobile
- [ ] Mouse wheel scroll supported on desktop
- [ ] Numeric keyboard triggered on mobile
- [ ] Dark theme tokens applied consistently
- [ ] Component tested in Safari (iOS night mode), Chrome, Firefox, Edge
- [ ] Auto-repeat timing appropriate for platform
- [ ] OLED displays tested for burn-in prevention
- [ ] Night shift/blue light reduction compatible

### ERP Integration Checks
- [ ] Default value appropriate for use case
- [ ] Validation errors shown clearly with enhanced contrast
- [ ] Related calculations update on value change
- [ ] Stock availability checked for quantity inputs
- [ ] Min/max values appropriate for business rules
- [ ] Step increments match business workflows
- [ ] Unit labels clarify meaning with enhanced visibility
- [ ] Hints show derived information with high contrast
- [ ] Compact variant used in dense tables
- [ ] Required fields indicated and validated
- [ ] Enhanced contrast applied for night shift operations (10:1)
- [ ] Color-coded indicators have matching glow effects
