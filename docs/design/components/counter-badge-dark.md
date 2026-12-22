# Counter Badge (Dark Mode)
> Numerical notification indicator displaying counts, alerts, or unread items with compact circular or pill-shaped design - optimized for dark interfaces

## 🎯 Purpose & Usage

**What it is:** A small numerical badge that displays counts (1, 5, 99+) to indicate unread messages, pending notifications, cart items, or other quantifiable alerts, specifically optimized for dark backgrounds with enhanced contrast and visibility.

**When to use:**
- Display unread message counts in dark-themed messaging interfaces or notification centers
- Show cart item quantities in dark mode e-commerce navigation
- Indicate pending approval counts in dark mode workflow management systems
- Display alert counts on bell icons or notification buttons in dark interfaces
- Show badge counts on dark tab bars or navigation items to draw attention
- Indicate number of active filters, selections, or applied criteria in dark UI
- Display task counts on dark kanban cards or project boards

**When NOT to use:**
- For user availability or presence status → Use Presence Badge instead
- For task/process completion states → Use Status Badge instead
- For textual labels or categories → Use Label or Tag component instead
- When exact count exceeds 999 (use descriptive text instead: "1.2K notifications")
- For decorative purposes without meaningful count → Avoid using badges
- When space is too constrained to read numbers legibly → Consider icon indicator instead

**ERP Context:**
- **Dashboard (Dark):** Unread notification count on bell icon in dark header navigation
- **Order List (Dark):** Number of orders requiring urgent attention badge on "Urgent" filter tab
- **Floor Taskboard (Dark):** Count of overdue tasks displayed on supervisor's task queue card in night-shift mode
- **Inventory Management (Dark):** Low stock alert count on dark inventory warnings navigation item
- **Quality Control (Dark):** Number of pending inspections on dark QC dashboard card
- **Customer Service (Dark):** Unassigned ticket count on dark support queue badge

## 🎨 Visual Properties

### Appearance Variants

#### Default (Neutral)
- **Visual description:** Dark gray background (gray-700) with light gray text, circular or pill-shaped depending on digit count
- **Purpose:** General-purpose count display for non-urgent information (applied filters, selections) on dark backgrounds
- **Token names:** `badge.counter.neutral.background.dark` (gray-700), `badge.counter.neutral.text.dark` (gray-200), `badge.counter.border.dark`
- **Priority level:** Low - Informational, non-urgent counts with neutral visibility

#### Primary (Brand)
- **Visual description:** Enhanced Sakura pink background (+10% saturation) with white text, circular or pill-shaped
- **Purpose:** Important counts that deserve attention but aren't critical (new messages, activity updates)
- **Token names:** `badge.counter.primary.background.dark` (enhanced Sakura pink), `badge.counter.primary.text.dark` (white), `badge.counter.shadow.dark`
- **Priority level:** Medium-High - Noticeable with strong contrast on dark backgrounds

#### Alert (Red)
- **Visual description:** Bright error red background (+10% saturation) with white text, circular or pill-shaped with optional pulsing animation
- **Purpose:** Critical counts requiring immediate action (errors, urgent tasks, high-priority alerts)
- **Token names:** `badge.counter.alert.background.dark` (enhanced error red), `badge.counter.alert.text.dark` (white), `badge.counter.alert.shadow.dark`
- **Priority level:** Critical - Demands immediate user attention with maximum contrast

#### Success (Green)
- **Visual description:** Enhanced success green background (+10% saturation) with white text, circular or pill-shaped
- **Purpose:** Positive counts (completed items, achievements, approvals granted)
- **Token names:** `badge.counter.success.background.dark` (enhanced success green), `badge.counter.success.text.dark` (white), `badge.counter.shadow.dark`
- **Priority level:** Medium - Positive reinforcement without urgency, visible on dark surfaces

#### Warning (Amber)
- **Visual description:** Enhanced amber/orange background (+10% saturation) with white text (not dark text as in light mode), circular or pill-shaped
- **Purpose:** Cautionary counts (pending reviews, items requiring attention soon)
- **Token names:** `badge.counter.warning.background.dark` (enhanced warning amber), `badge.counter.warning.text.dark` (white), `badge.counter.shadow.dark`
- **Priority level:** Medium - Requires attention but not immediately critical, adjusted for dark mode readability

