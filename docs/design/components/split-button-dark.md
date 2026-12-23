# Split Button (Dark Mode)
> Primary action button with attached dropdown menu for related secondary actions in dark theme

## 🎯 Purpose & Usage

**What it is:** A Split Button combines a primary action button with a dropdown menu, allowing users to execute the most common action with one click while accessing related alternatives through the dropdown portion. Dark mode variant optimized for low-light environments with enhanced contrast and visibility.

**When to use:**
- When one action is primary but multiple related variations exist (e.g., "Save" vs "Save As" vs "Save and Close")
- When screen space is limited but multiple related actions need to be accessible
- When you want to reduce UI clutter by grouping similar actions
- In forms where the primary submit action has alternatives (e.g., "Submit" vs "Submit and New" vs "Submit Draft")
- In data tables where row actions have variations (e.g., "Export" vs "Export CSV" vs "Export PDF" vs "Export Excel")
- When analytics show one action is used 70%+ of the time but alternatives are still needed
- In low-light environments where dark mode reduces eye strain

**When NOT to use:**
- For unrelated actions → Use separate buttons or a toolbar
- When all actions are equally important → Use a menu button or button group
- For destructive actions mixed with safe actions → Separate into distinct buttons
- When the primary action changes based on context → Use a dropdown instead
- For single actions without alternatives → Use a standard button
- When users need to see all options before choosing → Use a segmented control

**ERP Context:**
- **Night Shift Operations:** Purchase order entry during warehouse night shifts with reduced screen brightness
- **24/7 Monitoring Dashboards:** Invoice processing on control room displays with continuous operation
- **After-Hours Financial Close:** Month-end reporting and adjustments performed late evening with dark interface preference

## 🎨 Visual Properties

### Appearance Variants

#### Primary Split Button (Dark)
- **Visual:** Matcha-primary-dark left section with enhanced luminosity, matcha-secondary-dark right section, 1px matcha-border-dark divider with 40% opacity, chevron-down icon in sakura-primary
- **Purpose:** Default for important form submissions and data operations in dark environments
- **Tokens:** Background matcha-primary-dark + matcha-secondary-dark, text sakura-primary, border matcha-border-dark, icon sakura-primary
- **Priority:** Highest - limit to 1 per screen section, enhanced glow for visibility

#### Secondary Split Button (Dark)
- **Visual:** Transparent left section with mochi-border-dark outline, transparent right section with same border, shared 1px divider at 30% opacity, chevron-down icon
- **Purpose:** For alternative grouped actions that don't require primary emphasis in dark mode
- **Tokens:** Background transparent, text matcha-primary-light, border mochi-border-dark, hover mochi-hover-dark
- **Priority:** Medium - use for supporting action groups, subtle glow on hover

#### Subtle Split Button (Dark)
- **Visual:** Minimal styling on both sections, no divider until hover, only appears on interaction, chevron-down icon with reduced opacity
- **Purpose:** For inline actions in dense data tables or compact interfaces with dark background
- **Tokens:** Background transparent, text matcha-secondary-light, hover mochi-soft-dark with 8% white overlay
- **Priority:** Low - for non-critical grouped actions, ghosted appearance

### Size Options

#### Small (Compact)
- **Height:** 32px
- **Padding:** Left section 12px horizontal, right section 8px horizontal
- **Font:** 13px regular with enhanced letter-spacing (0.01em) for dark mode readability
- **Icon:** 16px chevron-down with 4px left padding, 90% opacity at rest
- **Use case:** Dense data tables, inline toolbars, mobile interfaces with dark theme

#### Medium (Default)
- **Height:** 40px
- **Padding:** Left section 16px horizontal, right section 10px horizontal
- **Font:** 14px medium with 0.015em letter-spacing for improved legibility
- **Icon:** 20px chevron-down with 6px left padding, full opacity
- **Use case:** Standard forms, modal dialogs, primary workflows in dark mode

