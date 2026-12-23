# Radio (Dark Mode)
> Single selectable option within a radio group for mutually exclusive choices in dark theme

## 🎯 Purpose & Usage

**What it is:** A Radio button is a circular selection control that allows users to select exactly one option from a set of mutually exclusive choices. When one radio button in a group is selected, all others are automatically deselected. Dark mode variant optimized for low-light environments with enhanced contrast and visibility.

**When to use:**
- When users must select exactly one option from 2-7 choices
- When all available options should be visible simultaneously
- For mutually exclusive selections where only one choice is valid
- In forms where the choice is required and cannot be deselected
- When options are distinct and clearly labeled
- For settings or preferences with predefined options
- When the default or recommended option should be pre-selected
- In low-light environments where dark mode reduces eye strain during extended use

**When NOT to use:**
- For multiple selections → Use checkbox instead
- For single optional selection that can be deselected → Use checkbox
- For more than 7 options → Use dropdown or select component
- For binary yes/no choices → Use switch or single checkbox
- For actions or commands → Use button
- When space is severely limited → Use dropdown
- For toggleable states → Use toggle button or switch
- In bright environments → Use light mode variant for better visibility

**ERP Context:**
- **Night Shift Reports:** Select report period "Current Shift", "Last 24 Hours", "This Week" on control room displays
- **After-Hours Settings:** Choose tax method or payment terms during evening system configuration
- **24/7 Order Processing:** Select shipping priority level on order forms across all shifts

## 🎨 Visual Properties

### Appearance Variants

#### Standard Radio Button
- **Visual:** 20px circular outline in mochi-border-dark (enhanced opacity) when unselected, filled center dot (8px) in matcha-primary-light when selected, with text label in matcha-primary-light to the right
- **Purpose:** Default for all form radio groups in dark mode
- **Tokens:** Border mochi-border-dark 2px, selected fill matcha-primary-light, label text matcha-primary-light 14px with 0.015em letter-spacing, spacing 8px between radio and label
- **Priority:** Standard - use for all dark mode radio button implementations

#### Radio with Description
- **Visual:** Standard radio with two-line text: bold primary label in matcha-primary-light and lighter secondary description text in matcha-secondary-light below
- **Purpose:** When options need additional explanation or context in dark interface
- **Tokens:** Primary label matcha-primary-light 14px semibold, secondary text matcha-secondary-light 13px regular at 85% opacity, 2px gap between lines
- **Priority:** Use when options are complex or unfamiliar

#### Radio Card
- **Visual:** Radio button integrated into larger card with enhanced border visibility, background changes on selection with subtle glow
- **Purpose:** When options have rich content (icons, descriptions, pricing) in dark theme
- **Tokens:** Card background anmitsu-elevated, border mochi-border-dark 1px, selected border matcha-primary-dark 2px, selected background matcha-soft-dark, subtle glow matcha-glow-dark
- **Priority:** Use for prominent selections like subscription plans or configuration options

### Size Options

#### Small
- **Radio size:** 16px diameter
- **Dot size:** 6px when selected
- **Label font:** 13px regular with 0.01em letter-spacing
- **Touch target:** 32×32px minimum
- **Use case:** Dense forms, compact layouts, inline options in dark mode

#### Medium (Default)
- **Radio size:** 20px diameter
- **Dot size:** 8px when selected
- **Label font:** 14px regular with 0.015em letter-spacing
- **Touch target:** 40×40px minimum
- **Use case:** Standard forms, most radio button groups in dark theme

#### Large
- **Radio size:** 24px diameter
- **Dot size:** 10px when selected
- **Label font:** 15px medium with 0.02em letter-spacing
- **Touch target:** 48×48px minimum
- **Use case:** Touch interfaces, mobile forms, accessibility needs in dark mode

### Color Tokens

