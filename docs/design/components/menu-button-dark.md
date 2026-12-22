# Menu Button (Dark Mode)
> Single button that opens a menu of actions on click without immediate execution in dark theme

## 🎯 Purpose & Usage

**What it is:** A Menu Button is a single clickable button that displays a dropdown menu containing multiple related actions or options when activated. Unlike a split button, it has no primary action—all actions are accessed through the menu. Dark mode variant optimized for low-light environments with enhanced contrast and visibility.

**When to use:**
- When all actions are equally important with no clear primary option
- When space is severely limited and multiple actions need to be accessible
- For contextual actions that apply to a specific item or row (overflow menus)
- When grouping related actions under a single trigger reduces UI clutter
- In data table rows where each row needs the same set of actions
- For user profile menus, settings menus, or "more options" patterns in dark interfaces
- When the button label describes a category of actions rather than a specific action
- In low-light environments where dark mode reduces eye strain during extended use

**When NOT to use:**
- When one action is clearly primary (70%+ usage) → Use split button instead
- For form submissions where immediate action is expected → Use standard button
- When only 1-2 actions exist → Use separate buttons
- For navigation between pages or sections → Use navigation menu or tabs
- When all options should be visible simultaneously → Use button group or segmented control
- For selecting a value from a list → Use dropdown/select component
- In bright environments → Use light mode variant for better visibility

**ERP Context:**
- **Night Shift Warehouse:** Tablet inventory management with row-level actions visible in low-light scanning stations
- **24/7 Control Dashboards:** System monitoring interfaces with contextual menus for incident management
- **After-Hours Financial Systems:** Month-end close operations with account action menus during evening processing

## 🎨 Visual Properties

### Appearance Variants

#### Icon Menu Button (Most Common)
- **Visual:** Three-dot vertical icon (⋮) or three-line horizontal icon (≡) on transparent background with subtle glow on hover, enhanced visibility in dark mode
- **Purpose:** Minimal space usage for row-level actions in data tables with dark background
- **Tokens:** Background transparent, icon matcha-secondary-light, hover mochi-hover-dark with 12% white overlay, border none, glow matcha-glow-dark
- **Priority:** High frequency - appears once per data row, can have 20-100 instances visible

#### Text Menu Button
- **Visual:** Text label ("Actions", "More", "Options") with chevron-down icon, mochi-border-dark outline, transparent background, enhanced letter-spacing
- **Purpose:** When actions need explicit labeling for clarity in dark interface
- **Tokens:** Background transparent, text matcha-primary-light, border mochi-border-dark, hover mochi-hover-dark
- **Priority:** Medium frequency - toolbar or header placement

#### Avatar Menu Button
- **Visual:** Circular user avatar image or initials with subtle glow ring, status indicator with enhanced brightness, no visible button chrome until hover
- **Purpose:** User profile and account-related actions in dark navigation
- **Tokens:** Background anmitsu-elevated, border mochi-border-dark on hover, shadow mochi-soft-dark, glow on hover
- **Priority:** Single instance - top navigation bar

#### Primary Menu Button
- **Visual:** Matcha-primary-dark background with enhanced luminosity, text label and chevron-down icon, subtle glow effect
- **Purpose:** When menu button itself is the main action trigger in dark interface
- **Tokens:** Background matcha-primary-dark, text sakura-primary, border matcha-border-dark, glow matcha-glow-dark
- **Priority:** Low frequency - special cases only

### Size Options

#### Small (Compact)
- **Height:** 32px
- **Padding:** Icon-only 8px square, Text 10px horizontal
- **Font:** 13px regular with 0.01em letter-spacing for dark readability
- **Icon:** 20px for icon-only button with 90% opacity at rest, 16px chevron if text label present
- **Use case:** Dense data tables, inline toolbars, mobile lists in dark mode

#### Medium (Default)
- **Height:** 40px
- **Padding:** Icon-only 10px square, Text 12px horizontal
- **Font:** 14px medium with 0.015em letter-spacing for improved legibility
- **Icon:** 24px for icon-only button with full opacity, 20px chevron if text label present
- **Use case:** Standard toolbars, card headers, desktop interfaces in dark mode

