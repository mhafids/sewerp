# Toggle Button (Light Mode)
> On/off state button that visually indicates and toggles between two binary states

## 🎯 Purpose & Usage

**What it is:** A Toggle Button is a button component that maintains an on/off state, visually changing appearance to indicate whether it's active or inactive. Unlike a switch component, it appears as a button and can include text labels or icons.

**When to use:**
- When an action or setting has two distinct states that need immediate visual feedback
- For toolbar actions that can be toggled on/off (bold, italic, filters, view modes)
- When button-like appearance is preferred over switch-like appearance for the design context
- In segmented controls where each option is a toggle button
- For filter chips that can be selected/deselected
- When the toggle represents a mode or state rather than a form input
- In compact interfaces where switches would be too large

**When NOT to use:**
- For form settings that need explicit on/off labeling → Use switch component with label
- For single-action buttons that don't have state → Use standard button
- For radio button behavior (only one selected) → Use radio group or segmented control
- When state change requires confirmation → Use checkbox or button with confirmation dialog
- For navigation between views → Use tabs or segmented control
- When toggle state is not immediately visible → Provide additional visual feedback

**ERP Context:**
- **Report Filters:** Toggle buttons for "Include Inactive", "Show Totals", "Group by Category" options
- **Data Table Views:** Toggle between "Table View" and "Card View" or "Compact" and "Comfortable" density
- **Invoice Editor:** Toggle buttons for "Tax Included", "Auto-calculate", "Apply Discount" features

## 🎨 Visual Properties

### Appearance Variants

#### Icon Toggle Button
- **Visual:** Icon-only button, transparent background when off, matcha-soft background when on, border in both states
- **Purpose:** Toolbar actions like bold, italic, alignment, or view mode toggles
- **Tokens:** Off: background transparent, border mochi-border, icon matcha-secondary; On: background matcha-soft, border matcha-border, icon matcha-primary
- **Priority:** High frequency - toolbars, table controls, editor interfaces

#### Text Toggle Button
- **Visual:** Text label, transparent background when off, matcha-soft background when on, border in both states
- **Purpose:** Filter options, settings toggles, mode selectors with text clarity
- **Tokens:** Off: background transparent, border mochi-border, text matcha-secondary; On: background matcha-soft, border matcha-primary, text matcha-primary
- **Priority:** Medium frequency - filter bars, settings panels

#### Icon + Text Toggle Button
- **Visual:** Icon and text label together, transparent when off, matcha-soft when on
- **Purpose:** When both icon and text enhance understanding (view modes, complex filters)
- **Tokens:** Off: background transparent, border mochi-border, icon/text matcha-secondary; On: background matcha-soft, border matcha-primary, icon/text matcha-primary
- **Priority:** Medium frequency - feature-rich toolbars

#### Chip Toggle Button
- **Visual:** Rounded pill shape, minimal border, more compact than standard buttons
- **Purpose:** Filter chips, tags, category selectors in search/filter interfaces
- **Tokens:** Off: background mochi-soft, border mochi-border, text matcha-secondary; On: background matcha-soft, border matcha-primary, text matcha-primary
- **Priority:** High frequency - filter bars, tag selectors

### Size Options

#### Small (Compact)
- **Height:** 32px
- **Padding:** Icon-only 8px, Text 12px horizontal, Icon+Text 10px horizontal with 6px gap
- **Font:** 13px regular
- **Icon:** 16px
- **Use case:** Dense toolbars, inline controls, mobile interfaces

#### Medium (Default)
- **Height:** 40px
- **Padding:** Icon-only 10px, Text 16px horizontal, Icon+Text 12px horizontal with 8px gap
- **Font:** 14px medium
- **Icon:** 20px
- **Use case:** Standard toolbars, filter bars, desktop interfaces

#### Large (Prominent)
- **Height:** 48px
- **Padding:** Icon-only 12px, Text 20px horizontal, Icon+Text 16px horizontal with 10px gap
- **Font:** 15px semibold
- **Icon:** 24px
- **Use case:** Touch interfaces, mobile primary controls, accessibility