#### Dot (Empty Badge)
- **Visual description:** Small colored dot without number (6×6px or 8×8px), solid fill with enhanced saturation
- **Purpose:** Indicates presence of new items without specific count ("You have notifications")
- **Token names:** `badge.counter.dot.background.dark` (enhanced Sakura pink or red), `badge.counter.dot.border.dark`
- **Priority level:** Medium - Draws attention without specific quantity, visible on dark backgrounds

### Size Options

#### Dot (6×6px)
- **Dimensions:** 6×6px circular dot
- **Typography:** No text (indicator only)
- **Border:** Optional 1px dark gray border for contrast on very dark backgrounds
- **Padding:** N/A (solid dot)
- **Use case:** Minimal indicator for "new" status without specific count, dark mode mobile bottom navigation

#### Small (16×16px circle, 18×16px+ pill)
- **Dimensions:** 16px diameter circle for 1-9 count, extends to pill shape for 10+
- **Typography:** Body XSmall (10px), 600 weight, 16px line-height
- **Border:** None (unless on very light elements)
- **Padding:** 2px horizontal (pill shape only), maintains 16px height
- **Shadow:** Enhanced 0 2px 4px rgba(0,0,0,0.5)
- **Use case:** Icon overlays, compact dark navigation, mobile dark interfaces

#### Medium (20×20px circle, 24×20px+ pill)
- **Dimensions:** 20px diameter circle for 1-9 count, extends to pill shape for 10+
- **Typography:** Body Small (12px), 600 weight, 20px line-height
- **Border:** None (unless on very light elements)
- **Padding:** 4px horizontal (pill shape only), maintains 20px height
- **Shadow:** Enhanced 0 2px 5px rgba(0,0,0,0.6)
- **Use case:** Standard dark desktop navigation, button badges, default size for most dark contexts

#### Large (24×24px circle, 32×24px+ pill)
- **Dimensions:** 24px diameter circle for 1-9 count, extends to pill shape for 10+
- **Typography:** Body Medium (14px), 600 weight, 24px line-height
- **Border:** None (unless on very light elements)
- **Padding:** 6px horizontal (pill shape only), maintains 24px height
- **Shadow:** Enhanced 0 3px 6px rgba(0,0,0,0.7)
- **Use case:** Prominent dark dashboard cards, accessibility-enhanced dark interfaces, large touch targets

### Color Tokens