#### Large (Prominent)
- **Height:** 48px
- **Padding:** Icon-only 12px square, Text 16px horizontal
- **Font:** 15px semibold with 0.02em letter-spacing for maximum readability
- **Icon:** 28px for icon-only button with enhanced contrast, 24px chevron if text label present
- **Use case:** Touch interfaces, mobile navigation, accessibility requirements in dark theme

### Color Tokens

| Element | Light Token | Dark Token | Description |
|---------|-------------|------------|-------------|
| Icon button background (default) | transparent | transparent | No visible background at rest |
| Icon button background (hover) | mochi-hover | mochi-hover-dark | 12% white overlay on hover |
| Icon color | matcha-secondary | matcha-secondary-light | Enhanced brightness for visibility |
| Text button background | transparent | transparent | Outlined style |
| Text button border | mochi-border | mochi-border-dark | 1px outline, enhanced opacity |
| Text button text | matcha-primary | matcha-primary-light | Brightened label color |
| Avatar background | sakura-primary | anmitsu-elevated | Elevated surface for avatar |
| Avatar border (hover) | mochi-border | mochi-border-dark | More prominent in dark mode |
| Avatar glow | none | matcha-glow-dark | Subtle glow on hover |
| Primary button background | matcha-primary | matcha-primary-dark | Filled variant with luminosity |
| Primary button text | sakura-primary | sakura-primary | High contrast text |
| Chevron icon | matcha-secondary | matcha-secondary-light | Enhanced dropdown indicator |
| Focus ring | waffle-focus | waffle-focus-dark | High contrast keyboard focus |
| Focus glow | none | waffle-glow-dark | Additional glow for visibility |
| Disabled icon | matcha-disabled | matcha-disabled-dark | Inactive state |
| Disabled text | matcha-disabled | matcha-disabled-dark | Reduced opacity label |
| Menu background | sakura-primary | anmitsu-elevated | Elevated dropdown panel |
| Menu border | mochi-border | mochi-border-dark | 2px for definition |
| Menu item hover | mochi-hover | mochi-hover-dark | 12% white overlay |
| Menu item text | matcha-primary | matcha-primary-light | Brightened menu labels |
| Menu divider | mochi-border | mochi-border-dark | 20% opacity separators |
| Menu shadow | mochi-shadow-lg | mochi-shadow-dark-lg | Enhanced elevation depth |

## 🔄 States & Behaviors

### Default State
- **Visual change:** Icon-only shows three-dot or hamburger icon in matcha-secondary-light on transparent background; Text shows label with chevron on transparent with mochi-border-dark; Avatar shows user image with subtle glow ring
- **Trigger:** Component initialization, idle state, menu closed
- **Duration:** Persistent until interaction
- **Tokens:** Background transparent (or matcha-primary-dark for primary variant), icon/text matcha-secondary-light/matcha-primary-light, border mochi-border-dark, subtle glow on avatar

### Hover State
- **Visual change:** Background changes to mochi-hover-dark with 12% white overlay, icon/text brightens, cursor becomes pointer, avatar gains enhanced glow ring, chevron may rotate subtly
- **Trigger:** Mouse enters button area
- **Duration:** Instantaneous (0ms), persists while hovering, chevron rotation 100ms ease-out, glow transition 150ms
- **Tokens:** Background mochi-hover-dark + rgba(255,255,255,0.12), icon/text brightens by 20%, border strengthens, glow enhanced, cursor pointer

### Pressed State
- **Visual change:** Background lightens to mochi-pressed-dark (20% white overlay), slight scale reduction (98%), chevron rotates 180deg, glow intensifies, menu begins opening animation
- **Trigger:** Mouse down on button
- **Duration:** 100ms transform, menu animates in over 200ms ease-out
- **Tokens:** Background mochi-hover-dark + rgba(255,255,255,0.20), transform scale(0.98), chevron rotation 180deg, enhanced glow

### Focus State
- **Visual change:** 3px waffle-focus-dark ring appears around button with enhanced glow, 2px offset from edge, button maintains default appearance inside ring, ring pulses subtly
- **Trigger:** Tab key navigation, keyboard interaction
- **Duration:** Persistent until blur or menu opens, ring pulses every 2s for visibility
- **Tokens:** Outline 3px solid waffle-focus-dark, offset 2px, glow waffle-glow-dark

