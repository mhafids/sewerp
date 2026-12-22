# Menu Button (Light Mode)
> Single button that opens a menu of actions on click without immediate execution

## 🎯 Purpose & Usage

**What it is:** A Menu Button is a single clickable button that displays a dropdown menu containing multiple related actions or options when activated. Unlike a split button, it has no primary action—all actions are accessed through the menu.

**When to use:**
- When all actions are equally important with no clear primary option
- When space is severely limited and multiple actions need to be accessible
- For contextual actions that apply to a specific item or row (overflow menus)
- When grouping related actions under a single trigger reduces UI clutter
- In data table rows where each row needs the same set of actions
- For user profile menus, settings menus, or "more options" patterns
- When the button label describes a category of actions rather than a specific action

**When NOT to use:**
- When one action is clearly primary (70%+ usage) → Use split button instead
- For form submissions where immediate action is expected → Use standard button
- When only 1-2 actions exist → Use separate buttons
- For navigation between pages or sections → Use navigation menu or tabs
- When all options should be visible simultaneously → Use button group or segmented control
- For selecting a value from a list → Use dropdown/select component

**ERP Context:**
- **Invoice List Table:** "Actions" menu button per row with "View", "Edit", "Duplicate", "Email", "Void" options
- **User Profile Header:** Avatar with menu button showing "My Profile", "Settings", "Switch Account", "Logout"
- **Report Builder Toolbar:** "Export" menu button with "PDF", "Excel", "CSV", "Print" options when no format is preferred

## 🎨 Visual Properties

### Appearance Variants

#### Icon Menu Button (Most Common)
- **Visual:** Three-dot vertical icon (⋮) or three-line horizontal icon (≡) on transparent background, appears only on hover in table rows
- **Purpose:** Minimal space usage for row-level actions in data tables
- **Tokens:** Background transparent, icon matcha-secondary, hover mochi-hover, border none
- **Priority:** High frequency - appears once per data row, can have 20-100 instances visible

#### Text Menu Button
- **Visual:** Text label ("Actions", "More", "Options") with optional chevron-down icon, mochi-border outline, transparent background
- **Purpose:** When actions need explicit labeling for clarity
- **Tokens:** Background transparent, text matcha-primary, border mochi-border, hover mochi-hover
- **Priority:** Medium frequency - toolbar or header placement

#### Avatar Menu Button
- **Visual:** Circular user avatar image or initials with optional status indicator, no visible button chrome until hover
- **Purpose:** User profile and account-related actions
- **Tokens:** Background sakura-primary, border mochi-border on hover, shadow mochi-soft
- **Priority:** Single instance - top navigation bar

#### Primary Menu Button
- **Visual:** Matcha green background with text label and chevron-down icon, used when menu button is a primary interface element
- **Purpose:** When menu button itself is the main action trigger (less common)
- **Tokens:** Background matcha-primary, text sakura-primary, border matcha-border
- **Priority:** Low frequency - special cases only

### Size Options

#### Small (Compact)
- **Height:** 32px
- **Padding:** Icon-only 8px square, Text 10px horizontal
- **Font:** 13px regular
- **Icon:** 20px for icon-only button, 16px chevron if text label present
- **Use case:** Dense data tables, inline toolbars, mobile lists

#### Medium (Default)
- **Height:** 40px
- **Padding:** Icon-only 10px square, Text 12px horizontal
- **Font:** 14px medium
- **Icon:** 24px for icon-only button, 20px chevron if text label present
- **Use case:** Standard toolbars, card headers, desktop interfaces

#### Large (Prominent)
- **Height:** 48px
- **Padding:** Icon-only 12px square, Text 16px horizontal
- **Font:** 15px semibold
- **Icon:** 28px for icon-only button, 24px chevron if text label present
- **Use case:** Touch interfaces, mobile navigation, accessibility requirements

### Color Tokens

