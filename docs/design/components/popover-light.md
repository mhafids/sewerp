# Popover
> Floating content bubble with arrow pointer that displays contextual information, actions, or forms near a trigger element

## 🎯 Purpose & Usage

**What it is:** A lightweight overlay container that appears adjacent to a trigger element (button, icon, text) with a small arrow pointer, displaying rich content such as forms, menus, descriptions, or actions without navigating away from the current page.

**When to use:**
- Display additional information or descriptions for UI elements without cluttering the interface
- Show contextual actions or quick-access menus triggered by buttons or icons
- Present lightweight forms for quick data entry (add note, create tag, change status)
- Provide disambiguation options when user clicks ambiguous elements ("Open as..." menu)
- Display rich tooltips with formatted text, links, or images beyond plain text
- Show preview information on hover or click (user card, file preview, link preview)
- Create dropdown menus with complex content beyond simple list items

**When NOT to use:**
- For simple text descriptions → Use Tooltip instead
- For critical alerts or confirmations → Use Modal Dialog instead
- For complex multi-step workflows → Use Drawer or Modal instead
- For large amounts of content → Use Drawer or dedicated page instead
- For site-wide navigation → Use Navigation Menu component instead
- When popover would obscure critical information user needs to see → Use Drawer instead

**ERP Context:**
- **Dashboard:** Popover showing quick filters or date range picker when clicking filter icon
- **Order List:** Popover with status change options when clicking order status badge
- **Floor Taskboard:** Popover displaying assignee selector with search when clicking "Assign" button
- **Inventory Management:** Popover with quick edit form (adjust stock, update price) when clicking edit icon
- **Quality Control:** Popover showing inspection notes and photos preview when hovering over inspection icon
- **Customer Service:** Popover displaying ticket actions menu (Assign, Escalate, Close) when clicking actions button

## 🎨 Visual Properties

### Appearance Variants

#### Default (Tooltip-style)
- **Visual description:** White background, gray border, small arrow pointer, subtle shadow, compact padding
- **Purpose:** Brief contextual information or simple actions, extension of tooltip pattern
- **Token names:** `popover.default.background`, `popover.default.border`, `popover.arrow.size` (8px), `popover.shadow`
- **Priority level:** High - Lightweight information display

#### Menu (Action List)
- **Visual description:** White background, no padding between items, dividers between groups, hover states on items
- **Purpose:** Contextual action menus with clickable list items (Save, Edit, Delete)
- **Token names:** `popover.menu.background`, `popover.menu.item.hover`, `popover.menu.divider`
- **Priority level:** High - Standard dropdown menu pattern

#### Form (Input Container)
- **Visual description:** White background, generous padding, may include header and footer sections with buttons
- **Purpose:** Quick data entry forms (add comment, create label, update field)
- **Token names:** `popover.form.background`, `popover.form.padding` (16px), `popover.form.footer.border`
- **Priority level:** Medium - Lightweight editing interface

#### Rich (Content Preview)
- **Visual description:** White background, structured layout with sections, may include images, formatted text, and links
- **Purpose:** Preview cards, user profile summaries, link previews, file information
- **Token names:** `popover.rich.background`, `popover.rich.section.border`, `popover.rich.padding` (20px)
- **Priority level:** Medium - Enhanced information display

### Size Options

#### Small (200px max width)
- **Max width:** 200px
- **Content padding:** 8px all sides (default), 0px (menu)
- **Arrow size:** 8×8px
- **Typography:** Body XSmall (10px) to Body Small (12px)
- **Use case:** Brief descriptions, simple action menus (3-5 items), compact info

#### Medium (320px max width)
- **Max width:** 320px
- **Content padding:** 12px all sides (default), 16px (form), 0px (menu)
- **Arrow size:** 10×10px
- **Typography:** Body Small (12px) to Body Medium (14px)
- **Use case:** Standard action menus, quick forms, user cards, default size

#### Large (480px max width)
- **Max width:** 480px
- **Content padding:** 16px all sides (default), 20px (form/rich)
- **Arrow size:** 12×12px
- **Typography:** Body Medium (14px)
- **Use case:** Rich content previews, complex forms, detailed information cards

