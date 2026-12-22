# Dropdown (Dark Mode)
> Selection control that reveals a list of options in an overlay when activated in dark theme

## 🎯 Purpose & Usage

**What it is:** A Dropdown (also called Select) is a form control that allows users to choose one option from a collapsible list. It displays the currently selected value and reveals all available options in an overlay when clicked. Dark mode variant optimized for low-light environments with enhanced contrast and visibility.

**When to use:**
- When users need to select one option from 7+ choices (too many for radio buttons)
- When space is limited and options should be hidden until needed
- For familiar lists where users know what to expect (countries, states, months)
- When the current selection needs to be always visible
- For form inputs where the selected value is part of submitted data
- When options are dynamic or loaded from a data source
- For filtering or sorting controls where the current filter/sort is displayed
- In low-light environments where dark mode reduces eye strain during extended use

**When NOT to use:**
- For 2-6 options where space permits → Use radio buttons or segmented control
- For multiple selections → Use multi-select dropdown or checkbox group
- For actions or commands → Use menu button or button
- When all options should be visible simultaneously → Use radio group
- For navigation between pages → Use navigation menu or tabs
- For type-ahead search → Use autocomplete or combobox
- When users need to see option descriptions → Consider radio cards or list
- In bright environments → Use light mode variant for better visibility

**ERP Context:**
- **Night Shift Orders:** Select warehouse location from dropdown during evening order processing
- **24/7 Monitoring:** Choose alert severity filter from dropdown in control dashboards
- **After-Hours Reporting:** Select fiscal period from dropdown during month-end close

## 🎨 Visual Properties

### Appearance Variants

#### Standard Dropdown
- **Visual:** Rectangular field with mochi-border-dark outline (enhanced opacity), selected value text on left in matcha-primary-light, chevron-down icon on right, opens overlay below with anmitsu-elevated background
- **Purpose:** Default for all form dropdowns in dark mode
- **Tokens:** Border mochi-border-dark 1px, background anmitsu-elevated, text matcha-primary-light 14px with 0.015em letter-spacing, icon matcha-secondary-light, padding 12px horizontal
- **Priority:** Standard - use for all dark mode dropdown implementations

#### Dropdown with Search
- **Visual:** Standard dropdown that reveals search input with mochi-soft-dark background at top of overlay, allows type-ahead filtering with enhanced visibility
- **Purpose:** When dropdown has 15+ options or when users know what they're looking for
- **Tokens:** Search input with mochi-soft-dark background, magnifying glass icon with glow, filtered options below
- **Priority:** Use for dropdowns with many options (countries, customers, products)

#### Grouped Dropdown
- **Visual:** Options organized into labeled sections with dividers (20% opacity) in overlay, enhanced headers
- **Purpose:** When options have natural categories (US states by region, products by category)
- **Tokens:** Group headers in matcha-secondary-light 12px semibold, dividers mochi-border-dark at 20% opacity, indented options
- **Priority:** Use when categorization aids selection

#### Dropdown with Icons
- **Visual:** Each option has a leading icon or avatar in the options list, icons may have subtle glow
- **Purpose:** When visual indicators enhance recognition (users with avatars, file types with icons)
- **Tokens:** Icons 20px with 8px right margin, aligned with option text, subtle glow on selected
- **Priority:** Use when icons aid quick scanning and selection

### Size Options

#### Small (Compact)
- **Height:** 32px
- **Padding:** 10px horizontal, 8px vertical
- **Font:** 13px regular with 0.01em letter-spacing
- **Icon:** 16px chevron-down
- **Use case:** Dense forms, inline filters, compact layouts in dark mode

#### Medium (Default)
- **Height:** 40px
- **Padding:** 12px horizontal, 10px vertical
- **Font:** 14px regular with 0.015em letter-spacing
- **Icon:** 20px chevron-down
- **Use case:** Standard forms, most dropdown use cases in dark theme

#### Large (Prominent)
- **Height:** 48px
- **Padding:** 16px horizontal, 12px vertical
- **Font:** 15px medium with 0.02em letter-spacing
- **Icon:** 24px chevron-down
- **Use case:** Touch interfaces, mobile forms, primary selections in dark mode

### Color Tokens

