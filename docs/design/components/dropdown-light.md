# Dropdown (Light Mode)
> Selection control that reveals a list of options in an overlay when activated

## 🎯 Purpose & Usage

**What it is:** A Dropdown (also called Select) is a form control that allows users to choose one option from a collapsible list. It displays the currently selected value and reveals all available options in an overlay when clicked.

**When to use:**
- When users need to select one option from 7+ choices (too many for radio buttons)
- When space is limited and options should be hidden until needed
- For familiar lists where users know what to expect (countries, states, months)
- When the current selection needs to be always visible
- For form inputs where the selected value is part of submitted data
- When options are dynamic or loaded from a data source
- For filtering or sorting controls where the current filter/sort is displayed

**When NOT to use:**
- For 2-6 options where space permits → Use radio buttons or segmented control
- For multiple selections → Use multi-select dropdown or checkbox group
- For actions or commands → Use menu button or button
- When all options should be visible simultaneously → Use radio group
- For navigation between pages → Use navigation menu or tabs
- For type-ahead search → Use autocomplete or combobox
- When users need to see option descriptions → Consider radio cards or list

**ERP Context:**
- **Invoice Form:** Select customer from dropdown of 100+ customer names
- **Report Filters:** Choose fiscal period from "January 2024", "February 2024", etc.
- **Product Selection:** Select product from dropdown of 500+ SKUs with search

## 🎨 Visual Properties

### Appearance Variants

#### Standard Dropdown
- **Visual:** Rectangular field with mochi-border outline, selected value text on left, chevron-down icon on right, opens overlay with options below
- **Purpose:** Default for all form dropdowns
- **Tokens:** Border mochi-border 1px, background sakura-primary, text matcha-primary 14px, icon matcha-secondary, padding 12px horizontal
- **Priority:** Standard - use for all dropdown implementations

#### Dropdown with Search
- **Visual:** Standard dropdown that reveals search input at top of options overlay, allows type-ahead filtering
- **Purpose:** When dropdown has 15+ options or when users know what they're looking for
- **Tokens:** Search input with mochi-soft background, magnifying glass icon, filtered options below
- **Priority:** Use for dropdowns with many options (countries, customers, products)

#### Grouped Dropdown
- **Visual:** Options organized into labeled sections with dividers in overlay
- **Purpose:** When options have natural categories (US states by region, products by category)
- **Tokens:** Group headers in matcha-secondary 12px semibold, dividers mochi-border, indented options
- **Priority:** Use when categorization aids selection

#### Dropdown with Icons
- **Visual:** Each option has a leading icon or avatar in the options list
- **Purpose:** When visual indicators enhance recognition (users with avatars, file types with icons)
- **Tokens:** Icons 20px with 8px right margin, aligned with option text
- **Priority:** Use when icons aid quick scanning and selection

### Size Options

#### Small (Compact)
- **Height:** 32px
- **Padding:** 10px horizontal, 8px vertical
- **Font:** 13px regular
- **Icon:** 16px chevron-down
- **Use case:** Dense forms, inline filters, compact layouts

#### Medium (Default)
- **Height:** 40px
- **Padding:** 12px horizontal, 10px vertical
- **Font:** 14px regular
- **Icon:** 20px chevron-down
- **Use case:** Standard forms, most dropdown use cases

#### Large (Prominent)
- **Height:** 48px
- **Padding:** 16px horizontal, 12px vertical
- **Font:** 15px medium
- **Icon:** 24px chevron-down
- **Use case:** Touch interfaces, mobile forms, primary selections

### Color Tokens

