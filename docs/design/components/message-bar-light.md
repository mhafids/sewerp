# Message Bar
> Inline banner component displaying system notifications, alerts, and informational messages with icon and optional actions

## 🎯 Purpose & Usage

**What it is:** A prominent horizontal banner that appears inline within page content to communicate important information, system status, errors, warnings, or success messages, with semantic color coding (info blue, success green, warning amber, error red) and optional action buttons or close functionality.

**When to use:**
- Display system-level notifications or status messages (maintenance mode, service degradation, feature announcements)
- Show page-level errors or validation issues that affect entire form or workflow
- Communicate important contextual information users must see before proceeding with tasks
- Provide actionable feedback with clear next steps ("Review 3 errors below", "Update settings")
- Alert users to temporary conditions (offline mode, unsaved changes, session timeout warnings)
- Display success confirmations for major operations (order submitted, report generated, settings saved)
- Show dismissible warnings or recommendations (browser compatibility, feature deprecation, data migration)

**When NOT to use:**
- For brief action confirmations → Use Toast instead
- For tooltip-style help → Use Info Label or Tooltip instead
- For critical blocking alerts → Use Modal Dialog instead
- For persistent page-level navigation → Use Banner component instead
- For individual field validation → Use inline field error text instead
- For promotional content → Use Banner or Card component instead
- For temporary notifications → Use Toast instead

**ERP Context:**
- **Dashboard:** System maintenance notification at top ("Scheduled maintenance tonight 10PM-12AM - Save your work")
- **Order List:** Bulk operation result ("15 orders updated successfully, 2 failed - Review errors below")
- **Floor Taskboard:** Offline mode warning ("You are offline. Changes will sync when connection restored")
- **Inventory Management:** Low stock alert banner ("23 items below minimum stock level - Review inventory now")
- **Quality Control:** Inspection batch error ("Failed to load inspection data for Batch #A123 - Retry")
- **Customer Service:** SLA breach warning ("5 tickets approaching SLA deadline - Take action now")

## 🎨 Visual Properties

### Appearance Variants

