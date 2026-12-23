# Split Button (Light Mode)
> Primary action button with attached dropdown menu for related secondary actions

## 🎯 Purpose & Usage

**What it is:** A Split Button combines a primary action button with a dropdown menu, allowing users to execute the most common action with one click while accessing related alternatives through the dropdown portion.

**When to use:**
- When one action is primary but multiple related variations exist (e.g., "Save" vs "Save As" vs "Save and Close")
- When screen space is limited but multiple related actions need to be accessible
- When you want to reduce UI clutter by grouping similar actions
- In forms where the primary submit action has alternatives (e.g., "Submit" vs "Submit and New" vs "Submit Draft")
- In data tables where row actions have variations (e.g., "Export" vs "Export CSV" vs "Export PDF" vs "Export Excel")
- When analytics show one action is used 70%+ of the time but alternatives are still needed

**When NOT to use:**
- For unrelated actions → Use separate buttons or a toolbar
- When all actions are equally important → Use a menu button or button group
- For destructive actions mixed with safe actions → Separate into distinct buttons
- When the primary action changes based on context → Use a dropdown instead
- For single actions without alternatives → Use a standard button
- When users need to see all options before choosing → Use a segmented control

**ERP Context:**
- **Purchase Order Entry:** "Create PO" primary action with dropdown for "Create & Send", "Create & Print", "Create Draft"
- **Invoice Processing:** "Post Invoice" primary with "Post & Email", "Post & Print", "Schedule Post"
- **Inventory Management:** "Adjust Stock" with "Adjust & Recount", "Adjust & Report", "Adjust & Transfer"

## 🎨 Visual Properties

### Appearance Variants

#### Primary Split Button
- **Visual:** Matcha green left section (primary action) with matcha-secondary right section (dropdown trigger), 1px divider between sections, chevron-down icon in dropdown
- **Purpose:** Default for important form submissions and data operations
- **Tokens:** Background matcha-primary + matcha-secondary, text sakura-primary, border matcha-border
- **Priority:** Highest - limit to 1 per screen section

#### Secondary Split Button
- **Visual:** Transparent left section with mochi border, transparent right section with same border, shared 1px divider, chevron-down icon
- **Purpose:** For alternative grouped actions that don't require primary emphasis
- **Tokens:** Background transparent, text matcha-primary, border mochi-border, hover mochi-hover
- **Priority:** Medium - use for supporting action groups

#### Subtle Split Button
- **Visual:** Minimal styling on both sections, no divider, only appears on hover, chevron-down icon
- **Purpose:** For inline actions in dense data tables or compact interfaces
- **Tokens:** Background transparent, text matcha-secondary, hover mochi-soft
- **Priority:** Low - for non-critical grouped actions

### Size Options

#### Small (Compact)
- **Height:** 32px
- **Padding:** Left section 12px horizontal, right section 8px horizontal
- **Font:** 13px regular
- **Icon:** 16px chevron-down with 4px left padding in dropdown section
- **Use case:** Dense data tables, inline toolbars, mobile interfaces

#### Medium (Default)
- **Height:** 40px
- **Padding:** Left section 16px horizontal, right section 10px horizontal
- **Font:** 14px medium
- **Icon:** 20px chevron-down with 6px left padding in dropdown section
- **Use case:** Standard forms, modal dialogs, primary workflows

#### Large (Prominent)
- **Height:** 48px
- **Padding:** Left section 20px horizontal, right section 12px horizontal
- **Font:** 15px semibold
- **Icon:** 24px chevron-down with 8px left padding in dropdown section
- **Use case:** Critical actions, touch interfaces, accessibility requirements

### Color Tokens

