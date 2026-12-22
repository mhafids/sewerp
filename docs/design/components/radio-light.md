# Radio (Light Mode)
> Single selectable option within a radio group for mutually exclusive choices

## 🎯 Purpose & Usage

**What it is:** A Radio button is a circular selection control that allows users to select exactly one option from a set of mutually exclusive choices. When one radio button in a group is selected, all others are automatically deselected.

**When to use:**
- When users must select exactly one option from 2-7 choices
- When all available options should be visible simultaneously
- For mutually exclusive selections where only one choice is valid
- In forms where the choice is required and cannot be deselected
- When options are distinct and clearly labeled
- For settings or preferences with predefined options
- When the default or recommended option should be pre-selected

**When NOT to use:**
- For multiple selections → Use checkbox instead
- For single optional selection that can be deselected → Use checkbox
- For more than 7 options → Use dropdown or select component
- For binary yes/no choices → Use switch or single checkbox
- For actions or commands → Use button
- When space is severely limited → Use dropdown
- For toggleable states → Use toggle button or switch

**ERP Context:**
- **Invoice Payment Terms:** Select one from "Net 30", "Net 60", "Due on Receipt", "Cash on Delivery"
- **Tax Calculation Method:** Choose "Inclusive" or "Exclusive"
- **Report Period:** Select "Current Month", "Last Month", "Quarter", "Year"

## 🎨 Visual Properties

### Appearance Variants

#### Standard Radio Button
- **Visual:** 20px circular outline in mochi-border when unselected, filled center dot (8px) in matcha-primary when selected, with text label to the right
- **Purpose:** Default for all form radio groups
- **Tokens:** Border mochi-border 2px, selected fill matcha-primary, label text matcha-primary 14px, spacing 8px between radio and label
- **Priority:** Standard - use for all radio button implementations

#### Radio with Description
- **Visual:** Standard radio with two-line text: bold primary label and lighter secondary description text below
- **Purpose:** When options need additional explanation or context
- **Tokens:** Primary label matcha-primary 14px semibold, secondary text matcha-secondary 13px regular, 2px gap between lines
- **Priority:** Use when options are complex or unfamiliar

#### Radio Card
- **Visual:** Radio button integrated into a larger card with border, background changes on selection
- **Purpose:** When options have rich content (icons, descriptions, pricing)
- **Tokens:** Card background sakura-primary, border mochi-border 1px, selected border matcha-primary 2px, selected background matcha-soft
- **Priority:** Use for prominent selections like subscription plans or configuration options

### Size Options

#### Small
- **Radio size:** 16px diameter
- **Dot size:** 6px when selected
- **Label font:** 13px regular
- **Touch target:** 32×32px minimum
- **Use case:** Dense forms, compact layouts, inline options

#### Medium (Default)
- **Radio size:** 20px diameter
- **Dot size:** 8px when selected
- **Label font:** 14px regular
- **Touch target:** 40×40px minimum
- **Use case:** Standard forms, most radio button groups

#### Large
- **Radio size:** 24px diameter
- **Dot size:** 10px when selected
- **Label font:** 15px medium
- **Touch target:** 48×48px minimum
- **Use case:** Touch interfaces, mobile forms, accessibility needs

### Color Tokens

| Element | Light Token | Dark Token | Description |
|---------|-------------|------------|-------------|
| Unselected border | mochi-border | mochi-border-dark | Radio circle outline |
| Unselected background | sakura-primary | anmitsu-base | Radio interior |
| Selected border | matcha-primary | matcha-primary-dark | Emphasized outline when selected |
| Selected dot | matcha-primary | matcha-primary-light | Inner filled circle |
| Label text | matcha-primary | matcha-primary-light | Main label |
| Description text | matcha-secondary | matcha-secondary-light | Secondary text |
| Hover background | mochi-hover | mochi-hover-dark | Subtle circle background on hover |
| Focus ring | waffle-focus | waffle-focus-dark | Keyboard focus indicator |
| Disabled border | mochi-disabled | mochi-disabled-dark | Inactive outline |
| Disabled dot | matcha-disabled | matcha-disabled-dark | Inactive selected state |
| Disabled text | matcha-disabled | matcha-disabled-dark | Inactive label |
| Card background (unselected) | sakura-primary | anmitsu-elevated | Radio card base |
| Card background (selected) | matcha-soft | matcha-soft-dark | Radio card active |
| Card border (unselected) | mochi-border | mochi-border-dark | Card outline |
| Card border (selected) | matcha-primary | matcha-primary-dark | Card active outline |
| Error border | waffle-error | waffle-error-dark | Validation error state |
| Error text | waffle-error | waffle-error-light | Error message |