| Element | Light Token | Dark Token | Description |
|---------|-------------|------------|-------------|
| Unselected border | mochi-border | mochi-border-dark | Enhanced opacity for visibility |
| Unselected background | sakura-primary | anmitsu-base | Radio interior, true dark |
| Selected border | matcha-primary | matcha-primary-dark | Emphasized outline with glow |
| Selected dot | matcha-primary | matcha-primary-light | High contrast inner circle |
| Selected glow | none | matcha-glow-dark | Subtle glow for depth |
| Label text | matcha-primary | matcha-primary-light | Brightened for readability |
| Description text | matcha-secondary | matcha-secondary-light | Secondary text, 85% opacity |
| Hover background | mochi-hover | mochi-hover-dark | 12% white overlay on circle |
| Focus ring | waffle-focus | waffle-focus-dark | High contrast indicator |
| Focus glow | none | waffle-glow-dark | Enhanced visibility |
| Disabled border | mochi-disabled | mochi-disabled-dark | Inactive outline |
| Disabled dot | matcha-disabled | matcha-disabled-dark | Inactive selected state |
| Disabled text | matcha-disabled | matcha-disabled-dark | 60% opacity |
| Card background (unselected) | sakura-primary | anmitsu-elevated | Elevated surface |
| Card background (selected) | matcha-soft | matcha-soft-dark | Active with glow |
| Card border (unselected) | mochi-border | mochi-border-dark | Enhanced opacity |
| Card border (selected) | matcha-primary | matcha-primary-dark | Active outline with glow |
| Error border | waffle-error | waffle-error-dark | Validation error |
| Error text | waffle-error | waffle-error-light | Error message, enhanced |

## 🔄 States & Behaviors

### Default State (Unselected)
- **Visual change:** 20px circular outline in mochi-border-dark (2px, enhanced opacity), empty interior with anmitsu-base background, label in matcha-primary-light with enhanced letter-spacing
- **Trigger:** Component initialization without selection, or another radio in group selected
- **Duration:** Persistent until this radio is selected
- **Tokens:** Border mochi-border-dark 2px, background anmitsu-base, label matcha-primary-light

### Default State (Selected)
- **Visual change:** 20px circular border in matcha-primary-dark (emphasized), 8px filled dot in center with matcha-primary-light color, subtle glow effect, label in matcha-primary-light
- **Trigger:** User clicks this radio, or component initialized with this option selected
- **Duration:** Persistent until another radio in group is selected
- **Tokens:** Border matcha-primary-dark 2px, dot matcha-primary-light 8px diameter, glow matcha-glow-dark, label matcha-primary-light

### Hover State (Unselected)
- **Visual change:** Subtle mochi-hover-dark background with 12% white overlay appears behind radio circle (24px diameter), border brightens, cursor becomes pointer
- **Trigger:** Mouse enters radio button or label area
- **Duration:** Instantaneous (0ms), persists while hovering, 150ms glow transition
- **Tokens:** Background mochi-hover-dark + rgba(255,255,255,0.12) 24px circle, border mochi-border-dark brightened 15%, cursor pointer

### Hover State (Selected)
- **Visual change:** Subtle mochi-hover-dark background with 12% white overlay appears behind radio circle, selected dot and glow remain visible, cursor pointer
- **Trigger:** Mouse enters selected radio button or label area
- **Duration:** Instantaneous (0ms), persists while hovering, glow intensifies
- **Tokens:** Background mochi-hover-dark + rgba(255,255,255,0.12) 24px circle, border and dot maintain colors, glow enhanced

### Pressed State
- **Visual change:** Background lightens to mochi-pressed-dark (20% white overlay), radio may scale slightly (98%), selection immediately changes on mouse down
- **Trigger:** Mouse down on radio or label
- **Duration:** 100ms press feedback, selection changes immediately
- **Tokens:** Background mochi-pressed-dark + rgba(255,255,255,0.20), transform scale(0.98), immediate selection

### Focus State (Unselected)
- **Visual change:** 3px waffle-focus-dark ring with enhanced glow around radio circle, 2px offset, radio maintains unselected appearance, ring pulses subtly
- **Trigger:** Tab key navigation to radio button
- **Duration:** Persistent until blur, Space key selects radio, ring pulses every 2s
- **Tokens:** Outline 3px solid waffle-focus-dark, offset 2px, glow waffle-glow-dark

### Focus State (Selected)
- **Visual change:** 3px waffle-focus-dark ring with enhanced glow around radio circle, 2px offset, radio maintains selected appearance with dot and glow
- **Trigger:** Tab key navigation to selected radio button
- **Duration:** Persistent until blur, ring pulses every 2s
- **Tokens:** Outline 3px solid waffle-focus-dark, offset 2px, glow waffle-glow-dark enhanced, dot visible