### Color Tokens

| Element | Light Token | Dark Token | Description |
|---------|-------------|------------|-------------|
| Off background | transparent | transparent | Inactive state background |
| Off border | mochi-border | mochi-border-dark | Inactive border |
| Off text | matcha-secondary | matcha-secondary-light | Inactive text color |
| Off icon | matcha-secondary | matcha-secondary-light | Inactive icon color |
| On background | matcha-soft | matcha-soft-dark | Active state background |
| On border | matcha-primary | matcha-primary-dark | Active border (emphasized) |
| On text | matcha-primary | matcha-primary-light | Active text color |
| On icon | matcha-primary | matcha-primary-light | Active icon color |
| Hover overlay (off) | rgba(0,0,0,0.04) | rgba(255,255,255,0.08) | Subtle hover on inactive |
| Hover overlay (on) | rgba(0,0,0,0.04) | rgba(255,255,255,0.08) | Subtle hover on active |
| Focus ring | waffle-focus | waffle-focus-dark | Keyboard focus indicator |
| Disabled background (off) | mochi-disabled | mochi-disabled-dark | Inactive disabled |
| Disabled background (on) | matcha-soft | matcha-soft-dark | Active disabled (at 50% opacity) |
| Disabled text | matcha-disabled | matcha-disabled-dark | Disabled text/icon |
| Chip background (off) | mochi-soft | mochi-soft-dark | Chip variant inactive |
| Chip background (on) | matcha-soft | matcha-soft-dark | Chip variant active |
| Group divider | mochi-border | mochi-border-dark | Separator in button groups |

## 🔄 States & Behaviors

### Default State (Off)
- **Visual change:** Transparent background, mochi-border outline, matcha-secondary text/icon, clearly indicates inactive state
- **Trigger:** Component initialization when not toggled, or after user clicks to deactivate
- **Duration:** Persistent until user interaction toggles state
- **Tokens:** Background transparent, border mochi-border 1px, text/icon matcha-secondary

### Default State (On)
- **Visual change:** Matcha-soft background, matcha-primary border (thicker or colored), matcha-primary text/icon, clearly indicates active state
- **Trigger:** User clicks to activate, or component initialized in active state
- **Duration:** Persistent until user interaction toggles state
- **Tokens:** Background matcha-soft, border matcha-primary 1px, text/icon matcha-primary

### Hover State (Off)
- **Visual change:** Subtle rgba(0,0,0,0.04) overlay on transparent background, border strengthens slightly, cursor pointer
- **Trigger:** Mouse enters button area while in off state
- **Duration:** Instantaneous (0ms), persists while hovering
- **Tokens:** Background transparent + rgba(0,0,0,0.04), border mochi-border darkened 10%, cursor pointer

### Hover State (On)
- **Visual change:** Subtle rgba(0,0,0,0.04) overlay on matcha-soft background, border remains matcha-primary, cursor pointer
- **Trigger:** Mouse enters button area while in on state
- **Duration:** Instantaneous (0ms), persists while hovering
- **Tokens:** Background matcha-soft + rgba(0,0,0,0.04), border matcha-primary, cursor pointer

### Pressed State (Toggling Off)
- **Visual change:** Background darkens by 8% overlay, slight scale reduction (98%), transitions from on appearance to off appearance
- **Trigger:** Mouse down on active button, initiating toggle to off
- **Duration:** 100ms press feedback, 200ms transition to off state
- **Tokens:** Background matcha-soft + rgba(0,0,0,0.08), transform scale(0.98), then transitions to off tokens

### Pressed State (Toggling On)
- **Visual change:** Background lightens with overlay, slight scale reduction (98%), transitions from off appearance to on appearance
- **Trigger:** Mouse down on inactive button, initiating toggle to on
- **Duration:** 100ms press feedback, 200ms transition to on state
- **Tokens:** Background transparent + rgba(0,0,0,0.08), transform scale(0.98), then transitions to on tokens

