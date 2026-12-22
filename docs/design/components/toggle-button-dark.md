# Toggle Button (Dark Mode)
> On/off state button that visually indicates and toggles between two binary states in dark theme

## 🎯 Purpose & Usage

**What it is:** A Toggle Button is a button component that maintains an on/off state, visually changing appearance to indicate whether it's active or inactive. Dark mode variant optimized for low-light environments with enhanced contrast and visibility. Unlike a switch component, it appears as a button and can include text labels or icons.

**When to use:**
- When an action or setting has two distinct states that need immediate visual feedback
- For toolbar actions that can be toggled on/off (bold, italic, filters, view modes)
- When button-like appearance is preferred over switch-like appearance for the design context
- In segmented controls where each option is a toggle button
- For filter chips that can be selected/deselected in dark interfaces
- When the toggle represents a mode or state rather than a form input
- In compact interfaces where switches would be too large
- In low-light environments where dark mode reduces eye strain during extended use

**When NOT to use:**
- For form settings that need explicit on/off labeling → Use switch component with label
- For single-action buttons that don't have state → Use standard button
- For radio button behavior (only one selected) → Use radio group or segmented control
- When state change requires confirmation → Use checkbox or button with confirmation dialog
- For navigation between views → Use tabs or segmented control
- When toggle state is not immediately visible → Provide additional visual feedback
- In bright environments → Use light mode variant for better visibility

**ERP Context:**
- **Night Shift Operations:** Dashboard filter toggles for "Show All Locations", "Active Only", "Critical Items"
- **24/7 Monitoring:** View mode toggles for real-time vs historical data display
- **After-Hours Reporting:** Filter toggles for financial period selection and data grouping

## 🎨 Visual Properties

### Appearance Variants

#### Icon Toggle Button
- **Visual:** Icon-only button, transparent background when off with mochi-border-dark, matcha-soft-dark background when on with subtle glow
- **Purpose:** Toolbar actions like bold, italic, alignment, or view mode toggles in dark interface
- **Tokens:** Off: background transparent, border mochi-border-dark, icon matcha-secondary-light; On: background matcha-soft-dark, border matcha-primary-dark, icon matcha-primary-light, glow matcha-glow-dark
- **Priority:** High frequency - toolbars, table controls, editor interfaces in dark mode

#### Text Toggle Button
- **Visual:** Text label with enhanced letter-spacing, transparent background when off, matcha-soft-dark background when on with enhanced border
- **Purpose:** Filter options, settings toggles, mode selectors with text clarity in dark theme
- **Tokens:** Off: background transparent, border mochi-border-dark, text matcha-secondary-light; On: background matcha-soft-dark, border matcha-primary-dark, text matcha-primary-light
- **Priority:** Medium frequency - filter bars, settings panels

#### Icon + Text Toggle Button
- **Visual:** Icon and text label together with enhanced spacing, transparent when off, matcha-soft-dark when on with glow
- **Purpose:** When both icon and text enhance understanding in dark interface
- **Tokens:** Off: background transparent, border mochi-border-dark, icon/text matcha-secondary-light; On: background matcha-soft-dark, border matcha-primary-dark, icon/text matcha-primary-light, subtle glow
- **Priority:** Medium frequency - feature-rich toolbars

#### Chip Toggle Button
- **Visual:** Rounded pill shape with enhanced border visibility, more compact than standard buttons
- **Purpose:** Filter chips, tags, category selectors in search/filter interfaces with dark background
- **Tokens:** Off: background mochi-soft-dark, border mochi-border-dark, text matcha-secondary-light; On: background matcha-soft-dark, border matcha-primary-dark, text matcha-primary-light
- **Priority:** High frequency - filter bars, tag selectors

### Size Options

#### Small (Compact)
- **Height:** 32px
- **Padding:** Icon-only 8px, Text 12px horizontal, Icon+Text 10px horizontal with 6px gap
- **Font:** 13px regular with 0.01em letter-spacing for dark readability
- **Icon:** 16px with enhanced opacity for visibility
- **Use case:** Dense toolbars, inline controls, mobile interfaces in dark mode