| Element | Light Token | Dark Token | Description |
|---------|-------------|------------|-------------|
| Primary button background | matcha-primary | matcha-primary-dark | Main action section |
| Primary button text | sakura-primary | sakura-primary | Label text |
| Dropdown background | matcha-secondary | matcha-secondary-dark | Dropdown trigger section |
| Dropdown icon | sakura-primary | sakura-primary | Chevron color |
| Divider | matcha-border | matcha-border-dark | Separation line |
| Secondary button background | transparent | transparent | Outlined variant |
| Secondary button border | mochi-border | mochi-border-dark | Outline color |
| Secondary button text | matcha-primary | matcha-primary-light | Text color |
| Hover overlay | rgba(0,0,0,0.08) | rgba(255,255,255,0.12) | Hover state |
| Focus ring | waffle-focus | waffle-focus-dark | Keyboard focus |
| Disabled background | mochi-disabled | mochi-disabled-dark | Inactive state |
| Disabled text | matcha-disabled | matcha-disabled-dark | Inactive text |
| Menu background | sakura-primary | anmitsu-elevated | Dropdown menu |
| Menu item hover | mochi-hover | mochi-hover-dark | Menu selection |
| Menu divider | mochi-border | mochi-border-dark | Menu sections |

## 🔄 States & Behaviors

### Default State
- **Visual change:** Primary section shows matcha-primary background with sakura-primary text, dropdown section shows matcha-secondary background with chevron-down icon, 1px matcha-border divider between sections
- **Trigger:** Component initialization, idle state
- **Duration:** Persistent until interaction
- **Tokens:** Background matcha-primary + matcha-secondary, text sakura-primary, border matcha-border, icon sakura-primary

### Hover State (Primary Section)
- **Visual change:** Primary section darkens by 8% opacity overlay, cursor changes to pointer, no change to dropdown section
- **Trigger:** Mouse enters primary action area (left section)
- **Duration:** Instantaneous (0ms), persists while hovering
- **Tokens:** Background matcha-primary + rgba(0,0,0,0.08) overlay, text sakura-primary, all other elements unchanged

### Hover State (Dropdown Section)
- **Visual change:** Dropdown section darkens by 8% opacity overlay, cursor changes to pointer, chevron may subtly rotate, no change to primary section
- **Trigger:** Mouse enters dropdown trigger area (right section)
- **Duration:** Instantaneous (0ms), persists while hovering, rotation 100ms ease-out
- **Tokens:** Background matcha-secondary + rgba(0,0,0,0.08) overlay, chevron may rotate 180deg

### Pressed State (Primary Section)
- **Visual change:** Primary section darkens by 16% opacity overlay, slight scale reduction (98%), executes primary action immediately
- **Trigger:** Mouse down on primary section
- **Duration:** 100ms transform, action executes on mouse up
- **Tokens:** Background matcha-primary + rgba(0,0,0,0.16) overlay, transform scale(0.98)

### Pressed State (Dropdown Section)
- **Visual change:** Dropdown section darkens by 16% opacity overlay, chevron rotates 180deg, menu opens below or above button
- **Trigger:** Mouse down on dropdown section
- **Duration:** 100ms transform, menu animates in over 200ms ease-out
- **Tokens:** Background matcha-secondary + rgba(0,0,0,0.16) overlay, chevron rotation 180deg, menu opacity 0→1

### Focus State
- **Visual change:** 3px waffle-focus ring around entire button (both sections), 2px offset from edge
- **Trigger:** Tab key navigation, keyboard interaction
- **Duration:** Persistent until blur, focus can be on primary (Space/Enter) or dropdown (ArrowDown)
- **Tokens:** Outline 3px solid waffle-focus, offset 2px

### Disabled State
- **Visual change:** Both sections show mochi-disabled background, text changes to matcha-disabled, cursor becomes not-allowed, opacity 0.5, no hover effects
- **Trigger:** Programmatic disabled attribute, insufficient permissions, dependent field incomplete
- **Duration:** Persistent until enabled
- **Tokens:** Background mochi-disabled, text matcha-disabled, opacity 0.5, cursor not-allowed