### Focus State (Off)
- **Visual change:** 3px waffle-focus ring around button, 2px offset, button maintains off appearance
- **Trigger:** Tab key navigation to button while in off state
- **Duration:** Persistent until blur, Space/Enter toggles state
- **Tokens:** Outline 3px solid waffle-focus, offset 2px, background transparent, border mochi-border

### Focus State (On)
- **Visual change:** 3px waffle-focus ring around button, 2px offset, button maintains on appearance
- **Trigger:** Tab key navigation to button while in on state
- **Duration:** Persistent until blur, Space/Enter toggles state
- **Tokens:** Outline 3px solid waffle-focus, offset 2px, background matcha-soft, border matcha-primary

### Disabled State (Off)
- **Visual change:** Mochi-disabled background, matcha-disabled text/icon, opacity 0.5, cursor not-allowed, no interaction
- **Trigger:** Programmatic disabled attribute, insufficient permissions, dependent condition not met
- **Duration:** Persistent until enabled
- **Tokens:** Background mochi-disabled, text/icon matcha-disabled, opacity 0.5, cursor not-allowed

### Disabled State (On)
- **Visual change:** Matcha-soft background at 50% opacity, matcha-disabled text/icon, cursor not-allowed, state locked
- **Trigger:** Programmatic disabled while in on state, permission change while active
- **Duration:** Persistent until enabled
- **Tokens:** Background matcha-soft at 50% opacity, text/icon matcha-disabled, cursor not-allowed

## 📐 Layout & Spacing

### Internal Spacing
- **Icon-only padding:** Small 8px, Medium 10px, Large 12px (square buttons)
- **Text-only padding:** Small 12px, Medium 16px, Large 20px horizontal
- **Icon+Text padding:** Small 10px, Medium 12px, Large 16px horizontal
- **Icon-text gap:** 6px (small), 8px (medium), 10px (large)
- **Chip padding:** 8px horizontal, 6px vertical (more compact)
- **Border width:** 1px all variants
- **Border radius:** 6px standard buttons, 16px chip variant (pill shape)

### External Spacing
- **Margin right:** 8px when multiple toggle buttons in horizontal group
- **Margin bottom:** 12px in vertical layouts or wrapped filter bars
- **Group gap:** 0px for connected button groups (borders collapse), 8px for separate toggles
- **Clearance from adjacent content:** 12px minimum

### Sizing Constraints
- **Icon-only min-width:** Matches height (32px, 40px, 48px square)
- **Text min-width:** 60px for short labels ("On", "Off")
- **Text max-width:** 200px (truncates with ellipsis)
- **Icon+Text min-width:** 80px
- **Chip min-width:** 60px for short tags
- **Chip max-width:** 180px for longer category names

## ♿ Accessibility Requirements

### Contrast Requirements
- **Desktop minimum:** 4.5:1 for text/icon against background (WCAG AA)
- **Desktop target:** 7:1 for optimal readability (WCAG AAA)
- **Mobile minimum:** 4.5:1 required (WCAG AA)
- **Mobile target:** 7:1 for toggle buttons in toolbars (enhanced visibility)
- **Focus indicator:** 3:1 minimum contrast against both button and page background
- **State differentiation:** On vs Off states must be distinguishable by more than color alone (use background fill + border weight)
- **Disabled state:** Exempt from contrast requirements but must be visually distinct

### Keyboard Navigation
- **Tab:** Focus moves to toggle button
- **Space/Enter:** Toggles state (off→on or on→off)
- **Arrow keys in group:** Move focus between toggle buttons in same group
- **No additional keys:** Toggle buttons are simple on/off, no submenu or complex interaction

### Screen Reader Support
- **Button ARIA:** `<button role="button" aria-pressed="false">` changes to `aria-pressed="true"` when toggled on
- **State announcement:** Screen reader announces "[Label], toggle button, not pressed" or "[Label], toggle button, pressed"
- **Icon-only label:** Always provide `aria-label` (e.g., "Bold", "Italic", "Card view")
- **State change:** Screen reader announces "pressed" or "not pressed" when state changes
- **Group label:** If toggle buttons are in a group, use `role="group"` with `aria-label` on container
- **Disabled state:** `aria-disabled="true"` with announcement "[Label], toggle button, disabled"