| Element | Light Token | Dark Token | Description |
|---------|-------------|------------|-------------|
| Field border (closed) | mochi-border | mochi-border-dark | Enhanced opacity outline |
| Field background | sakura-primary | anmitsu-elevated | Elevated surface |
| Selected value text | matcha-primary | matcha-primary-light | High contrast current selection |
| Placeholder text | matcha-secondary | matcha-secondary-light | "Select..." prompt, enhanced |
| Chevron icon | matcha-secondary | matcha-secondary-light | Dropdown indicator |
| Field border (open) | matcha-primary | matcha-primary-dark | Active state with glow |
| Field border (hover) | mochi-border-hover | mochi-border-hover-dark | Brightened hover state |
| Field glow (open) | none | matcha-glow-dark | Subtle glow when active |
| Focus ring | waffle-focus | waffle-focus-dark | High contrast keyboard focus |
| Focus glow | none | waffle-glow-dark | Enhanced visibility |
| Options overlay background | sakura-primary | anmitsu-elevated | Elevated dropdown menu |
| Options overlay border | mochi-border | mochi-border-dark | 2px for definition |
| Options overlay shadow | mochi-shadow-lg | mochi-shadow-dark-lg | Enhanced elevation depth |
| Option text | matcha-primary | matcha-primary-light | Brightened option labels |
| Option hover background | mochi-hover | mochi-hover-dark | 12% white overlay |
| Option selected background | matcha-soft | matcha-soft-dark | Current selection in list |
| Option selected checkmark | matcha-primary | matcha-primary-light | Selection indicator with glow |
| Group header text | matcha-secondary | matcha-secondary-light | Category labels, enhanced |
| Divider | mochi-border | mochi-border-dark | 20% opacity separators |
| Disabled field background | mochi-disabled | mochi-disabled-dark | Inactive state |
| Disabled text | matcha-disabled | matcha-disabled-dark | 60% opacity |
| Error border | waffle-error | waffle-error-dark | Validation error |
| Error text | waffle-error | waffle-error-light | Error message, enhanced |
| Search input background | mochi-soft | mochi-soft-dark | Search field in overlay |
| No results text | matcha-secondary | matcha-secondary-light | Empty state message |

## 🔄 States & Behaviors

### Default State (Closed, No Selection)
- **Visual change:** Rectangular field with mochi-border-dark (enhanced opacity), placeholder text "Select..." in matcha-secondary-light with enhanced letter-spacing, chevron-down icon on right
- **Trigger:** Component initialization without pre-selected value
- **Duration:** Persistent until user clicks to open or selects value
- **Tokens:** Border mochi-border-dark 1px, background anmitsu-elevated, placeholder matcha-secondary-light, chevron matcha-secondary-light

### Default State (Closed, With Selection)
- **Visual change:** Rectangular field with mochi-border-dark, selected value text in matcha-primary-light with enhanced letter-spacing, chevron-down icon on right
- **Trigger:** User has selected a value, dropdown is closed
- **Duration:** Persistent until user clicks to change selection
- **Tokens:** Border mochi-border-dark 1px, background anmitsu-elevated, selected text matcha-primary-light, chevron matcha-secondary-light

### Hover State (Closed)
- **Visual change:** Border brightens to mochi-border-hover-dark, background shows subtle 8% white overlay, cursor becomes pointer
- **Trigger:** Mouse enters dropdown field
- **Duration:** Instantaneous (0ms), persists while hovering, 150ms glow transition
- **Tokens:** Border mochi-border-hover-dark, background anmitsu-elevated + rgba(255,255,255,0.08), cursor pointer

### Pressed State (Opening)
- **Visual change:** Border changes to matcha-primary-dark with subtle glow, chevron rotates 180deg, overlay animates open below (or above if insufficient space)
- **Trigger:** Mouse down on dropdown field
- **Duration:** 100ms press feedback, 200ms overlay animation with slide-down
- **Tokens:** Border matcha-primary-dark 1px, glow matcha-glow-dark, chevron rotation 180deg, overlay opacity 0→1

### Focus State (Closed)
- **Visual change:** 3px waffle-focus-dark ring with enhanced glow around dropdown field, 2px offset, field maintains default appearance, ring pulses subtly
- **Trigger:** Tab key navigation to dropdown
- **Duration:** Persistent until blur, Space/Enter opens dropdown, ring pulses every 2s
- **Tokens:** Outline 3px solid waffle-focus-dark, offset 2px, glow waffle-glow-dark