#### Large (Prominent)
- **Height:** 48px
- **Padding:** Left section 20px horizontal, right section 12px horizontal
- **Font:** 15px semibold with 0.02em letter-spacing for maximum readability
- **Icon:** 24px chevron-down with 8px left padding, enhanced contrast
- **Use case:** Critical actions, touch interfaces, accessibility requirements, high-contrast dark mode

### Color Tokens

| Element | Light Token | Dark Token | Description |
|---------|-------------|------------|-------------|
| Primary button background | matcha-primary | matcha-primary-dark | Main action section, enhanced luminosity |
| Primary button text | sakura-primary | sakura-primary | Label text, maintains brightness |
| Dropdown background | matcha-secondary | matcha-secondary-dark | Dropdown trigger section |
| Dropdown icon | sakura-primary | sakura-primary | Chevron color, full contrast |
| Divider | matcha-border | matcha-border-dark | Separation line, 40% opacity |
| Secondary button background | transparent | transparent | Outlined variant |
| Secondary button border | mochi-border | mochi-border-dark | Outline color, enhanced visibility |
| Secondary button text | matcha-primary | matcha-primary-light | Text color, increased brightness |
| Hover overlay | rgba(0,0,0,0.08) | rgba(255,255,255,0.12) | Hover state, brighter in dark |
| Focus ring | waffle-focus | waffle-focus-dark | Keyboard focus, high contrast |
| Disabled background | mochi-disabled | mochi-disabled-dark | Inactive state |
| Disabled text | matcha-disabled | matcha-disabled-dark | Inactive text, reduced opacity |
| Menu background | sakura-primary | anmitsu-elevated | Dropdown menu, elevated surface |
| Menu item hover | mochi-hover | mochi-hover-dark | Menu selection, 12% white overlay |
| Menu divider | mochi-border | mochi-border-dark | Menu sections, 20% opacity |
| Glow effect | none | matcha-glow-dark | Subtle luminous outline for depth |

## 🔄 States & Behaviors

### Default State
- **Visual change:** Primary section shows matcha-primary-dark background with subtle glow, sakura-primary text, dropdown section shows matcha-secondary-dark background, 1px matcha-border-dark divider at 40% opacity between sections, chevron-down icon
- **Trigger:** Component initialization, idle state
- **Duration:** Persistent until interaction
- **Tokens:** Background matcha-primary-dark + matcha-secondary-dark, text sakura-primary, border matcha-border-dark, icon sakura-primary, glow matcha-glow-dark

### Hover State (Primary Section)
- **Visual change:** Primary section lightens by 12% white overlay (more pronounced than light mode), cursor changes to pointer, enhanced glow increases by 50%, no change to dropdown section
- **Trigger:** Mouse enters primary action area (left section)
- **Duration:** Instantaneous (0ms), persists while hovering, glow transition 150ms ease-out
- **Tokens:** Background matcha-primary-dark + rgba(255,255,255,0.12) overlay, glow matcha-glow-dark enhanced, text sakura-primary

### Hover State (Dropdown Section)
- **Visual change:** Dropdown section lightens by 12% white overlay, cursor changes to pointer, chevron may subtly rotate, enhanced glow on divider
- **Trigger:** Mouse enters dropdown trigger area (right section)
- **Duration:** Instantaneous (0ms), persists while hovering, rotation 100ms ease-out, glow 150ms
- **Tokens:** Background matcha-secondary-dark + rgba(255,255,255,0.12) overlay, chevron may rotate 180deg, divider glow

### Pressed State (Primary Section)
- **Visual change:** Primary section lightens by 20% white overlay, slight scale reduction (98%), glow intensifies, executes primary action immediately
- **Trigger:** Mouse down on primary section
- **Duration:** 100ms transform, action executes on mouse up
- **Tokens:** Background matcha-primary-dark + rgba(255,255,255,0.20) overlay, transform scale(0.98), glow enhanced

### Pressed State (Dropdown Section)
- **Visual change:** Dropdown section lightens by 20% white overlay, chevron rotates 180deg, menu opens below or above button with slide-fade animation
- **Trigger:** Mouse down on dropdown section
- **Duration:** 100ms transform, menu animates in over 200ms ease-out
- **Tokens:** Background matcha-secondary-dark + rgba(255,255,255,0.20) overlay, chevron rotation 180deg, menu opacity 0→1