| Element | Light Token | Dark Token | Description |
|---------|-------------|------------|-------------|
| Field border (closed) | mochi-border | mochi-border-dark | Dropdown outline |
| Field background | sakura-primary | anmitsu-elevated | Dropdown interior |
| Selected value text | matcha-primary | matcha-primary-light | Current selection |
| Placeholder text | matcha-secondary | matcha-secondary-light | "Select..." prompt |
| Chevron icon | matcha-secondary | matcha-secondary-light | Dropdown indicator |
| Field border (open) | matcha-primary | matcha-primary-dark | Active state outline |
| Field border (hover) | mochi-border-hover | mochi-border-hover-dark | Hover state |
| Focus ring | waffle-focus | waffle-focus-dark | Keyboard focus |
| Options overlay background | sakura-primary | anmitsu-elevated | Dropdown menu |
| Options overlay border | mochi-border | mochi-border-dark | Menu outline |
| Options overlay shadow | mochi-shadow-lg | mochi-shadow-dark-lg | Elevation depth |
| Option text | matcha-primary | matcha-primary-light | Option labels |
| Option hover background | mochi-hover | mochi-hover-dark | Option hover state |
| Option selected background | matcha-soft | matcha-soft-dark | Current selection in list |
| Option selected checkmark | matcha-primary | matcha-primary-light | Selection indicator |
| Group header text | matcha-secondary | matcha-secondary-light | Category labels |
| Divider | mochi-border | mochi-border-dark | Section separators |
| Disabled field background | mochi-disabled | mochi-disabled-dark | Inactive state |
| Disabled text | matcha-disabled | matcha-disabled-dark | Inactive label |
| Error border | waffle-error | waffle-error-dark | Validation error |
| Error text | waffle-error | waffle-error-light | Error message |
| Search input background | mochi-soft | mochi-soft-dark | Search field in overlay |
| No results text | matcha-secondary | matcha-secondary-light | Empty state message |

## 🔄 States & Behaviors

### Default State (Closed, No Selection)
- **Visual change:** Rectangular field with mochi-border, placeholder text "Select..." in matcha-secondary, chevron-down icon on right
- **Trigger:** Component initialization without pre-selected value
- **Duration:** Persistent until user clicks to open or selects value
- **Tokens:** Border mochi-border 1px, background sakura-primary, placeholder matcha-secondary, chevron matcha-secondary

### Default State (Closed, With Selection)
- **Visual change:** Rectangular field with mochi-border, selected value text in matcha-primary, chevron-down icon on right
- **Trigger:** User has selected a value, dropdown is closed
- **Duration:** Persistent until user clicks to change selection
- **Tokens:** Border mochi-border 1px, background sakura-primary, selected text matcha-primary, chevron matcha-secondary

### Hover State (Closed)
- **Visual change:** Border darkens to mochi-border-hover, background may show subtle overlay, cursor becomes pointer
- **Trigger:** Mouse enters dropdown field
- **Duration:** Instantaneous (0ms), persists while hovering
- **Tokens:** Border mochi-border-hover, background sakura-primary + rgba(0,0,0,0.02), cursor pointer

### Pressed State (Opening)
- **Visual change:** Border changes to matcha-primary, chevron rotates 180deg, overlay animates open below (or above if insufficient space)
- **Trigger:** Mouse down on dropdown field
- **Duration:** 100ms press feedback, 200ms overlay animation
- **Tokens:** Border matcha-primary 1px, chevron rotation 180deg, overlay opacity 0→1 with slide-down

### Focus State (Closed)
- **Visual change:** 3px waffle-focus ring around dropdown field, 2px offset, field maintains default appearance
- **Trigger:** Tab key navigation to dropdown
- **Duration:** Persistent until blur, Space/Enter opens dropdown
- **Tokens:** Outline 3px solid waffle-focus, offset 2px

### Open State
- **Visual change:** Border matcha-primary, chevron rotated 180deg, overlay visible below with options list, shadow mochi-shadow-lg
- **Trigger:** Click on field, Space/Enter when focused, ArrowDown key
- **Duration:** Remains open until option selected, outside click, or Escape key
- **Tokens:** Border matcha-primary, chevron 180deg, overlay background sakura-primary, shadow mochi-shadow-lg, border mochi-border

### Option Hover State
- **Visual change:** Option background changes to mochi-hover, full-width highlight
- **Trigger:** Mouse hovers over option in list, or ArrowUp/ArrowDown key navigation
- **Duration:** Instantaneous, persists while hovering or focused
- **Tokens:** Background mochi-hover, text matcha-primary