### Touch Targets
- **Desktop minimum:** 32×32px (small size acceptable)
- **Mobile minimum:** 48×48px (large size required)
- **Touch spacing:** 8px minimum clearance between adjacent toggle buttons
- **Chip targets:** 32px minimum height on desktop, 40px on mobile

## 🎯 Usage Rules

### Mandatory Rules

1. **State must be visually clear:** On and off states must be immediately distinguishable through background, border, and icon/text color changes
2. **Use aria-pressed attribute:** Always use `aria-pressed="true/false"` to communicate toggle state to assistive technologies
3. **Instant state change:** Toggle state changes immediately on click without loading states or delays (unless server sync required)

### Best Practices

#### Do:
- **Do** use icon-only toggle buttons for well-understood actions (bold, italic, align)
- **Do** provide text labels when icon meaning might be ambiguous
- **Do** group related toggle buttons together (text formatting, view options)
- **Do** use chip variant for filter tags and category selectors
- **Do** maintain consistent toggle button size within the same toolbar or group
- **Do** show tooltip on hover for icon-only toggles (after 500ms delay)
- **Do** allow multiple toggle buttons to be active simultaneously (unless mutually exclusive)
- **Do** use matcha-soft background for active state to differentiate from inactive

#### Don't:
- **Don't** use toggle buttons for actions that require confirmation → Use button with dialog
- **Don't** make toggle state ambiguous → Use clear visual differences between on/off
- **Don't** use toggle buttons for navigation → Use tabs or segmented control
- **Don't** disable toggle buttons without explanation → Provide tooltip explaining why
- **Don't** use toggle buttons for radio behavior → Use radio group or segmented control
- **Don't** rely solely on color to indicate state → Use background fill and border changes
- **Don't** make all toggles active by default → Most should start in off state
- **Don't** use toggle buttons for form inputs → Use switch or checkbox instead

### Decision Matrix

| Scenario | Use Toggle Button | Alternative | Reason |
|----------|------------------|-------------|--------|
| Toolbar text formatting (bold, italic) | ✅ Yes (icon) | - | Standard pattern |
| Filter on/off ("Show inactive") | ✅ Yes (text or chip) | Checkbox | Button style fits toolbar |
| Form setting with label | ❌ No | Switch | Switch better for form context |
| View mode toggle (table/card) | ✅ Yes (icon+text) | Segmented control | Both acceptable |
| Navigation between pages | ❌ No | Tabs | Different mental model |
| Single selection from group | ❌ No | Radio or segmented control | Radio behavior needed |
| Action requiring confirmation | ❌ No | Button + dialog | Safety required |
| Multi-select filters | ✅ Yes (chip) | Checkbox group | Chip style compact |
| Binary form input | ❌ No | Switch or checkbox | Form control better |
| Toolbar density toggle | ✅ Yes (icon) | - | Instant visual feedback |

## 📱 Platform-Specific Adaptations

### Mobile Adaptations (≤768px)
- **Size:** Default to Large (48px) for better touch targeting
- **Icon size:** 24px for clear visibility on smaller screens
- **Touch spacing:** Increase gap between toggle buttons to 12px minimum
- **Chip height:** Minimum 40px for touch comfort
- **Tooltips:** Show tooltip on long-press instead of hover
- **Haptic feedback:** Light tap feedback on toggle state change
- **Group wrapping:** Allow toggle button groups to wrap on narrow screens
- **Active state:** Slightly more prominent (thicker border or stronger background)