### Focus State
- **Visual change:** 3px waffle-focus-dark ring around entire button (both sections), 2px offset from edge, enhanced glow on ring for visibility in dark mode
- **Trigger:** Tab key navigation, keyboard interaction
- **Duration:** Persistent until blur, focus can be on primary (Space/Enter) or dropdown (ArrowDown), ring pulses subtly every 2s
- **Tokens:** Outline 3px solid waffle-focus-dark, offset 2px, glow waffle-glow-dark

### Disabled State
- **Visual change:** Both sections show mochi-disabled-dark background, text changes to matcha-disabled-dark, cursor becomes not-allowed, opacity 0.6 (higher than light mode for visibility), no hover effects, no glow
- **Trigger:** Programmatic disabled attribute, insufficient permissions, dependent field incomplete
- **Duration:** Persistent until enabled
- **Tokens:** Background mochi-disabled-dark, text matcha-disabled-dark, opacity 0.6, cursor not-allowed

### Menu Open State
- **Visual change:** Dropdown section maintains pressed appearance, menu appears below (or above if insufficient space) with mochi-shadow-dark-lg shadow, chevron rotated 180deg, menu has anmitsu-elevated background with 2px border
- **Trigger:** Click on dropdown section, ArrowDown key when focused
- **Duration:** Menu animates in over 200ms ease-out, remains open until selection or outside click
- **Tokens:** Menu background anmitsu-elevated, shadow mochi-shadow-dark-lg, border mochi-border-dark at 30% opacity

### Loading State (Primary Action)
- **Visual change:** Primary section shows spinner replacing text, both sections disabled, spinner uses sakura-primary color with glow effect for visibility in dark mode
- **Trigger:** Async operation initiated from primary action
- **Duration:** Persists until operation completes or errors
- **Tokens:** Spinner sakura-primary with glow, background matcha-primary-dark at 60% opacity, cursor wait

## 📐 Layout & Spacing

### Internal Spacing
- **Primary section padding:** Small 12px, Medium 16px, Large 20px horizontal
- **Dropdown section padding:** Small 8px, Medium 10px, Large 12px horizontal
- **Divider width:** 1px solid line at 40% opacity for dark mode visibility
- **Icon spacing:** 4-8px left padding before chevron icon
- **Text truncation:** Primary section text truncates with ellipsis if exceeds max-width minus padding
- **Menu item padding:** 10px vertical, 16px horizontal (increased from light mode for easier targeting)
- **Menu item gap:** 0px between items (full bleed hover)
- **Menu section divider:** 1px at 20% opacity with 8px vertical margin

### External Spacing
- **Margin right:** 12px when multiple split buttons in horizontal layout
- **Margin bottom:** 16px in vertical form layouts
- **Clearance from form fields:** 20px minimum vertical space
- **Clearance from page edge:** 16px minimum on mobile, 24px on desktop
- **Menu offset:** 4px vertical gap from button to menu
- **Glow clearance:** Additional 2px considered for glow effect in layout calculations

### Sizing Constraints
- **Minimum width:** 120px total (80px primary + 40px dropdown minimum)
- **Maximum width:** 400px total (primary section can grow, dropdown section fixed)
- **Primary section min-width:** 80px
- **Dropdown section width:** Fixed at Small 32px, Medium 36px, Large 44px
- **Menu min-width:** Matches button total width
- **Menu max-width:** 320px (wider than button allowed for longer menu items)
- **Menu max-height:** 400px with vertical scroll if exceeded

## ♿ Accessibility Requirements

### Contrast Requirements
- **Desktop minimum:** 7:1 for text on matcha-primary-dark background (WCAG AAA, enhanced for dark mode)
- **Desktop target:** 10:1 for optimal readability in dark environments
- **Mobile minimum:** 7:1 required for all text (WCAG AAA enforced)
- **Mobile target:** 12:1 for primary actions (maximum contrast)
- **Focus indicator:** 4.5:1 minimum contrast against both button and dark background (higher than light mode)
- **Disabled state:** Exempt from contrast requirements but must maintain 0.6 opacity minimum for visibility
- **Icon contrast:** Same requirements as text (7:1 minimum in dark mode)
- **Menu items:** 7:1 contrast against anmitsu-elevated background