## 🔄 States & Behaviors

### Default State (Unselected)
- **Visual change:** 20px circular outline in mochi-border (2px), empty interior with sakura-primary background, label in matcha-primary
- **Trigger:** Component initialization without selection, or another radio in group selected
- **Duration:** Persistent until this radio is selected
- **Tokens:** Border mochi-border 2px, background sakura-primary, label matcha-primary

### Default State (Selected)
- **Visual change:** 20px circular border in matcha-primary (emphasized), 8px filled dot in center with matcha-primary color, label in matcha-primary
- **Trigger:** User clicks this radio, or component initialized with this option selected
- **Duration:** Persistent until another radio in group is selected
- **Tokens:** Border matcha-primary 2px, dot matcha-primary 8px diameter, label matcha-primary

### Hover State (Unselected)
- **Visual change:** Subtle mochi-hover background appears behind radio circle (24px diameter), border may darken slightly, cursor becomes pointer
- **Trigger:** Mouse enters radio button or label area
- **Duration:** Instantaneous (0ms), persists while hovering
- **Tokens:** Background mochi-hover 24px circle, border mochi-border darkened 10%, cursor pointer

### Hover State (Selected)
- **Visual change:** Subtle mochi-hover background appears behind radio circle, selected dot remains visible, cursor pointer
- **Trigger:** Mouse enters selected radio button or label area
- **Duration:** Instantaneous (0ms), persists while hovering
- **Tokens:** Background mochi-hover 24px circle, border and dot maintain matcha-primary

### Pressed State
- **Visual change:** Background darkens to mochi-pressed, radio may scale slightly (98%), selection immediately changes on mouse down
- **Trigger:** Mouse down on radio or label
- **Duration:** 100ms press feedback, selection changes immediately
- **Tokens:** Background mochi-pressed, transform scale(0.98), immediate selection

### Focus State (Unselected)
- **Visual change:** 3px waffle-focus ring around radio circle, 2px offset, radio maintains unselected appearance
- **Trigger:** Tab key navigation to radio button
- **Duration:** Persistent until blur, Space key selects radio
- **Tokens:** Outline 3px solid waffle-focus, offset 2px

### Focus State (Selected)
- **Visual change:** 3px waffle-focus ring around radio circle, 2px offset, radio maintains selected appearance with dot
- **Trigger:** Tab key navigation to selected radio button
- **Duration:** Persistent until blur
- **Tokens:** Outline 3px solid waffle-focus, offset 2px, dot visible

### Disabled State (Unselected)
- **Visual change:** Border changes to mochi-disabled, label changes to matcha-disabled, opacity 0.5, cursor not-allowed
- **Trigger:** Programmatic disabled attribute, dependent field not met, insufficient permissions
- **Duration:** Persistent until enabled
- **Tokens:** Border mochi-disabled, label matcha-disabled, opacity 0.5, cursor not-allowed

### Disabled State (Selected)
- **Visual change:** Border and dot change to matcha-disabled, label changes to matcha-disabled, opacity 0.5, cursor not-allowed, selection locked
- **Trigger:** Programmatic disabled while selected
- **Duration:** Persistent until enabled
- **Tokens:** Border and dot matcha-disabled, label matcha-disabled, opacity 0.5

### Error State
- **Visual change:** Radio border changes to waffle-error (2px), error message appears below in waffle-error text, error icon may appear
- **Trigger:** Form validation fails, no radio selected in required group, or invalid selection
- **Duration:** Persists until valid selection made
- **Tokens:** Border waffle-error 2px, error text waffle-error 13px, icon waffle-error

## 📐 Layout & Spacing

### Internal Spacing
- **Radio-label gap:** 8px between radio circle and label text
- **Description spacing:** 2px vertical gap between primary label and description
- **Radio padding:** 4px internal padding around radio circle for touch target expansion
- **Card padding:** 16px padding inside radio card variant

### External Spacing
- **Vertical spacing:** 12px between radio options in vertical list
- **Horizontal spacing:** 20px between radio options in horizontal layout
- **Group spacing:** 8px between radio group label and first option
- **Bottom margin:** 20px below radio group before next form element
- **Error message spacing:** 4px above error message from last radio option