### Disabled State (Unselected)
- **Visual change:** Border changes to mochi-disabled-dark, label changes to matcha-disabled-dark, opacity 0.6 (higher than light mode), cursor not-allowed
- **Trigger:** Programmatic disabled attribute, dependent field not met, insufficient permissions
- **Duration:** Persistent until enabled
- **Tokens:** Border mochi-disabled-dark, label matcha-disabled-dark, opacity 0.6, cursor not-allowed

### Disabled State (Selected)
- **Visual change:** Border and dot change to matcha-disabled-dark, label changes to matcha-disabled-dark, opacity 0.6, cursor not-allowed, selection locked, no glow
- **Trigger:** Programmatic disabled while selected
- **Duration:** Persistent until enabled
- **Tokens:** Border and dot matcha-disabled-dark, label matcha-disabled-dark, opacity 0.6, no glow

### Error State
- **Visual change:** Radio border changes to waffle-error-dark (2px), error message appears below in waffle-error-light text with enhanced contrast, error icon may appear
- **Trigger:** Form validation fails, no radio selected in required group, or invalid selection
- **Duration:** Persists until valid selection made
- **Tokens:** Border waffle-error-dark 2px, error text waffle-error-light 13px, icon waffle-error-light

## 📐 Layout & Spacing

### Internal Spacing
- **Radio-label gap:** 8px between radio circle and label text
- **Description spacing:** 2px vertical gap between primary label and description
- **Radio padding:** 4px internal padding around radio circle for touch target expansion
- **Card padding:** 16px padding inside radio card variant
- **Glow offset:** 2px for subtle glow effect around selected radio

### External Spacing
- **Vertical spacing:** 12px between radio options in vertical list
- **Horizontal spacing:** 20px between radio options in horizontal layout
- **Group spacing:** 8px between radio group label and first option
- **Bottom margin:** 20px below radio group before next form element
- **Error message spacing:** 4px above error message from last radio option
- **Glow consideration:** Additional 2px clearance for glow effect

### Sizing Constraints
- **Radio circle:** Small 16px, Medium 20px, Large 24px diameter
- **Touch target:** Minimum 32×32px (small), 40×40px (medium), 48×48px (large)
- **Label max-width:** 400px (wraps to multiple lines if longer)
- **Radio card min-width:** 200px for adequate content
- **Radio card max-width:** 400px per card
- **Group max-width:** 600px for readability

## ♿ Accessibility Requirements

### Contrast Requirements
- **Desktop minimum:** 7:1 for label text against dark background (WCAG AAA)
- **Desktop target:** 10:1 for label text (enhanced dark mode)
- **Mobile minimum:** 7:1 for label text (WCAG AAA enforced)
- **Mobile target:** 12:1 for label text (maximum contrast)
- **Focus indicator:** 4.5:1 minimum contrast against dark background
- **Radio border:** 3:1 minimum contrast against anmitsu-base background
- **Selected dot:** 4.5:1 minimum contrast against radio interior
- **Error state:** 7:1 contrast for error message text
- **Glow enhancement:** Glow effects enhance but do not replace contrast requirements

### Keyboard Navigation
- **Tab:** Focus moves to radio group with glowing focus ring (first radio or selected radio)
- **Arrow keys:** Navigate between radio options in group with smooth transitions (Up/Down or Left/Right)
- **Space:** Selects focused radio button with brief visual feedback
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
- **Dark mode:** No special announcements needed; screen readers are theme-agnostic

### Touch Targets
- **Desktop minimum:** 32×32px for small, 40×40px for medium
- **Mobile minimum:** 48×48px for all sizes
- **Touch area:** Entire radio + label area is clickable
- **Spacing:** 8px minimum between radio button touch targets
- **Glow consideration:** Glow is visual only, does not affect touch target size

## 🎯 Usage Rules

### Mandatory Rules

1. **Mutual exclusivity:** Only one radio button in a group can be selected at a time
2. **Always use in groups:** Radio buttons must have at least 2 options (use checkbox for single option)
3. **Enhanced contrast in dark mode:** All text and borders must meet WCAG AAA (7:1) minimum contrast in dark mode environments

### Best Practices

#### Do:
- **Do** use enhanced letter-spacing (0.015-0.02em) for better readability in dark mode
- **Do** apply subtle glow effects to selected radio buttons for depth and visibility
- **Do** use brighter hover overlays (12% white) compared to light mode (4% black)
- **Do** test contrast ratios specifically for dark backgrounds
- **Do** provide glow effects on focus rings for enhanced visibility
- **Do** use 60% opacity for disabled states (not 50% like light mode)
- **Do** increase description text opacity to 85% (vs 80% in light) for visibility
- **Do** enhance border opacity for clear definition against dark backgrounds