| Element | Light Token | Dark Token | Description |
|---------|-------------|------------|-------------|
| Icon button background (default) | transparent | transparent | No visible background at rest |
| Icon button background (hover) | mochi-hover | mochi-hover-dark | Subtle gray on hover |
| Icon color | matcha-secondary | matcha-secondary-light | Three-dot or hamburger icon |
| Text button background | transparent | transparent | Outlined style |
| Text button border | mochi-border | mochi-border-dark | 1px outline |
| Text button text | matcha-primary | matcha-primary-light | Label color |
| Avatar background | sakura-primary | anmitsu-elevated | Circular avatar container |
| Avatar border (hover) | mochi-border | mochi-border-dark | Appears on hover |
| Primary button background | matcha-primary | matcha-primary-dark | Filled variant |
| Primary button text | sakura-primary | sakura-primary | White text |
| Chevron icon | matcha-secondary | matcha-secondary-light | Dropdown indicator |
| Focus ring | waffle-focus | waffle-focus-dark | Keyboard focus |
| Disabled icon | matcha-disabled | matcha-disabled-dark | Inactive state |
| Disabled text | matcha-disabled | matcha-disabled-dark | Inactive label |
| Menu background | sakura-primary | anmitsu-elevated | Dropdown panel |
| Menu item hover | mochi-hover | mochi-hover-dark | Selection highlight |
| Menu item text | matcha-primary | matcha-primary-light | Menu labels |
| Menu divider | mochi-border | mochi-border-dark | Section separators |
| Menu shadow | mochi-shadow-lg | mochi-shadow-dark-lg | Elevation depth |

## 🔄 States & Behaviors

### Default State
- **Visual change:** Icon-only shows three-dot or hamburger icon in matcha-secondary on transparent background; Text shows label with optional chevron on transparent with mochi-border; Avatar shows user image or initials
- **Trigger:** Component initialization, idle state, menu closed
- **Duration:** Persistent until interaction
- **Tokens:** Background transparent (or matcha-primary for primary variant), icon/text matcha-secondary/matcha-primary, border mochi-border for text variant

### Hover State
- **Visual change:** Background changes to mochi-hover, icon/text darkens slightly, cursor becomes pointer, avatar gains border ring, chevron may rotate subtly
- **Trigger:** Mouse enters button area
- **Duration:** Instantaneous (0ms), persists while hovering, chevron rotation 100ms ease-out
- **Tokens:** Background mochi-hover, icon/text darkens by 15%, border appears/strengthens, cursor pointer

### Pressed State
- **Visual change:** Background darkens to mochi-pressed (8% black overlay), slight scale reduction (98%), chevron rotates 180deg, menu begins opening animation
- **Trigger:** Mouse down on button
- **Duration:** 100ms transform, menu animates in over 200ms ease-out
- **Tokens:** Background mochi-hover + rgba(0,0,0,0.08) overlay, transform scale(0.98), chevron rotation 180deg

### Focus State
- **Visual change:** 3px waffle-focus ring appears around button, 2px offset from edge, button maintains default appearance inside ring
- **Trigger:** Tab key navigation, keyboard interaction
- **Duration:** Persistent until blur or menu opens, ring may pulse subtly every 2s
- **Tokens:** Outline 3px solid waffle-focus, offset 2px

### Disabled State
- **Visual change:** Icon/text changes to matcha-disabled, opacity 0.5, cursor becomes not-allowed, no hover effects, background remains transparent or shows mochi-disabled
- **Trigger:** Programmatic disabled attribute, insufficient permissions, no available actions
- **Duration:** Persistent until enabled
- **Tokens:** Icon/text matcha-disabled, opacity 0.5, cursor not-allowed, background mochi-disabled (if primary variant)

### Menu Open State
- **Visual change:** Button background remains in pressed/active state (mochi-pressed), chevron rotated 180deg, menu panel appears below (or above if insufficient space) with mochi-shadow-lg shadow
- **Trigger:** Click on button, Enter/Space key when focused, ArrowDown key
- **Duration:** Menu animates in over 200ms ease-out with slide-fade effect, remains open until selection or outside click
- **Tokens:** Button background mochi-pressed, menu background sakura-primary, shadow mochi-shadow-lg, border mochi-border