### Option Selected State (in list)
- **Visual change:** Option shows matcha-soft background, checkmark icon appears on right side, text in matcha-primary
- **Trigger:** This option is currently selected value
- **Duration:** Persistent until different option selected
- **Tokens:** Background matcha-soft, checkmark matcha-primary 20px, text matcha-primary

### Disabled State
- **Visual change:** Border mochi-disabled, background mochi-disabled, text matcha-disabled, opacity 0.5, cursor not-allowed, chevron disabled
- **Trigger:** Programmatic disabled attribute, dependent field not met, insufficient permissions
- **Duration:** Persistent until enabled
- **Tokens:** Border mochi-disabled, background mochi-disabled, text matcha-disabled, opacity 0.5, cursor not-allowed

### Loading State
- **Visual change:** Spinner appears on right side replacing chevron, field disabled, overlay may show loading skeleton if open
- **Trigger:** Async loading of options from server
- **Duration:** Persists until options loaded or error
- **Tokens:** Spinner matcha-primary 20px, field disabled appearance, cursor wait

### Error State
- **Visual change:** Border changes to waffle-error (2px), error message appears below in waffle-error text, error icon may appear
- **Trigger:** Form validation fails, required field empty, invalid selection
- **Duration:** Persists until valid selection made
- **Tokens:** Border waffle-error 2px, error text waffle-error 13px below field, icon waffle-error

### Search Active State (in overlay)
- **Visual change:** Search input at top of overlay is focused, options filter as user types, "No results" message if no matches
- **Trigger:** User types in search input within dropdown overlay
- **Duration:** Persists while typing, options dynamically filter
- **Tokens:** Search input border matcha-primary, filtered options visible, no results text matcha-secondary

## 📐 Layout & Spacing

### Internal Spacing
- **Horizontal padding:** Small 10px, Medium 12px, Large 16px
- **Vertical padding:** Small 8px, Medium 10px, Large 12px
- **Text-icon gap:** 8px between selected value and chevron
- **Option padding:** 10px vertical, 12px horizontal in overlay
- **Option icon gap:** 8px between icon and option text
- **Group header padding:** 8px vertical, 12px horizontal
- **Search input margin:** 8px all sides at top of overlay
- **Divider margin:** 8px vertical between groups

### External Spacing
- **Bottom margin:** 16px below dropdown before next form element
- **Label spacing:** 8px above dropdown field from label
- **Error message spacing:** 4px above error message from field
- **Overlay offset:** 4px vertical gap from dropdown field to overlay

### Sizing Constraints
- **Minimum width:** 120px for dropdown field
- **Maximum width:** 400px (adjusts to container or explicit width)
- **Default width:** 100% of parent container or 240px standalone
- **Overlay min-width:** Matches dropdown field width
- **Overlay max-width:** 400px (can be wider than field for long options)
- **Overlay max-height:** 300px with vertical scroll if more options
- **Option min-height:** 36px for adequate touch target
- **Selected value:** Truncates with ellipsis if exceeds width minus chevron space

## ♿ Accessibility Requirements

### Contrast Requirements
- **Desktop minimum:** 4.5:1 for selected value text (WCAG AA)
- **Desktop target:** 7:1 for optimal readability (WCAG AAA)
- **Mobile minimum:** 4.5:1 for selected value text (WCAG AA)
- **Mobile target:** 7:1 for enhanced visibility
- **Focus indicator:** 3:1 minimum contrast against background
- **Border:** 3:1 minimum contrast against page background
- **Option text:** 4.5:1 contrast in overlay
- **Error state:** 4.5:1 contrast for error message

### Keyboard Navigation
- **Tab:** Focus moves to dropdown field
- **Space/Enter:** Opens dropdown overlay, focuses first option
- **ArrowDown:** Opens dropdown (if closed) and moves to first/next option
- **ArrowUp:** Opens dropdown (if closed) and moves to last/previous option
- **Escape:** Closes dropdown, returns focus to field
- **Home/End:** Jump to first/last option when overlay open
- **Type-ahead:** Typing letters focuses matching option (if no search input)
- **Enter (on option):** Selects option, closes overlay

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