#### Don't:
- **Don't** use pure white text (matcha-primary-light maintains balanced brightness)
- **Don't** rely solely on glow effects to indicate state → Maintain contrast requirements
- **Don't** reduce contrast below 7:1 for any text elements
- **Don't** use dark mode radio buttons on light backgrounds → Ensure theme consistency
- **Don't** make glow effects too intense → Keep subtle for professionalism
- **Don't** forget to test in actual low-light conditions, not just simulated dark mode
- **Don't** use more than 7 options even in dark mode → Use dropdown instead
- **Don't** apply same disabled opacity as light mode → Use 0.6 instead of 0.5

### Decision Matrix

| Scenario | Use Radio Button (Dark) | Alternative | Reason |
|----------|-------------------------|-------------|--------|
| Night shift report period selection | ✅ Yes | - | Mutually exclusive, visible in dark mode |
| Late-night country selection (20+ options) | ❌ No | Dropdown | Too many options |
| Evening feature toggle | ❌ No | Switch or checkbox | Not mutually exclusive group |
| Multiple status filters at night | ❌ No | Checkbox group | Multiple selections needed |
| After-hours tax method (2 options) | ✅ Yes | - | Binary mutually exclusive in dark UI |
| 24/7 dashboard view mode | ⚠️ Maybe | Segmented control | Consider immediate feedback |
| Bright office environment | ❌ No | Light mode variant | Poor contrast in bright light |
| User prefers light theme | ❌ No | Light mode variant | Respect user preference |
| Subscription plan selection | ✅ Yes (card variant) | - | Prominent choice in dark interface |
| OLED display optimization | ✅ Yes | - | Reduces burn-in risk |

## 📱 Platform-Specific Adaptations

### Mobile Adaptations (≤768px)
- **Size:** Default to Large (24px radio, 48px touch target) in dark mode
- **Spacing:** Increase vertical spacing to 16px between options
- **Labels:** May wrap to multiple lines on narrow screens with enhanced letter-spacing
- **Touch area:** Entire row (radio + label + padding) is tappable
- **Haptic feedback:** Medium tap feedback on selection
- **Radio cards:** Full-width cards with 16px margin and enhanced glow on selection
- **Stacking:** Always stack vertically, never horizontal
- **Night mode optimization:** Reduce overall brightness by 10% for OLED displays

### Desktop Adaptations (>768px)
- **Size:** Default to Medium (20px radio, 40px touch target)
- **Spacing:** Standard 12px vertical spacing
- **Hover states:** Show hover background with glow enhancement on radio circle
- **Horizontal layout:** Acceptable for 2-3 short options with ample space
- **Radio cards:** Can arrange 2-3 columns if cards are narrow
- **Mouse interaction:** Entire label area clickable
- **Glow effects:** More subtle on desktop, enhanced on hover

### Dark Mode Specific Considerations
- **OLED optimization:** Use true black (anmitsu-base) for unselected radio interiors
- **Brightness adaptation:** Reduce luminosity by 15% if system brightness below 30%
- **Blue light reduction:** Warm color temperature applied to all bright elements after 10 PM
- **Glow intensity:** Auto-adjust glow based on ambient light sensor (if available)
- **Text rendering:** Increase font weight by one step (regular→medium) for better anti-aliasing
- **Border visibility:** Always use enhanced opacity borders for definition
- **Focus persistence:** Maintain focus indicators longer (3s vs 2s) for better tracking in dark
- **Animation smoothness:** Use longer transitions (200ms vs 150ms) for perceived smoothness
- **Contrast presets:** Provide "High Contrast Dark" mode that increases all contrasts to 10:1+

## 🏭 ERP-Specific Guidelines

### Night Shift Report Period Selection
- **Variant:** Standard radio buttons with enhanced visibility
- **Size:** Large (24px) for control room displays and tablets
- **Placement:** Report generation panel in warehouse management system
- **Options:** "Current Shift" (pre-selected), "Last 24 Hours", "This Week", "Custom Range"
- **Quantity:** 4 options in vertical list
- **Notes:** Enhanced contrast (10:1) for visibility across warehouse; large touch targets; "Current Shift" dynamically shows shift times; "Custom Range" opens date picker; icons show clock/calendar with glow