### Open State
- **Visual change:** Border matcha-primary-dark with glow, chevron rotated 180deg, overlay visible below with options list on anmitsu-elevated background, shadow mochi-shadow-dark-lg, 2px border for definition
- **Trigger:** Click on field, Space/Enter when focused, ArrowDown key
- **Duration:** Remains open until option selected, outside click, or Escape key
- **Tokens:** Border matcha-primary-dark, glow matcha-glow-dark, chevron 180deg, overlay background anmitsu-elevated, shadow mochi-shadow-dark-lg, border mochi-border-dark 2px

### Option Hover State
- **Visual change:** Option background changes to mochi-hover-dark with 12% white overlay, full-width highlight
- **Trigger:** Mouse hovers over option in list, or ArrowUp/ArrowDown key navigation
- **Duration:** Instantaneous, persists while hovering or focused, 150ms transition
- **Tokens:** Background mochi-hover-dark + rgba(255,255,255,0.12), text matcha-primary-light

### Option Selected State (in list)
- **Visual change:** Option shows matcha-soft-dark background, checkmark icon with subtle glow appears on right side, text in matcha-primary-light
- **Trigger:** This option is currently selected value
- **Duration:** Persistent until different option selected
- **Tokens:** Background matcha-soft-dark, checkmark matcha-primary-light 20px with glow, text matcha-primary-light

### Disabled State
- **Visual change:** Border mochi-disabled-dark, background mochi-disabled-dark, text matcha-disabled-dark, opacity 0.6 (higher than light mode), cursor not-allowed, chevron disabled, no glow
- **Trigger:** Programmatic disabled attribute, dependent field not met, insufficient permissions
- **Duration:** Persistent until enabled
- **Tokens:** Border mochi-disabled-dark, background mochi-disabled-dark, text matcha-disabled-dark, opacity 0.6, cursor not-allowed

### Loading State
- **Visual change:** Spinner with glow appears on right side replacing chevron, field disabled, overlay may show loading skeleton with shimmer effect if open
- **Trigger:** Async loading of options from server
- **Duration:** Persists until options loaded or error
- **Tokens:** Spinner sakura-primary with glow 20px, field disabled appearance, cursor wait

### Error State
- **Visual change:** Border changes to waffle-error-dark (2px), error message appears below in waffle-error-light text with enhanced contrast, error icon may appear
- **Trigger:** Form validation fails, required field empty, invalid selection
- **Duration:** Persists until valid selection made
- **Tokens:** Border waffle-error-dark 2px, error text waffle-error-light 13px below field, icon waffle-error-light

### Search Active State (in overlay)
- **Visual change:** Search input at top of overlay is focused with matcha-primary-dark border, options filter as user types, "No results" message in matcha-secondary-light if no matches
- **Trigger:** User types in search input within dropdown overlay
- **Duration:** Persists while typing, options dynamically filter
- **Tokens:** Search input border matcha-primary-dark, filtered options visible, no results text matcha-secondary-light

## 📐 Layout & Spacing

### Internal Spacing
- **Horizontal padding:** Small 10px, Medium 12px, Large 16px
- **Vertical padding:** Small 8px, Medium 10px, Large 12px
- **Text-icon gap:** 8px between selected value and chevron
- **Option padding:** 10px vertical, 12px horizontal in overlay (increased from light mode)
- **Option icon gap:** 8px between icon and option text
- **Group header padding:** 8px vertical, 12px horizontal
- **Search input margin:** 8px all sides at top of overlay
- **Divider margin:** 8px vertical between groups, 20% opacity
- **Glow offset:** 2px for subtle glow effect around active field

### External Spacing
- **Bottom margin:** 16px below dropdown before next form element
- **Label spacing:** 8px above dropdown field from label
- **Error message spacing:** 4px above error message from field
- **Overlay offset:** 4px vertical gap from dropdown field to overlay
- **Glow consideration:** Additional 2px clearance for glow effect

### Sizing Constraints
- **Minimum width:** 120px for dropdown field
- **Maximum width:** 400px (adjusts to container or explicit width)
- **Default width:** 100% of parent container or 240px standalone
- **Overlay min-width:** Matches dropdown field width
- **Overlay max-width:** 400px (can be wider than field for long options)
- **Overlay max-height:** 300px with vertical scroll if more options
- **Option min-height:** 40px for adequate touch target (increased from 36px in light mode)
- **Selected value:** Truncates with ellipsis if exceeds width minus chevron space