### Disabled State
- **Visual change:** Icon/text changes to matcha-disabled-dark, opacity 0.6 (higher than light mode), cursor becomes not-allowed, no hover effects, background remains transparent or shows mochi-disabled-dark
- **Trigger:** Programmatic disabled attribute, insufficient permissions, no available actions
- **Duration:** Persistent until enabled
- **Tokens:** Icon/text matcha-disabled-dark, opacity 0.6, cursor not-allowed, background mochi-disabled-dark (if primary variant)

### Menu Open State
- **Visual change:** Button background remains in pressed/active state (mochi-pressed-dark), chevron rotated 180deg, menu panel appears below (or above if insufficient space) with enhanced mochi-shadow-dark-lg shadow, 2px border for definition
- **Trigger:** Click on button, Enter/Space key when focused, ArrowDown key
- **Duration:** Menu animates in over 200ms ease-out with slide-fade effect, remains open until selection or outside click
- **Tokens:** Button background mochi-pressed-dark, menu background anmitsu-elevated, shadow mochi-shadow-dark-lg, border mochi-border-dark 2px

### Loading State (Rare)
- **Visual change:** Button disabled, spinner replaces icon or appears next to label with glow effect for visibility, menu cannot be opened
- **Trigger:** Async operation to fetch menu items (dynamic menus)
- **Duration:** Persists until menu items loaded or error occurs
- **Tokens:** Spinner sakura-primary with glow, background mochi-disabled-dark, cursor wait

### Active Menu Item State
- **Visual change:** Currently hovered or keyboard-focused menu item shows mochi-hover-dark background with 12% white overlay, full-width highlight
- **Trigger:** Mouse hover over menu item, ArrowUp/ArrowDown navigation
- **Duration:** Instantaneous while hovering/focused, 150ms transition
- **Tokens:** Background mochi-hover-dark + rgba(255,255,255,0.12), text matcha-primary-light unchanged

## 📐 Layout & Spacing

### Internal Spacing
- **Icon-only padding:** Small 8px, Medium 10px, Large 12px (square)
- **Text button padding:** Small 10px, Medium 12px, Large 16px horizontal
- **Label-icon gap:** 6px between text label and chevron icon
- **Avatar padding:** 0px (image fills circle), 2px border on hover, additional 2px for glow
- **Menu item padding:** 10px vertical, 16px horizontal (increased from light mode)
- **Menu item icon-text gap:** 12px between leading icon and label
- **Menu section divider:** 1px at 20% opacity with 8px vertical margin
- **Menu nested indicator:** 8px right padding for right-arrow icon

### External Spacing
- **Margin right:** 8px when multiple menu buttons in horizontal toolbar
- **Margin bottom:** 12px in vertical layouts
- **Clearance from adjacent content:** 12px minimum to prevent accidental activation
- **Table row padding:** 8px from row edge for inline menu buttons
- **Menu offset:** 4px vertical gap from button to menu panel
- **Glow consideration:** Additional 2px clearance for glow effect in layout

### Sizing Constraints
- **Icon-only min-width:** Matches height (32px, 40px, 48px square)
- **Text button min-width:** 80px (accommodates "Actions" label)
- **Text button max-width:** 200px (label truncates with ellipsis)
- **Avatar size:** 32px (small), 40px (medium), 48px (large) diameter
- **Menu min-width:** Matches button width or 160px minimum, whichever is greater
- **Menu max-width:** 320px (menu items wrap or truncate beyond this)
- **Menu max-height:** 400px with vertical scroll if exceeded
- **Menu item height:** 40px minimum on desktop (increased from 36px), 48px on mobile

## ♿ Accessibility Requirements

### Contrast Requirements
- **Desktop minimum:** 7:1 for icon and text against dark background (WCAG AAA)
- **Desktop target:** 10:1 for optimal readability in dark environments
- **Mobile minimum:** 7:1 required (WCAG AAA enforced for dark mode)
- **Mobile target:** 12:1 for icon buttons in tables (maximum contrast)
- **Focus indicator:** 4.5:1 minimum contrast against both button and dark page background
- **Menu items:** 7:1 contrast for text against anmitsu-elevated background
- **Disabled state:** Exempt from contrast requirements but must maintain 0.6 opacity minimum
- **Glow effects:** Enhance but do not replace contrast requirements