### After-Hours System Configuration
- **Variant:** Radio with description and warning indicators
- **Size:** Medium (20px) in settings panel
- **Placement:** Tax calculation settings during evening system setup
- **Options:** "Tax Inclusive" with "Prices include tax amount" description and info icon, "Tax Exclusive" with "Tax added to prices at checkout" description and info icon
- **Quantity:** 2 options with descriptions
- **Notes:** Prominent warning that changing affects all products; requires confirmation dialog; shows example calculation for each; icons with glow; enhanced contrast for critical setting

### 24/7 Order Priority Selection
- **Variant:** Standard radio buttons with color-coded indicators and glow
- **Size:** Medium (20px) in order forms across all shifts
- **Placement:** Priority section of order creation form
- **Options:** "Low" (green dot with glow), "Normal" (blue dot - pre-selected), "High" (yellow dot with glow), "Urgent" (red dot with enhanced glow and pulse)
- **Quantity:** 4 options in horizontal layout (desktop) or vertical (mobile)
- **Notes:** Color-coded dots with matching glow effects; "Urgent" shows warning about resource allocation with animated pulse; selection affects scheduling; works across day/night shifts

### Evening Financial Close Period
- **Variant:** Radio card variant with enhanced borders
- **Size:** Large (24px) in financial close dashboard
- **Placement:** Period selection step in month-end close wizard
- **Options:** Cards for "Current Period", "Prior Period", "Quarter to Date", "Year to Date"
- **Quantity:** 4 radio cards in 2-column grid (desktop) or stacked (mobile)
- **Notes:** Each card shows date range and transaction count; icons show calendar with glow; enhanced borders for financial data review; cards have elevated appearance (anmitsu-elevated); selected card shows matcha-soft-dark background with glow

### Mobile App Shipping Method (Dark Theme)
- **Variant:** Radio card with pricing, icons, and glow effects
- **Size:** Large (24px) for mobile-friendly selection
- **Placement:** Checkout flow, shipping step in customer mobile app
- **Options:** Cards for "Standard ($5.99, 5-7 days)", "Express ($12.99, 2-3 days)", "Overnight ($24.99, next day)"
- **Quantity:** 3 radio cards, full-width stacked
- **Notes:** Icons show delivery truck speed with glow; estimated arrival date shown; "Standard" pre-selected; selection updates order total with animation; free shipping threshold message if applicable; enhanced contrast for evening shopping

### Production Dashboard Priority Filter
- **Variant:** Radio with icons and status indicators
- **Size:** Medium (20px) in production monitoring dashboard
- **Placement:** Filter panel in 24/7 production control interface
- **Options:** "All Orders" (pre-selected), "High Priority Only", "Urgent Only", "Overdue"
- **Quantity:** 4 filter options
- **Notes:** Icons show priority levels with color-coded glow; selection filters production line cards in real-time; count badges show number of orders per filter; "Overdue" has pulsing red indicator; works across all shifts

### Customer Portal Subscription Tier (Dark)
- **Variant:** Radio card with pricing and feature lists
- **Size:** Large (24px) for prominent selection
- **Placement:** Subscription upgrade modal in dark-themed customer portal
- **Options:** Cards for "Basic ($29/mo)", "Professional ($99/mo)", "Enterprise (Custom)"
- **Quantity:** 3 subscription tiers
- **Notes:** Each card shows feature bullets with checkmarks; "Professional" shows "Recommended" badge with glow; current tier indicator; icons show tier level with glow; click opens checkout or contact form; enhanced pricing visibility with matcha-primary-light color

## 🔗 Related Components

### Often Used Together
- **Label (Dark):** Group label (fieldset legend) for radio button group in dark forms
- **Field (Dark):** Radio group wrapper with label and error message in dark theme
- **Form (Dark):** Radio buttons within dark-themed form submission flows
- **Button (Dark):** Submit button to confirm radio selection
- **Tooltip (Dark):** Additional context with anmitsu-elevated background for complex options
- **Icon (Dark):** Visual indicators with glow for radio card or option types
- **Badge (Dark):** "Recommended" or "Popular" indicators with glow on options

### Component Alternatives