### Keyboard Navigation
- **Tab:** Focus moves to split button (both sections as single tab stop), focus ring glows in dark mode
- **Space/Enter:** When focused, activates primary action (left section) with brief white flash feedback
- **ArrowDown/ArrowUp:** When focused, opens dropdown menu and focuses first/last item
- **Escape:** Closes dropdown menu, returns focus to button with fade transition
- **ArrowDown/ArrowUp in menu:** Navigate between menu items with smooth focus transitions
- **Enter in menu:** Selects focused menu item, closes menu, brief highlight feedback
- **Home/End in menu:** Jump to first/last menu item
- **Type-ahead:** Typing letters focuses matching menu items with glow effect

### Screen Reader Support
- **Button ARIA:** `role="group"` for split button container
- **Primary action:** `<button aria-label="[Action] (primary)">` with descriptive label
- **Dropdown trigger:** `<button aria-label="More [action] options" aria-haspopup="menu" aria-expanded="false">` changes to `aria-expanded="true"` when menu open
- **Menu ARIA:** `role="menu"` on dropdown container
- **Menu items:** `role="menuitem"` with descriptive labels
- **Disabled state:** `aria-disabled="true"` with announcement "[Action], button, disabled"
- **Loading state:** `aria-busy="true"` with live region announcement "Loading"
- **Menu sections:** `role="separator"` for dividers, `role="group"` with `aria-label` for sections
- **Dark mode announcement:** No special announcement needed; screen readers are theme-agnostic

### Touch Targets
- **Desktop minimum:** 32×32px for each section independently (primary and dropdown)
- **Mobile minimum:** 48×48px for each section independently
- **Touch target spacing:** 8px minimum clearance between adjacent interactive elements
- **Menu items:** 48px minimum height on mobile, 44px on desktop (increased from light mode for better targeting in low light)
- **Divider interaction:** Divider is non-interactive, full 1px width with enhanced opacity
- **Glow consideration:** Glow effect is visual only, does not affect touch target size

## 🎯 Usage Rules

### Mandatory Rules

1. **Single primary action rule:** The left section must always contain the most frequently used action (70%+ usage based on analytics or user research)
2. **Related actions only:** All menu items must be variations or related operations of the primary action, never unrelated functions
3. **Enhanced contrast in dark mode:** All text must meet WCAG AAA (7:1) minimum contrast in dark mode environments

### Best Practices

#### Do:
- **Do** use enhanced letter-spacing (0.015-0.02em) for better readability in dark mode
- **Do** apply subtle glow effects to primary buttons for depth and visibility
- **Do** increase menu item hover area to 44-48px for easier targeting in low light
- **Do** use brighter hover overlays (12% white) compared to light mode (8% black)
- **Do** test contrast ratios specifically for dark mode backgrounds
- **Do** provide loading spinners with glow effects for visibility
- **Do** use 40% opacity dividers instead of 100% for softer appearance
- **Do** maintain focus ring visibility with enhanced glow in dark environments

#### Don't:
- **Don't** use pure white text (sakura-primary maintains slight warmth)
- **Don't** rely solely on color to distinguish states in dark mode → Use glow, borders, opacity
- **Don't** reduce contrast below 7:1 for any interactive text
- **Don't** use dark mode split buttons on light backgrounds → Ensure theme consistency
- **Don't** make dividers too prominent in dark mode → Keep at 40% opacity maximum
- **Don't** forget to test in actual low-light conditions, not just simulated dark mode
- **Don't** use subtle variant in critical actions → Harder to see in dark mode
- **Don't** apply same disabled opacity as light mode → Use 0.6 instead of 0.5

### Decision Matrix