## ♿ Accessibility Requirements

### Contrast Requirements
- **Desktop minimum:** 7:1 for selected value text against dark background (WCAG AAA)
- **Desktop target:** 10:1 for optimal readability in dark environments
- **Mobile minimum:** 7:1 for selected value text (WCAG AAA enforced)
- **Mobile target:** 12:1 for enhanced visibility
- **Focus indicator:** 4.5:1 minimum contrast against dark background
- **Border:** 3:1 minimum contrast against anmitsu-elevated background
- **Option text:** 7:1 contrast in overlay
- **Error state:** 7:1 contrast for error message
- **Glow enhancement:** Glow effects enhance but do not replace contrast requirements

### Keyboard Navigation
- **Tab:** Focus moves to dropdown field with glowing focus ring
- **Space/Enter:** Opens dropdown overlay with brief visual feedback, focuses first option
- **ArrowDown:** Opens dropdown (if closed) and moves to first/next option with smooth transition
- **ArrowUp:** Opens dropdown (if closed) and moves to last/previous option
- **Escape:** Closes dropdown, returns focus to field with fade transition
- **Home/End:** Jump to first/last option when overlay open
- **Type-ahead:** Typing letters focuses matching option with glow highlight (if no search input)
- **Enter (on option):** Selects option, closes overlay with brief visual feedback

### Screen Reader Support
- **Select ARIA:** `<select>` element (native) or `<div role="combobox" aria-expanded="false" aria-haspopup="listbox">`
- **Overlay ARIA:** `<ul role="listbox">` with `<li role="option">`
- **Selected state:** `aria-selected="true"` on selected option
- **State announcement:** Screen reader announces "[Label], combobox, [Selected Value]" or "[Label], combobox, collapsed"
- **Open announcement:** "[Label], combobox, expanded, [X] options"
- **Option navigation:** "[Option], [X] of [Y]"
- **Required field:** `aria-required="true"` on combobox
- **Error state:** `aria-invalid="true"` and `aria-describedby` linking to error message
- **Disabled state:** `aria-disabled="true"` with announcement "[Label], combobox, disabled"
- **Search input:** `aria-label="Search options"` and `aria-controls` linking to listbox
- **No results:** Live region announces "No results found for [query]"
- **Dark mode:** No special announcements needed; screen readers are theme-agnostic

### Touch Targets
- **Desktop minimum:** 32px height for small, 40px for medium
- **Mobile minimum:** 48px height (large size)
- **Touch area:** Entire dropdown field is tappable
- **Option height:** 40px minimum in overlay on desktop (increased from 36px), 48px on mobile
- **Spacing:** 0px between options (full bleed hover)
- **Glow consideration:** Glow is visual only, does not affect touch target size

## 🎯 Usage Rules

### Mandatory Rules

1. **Single selection only:** Dropdown allows selecting one option at a time (use multi-select for multiple)
2. **Always provide label:** Dropdown must have visible label or aria-label describing what user is selecting
3. **Enhanced contrast in dark mode:** All text must meet WCAG AAA (7:1) minimum contrast in dark mode environments

### Best Practices

#### Do:
- **Do** use enhanced letter-spacing (0.015-0.02em) for better readability in dark mode
- **Do** apply subtle glow effects to active/open state for depth and visibility
- **Do** use brighter hover overlays (12% white) compared to light mode (4% black)
- **Do** test contrast ratios specifically for dark backgrounds
- **Do** provide glow effects on focus rings for enhanced visibility
- **Do** use 60% opacity for disabled states (not 50% like light mode)
- **Do** enhance border opacity for clear definition against dark backgrounds
- **Do** use 20% opacity dividers for softer appearance

#### Don't:
- **Don't** use pure white text (matcha-primary-light maintains balanced brightness)
- **Don't** rely solely on glow effects to indicate state → Maintain contrast requirements
- **Don't** reduce contrast below 7:1 for any text elements
- **Don't** use dark mode dropdown on light backgrounds → Ensure theme consistency
- **Don't** make glow effects too intense → Keep subtle for professionalism
- **Don't** forget to test in actual low-light conditions, not just simulated dark mode
- **Don't** use dropdown for 2-6 options even in dark mode → Use radio buttons
- **Don't** apply same disabled opacity as light mode → Use 0.6 instead of 0.5