#### Info (Blue)
- **Visual description:** Light blue background (#EFF6FF), blue left border (4px solid #3B82F6), info circle icon, dark blue text (#1E40AF)
- **Purpose:** Neutral informational messages, system status updates, helpful tips, non-critical announcements
- **Token names:** `messagebar.info.background`, `messagebar.info.border`, `messagebar.info.icon`, `messagebar.info.text`
- **Priority level:** Medium - Informational, non-urgent, can be dismissed

#### Success (Green)
- **Visual description:** Light green background (#F0FDF4), green left border (4px solid #10B981), checkmark icon, dark green text (#047857)
- **Purpose:** Successful operations, confirmations, positive outcomes, completion messages
- **Token names:** `messagebar.success.background`, `messagebar.success.border`, `messagebar.success.icon`, `messagebar.success.text`
- **Priority level:** Medium - Positive feedback, confirms user actions

#### Warning (Amber)
- **Visual description:** Light amber background (#FFFBEB), amber left border (4px solid #F59E0B), warning triangle icon, dark amber text (#92400E)
- **Purpose:** Cautionary messages, potential issues, recommendations, non-critical problems
- **Token names:** `messagebar.warning.background`, `messagebar.warning.border`, `messagebar.warning.icon`, `messagebar.warning.text`
- **Priority level:** High - Requires attention, may need action

#### Error (Red)
- **Visual description:** Light red background (#FEF2F2), red left border (4px solid #EF4444), error X circle icon, dark red text (#991B1B)
- **Purpose:** Errors, failures, critical issues requiring immediate action, blocking problems
- **Token names:** `messagebar.error.background`, `messagebar.error.border`, `messagebar.error.icon`, `messagebar.error.text`
- **Priority level:** Critical - Urgent action required, may block workflow

### Size Options

#### Compact (40px height)
- **Height:** 40px fixed height
- **Icon size:** 16×16px
- **Typography:** Body Small (12px), 400 weight
- **Padding:** 8px vertical, 16px horizontal
- **Use case:** Inline notifications within dense layouts, mobile viewports

#### Standard (56px height)
- **Height:** 56px fixed height
- **Icon size:** 20×20px
- **Typography:** Body Medium (14px), 400 weight
- **Padding:** 12px vertical, 20px horizontal
- **Use case:** Default size for most page-level notifications, recommended for desktop

#### Prominent (72px height)
- **Height:** 72px fixed height
- **Icon size:** 24×24px
- **Typography:** Body Large (16px), 500 weight
- **Padding:** 16px vertical, 24px horizontal
- **Use case:** Critical system-wide announcements, high-priority alerts

#### Multi-line (Auto height, 56px min)
- **Height:** Auto (minimum 56px, expands for content)
- **Icon size:** 20×20px
- **Typography:** Body Medium (14px), 400 weight
- **Padding:** 12px vertical, 20px horizontal
- **Use case:** Messages with multiple lines of text, detailed explanations

### Color Tokens

| Element | Light Mode Token | Dark Mode Token | Description |
|---------|------------------|-----------------|-------------|
| Info background | `messagebar.info.background` | `messagebar.info.background.dark` | Light blue (#EFF6FF) for info messages |
| Info border | `messagebar.info.border` | `messagebar.info.border.dark` | Blue (#3B82F6) left accent border |
| Info icon | `messagebar.info.icon` | `messagebar.info.icon.dark` | Blue (#3B82F6) info circle icon |
| Info text | `messagebar.info.text` | `messagebar.info.text.dark` | Dark blue (#1E40AF) for readability |
| Success background | `messagebar.success.background` | `messagebar.success.background.dark` | Light green (#F0FDF4) for success messages |
| Success border | `messagebar.success.border` | `messagebar.success.border.dark` | Green (#10B981) left accent border |
| Success icon | `messagebar.success.icon` | `messagebar.success.icon.dark` | Green (#10B981) checkmark icon |
| Success text | `messagebar.success.text` | `messagebar.success.text.dark` | Dark green (#047857) for readability |
| Warning background | `messagebar.warning.background` | `messagebar.warning.background.dark` | Light amber (#FFFBEB) for warning messages |
| Warning border | `messagebar.warning.border` | `messagebar.warning.border.dark` | Amber (#F59E0B) left accent border |
| Warning icon | `messagebar.warning.icon` | `messagebar.warning.icon.dark` | Amber (#F59E0B) triangle icon |
| Warning text | `messagebar.warning.text` | `messagebar.warning.text.dark` | Dark amber (#92400E) for readability |
| Error background | `messagebar.error.background` | `messagebar.error.background.dark` | Light red (#FEF2F2) for error messages |
| Error border | `messagebar.error.border` | `messagebar.error.border.dark` | Red (#EF4444) left accent border |
| Error icon | `messagebar.error.icon` | `messagebar.error.icon.dark` | Red (#EF4444) X circle icon |
| Error text | `messagebar.error.text` | `messagebar.error.text.dark` | Dark red (#991B1B) for readability |
| Close button background | `messagebar.close.background` | `messagebar.close.background.dark` | Transparent, hover shows gray |
| Close button icon | `messagebar.close.icon` | `messagebar.close.icon.dark` | Gray-600 X icon |
| Action button text | `messagebar.action.text` | `messagebar.action.text.dark` | Matches variant color (blue, green, etc) |
| Action button background | `messagebar.action.background` | `messagebar.action.background.dark` | Transparent, hover shows tinted background |

## 🔄 States & Behaviors

### State: Default (Visible)
- **Visual change:** Message bar displays with full opacity, left border, icon, text, and optional action buttons
- **Trigger:** Message bar appears on page load or dynamically inserted after user action
- **Duration:** Persistent until user dismisses or condition resolves
- **Tokens:** Variant-specific background, border, icon, text tokens

### State: Entering (Appearing)
- **Visual change:** Message bar slides down from top (or fades in) over 300ms with ease-out animation
- **Trigger:** Message bar is programmatically inserted into page (new notification, error occurs)
- **Duration:** 300ms slide-down animation
- **Tokens:** `messagebar.animation.duration`, `messagebar.animation.easing`

### State: Hover (Close Button)
- **Visual change:** Close button background changes to light gray, cursor becomes pointer
- **Trigger:** Mouse cursor enters close button area (X icon in top-right)
- **Duration:** Instant transition (100ms)
- **Tokens:** `messagebar.close.background.hover`, `messagebar.close.icon.hover`

### State: Hover (Action Button)
- **Visual change:** Action button background shows tinted color matching variant, text may darken slightly
- **Trigger:** Mouse cursor enters action button ("Review Errors", "Retry", etc.)
- **Duration:** Instant transition (100ms)
- **Tokens:** `messagebar.action.background.hover`, `messagebar.action.text.hover`

### State: Pressed (Close Button)
- **Visual change:** Close button background darkens, icon scales to 95%
- **Trigger:** Mouse down on close button
- **Duration:** 100ms press animation
- **Tokens:** `messagebar.close.background.pressed`, `messagebar.close.scale`

### State: Pressed (Action Button)
- **Visual change:** Action button background darkens, text scales to 95%
- **Trigger:** Mouse down on action button
- **Duration:** 100ms press animation
- **Tokens:** `messagebar.action.background.pressed`, `messagebar.action.scale`

### State: Focus (Close Button)
- **Visual change:** Close button gains 2px focus ring with 2px offset
- **Trigger:** Keyboard navigation focuses on close button (Tab key)
- **Duration:** Persistent while focused
- **Tokens:** `focus.ring.color`, `focus.ring.width`, `focus.ring.offset`

### State: Focus (Action Button)
- **Visual change:** Action button gains 2px focus ring with 2px offset, matching variant color
- **Trigger:** Keyboard navigation focuses on action button (Tab key)
- **Duration:** Persistent while focused
- **Tokens:** `focus.ring.color`, `focus.ring.width`, `focus.ring.offset`

### State: Dismissing (Exiting)
- **Visual change:** Message bar slides up and fades out over 250ms with ease-in animation
- **Trigger:** User clicks close button, presses Escape, or programmatic dismissal
- **Duration:** 250ms slide-up and fade-out animation
- **Tokens:** `messagebar.animation.duration.close`, `messagebar.animation.easing.close`

### State: Dismissed (Hidden)
- **Visual change:** Message bar is removed from DOM, space collapses smoothly
- **Trigger:** Dismissing animation completes
- **Duration:** Instant removal after animation
- **Tokens:** N/A (component removed)

### State: Updating (Content Change)
- **Visual change:** Message bar content cross-fades to new text over 200ms
- **Trigger:** Message content updates dynamically (error count changes, status updates)
- **Duration:** 200ms cross-fade animation
- **Tokens:** `messagebar.update.duration`, `messagebar.update.opacity`

### State: Loading (Action Button)
- **Visual change:** Action button shows spinner icon, text changes to "Loading...", button disabled
- **Trigger:** User clicks action button that triggers async operation (Retry, Refresh)
- **Duration:** Persistent until operation completes
- **Tokens:** `messagebar.action.loading.spinner`, `messagebar.action.disabled.opacity`

## 📐 Layout & Spacing

**Internal Spacing:**
- Padding: 8px (compact), 12px (standard), 16px (prominent) vertical; 16-24px horizontal
- Icon margin: 12px right margin from text
- Text to action button gap: 16px horizontal spacing
- Action button margin: 12px left margin from text
- Close button: 8px padding, positioned 8px from top-right corner
- Multi-line text: 4px line-height spacing

**External Spacing:**
- Full width: Spans entire container width (100%)
- Margin: 0px (flush with container edges) or 16px top/bottom for spacing
- Minimum clearance: 12px from adjacent content
- Stacking: Multiple message bars stack with 8px gap between them

**Sizing Constraints:**
- Minimum height: 40px (compact) to fit icon and text
- Maximum height: Auto (expands for multi-line text, recommended max 3 lines)
- Icon size: 16×16px (compact), 20×20px (standard), 24×24px (prominent)
- Close button: 32×32px clickable area, 16×16px icon
- Action button: Minimum 32px height, auto width with 12px horizontal padding

## ♿ Accessibility Requirements

**Contrast Ratios:**
- Desktop: Text to background must achieve 4.5:1 minimum (WCAG AA) for all variants
- Desktop: Info text (#1E40AF) to info background (#EFF6FF) achieves 7.1:1
- Desktop: Success text (#047857) to success background (#F0FDF4) achieves 7.3:1
- Desktop: Warning text (#92400E) to warning background (#FFFBEB) achieves 7.5:1
- Desktop: Error text (#991B1B) to error background (#FEF2F2) achieves 7.8:1
- Mobile: All variants exceed 7:1 target (WCAG AAA)
- Icon to background: Recommend 3:1 minimum for graphical elements

**Keyboard Navigation:**
- Tab: Moves focus to close button, then action button(s) if present
- Enter/Space: Activates focused button (closes message bar or triggers action)
- Escape: Dismisses message bar if dismissible
- Focus order: Close button → Action buttons (left to right) → next focusable element
- Focus must be clearly visible with 2px focus ring

**Screen Reader:**
- Required ARIA attributes: `role="alert"` for error/warning, `role="status"` for info/success
- Message announcement: Automatically announced when message bar appears (via role="alert")
- Close button: `aria-label="Close notification"` or `aria-label="Dismiss message"`
- Action button: Clear label describing action ("Review errors", "Retry upload", "Update settings")
- Icon: Decorative icon should have `aria-hidden="true"`, semantic meaning conveyed by text
- Multi-line messages: Entire message announced as single unit
- If multiple message bars: Each announced separately in order

**Touch Targets:**
- Desktop: Close button minimum 32×32px, action buttons minimum 32px height
- Mobile: Close button minimum 44×44px, action buttons minimum 44px height
- Ensure adequate spacing between buttons (minimum 8px gap) to prevent mis-taps
- Full message bar height provides adequate touch target for dismissal (if click-to-dismiss enabled)

## 🎯 Usage Rules

### Mandatory Rules

1. **Always provide dismiss mechanism:** Close button (X) or Escape key must allow users to dismiss non-critical messages
2. **Use semantic colors correctly:** Info (blue), Success (green), Warning (amber), Error (red) - never mix semantics
3. **Keep messages concise:** 1-2 sentences maximum, provide "Learn More" link for details if needed

### Best Practices

✅ **Do:**
- Use message bar for page-level or section-level notifications affecting entire context
- Position at top of affected area (page top for system-wide, section top for local)
- Include clear action button when user can resolve issue ("Retry", "Review Errors")
- Stack multiple message bars vertically with 8px gap, most critical on top
- Auto-dismiss success messages after 5-10 seconds (or provide close button)
- Keep error and warning messages persistent until user dismisses or resolves issue
- Use icon to reinforce semantic meaning (info circle, checkmark, triangle, X)
- Write actionable messages: "Order saved successfully" not "Success"
- Provide count in message when relevant ("3 errors found", "15 orders updated")

❌ **Don't:**
- Don't use message bar for field-level validation → Use inline error text instead
- Don't use multiple colors in same message bar → Stick to one semantic variant
- Don't auto-dismiss error or warning messages → Users must acknowledge them
- Don't stack more than 3 message bars → Overwhelming and hard to process
- Don't use vague messages like "Error occurred" → Be specific: "Failed to save order #1234"
- Don't omit close button on non-critical messages → Users should control dismissal
- Don't use message bar for promotional content → Use Banner or Card instead
- Don't place message bar in middle of page → Top of section/page is expected location
- Don't use tiny text or icons → Ensure readability (minimum 14px text, 20px icon)

### Decision Matrix

| Scenario | Use This Variant | Reason |
|----------|------------------|--------|
| System maintenance notification | Info, Standard | Neutral information, not urgent |
| Order saved successfully | Success, Standard, auto-dismiss 5s | Positive confirmation, temporary |
| Form validation errors (page-level) | Error, Standard, persistent | Critical, requires action |
| Low stock alert | Warning, Standard, persistent | Requires attention, not blocking |
| Offline mode active | Warning, Compact, persistent | Important context, non-blocking |
| Critical system failure | Error, Prominent, persistent | Urgent, blocks workflow |
| Bulk operation result (success) | Success, Multi-line | Multiple items, needs detail |
| Bulk operation result (partial failure) | Warning, Multi-line, action button | Mixed outcome, needs review |
| Feature deprecation notice | Info, Standard, dismissible | Informational, can be dismissed |
| Session timeout warning | Warning, Standard, action button | Time-sensitive, needs action |

## 📱 Platform-Specific Adaptations

### Mobile (≤768px)
- **Size override:** Use Compact (40px) height to save vertical space
- **Touch targets:** Expand close button to 44×44px minimum, action buttons to 44px height
- **Layout:** Stack action buttons vertically below text if multiple buttons present
- **Text wrapping:** Allow text to wrap to 2-3 lines maximum
- **Positioning:** Full width of viewport, flush with edges (no side margins)
- **Animation:** Faster animations (200ms) for more responsive feel

### Desktop (>768px)
- **Size override:** Use Standard (56px) as default size
- **Hover states:** Show hover effects on close and action buttons
- **Layout:** Inline action buttons horizontally next to text
- **Text wrapping:** Prefer single line, allow wrap to 2 lines if needed
- **Positioning:** Full width of container, may have side margins in constrained layouts
- **Animation:** Standard 300ms animations

### Dark Mode
- **Background:** Darker tinted backgrounds (blue-900, green-900, amber-900, red-900)
- **Border:** Brighter borders for visibility (blue-400, green-400, amber-400, red-400)
- **Text:** Light text colors (blue-100, green-100, amber-100, red-100)
- **Icon:** Brighter icons matching border colors
- **Close button:** Light gray icon (gray-400) on transparent, gray-700 on hover
- **Action button:** Light text with darker hover background
- **Contrast:** Ensure all text achieves 4.5:1 contrast against dark tinted backgrounds

## 🏭 ERP-Specific Guidelines

### Dashboard - System Maintenance Notification
- **Variant:** Info, Standard (56px)
- **Size:** Full width at top of dashboard, below header
- **Placement:** Pinned to top, remains visible while scrolling (sticky positioning)
- **Quantity:** One system-wide message at a time
- **Special notes:** Message: "Scheduled maintenance tonight 10PM-12AM. Save your work."; dismissible with close button; reappears on page refresh; includes "Learn More" link to maintenance details page

### Order List - Bulk Operation Result
- **Variant:** Success or Warning, Multi-line (auto height)
- **Size:** Full width at top of order list, above table
- **Placement:** Appears after bulk operation completes (status update, export, delete)
- **Quantity:** One message per bulk operation
- **Special notes:** Success example: "15 orders updated successfully"; Warning example: "13 orders updated, 2 failed - Review errors below"; action button "View Details" opens drawer with error details; auto-dismiss success after 10 seconds; keep warnings persistent

### Floor Taskboard - Offline Mode Warning
- **Variant:** Warning, Compact (40px)
- **Size:** Full width at top of taskboard
- **Placement:** Appears immediately when connection lost, remains until reconnected
- **Quantity:** Single persistent warning
- **Special notes:** Message: "You are offline. Changes will sync when connection restored."; shows sync icon with pulsing animation; updates to success message when reconnected: "Back online. 3 changes synced."; success auto-dismisses after 5 seconds

### Inventory Management - Low Stock Alert
- **Variant:** Warning, Standard (56px)
- **Size:** Full width at top of inventory page
- **Placement:** Appears on page load if low stock items exist
- **Quantity:** One alert, can be dismissed but reappears on next visit
- **Special notes:** Message: "23 items below minimum stock level - Review inventory now"; action button "View Items" filters list to low stock only; dismissible with close button; stores dismissal in session (reappears on refresh)

### Quality Control - Inspection Data Load Error
- **Variant:** Error, Standard (56px)
- **Size:** Full width at top of inspection detail view
- **Placement:** Appears if inspection data fails to load
- **Quantity:** Single error message
- **Special notes:** Message: "Failed to load inspection data for Batch #A123"; action button "Retry" attempts to reload data; shows loading spinner on retry; persistent until resolved or user navigates away; provides error code for support

### Customer Service - SLA Breach Warning
- **Variant:** Warning, Prominent (72px)
- **Size:** Full width at top of ticket list
- **Placement:** Appears when tickets approaching SLA deadline detected
- **Quantity:** One warning with count
- **Special notes:** Message: "5 tickets approaching SLA deadline - Take action now"; action button "View Tickets" filters list to at-risk tickets; updates count in real-time; persistent until all tickets resolved; includes countdown timer "Oldest: 2h 15m remaining"

## 🔗 Related Components

**Often used together:**
- **Button:** Action buttons within message bar for user actions (Retry, Review, Update)
- **Icon:** Semantic icons (info, success, warning, error) reinforce message type
- **Link:** "Learn More" or "Details" links for additional information
- **Toast:** Alternative for brief temporary notifications instead of persistent banner
- **Modal Dialog:** Escalation path for critical errors requiring full attention
- **Badge:** Count indicators within message text ("3 errors", "15 updated")

**Alternatives:**
- Use **Toast** for brief action confirmations that auto-dismiss ("Item added to cart")
- Use **Modal Dialog** for critical blocking errors requiring immediate action
- Use **Info Label** for inline field-level help or explanations
- Use **Tooltip** for hover-based contextual help
- Use **Banner** for persistent promotional or navigational content
- Use **Inline Error Text** for individual field validation messages

## 📊 Component Checklist

- [ ] Message bar uses correct semantic color (blue=info, green=success, amber=warning, red=error)
- [ ] Left border (4px solid) matches semantic color and is clearly visible
- [ ] Icon is present and matches semantic meaning (info circle, checkmark, triangle, X circle)
- [ ] Text is concise (1-2 sentences maximum) and clearly communicates issue/status
- [ ] Close button (X icon) is present in top-right corner for dismissible messages
- [ ] Close button has minimum 32×32px clickable area (44×44px on mobile)
- [ ] Action button (if present) has clear label describing action ("Retry", "Review Errors")
- [ ] Contrast ratios meet WCAG targets (4.5:1 minimum for all text)
- [ ] Component has appropriate ARIA role (role="alert" for errors/warnings, role="status" for info/success)
- [ ] Close button has descriptive aria-label ("Close notification" or "Dismiss message")
- [ ] Keyboard navigation works (Tab to buttons, Enter/Space to activate, Escape to dismiss)
- [ ] Focus ring is visible (2px ring with 2px offset) on all interactive elements
- [ ] Touch targets meet minimum sizes (32×32px desktop, 44×44px mobile)
- [ ] Entering animation is smooth (300ms slide-down)
- [ ] Dismissing animation is smooth (250ms slide-up and fade)
- [ ] Error and warning messages are persistent (not auto-dismissed)
- [ ] Success messages auto-dismiss after 5-10 seconds or have close button
- [ ] Multiple message bars stack vertically with 8px gap
- [ ] Message bar spans full width of container
- [ ] Dark mode tokens applied with appropriate colors and contrast
- [ ] Action button shows loading state if triggering async operation
- [ ] Component is positioned at top of affected area (page or section)

---
*Message Bar Specification | Framework-Agnostic | v1.0*