### Menu Open State
- **Visual change:** Dropdown section maintains pressed appearance, menu appears below (or above if insufficient space) with mochi-soft shadow, chevron rotated 180deg
- **Trigger:** Click on dropdown section, ArrowDown key when focused
- **Duration:** Menu animates in over 200ms ease-out, remains open until selection or outside click
- **Tokens:** Menu background sakura-primary, shadow mochi-shadow-lg, border mochi-border

### Loading State (Primary Action)
- **Visual change:** Primary section shows spinner replacing text, both sections disabled, spinner uses sakura-primary color
- **Trigger:** Async operation initiated from primary action
- **Duration:** Persists until operation completes or errors
- **Tokens:** Spinner sakura-primary, background matcha-primary at 70% opacity, cursor wait

## 📐 Layout & Spacing

### Internal Spacing
- **Primary section padding:** Small 12px, Medium 16px, Large 20px horizontal
- **Dropdown section padding:** Small 8px, Medium 10px, Large 12px horizontal
- **Divider width:** 1px solid line between sections
- **Icon spacing:** 4-8px left padding before chevron icon
- **Text truncation:** Primary section text truncates with ellipsis if exceeds max-width minus padding
- **Menu item padding:** 10px vertical, 16px horizontal
- **Menu item gap:** 0px between items (full bleed hover)
- **Menu section divider:** 1px with 8px vertical margin

### External Spacing
- **Margin right:** 12px when multiple split buttons in horizontal layout
- **Margin bottom:** 16px in vertical form layouts
- **Clearance from form fields:** 20px minimum vertical space
- **Clearance from page edge:** 16px minimum on mobile, 24px on desktop
- **Menu offset:** 4px vertical gap from button to menu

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
- **Desktop minimum:** 4.5:1 for text on matcha-primary background (WCAG AA)
- **Desktop target:** 7:1 for optimal readability (WCAG AAA)
- **Mobile minimum:** 4.5:1 required for all text (WCAG AA)
- **Mobile target:** 7:1 for primary actions (enhanced accessibility)
- **Focus indicator:** 3:1 minimum contrast against both button and background
- **Disabled state:** Exempt from contrast requirements but must be visually distinct
- **Icon contrast:** Same requirements as text (4.5:1 minimum)

### Keyboard Navigation
- **Tab:** Focus moves to split button (both sections as single tab stop)
- **Space/Enter:** When focused, activates primary action (left section)
- **ArrowDown/ArrowUp:** When focused, opens dropdown menu and focuses first/last item
- **Escape:** Closes dropdown menu, returns focus to button
- **ArrowDown/ArrowUp in menu:** Navigate between menu items
- **Enter in menu:** Selects focused menu item, closes menu
- **Home/End in menu:** Jump to first/last menu item
- **Type-ahead:** Typing letters focuses matching menu items

### Screen Reader Support
- **Button ARIA:** `role="group"` for split button container
- **Primary action:** `<button aria-label="[Action] (primary)">` with descriptive label
- **Dropdown trigger:** `<button aria-label="More [action] options" aria-haspopup="menu" aria-expanded="false">` changes to `aria-expanded="true"` when menu open
- **Menu ARIA:** `role="menu"` on dropdown container
- **Menu items:** `role="menuitem"` with descriptive labels
- **Disabled state:** `aria-disabled="true"` with announcement "[Action], button, disabled"
- **Loading state:** `aria-busy="true"` with live region announcement "Loading"
- **Menu sections:** `role="separator"` for dividers, `role="group"` with `aria-label` for sections

### Touch Targets
- **Desktop minimum:** 32×32px for each section independently (primary and dropdown)
- **Mobile minimum:** 48×48px for each section independently
- **Touch target spacing:** 8px minimum clearance between adjacent interactive elements
- **Menu items:** 48px minimum height on mobile, 40px acceptable on desktop
- **Divider interaction:** Divider is non-interactive, full 1px width for visual clarity