### Decision Matrix

| Scenario | Use Dropdown (Dark) | Alternative | Reason |
|----------|---------------------|-------------|--------|
| Night shift customer selection | ✅ Yes (with search) | - | Too many for radio buttons |
| Evening 3-option payment terms | ❌ No | Radio buttons | Few options, space permits |
| 24/7 country selection (200+) | ✅ Yes (with search) | Autocomplete | Standard pattern |
| Bright office environment | ❌ No | Light mode variant | Poor contrast in bright light |
| User prefers light theme | ❌ No | Light mode variant | Respect user preference |
| Dashboard filter at night | ⚠️ Maybe | Segmented control | Depends on visibility needs |
| Required form field | ✅ Yes | - | Standard form pattern |
| OLED display optimization | ✅ Yes | - | Reduces burn-in risk |
| Print or PDF export | ❌ No | Light mode variant | Better print quality |
| Mobile night-time shopping | ✅ Yes | - | Saves space, reduces eye strain |

## 📱 Platform-Specific Adaptations

### Mobile Adaptations (≤768px)
- **Size:** Default to Large (48px) for adequate touch target in dark mode
- **Width:** Full width minus 32px margin typically
- **Overlay:** May use native picker (iOS/Android) or full-screen modal with anmitsu-backdrop
- **Options:** 48px minimum height for touch comfort
- **Search:** Always include search for 10+ options on mobile with glow effects
- **Scrolling:** Smooth scroll with momentum in overlay
- **Close button:** Include "Done" or "Cancel" button in mobile overlay
- **Backdrop:** Semi-transparent dark backdrop (60% opacity) when overlay open
- **Night mode optimization:** Reduce overall brightness by 10% for OLED displays

### Desktop Adaptations (>768px)
- **Size:** Default to Medium (40px) for optimal density
- **Width:** Flexible based on content and layout (200-400px typical)
- **Overlay:** Dropdown below field with enhanced shadow, or above if near bottom of viewport
- **Options:** 40px height with compact padding (increased from 36px in light mode)
- **Hover states:** Show hover background with glow enhancement on options
- **Scroll:** Scrollbar visible with dark styling if options exceed max-height
- **Smart positioning:** Overlay repositions if at screen edge
- **Border definition:** 2px border on overlay for clear separation from dark background

### Dark Mode Specific Considerations
- **OLED optimization:** Use true black (anmitsu-base) backgrounds where appropriate
- **Brightness adaptation:** Reduce luminosity by 15% if system brightness below 30%
- **Blue light reduction:** Warm color temperature applied to all bright elements after 10 PM
- **Glow intensity:** Auto-adjust glow based on ambient light sensor (if available)
- **Text rendering:** Increase font weight by one step (regular→medium) for better anti-aliasing
- **Border visibility:** Always use enhanced opacity borders for definition
- **Focus persistence:** Maintain focus indicators longer (3s vs 2s) for better tracking in dark
- **Animation smoothness:** Use longer transitions (200ms vs 150ms) for perceived smoothness
- **Contrast presets:** Provide "High Contrast Dark" mode that increases all contrasts to 10:1+
- **Overlay depth:** Enhanced shadow by 50% for better elevation perception

## 🏭 ERP-Specific Guidelines

### Night Shift Warehouse Location Selection
- **Variant:** Grouped dropdown by facility with enhanced visibility
- **Size:** Large (48px) for warehouse tablets
- **Placement:** Location field in inventory and transfer forms
- **Options:** Grouped by warehouse facility, then by aisle/shelf locations with capacity indicators
- **Quantity:** Source and destination dropdowns
- **Notes:** Enhanced contrast (10:1) for warehouse lighting; groups show facility name with icons; locations show capacity with color-coded dots (green=space, red=full) and glow; search filters by location code; selection shows current stock; large touch targets for gloved hands