#### Medium (Default)
- **Height:** 40px
- **Padding:** Icon-only 10px, Text 16px horizontal, Icon+Text 12px horizontal with 8px gap
- **Font:** 14px medium with 0.015em letter-spacing for improved legibility
- **Icon:** 20px with full opacity and slight glow when active
- **Use case:** Standard toolbars, filter bars, desktop interfaces in dark mode

#### Large (Prominent)
- **Height:** 48px
- **Padding:** Icon-only 12px, Text 20px horizontal, Icon+Text 16px horizontal with 10px gap
- **Font:** 15px semibold with 0.02em letter-spacing for maximum readability
- **Icon:** 24px with enhanced contrast and glow when active
- **Use case:** Touch interfaces, mobile primary controls, accessibility in dark theme

### Color Tokens

| Element | Light Token | Dark Token | Description |
|---------|-------------|------------|-------------|
| Off background | transparent | transparent | Inactive state background |
| Off border | mochi-border | mochi-border-dark | Inactive border, enhanced visibility |
| Off text | matcha-secondary | matcha-secondary-light | Inactive text, brightened |
| Off icon | matcha-secondary | matcha-secondary-light | Inactive icon, enhanced |
| On background | matcha-soft | matcha-soft-dark | Active state with elevated appearance |
| On border | matcha-primary | matcha-primary-dark | Active border with emphasis |
| On text | matcha-primary | matcha-primary-light | Active text, high contrast |
| On icon | matcha-primary | matcha-primary-light | Active icon, brightened |
| On glow | none | matcha-glow-dark | Subtle glow for active state |
| Hover overlay (off) | rgba(0,0,0,0.04) | rgba(255,255,255,0.08) | Brighter hover on inactive |
| Hover overlay (on) | rgba(0,0,0,0.04) | rgba(255,255,255,0.08) | Brighter hover on active |
| Focus ring | waffle-focus | waffle-focus-dark | High contrast keyboard focus |
| Focus glow | none | waffle-glow-dark | Additional glow for visibility |
| Disabled background (off) | mochi-disabled | mochi-disabled-dark | Inactive disabled |
| Disabled background (on) | matcha-soft | matcha-soft-dark | Active disabled (at 60% opacity) |
| Disabled text | matcha-disabled | matcha-disabled-dark | Disabled text/icon |
| Chip background (off) | mochi-soft | mochi-soft-dark | Chip variant inactive |
| Chip background (on) | matcha-soft | matcha-soft-dark | Chip variant active |
| Group divider | mochi-border | mochi-border-dark | Separator in button groups |

## 🔄 States & Behaviors

### Default State (Off)
- **Visual change:** Transparent background, mochi-border-dark outline with enhanced opacity, matcha-secondary-light text/icon, clearly indicates inactive state in dark interface
- **Trigger:** Component initialization when not toggled, or after user clicks to deactivate
- **Duration:** Persistent until user interaction toggles state
- **Tokens:** Background transparent, border mochi-border-dark 1px, text/icon matcha-secondary-light

### Default State (On)
- **Visual change:** Matcha-soft-dark elevated background, matcha-primary-dark border, matcha-primary-light text/icon, subtle glow effect, clearly indicates active state
- **Trigger:** User clicks to activate, or component initialized in active state
- **Duration:** Persistent until user interaction toggles state
- **Tokens:** Background matcha-soft-dark, border matcha-primary-dark 1px, text/icon matcha-primary-light, glow matcha-glow-dark

### Hover State (Off)
- **Visual change:** Subtle rgba(255,255,255,0.08) overlay on transparent background, border brightens slightly, cursor pointer
- **Trigger:** Mouse enters button area while in off state
- **Duration:** Instantaneous (0ms), persists while hovering, 150ms glow transition
- **Tokens:** Background transparent + rgba(255,255,255,0.08), border mochi-border-dark brightened 15%, cursor pointer

