# Counter Badge
> Numerical notification indicator displaying counts, alerts, or unread items with compact circular or pill-shaped design

## 🎯 Purpose & Usage

**What it is:** A small numerical badge that displays counts (1, 5, 99+) to indicate unread messages, pending notifications, cart items, or other quantifiable alerts, typically positioned at the top-right corner of icons, avatars, or buttons.

**When to use:**
- Display unread message counts in messaging interfaces or notification centers
- Show cart item quantities in e-commerce navigation
- Indicate pending approval counts in workflow management systems
- Display alert counts on bell icons or notification buttons
- Show badge counts on tab bars or navigation items to draw attention
- Indicate number of active filters, selections, or applied criteria
- Display task counts on kanban cards or project boards

**When NOT to use:**
- For user availability or presence status → Use Presence Badge instead
- For task/process completion states → Use Status Badge instead
- For textual labels or categories → Use Label or Tag component instead
- When exact count exceeds 999 (use descriptive text instead: "1.2K notifications")
- For decorative purposes without meaningful count → Avoid using badges
- When space is too constrained to read numbers legibly → Consider icon indicator instead

**ERP Context:**
- **Dashboard:** Unread notification count on bell icon in header navigation
- **Order List:** Number of orders requiring urgent attention badge on "Urgent" filter tab
- **Floor Taskboard:** Count of overdue tasks displayed on supervisor's task queue card
- **Inventory Management:** Low stock alert count on inventory warnings navigation item
- **Quality Control:** Number of pending inspections on QC dashboard card
- **Customer Service:** Unassigned ticket count on support queue badge

## 🎨 Visual Properties

### Appearance Variants

#### Default (Neutral)
- **Visual description:** Medium gray background with dark gray text, circular or pill-shaped depending on digit count
- **Purpose:** General-purpose count display for non-urgent information (applied filters, selections)
- **Token names:** `badge.counter.neutral.background` (gray-200), `badge.counter.neutral.text` (gray-800), `badge.counter.border`
- **Priority level:** Low - Informational, non-urgent counts

#### Primary (Brand)
- **Visual description:** Sakura pink background with white text, circular or pill-shaped
- **Purpose:** Important counts that deserve attention but aren't critical (new messages, activity updates)
- **Token names:** `badge.counter.primary.background` (Sakura pink), `badge.counter.primary.text` (white), `badge.counter.shadow`
- **Priority level:** Medium-High - Noticeable but not alarming

#### Alert (Red)
- **Visual description:** Bright error red background with white text, circular or pill-shaped with optional pulsing animation
- **Purpose:** Critical counts requiring immediate action (errors, urgent tasks, high-priority alerts)
- **Token names:** `badge.counter.alert.background` (error red), `badge.counter.alert.text` (white), `badge.counter.alert.shadow`
- **Priority level:** Critical - Demands immediate user attention

#### Success (Green)
- **Visual description:** Success green background with white text, circular or pill-shaped
- **Purpose:** Positive counts (completed items, achievements, approvals granted)
- **Token names:** `badge.counter.success.background` (success green), `badge.counter.success.text` (white), `badge.counter.shadow`
- **Priority level:** Medium - Positive reinforcement without urgency

#### Warning (Amber)
- **Visual description:** Warm amber/orange background with dark text, circular or pill-shaped
- **Purpose:** Cautionary counts (pending reviews, items requiring attention soon)
- **Token names:** `badge.counter.warning.background` (warning amber), `badge.counter.warning.text` (gray-900), `badge.counter.shadow`
- **Priority level:** Medium - Requires attention but not immediately critical

#### Dot (Empty Badge)
- **Visual description:** Small colored dot without number (6×6px or 8×8px), solid fill
- **Purpose:** Indicates presence of new items without specific count ("You have notifications")
- **Token names:** `badge.counter.dot.background` (Sakura pink or red), `badge.counter.dot.border`
- **Priority level:** Medium - Draws attention without specific quantity

### Size Options

