# Drawer (Dark Mode)
> Side panel overlay that slides in from screen edges to display contextual content, settings, or navigation without leaving current page - optimized for dark interfaces

## 🎯 Purpose & Usage

**What it is:** A container component that slides in from the left, right, or bottom edge of the screen, overlaying or pushing aside the main content to provide additional information, actions, navigation, or detailed views while maintaining context of the underlying page, specifically optimized for dark backgrounds with enhanced contrast and depth.

**When to use:**
- Display detailed information about a selected item in dark interfaces without navigating away (order details, product specs)
- Show contextual actions or editing forms related to current page content in dark mode
- Provide filtering and advanced search controls in dark UI without cluttering main interface
- Present navigation menus on mobile devices or responsive dark layouts
- Display multi-step workflows or wizards that need persistent context in dark mode
- Show help documentation or settings panels alongside dark main content
- Create split-view dark interfaces for data entry or comparison tasks

**When NOT to use:**
- For critical alerts or confirmations → Use Modal Dialog instead
- For brief messages or notifications → Use Toast or Message Bar instead
- For simple tooltips or contextual help → Use Popover or Tooltip instead
- When content requires full-screen focus → Use full page or Modal instead
- For small amounts of information → Use Popover instead
- When drawer would cover critical information user needs to reference → Consider inline expansion

**ERP Context:**
- **Dashboard (Dark):** Right drawer for notification details when clicking bell icon in dark header
- **Order List (Dark):** Right drawer showing full order details, timeline, and actions in dark theme
- **Floor Taskboard (Dark):** Right drawer displaying task details, assignments, and history for night-shift mode
- **Inventory Management (Dark):** Bottom drawer (mobile) or right drawer (desktop) for bulk edit operations in dark mode
- **Quality Control (Dark):** Right drawer showing inspection checklist, photos, and notes in dark interface
- **Customer Service (Dark):** Right drawer displaying customer history, related tickets, and contact information in dark theme

## 🎨 Visual Properties

### Appearance Variants

#### Overlay Mode
- **Visual description:** Drawer slides over main content with darker semi-transparent backdrop (scrim), content beneath is dimmed and less visible
- **Purpose:** Temporary contextual information or actions that require focus without permanently changing layout
- **Token names:** `drawer.overlay.background.dark`, `drawer.scrim.background.dark` (rgba(0,0,0,0.7)), `drawer.overlay.shadow.dark`
- **Priority level:** High - Standard mode for most dark UI use cases requiring temporary focus

#### Inline Mode (Push)
- **Visual description:** Drawer slides in while pushing main content aside, no backdrop, both drawer and dark content visible simultaneously with dark border
- **Purpose:** Persistent side-by-side viewing when users need to reference both drawer and main content
- **Token names:** `drawer.inline.background.dark`, `drawer.inline.border.dark`
- **Priority level:** Medium - Specialized mode for multi-view workflows in dark mode

#### Modal Mode (Blocking)
- **Visual description:** Drawer slides over content with very dark backdrop, disables all interaction with content beneath
- **Purpose:** Blocking workflows requiring completion before returning to main content (multi-step forms)
- **Token names:** `drawer.modal.background.dark`, `drawer.modal.scrim.background.dark` (rgba(0,0,0,0.8)), `drawer.modal.shadow.dark`
- **Priority level:** Medium - For workflows requiring focused completion in dark environment

#### Persistent Mode
- **Visual description:** Drawer is always visible, integrated into dark layout, no backdrop, resizable with visible drag handle
- **Purpose:** Permanent navigation or tool panels that remain visible across page navigation
- **Token names:** `drawer.persistent.background.dark`, `drawer.persistent.border.dark`, `drawer.persistent.handle.dark`
- **Priority level:** Low - Specialized for application-level navigation in dark mode

### Size Options

#### Small (320px width / 40% height)
- **Width (left/right):** 320px fixed width
- **Height (bottom):** 40% of viewport height
- **Content padding:** 16px all sides
- **Header height:** 56px with 16px padding
- **Shadow:** Enhanced 0 8px 24px rgba(0,0,0,0.6)
- **Use case:** Quick actions, brief details, mobile navigation menus, compact forms in dark mode

#### Medium (480px width / 60% height)
- **Width (left/right):** 480px fixed width
- **Height (bottom):** 60% of viewport height
- **Content padding:** 24px all sides
- **Header height:** 64px with 20px padding
- **Shadow:** Enhanced 0 12px 32px rgba(0,0,0,0.7)
- **Use case:** Standard detail views, filtering panels, settings forms, default size for most dark scenarios