| Scenario | Use Split Button (Dark) | Alternative | Reason |
|----------|------------------------|-------------|--------|
| Late-night order processing | ✅ Yes | - | Reduces eye strain in dark environments |
| 24/7 monitoring dashboards | ✅ Yes | - | Consistent visibility across shifts |
| Bright office environment | ❌ No | Light mode variant | Poor contrast in bright light |
| User prefers light theme | ❌ No | Light mode variant | Respect user preference |
| Mixed lighting conditions | ⚠️ Auto-switch | Theme toggle | Adapt to ambient light sensors |
| Color-sensitive operations | ✅ Yes with caution | High contrast mode | Ensure color is not sole differentiator |
| Accessibility high-contrast mode | ⚠️ Maybe | System high contrast | Defer to OS settings |
| Print or PDF export | ❌ No | Light mode variant | Better print quality |
| Projector presentation | ❌ No | Light mode variant | Better projection visibility |
| OLED display optimization | ✅ Yes | - | Reduces OLED burn-in risk |

## 📱 Platform-Specific Adaptations

### Mobile Adaptations (≤768px)
- **Size:** Default to Large (48px) for better touch targeting in dark mode
- **Width:** May expand to full container width minus 32px margin
- **Menu width:** Full viewport width minus 32px margin for easier selection
- **Touch target:** Minimum 48×48px per section enforced with enhanced glow
- **Menu items:** 48px minimum height with 16px horizontal padding
- **Divider:** Increase tap area to 32px even though visual is 1px at 40% opacity
- **Spacing:** Increase bottom margin to 20px in forms
- **Font size:** Increase primary text to 15px minimum with enhanced letter-spacing
- **Menu animation:** Slide up from bottom with anmitsu-backdrop (alternative to dropdown)
- **Haptic feedback:** Medium tap feedback on press (platform-dependent)
- **Night mode optimization:** Reduce overall brightness by 10% for OLED displays

### Desktop Adaptations (>768px)
- **Size:** Default to Medium (40px) for optimal density
- **Width:** Flexible width based on content, max 400px
- **Menu width:** Matches button width, max 320px
- **Hover states:** Full hover effect with glow enhancement, 150ms transitions
- **Menu items:** 44px height with 12px vertical padding (increased from light mode)
- **Keyboard shortcuts:** Display shortcut hints on right side in sakura-secondary color
- **Tooltips:** Show on hover after 500ms delay with anmitsu-elevated background
- **Menu animation:** Fade + slide down 200ms ease-out with glow trail
- **Multiple instances:** Allow horizontal layout with 12px gap
- **Context awareness:** Menu opens upward if insufficient space below, with glow indicator
- **Scroll bars:** Use dark-themed scrollbars in menu with mochi-scroll styling

### Dark Mode Specific Considerations
- **OLED optimization:** Use true black (anmitsu-base) for menu background on OLED detection
- **Brightness adaptation:** Reduce luminosity by 15% if system brightness below 30%
- **Blue light reduction:** Warm color temperature applied to all white elements after 10 PM
- **Glow intensity:** Auto-adjust glow based on ambient light sensor (if available)
- **Text rendering:** Increase font weight by one step (regular→medium) for better anti-aliasing
- **Shadow depth:** Enhance shadows by 50% for better elevation perception
- **Border definition:** Add subtle borders to menus even when shadows present
- **Focus persistence:** Maintain focus indicators longer (3s vs 2s) for better tracking in dark
- **Animation smoothness:** Use longer transitions (200ms vs 150ms) for perceived smoothness
- **Contrast presets:** Provide "High Contrast Dark" mode that increases all contrasts to 10:1+

## 🏭 ERP-Specific Guidelines

### Night Shift Warehouse Operations
- **Variant:** Primary split button with enhanced glow
- **Size:** Large (48px) for warehouse tablet interfaces
- **Placement:** Bottom-right of receiving/shipping forms
- **Primary action:** "Confirm Receipt"
- **Menu items:** "Confirm & Print Label", "Confirm & Update Inventory", "Confirm & Notify", "Mark Partial Receipt"
- **Quantity:** Single instance per form, high visibility
- **Notes:** Enhanced contrast (10:1) for warehouse lighting conditions; large touch targets for gloved hands; bright glow for visibility at distance