#### Dot (6×6px)
- **Dimensions:** 6×6px circular dot
- **Typography:** No text (indicator only)
- **Border:** Optional 1px white border for contrast
- **Padding:** N/A (solid dot)
- **Use case:** Minimal indicator for "new" status without specific count, mobile bottom navigation

#### Small (16×16px circle, 18×16px+ pill)
- **Dimensions:** 16px diameter circle for 1-9 count, extends to pill shape for 10+
- **Typography:** Body XSmall (10px), 600 weight, 16px line-height
- **Border:** None
- **Padding:** 2px horizontal (pill shape only), maintains 16px height
- **Use case:** Icon overlays, compact navigation, mobile interfaces

#### Medium (20×20px circle, 24×20px+ pill)
- **Dimensions:** 20px diameter circle for 1-9 count, extends to pill shape for 10+
- **Typography:** Body Small (12px), 600 weight, 20px line-height
- **Border:** None
- **Padding:** 4px horizontal (pill shape only), maintains 20px height
- **Use case:** Standard desktop navigation, button badges, default size for most contexts

#### Large (24×24px circle, 32×24px+ pill)
- **Dimensions:** 24px diameter circle for 1-9 count, extends to pill shape for 10+
- **Typography:** Body Medium (14px), 600 weight, 24px line-height
- **Border:** None
- **Padding:** 6px horizontal (pill shape only), maintains 24px height
- **Use case:** Prominent dashboard cards, accessibility-enhanced interfaces, large touch targets

### Color Tokens

| Element | Light Mode Token | Dark Mode Token | Description |
|---------|------------------|-----------------|-------------|
| Neutral background | `badge.counter.neutral.background` | `badge.counter.neutral.background.dark` | Gray-200 for non-urgent counts |
| Neutral text | `badge.counter.neutral.text` | `badge.counter.neutral.text.dark` | Gray-800 for readability |
| Primary background | `badge.counter.primary.background` | `badge.counter.primary.background.dark` | Sakura pink for important counts |
| Primary text | `badge.counter.primary.text` | `badge.counter.primary.text.dark` | White for high contrast |
| Alert background | `badge.counter.alert.background` | `badge.counter.alert.background.dark` | Error red for critical counts |
| Alert text | `badge.counter.alert.text` | `badge.counter.alert.text.dark` | White for maximum contrast |
| Success background | `badge.counter.success.background` | `badge.counter.success.background.dark` | Success green for positive counts |
| Success text | `badge.counter.success.text` | `badge.counter.success.text.dark` | White for high contrast |
| Warning background | `badge.counter.warning.background` | `badge.counter.warning.background.dark` | Warning amber for cautionary counts |
| Warning text | `badge.counter.warning.text` | `badge.counter.warning.text.dark` | Gray-900 for readability on amber |
| Dot background | `badge.counter.dot.background` | `badge.counter.dot.background.dark` | Sakura pink or red for indicator dot |
| Dot border | `badge.counter.dot.border` | `badge.counter.dot.border.dark` | Optional white outline |
| Shadow | `badge.counter.shadow` | `badge.counter.shadow.dark` | Subtle depth for prominence |
| Border (overlay) | `badge.counter.border` | `badge.counter.border.dark` | White stroke when on colored backgrounds |

## 🔄 States & Behaviors

### State: Default (Static)
- **Visual change:** Badge displays with solid background color, centered white or dark text, and subtle shadow
- **Trigger:** Initial render with count value
- **Duration:** Persistent until count changes
- **Tokens:** Variant-specific background and text tokens, `badge.counter.shadow`

### State: Updating (Count Increase)
- **Visual change:** Badge scales to 110% and back to 100% over 200ms, brief glow effect appears
- **Trigger:** Count value increases (new notification arrives)
- **Duration:** 200ms scale animation + 400ms glow fade-out
- **Tokens:** `badge.counter.update.scale`, `badge.counter.update.glow`, `badge.counter.transition.duration`