### Hover State (On)
- **Visual change:** Subtle rgba(255,255,255,0.08) overlay on matcha-soft-dark background, glow intensifies, border remains matcha-primary-dark, cursor pointer
- **Trigger:** Mouse enters button area while in on state
- **Duration:** Instantaneous (0ms), persists while hovering, glow enhancement 150ms
- **Tokens:** Background matcha-soft-dark + rgba(255,255,255,0.08), border matcha-primary-dark, glow enhanced, cursor pointer

### Pressed State (Toggling Off)
- **Visual change:** Background lightens by 12% white overlay, slight scale reduction (98%), glow fades, transitions from on appearance to off appearance
- **Trigger:** Mouse down on active button, initiating toggle to off
- **Duration:** 100ms press feedback, 200ms transition to off state
- **Tokens:** Background matcha-soft-dark + rgba(255,255,255,0.12), transform scale(0.98), glow fades, then transitions to off tokens

### Pressed State (Toggling On)
- **Visual change:** Background lightens with overlay, slight scale reduction (98%), glow appears, transitions from off appearance to on appearance
- **Trigger:** Mouse down on inactive button, initiating toggle to on
- **Duration:** 100ms press feedback, 200ms transition to on state with glow
- **Tokens:** Background transparent + rgba(255,255,255,0.12), transform scale(0.98), then transitions to on tokens with glow

### Focus State (Off)
- **Visual change:** 3px waffle-focus-dark ring around button with enhanced glow, 2px offset, button maintains off appearance
- **Trigger:** Tab key navigation to button while in off state
- **Duration:** Persistent until blur, Space/Enter toggles state, ring pulses every 2s
- **Tokens:** Outline 3px solid waffle-focus-dark, offset 2px, glow waffle-glow-dark, background transparent, border mochi-border-dark

### Focus State (On)
- **Visual change:** 3px waffle-focus-dark ring around button with enhanced glow, 2px offset, button maintains on appearance with active glow
- **Trigger:** Tab key navigation to button while in on state
- **Duration:** Persistent until blur, Space/Enter toggles state, ring pulses every 2s
- **Tokens:** Outline 3px solid waffle-focus-dark, offset 2px, glow waffle-glow-dark enhanced, background matcha-soft-dark, border matcha-primary-dark

### Disabled State (Off)
- **Visual change:** Mochi-disabled-dark background, matcha-disabled-dark text/icon, opacity 0.6 (higher than light mode), cursor not-allowed, no interaction
- **Trigger:** Programmatic disabled attribute, insufficient permissions, dependent condition not met
- **Duration:** Persistent until enabled
- **Tokens:** Background mochi-disabled-dark, text/icon matcha-disabled-dark, opacity 0.6, cursor not-allowed

### Disabled State (On)
- **Visual change:** Matcha-soft-dark background at 60% opacity (higher than light mode), matcha-disabled-dark text/icon, cursor not-allowed, state locked, no glow
- **Trigger:** Programmatic disabled while in on state, permission change while active
- **Duration:** Persistent until enabled
- **Tokens:** Background matcha-soft-dark at 60% opacity, text/icon matcha-disabled-dark, cursor not-allowed, no glow

## 📐 Layout & Spacing

### Internal Spacing
- **Icon-only padding:** Small 8px, Medium 10px, Large 12px (square buttons)
- **Text-only padding:** Small 12px, Medium 16px, Large 20px horizontal
- **Icon+Text padding:** Small 10px, Medium 12px, Large 16px horizontal
- **Icon-text gap:** 6px (small), 8px (medium), 10px (large)
- **Chip padding:** 8px horizontal, 6px vertical (more compact)
- **Border width:** 1px all variants, enhanced opacity in dark mode
- **Border radius:** 6px standard buttons, 16px chip variant (pill shape)
- **Glow offset:** 2px for subtle glow effect in active state

### External Spacing
- **Margin right:** 8px when multiple toggle buttons in horizontal group
- **Margin bottom:** 12px in vertical layouts or wrapped filter bars
- **Group gap:** 0px for connected button groups (borders collapse), 8px for separate toggles
- **Clearance from adjacent content:** 12px minimum
- **Glow consideration:** Additional 2px clearance for glow effect