### 24/7 Alert Severity Filter
- **Variant:** Standard dropdown with color-coded icons
- **Size:** Medium (40px) in control dashboard toolbar
- **Placement:** Filter panel in monitoring dashboard
- **Options:** "All Severities", "Critical" (red icon with glow), "High" (orange icon), "Medium" (yellow icon), "Low" (blue icon)
- **Quantity:** Single dropdown affecting alert display
- **Notes:** Icons with matching glow effects for each severity; selection filters alerts in real-time; count badges show alerts per severity; works across all shifts; "Critical" has pulsing indicator

### After-Hours Fiscal Period Selection
- **Variant:** Grouped dropdown with date ranges
- **Size:** Medium (40px) in financial reports
- **Placement:** Report filters panel during month-end close
- **Options:** Grouped by "Quick Ranges" (Current Month, Last Month, Quarter, Year) and "Historical" (by month, 24 months back)
- **Quantity:** Single dropdown affecting report data
- **Notes:** Quick ranges calculate dates automatically; historical sorted newest first; selection triggers report reload with loading spinner and glow; "Custom Range" opens date picker; enhanced contrast for financial data review

### Evening Customer Selection (Order Form)
- **Variant:** Dropdown with search and customer avatars with glow
- **Size:** Medium (40px) in order forms
- **Placement:** Customer field at top of order entry
- **Options:** 100+ customers with search, sorted by recent then alphabetical
- **Quantity:** Single dropdown, required field
- **Notes:** Search with fuzzy matching; avatars show customer logo/initials with subtle glow; credit status icons with color-coded glow (green=good, yellow=warning, red=overdue); selection auto-fills billing address; recently used at top; enhanced visibility for evening data entry

### Production Dashboard Filter (All Shifts)
- **Variant:** Dropdown with status icons and counts
- **Size:** Medium (40px) in production interface
- **Placement:** Filter toolbar in 24/7 production monitoring
- **Options:** "All Orders", "In Progress" (with count), "Queued" (with count), "Completed" (with count), "Delayed" (with count and warning glow)
- **Quantity:** Single dropdown for status filter
- **Notes:** Icons show status with color-coded glow; count badges update in real-time; selection filters production cards; "Delayed" has red glow and pulse; works across all shifts with consistent visibility

### Currency Selection (Multi-Currency)
- **Variant:** Dropdown with flag icons and exchange rates
- **Size:** Medium (40px) in order header
- **Placement:** Next to total amount in international orders
- **Options:** 20-50 currencies with country flag icons and exchange rates
- **Quantity:** Single dropdown affecting all amounts
- **Notes:** Flag icons with subtle glow on selection; sorted by frequency then alphabetically; shows current exchange rate in option; selection triggers amount recalculation with animation; default to customer's currency; "Update Rate" button appears; enhanced visibility for financial transactions at night

### Mobile Product Selection (Dark App)
- **Variant:** Dropdown with search, product images, and stock indicators
- **Size:** Large (48px) for mobile order app
- **Placement:** Product line in mobile order entry
- **Options:** 500+ products with search by SKU, name, barcode
- **Quantity:** One per line item
- **Notes:** Search with fuzzy matching and glow on results; product thumbnails with glow border; stock quantity with color indicators (green=in stock, yellow=low, red=out); out-of-stock disabled with tooltip; selection auto-fills price; recently ordered prioritized; full-screen overlay on mobile with anmitsu-backdrop

## 🔗 Related Components

### Often Used Together
- **Label (Dark):** Field label above or beside dropdown in dark forms
- **Field (Dark):** Wrapper component with label, dropdown, and error message
- **Form (Dark):** Dropdown within dark-themed form submission flows
- **Button (Dark):** Submit button to confirm form with dropdown selections
- **Search Input (Dark):** Search field within dropdown overlay for filtering
- **Icon (Dark):** Chevron-down indicator with glow, option icons, error icons
- **Tooltip (Dark):** Additional context with anmitsu-elevated background for complex options
- **Badge (Dark):** Shows count or status indicators with glow in options

### Component Alternatives

**Use Dropdown (Dark) when:**
- Operating in low-light environment (evening/night)
- User has enabled dark mode preference
- Selecting 1 from 7+ options
- Space is limited and options should be hidden
- 24/7 operations spanning day/night shifts
- Form input with predefined choices
- Working on OLED displays (reduces burn-in)

**Use Dropdown (Light) instead when:**
- Operating in bright office environment
- User prefers light theme
- Printing or exporting to PDF
- Presenting on projector