### Sizing Constraints
- **Radio circle:** Small 16px, Medium 20px, Large 24px diameter
- **Touch target:** Minimum 32×32px (small), 40×40px (medium), 48×48px (large)
- **Label max-width:** 400px (wraps to multiple lines if longer)
- **Radio card min-width:** 200px for adequate content
- **Radio card max-width:** 400px per card
- **Group max-width:** 600px for readability

## ♿ Accessibility Requirements

### Contrast Requirements
- **Desktop minimum:** 4.5:1 for label text (WCAG AA)
- **Desktop target:** 7:1 for label text (WCAG AAA)
- **Mobile minimum:** 4.5:1 for label text (WCAG AA)
- **Mobile target:** 7:1 for label text (enhanced visibility)
- **Focus indicator:** 3:1 minimum contrast against background
- **Radio border:** 3:1 minimum contrast against background
- **Selected dot:** 3:1 minimum contrast against radio interior
- **Error state:** 4.5:1 contrast for error message text

### Keyboard Navigation
- **Tab:** Focus moves to radio group (first radio or selected radio)
- **Arrow keys:** Navigate between radio options in group (Up/Down or Left/Right)
- **Space:** Selects focused radio button
- **Tab (from group):** Moves focus to next form element

### Screen Reader Support
- **Radio ARIA:** `<input type="radio" role="radio" aria-checked="true/false">`
- **Group label:** `<fieldset>` with `<legend>` for group, or `role="radiogroup"` with `aria-labelledby`
- **State announcement:** Screen reader announces "[Label], radio button, checked" or "not checked"
- **Group announcement:** "[Group Label], radio group, [X] of [Y]"
- **Required group:** `aria-required="true"` on fieldset or radiogroup
- **Error state:** `aria-invalid="true"` and `aria-describedby` linking to error message
- **Disabled state:** `aria-disabled="true"` with announcement "[Label], radio button, disabled"
- **Description text:** Use `aria-describedby` to link secondary description to radio

### Touch Targets
- **Desktop minimum:** 32×32px for small, 40×40px for medium
- **Mobile minimum:** 48×48px for all sizes
- **Touch area:** Entire radio + label area is clickable
- **Spacing:** 8px minimum between radio button touch targets

## 🎯 Usage Rules

### Mandatory Rules

1. **Mutual exclusivity:** Only one radio button in a group can be selected at a time
2. **Always use in groups:** Radio buttons must have at least 2 options (use checkbox for single option)
3. **Pre-select default:** One option should typically be pre-selected unless "None" is a valid choice

### Best Practices

#### Do:
- **Do** use radio buttons for 2-7 mutually exclusive options
- **Do** arrange vertically for easier scanning (horizontal only for 2-3 short options)
- **Do** pre-select the most common or recommended option
- **Do** make entire label clickable, not just the circle
- **Do** use clear, concise labels (1-5 words)
- **Do** provide group label describing what user is choosing
- **Do** place labels to the right of radio buttons (left-to-right languages)
- **Do** keep radio groups together visually (fieldset or container)

#### Don't:
- **Don't** use radio buttons for multiple selections → Use checkboxes
- **Don't** exceed 7 options in a radio group → Use dropdown or select
- **Don't** use radio buttons for actions → Use buttons
- **Don't** make all options deselectable → Use checkboxes if "none" is valid
- **Don't** use radio buttons for toggleable states → Use switch or toggle button
- **Don't** place radio buttons far apart → Keep grouped visually
- **Don't** change page or trigger actions on selection → Require submit button
- **Don't** use radio buttons when options aren't truly mutually exclusive

### Decision Matrix

| Scenario | Use Radio Button | Alternative | Reason |
|----------|-----------------|-------------|--------|
| Select 1 from 3-5 payment terms | ✅ Yes | - | Mutually exclusive, visible |
| Select 1 from 20 countries | ❌ No | Dropdown | Too many options |
| Enable/disable single feature | ❌ No | Switch or checkbox | Not mutually exclusive group |
| Select multiple invoice statuses | ❌ No | Checkbox group | Multiple selections needed |
| Choose tax calculation method (2 options) | ✅ Yes | - | Binary mutually exclusive choice |
| Filter by date range | ⚠️ Maybe | Segmented control or dropdown | Consider space and frequency |
| Required form field selection | ✅ Yes | - | Shows all options, pre-select one |
| Optional add-on selection | ❌ No | Checkbox | Optional, can be deselected |
| Navigate between views | ❌ No | Tabs or segmented control | Navigation pattern |
| Choose subscription plan | ✅ Yes (card variant) | - | Prominent mutually exclusive choice |