### State: Updating (Count Decrease)
- **Visual change:** Badge subtly shrinks to 95% and returns to 100% over 150ms, no glow effect
- **Trigger:** Count value decreases (notification dismissed or item removed)
- **Duration:** 150ms scale animation
- **Tokens:** `badge.counter.decrease.scale`, `badge.counter.transition.duration`

### State: Zero (Clearing)
- **Visual change:** Badge fades out completely (opacity 0) over 300ms, then removes from DOM
- **Trigger:** Count reaches zero (all notifications cleared)
- **Duration:** 300ms fade-out animation
- **Tokens:** `badge.counter.clear.duration`, `badge.counter.clear.opacity`

### State: Appearing (New Badge)
- **Visual change:** Badge scales from 0% to 100% with elastic ease over 300ms, appears at target position
- **Trigger:** Badge appears for first time (count goes from 0 to 1+)
- **Duration:** 300ms elastic scale-in animation
- **Tokens:** `badge.counter.appear.scale`, `badge.counter.appear.duration`, `badge.counter.appear.easing`

### State: Pulsing (Alert Variant)
- **Visual change:** Badge subtly pulses scale between 100% and 105% every 1.5 seconds with glow effect
- **Trigger:** Optional animation for alert variant to draw urgent attention
- **Duration:** 1.5-second infinite loop with ease-in-out timing
- **Tokens:** `badge.counter.pulse.scale.min`, `badge.counter.pulse.scale.max`, `badge.counter.pulse.duration`

### State: Hover (Interactive Badge)
- **Visual change:** Background darkens by 10%, cursor changes to pointer, tooltip may appear with full count
- **Trigger:** Mouse cursor enters badge area on interactive badge (clickable to view details)
- **Duration:** 150ms color transition
- **Tokens:** `badge.counter.hover.background`, `badge.counter.hover.transition`

### State: Pressed (Interactive Badge)
- **Visual change:** Badge scales down to 95% with 100ms ease-out
- **Trigger:** Mouse down or touch start on clickable badge
- **Duration:** 100ms press animation
- **Tokens:** `badge.counter.pressed.scale`, `badge.counter.pressed.duration`

### State: Focus (Interactive Badge)
- **Visual change:** 2px focus ring appears around badge with 2px offset, using brand accent color
- **Trigger:** Keyboard navigation focuses on interactive badge button
- **Duration:** Persistent while focused
- **Tokens:** `focus.ring.color`, `focus.ring.width`, `focus.ring.offset`

### State: Overflow (99+)
- **Visual change:** Badge extends to pill shape, displays "99+" or "999+" text, slightly wider than numeric count
- **Trigger:** Count exceeds display threshold (99 or 999)
- **Duration:** Instant transition to pill shape
- **Tokens:** `badge.counter.overflow.width`, `badge.counter.overflow.text`

### State: Error (Failed Update)
- **Visual change:** Badge border changes to warning orange, slight shake animation, tooltip shows "Update failed"
- **Trigger:** Real-time count update fails to fetch from server
- **Duration:** 300ms shake animation, error state persists until retry succeeds
- **Tokens:** `badge.counter.error.border`, `badge.counter.error.shake`, `badge.counter.error.tooltip`

## 📐 Layout & Spacing

**Internal Spacing:**
- Circular badges (1-9): Text is perfectly centered with no padding
- Pill badges (10+): 2px (small), 4px (medium), or 6px (large) horizontal padding with centered text
- Minimum width equals height to maintain circular shape for single digits
- Overflow badges (99+): Additional 2px padding to accommodate "+" character

**External Spacing:**
- When overlaid on icon (top-right): positioned at -4px offset from icon edge (overlaps slightly)
- When overlaid on avatar (top-right): positioned at -6px offset from avatar edge
- When inline with text: 8px gap to adjacent text (`spacing.sm`)
- When on button (top-right corner): positioned at -8px top, -8px right from button edge
- Minimum clearance from container edge when not overlaid: 4px (`spacing.xxs`)