#### Large (640px width / 80% height)
- **Width (left/right):** 640px fixed width
- **Height (bottom):** 80% of viewport height
- **Content padding:** 32px all sides
- **Header height:** 72px with 24px padding
- **Shadow:** Enhanced 0 16px 40px rgba(0,0,0,0.8)
- **Use case:** Comprehensive detail views, multi-section forms, complex workflows, documentation panels in dark mode

#### Full (100% width/height on mobile, 80% max on desktop)
- **Width (left/right):** 100% on mobile, 80% max (960px) on desktop
- **Height (bottom):** 100% on mobile, 90% max on desktop
- **Content padding:** 24px mobile, 32px desktop
- **Header height:** 64px mobile, 72px desktop
- **Shadow:** Enhanced 0 20px 48px rgba(0,0,0,0.9)
- **Use case:** Mobile-first dark designs, immersive detail views, full editing interfaces

### Color Tokens

| Element | Light Mode Token | Dark Mode Token | Description |
|---------|------------------|-----------------|-------------|
| Background | `drawer.background` | `drawer.background.dark` | Dark gray (#111827, gray-900) for drawer content area |
| Scrim/backdrop | `drawer.scrim.background` | `drawer.scrim.background.dark` | Darker semi-transparent black overlay (0.7-0.8 opacity) |
| Border (inline mode) | `drawer.border` | `drawer.border.dark` | Dark gray (#374151, gray-700) separator in push mode |
| Header background | `drawer.header.background` | `drawer.header.background.dark` | Slightly lighter gray (#1F2937, gray-800) for subtle separation |
| Header text | `drawer.header.text` | `drawer.header.text.dark` | Light gray (#F3F4F6, gray-100) for title text |
| Header border | `drawer.header.border` | `drawer.header.border.dark` | Dark gray (#374151, gray-700) bottom border |
| Close button background | `drawer.close.background` | `drawer.close.background.dark` | Transparent, gray-800 on hover |
| Close button icon | `drawer.close.icon` | `drawer.close.icon.dark` | Light gray (#9CA3AF, gray-400) for X icon |
| Footer background | `drawer.footer.background` | `drawer.footer.background.dark` | Slightly lighter gray (#1F2937, gray-800) for subtle separation |
| Footer border | `drawer.footer.border` | `drawer.footer.border.dark` | Dark gray (#374151, gray-700) top border |
| Shadow | `drawer.shadow` | `drawer.shadow.dark` | Stronger shadow (0.6-0.9 opacity) for depth on dark backgrounds |
| Resize handle | `drawer.handle.background` | `drawer.handle.background.dark` | Dark gray (#4B5563, gray-600) draggable border |
| Resize handle (hover) | `drawer.handle.hover` | `drawer.handle.hover.dark` | Medium gray (#6B7280, gray-500) on hover |

## 🔄 States & Behaviors

### State: Closed (Hidden)
- **Visual change:** Drawer is completely off-screen at appropriate edge, no backdrop visible
- **Trigger:** Initial state before opening, or after close animation completes
- **Duration:** N/A - instant (not visible)
- **Tokens:** N/A (drawer not rendered or display: none)

### State: Opening
- **Visual change:** Darker backdrop fades in (0 to 0.7 opacity) over 200ms, drawer slides in from edge over 300ms with ease-out
- **Trigger:** User clicks trigger button, selects list item, or programmatic open action
- **Duration:** 300ms slide animation + 200ms backdrop fade (overlapping)
- **Tokens:** `drawer.animation.duration`, `drawer.animation.easing`, `drawer.scrim.animation.duration`

### State: Open (Active)
- **Visual change:** Drawer fully visible at target position with dark background, backdrop at full opacity, content scrollable with light text
- **Trigger:** Opening animation completes
- **Duration:** Persistent until user closes drawer
- **Tokens:** Dark mode background, border, shadow tokens

### State: Closing
- **Visual change:** Drawer slides out to edge over 250ms with ease-in, darker backdrop fades out (0.7 to 0 opacity) over 200ms
- **Trigger:** User clicks close button, clicks backdrop, presses Escape, or programmatic close
- **Duration:** 250ms slide animation + 200ms backdrop fade (overlapping)
- **Tokens:** `drawer.animation.duration.close`, `drawer.animation.easing.close`, `drawer.scrim.animation.duration`

### State: Resizing (Persistent Mode)
- **Visual change:** Resize handle shows hover state (lighter gray), cursor changes to resize (↔ or ↕), drawer width/height updates in real-time
- **Trigger:** User hovers over resize handle and drags to new size
- **Duration:** Persistent while dragging, no animation (follows mouse)
- **Tokens:** `drawer.handle.hover.dark`, `drawer.resize.cursor`, `drawer.resize.min`, `drawer.resize.max`

### State: Content Loading
- **Visual change:** Drawer is open with dark background, content area shows dark skeleton loading placeholders or spinner, header remains visible
- **Trigger:** Drawer opens but content data is still being fetched
- **Duration:** Repeating animation until data loads, timeout after 10 seconds to error state
- **Tokens:** `drawer.loading.skeleton.dark`, `drawer.loading.spinner.dark`

### State: Content Error
- **Visual change:** Drawer shows error message with icon in light text, optional retry button, header and close button remain functional
- **Trigger:** Content fetch fails or error occurs during drawer operation
- **Duration:** Persistent until user closes drawer or retries successfully
- **Tokens:** `drawer.error.background.dark`, `drawer.error.text.dark`, `drawer.error.icon.dark`

### State: Scrolling Content
- **Visual change:** Content area scrolls independently, header remains fixed at top, footer fixed at bottom, enhanced scroll shadows appear at top/bottom edges
- **Trigger:** Content height exceeds drawer height, user scrolls content
- **Duration:** Persistent while content is scrollable
- **Tokens:** `drawer.scroll.shadow.top.dark`, `drawer.scroll.shadow.bottom.dark`

### State: Focus Trap (Modal Mode)
- **Visual change:** Tab key cycles focus only within drawer (header, content, footer), backdrop prevents clicks on main content, bright focus rings on dark background
- **Trigger:** Drawer opens in modal mode
- **Duration:** Persistent while drawer is open in modal mode
- **Tokens:** `focus.ring.color.dark` for focused elements within drawer

### State: Transitioning Layout (Inline Mode)
- **Visual change:** Main dark content width/height animates smoothly as drawer pushes it aside, text reflows
- **Trigger:** Drawer opens or closes in inline/push mode
- **Duration:** 300ms synchronized with drawer slide animation
- **Tokens:** `drawer.content.transition.duration`, `drawer.content.transition.easing`

## 📐 Layout & Spacing

**Internal Spacing:**
- Header padding: 16px (small), 20px (medium), 24px (large) all sides
- Content padding: 16px (small), 24px (medium), 32px (large) all sides
- Footer padding: 16px (small), 20px (medium), 24px (large) all sides
- Gap between header and content: 0px (header border serves as separator)
- Gap between content and footer: 0px (footer border serves as separator)
- Close button: 32×32px clickable area, 16×16px icon, positioned 12px from top-right corner

**External Spacing:**
- Distance from screen edge: 0px (drawer is flush with edge)
- Scrim/backdrop: Covers entire viewport behind drawer
- Z-index: Drawer at 1000, scrim at 999, main content at base
- Safe area padding: Respect mobile notches and system UI (top: env(safe-area-inset-top))

**Sizing Constraints:**
- Minimum width (left/right): 280px to ensure usability
- Maximum width (left/right): 90% of viewport width, never exceed 960px on desktop
- Minimum height (bottom): 200px to ensure usability
- Maximum height (bottom): 95% of viewport height
- Content area: Min-height 100px, scrollable if content exceeds drawer height
- Resizable range (persistent mode): 240px to 60% of viewport width

## ♿ Accessibility Requirements

**Contrast Ratios:**
- Desktop: Header and footer text (light gray #F3F4F6) to dark background must achieve 4.5:1 minimum (WCAG AA)
- Desktop: Close button icon (light gray #9CA3AF) to dark background must achieve 4.5:1 minimum
- Mobile: Target 7:1 contrast ratio (WCAG AAA) for all text elements by lightening text colors
- Scrim/backdrop: Darker semi-transparent overlay does not require contrast ratio (decorative)
- Focus rings: Bright accent color must achieve 3:1 contrast against dark backgrounds

**Keyboard Navigation:**
- Tab: Cycles through focusable elements within drawer (focus trap in modal mode)
- Shift+Tab: Reverse tab order within drawer
- Escape: Closes drawer (unless in blocking modal mode requiring completion)
- First tab: Focus moves to first focusable element in drawer (usually close button or first input)
- Last tab: Focus cycles back to first element in modal mode
- Drawer must trap focus in modal mode to prevent tabbing to obscured content
- Focus rings must be bright and highly visible on dark backgrounds

**Screen Reader:**
- Required ARIA attributes: `role="dialog"` or `role="complementary"`, `aria-modal="true"` (modal mode)
- Drawer must have label: `aria-label="Order details"` or `aria-labelledby="drawer-title-id"`
- Opening announcement: "Order details dialog opened" via live region
- Closing announcement: "Dialog closed" via live region
- Close button: `aria-label="Close drawer"` with clear purpose
- If drawer has sections: Use semantic heading structure (h2, h3) for navigation
- Loading state: `aria-busy="true"` on drawer container
- Focus management: Move focus to drawer header or first focusable element on open, return focus to trigger on close
- Dark mode does not change screen reader behavior

**Touch Targets:**
- Desktop: Close button minimum 32×32px, resize handle minimum 8px wide
- Mobile: Close button minimum 44×44px, all interactive elements 44×44px minimum
- Swipe gesture: Support swipe-to-close on mobile (swipe in opposite direction of drawer origin)
- Backdrop tap: Tapping backdrop closes drawer in overlay mode (not in modal mode)

## 🎯 Usage Rules

### Mandatory Rules

1. **Use light text on dark backgrounds:** All text must be light gray (gray-100 for primary, gray-400 for secondary) for sufficient contrast
2. **Increase backdrop opacity:** Scrim must be darker (0.7-0.8 opacity) than light mode (0.5-0.6) for better focus on dark screens
3. **Enhance shadow strength:** Shadows must be 2-3× stronger (0.6-0.9 opacity) than light mode for depth perception on dark surfaces

### Best Practices

✅ **Do:**
- Use right drawer for detail views and contextual actions (most common pattern)
- Use left drawer for navigation menus (matches user expectation)
- Use bottom drawer for mobile filter panels and action sheets
- Include clear header with descriptive title in light text indicating drawer purpose
- Provide scrollable content area with fixed header and footer
- Use overlay mode for temporary, focused tasks with darker backdrop
- Use inline/push mode when users need to reference both drawer and main content
- Close drawer automatically after successful form submission or task completion
- Show dark-styled loading state while fetching drawer content
- Animate drawer opening/closing for smooth, understandable transitions
- Use enhanced shadows for strong depth perception on dark backgrounds

❌ **Don't:**
- Don't use the same text colors as light mode → Use light gray for all text
- Don't use the same backdrop opacity as light mode → Increase to 0.7-0.8 for focus
- Don't use the same shadow strength as light mode → Increase opacity for depth
- Don't open multiple drawers simultaneously → Close first drawer before opening another
- Don't use drawer for critical alerts or confirmations → Use Modal Dialog instead
- Don't make drawer too wide (>80% viewport) → Use full page or modal instead
- Don't omit close button → Users must have clear exit path
- Don't use drawer for content requiring full attention → Use modal or dedicated page
- Don't nest drawers inside drawers → Overwhelming and confusing
- Don't forget to handle Escape key → Expected behavior for dismissal

### Decision Matrix

| Scenario | Use This Variant | Reason |
|----------|------------------|--------|
| Order details from dark list row | Right, Medium, Overlay mode with darker backdrop | Temporary focused view, standard pattern |
| Mobile navigation menu (dark) | Left, Small, Overlay mode | Matches user expectation, temporary access |
| Multi-step form requiring context (dark) | Right, Large, Modal mode with very dark backdrop | Prevents navigation away, requires completion |
| Filter controls on dark mobile | Bottom, Medium (60%), Overlay mode | Ergonomic thumb reach, temporary action |
| Settings panel (dark) | Right, Medium, Inline mode | May need to reference main content |
| Persistent app navigation (dark) | Left, Small, Persistent mode with visible border | Always visible, integrated into layout |
| Quick actions or shortcuts (dark) | Right, Small, Overlay mode | Brief interaction, minimal space |
| Detailed documentation (dark) | Right, Large, Inline mode | Reference while working in main content |
| Bulk edit operations (dark) | Bottom (mobile), Right (desktop), Large | Accommodates form controls and selection list |
| Customer history in support ticket (dark) | Right, Large, Overlay mode with enhanced shadow | Comprehensive information, focused view |

## 📱 Platform-Specific Adaptations

### Mobile (≤768px)
- **Size override:** Use Full size for most drawers to maximize usable space
- **Direction:** Prefer bottom drawer over left/right for better thumb ergonomics
- **Touch gestures:** Support swipe-to-close (swipe down for bottom drawer, swipe left/right for side drawers)
- **Header:** Increase height to 64px for larger touch targets
- **Close button:** Expand to 44×44px minimum touch target with light icon
- **Animation:** Faster animations (200ms) for more responsive feel
- **Safe areas:** Respect notches and home indicators with safe-area-inset padding
- **Shadow:** Stronger shadow (opacity 0.8) for better depth perception on mobile dark interfaces

### Desktop (>768px)
- **Size override:** Use Medium (480px) as default for most scenarios
- **Direction:** Right drawer for details/actions, left drawer for navigation
- **Hover states:** Show hover effects on close button and resize handle with lighter colors
- **Keyboard shortcuts:** Escape to close, Tab/Shift+Tab for navigation with bright focus rings
- **Resize:** Enable resize handle in persistent mode for user control
- **Animation:** Standard 300ms animations for polished feel
- **Multiple monitors:** Drawer respects containing window, not entire screen

### Dark Mode (Primary Documentation)
- **Background:** Dark gray (gray-900 #111827) for drawer body
- **Header/Footer:** Slightly lighter dark gray (gray-800 #1F2937) for subtle separation
- **Borders:** Dark gray (gray-700 #374151) for header and footer borders
- **Close button:** Light gray icon (gray-400) on transparent, gray-800 on hover
- **Scrim:** Increase opacity to 0.7-0.8 (from 0.5-0.6 in light mode) for stronger backdrop
- **Shadow:** Stronger shadows (opacity 0.6-0.9) for depth perception on dark backgrounds
- **Text:** Light gray (gray-100 #F3F4F6) for primary text, medium gray (gray-400 #9CA3AF) for secondary
- **Scroll shadows:** Enhanced visibility with higher opacity for content overflow indicators
- **Resize handle:** Visible dark gray (gray-600) with lighter hover state (gray-500)

## 🏭 ERP-Specific Guidelines

### Dashboard (Dark) - Notification Details Drawer
- **Variant:** Right, Medium (480px), Overlay mode with darker backdrop
- **Size:** Medium width, full height
- **Placement:** Slides in from right edge when user clicks bell icon notification
- **Quantity:** Single drawer, closes previous if opening new notification
- **Special notes:** Header shows notification title in light text and timestamp; content shows full message with light text, related data, and action buttons; footer has "Mark as Read" and "View Related" buttons; enhanced shadow for depth; closes automatically after action completion

### Order List (Dark) - Order Details Drawer
- **Variant:** Right, Large (640px), Overlay mode with enhanced shadow
- **Size:** Large width for comprehensive details, full height
- **Placement:** Opens when user clicks any order row in dark list
- **Quantity:** One drawer at a time, replaces content if selecting different order
- **Special notes:** Header shows order number in light text and status badge; content has tabs for Details, Timeline, Items, Documents with light text; footer has primary actions (Edit Order, Process Payment, Cancel Order); includes dark skeleton loading while fetching order data; supports keyboard navigation with arrow keys to previous/next order

### Floor Taskboard (Dark) - Task Details Drawer
- **Variant:** Right, Medium (480px), Inline mode (desktop), Bottom Full (mobile)
- **Size:** Medium on desktop to reference taskboard, Full bottom sheet on mobile
- **Placement:** Opens when task card is clicked or selected
- **Quantity:** Single drawer, updates content when different task selected
- **Special notes:** Header shows task ID and priority badge; content displays assignees (dark Persona components), checklist, attachments, comments in light text; footer has status update dropdown and "Save" button; inline mode allows drag-and-drop between taskboard and drawer; real-time updates via WebSocket; enhanced border in inline mode for visibility

### Inventory Management (Dark) - Bulk Edit Drawer
- **Variant:** Right (desktop), Bottom (mobile), Large, Modal mode with very dark backdrop
- **Size:** Large (640px) on desktop, 80% height on mobile
- **Placement:** Opens when user selects multiple items and clicks "Bulk Edit" action
- **Quantity:** Single drawer, modal mode prevents navigation until complete
- **Special notes:** Header shows "Editing X items" with item count in light text; content has tabbed sections for different edit operations with light text; footer has "Cancel" and "Apply Changes" buttons; validates changes before submission; shows progress indicator during bulk update; prevents closing until operation completes; very dark backdrop (0.8 opacity) for strong focus

### Quality Control (Dark) - Inspection Drawer
- **Variant:** Right, Large (640px), Overlay mode with enhanced shadow
- **Size:** Large width for detailed checklist and photos
- **Placement:** Opens when inspector clicks pending inspection item
- **Quantity:** One drawer at a time
- **Special notes:** Header shows inspection ID, item SKU, and due date in light text; content has scrollable checklist with pass/fail toggles, photo upload areas, notes fields; footer has "Save Draft", "Fail Inspection", "Pass Inspection" buttons; autosaves draft every 30 seconds; supports offline mode with sync when reconnected; includes signature capture at bottom of checklist; strong shadow for depth in dark interface

### Customer Service (Dark) - Customer History Drawer
- **Variant:** Right, Large (640px), Inline mode with visible border
- **Size:** Large width for comprehensive history, full height
- **Placement:** Opens when agent views ticket or customer profile
- **Quantity:** Persistent while working on ticket
- **Special notes:** Header shows customer name (dark Persona component) and account status; content has tabs for Tickets, Orders, Payments, Notes with light text; footer has quick action buttons (Create Email, Send Email); inline mode allows agent to reference history while updating ticket in main content; resizable with visible drag handle for agent preference; persists state across page navigation within customer service module; dark border for clear separation

## 🔗 Related Components

**Often used together:**
- **Button (Dark):** Trigger button to open drawer (usually with icon indicating direction)
- **Modal Dialog (Dark):** Alternative for critical alerts that should not use drawer
- **Tabs (Dark):** Organize drawer content into sections when multiple data types are present
- **Form (Dark):** Drawer often contains forms for editing or creating records
- **Avatar/Persona (Dark):** Display user information in drawer headers or content
- **Status Badge (Dark):** Show status of item being viewed in drawer
- **Button Group (Dark):** Footer typically has action buttons (Save, Cancel, Delete)
- **Scrim/Backdrop (Dark):** Darker semi-transparent overlay behind drawer in overlay mode

**Alternatives:**
- Use **Modal Dialog (Dark)** for critical alerts, confirmations, or brief focused interactions requiring full attention
- Use **Popover (Dark)** for small amounts of contextual information or simple forms
- Use **Tooltip (Dark)** for brief help text or descriptions
- Use **Full Page (Dark)** for complex workflows requiring dedicated focus without overlay
- Use **Accordion/Collapsible Section (Dark)** for inline expansion without overlay
- Use **Bottom Sheet (Dark)** (mobile-specific drawer variant) for action menus or pickers

## 📊 Component Checklist

- [ ] Drawer has dark background (gray-900) with light text (gray-100 for primary)
- [ ] Clear header with descriptive title in light text indicating purpose
- [ ] Close button (X icon) has light gray icon with 32×32px (desktop) or 44×44px (mobile) touch target
- [ ] Drawer slides in from appropriate edge (right for details, left for navigation, bottom for mobile)
- [ ] Opening animation is smooth (300ms slide + 200ms darker backdrop fade)
- [ ] Closing animation is smooth (250ms slide + 200ms backdrop fade)
- [ ] Escape key closes drawer (except in blocking modal mode)
- [ ] Backdrop/scrim is darker semi-transparent (0.7-0.8 opacity) in overlay mode
- [ ] Clicking backdrop closes drawer in overlay mode (not in modal mode)
- [ ] Focus moves to drawer header or first focusable element on open
- [ ] Focus returns to trigger element when drawer closes
- [ ] Tab key cycles only within drawer in modal mode (focus trap)
- [ ] Bright focus rings are visible on dark backgrounds
- [ ] Screen reader announces drawer opening/closing via live region
- [ ] Drawer has `role="dialog"` and `aria-modal="true"` (if modal)
- [ ] Content area is scrollable when content exceeds drawer height
- [ ] Header and footer remain fixed while content scrolls
- [ ] Enhanced scroll shadows appear at top/bottom edges when content is scrollable
- [ ] Loading state shows dark skeleton or spinner while fetching content
- [ ] Error state provides clear message in light text and retry option
- [ ] Contrast ratios meet WCAG targets (4.5:1 for text on dark backgrounds)
- [ ] Touch targets meet minimum sizes (32×32px desktop, 44×44px mobile)
- [ ] Dark mode tokens applied with appropriate background, text, and border colors
- [ ] Shadow opacity is enhanced (0.6-0.9) compared to light mode
- [ ] Drawer respects safe area insets on mobile devices
- [ ] Swipe-to-close gesture supported on mobile (swipe in opposite direction)
- [ ] Multiple drawers do not open simultaneously (close previous before opening new)

---
*Drawer (Dark Mode) Specification | Framework-Agnostic | v1.0*