### 24/7 Control Room Monitoring
- **Variant:** Secondary split button to reduce screen burn-in
- **Size:** Medium (40px) for dense control panels
- **Placement:** Inline in alert panels and incident cards
- **Primary action:** "Acknowledge Alert"
- **Menu items:** "Acknowledge & Assign", "Acknowledge & Escalate", "Acknowledge & Create Ticket", "Snooze Alert"
- **Quantity:** Multiple instances (10-20 visible alerts)
- **Notes:** Use subtle variant to prevent OLED burn-in on static displays; auto-dim after 2 minutes of inactivity; pulsing glow for critical alerts

### After-Hours Financial Processing
- **Variant:** Primary split button with high contrast
- **Size:** Medium (40px) on desktop workstations
- **Placement:** Bottom-right of journal entry and reconciliation forms
- **Primary action:** "Post Entry"
- **Menu items:** "Post & Lock Period", "Post & Generate Report", "Schedule Post", "Post & Email CFO"
- **Quantity:** Single instance per financial form
- **Notes:** Critical financial operations; enhanced confirmation dialogs with high contrast; audit trail logging; loading states with progress indication

### Late-Night Development/Integration Work
- **Variant:** Secondary split button for technical interfaces
- **Size:** Small (32px) in API testing and admin panels
- **Placement:** Inline in request builders and admin action rows
- **Primary action:** "Execute Request"
- **Menu items:** "Execute & Save", "Execute & Export Response", "Execute & Schedule", "Execute & Log"
- **Quantity:** Multiple instances in technical panels
- **Notes:** Monospace font for technical actions; syntax-highlighted menu items for query types; enhanced error states with stack traces

### Mobile Field Service (Outdoor Night Operations)
- **Variant:** Primary split button with maximum contrast
- **Size:** Large (48px) for mobile devices
- **Placement:** Bottom sheet actions in mobile service app
- **Primary action:** "Complete Service"
- **Menu items:** "Complete & Collect Payment", "Complete & Schedule Follow-up", "Complete & Request Parts", "Mark Incomplete"
- **Quantity:** Single instance in mobile bottom sheet
- **Notes:** Maximum brightness mode override for outdoor visibility; haptic confirmation; offline-capable with sync indicators; GPS-aware actions

### Evening Shift Production Monitoring
- **Variant:** Primary split button with status indicators
- **Size:** Medium (40px) in production dashboard
- **Placement:** Production line cards and machine control panels
- **Primary action:** "Start Production"
- **Menu items:** "Start & Allocate Materials", "Start & Notify Team", "Start & Print Work Order", "Schedule Start"
- **Quantity:** One per production line (5-15 visible instances)
- **Notes:** Color-coded status rings (green=ready, yellow=warning, red=blocked); real-time material availability indicators; shift handoff notes visible in menu

## 🔗 Related Components

### Often Used Together
- **Button (Dark):** Secondary cancel/back button pairs with split button in dark forms
- **Menu (Dark):** Dropdown menu component with anmitsu-elevated background provides menu items
- **Dialog (Dark):** Confirmation dialogs with enhanced contrast appear after split button actions
- **Form Field (Dark):** Dark-themed form fields that split buttons submit or manipulate
- **Tooltip (Dark):** Dark tooltips with anmitsu-elevated background provide additional context
- **Loading Spinner (Dark):** Bright spinner with glow indicates async operations
- **Icon (Dark):** Chevron-down and menu item icons with enhanced contrast

### Component Alternatives

**Use Split Button (Dark) when:**
- Operating in low-light environment (evening/night)
- User has enabled dark mode preference
- Reducing eye strain is priority
- Working on OLED displays (reduces burn-in)
- 24/7 operations spanning day/night shifts
- One action is clearly primary with related alternatives

**Use Split Button (Light) instead when:**
- Operating in bright office environment
- User prefers light theme
- Printing or exporting to PDF
- Presenting on projector
- Ambient light sensor indicates bright conditions