#### Auto (Content-sized, 160-600px range)
- **Max width:** 600px
- **Min width:** 160px
- **Content padding:** Varies by variant
- **Arrow size:** 10×10px
- **Use case:** When content width is variable and should dictate popover size

### Color Tokens

| Element | Light Mode Token | Dark Mode Token | Description |
|---------|------------------|-----------------|-------------|
| Background | `popover.background` | `popover.background.dark` | White for popover container |
| Border | `popover.border` | `popover.border.dark` | Gray-300 outline for definition |
| Arrow fill | `popover.arrow.background` | `popover.arrow.background.dark` | Matches background color |
| Arrow border | `popover.arrow.border` | `popover.arrow.border.dark` | Matches border color |
| Shadow | `popover.shadow` | `popover.shadow.dark` | 0 4px 16px rgba(0,0,0,0.15) |
| Text primary | `popover.text.primary` | `popover.text.primary.dark` | Gray-900 for main content |
| Text secondary | `popover.text.secondary` | `popover.text.secondary.dark` | Gray-600 for descriptions |
| Menu item background (hover) | `popover.menu.item.hover` | `popover.menu.item.hover.dark` | Gray-50 for hover state |
| Menu item text | `popover.menu.item.text` | `popover.menu.item.text.dark` | Gray-900 for menu options |
| Menu divider | `popover.menu.divider` | `popover.menu.divider.dark` | Gray-200 separator line |
| Header background | `popover.header.background` | `popover.header.background.dark` | Gray-50 for header section |
| Header text | `popover.header.text` | `popover.header.text.dark` | Gray-900 for header title |
| Footer background | `popover.footer.background` | `popover.footer.background.dark` | Gray-50 for footer section |
| Footer border | `popover.footer.border` | `popover.footer.border.dark` | Gray-200 top border |

## 🔄 States & Behaviors

### State: Hidden
- **Visual change:** Popover is not visible, removed from DOM or display: none
- **Trigger:** Initial state before opening, or after close animation completes
- **Duration:** N/A - instant (not visible)
- **Tokens:** N/A (popover not rendered)

### State: Opening
- **Visual change:** Popover fades in (opacity 0 to 1) and scales from 95% to 100% over 150ms with ease-out
- **Trigger:** User clicks trigger button, hovers over trigger (hover mode), or programmatic open
- **Duration:** 150ms combined fade and scale animation
- **Tokens:** `popover.animation.duration.open`, `popover.animation.scale.start`, `popover.animation.easing`

### State: Open (Active)
- **Visual change:** Popover fully visible at calculated position with arrow pointing to trigger element
- **Trigger:** Opening animation completes
- **Duration:** Persistent until user closes popover
- **Tokens:** Standard background, border, shadow tokens

### State: Closing
- **Visual change:** Popover fades out (opacity 1 to 0) and scales from 100% to 95% over 100ms with ease-in
- **Trigger:** User clicks outside, clicks close button, presses Escape, or programmatic close
- **Duration:** 100ms combined fade and scale animation
- **Tokens:** `popover.animation.duration.close`, `popover.animation.scale.end`, `popover.animation.easing.close`

### State: Repositioning
- **Visual change:** Popover position and arrow direction update in real-time as viewport scrolls or resizes
- **Trigger:** User scrolls page, resizes window, or trigger element moves
- **Duration:** Instant repositioning (no animation) to maintain connection to trigger
- **Tokens:** N/A (position calculation only)

### State: Hover (Trigger)
- **Visual change:** Trigger element shows hover state, popover opens after delay if hover-triggered
- **Trigger:** Mouse cursor enters trigger element
- **Duration:** 300ms delay before opening (prevents accidental triggers)
- **Tokens:** `popover.trigger.hover.delay`

### State: Menu Item Hover
- **Visual change:** Menu item background changes to light gray, cursor becomes pointer
- **Trigger:** Mouse cursor enters menu item in menu-variant popover
- **Duration:** Instant color transition (100ms)
- **Tokens:** `popover.menu.item.hover`, `popover.menu.item.transition`

### State: Menu Item Selected
- **Visual change:** Menu item shows checkmark icon or selected indicator, different background color
- **Trigger:** User selects menu item, or item represents current state
- **Duration:** Persistent while selected
- **Tokens:** `popover.menu.item.selected.background`, `popover.menu.item.selected.icon`