**Sizing Constraints:**
- Minimum size: 16×16px (small) for legibility
- Maximum numeric count displayed: 99 (shows "99+") or 999 (shows "999+") depending on context
- Circular shape maintained for counts 1-9 (height = width)
- Pill shape extends horizontally for counts 10+ while maintaining fixed height
- Maximum width for overflow: approximately 2.5× height (e.g., 50px for 20px height)

## ♿ Accessibility Requirements

**Contrast Ratios:**
- Desktop: Text to background must achieve 4.5:1 minimum (WCAG AA) for all variants
- Desktop: Primary (white on pink), Alert (white on red), Success (white on green) easily exceed 4.5:1
- Desktop: Warning variant (dark gray on amber) requires testing to ensure 4.5:1 minimum
- Mobile: Target 7:1 contrast ratio (WCAG AAA) by darkening background colors if needed
- Badge border (white) must achieve 3:1 against parent background when overlaid on colored surfaces

**Keyboard Navigation:**
- Tab: Moves focus to badge if interactive (clickable to view notifications)
- Enter/Space: Activates badge action (opens notification panel, navigates to detail view)
- If badge is part of button: Entire button is focusable, not badge separately
- Badge must have minimum 2px focus ring with sufficient contrast

**Screen Reader:**
- Required ARIA attributes: `role="status"`, `aria-live="polite"` for dynamic count updates
- Provide descriptive label: `aria-label="5 unread notifications"` not just "5"
- When count changes, announce full context: "Unread notifications increased to 7"
- If badge is interactive: `role="button"`, `aria-label="View 5 unread notifications"`
- Dot variant: `aria-label="New notifications available"` with `role="status"`
- For decorative badges (non-interactive): `aria-hidden="true"` with adjacent visible label

**Touch Targets:**
- Desktop: Badge alone may be small, but interactive area expanded to 32×32px minimum
- Mobile: Interactive touch target expanded to 48×48px minimum with transparent padding
- If badge is on button or icon: Entire parent element becomes touch target (minimum 48×48px)
- Ensure badge is not too small to perceive on mobile (minimum 16×16px visible size)

## 🎯 Usage Rules

### Mandatory Rules

1. **Always provide descriptive screen reader label:** Badge count alone is meaningless; include context ("5 unread messages" not "5")
2. **Show "99+" for counts above 99:** Exact large numbers are hard to read and lose meaning (use "99+" or "999+" threshold)
3. **Animate count increases sparingly:** Only animate for user-facing updates; bulk background updates should not trigger animations

### Best Practices

✅ **Do:**
- Position badge at top-right corner of parent element for consistent recognition
- Use alert (red) variant only for critical counts requiring immediate action
- Use primary (pink) variant for general notifications and updates
- Clear badge or reduce count when user views notifications (maintain accuracy)
- Use dot variant when specific count is unknown or not relevant
- Combine badge with tooltip on hover to show full count or description
- Animate badge appearance when new notifications arrive to draw attention
- Use neutral (gray) variant for non-urgent informational counts (applied filters)

❌ **Don't:**
- Don't show badge with count of zero → Remove badge entirely when count is 0
- Don't use multiple badge colors on same element → Pick one semantic meaning per badge
- Don't display exact counts above 999 → Use "999+" or switch to text description ("1.2K notifications")
- Don't animate every count change in real-time → Debounce updates to avoid distraction
- Don't use alert variant for non-urgent counts → Causes alert fatigue
- Don't position badge at bottom or left side of element → Breaks user expectation
- Don't make badge smaller than 16×16px → Becomes illegible
- Don't use badge for long textual labels → Use Label or Tag component instead

### Decision Matrix