### Touch Targets
- **Desktop minimum:** 32px height for small, 40px for medium
- **Mobile minimum:** 48px height (large size)
- **Touch area:** Entire dropdown field is tappable
- **Option height:** 40px minimum in overlay on desktop, 48px on mobile
- **Spacing:** 0px between options (full bleed hover)

## 🎯 Usage Rules

### Mandatory Rules

1. **Single selection only:** Dropdown allows selecting one option at a time (use multi-select for multiple)
2. **Always provide label:** Dropdown must have visible label or aria-label describing what user is selecting
3. **Sort logically:** Options should be sorted alphabetically, by frequency, or by logical grouping (never random)

### Best Practices

#### Do:
- **Do** use dropdown for 7+ options where space is limited
- **Do** pre-select the most common or recommended option when appropriate
- **Do** sort options logically (alphabetical for names, chronological for dates)
- **Do** provide search/filter for 15+ options
- **Do** use clear, concise option labels
- **Do** show currently selected value in closed state
- **Do** use placeholder text like "Select..." or "Choose [category]" when no selection
- **Do** group related options with headers and dividers
- **Do** indicate required fields with asterisk (*) or "Required" label

#### Don't:
- **Don't** use dropdown for 2-6 options when space permits → Use radio buttons
- **Don't** use dropdown for actions or commands → Use menu button
- **Don't** make dropdown too narrow (minimum 120px)
- **Don't** exceed 300px height for overlay → Provide scroll
- **Don't** change page or trigger actions on selection without confirmation
- **Don't** use dropdown for navigation → Use navigation menu or tabs
- **Don't** hide critical information in dropdown → Make it visible
- **Don't** use vague placeholder text like "Select" → Be specific: "Select customer"

### Decision Matrix

| Scenario | Use Dropdown | Alternative | Reason |
|----------|-------------|-------------|--------|
| Select 1 from 100+ customers | ✅ Yes (with search) | - | Too many for radio buttons |
| Select 1 from 3 payment terms | ❌ No | Radio buttons | Few options, space permits |
| Select country from 200+ | ✅ Yes (with search) | Autocomplete | Standard dropdown pattern |
| Filter data table by status | ⚠️ Maybe | Radio buttons or segmented control | Depends on space and frequency |
| Select date from calendar | ❌ No | Date picker | Specialized date UI |
| Navigate between report types | ❌ No | Tabs or segmented control | Navigation pattern |
| Multi-select product categories | ❌ No | Multi-select dropdown or checkboxes | Multiple selections needed |
| Required form field selection | ✅ Yes | - | Standard form pattern |
| Toolbar quick filter | ⚠️ Maybe | Toggle buttons or segmented control | Depends on visibility needs |
| Mobile space-constrained form | ✅ Yes | - | Saves vertical space |

## 📱 Platform-Specific Adaptations

### Mobile Adaptations (≤768px)
- **Size:** Default to Large (48px) for adequate touch target
- **Width:** Full width minus 32px margin typically
- **Overlay:** May use native picker (iOS/Android) or full-screen modal overlay
- **Options:** 48px minimum height for touch comfort
- **Search:** Always include search for 10+ options on mobile
- **Scrolling:** Smooth scroll with momentum in overlay
- **Close button:** Include "Done" or "Cancel" button in mobile overlay
- **Backdrop:** Semi-transparent backdrop when overlay open

### Desktop Adaptations (>768px)
- **Size:** Default to Medium (40px) for optimal density
- **Width:** Flexible based on content and layout (200-400px typical)
- **Overlay:** Dropdown below field, or above if near bottom of viewport
- **Options:** 36px height with compact padding
- **Hover states:** Show hover background on options
- **Scroll:** Scrollbar visible if options exceed max-height
- **Smart positioning:** Overlay repositions if at screen edge