**Use Menu Button (Dark) instead when:**
- All actions equally important (no primary action)
- Menu is the only interaction needed
- Very limited space in dark interface
- Actions are contextually grouped but not variations

**Use Button Group (Dark) instead when:**
- 2-4 actions need equal visual prominence
- Actions are mutually exclusive
- Icons effectively represent actions in dark mode
- Horizontal space available

**Use Dropdown (Dark) instead when:**
- Selecting from options (not triggering actions)
- Current selection needs display
- Form input required in dark form
- Options change button's future behavior

**Use Segmented Control (Dark) instead when:**
- 2-5 mutually exclusive options of equal importance
- Selection changes view or filter
- All options should be simultaneously visible
- Mobile-friendly toggle needed in dark interface

## 📊 Implementation Checklist

### Component-Specific Checks
- [ ] Primary section executes action without opening menu in dark mode
- [ ] Dropdown section opens menu without executing primary action
- [ ] Menu uses anmitsu-elevated background with appropriate shadow
- [ ] Glow effects applied to primary variant for visibility
- [ ] Divider opacity set to 40% for dark mode (not 100%)
- [ ] Menu items have 44-48px height for easier targeting in low light
- [ ] Hover overlays use 12% white (not 8% black)
- [ ] Loading spinner includes glow effect for dark visibility
- [ ] Text uses enhanced letter-spacing (0.015-0.02em)
- [ ] Focus ring includes enhanced glow in dark mode

### Dark Mode Specific Checks
- [ ] All text meets 7:1 minimum contrast (WCAG AAA)
- [ ] Critical actions meet 10:1 contrast for maximum visibility
- [ ] Disabled state uses 0.6 opacity (not 0.5 like light mode)
- [ ] Glow effects tested in actual dark environment (not just simulated)
- [ ] Menu shadows enhanced by 50% for better elevation
- [ ] Borders added to menus for definition even with shadows
- [ ] OLED optimization applied (true black backgrounds where appropriate)
- [ ] Blue light reduction active for evening hours (if applicable)
- [ ] Font weights increased for better anti-aliasing
- [ ] Component tested with system dark mode enabled

### Accessibility Checks
- [ ] Both sections form single tab stop with glowing focus indicator
- [ ] Space/Enter activates primary action with brief visual feedback
- [ ] ArrowDown/ArrowUp opens menu with smooth transition
- [ ] Screen reader announces all states correctly (theme-agnostic)
- [ ] Focus ring contrast meets 4.5:1 against dark background
- [ ] Touch targets meet 48×48px minimum on mobile
- [ ] Menu items maintain 7:1 contrast against anmitsu-elevated
- [ ] Keyboard navigation tested with high-contrast dark mode
- [ ] Focus indicators persist 3 seconds for better tracking
- [ ] All interactive states tested with screen reader in dark mode

### Cross-Platform Checks
- [ ] Mobile defaults to Large size (48px) in dark mode
- [ ] Desktop uses Medium size (40px) with appropriate contrast
- [ ] Menu adapts to viewport width on mobile devices
- [ ] Hover states function correctly without sticky hover on mobile
- [ ] Haptic feedback implemented on supported mobile platforms
- [ ] Dark theme tokens applied consistently across platforms
- [ ] Component tested in Safari (iOS night mode), Chrome, Firefox, Edge
- [ ] OLED displays tested for burn-in prevention
- [ ] Ambient light adaptation works where supported
- [ ] Night shift/blue light reduction compatible

### ERP Integration Checks
- [ ] Enhanced contrast applied for warehouse/field operations (10:1)
- [ ] Large touch targets used for gloved operation scenarios
- [ ] Brightness overrides function for outdoor night operations
- [ ] Loading states visible in dark mode during server operations
- [ ] Error messages maintain high contrast in dark interface
- [ ] Success feedback uses appropriate dark mode colors
- [ ] Offline indicators visible in dark mobile applications
- [ ] Shift-specific actions properly indicated in dark dashboards