### Keyboard Navigation
- **Tab:** Focus moves to menu button (single tab stop) with glowing focus ring
- **Enter/Space:** Opens menu, focuses first item with brief white flash feedback
- **ArrowDown:** Opens menu (if closed) and moves to first item, or moves down in open menu with smooth transition
- **ArrowUp:** Opens menu (if closed) and moves to last item, or moves up in open menu
- **Escape:** Closes menu, returns focus to button with fade transition
- **Home/End:** Jump to first/last menu item when menu open
- **Type-ahead:** Typing letters filters or focuses matching menu items with glow highlight
- **Tab within menu:** Closes menu (not recommended pattern, but should handle gracefully)

### Screen Reader Support
- **Button ARIA:** `<button aria-label="[Description] menu" aria-haspopup="menu" aria-expanded="false">` changes to `aria-expanded="true"` when menu open
- **Icon-only label:** Always provide `aria-label` (e.g., "Actions menu", "More options", "User menu")
- **Avatar menu label:** `aria-label="User menu, [User Name]"` with current user context
- **Menu ARIA:** `role="menu"` on dropdown container, `aria-labelledby` references button
- **Menu items:** `role="menuitem"` with descriptive labels, `aria-disabled="true"` for disabled items
- **Menu sections:** `role="group"` with `aria-label` for grouped items, `role="separator"` for dividers
- **Nested menus:** `aria-haspopup="menu"` on menu items that open submenus
- **State announcement:** Screen reader announces "Menu opened" / "Menu closed" via `aria-expanded`
- **Dark mode:** No special announcements needed; screen readers are theme-agnostic

### Touch Targets
- **Desktop minimum:** 32×32px for icon buttons (medium size default)
- **Mobile minimum:** 48×48px for all menu buttons (large size default)
- **Touch spacing:** 8px minimum clearance between menu buttons and adjacent interactive elements
- **Menu items:** 48px minimum height on mobile, 40px on desktop (increased from light mode for better targeting)
- **Avatar touch target:** Ensure 48×48px even if avatar image is smaller, including glow area
- **Table row buttons:** May reduce to 32×32px on desktop if rows are dense, but prefer 40×40px
- **Glow consideration:** Glow is visual only, does not affect touch target calculations

## 🎯 Usage Rules

### Mandatory Rules

1. **Always provide accessible label:** Icon-only menu buttons must have `aria-label` describing the menu contents or context
2. **Menu opens on click/tap only:** Never open menu on hover alone (hover may show tooltip describing menu, but not open it)
3. **Enhanced contrast in dark mode:** All text and icons must meet WCAG AAA (7:1) minimum contrast in dark mode environments

### Best Practices

#### Do:
- **Do** use enhanced letter-spacing (0.015-0.02em) for better readability in dark mode
- **Do** apply subtle glow effects to menu buttons on hover for depth and visibility
- **Do** increase menu item height to 40-48px for easier targeting in low light
- **Do** use brighter hover overlays (12% white) compared to light mode (8% black)
- **Do** test contrast ratios specifically for dark backgrounds
- **Do** provide loading spinners with glow effects for visibility
- **Do** use 20% opacity dividers instead of full opacity for softer appearance
- **Do** maintain focus ring visibility with enhanced glow in dark environments

#### Don't:
- **Don't** use pure white icons (matcha-secondary-light maintains balanced brightness)
- **Don't** rely solely on glow effects to distinguish states → Maintain contrast requirements
- **Don't** reduce contrast below 7:1 for any interactive elements
- **Don't** use dark mode menu buttons on light backgrounds → Ensure theme consistency
- **Don't** make dividers too prominent in dark mode → Keep at 20% opacity
- **Don't** forget to test in actual low-light conditions, not just simulated dark mode
- **Don't** use subtle icon-only buttons for critical actions → Provide text labels or enhanced prominence
- **Don't** apply same disabled opacity as light mode → Use 0.6 instead of 0.5

### Decision Matrix

| Scenario | Use Menu Button (Dark) | Alternative | Reason |
|----------|------------------------|-------------|--------|
| Late-night data entry | ✅ Yes (icon-only) | - | Reduces eye strain in dark environments |
| 24/7 monitoring dashboards | ✅ Yes | - | Consistent visibility across shifts |
| Bright office environment | ❌ No | Light mode variant | Poor contrast in bright light |
| User prefers light theme | ❌ No | Light mode variant | Respect user preference |
| Row actions in dark table | ✅ Yes | - | Standard pattern for dark interfaces |
| Avatar/profile menu at night | ✅ Yes | - | Better for extended evening use |
| Print or PDF export | ❌ No | Light mode variant | Better print quality |
| Projector presentation | ❌ No | Light mode variant | Better projection visibility |
| OLED display optimization | ✅ Yes | - | Reduces OLED burn-in risk |
| Color-sensitive operations | ⚠️ Maybe | High contrast mode | Ensure sufficient differentiation |