## 📱 Platform-Specific Adaptations

### Mobile Adaptations (≤768px)
- **Size:** Default to Large (24px radio, 48px touch target)
- **Spacing:** Increase vertical spacing to 16px between options
- **Labels:** May wrap to multiple lines on narrow screens
- **Touch area:** Entire row (radio + label + padding) is tappable
- **Haptic feedback:** Light tap feedback on selection
- **Radio cards:** Full-width cards with 16px margin
- **Stacking:** Always stack vertically, never horizontal

### Desktop Adaptations (>768px)
- **Size:** Default to Medium (20px radio, 40px touch target)
- **Spacing:** Standard 12px vertical spacing
- **Hover states:** Show hover background on radio circle
- **Horizontal layout:** Acceptable for 2-3 short options with ample space
- **Radio cards:** Can arrange 2-3 columns if cards are narrow
- **Mouse interaction:** Entire label area clickable

### Dark Mode Adaptations
- **Unselected border:** mochi-border-dark with enhanced opacity
- **Unselected background:** anmitsu-base (true black or dark gray)
- **Selected border:** matcha-primary-dark with enhanced visibility
- **Selected dot:** matcha-primary-light for high contrast
- **Label text:** matcha-primary-light for readability
- **Hover background:** mochi-hover-dark with 12% white overlay
- **Focus ring:** waffle-focus-dark with higher contrast
- **Card background:** anmitsu-elevated for unselected, matcha-soft-dark for selected
- **Disabled state:** 0.6 opacity instead of 0.5

## 🏭 ERP-Specific Guidelines

### Invoice Payment Terms Selection
- **Variant:** Standard radio buttons
- **Size:** Medium (20px) in invoice form
- **Placement:** Payment terms section of invoice creation form
- **Options:** "Net 30" (pre-selected), "Net 60", "Due on Receipt", "Cash on Delivery"
- **Quantity:** 4 options in vertical list
- **Notes:** Pre-select customer's default terms; required field with validation; tooltips explain each term; selection updates invoice due date automatically

### Tax Calculation Method
- **Variant:** Radio with description
- **Size:** Medium (20px) in company settings
- **Placement:** Tax settings panel in system configuration
- **Options:** "Tax Inclusive" with "Prices include tax amount" description, "Tax Exclusive" with "Tax added to prices at checkout" description
- **Quantity:** 2 options
- **Notes:** Prominent warning that changing affects all products; requires confirmation; shows example calculation for each option

### Report Period Selector
- **Variant:** Radio card variant
- **Size:** Large (24px) in report generation wizard
- **Placement:** First step of report wizard, center of screen
- **Options:** Cards for "Current Month", "Last Month", "This Quarter", "This Year", "Custom Range"
- **Quantity:** 5 radio cards in 2-column grid (desktop) or stacked (mobile)
- **Notes:** Each card shows date range; "Custom Range" opens date picker on selection; icons show calendar/clock; most common period pre-selected

### Production Order Priority
- **Variant:** Standard radio buttons with color indicators
- **Size:** Medium (20px) in production order form
- **Placement:** Priority section of production order creation
- **Options:** "Low" (green dot), "Normal" (blue dot - pre-selected), "High" (yellow dot), "Urgent" (red dot)
- **Quantity:** 4 options in horizontal layout (desktop) or vertical (mobile)
- **Notes:** Color-coded dots before labels; "Urgent" shows warning about resource allocation; selection affects scheduling algorithm

### Shipping Method Selection (Customer Portal)
- **Variant:** Radio card with pricing and icons
- **Size:** Large (24px) for mobile-friendly selection
- **Placement:** Checkout flow, shipping step
- **Options:** Cards for "Standard Shipping ($5.99, 5-7 days)", "Express Shipping ($12.99, 2-3 days)", "Overnight ($24.99, next day)"
- **Quantity:** 3 radio cards, full-width stacked
- **Notes:** Icons show delivery truck speed; estimated arrival date shown; "Standard" pre-selected; selection updates order total; free shipping threshold message if applicable