### State: Content Loading
- **Visual change:** Popover shows loading spinner or skeleton placeholders while content is fetched
- **Trigger:** Popover opens but content data is still being fetched
- **Duration:** Repeating animation until data loads, timeout after 5 seconds to error state
- **Tokens:** `popover.loading.spinner`, `popover.loading.skeleton`

### State: Content Error
- **Visual change:** Popover shows error message with icon and optional retry button
- **Trigger:** Content fetch fails or error occurs
- **Duration:** Persistent until user closes popover or retries
- **Tokens:** `popover.error.text`, `popover.error.icon`, `popover.error.background`

### State: Interactive (Focus Trap)
- **Visual change:** Tab key cycles through focusable elements within popover, focus ring visible
- **Trigger:** Popover contains interactive elements (inputs, buttons) and user tabs through them
- **Duration:** Persistent while popover is open and contains focus
- **Tokens:** `focus.ring.color`, `focus.ring.width`

## 📐 Layout & Spacing

**Internal Spacing:**
- Default variant: 8px (small), 12px (medium), 16px (large) padding all sides
- Menu variant: 4px top/bottom padding, 0px left/right (items have own padding)
- Form variant: 16px (medium), 20px (large) padding, header/footer have separate 12px padding
- Rich variant: 20px padding with 12px gap between sections
- Menu items: 8px vertical, 12px horizontal padding per item
- Arrow offset from edge: 8px minimum clearance

**External Spacing:**
- Distance from trigger: 8px gap between popover and trigger element
- Distance from viewport edge: 8px minimum clearance on all sides
- Arrow centered on trigger when possible, offset if popover is edge-constrained
- Z-index: 1000 to appear above most content

**Sizing Constraints:**
- Minimum width: 160px for usability
- Maximum width: Varies by size (200px, 320px, 480px, 600px)
- Minimum height: 40px (single line of content)
- Maximum height: 70% of viewport height, then scrollable
- Arrow size: 8×8px (small), 10×10px (medium), 12×12px (large)

## ♿ Accessibility Requirements

**Contrast Ratios:**
- Desktop: Text (gray-900) to background (white) must achieve 4.5:1 minimum (WCAG AA)
- Desktop: Menu items and interactive elements must meet 4.5:1 contrast ratio
- Mobile: Target 7:1 contrast ratio (WCAG AAA) by darkening text colors if needed
- Border (gray-300) to background must achieve 3:1 for non-text element visibility

**Keyboard Navigation:**
- Tab: Cycles through focusable elements within popover if interactive
- Escape: Closes popover and returns focus to trigger
- Enter/Space: Activates focused menu item or button
- Arrow keys: Navigate through menu items if popover is menu variant
- Focus must move to first focusable element when popover opens (if interactive)
- Focus must return to trigger element when popover closes

**Screen Reader:**
- Required ARIA attributes: `role="dialog"` or `role="menu"` (menu variant), `aria-haspopup="true"` on trigger
- Popover must have label: `aria-label="Actions menu"` or `aria-labelledby="popover-title-id"`
- Opening announcement: "Actions menu opened" via live region (optional, can be intrusive)
- Menu items: `role="menuitem"` for menu variant
- Close button: `aria-label="Close"` if close button is present
- Trigger button: `aria-expanded="true"` when popover is open, `"false"` when closed
- If popover shows on hover: Ensure keyboard users can also trigger with focus

**Touch Targets:**
- Desktop: Menu items minimum 32×32px height
- Mobile: All interactive elements minimum 44×44px touch target
- Trigger button: Minimum 32×32px desktop, 44×44px mobile
- Close button (if present): Minimum 32×32px desktop, 44×44px mobile

## 🎯 Usage Rules

### Mandatory Rules

1. **Always position popover near trigger with arrow:** Visual connection between trigger and popover is essential for understanding context
2. **Close popover when clicking outside:** Standard dismissal pattern users expect; supplemented by Escape key
3. **Return focus to trigger on close:** Keyboard users must seamlessly return to previous focus point

### Best Practices

✅ **Do:**
- Position popover to avoid obscuring trigger element or critical content
- Use arrow pointer to clearly indicate which element triggered the popover
- Reposition popover automatically if viewport scrolls or resizes
- Close popover after user completes action (selects menu item, submits form)
- Use menu variant for action lists with clickable items
- Use form variant for quick data entry without leaving context
- Provide clear focus indicators for keyboard navigation
- Limit content to what fits comfortably within max height (70% viewport)
- Use hover-trigger sparingly and only for non-critical information