## 🎯 Usage Rules

### Mandatory Rules

1. **Single primary action rule:** The left section must always contain the most frequently used action (70%+ usage based on analytics or user research)
2. **Related actions only:** All menu items must be variations or related operations of the primary action, never unrelated functions
3. **Consistent action execution:** Primary action must execute immediately on click without opening the menu, menu only opens from dropdown section

### Best Practices

#### Do:
- **Do** place the most common action as the primary (left) button
- **Do** use consistent split button styling across the same workflow
- **Do** include keyboard shortcuts in menu items (shown on right side)
- **Do** disable both sections when the primary action is unavailable
- **Do** show loading state on primary section during async operations
- **Do** group menu items into sections with dividers for 6+ items
- **Do** use sentence case for button labels ("Save invoice" not "Save Invoice")
- **Do** keep primary action label concise (1-3 words maximum)

#### Don't:
- **Don't** use split buttons for unrelated actions → Use separate buttons or toolbar
- **Don't** place destructive actions in the menu without confirmation → Use separate button with confirmation dialog
- **Don't** make the primary action ambiguous → Use clear, action-oriented labels
- **Don't** exceed 10 menu items → Consider categorization or separate UI
- **Don't** change primary action based on context → Use dropdown or dynamic button instead
- **Don't** use split buttons when all actions are equally important → Use menu button or button group
- **Don't** hide critical actions in the menu → Promote to separate button
- **Don't** use split buttons for navigation → Use link or nav menu instead

### Decision Matrix

| Scenario | Use Split Button | Alternative | Reason |
|----------|-----------------|-------------|--------|
| One action is used 70%+ of the time | ✅ Yes | - | Optimized for common case |
| All actions equally important | ❌ No | Menu button | No clear primary action |
| Actions are unrelated | ❌ No | Separate buttons | Poor information architecture |
| Destructive action with variations | ⚠️ Maybe | Separate button + confirmation | Safety considerations |
| Limited horizontal space | ✅ Yes | - | Space-efficient grouping |
| Mobile-first interface | ⚠️ Maybe | Menu button | Harder to target split sections |
| Form submission with options | ✅ Yes | - | Common pattern |
| Export with format variations | ✅ Yes | - | Clear primary + alternatives |
| Actions need icons to distinguish | ❌ No | Button group or toolbar | Visual clarity needed |
| Primary action changes by context | ❌ No | Dynamic button or dropdown | Confusing user mental model |

## 📱 Platform-Specific Adaptations

### Mobile Adaptations (≤768px)
- **Size:** Default to Large (48px) for better touch targeting
- **Width:** May expand to full container width minus 32px margin
- **Menu width:** Full viewport width minus 32px margin for easier selection
- **Touch target:** Minimum 48×48px per section enforced
- **Menu items:** 48px minimum height with 16px horizontal padding
- **Divider:** Increase tap area to 32px even though visual is 1px
- **Spacing:** Increase bottom margin to 20px in forms
- **Font size:** Increase primary text to 15px minimum
- **Menu animation:** Slide up from bottom with backdrop (alternative to dropdown)
- **Haptic feedback:** Light tap feedback on press (platform-dependent)

### Desktop Adaptations (>768px)
- **Size:** Default to Medium (40px) for optimal density
- **Width:** Flexible width based on content, max 400px
- **Menu width:** Matches button width, max 320px
- **Hover states:** Full hover effect implementation with 100ms transitions
- **Menu items:** 40px height with compact 12px vertical padding
- **Keyboard shortcuts:** Display shortcut hints on right side of menu items
- **Tooltips:** Show on hover after 500ms delay ("Click for more options")
- **Menu animation:** Fade + slide down 200ms ease-out
- **Multiple instances:** Allow horizontal layout with 12px gap
- **Context awareness:** Menu opens upward if insufficient space below