### Dark Mode Adaptations
- **Field background:** anmitsu-elevated for elevated appearance
- **Field border:** mochi-border-dark with enhanced opacity
- **Selected value:** matcha-primary-light for high contrast
- **Overlay background:** anmitsu-elevated with 2px border for definition
- **Overlay shadow:** mochi-shadow-dark-lg enhanced for depth
- **Option hover:** mochi-hover-dark with 12% white overlay
- **Option selected:** matcha-soft-dark background
- **Focus ring:** waffle-focus-dark with higher contrast
- **Disabled state:** 0.6 opacity instead of 0.5

## 🏭 ERP-Specific Guidelines

### Customer Selection (Invoice Form)
- **Variant:** Dropdown with search and icons (customer avatars)
- **Size:** Medium (40px) in invoice creation form
- **Placement:** Customer field at top of invoice form
- **Options:** 100+ customer names with search, sorted alphabetically
- **Quantity:** Single dropdown, required field
- **Notes:** Search filters by customer name or ID; avatars show customer logo/initials; recently used customers at top; selection auto-fills billing address; shows customer credit status icon (green=good, yellow=warning, red=overdue)

### Fiscal Period Filter (Reports)
- **Variant:** Grouped dropdown
- **Size:** Medium (40px) in report toolbar
- **Placement:** Report filters panel, date range selector
- **Options:** Grouped by "Quick Ranges" (Current Month, Last Month, Quarter, Year) and "Historical" (by month going back 24 months)
- **Quantity:** Single dropdown affecting report data
- **Notes:** Quick ranges at top pre-calculate date ranges; historical months sorted newest first; selection triggers report reload with loading state; "Custom Range" option opens date picker dialog

### Product/SKU Selection (Order Form)
- **Variant:** Dropdown with search and product details
- **Size:** Medium (40px) in order line item rows
- **Placement:** Product column in order entry table
- **Options:** 500+ products with search by SKU, name, or barcode
- **Quantity:** One dropdown per line item
- **Notes:** Search includes fuzzy matching; each option shows SKU, product name, and stock quantity; out-of-stock items shown but disabled with warning; selection auto-fills price and unit; recently ordered products prioritized in search

### Tax Rate Selection (Company Settings)
- **Variant:** Standard dropdown with descriptions
- **Size:** Medium (40px) in settings form
- **Placement:** Tax configuration section
- **Options:** 10-20 predefined tax rates ("Standard Rate 20%", "Reduced Rate 10%", "Zero Rate 0%", "Exempt")
- **Quantity:** Multiple dropdowns for different tax scenarios
- **Notes:** Each option shows rate percentage; "Exempt" shows tooltip explaining implication; changing triggers warning about affected products; "Add Custom Rate" option opens dialog

### Warehouse Location Selection (Inventory)
- **Variant:** Grouped dropdown by facility
- **Size:** Medium (40px) in inventory adjustment form
- **Placement:** Location field in stock transfer and adjustment forms
- **Options:** Grouped by warehouse facility, then by aisle/shelf locations
- **Quantity:** Source and destination dropdowns
- **Notes:** Groups show facility name ("Main Warehouse", "Satellite Location A"); locations show capacity indicators (green=available space, red=full); search filters by location code; selection shows current stock at that location

### Currency Selection (Multi-Currency Orders)
- **Variant:** Dropdown with flag icons
- **Size:** Medium (40px) in order header
- **Placement:** Next to total amount in order form
- **Options:** 20-50 currencies with country flag icons
- **Quantity:** Single dropdown affecting all amounts
- **Notes:** Icons show country flags; sorted by frequency of use, then alphabetically; selection triggers exchange rate display and amount recalculation; default to customer's currency; "Update Exchange Rate" button appears when changed

## 🔗 Related Components

### Often Used Together
- **Label:** Field label above or beside dropdown
- **Field:** Wrapper component with label, dropdown, and error message
- **Form:** Dropdown within form submission flows
- **Button:** Submit button to confirm form with dropdown selections
- **Search Input:** Search field within dropdown overlay for filtering
- **Icon:** Chevron-down indicator, option icons, error icons
- **Tooltip:** Additional context on hover for complex options
- **Badge:** Shows count or status indicators in options