### Sizing Constraints
- **Icon-only min-width:** Matches height (32px, 40px, 48px square)
- **Text min-width:** 60px for short labels ("On", "Off")
- **Text max-width:** 200px (truncates with ellipsis)
- **Icon+Text min-width:** 80px
- **Chip min-width:** 60px for short tags
- **Chip max-width:** 180px for longer category names

## ♿ Accessibility Requirements

### Contrast Requirements
- **Desktop minimum:** 7:1 for text/icon against dark background (WCAG AAA)
- **Desktop target:** 10:1 for optimal readability in dark environments
- **Mobile minimum:** 7:1 required (WCAG AAA enforced for dark mode)
- **Mobile target:** 12:1 for toggle buttons in toolbars (maximum contrast)
- **Focus indicator:** 4.5:1 minimum contrast against both button and dark page background
- **State differentiation:** On vs Off states must be distinguishable by more than color alone (use background fill + border weight + glow)
- **Disabled state:** Exempt from contrast requirements but must maintain 0.6 opacity minimum
- **Glow enhancement:** Glow effects enhance but do not replace contrast requirements

### Keyboard Navigation
- **Tab:** Focus moves to toggle button with glowing focus ring
- **Space/Enter:** Toggles state (off→on or on→off) with brief white flash feedback
- **Arrow keys in group:** Move focus between toggle buttons in same group with smooth transitions
- **No additional keys:** Toggle buttons are simple on/off, no submenu or complex interaction

### Screen Reader Support
- **Button ARIA:** `<button role="button" aria-pressed="false">` changes to `aria-pressed="true"` when toggled on
- **State announcement:** Screen reader announces "[Label], toggle button, not pressed" or "[Label], toggle button, pressed"
- **Icon-only label:** Always provide `aria-label` (e.g., "Bold", "Italic", "Card view")
- **State change:** Screen reader announces "pressed" or "not pressed" when state changes
- **Group label:** If toggle buttons are in a group, use `role="group"` with `aria-label` on container
- **Disabled state:** `aria-disabled="true"` with announcement "[Label], toggle button, disabled"
- **Dark mode:** No special announcements needed; screen readers are theme-agnostic

### Touch Targets
- **Desktop minimum:** 32×32px (small size acceptable)
- **Mobile minimum:** 48×48px (large size required)
- **Touch spacing:** 8px minimum clearance between adjacent toggle buttons
- **Chip targets:** 32px minimum height on desktop, 40px on mobile
- **Glow consideration:** Glow is visual only, does not affect touch target size

## 🎯 Usage Rules

### Mandatory Rules

1. **State must be visually clear:** On and off states must be immediately distinguishable through background, border, icon/text color changes, and glow effects in dark mode
2. **Use aria-pressed attribute:** Always use `aria-pressed="true/false"` to communicate toggle state to assistive technologies
3. **Enhanced contrast in dark mode:** All text and icons must meet WCAG AAA (7:1) minimum contrast in dark mode environments

### Best Practices

#### Do:
- **Do** use enhanced letter-spacing (0.015-0.02em) for better readability in dark mode
- **Do** apply subtle glow effects to active toggle buttons for depth and visibility
- **Do** use brighter hover overlays (8% white) compared to light mode (4% black)
- **Do** test contrast ratios specifically for dark backgrounds
- **Do** provide glow effects on focus rings for enhanced visibility
- **Do** use 60% opacity for disabled states (not 50% like light mode)
- **Do** enhance border visibility in dark mode
- **Do** increase font weight by one step for better anti-aliasing

#### Don't:
- **Don't** use pure white icons (matcha-primary-light maintains balanced brightness)
- **Don't** rely solely on glow effects to indicate state → Maintain contrast requirements
- **Don't** reduce contrast below 7:1 for any interactive elements
- **Don't** use dark mode toggle buttons on light backgrounds → Ensure theme consistency
- **Don't** make glow effects too intense → Keep subtle for professionalism
- **Don't** forget to test in actual low-light conditions, not just simulated dark mode
- **Don't** use subtle chip variants for critical filters → Ensure visibility
- **Don't** apply same disabled opacity as light mode → Use 0.6 instead of 0.5