### Dark Mode Adaptations
- **Primary background:** matcha-primary-dark with enhanced contrast
- **Dropdown background:** matcha-secondary-dark with subtle glow
- **Text color:** sakura-primary maintains readability
- **Divider:** matcha-border-dark with increased visibility (40% opacity minimum)
- **Menu background:** anmitsu-elevated with 2px border for definition
- **Menu item hover:** mochi-hover-dark with 12% white overlay
- **Focus ring:** waffle-focus-dark with higher contrast (8:1 minimum)
- **Shadows:** Enhance menu shadow to mochi-shadow-dark-lg for depth
- **Disabled state:** mochi-disabled-dark with higher opacity (0.6 instead of 0.5)
- **Loading spinner:** sakura-primary with glow effect for visibility

## 🏭 ERP-Specific Guidelines

### Purchase Order Creation Screen
- **Variant:** Primary split button
- **Size:** Medium (40px)
- **Placement:** Top-right of PO form, right-aligned with form fields
- **Primary action:** "Create PO"
- **Menu items:** "Create & Send to Vendor", "Create & Print", "Save as Draft", "Create & Schedule"
- **Quantity:** Single instance per form
- **Notes:** Disable until all required fields (vendor, items, delivery date) completed; show loading state during PO number generation

### Invoice Posting Interface
- **Variant:** Primary split button
- **Size:** Large (48px) for prominence
- **Placement:** Bottom-right of invoice review panel, 24px from edges
- **Primary action:** "Post Invoice"
- **Menu items:** "Post & Email to Customer", "Post & Print Receipt", "Post & Generate Report", "Schedule Posting"
- **Quantity:** Single instance, paired with secondary "Cancel" button on left
- **Notes:** Critical financial operation; include confirmation dialog on primary action if amount exceeds approval limit ($10,000)

### Inventory Adjustment Wizard
- **Variant:** Secondary split button (less emphasis than PO/invoice)
- **Size:** Medium (40px)
- **Placement:** Center-bottom of adjustment form modal
- **Primary action:** "Adjust Stock"
- **Menu items:** "Adjust & Schedule Recount", "Adjust & Generate Report", "Adjust & Transfer Location"
- **Quantity:** Single instance in modal footer
- **Notes:** Show warning icon in menu if adjustment creates negative stock; disable if adjustment reason not selected

### Production Order Management
- **Variant:** Primary split button
- **Size:** Medium (40px)
- **Placement:** Inline in production order list table, rightmost column
- **Primary action:** "Start Production"
- **Menu items:** "Start & Allocate Materials", "Start & Print Work Order", "Schedule Start", "Start & Notify Team"
- **Quantity:** One per table row (can be 10-50 visible instances)
- **Notes:** Use subtle variant in table rows to reduce visual noise; disable if materials unavailable or equipment in use

### Financial Report Generation
- **Variant:** Secondary split button
- **Size:** Small (32px) in report toolbar
- **Placement:** Report toolbar, right side next to filter controls
- **Primary action:** "Export PDF"
- **Menu items:** "Export Excel", "Export CSV", "Email Report", "Schedule Automated Export"
- **Quantity:** Single instance in toolbar
- **Notes:** Menu items dynamically update based on report type; disable if report contains no data

### Customer Portal Actions
- **Variant:** Primary split button
- **Size:** Medium (40px) on desktop, Large (48px) on mobile
- **Placement:** Order summary panel, below order details
- **Primary action:** "Reorder"
- **Menu items:** "Reorder & Modify", "Reorder & Change Delivery", "Add to Favorites & Reorder"
- **Quantity:** Single instance per order card
- **Notes:** Customer-facing interface; ensure clear language and avoid technical jargon; disable if items no longer available

## 🔗 Related Components