**Use Radio Button (Dark) when:**
- Operating in low-light environment (evening/night)
- User has enabled dark mode preference
- Selecting 1 from 2-7 mutually exclusive options
- All options should be visible simultaneously
- 24/7 operations spanning day/night shifts
- Form input with predefined choices
- Working on OLED displays (reduces burn-in)

**Use Radio Button (Light) instead when:**
- Operating in bright office environment
- User prefers light theme
- Printing or exporting to PDF
- Presenting on projector

**Use Checkbox (Dark) instead when:**
- Multiple selections allowed
- Single optional selection that can be toggled off
- Independent options (not mutually exclusive)

**Use Dropdown (Dark) instead when:**
- More than 7 options
- Space is limited
- Options are familiar (countries, states)

**Use Segmented Control (Dark) instead when:**
- 2-5 options with equal importance
- Switching between views or modes
- Immediate visual feedback on selection

**Use Switch (Dark) instead when:**
- Binary on/off choice
- Settings or preferences toggle
- Immediate effect on selection

## 📊 Implementation Checklist

### Component-Specific Checks
- [ ] Only one radio can be selected at a time within group
- [ ] At least 2 radio options present (never single radio)
- [ ] One option pre-selected by default (unless "None" is valid)
- [ ] Entire label area is clickable, not just radio circle
- [ ] Radio circle is 20px (medium) with 8px selected dot in dark mode
- [ ] Labels have enhanced letter-spacing (0.015em) for readability
- [ ] Selected radio has subtle glow effect (matcha-glow-dark)
- [ ] Group label present (fieldset legend or aria-labelledby)
- [ ] Required indicator shown if selection is mandatory
- [ ] Error message appears below group if validation fails

### Dark Mode Specific Checks
- [ ] Label text meets 7:1 minimum contrast (WCAG AAA)
- [ ] Critical radio groups meet 10:1 contrast for maximum visibility
- [ ] Glow effects applied to selected state for depth
- [ ] Enhanced letter-spacing for all text elements
- [ ] Hover overlays use 12% white (not 4% black)
- [ ] Disabled state uses 0.6 opacity (not 0.5)
- [ ] Description text uses 85% opacity (not 80%)
- [ ] Border opacity enhanced for clear definition
- [ ] Focus ring includes enhanced glow for visibility
- [ ] Component tested in actual dark environment

### Accessibility Checks
- [ ] Radio buttons wrapped in fieldset with legend, or use role="radiogroup"
- [ ] Each radio has proper `<input type="radio">` element
- [ ] All radios in group share same `name` attribute
- [ ] `aria-checked="true/false"` state correctly reflects selection
- [ ] Tab moves focus to radio group with glowing focus ring
- [ ] Arrow keys navigate between radio options smoothly
- [ ] Space key selects focused radio with visual feedback
- [ ] Focus ring contrast meets 4.5:1 against dark background
- [ ] Screen reader announces checked/not checked state
- [ ] Required group has `aria-required="true"`
- [ ] Error state uses `aria-invalid` and `aria-describedby`
- [ ] Touch targets meet 48×48px on mobile
- [ ] Radio border meets 3:1 contrast against anmitsu-base

### Cross-Platform Checks
- [ ] Mobile defaults to Large size (24px radio, 48px touch target)
- [ ] Desktop uses Medium size (20px radio, 40px touch target)
- [ ] Mobile radios stack vertically with 16px spacing
- [ ] Desktop radios may be horizontal for 2-3 short options
- [ ] Hover states function without sticky hover on mobile
- [ ] Haptic feedback implemented on mobile platforms
- [ ] Dark theme tokens applied consistently
- [ ] Component tested in Safari (iOS night mode), Chrome, Firefox, Edge
- [ ] Labels wrap correctly on narrow screens
- [ ] Radio cards full-width on mobile
- [ ] OLED displays tested for burn-in prevention
- [ ] Night shift/blue light reduction compatible

### ERP Integration Checks
- [ ] Default option pre-selected based on user preferences
- [ ] Required radio groups show validation error if none selected
- [ ] Selection triggers dependent field updates
- [ ] Confirmation dialog for critical selections (tax method)
- [ ] Tooltips with anmitsu-elevated background provide context
- [ ] Radio cards show pricing, descriptions with enhanced contrast
- [ ] Icons with glow enhance option recognition
- [ ] "Recommended" badges guide user choice
- [ ] Enhanced contrast applied for night shift operations (10:1)
- [ ] Color-coded indicators have matching glow effects