❌ **Don't:**
- Don't use popover for large amounts of content → Use Drawer or Modal instead
- Don't position popover far from trigger → Breaks visual connection
- Don't omit arrow pointer → Reduces clarity of what triggered popover
- Don't nest popovers inside popovers → Confusing and hard to dismiss
- Don't use popover for critical alerts → Use Modal Dialog instead
- Don't make popover too wide (>600px) → Use different component
- Don't forget to close popover on outside click → Expected behavior
- Don't use hover-trigger for interactive content users need to click → Use click-trigger
- Don't allow popover to extend beyond viewport without repositioning → Creates scrolling issues

### Decision Matrix

| Scenario | Use This Variant | Reason |
|----------|------------------|--------|
| Status change menu (3-5 options) | Menu, Small to Medium | Simple action list, standard dropdown pattern |
| Quick note editor (textarea + buttons) | Form, Medium to Large | Lightweight editing without navigation |
| User profile preview card | Rich, Medium to Large | Structured information with sections |
| Filter options (checkboxes + apply) | Form, Medium | Quick filtering without leaving page |
| Actions menu (10+ options) | Menu, Medium, with dividers | Grouped action list, standard pattern |
| Help text with formatting/links | Default or Rich, Small to Medium | Enhanced tooltip with rich content |
| Date picker | Form, Medium to Large | Interactive form component |
| Color picker | Form, Medium | Visual selector component |
| Share options with link copy | Form, Medium | Quick action with feedback |
| Assign team member (search + list) | Form, Medium to Large | Search and selection interface |

## 📱 Platform-Specific Adaptations

### Mobile (≤768px)
- **Size override:** Use Medium to Large sizes to accommodate touch targets
- **Touch targets:** All interactive elements minimum 44×44px
- **Positioning:** May center on screen if trigger is too close to edge
- **Arrow:** May omit arrow on small screens if popover is centered
- **Dismissal:** Support tap-outside to close (larger backdrop area)
- **Animation:** Slightly faster (100ms open, 80ms close) for responsiveness

### Desktop (>768px)
- **Size override:** Use Small to Medium as default for most scenarios
- **Hover states:** Show hover effects on menu items and buttons
- **Positioning:** Precise positioning near trigger with smart repositioning
- **Arrow:** Always present, dynamically positioned based on popover location
- **Keyboard:** Full keyboard navigation support with Tab, Arrow keys, Escape
- **Multiple popovers:** Can handle hover-triggered popovers near click-triggered ones

### Dark Mode
- **Background:** Dark gray (gray-800) instead of white
- **Border:** Darker gray (gray-600) for definition
- **Text:** Light gray (gray-100) for primary text, medium gray (gray-400) for secondary
- **Menu hover:** Dark gray (gray-700) for menu item hover state
- **Shadow:** Stronger shadow (opacity 0.3-0.4) for depth perception
- **Dividers:** Dark gray (gray-600) for menu dividers
- **Header/Footer:** Slightly different shade (gray-750) for subtle separation

## 🏭 ERP-Specific Guidelines

### Dashboard - Quick Filter Popover
- **Variant:** Form, Medium (320px)
- **Size:** Medium width with auto height based on filters
- **Placement:** Below filter icon in dashboard header, arrow pointing up to icon
- **Quantity:** One popover at a time, closes when clicking apply or outside
- **Special notes:** Contains checkbox group for filter options and date range picker; footer has "Reset" and "Apply" buttons; closes automatically after clicking "Apply"; remembers filter state

### Order List - Status Change Popover
- **Variant:** Menu, Small (200px)
- **Size:** Small width, auto height for 5-8 status options
- **Placement:** Below or beside status badge on order row, arrow pointing to badge
- **Quantity:** One popover at a time, closes after selection
- **Special notes:** Menu items show status badge preview and name; selected status has checkmark; closes immediately after selection; triggers order update API; shows brief success toast after update