### Desktop Adaptations (>768px)
- **Size:** Default to Medium (40px) for optimal density
- **Icon size:** 20px provides good balance
- **Hover states:** Full hover effect with subtle overlay
- **Tooltips:** Show on hover after 500ms delay ("Bold (Ctrl+B)", etc.)
- **Keyboard shortcuts:** Display in tooltips where applicable
- **Dense groups:** Allow tighter spacing (4px) in connected button groups
- **Multi-row wrapping:** Avoid wrapping in desktop toolbars if possible

### Dark Mode Adaptations
- **Off background:** Remains transparent with mochi-border-dark
- **On background:** matcha-soft-dark with enhanced contrast
- **Text/icon colors:** matcha-secondary-light (off), matcha-primary-light (on)
- **Hover overlay:** rgba(255,255,255,0.08) instead of black
- **Focus ring:** waffle-focus-dark with higher contrast
- **Chip background:** mochi-soft-dark (off), matcha-soft-dark (on)
- **Border emphasis:** Slightly thicker or brighter borders for visibility
- **Disabled state:** 0.6 opacity instead of 0.5

## 🏭 ERP-Specific Guidelines

### Report Filter Bar
- **Variant:** Text toggle buttons and chip toggles
- **Size:** Medium (40px) on desktop, Large (48px) on mobile
- **Placement:** Horizontal filter bar above report table or chart
- **Toggle options:** "Include Inactive" (text), "Show Totals" (text), "Group by Category" (text), date range chips ("This Month", "Last Quarter")
- **Quantity:** 3-8 toggle buttons per filter bar
- **Notes:** Chips for preset filters (time ranges, categories); text toggles for binary options; allow multiple active; report refreshes on toggle change with loading indicator

### Data Table View Controls
- **Variant:** Icon toggle buttons
- **Size:** Medium (40px) in table toolbar
- **Placement:** Right side of table toolbar, next to search and other controls
- **Toggle options:** Grid view icon (on), List view icon (off), Compact density icon, Comfortable density icon
- **Quantity:** 2-4 toggle buttons in view control group
- **Notes:** View mode toggles are mutually exclusive (use `role="radiogroup"`); density toggles independent; icons must be clear and recognizable; active view shown with matcha-soft background

### Invoice Editor Toolbar
- **Variant:** Icon + Text toggle buttons
- **Size:** Medium (40px) for desktop, Large (48px) on tablet
- **Placement:** Top toolbar of invoice editing interface
- **Toggle options:** "Tax Included" (calculator icon + text), "Auto-calculate" (lightning icon + text), "Apply Discount" (percentage icon + text)
- **Quantity:** 3-5 toggle buttons affecting invoice calculations
- **Notes:** Each toggle immediately recalculates invoice totals; show loading spinner briefly during calculation; tooltip explains what each toggle does; "Tax Included" on by default

### Production Dashboard Filters
- **Variant:** Chip toggle buttons
- **Size:** Small (32px) for compact filter row
- **Placement:** Horizontal scrolling chip bar above production line cards
- **Toggle options:** "Running" (green), "Stopped" (red), "Maintenance" (yellow), "Planned" (blue), "High Priority"
- **Quantity:** 5-10 filter chips, horizontally scrollable on mobile
- **Notes:** Color-coded chips for status filters; allow multiple active; count badge shows filtered results; chips scroll horizontally on narrow screens

### Financial Period Selector
- **Variant:** Text toggle buttons in connected group
- **Size:** Medium (40px) for period selection
- **Placement:** Top of financial reports, center or left-aligned
- **Toggle options:** "Current Period", "Prior Period", "YTD", "Custom" (opens date picker)
- **Quantity:** 4-6 period options in connected button group
- **Notes:** Mutually exclusive selection (radio behavior); active period shows matcha-soft background; "Custom" opens date range dialog; period selection triggers report reload

### Mobile App Bottom Toolbar
- **Variant:** Icon-only toggle buttons
- **Size:** Large (48px) for mobile touch targets
- **Placement:** Bottom toolbar of mobile ERP app
- **Toggle options:** "Favorites" (star icon), "Notifications" (bell icon), "Offline Mode" (cloud-off icon)
- **Quantity:** 3-5 toggle buttons in bottom navigation
- **Notes:** Icons only (space constrained); tooltip on long-press; "Notifications" shows badge count when active; "Offline Mode" shows sync indicator; active state clearly visible with matcha-soft background