### Loading State (Rare)
- **Visual change:** Button disabled, spinner replaces icon or appears next to label, menu cannot be opened
- **Trigger:** Async operation to fetch menu items (dynamic menus)
- **Duration:** Persists until menu items loaded or error occurs
- **Tokens:** Spinner matcha-primary, background mochi-disabled, cursor wait

### Active Menu Item State
- **Visual change:** Currently hovered or keyboard-focused menu item shows mochi-hover background, full-width highlight
- **Trigger:** Mouse hover over menu item, ArrowUp/ArrowDown navigation
- **Duration:** Instantaneous while hovering/focused, 150ms transition
- **Tokens:** Background mochi-hover, text matcha-primary (unchanged but against different background)

## 📐 Layout & Spacing

### Internal Spacing
- **Icon-only padding:** Small 8px, Medium 10px, Large 12px (square)
- **Text button padding:** Small 10px, Medium 12px, Large 16px horizontal
- **Label-icon gap:** 6px between text label and chevron icon
- **Avatar padding:** 0px (image fills circle), 2px border on hover
- **Menu item padding:** 10px vertical, 16px horizontal
- **Menu item icon-text gap:** 12px between leading icon and label
- **Menu section divider:** 1px with 8px vertical margin
- **Menu nested indicator:** 8px right padding for right-arrow icon

### External Spacing
- **Margin right:** 8px when multiple menu buttons in horizontal toolbar
- **Margin bottom:** 12px in vertical layouts
- **Clearance from adjacent content:** 12px minimum to prevent accidental activation
- **Table row padding:** 8px from row edge for inline menu buttons
- **Menu offset:** 4px vertical gap from button to menu panel

### Sizing Constraints
- **Icon-only min-width:** Matches height (32px, 40px, 48px square)
- **Text button min-width:** 80px (accommodates "Actions" label)
- **Text button max-width:** 200px (label truncates with ellipsis)
- **Avatar size:** 32px (small), 40px (medium), 48px (large) diameter
- **Menu min-width:** Matches button width or 160px minimum, whichever is greater
- **Menu max-width:** 320px (menu items wrap or truncate beyond this)
- **Menu max-height:** 400px with vertical scroll if exceeded
- **Menu item height:** 36px minimum, 48px on mobile

## ♿ Accessibility Requirements

### Contrast Requirements
- **Desktop minimum:** 4.5:1 for icon and text against background (WCAG AA)
- **Desktop target:** 7:1 for optimal readability (WCAG AAA)
- **Mobile minimum:** 4.5:1 required (WCAG AA)
- **Mobile target:** 7:1 for icon buttons in tables (enhanced visibility)
- **Focus indicator:** 3:1 minimum contrast against both button and page background
- **Menu items:** 4.5:1 contrast for text against sakura-primary background
- **Disabled state:** Exempt from contrast requirements but must be visually distinct

### Keyboard Navigation
- **Tab:** Focus moves to menu button (single tab stop)
- **Enter/Space:** Opens menu, focuses first item
- **ArrowDown:** Opens menu (if closed) and moves to first item, or moves down in open menu
- **ArrowUp:** Opens menu (if closed) and moves to last item, or moves up in open menu
- **Escape:** Closes menu, returns focus to button
- **Home/End:** Jump to first/last menu item when menu open
- **Type-ahead:** Typing letters filters or focuses matching menu items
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

### Touch Targets
- **Desktop minimum:** 32×32px for icon buttons (medium size default)
- **Mobile minimum:** 48×48px for all menu buttons (large size default)
- **Touch spacing:** 8px minimum clearance between menu buttons and adjacent interactive elements
- **Menu items:** 48px minimum height on mobile, 36px acceptable on desktop
- **Avatar touch target:** Ensure 48×48px even if avatar image is smaller
- **Table row buttons:** May reduce to 32×32px on desktop if rows are dense, but prefer 40×40px

## 🎯 Usage Rules

### Mandatory Rules