### Often Used Together
- **Button:** Secondary cancel/back button pairs with split button in forms
- **Menu:** Dropdown menu component provides the menu items list
- **Dialog:** Confirmation dialogs may appear after split button primary action
- **Form Field:** Split buttons submit or manipulate form data
- **Tooltip:** Provides additional context on hover for complex actions
- **Loading Spinner:** Indicates async operations in primary section
- **Icon:** Chevron-down in dropdown section, optional icons in menu items

### Component Alternatives

**Use Split Button when:**
- One action is clearly primary (70%+ usage)
- Actions are related variations of the same operation
- Space is limited but options needed
- Fast access to common action is critical

**Use Menu Button instead when:**
- All actions are equally important (no clear primary)
- Actions are unrelated but grouped by context
- Menu is the only interaction (no immediate action)
- Space is very limited (single dropdown icon)

**Use Button Group instead when:**
- All actions need equal visual prominence
- 2-4 actions that are mutually exclusive
- Actions have icons that aid recognition
- Horizontal space is available

**Use Dropdown instead when:**
- Selecting from a list of options (not triggering actions)
- Current selection needs to be displayed
- Options change the button's future behavior
- Form input is required

**Use Segmented Control instead when:**
- 2-5 mutually exclusive options of equal importance
- Selection changes view or filter (not action)
- All options should be visible simultaneously
- Mobile-friendly toggle needed

**Use Toolbar instead when:**
- Multiple unrelated actions grouped by screen area
- Icons can effectively represent actions
- Actions don't follow primary/secondary hierarchy
- Horizontal layout with multiple tools needed

## 📊 Implementation Checklist

### Component-Specific Checks
- [ ] Primary section executes action on click without opening menu
- [ ] Dropdown section opens menu on click without executing primary action
- [ ] Menu opens below button (or above if insufficient space) with 4px gap
- [ ] Primary action is the most frequently used operation (validated by usage data)
- [ ] All menu items are related to or variations of the primary action
- [ ] Menu items have clear, action-oriented labels (verb + noun)
- [ ] Keyboard shortcut hints shown in menu items (if applicable)
- [ ] Divider between sections is 1px and visually clear
- [ ] Menu closes on item selection, outside click, or Escape key
- [ ] Loading state shows spinner in primary section during async operations

### Accessibility Checks
- [ ] Both sections combined form single tab stop (focus moves to container)
- [ ] Space/Enter activates primary action when focused
- [ ] ArrowDown/ArrowUp opens menu and focuses first/last item
- [ ] Screen reader announces "[Action] (primary)" for left section
- [ ] Screen reader announces "More options" for dropdown section
- [ ] `aria-haspopup="menu"` and `aria-expanded` on dropdown section
- [ ] Menu items have `role="menuitem"` and descriptive labels
- [ ] Touch targets meet 48×48px minimum on mobile, 32×32px on desktop
- [ ] Focus indicator visible on button (3px ring with 2px offset)
- [ ] Focus moves to menu when opened, returns to button when closed
- [ ] Contrast meets 4.5:1 minimum (text on background)
- [ ] Disabled state announced by screen reader

### Cross-Platform Checks
- [ ] Mobile uses Large size (48px) by default
- [ ] Desktop uses Medium size (40px) by default
- [ ] Menu width adapts to viewport on mobile (full width minus margin)
- [ ] Menu items have 48px height on mobile, 40px on desktop
- [ ] Hover states function correctly on desktop (no sticky hover on mobile)
- [ ] Touch feedback implemented on mobile platforms
- [ ] Dark mode uses appropriate contrast tokens
- [ ] Component tested in Safari (iOS/macOS), Chrome, Firefox, Edge

### ERP Integration Checks
- [ ] Split button disabled until required form fields completed
- [ ] Confirmation dialog appears for critical actions (financial, destructive)
- [ ] Loading state shown during server operations (PO generation, posting)
- [ ] Error handling displays clear messages in context
- [ ] Success feedback provided after action completes
- [ ] Menu items update dynamically based on user permissions
- [ ] Component integrates with form validation system