### Component Alternatives

**Use Dropdown when:**
- Selecting 1 from 7+ options
- Space is limited and options should be hidden
- Current selection needs to be always visible
- Options are familiar or searchable
- Form input with predefined choices

**Use Radio Buttons instead when:**
- 2-6 options where space permits
- All options should be visible simultaneously
- Options have descriptions that aid decision
- Form flow benefits from seeing all choices

**Use Autocomplete instead when:**
- Users know what they're looking for and prefer typing
- Free-text input with suggestions
- Very large option sets (1000+)
- Options come from external API

**Use Segmented Control instead when:**
- 2-5 options with equal importance
- Switching between views or filters
- Immediate visual feedback needed
- Options form a connected group

**Use Multi-Select instead when:**
- Users can select multiple options
- Checkbox group would be too long
- Selected items shown as chips/tags

**Use Combobox instead when:**
- Users can type custom values
- Combination of dropdown and text input
- Flexible input with suggestions

## 📊 Implementation Checklist

### Component-Specific Checks
- [ ] Only one option selectable at a time
- [ ] Selected value displayed in closed dropdown field
- [ ] Chevron-down icon rotates 180deg when overlay opens
- [ ] Overlay opens below field (or above if insufficient space)
- [ ] Overlay width at least matches dropdown field width
- [ ] Options have adequate padding (10px vertical minimum)
- [ ] Currently selected option shows checkmark in overlay
- [ ] Clicking outside overlay closes dropdown
- [ ] Escape key closes overlay
- [ ] Options sorted logically (alphabetically, by frequency, or grouped)
- [ ] Search included for 15+ options
- [ ] Placeholder text clear and specific ("Select customer" not just "Select")
- [ ] Required indicator shown if field is mandatory
- [ ] Error message appears below field if validation fails

### Accessibility Checks
- [ ] Dropdown has visible label or aria-label
- [ ] Tab moves focus to dropdown field
- [ ] Space/Enter opens overlay from closed state
- [ ] ArrowDown/ArrowUp navigate options in overlay
- [ ] Enter selects focused option and closes overlay
- [ ] Escape closes overlay and returns focus to field
- [ ] Focus ring visible and meets 3:1 contrast minimum
- [ ] Screen reader announces combobox role and state (expanded/collapsed)
- [ ] Options have role="option" and aria-selected state
- [ ] Required field has aria-required="true"
- [ ] Error state uses aria-invalid and aria-describedby
- [ ] Touch targets meet 48px on mobile, 32px minimum on desktop
- [ ] Selected value text meets 4.5:1 contrast (target 7:1)
- [ ] Option text meets 4.5:1 contrast in overlay

### Cross-Platform Checks
- [ ] Mobile uses Large size (48px) by default
- [ ] Desktop uses Medium size (40px) by default
- [ ] Mobile may use native picker or full-screen overlay
- [ ] Desktop uses dropdown overlay with smart positioning
- [ ] Overlay scrolls smoothly on mobile with momentum
- [ ] Hover states function on desktop (no sticky hover on mobile)
- [ ] Search included for 10+ options on mobile
- [ ] Dark mode uses appropriate token variants
- [ ] Component tested in Safari, Chrome, Firefox, Edge
- [ ] Options truncate or wrap correctly on narrow screens

### ERP Integration Checks
- [ ] Default option pre-selected when appropriate
- [ ] Required dropdowns show validation error if empty on submit
- [ ] Search filters options dynamically as user types
- [ ] Recently used or frequently selected items prioritized
- [ ] Selection triggers dependent field updates (e.g., auto-fill address)
- [ ] Loading state shown when fetching options from server
- [ ] Icons or avatars enhance option recognition
- [ ] Grouped options have clear section headers
- [ ] Disabled options show why they're unavailable (tooltip)
- [ ] "Add New" option opens creation dialog when needed