1. **Always provide accessible label:** Icon-only menu buttons must have `aria-label` describing the menu contents or context
2. **Menu opens on click/tap only:** Never open menu on hover alone (hover may show tooltip describing menu, but not open it)
3. **Single menu open at a time:** Opening one menu button automatically closes any other open menu on the page

### Best Practices

#### Do:
- **Do** use icon-only menu buttons (three-dot ⋮) for row-level actions in tables
- **Do** provide text labels when space permits and context is ambiguous
- **Do** show menu button on row hover in tables to reduce visual clutter
- **Do** group related actions logically with dividers for 6+ items
- **Do** place destructive actions at the bottom of the menu, optionally separated by divider
- **Do** use consistent icon orientation (vertical ⋮ for row actions, horizontal ≡ for navigation)
- **Do** include keyboard shortcuts in menu items (shown on right side) where applicable
- **Do** disable individual menu items rather than entire button when some actions unavailable

#### Don't:
- **Don't** use menu buttons when one action is clearly primary → Use split button
- **Don't** hide critical actions in menus → Promote to visible buttons
- **Don't** exceed 12 menu items without categorization → Use nested menus or separate UI
- **Don't** open menus on hover → Requires click/tap for intentional interaction
- **Don't** use menu buttons for navigation → Use nav menu, tabs, or links
- **Don't** place menu buttons too close together → Minimum 8px spacing
- **Don't** use different menu button styles inconsistently → Pick icon vs text pattern per context
- **Don't** make menu buttons the sole way to access important functions → Provide alternative access

### Decision Matrix

| Scenario | Use Menu Button | Alternative | Reason |
|----------|----------------|-------------|--------|
| Row actions in data table | ✅ Yes (icon-only) | - | Space-efficient, consistent pattern |
| One action used 70%+ | ❌ No | Split button | Optimize for primary action |
| User profile/account menu | ✅ Yes (avatar) | - | Standard pattern |
| Form submission | ❌ No | Button or split button | Immediate action expected |
| Export with no preferred format | ✅ Yes | - | All formats equally valid |
| 1-2 simple actions | ❌ No | Separate buttons | Menu adds unnecessary click |
| Toolbar with many tools | ✅ Yes | - | Reduces toolbar clutter |
| Navigation between pages | ❌ No | Navigation menu or tabs | Different mental model |
| Settings and preferences | ✅ Yes | - | Group related settings |
| Mobile interface (limited space) | ✅ Yes | - | Conserves screen space |

## 📱 Platform-Specific Adaptations

### Mobile Adaptations (≤768px)
- **Size:** Default to Large (48×48px) for all menu buttons to meet touch targets
- **Icon size:** Increase icon to 28px for better visibility and tapping
- **Menu width:** Full viewport width minus 32px margin, or bottom sheet presentation
- **Menu items:** 48px minimum height with 16px horizontal padding
- **Bottom sheet:** Consider bottom sheet menu instead of dropdown for better mobile UX
- **Backdrop:** Add semi-transparent backdrop when menu open to focus attention
- **Close button:** Include "Cancel" or "Close" button at bottom of menu on mobile
- **Haptic feedback:** Light tap feedback on button press and menu item selection
- **Swipe to close:** Support swipe-down gesture to close bottom sheet menus
- **Avatar menus:** Increase to 48px diameter with status indicator clearly visible

### Desktop Adaptations (>768px)
- **Size:** Default to Medium (40×40px) for optimal density and aesthetics
- **Icon size:** 24px for icon-only buttons provides good balance
- **Menu width:** Minimum 160px, matches button width if wider, max 320px
- **Menu items:** 36px height with compact 10px vertical padding
- **Hover states:** Show menu button on table row hover to reduce visual noise when idle
- **Tooltips:** Display tooltip after 500ms hover ("More actions", "Export options", etc.)
- **Keyboard shortcuts:** Show shortcut hints on right side of menu items (Ctrl+E, etc.)
- **Nested menus:** Support submenu flyouts on hover or right-arrow key
- **Menu positioning:** Smart positioning (open upward/leftward if at screen edge)
- **Scroll shadows:** Show subtle shadow at top/bottom of menu when content scrolls