### Floor Taskboard - Assign Task Popover
- **Variant:** Form, Medium (320px) to Large (480px)
- **Size:** Medium width on mobile, Large on desktop with search
- **Placement:** Below "Assign" button on task card, arrow pointing up
- **Quantity:** One popover at a time
- **Special notes:** Contains search input for operator lookup, list of Persona components with availability badges; shows online operators first; clicking operator assigns task and closes popover; supports keyboard navigation with arrow keys

### Inventory Management - Quick Edit Popover
- **Variant:** Form, Medium (320px)
- **Size:** Medium width, compact height for 2-3 inputs
- **Placement:** Near edit icon on inventory row, smart positioning
- **Quantity:** One popover at a time
- **Special notes:** Form has 2-3 inputs (Price, Stock Level, Location) with inline validation; footer has "Cancel" and "Save" buttons; Enter key submits form; closes automatically after save; shows error toast if validation fails

### Quality Control - Inspection Preview Popover
- **Variant:** Rich, Large (480px)
- **Size:** Large width for photos and notes
- **Placement:** Near inspection icon on hover, arrow pointing to icon
- **Quantity:** Hover-triggered, one at a time
- **Special notes:** Shows inspection summary, 2-3 thumbnail photos, inspector name (Persona), and timestamp; "View Full Inspection" link opens drawer; closes on mouse leave after 200ms delay; also opens on click for keyboard/touch users

### Customer Service - Ticket Actions Popover
- **Variant:** Menu, Medium (320px)
- **Size:** Medium width, auto height for 8-12 actions
- **Placement:** Below actions button (three-dot menu) on ticket card
- **Quantity:** One popover at a time, closes after action
- **Special notes:** Menu organized with dividers into sections (Primary Actions, Secondary Actions, Dangerous Actions); destructive actions (Close Ticket, Delete) in red text at bottom; hover shows brief description in footer; some actions trigger confirmation dialog; closes after action or outside click

## 🔗 Related Components

**Often used together:**
- **Button:** Trigger element that opens popover (icon button, text button)
- **Tooltip:** Simpler alternative for plain text descriptions without interaction
- **Menu:** Popover often contains menu component for action lists
- **Form:** Popover may wrap form components for quick editing
- **Persona:** User cards or assignment lists within popovers
- **Search Input:** Filter or search functionality within form-variant popovers
- **Button Group:** Footer typically has action buttons (Apply, Cancel)

**Alternatives:**
- Use **Tooltip** for simple text descriptions without interaction
- Use **Drawer** for larger amounts of content or complex workflows
- Use **Modal Dialog** for critical alerts, confirmations, or primary focus tasks
- Use **Dropdown Menu** for simple selection lists without additional content
- Use **Inline Expansion** for content that should remain visible after interaction
- Use **Teaching Popover** for onboarding tutorials with step progression

## 📊 Component Checklist

- [ ] Popover has white background (or dark gray in dark mode) with border
- [ ] Arrow pointer is present and correctly positioned toward trigger element
- [ ] Popover is positioned 8px from trigger with appropriate placement (top, bottom, left, right)
- [ ] Opening animation is smooth (150ms fade and scale from 95% to 100%)
- [ ] Closing animation is smooth (100ms fade and scale from 100% to 95%)
- [ ] Clicking outside popover closes it and returns focus to trigger
- [ ] Escape key closes popover and returns focus to trigger
- [ ] Popover repositions automatically if trigger moves or viewport resizes
- [ ] Arrow repositions dynamically based on popover placement
- [ ] Trigger button has `aria-expanded` attribute reflecting popover state
- [ ] Popover has appropriate `role` (dialog, menu) and `aria-label`
- [ ] Focus moves to first focusable element when popover opens (if interactive)
- [ ] Tab key cycles through interactive elements within popover
- [ ] Menu items have hover states with light gray background
- [ ] Contrast ratios meet WCAG targets (4.5:1 for text)
- [ ] Touch targets meet minimum sizes (32×32px desktop, 44×44px mobile)
- [ ] Popover does not extend beyond viewport (repositions if needed)
- [ ] Loading state shows spinner or skeleton while fetching content
- [ ] Error state provides clear message and retry option
- [ ] Dark mode tokens applied with appropriate background, text, and border colors
- [ ] Shadow provides depth perception (stronger in dark mode)
- [ ] Maximum height is 70% of viewport with scrollable content if exceeded

---
*Popover Specification | Framework-Agnostic | v1.0*