**Use Radio Buttons (Dark) instead when:**
- 2-6 options where space permits
- All options should be visible simultaneously
- Options have descriptions that aid decision

**Use Autocomplete (Dark) instead when:**
- Users know what they're looking for and prefer typing
- Free-text input with suggestions
- Very large option sets (1000+)

**Use Segmented Control (Dark) instead when:**
- 2-5 options with equal importance
- Switching between views or filters
- Immediate visual feedback needed

**Use Multi-Select (Dark) instead when:**
- Users can select multiple options
- Checkbox group would be too long
- Selected items shown as chips/tags

## 📊 Implementation Checklist

### Component-Specific Checks
- [ ] Only one option selectable at a time
- [ ] Selected value displayed in closed dropdown field with enhanced letter-spacing
- [ ] Chevron-down icon rotates 180deg when overlay opens
- [ ] Overlay opens below field with enhanced shadow (or above if insufficient space)
- [ ] Overlay has 2px border for definition in dark mode
- [ ] Options have adequate padding (10px vertical minimum, 40px height)
- [ ] Currently selected option shows checkmark with glow in overlay
- [ ] Clicking outside overlay closes dropdown
- [ ] Escape key closes overlay with fade transition
- [ ] Options sorted logically
- [ ] Search included for 15+ options with glow effects
- [ ] Placeholder text clear and specific
- [ ] Required indicator shown if field is mandatory
- [ ] Error message appears below field if validation fails

### Dark Mode Specific Checks
- [ ] Selected value text meets 7:1 minimum contrast (WCAG AAA)
- [ ] Critical dropdowns meet 10:1 contrast for maximum visibility
- [ ] Glow effects applied to active/open state for depth
- [ ] Enhanced letter-spacing (0.015-0.02em) for all text
- [ ] Hover overlays use 12% white (not 4% black)
- [ ] Disabled state uses 0.6 opacity (not 0.5)
- [ ] Border opacity enhanced for clear definition
- [ ] Dividers use 20% opacity for softer appearance
- [ ] Focus ring includes enhanced glow for visibility
- [ ] Component tested in actual dark environment
- [ ] Overlay shadow enhanced by 50% for depth perception

### Accessibility Checks
- [ ] Dropdown has visible label or aria-label
- [ ] Tab moves focus to dropdown field with glowing focus ring
- [ ] Space/Enter opens overlay from closed state with visual feedback
- [ ] ArrowDown/ArrowUp navigate options smoothly
- [ ] Enter selects focused option and closes overlay
- [ ] Escape closes overlay with fade transition
- [ ] Focus ring contrast meets 4.5:1 against dark background
- [ ] Screen reader announces combobox role and state
- [ ] Options have role="option" and aria-selected state
- [ ] Required field has aria-required="true"
- [ ] Error state uses aria-invalid and aria-describedby
- [ ] Touch targets meet 48px on mobile, 40px on desktop
- [ ] Selected value meets 7:1 contrast
- [ ] Option text meets 7:1 contrast in overlay

### Cross-Platform Checks
- [ ] Mobile defaults to Large size (48px)
- [ ] Desktop uses Medium size (40px) with appropriate contrast
- [ ] Mobile may use native picker or full-screen overlay with backdrop
- [ ] Desktop uses dropdown overlay with enhanced shadows
- [ ] Overlay scrolls smoothly on mobile with dark scrollbar
- [ ] Hover states function without sticky hover on mobile
- [ ] Search included for 10+ options on mobile
- [ ] Dark theme tokens applied consistently
- [ ] Component tested in Safari (iOS night mode), Chrome, Firefox, Edge
- [ ] Options truncate or wrap correctly
- [ ] OLED displays tested for burn-in prevention
- [ ] Night shift/blue light reduction compatible

### ERP Integration Checks
- [ ] Default option pre-selected when appropriate
- [ ] Required dropdowns show validation error if empty
- [ ] Search filters options dynamically with glow on results
- [ ] Recently used or frequently selected items prioritized
- [ ] Selection triggers dependent field updates
- [ ] Loading state shown when fetching options with glow spinner
- [ ] Icons or avatars with glow enhance option recognition
- [ ] Grouped options have clear section headers
- [ ] Disabled options show why unavailable (tooltip)
- [ ] Enhanced contrast applied for night shift operations (10:1)
- [ ] Color-coded indicators have matching glow effects