| Scenario | Use This Variant | Reason |
|----------|------------------|--------|
| Unread message count in navigation | Primary (Sakura pink) | Important but not critical, draws attention without alarm |
| Error count or critical alert count | Alert (Red) with optional pulse | Demands immediate action and investigation |
| Completed task count | Success (Green) | Positive reinforcement for user progress |
| Pending approval count | Warning (Amber) | Requires attention but not urgently critical |
| Applied filter count | Neutral (Gray) | Informational, low priority, not actionable |
| New notification indicator (count unknown) | Dot (Pink or Red) | Simple presence indicator without specific quantity |
| Cart item count in e-commerce | Primary (Pink) or Neutral (Gray) | Noticeable but not alarming, informational |
| Count exceeds 99 | Overflow "99+" pill shape | Exact count loses meaning, threshold is sufficient |
| Interactive badge (clickable) | Any variant with hover/focus states | User can click to view details |
| Non-interactive badge (display only) | Any variant without hover states | Pure display, no interaction |

## 📱 Platform-Specific Adaptations

### Mobile (≤768px)
- **Size override:** Minimum badge size increases to 18×18px for visibility on small screens
- **Touch target:** Expand interactive area to 48×48px minimum with transparent padding
- **Layout changes:** Use dot variant more frequently to save space; show count on tap
- **Typography:** Use Body XSmall (10px) for small badges, Body Small (12px) for medium
- **Positioning:** Increase overlap offset to -6px on icons to ensure visibility at smaller sizes
- **Animation:** Reduce animation frequency to conserve battery; debounce updates to 1-second intervals

### Desktop (>768px)
- **Size override:** Use medium (20×20px) as default size for most contexts
- **Mouse interactions:** Show hover tooltip with full count and description after 500ms delay
- **Typography:** Use Body Small (12px) for medium badges, Body Medium (14px) for large
- **Animation:** Full animation effects allowed (scale, glow, pulse) for real-time updates
- **Context menu:** Right-click on interactive badge may open quick actions (clear all, mark as read)

### Dark Mode
- **Color shifts:** Increase saturation of Primary (pink), Alert (red), and Success (green) by 10% for visibility
- **Neutral variant:** Use lighter gray background (gray-700 instead of gray-200) with light text
- **Warning variant:** Adjust to darker amber background with white text for better contrast
- **Border adaptation:** Add subtle white border (1px) when badge is on dark-colored parent backgrounds
- **Shadow adjustment:** Increase shadow opacity from 0.1 to 0.3 for better depth perception
- **Text color:** Ensure all text colors maintain 4.5:1 contrast ratio against dark backgrounds

## 🏭 ERP-Specific Guidelines

### Dashboard - Notification Bell Icon
- **Variant:** Primary (pink) for counts 1-9, Alert (red) for counts 10+ with pulse animation
- **Size:** Medium (20×20px) overlaid on 32×32px bell icon
- **Placement:** Top-right corner of bell icon in header navigation bar, -6px offset
- **Quantity:** Single badge showing total unread notification count
- **Special notes:** Clicking badge opens notification dropdown; animate scale on new notification arrival; show "99+" for high counts

### Order List - Urgent Orders Tab
- **Variant:** Alert (red) for urgent order count, Warning (amber) for pending orders
- **Size:** Small (16×16px) inline with tab label text
- **Placement:** Right side of "Urgent" or "Pending" tab label with 6px gap
- **Quantity:** One badge per tab showing count of orders in that category
- **Special notes:** Auto-refresh every 30 seconds; pulse animation for urgent badge when count increases; clear badge when user views tab

### Floor Taskboard - Overdue Task Card
- **Variant:** Alert (red) for overdue count, Warning (amber) for due today
- **Size:** Medium (20×20px) at top-right corner of task queue card
- **Placement:** Top-right corner of supervisor's task card, -4px offset from card edge
- **Quantity:** One badge per card showing overdue or due-soon task count
- **Special notes:** Prominent positioning for supervisor visibility; click badge to filter card to show only overdue tasks; refresh on task status update