### Decision Matrix

| Scenario | Use Toggle Button (Dark) | Alternative | Reason |
|----------|--------------------------|-------------|--------|
| Late-night toolbar editing | ✅ Yes (icon) | - | Reduces eye strain in dark environments |
| 24/7 dashboard filters | ✅ Yes (text/chip) | - | Consistent visibility across shifts |
| Bright office environment | ❌ No | Light mode variant | Poor contrast in bright light |
| User prefers light theme | ❌ No | Light mode variant | Respect user preference |
| View mode toggle at night | ✅ Yes (icon+text) | - | Clear state indication |
| Form settings panel | ❌ No | Switch (dark) | Switch better for form context |
| Multi-select filters | ✅ Yes (chip) | - | Compact and clear in dark mode |
| Navigation between pages | ❌ No | Tabs | Different mental model |
| OLED display optimization | ✅ Yes | - | Reduces OLED burn-in risk |
| Print or PDF export | ❌ No | Light mode variant | Better print quality |

## 📱 Platform-Specific Adaptations

### Mobile Adaptations (≤768px)
- **Size:** Default to Large (48px) for better touch targeting in dark mode
- **Icon size:** 24px with enhanced brightness for clear visibility
- **Touch spacing:** Increase gap between toggle buttons to 12px minimum
- **Chip height:** Minimum 40px for touch comfort
- **Tooltips:** Show tooltip on long-press with anmitsu-elevated background
- **Haptic feedback:** Medium tap feedback on toggle state change
- **Group wrapping:** Allow toggle button groups to wrap on narrow screens
- **Active state:** More prominent glow and thicker border for visibility
- **Night mode optimization:** Reduce overall brightness by 10% for OLED displays

### Desktop Adaptations (>768px)
- **Size:** Default to Medium (40px) for optimal density
- **Icon size:** 20px with full opacity provides good balance
- **Hover states:** Full hover effect with subtle overlay and glow enhancement
- **Tooltips:** Show on hover after 500ms delay with anmitsu-elevated background ("Bold (Ctrl+B)", etc.)
- **Keyboard shortcuts:** Display in tooltips where applicable
- **Dense groups:** Allow tighter spacing (4px) in connected button groups
- **Multi-row wrapping:** Avoid wrapping in desktop toolbars if possible
- **Glow effects:** More subtle on desktop, enhanced on hover
- **Border definition:** Enhanced border opacity for clear separation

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
- **Icon thickness:** Increase icon stroke width by 0.5px for better visibility

## 🏭 ERP-Specific Guidelines

### Night Shift Dashboard Filters
- **Variant:** Text toggle buttons and chip toggles with enhanced visibility
- **Size:** Medium (40px) on desktop, Large (48px) on tablet
- **Placement:** Horizontal filter bar above warehouse management dashboard
- **Toggle options:** "Show All Locations" (text), "Active Only" (text), "Critical Items" (text with warning icon), status chips ("In Stock", "Low Stock", "Out of Stock")
- **Quantity:** 3-6 text toggles plus 3-5 status chips
- **Notes:** Enhanced contrast (10:1) for warehouse tablet screens; chips color-coded with glow (green, yellow, red); real-time updates; allow multiple active filters; loading indicator on data refresh

### 24/7 Monitoring View Controls
- **Variant:** Icon toggle buttons with status indicators
- **Size:** Medium (40px) in control room dashboard toolbar
- **Placement:** Top-right of monitoring dashboard, next to time range selector
- **Toggle options:** Real-time view icon (lightning bolt), Historical view icon (clock), Alert view icon (bell), Map view icon (location)
- **Quantity:** 4 view mode toggles (mutually exclusive for some)
- **Notes:** Icons with glow when active; tooltips with keyboard shortcuts; real-time toggle shows live indicator (pulsing dot); mutually exclusive view modes use radio behavior; alert toggle independent