## 📱 Platform-Specific Adaptations

### Mobile Adaptations (≤768px)
- **Size:** Default to Large (48×48px) for all menu buttons to meet touch targets in dark mode
- **Icon size:** Increase icon to 28px with enhanced brightness for better visibility
- **Menu width:** Full viewport width minus 32px margin, or bottom sheet presentation with anmitsu-elevated background
- **Menu items:** 48px minimum height with 16px horizontal padding
- **Bottom sheet:** Use bottom sheet menu with anmitsu-backdrop (semi-transparent dark overlay) instead of dropdown
- **Backdrop:** Add 60% opacity dark backdrop when menu open to focus attention
- **Close button:** Include "Cancel" or "Close" button at bottom of menu on mobile
- **Haptic feedback:** Medium tap feedback on button press and menu item selection
- **Swipe to close:** Support swipe-down gesture to close bottom sheet menus
- **Avatar menus:** Increase to 48px diameter with enhanced status indicator glow
- **Night mode optimization:** Reduce overall brightness by 10% for OLED displays

### Desktop Adaptations (>768px)
- **Size:** Default to Medium (40×40px) for optimal density and aesthetics
- **Icon size:** 24px for icon-only buttons with full opacity
- **Menu width:** Minimum 160px, matches button width if wider, max 320px
- **Menu items:** 40px height with 10px vertical padding (increased from light mode's 36px)
- **Hover states:** Show menu button on table row hover to reduce visual noise, with glow effect
- **Tooltips:** Display tooltip after 500ms hover with anmitsu-elevated background ("More actions", etc.)
- **Keyboard shortcuts:** Show shortcut hints on right side of menu items in sakura-secondary color
- **Nested menus:** Support submenu flyouts on hover or right-arrow key with glow trail
- **Menu positioning:** Smart positioning (open upward/leftward if at screen edge)
- **Scroll shadows:** Show enhanced shadow gradients at top/bottom when content scrolls
- **Border definition:** Add 2px border to menus for clear separation from dark background

### Dark Mode Specific Considerations
- **OLED optimization:** Use true black (anmitsu-base) for menu background on OLED detection
- **Brightness adaptation:** Reduce luminosity by 15% if system brightness below 30%
- **Blue light reduction:** Warm color temperature applied to all bright elements after 10 PM
- **Glow intensity:** Auto-adjust glow based on ambient light sensor (if available)
- **Text rendering:** Increase font weight by one step (regular→medium) for better anti-aliasing
- **Shadow depth:** Enhance shadows by 50% for better elevation perception in dark mode
- **Border definition:** Always add subtle borders to menus even when shadows present
- **Focus persistence:** Maintain focus indicators longer (3s vs 2s) for better tracking in dark
- **Animation smoothness:** Use longer transitions (200ms vs 150ms) for perceived smoothness
- **Contrast presets:** Provide "High Contrast Dark" mode that increases all contrasts to 10:1+
- **Icon thickness:** Increase icon stroke width by 0.5px for better visibility

## 🏭 ERP-Specific Guidelines

### Night Shift Warehouse Operations (Tablet Interface)
- **Variant:** Icon-only menu button (three-dot vertical ⋮) with enhanced glow
- **Size:** Large (48×48px) for warehouse tablet interfaces
- **Placement:** Rightmost column in inventory table rows, appears on row hover with glow
- **Menu items:** "View Details", "Adjust Count", "Print Label", "Transfer Location", divider, "Mark for Recount" (warning action)
- **Quantity:** One per table row (20-50 visible instances)
- **Notes:** Enhanced contrast (10:1) for warehouse lighting; large touch targets for gloved hands; bright glow for visibility at distance; menu uses bottom sheet on mobile

### 24/7 Control Room Monitoring
- **Variant:** Icon-only menu button with pulsing indicator for alerts
- **Size:** Medium (40×40px) in alert cards and incident panels
- **Placement:** Top-right corner of alert cards in monitoring dashboard
- **Menu items:** "Acknowledge", "Assign to Team", "Escalate", "Create Ticket", divider, "Dismiss" (requires confirmation)
- **Quantity:** Multiple instances (10-30 visible alerts)
- **Notes:** Use subtle variant to prevent OLED burn-in; auto-dim after 2 minutes; pulsing glow for critical alerts; color-coded status indicators (red=critical, yellow=warning)

### After-Hours Financial Processing
- **Variant:** Icon-only menu button in account transaction tables
- **Size:** Small (32×32px) for dense financial tables on desktop
- **Placement:** Rightmost column in journal entry and transaction tables
- **Menu items:** "View Entry", "Edit Draft", "Duplicate", "Attach Document", divider, "Void Entry" (destructive, requires confirmation)
- **Quantity:** One per table row (20-100 visible transactions)
- **Notes:** Enhanced audit trail logging; confirmation dialogs with high contrast; loading states with progress; "Void" requires multi-step confirmation with reason

### Evening Development/Admin Panels
- **Variant:** Icon-only menu button (three-dot horizontal ⋯) for technical actions
- **Size:** Small (32×32px) in admin panels and API testing interfaces
- **Placement:** Inline in request builders, configuration rows, log entries
- **Menu items:** "View Details", "Edit Configuration", "Copy", "Export", divider, "Delete" (destructive)
- **Quantity:** Multiple instances in technical panels (10-50 visible)
- **Notes:** Monospace font for technical labels; syntax-highlighted values in tooltips; enhanced error states with stack traces; keyboard shortcuts prominently displayed

### Mobile Field Service (Outdoor Night Operations)
- **Variant:** Icon-only menu button with maximum contrast
- **Size:** Large (48×48px) for mobile devices
- **Placement:** Service ticket cards in mobile app, visible in list view
- **Menu items:** "View Ticket", "Update Status", "Add Photos", "Request Parts", divider, "Complete Service"
- **Quantity:** One per service ticket card (5-20 visible)
- **Notes:** Maximum brightness mode override for outdoor visibility; haptic confirmation; offline-capable with sync indicators; GPS-aware actions; large bottom sheet menu

### Production Dashboard (Evening Shift)
- **Variant:** Icon-only menu button with status indicators
- **Size:** Medium (40×40px) in production line cards
- **Placement:** Top-right corner of machine/line status cards
- **Menu items:** "View Details", "Start Production", "Allocate Materials", "Print Work Order", divider, "Stop Line" (destructive, emergency)
- **Quantity:** One per production line card (5-15 visible instances)
- **Notes:** Color-coded status rings with glow (green=running, yellow=warning, red=stopped); real-time updates; shift handoff notes; "Stop Line" requires emergency confirmation

### User Profile Menu (Dark Navigation)
- **Variant:** Avatar menu button with enhanced glow ring
- **Size:** Medium (40×40px) on desktop, Large (48×48px) on mobile
- **Placement:** Top-right corner of dark-themed navigation bar
- **Menu items:** "[User Name & Email]" (non-interactive header with avatar), divider, "My Profile", "Dark Mode Settings", "Notifications", divider, "Switch Account", "Logout"
- **Quantity:** Single instance in top navigation
- **Notes:** Online status indicator with enhanced glow (green dot); "Logout" requires confirmation only if unsaved changes; dark mode toggle shows current state; menu background anmitsu-elevated

## 🔗 Related Components

### Often Used Together
- **Menu (Dark):** The dropdown menu component with anmitsu-elevated background that displays menu items
- **Icon (Dark):** Three-dot, hamburger, or chevron icons with enhanced brightness
- **Avatar (Dark):** User image or initials in dark-themed avatar menu buttons
- **Dialog (Dark):** Confirmation dialogs with high contrast for destructive menu actions
- **Tooltip (Dark):** Dark tooltips with anmitsu-elevated background provide additional context
- **Divider (Dark):** Separates logical groups of menu items with 20% opacity
- **Badge (Dark):** Shows notification count on avatar menu buttons with glow

### Component Alternatives

**Use Menu Button (Dark) when:**
- Operating in low-light environment (evening/night)
- User has enabled dark mode preference
- All actions equally important (no primary action)
- Row-level actions in dark-themed data tables
- 24/7 operations spanning day/night shifts
- Reducing eye strain is priority
- Working on OLED displays (reduces burn-in)

**Use Menu Button (Light) instead when:**
- Operating in bright office environment
- User prefers light theme
- Printing or exporting to PDF
- Presenting on projector
- Ambient light sensor indicates bright conditions

**Use Split Button (Dark) instead when:**
- One action is clearly primary (70%+ usage)
- Fast access to common action is critical
- Primary action should execute without opening menu
- Form submissions with alternatives in dark interface

**Use Button Group (Dark) instead when:**
- 2-4 actions of equal importance
- Actions have clear icons for recognition
- Horizontal space available
- All options should be immediately visible

**Use Dropdown (Dark) instead when:**
- Selecting a value from a list (not actions)
- Current selection needs to be displayed
- Form input is required in dark form
- Options change the control's state

**Use Toolbar (Dark) instead when:**
- Multiple unrelated tools grouped by screen area
- Actions are primary interface elements
- Icons effectively represent each action
- More than 5-6 actions that don't fit in menu

## 📊 Implementation Checklist

### Component-Specific Checks
- [ ] Button opens menu on click/tap only (not on hover) in dark mode
- [ ] Menu closes on item selection, outside click, or Escape key
- [ ] Only one menu open at a time across entire page
- [ ] Menu uses anmitsu-elevated background with 2px border
- [ ] Menu width is at least 160px or matches button width
- [ ] Icon-only buttons have descriptive `aria-label`
- [ ] Chevron icon rotates 180deg when menu opens
- [ ] Table row menu buttons appear on row hover with glow effect
- [ ] Destructive actions placed at bottom with 20% opacity divider
- [ ] Menu items can be individually disabled with 0.6 opacity

### Dark Mode Specific Checks
- [ ] All icons and text meet 7:1 minimum contrast (WCAG AAA)
- [ ] Critical actions meet 10:1 contrast for maximum visibility
- [ ] Glow effects applied to enhance visibility (not replace contrast)
- [ ] Menu items have 40-48px height for easier targeting in low light
- [ ] Hover overlays use 12% white (not 8% black)
- [ ] Dividers use 20% opacity for softer appearance
- [ ] Disabled state uses 0.6 opacity (not 0.5)
- [ ] Font weights increased for better anti-aliasing
- [ ] Focus ring includes enhanced glow for visibility
- [ ] Component tested in actual dark environment

### Accessibility Checks
- [ ] Button is keyboard focusable with glowing focus indicator
- [ ] Enter/Space opens menu with brief visual feedback
- [ ] ArrowDown/ArrowUp navigate menu items smoothly
- [ ] Escape closes menu and returns focus to button
- [ ] `aria-haspopup="menu"` and `aria-expanded` attributes present
- [ ] Screen reader announces menu opened/closed state
- [ ] Menu items have `role="menuitem"` and descriptive labels
- [ ] Touch targets meet 48×48px on mobile, 32×32px minimum on desktop
- [ ] Focus ring contrast meets 4.5:1 against dark background
- [ ] Menu items maintain 7:1 contrast against anmitsu-elevated

### Cross-Platform Checks
- [ ] Mobile defaults to Large size (48×48px) in dark mode
- [ ] Desktop uses Medium size (40×40px) with appropriate contrast
- [ ] Mobile menu uses full-width or bottom sheet pattern
- [ ] Desktop menu uses dropdown with enhanced shadows
- [ ] Hover states function correctly without sticky hover on mobile
- [ ] Haptic feedback implemented on supported mobile platforms
- [ ] Dark theme tokens applied consistently across platforms
- [ ] Component tested in Safari (iOS night mode), Chrome, Firefox, Edge
- [ ] OLED displays tested for burn-in prevention
- [ ] Night shift/blue light reduction compatible

### ERP Integration Checks
- [ ] Row-level menu buttons appear on hover with glow in dark tables
- [ ] Enhanced contrast applied for warehouse/field operations (10:1)
- [ ] Large touch targets used for gloved operation scenarios
- [ ] Brightness overrides function for outdoor night operations
- [ ] Loading states visible during server operations
- [ ] Error messages maintain high contrast in dark interface
- [ ] Success feedback uses appropriate dark mode colors
- [ ] Offline indicators visible in dark mobile applications
- [ ] Avatar menus show current user context with status glow