| Element | Light Mode Token | Dark Mode Token | Description |
|---------|------------------|-----------------|-------------|
| Neutral background | `badge.counter.neutral.background` | `badge.counter.neutral.background.dark` | Gray-700 (#374151) for non-urgent counts |
| Neutral text | `badge.counter.neutral.text` | `badge.counter.neutral.text.dark` | Gray-200 (#E5E7EB) for readability |
| Primary background | `badge.counter.primary.background` | `badge.counter.primary.background.dark` | Enhanced Sakura pink (#C94870) for important counts |
| Primary text | `badge.counter.primary.text` | `badge.counter.primary.text.dark` | White (#FFFFFF) for high contrast |
| Alert background | `badge.counter.alert.background` | `badge.counter.alert.background.dark` | Enhanced error red (#EF4444) for critical counts |
| Alert text | `badge.counter.alert.text` | `badge.counter.alert.text.dark` | White (#FFFFFF) for maximum contrast |
| Success background | `badge.counter.success.background` | `badge.counter.success.background.dark` | Enhanced success green (#10B981) for positive counts |
| Success text | `badge.counter.success.text` | `badge.counter.success.text.dark` | White (#FFFFFF) for high contrast |
| Warning background | `badge.counter.warning.background` | `badge.counter.warning.background.dark` | Enhanced warning amber (#F59E0B) for cautionary counts |
| Warning text | `badge.counter.warning.text` | `badge.counter.warning.text.dark` | White (#FFFFFF) instead of dark gray for dark mode readability |
| Dot background | `badge.counter.dot.background` | `badge.counter.dot.background.dark` | Enhanced Sakura pink or red for indicator dot |
| Dot border | `badge.counter.dot.border` | `badge.counter.dot.border.dark` | Optional dark gray outline for very dark backgrounds |
| Shadow | `badge.counter.shadow` | `badge.counter.shadow.dark` | Enhanced depth (0.5-0.7 opacity) for prominence on dark surfaces |
| Border (overlay) | `badge.counter.border` | `badge.counter.border.dark` | Dark gray stroke when on light-colored elements in dark UI |

## 🔄 States & Behaviors

### State: Default (Static)
- **Visual change:** Badge displays with enhanced saturation solid background color, centered white text, and stronger shadow
- **Trigger:** Initial render with count value
- **Duration:** Persistent until count changes
- **Tokens:** Variant-specific dark background and text tokens, `badge.counter.shadow.dark`

### State: Updating (Count Increase)
- **Visual change:** Badge scales to 110% and back to 100% over 200ms, brief glow effect appears with enhanced visibility
- **Trigger:** Count value increases (new notification arrives)
- **Duration:** 200ms scale animation + 400ms glow fade-out
- **Tokens:** `badge.counter.update.scale`, `badge.counter.update.glow.dark`, `badge.counter.transition.duration`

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
- **Visual change:** Badge scales from 0% to 100% with elastic ease over 300ms, appears at target position with glow
- **Trigger:** Badge appears for first time (count goes from 0 to 1+)
- **Duration:** 300ms elastic scale-in animation
- **Tokens:** `badge.counter.appear.scale`, `badge.counter.appear.duration`, `badge.counter.appear.easing`, `badge.counter.appear.glow.dark`

### State: Pulsing (Alert Variant)
- **Visual change:** Badge subtly pulses scale between 100% and 105% every 1.5 seconds with enhanced glow effect
- **Trigger:** Optional animation for alert variant to draw urgent attention in dark mode
- **Duration:** 1.5-second infinite loop with ease-in-out timing
- **Tokens:** `badge.counter.pulse.scale.min`, `badge.counter.pulse.scale.max`, `badge.counter.pulse.duration`, `badge.counter.pulse.glow.dark`

### State: Hover (Interactive Badge)
- **Visual change:** Background lightens by 10%, cursor changes to pointer, tooltip may appear with full count in dark style
- **Trigger:** Mouse cursor enters badge area on interactive badge (clickable to view details)
- **Duration:** 150ms color transition
- **Tokens:** `badge.counter.hover.background.dark`, `badge.counter.hover.transition`

### State: Pressed (Interactive Badge)
- **Visual change:** Badge scales down to 95% with 100ms ease-out, slight glow intensifies
- **Trigger:** Mouse down or touch start on clickable badge
- **Duration:** 100ms press animation
- **Tokens:** `badge.counter.pressed.scale`, `badge.counter.pressed.duration`, `badge.counter.pressed.glow.dark`

### State: Focus (Interactive Badge)
- **Visual change:** 2px focus ring appears around badge with 2px offset, using bright brand accent color for visibility
- **Trigger:** Keyboard navigation focuses on interactive badge button
- **Duration:** Persistent while focused
- **Tokens:** `focus.ring.color.dark`, `focus.ring.width`, `focus.ring.offset`

### State: Overflow (99+)
- **Visual change:** Badge extends to pill shape, displays "99+" or "999+" text, slightly wider than numeric count
- **Trigger:** Count exceeds display threshold (99 or 999)
- **Duration:** Instant transition to pill shape
- **Tokens:** `badge.counter.overflow.width`, `badge.counter.overflow.text.dark`

### State: Error (Failed Update)
- **Visual change:** Badge border changes to warning orange, slight shake animation, dark-styled tooltip shows "Update failed"
- **Trigger:** Real-time count update fails to fetch from server
- **Duration:** 300ms shake animation, error state persists until retry succeeds
- **Tokens:** `badge.counter.error.border.dark`, `badge.counter.error.shake`, `badge.counter.error.tooltip.dark`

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
- Minimum size: 16×16px (small) for legibility even in dark mode
- Maximum numeric count displayed: 99 (shows "99+") or 999 (shows "999+") depending on context
- Circular shape maintained for counts 1-9 (height = width)
- Pill shape extends horizontally for counts 10+ while maintaining fixed height
- Maximum width for overflow: approximately 2.5× height (e.g., 50px for 20px height)

## ♿ Accessibility Requirements

**Contrast Ratios:**
- Desktop: Text to background must achieve 4.5:1 minimum (WCAG AA) for all dark mode variants
- Desktop: Primary (white on enhanced pink), Alert (white on enhanced red), Success (white on enhanced green) easily exceed 4.5:1
- Desktop: Warning variant now uses white text on enhanced amber (not dark on amber) to ensure 4.5:1+ contrast
- Desktop: Neutral variant (light gray on dark gray) tested to ensure 4.5:1 minimum
- Mobile: Target 7:1 contrast ratio (WCAG AAA) by enhancing background colors by 15% if needed
- Badge border (dark gray) must achieve 3:1 against parent background when overlaid on light-colored surfaces in dark UI

**Keyboard Navigation:**
- Tab: Moves focus to badge if interactive (clickable to view notifications)
- Enter/Space: Activates badge action (opens notification panel, navigates to detail view)
- If badge is part of button: Entire button is focusable, not badge separately
- Badge must have minimum 2px focus ring with bright accent color for visibility on dark backgrounds

**Screen Reader:**
- Required ARIA attributes: `role="status"`, `aria-live="polite"` for dynamic count updates
- Provide descriptive label: `aria-label="5 unread notifications"` not just "5"
- When count changes, announce full context: "Unread notifications increased to 7"
- If badge is interactive: `role="button"`, `aria-label="View 5 unread notifications"`
- Dot variant: `aria-label="New notifications available"` with `role="status"`
- For decorative badges (non-interactive): `aria-hidden="true"` with adjacent visible label
- Dark mode does not change screen reader behavior

**Touch Targets:**
- Desktop: Badge alone may be small, but interactive area expanded to 32×32px minimum
- Mobile: Interactive touch target expanded to 48×48px minimum with transparent padding
- If badge is on button or icon: Entire parent element becomes touch target (minimum 48×48px)
- Ensure badge is not too small to perceive on mobile (minimum 16×16px visible size with enhanced shadows)

## 🎯 Usage Rules

### Mandatory Rules

1. **Enhance color saturation by 10% minimum:** Dark mode requires increased color vibrancy to maintain visual prominence against dark backgrounds
2. **Use white text for all colored badges:** Warning variant must use white text in dark mode (not dark gray as in light mode) for sufficient contrast
3. **Increase shadow opacity:** Shadows must be 2-3× stronger (0.5-0.7 opacity) than light mode to create depth perception on dark surfaces

### Best Practices

✅ **Do:**
- Position badge at top-right corner of parent element for consistent recognition across light and dark modes
- Use alert (enhanced red) variant only for critical counts requiring immediate action
- Use primary (enhanced pink) variant for general notifications and updates
- Clear badge or reduce count when user views notifications (maintain accuracy)
- Use dot variant when specific count is unknown or not relevant
- Combine badge with dark-styled tooltip on hover to show full count or description
- Animate badge appearance with glow effect when new notifications arrive to draw attention
- Use neutral (dark gray) variant for non-urgent informational counts (applied filters)
- Enhance glow effects in dark mode for better visibility during animations

❌ **Don't:**
- Don't show badge with count of zero → Remove badge entirely when count is 0
- Don't use the same color saturation as light mode → Increase saturation by 10% for visibility
- Don't use dark text on colored backgrounds in dark mode → Use white text consistently
- Don't reduce shadow strength in dark mode → Increase shadow opacity for depth
- Don't display exact counts above 999 → Use "999+" or switch to text description
- Don't animate every count change in real-time → Debounce updates to avoid distraction
- Don't use alert variant for non-urgent counts → Causes alert fatigue
- Don't position badge at bottom or left side of element → Breaks user expectation
- Don't make badge smaller than 16×16px → Becomes illegible even with enhanced contrast

### Decision Matrix

| Scenario | Use This Variant | Reason |
|----------|------------------|--------|
| Unread message count in dark navigation | Primary (enhanced Sakura pink) | Important but not critical, draws attention with strong contrast |
| Error count or critical alert count (dark) | Alert (enhanced Red) with pulse | Demands immediate action with maximum visibility |
| Completed task count (dark mode) | Success (enhanced Green) | Positive reinforcement visible on dark surfaces |
| Pending approval count (dark mode) | Warning (enhanced Amber with white text) | Requires attention with improved dark mode contrast |
| Applied filter count (dark mode) | Neutral (dark gray with light text) | Informational, low priority, not actionable |
| New notification indicator (count unknown, dark) | Dot (enhanced Pink or Red) | Simple presence indicator without specific quantity |
| Cart item count in dark e-commerce | Primary (enhanced Pink) or Neutral | Noticeable but not alarming, informational |
| Count exceeds 99 (dark mode) | Overflow "99+" pill shape | Exact count loses meaning, threshold is sufficient |
| Interactive badge in dark mode | Any variant with hover/focus states | User can click to view details, needs bright focus ring |
| Non-interactive badge (display only, dark) | Any variant without hover states | Pure display, no interaction |

## 📱 Platform-Specific Adaptations

### Mobile (≤768px)
- **Size override:** Minimum badge size increases to 18×18px for visibility on small screens
- **Touch target:** Expand interactive area to 48×48px minimum with transparent padding
- **Layout changes:** Use dot variant more frequently to save space; show count on tap
- **Typography:** Use Body XSmall (10px) for small badges, Body Small (12px) for medium
- **Positioning:** Increase overlap offset to -6px on icons to ensure visibility at smaller sizes
- **Animation:** Reduce animation frequency to conserve battery; debounce updates to 1-second intervals
- **Shadow:** Stronger shadow (opacity 0.6) for better depth perception on mobile dark interfaces

### Desktop (>768px)
- **Size override:** Use medium (20×20px) as default size for most contexts
- **Mouse interactions:** Show dark-styled hover tooltip with full count and description after 500ms delay
- **Typography:** Use Body Small (12px) for medium badges, Body Medium (14px) for large
- **Animation:** Full animation effects with enhanced glow allowed (scale, glow, pulse) for real-time updates
- **Context menu:** Right-click on interactive badge may open quick actions (clear all, mark as read)

### Dark Mode (Primary Documentation)
- **Color shifts:** Increase saturation of Primary (pink), Alert (red), Success (green), and Warning (amber) by 10% for visibility
- **Text adaptation:** Use white text for all colored badge variants (including warning) to ensure 4.5:1+ contrast
- **Neutral variant:** Use dark gray background (gray-700) with light gray text (gray-200) for readability
- **Shadow adjustment:** Increase shadow opacity from 0.1-0.15 (light mode) to 0.5-0.7 (dark mode) for better depth perception
- **Glow effects:** Add subtle outer glow (2-3px spread) to alert and primary states during animations for enhanced prominence
- **Border adaptation:** Add subtle dark gray border (1px) when badge is on unusually light-colored parent backgrounds in dark UI

## 🏭 ERP-Specific Guidelines

### Dashboard (Dark) - Notification Bell Icon
- **Variant:** Primary (enhanced pink) for counts 1-9, Alert (enhanced red) for counts 10+ with pulse and glow
- **Size:** Medium (20×20px) overlaid on 32×32px bell icon
- **Placement:** Top-right corner of bell icon in dark header navigation bar, -6px offset
- **Quantity:** Single badge showing total unread notification count
- **Special notes:** Clicking badge opens dark-themed notification dropdown; animate scale with glow on new notification arrival; show "99+" for high counts

### Order List (Dark) - Urgent Orders Tab
- **Variant:** Alert (enhanced red) for urgent order count, Warning (enhanced amber with white text) for pending orders
- **Size:** Small (16×16px) inline with tab label text
- **Placement:** Right side of "Urgent" or "Pending" tab label with 6px gap
- **Quantity:** One badge per tab showing count of orders in that category
- **Special notes:** Auto-refresh every 30 seconds; pulse animation with glow for urgent badge when count increases; clear badge when user views tab

### Floor Taskboard (Dark) - Overdue Task Card
- **Variant:** Alert (enhanced red) for overdue count, Warning (enhanced amber with white text) for due today
- **Size:** Medium (20×20px) at top-right corner of task queue card with enhanced shadow
- **Placement:** Top-right corner of supervisor's task card, -4px offset from card edge
- **Quantity:** One badge per card showing overdue or due-soon task count
- **Special notes:** Prominent positioning for night-shift supervisor visibility; click badge to filter card to show only overdue tasks; refresh on task status update; use strong glow effect

### Inventory Management (Dark) - Low Stock Alerts
- **Variant:** Alert (enhanced red) for critical low stock (0-5 units), Warning (enhanced amber with white text) for low stock warning (6-20 units)
- **Size:** Small (16×16px) on inventory navigation item with enhanced shadow
- **Placement:** Right side of "Inventory Warnings" navigation link
- **Quantity:** Single badge showing total count of low-stock items
- **Special notes:** Update in real-time as stock levels change; clicking navigates to dark inventory warnings page; show "99+" if many items; use enhanced colors for visibility

### Quality Control (Dark) - Pending Inspections Dashboard
- **Variant:** Primary (enhanced pink) for pending inspections, Alert (enhanced red) for overdue inspections
- **Size:** Large (24×24px) on prominent dark dashboard card with strong shadow
- **Placement:** Top-right corner of "Pending Inspections" card header
- **Quantity:** One badge per card showing pending or overdue inspection count
- **Special notes:** Large size for high visibility in dark interface; click to open inspection queue; animate with glow on new inspection assignment; show separate badges for pending vs overdue

### Customer Service (Dark) - Unassigned Tickets Queue
- **Variant:** Primary (enhanced pink) for unassigned count, Alert (enhanced red) for high-priority unassigned
- **Size:** Medium (20×20px) on support queue navigation item with enhanced shadow
- **Placement:** Right side of "Unassigned Tickets" navigation link
- **Quantity:** Single badge showing total unassigned ticket count
- **Special notes:** Real-time update as tickets are assigned; pulse animation with glow for high-priority tickets; show breakdown on dark hover tooltip ("3 high priority, 7 normal"); clicking navigates to assignment interface

## 🔗 Related Components

**Often used together:**
- **Button (Dark):** Counter badge overlaid on dark button (e.g., notification button, cart button) to show counts
- **Icon (Dark):** Badge overlaid on icon to indicate pending items or alerts (bell icon, inbox icon)
- **Avatar (Dark):** Badge may appear on avatar to show unread message count from that user
- **Tab (Dark):** Badge inline with tab label to show count of items in that tab
- **Navigation Item (Dark):** Badge on dark navigation link to show pending actions in that section
- **Tooltip (Dark):** Dark-styled hover tooltip provides full count and description when badge shows abbreviated count ("99+")

**Alternatives:**
- Use **Presence Badge (Dark)** when showing user availability (online/offline/away) rather than counts
- Use **Status Badge (Dark)** for textual status labels (pending, completed, failed) rather than numeric counts
- Use **Label/Tag (Dark)** for categorical labels without numeric counts
- Use **Text (Dark)** (plain) if count is very large (1000+) and deserves full display ("1,234 notifications")
- Use **Dot Indicator (Dark)** (without count) when presence of items matters but not quantity

## 📊 Component Checklist

- [ ] Badge maintains circular shape for counts 1-9, extends to pill shape for 10+
- [ ] Typography uses Body XSmall (10px), Small (12px), or Medium (14px) depending on badge size
- [ ] All text colors achieve 4.5:1 contrast ratio against background (WCAG AA) in dark mode
- [ ] All colored badges use white text (including warning variant) for sufficient contrast
- [ ] All background colors have enhanced saturation (+10%) compared to light mode
- [ ] Badge displays "99+" or "999+" for overflow counts (not exact large numbers)
- [ ] Badge removes completely when count reaches zero (300ms fade-out animation)
- [ ] Screen reader label includes descriptive context ("5 unread messages" not just "5")
- [ ] Touch targets meet minimum sizes (32×32px desktop, 48×48px mobile)
- [ ] Keyboard navigation works with bright focus ring visible on dark backgrounds
- [ ] Dynamic count updates use `aria-live="polite"` to announce changes
- [ ] Dark mode tokens applied with enhanced saturation and white text colors
- [ ] Shadow opacity is enhanced (0.5-0.7) compared to light mode (0.1-0.15)
- [ ] Badge positioned at top-right corner of parent element (consistent positioning)
- [ ] Scale animation with glow effect triggers on count increase (110% scale)
- [ ] Subtle shrink animation triggers on count decrease (95% scale)
- [ ] Elastic scale-in animation with glow (0% to 100%) triggers when badge first appears
- [ ] Alert variant uses enhanced red background and optional pulsing animation with glow for critical counts
- [ ] Primary variant uses enhanced Sakura pink background for important but non-critical counts
- [ ] Neutral variant uses dark gray background with light gray text for low-priority informational counts
- [ ] Dot variant (6-8px circle) available with enhanced saturation for presence indicator without specific count
- [ ] Hover state lightens background by 10% for interactive badges (not darkens as in light mode)
- [ ] Component handles failed updates gracefully with error state, dark-styled tooltip, and retry mechanism

---
*Counter Badge (Dark Mode) Specification | Framework-Agnostic | v1.0*