## 🔗 Related Components

### Often Used Together
- **Icon:** Icons within icon-only or icon+text toggle buttons
- **Tooltip:** Provides additional context on hover for icon-only toggles
- **Badge:** Shows count or indicator on active toggle buttons (notification toggle)
- **Button Group:** Groups related toggle buttons together with shared borders
- **Toolbar:** Contains multiple toggle buttons along with other controls
- **Divider:** Separates logical groups of toggle buttons in toolbar

### Component Alternatives

**Use Toggle Button when:**
- Toolbar actions with on/off state (formatting, view modes)
- Filter options in toolbars or filter bars
- Mode selectors with button-like appearance
- Compact interfaces where switches are too large
- Multiple independent toggles that can be active simultaneously

**Use Switch instead when:**
- Form settings with explicit on/off labels
- Settings panels with descriptive labels
- Preference toggles that need clear labeling
- Accessibility requires explicit on/off indication
- Form input context (not toolbar)

**Use Checkbox instead when:**
- Form inputs requiring submission
- Multi-select lists or options
- Agree to terms or consent flows
- Traditional form context

**Use Radio Button instead when:**
- Mutually exclusive single selection required
- Form inputs with predefined options
- Need to show all options simultaneously

**Use Segmented Control instead when:**
- 2-5 mutually exclusive options
- Options should be visually connected
- Mode or view switching with equal prominence
- Need to show all options as connected group

**Use Tabs instead when:**
- Navigating between content sections or pages
- Switching between major application areas
- Need persistent navigation with active indication

## 📊 Implementation Checklist

### Component-Specific Checks
- [ ] On and off states are visually distinguishable (background + border + color)
- [ ] `aria-pressed="true/false"` attribute updates on state change
- [ ] State changes immediately on click (no delay unless necessary)
- [ ] Icon-only buttons have descriptive `aria-label`
- [ ] Tooltip appears on hover for icon-only buttons (500ms delay)
- [ ] Multiple toggle buttons can be active simultaneously (unless radio behavior)
- [ ] Active state uses matcha-soft background and matcha-primary border/text
- [ ] Inactive state uses transparent background and mochi-border
- [ ] Border radius is 6px for standard, 16px for chip variant
- [ ] Press feedback includes subtle scale reduction (98%)

### Accessibility Checks
- [ ] Button is keyboard focusable with Tab key
- [ ] Space/Enter toggles state between on and off
- [ ] Focus ring visible and meets 3:1 contrast minimum
- [ ] Screen reader announces "pressed" or "not pressed" state
- [ ] State differentiation does not rely solely on color
- [ ] Touch targets meet 48×48px on mobile, 32×32px minimum on desktop
- [ ] Disabled state includes `aria-disabled="true"`
- [ ] Grouped toggle buttons have `role="group"` with descriptive label
- [ ] Contrast meets 4.5:1 for text/icon in both on and off states

### Cross-Platform Checks
- [ ] Mobile uses Large size (48px) by default
- [ ] Desktop uses Medium size (40px) by default
- [ ] Touch spacing is 12px between buttons on mobile
- [ ] Hover states function correctly on desktop
- [ ] Haptic feedback implemented on mobile platforms
- [ ] Dark mode uses appropriate token variants
- [ ] Component tested in Safari, Chrome, Firefox, Edge
- [ ] Chip variant wraps correctly on narrow screens

### ERP Integration Checks
- [ ] Report filters trigger data refresh on toggle change
- [ ] View mode toggles immediately update table/card display
- [ ] Invoice editor toggles recalculate totals instantly
- [ ] Loading indicators shown during async operations
- [ ] Filter chips show result count when active
- [ ] Period selectors behave as radio group (single selection)
- [ ] Mobile bottom toolbar toggles persist across navigation
- [ ] Tooltips explain what each toggle controls