### Financial Report Period Toggles
- **Variant:** Text toggle buttons in connected group with enhanced borders
- **Size:** Medium (40px) for period selection on desktop
- **Placement:** Top of financial close dashboard, center-aligned
- **Toggle options:** "Current Period", "Prior Period", "YTD", "Prior Year", "Custom Range"
- **Quantity:** 5 period options in connected button group
- **Notes:** Mutually exclusive selection (radio behavior with aria-role); active period shows matcha-soft-dark background with glow; "Custom Range" opens date picker dialog; period selection triggers report reload with loading state; enhanced contrast for financial data review

### Production Dashboard Status Filters
- **Variant:** Chip toggle buttons with color-coded indicators
- **Size:** Small (32px) for compact filter row on desktop
- **Placement:** Horizontal scrolling chip bar above production line cards
- **Toggle options:** "Running" (green chip with glow), "Stopped" (red chip), "Maintenance" (yellow chip), "Planned" (blue chip), "High Priority" (orange chip)
- **Quantity:** 5-8 filter chips, horizontally scrollable on mobile
- **Notes:** Color-coded chips with matching glow effects; allow multiple active; count badge shows filtered results; chips scroll horizontally on narrow screens; real-time status updates; pulsing animation for critical states

### Mobile App Bottom Toolbar (Dark)
- **Variant:** Icon-only toggle buttons with enhanced glow
- **Size:** Large (48px) for mobile touch targets
- **Placement:** Bottom toolbar of mobile ERP app in dark mode
- **Toggle options:** "Favorites" (star icon with glow when active), "Notifications" (bell icon with badge), "Offline Mode" (cloud-off icon with sync indicator)
- **Quantity:** 3-5 toggle buttons in bottom navigation
- **Notes:** Icons only (space constrained); tooltip on long-press with anmitsu-elevated background; "Notifications" shows badge count with glow; "Offline Mode" shows sync status with animated indicator; active state uses matcha-soft-dark with prominent glow; haptic feedback on toggle

### Text Editor Toolbar (Dark Theme)
- **Variant:** Icon toggle buttons in connected groups
- **Size:** Medium (40px) for text editor toolbar
- **Placement:** Top toolbar of notes/documentation editor in dark mode
- **Toggle options:** "Bold" (B icon), "Italic" (I icon), "Underline" (U icon), divider, "Align Left", "Align Center", "Align Right"
- **Quantity:** 6-10 formatting toggles in 2-3 logical groups
- **Notes:** Connected button groups with collapsed borders; active state shows matcha-soft-dark with glow; multiple toggles can be active (bold + italic); keyboard shortcuts shown in tooltips; alignment toggles mutually exclusive (radio behavior)

### After-Hours Admin Panel Filters
- **Variant:** Chip toggle buttons with enhanced visibility
- **Size:** Small (32px) in admin panel filter bar
- **Placement:** Above user management or system logs table
- **Toggle options:** "Active Users", "Inactive Users", "Admin Role", "Last 24h", "Has Errors", "Pending Review"
- **Quantity:** 5-10 filter chips with wrapping on narrow screens
- **Notes:** Enhanced contrast for technical users working late hours; chips show result count on hover; allow multiple active; "Has Errors" chip shows error count badge; real-time filtering; persist filter state across sessions; enhanced glow for selected chips

## 🔗 Related Components

### Often Used Together
- **Icon (Dark):** Icons within icon-only or icon+text toggle buttons with enhanced brightness
- **Tooltip (Dark):** Dark tooltips with anmitsu-elevated background provide additional context
- **Badge (Dark):** Shows count or indicator on active toggle buttons with glow effect
- **Button Group (Dark):** Groups related toggle buttons with shared dark borders
- **Toolbar (Dark):** Contains multiple toggle buttons along with other controls in dark interface
- **Divider (Dark):** Separates logical groups of toggle buttons in toolbar with 20% opacity

### Component Alternatives

**Use Toggle Button (Dark) when:**
- Operating in low-light environment (evening/night)
- User has enabled dark mode preference
- Toolbar actions with on/off state in dark interface
- Filter options in dark-themed filter bars
- Mode selectors with button-like appearance
- 24/7 operations spanning day/night shifts
- Multiple independent toggles that can be active simultaneously