### Dark Mode Adaptations
- **Icon color:** matcha-secondary-light for better visibility
- **Hover background:** mochi-hover-dark with 12% white overlay
- **Menu background:** anmitsu-elevated with 2px border for definition
- **Menu shadow:** Enhanced mochi-shadow-dark-lg for better depth perception
- **Avatar border:** More prominent border on hover (2px vs 1px)
- **Focus ring:** waffle-focus-dark with higher contrast
- **Menu item hover:** mochi-hover-dark with clear differentiation
- **Dividers:** 20% opacity for softer appearance in dark mode
- **Disabled state:** 0.6 opacity instead of 0.5 for better visibility

## 🏭 ERP-Specific Guidelines

### Invoice List Table (Row Actions)
- **Variant:** Icon-only menu button (three-dot vertical ⋮)
- **Size:** Small (32×32px) for dense tables on desktop, Medium (40×40px) on tablet
- **Placement:** Rightmost column in invoice table, appears on row hover
- **Menu items:** "View Details", "Edit Invoice", "Duplicate", "Email to Customer", "Download PDF", "Void Invoice" (destructive, bottom, with divider)
- **Quantity:** One per table row (20-50 visible instances per page)
- **Notes:** Disable "Edit" and "Void" if invoice status is Posted/Paid; show loading state in menu if actions trigger server calls; "Void" requires confirmation dialog

### User Profile Menu (Navigation Bar)
- **Variant:** Avatar menu button with circular user image or initials
- **Size:** Medium (40×40px) on desktop, Large (48×48px) on mobile
- **Placement:** Top-right corner of navigation bar, right-aligned
- **Menu items:** "[User Name & Email]" (non-interactive header), divider, "My Profile", "Account Settings", "Notifications", divider, "Switch Account", "Logout"
- **Quantity:** Single instance in top navigation
- **Notes:** Show online status indicator (green dot) on avatar; "Logout" requires confirmation only if unsaved changes exist; first item shows user context

### Report Export Toolbar
- **Variant:** Text menu button with "Export" label and chevron-down
- **Size:** Medium (40px) in report toolbar
- **Placement:** Report toolbar, right side next to filter and date range controls
- **Menu items:** "Export to PDF", "Export to Excel", "Export to CSV", divider, "Email Report", "Schedule Automated Export"
- **Quantity:** Single instance in toolbar
- **Notes:** Disable if report contains no data; show loading state during export generation; email option opens dialog with recipient selection

### Production Order Management (Batch Actions)
- **Variant:** Text menu button with "Batch Actions" label
- **Size:** Medium (40px) in table header when items selected
- **Placement:** Appears in table header when one or more rows selected via checkboxes
- **Menu items:** "Start Production (5 selected)", "Print Work Orders", "Allocate Materials", divider, "Cancel Orders" (destructive)
- **Quantity:** Single instance, context-sensitive (only visible when rows selected)
- **Notes:** Menu item labels dynamically show selection count; destructive actions require confirmation with list of affected orders; disabled if selection contains mixed states

### Mobile App Navigation (Hamburger Menu)
- **Variant:** Icon-only menu button (three-line horizontal ≡)
- **Size:** Large (48×48px) for mobile touch target
- **Placement:** Top-left corner of mobile app header
- **Menu items:** Slide-in drawer with full navigation hierarchy: "Dashboard", "Orders", "Inventory", "Customers", "Reports", divider, "Settings", "Help & Support"
- **Quantity:** Single instance in mobile header
- **Notes:** Opens full-screen slide-in drawer from left; drawer shows user profile at top; active page highlighted in menu; drawer closes on page navigation or backdrop tap

### Financial Period Actions (Context Menu)
- **Variant:** Text menu button with "Period Actions" label
- **Size:** Medium (40px) in period summary card
- **Placement:** Top-right corner of accounting period card
- **Menu items:** "View Transactions", "Run Reports", "Reconcile Accounts", divider, "Close Period" (requires approval), "Reopen Period" (destructive, admin only)
- **Quantity:** One per period card (typically 1-3 visible cards)
- **Notes:** Menu items dynamically update based on period status (open/closed) and user permissions; "Close Period" and "Reopen Period" require multi-step confirmation with audit log entry