### Inventory Management - Low Stock Alerts
- **Variant:** Alert (red) for critical low stock (0-5 units), Warning (amber) for low stock warning (6-20 units)
- **Size:** Small (16×16px) on inventory navigation item
- **Placement:** Right side of "Inventory Warnings" navigation link
- **Quantity:** Single badge showing total count of low-stock items
- **Special notes:** Update in real-time as stock levels change; clicking navigates to inventory warnings page; show "99+" if many items

### Quality Control - Pending Inspections Dashboard
- **Variant:** Primary (pink) for pending inspections, Alert (red) for overdue inspections
- **Size:** Large (24×24px) on prominent dashboard card
- **Placement:** Top-right corner of "Pending Inspections" card header
- **Quantity:** One badge per card showing pending or overdue inspection count
- **Special notes:** Large size for high visibility; click to open inspection queue; animate on new inspection assignment; show separate badges for pending vs overdue

### Customer Service - Unassigned Tickets Queue
- **Variant:** Primary (pink) for unassigned count, Alert (red) for high-priority unassigned
- **Size:** Medium (20×20px) on support queue navigation item
- **Placement:** Right side of "Unassigned Tickets" navigation link
- **Quantity:** Single badge showing total unassigned ticket count
- **Special notes:** Real-time update as tickets are assigned; pulse animation for high-priority tickets; show breakdown on hover ("3 high priority, 7 normal"); clicking navigates to assignment interface

## 🔗 Related Components

**Often used together:**
- **Button:** Counter badge overlaid on button (e.g., notification button, cart button) to show counts
- **Icon:** Badge overlaid on icon to indicate pending items or alerts (bell icon, inbox icon)
- **Avatar:** Badge may appear on avatar to show unread message count from that user
- **Tab:** Badge inline with tab label to show count of items in that tab
- **Navigation Item:** Badge on navigation link to show pending actions in that section
- **Tooltip:** Hover tooltip provides full count and description when badge shows abbreviated count ("99+")

**Alternatives:**
- Use **Presence Badge** when showing user availability (online/offline/away) rather than counts
- Use **Status Badge** for textual status labels (pending, completed, failed) rather than numeric counts
- Use **Label/Tag** for categorical labels without numeric counts
- Use **Text** (plain) if count is very large (1000+) and deserves full display ("1,234 notifications")
- Use **Dot Indicator** (without count) when presence of items matters but not quantity

## 📊 Component Checklist

- [ ] Badge maintains circular shape for counts 1-9, extends to pill shape for 10+
- [ ] Typography uses Body XSmall (10px), Small (12px), or Medium (14px) depending on badge size
- [ ] All text colors achieve 4.5:1 contrast ratio against background (WCAG AA)
- [ ] Badge displays "99+" or "999+" for overflow counts (not exact large numbers)
- [ ] Badge removes completely when count reaches zero (300ms fade-out animation)
- [ ] Screen reader label includes descriptive context ("5 unread messages" not just "5")
- [ ] Touch targets meet minimum sizes (32×32px desktop, 48×48px mobile)
- [ ] Keyboard navigation works for interactive badges (focus ring, Enter/Space activation)
- [ ] Dynamic count updates use `aria-live="polite"` to announce changes
- [ ] Dark mode tokens applied with enhanced saturation and adjusted text colors
- [ ] Badge positioned at top-right corner of parent element (consistent positioning)
- [ ] Scale animation triggers on count increase (110% scale with glow effect)
- [ ] Subtle shrink animation triggers on count decrease (95% scale)
- [ ] Elastic scale-in animation (0% to 100%) triggers when badge first appears
- [ ] Alert variant uses red background and optional pulsing animation for critical counts
- [ ] Primary variant uses Sakura pink background for important but non-critical counts
- [ ] Neutral variant uses gray background for low-priority informational counts
- [ ] Dot variant (6-8px circle) available for presence indicator without specific count
- [ ] Hover state darkens background by 10% for interactive badges
- [ ] Component handles failed updates gracefully with error state and retry mechanism

---
*Counter Badge Specification | Framework-Agnostic | v1.0*