**Use Toggle Button (Light) instead when:**
- Operating in bright office environment
- User prefers light theme
- Printing or exporting to PDF
- Presenting on projector
- Ambient light sensor indicates bright conditions

**Use Switch (Dark) instead when:**
- Form settings with explicit on/off labels
- Settings panels with descriptive labels in dark mode
- Preference toggles that need clear labeling
- Form input context (not toolbar)

**Use Checkbox (Dark) instead when:**
- Form inputs requiring submission
- Multi-select lists or options
- Traditional form context in dark theme

**Use Segmented Control (Dark) instead when:**
- 2-5 mutually exclusive options
- Options should be visually connected
- Mode or view switching with equal prominence
- Need to show all options as connected group

**Use Tabs (Dark) instead when:**
- Navigating between content sections or pages
- Switching between major application areas
- Need persistent navigation with active indication

## 📊 Implementation Checklist

### Component-Specific Checks
- [ ] On and off states are visually distinguishable in dark mode
- [ ] Active state uses matcha-soft-dark background with glow effect
- [ ] Inactive state uses transparent background with mochi-border-dark
- [ ] `aria-pressed="true/false"` attribute updates on state change
- [ ] State changes immediately on click (no delay unless necessary)
- [ ] Icon-only buttons have descriptive `aria-label`
- [ ] Tooltip appears on hover with anmitsu-elevated background (500ms delay)
- [ ] Multiple toggle buttons can be active simultaneously (unless radio behavior)
- [ ] Border radius is 6px for standard, 16px for chip variant
- [ ] Press feedback includes subtle scale reduction (98%)

### Dark Mode Specific Checks
- [ ] All text and icons meet 7:1 minimum contrast (WCAG AAA)
- [ ] Critical toggles meet 10:1 contrast for maximum visibility
- [ ] Glow effects applied to active state for depth
- [ ] Enhanced letter-spacing (0.015-0.02em) for readability
- [ ] Hover overlays use 8% white (not 4% black)
- [ ] Disabled state uses 0.6 opacity (not 0.5)
- [ ] Font weights increased for better anti-aliasing
- [ ] Focus ring includes enhanced glow for visibility
- [ ] Component tested in actual dark environment
- [ ] Border opacity enhanced for clear definition

### Accessibility Checks
- [ ] Button is keyboard focusable with glowing focus ring
- [ ] Space/Enter toggles state with brief visual feedback
- [ ] Focus ring contrast meets 4.5:1 against dark background
- [ ] Screen reader announces "pressed" or "not pressed" state
- [ ] State differentiation does not rely solely on color or glow
- [ ] Touch targets meet 48×48px on mobile, 32×32px minimum on desktop
- [ ] Disabled state includes `aria-disabled="true"`
- [ ] Grouped toggle buttons have `role="group"` with descriptive label
- [ ] Contrast meets 7:1 for text/icon in both on and off states

### Cross-Platform Checks
- [ ] Mobile defaults to Large size (48px) in dark mode
- [ ] Desktop uses Medium size (40px) with appropriate contrast
- [ ] Touch spacing is 12px between buttons on mobile
- [ ] Hover states function correctly without sticky hover on mobile
- [ ] Haptic feedback implemented on mobile platforms
- [ ] Dark theme tokens applied consistently across platforms
- [ ] Component tested in Safari (iOS night mode), Chrome, Firefox, Edge
- [ ] Chip variant wraps correctly on narrow screens
- [ ] OLED displays tested for burn-in prevention
- [ ] Night shift/blue light reduction compatible

### ERP Integration Checks
- [ ] Dashboard filters trigger data refresh on toggle change
- [ ] View mode toggles immediately update display with loading state
- [ ] Status filter chips show result count when active
- [ ] Period selectors behave as radio group (single selection)
- [ ] Mobile bottom toolbar toggles persist across navigation
- [ ] Tooltips explain what each toggle controls
- [ ] Real-time toggles show live indicator with pulsing animation
- [ ] Color-coded chips have matching glow effects for status
- [ ] Enhanced contrast applied for night shift operations (10:1)