## 🔗 Related Components

### Often Used Together
- **Menu:** The dropdown menu component that displays menu items
- **Icon:** Three-dot, hamburger, or chevron icons within the button
- **Avatar:** User image or initials in avatar menu buttons
- **Dialog:** Confirmation dialogs for destructive menu actions
- **Tooltip:** Provides additional context on button hover
- **Divider:** Separates logical groups of menu items
- **Badge:** Shows notification count on avatar menu buttons

### Component Alternatives

**Use Menu Button when:**
- All actions are equally important (no primary action)
- Space is limited and actions need to be grouped
- Row-level actions in data tables
- User profile or settings menus
- Export formats with no preferred option

**Use Split Button instead when:**
- One action is clearly primary (70%+ usage)
- Fast access to common action is critical
- Primary action should execute without opening menu
- Form submissions with alternatives

**Use Button Group instead when:**
- 2-4 actions of equal importance
- Actions have clear icons for recognition
- Horizontal space available
- All options should be immediately visible

**Use Dropdown instead when:**
- Selecting a value from a list (not actions)
- Current selection needs to be displayed
- Form input is required
- Options change the control's state

**Use Toolbar instead when:**
- Multiple unrelated tools grouped by screen area
- Actions are primary interface elements
- Icons effectively represent each action
- More than 5-6 actions that don't fit in menu

**Use Navigation Menu instead when:**
- Navigating between pages or sections
- Building site hierarchy
- Multi-level navigation structure
- Persistent navigation required

## 📊 Implementation Checklist

### Component-Specific Checks
- [ ] Button opens menu on click/tap only (not on hover)
- [ ] Menu closes on item selection, outside click, or Escape key
- [ ] Only one menu open at a time across entire page
- [ ] Menu opens below button (or above if insufficient space)
- [ ] Menu width is at least 160px or matches button width
- [ ] Icon-only buttons have descriptive `aria-label`
- [ ] Chevron icon rotates 180deg when menu opens
- [ ] Table row menu buttons appear on row hover (desktop)
- [ ] Destructive actions placed at bottom with divider
- [ ] Menu items can be individually disabled

### Accessibility Checks
- [ ] Button is keyboard focusable with Tab key
- [ ] Enter/Space opens menu and focuses first item
- [ ] ArrowDown/ArrowUp navigate menu items
- [ ] Escape closes menu and returns focus to button
- [ ] `aria-haspopup="menu"` and `aria-expanded` attributes present
- [ ] Screen reader announces menu opened/closed state
- [ ] Menu items have `role="menuitem"` and descriptive labels
- [ ] Touch targets meet 48×48px on mobile, 32×32px minimum on desktop
- [ ] Focus ring visible and meets 3:1 contrast minimum
- [ ] Disabled items announced with `aria-disabled="true"`
- [ ] Contrast meets 4.5:1 for icon/text on background

### Cross-Platform Checks
- [ ] Mobile uses Large size (48×48px) by default
- [ ] Desktop uses Medium size (40×40px) by default
- [ ] Mobile menu uses full-width or bottom sheet pattern
- [ ] Desktop menu uses dropdown with smart positioning
- [ ] Menu items have 48px height on mobile, 36px on desktop
- [ ] Hover states work correctly on desktop (no sticky hover on mobile)
- [ ] Haptic feedback implemented on mobile platforms
- [ ] Dark mode uses appropriate token variants
- [ ] Component tested across Safari, Chrome, Firefox, Edge

### ERP Integration Checks
- [ ] Row-level menu buttons appear on hover in tables
- [ ] Batch action menus appear only when rows selected
- [ ] Menu items dynamically update based on selection/permissions
- [ ] Destructive actions require confirmation dialogs
- [ ] Loading states shown during async menu actions
- [ ] Success/error feedback provided after action completes
- [ ] Avatar menus show current user context
- [ ] Mobile navigation menu opens as slide-in drawer