### Financial Report Type
- **Variant:** Radio with description and icons
- **Size:** Medium (20px) in report center
- **Placement:** Report selection dialog
- **Options:** "Profit & Loss" with "Revenue and expenses summary" description, "Balance Sheet" with "Assets, liabilities, equity" description, "Cash Flow" with "Operating, investing, financing activities" description
- **Quantity:** 3-6 report types
- **Notes:** Icons show report type (chart, balance, money); description helps users choose correct report; selection shows available date ranges; preview thumbnail on hover

## 🔗 Related Components

### Often Used Together
- **Label:** Group label (fieldset legend) for radio button group
- **Field:** Radio group wrapper with label and error message
- **Form:** Radio buttons within form submission flows
- **Button:** Submit button to confirm radio selection
- **Tooltip:** Additional context for complex options
- **Icon:** Visual indicators for radio card or option types
- **Badge:** "Recommended" or "Popular" indicators on options

### Component Alternatives

**Use Radio Button when:**
- Selecting 1 from 2-7 mutually exclusive options
- All options should be visible simultaneously
- Selection is required
- Options are distinct and clearly labeled
- Form input with predefined choices

**Use Checkbox instead when:**
- Multiple selections allowed
- Single optional selection that can be toggled off
- Independent options (not mutually exclusive)
- Each option represents a boolean choice

**Use Dropdown instead when:**
- More than 7 options
- Space is limited
- Options are familiar (countries, states)
- Mobile-first interface with many options

**Use Segmented Control instead when:**
- 2-5 options with equal importance
- Switching between views or modes
- Options form a connected group visually
- Immediate visual feedback on selection

**Use Switch instead when:**
- Binary on/off choice
- Settings or preferences toggle
- Immediate effect on selection
- No submit button required

**Use Tabs instead when:**
- Navigating between content sections
- Switching views in same interface
- Content changes based on selection
- Not a form input

## 📊 Implementation Checklist

### Component-Specific Checks
- [ ] Only one radio can be selected at a time within group
- [ ] At least 2 radio options present (never single radio)
- [ ] One option pre-selected by default (unless "None" is valid)
- [ ] Entire label area is clickable, not just radio circle
- [ ] Radio circle is 20px (medium) with 8px selected dot
- [ ] Labels are clear and concise (1-5 words)
- [ ] Vertical arrangement for 4+ options
- [ ] Group label present (fieldset legend or aria-labelledby)
- [ ] Required indicator shown if selection is mandatory
- [ ] Error message appears below group if validation fails

### Accessibility Checks
- [ ] Radio buttons wrapped in fieldset with legend, or use role="radiogroup"
- [ ] Each radio has proper `<input type="radio">` element
- [ ] All radios in group share same `name` attribute
- [ ] `aria-checked="true/false"` state correctly reflects selection
- [ ] Tab moves focus to radio group (first or selected radio)
- [ ] Arrow keys navigate between radio options in group
- [ ] Space key selects focused radio
- [ ] Focus ring visible and meets 3:1 contrast minimum
- [ ] Screen reader announces "[Label], radio button, checked/not checked"
- [ ] Required group has `aria-required="true"`
- [ ] Error state uses `aria-invalid` and `aria-describedby`
- [ ] Touch targets meet 48×48px on mobile, 32×32px minimum on desktop
- [ ] Label text meets 4.5:1 contrast (target 7:1)
- [ ] Radio border meets 3:1 contrast against background

### Cross-Platform Checks
- [ ] Mobile uses Large size (24px radio, 48px touch target)
- [ ] Desktop uses Medium size (20px radio, 40px touch target)
- [ ] Mobile radios stack vertically with 16px spacing
- [ ] Desktop radios may be horizontal for 2-3 short options
- [ ] Hover states function on desktop (not sticky on mobile)
- [ ] Haptic feedback implemented on mobile platforms
- [ ] Dark mode uses appropriate token variants
- [ ] Component tested in Safari, Chrome, Firefox, Edge
- [ ] Labels wrap correctly on narrow screens
- [ ] Radio cards full-width on mobile, may be multi-column on desktop

### ERP Integration Checks
- [ ] Default option pre-selected based on user preferences or most common choice
- [ ] Required radio groups show validation error if none selected
- [ ] Selection triggers dependent field updates (e.g., invoice due date)
- [ ] Confirmation dialog for critical selections (e.g., tax method change)
- [ ] Tooltips provide additional context for complex options
- [ ] Radio cards show pricing, descriptions, or other rich content
- [ ] Icons or color indicators enhance option recognition
- [ ] "Recommended" or "Popular" badges guide user choice
- [ ] Form submission disabled until required radio groups have selection
