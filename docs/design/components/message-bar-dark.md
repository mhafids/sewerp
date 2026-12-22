# Message Bar (Dark Mode)
> Inline banner component displaying system notifications, alerts, and informational messages with icon and optional actions - optimized for dark interfaces

## 🎯 Purpose & Usage

**What it is:** A prominent horizontal banner that appears inline within page content to communicate important information, system status, errors, warnings, or success messages in dark mode, with enhanced semantic color coding and improved contrast for dark backgrounds.

**When to use:**
- Display system-level notifications or status messages in dark-themed applications
- Show page-level errors or validation issues in dark mode interfaces
- Communicate important contextual information in dark UI that users must see before proceeding
- Provide actionable feedback with clear next steps in dark-themed workflows
- Alert users to temporary conditions in dark mode (offline mode, unsaved changes)
- Display success confirmations for major operations in dark interfaces
- Show dismissible warnings or recommendations in dark-themed applications

**When NOT to use:**
- For brief action confirmations → Use Toast instead
- For tooltip-style help → Use Info Label or Tooltip instead
- For critical blocking alerts → Use Modal Dialog instead
- For persistent page-level navigation → Use Banner component instead
- For individual field validation → Use inline field error text instead
- For promotional content → Use Banner or Card component instead
- For temporary notifications → Use Toast instead

**ERP Context:**
- **Dashboard (Dark):** System maintenance notification in dark header
- **Order List (Dark):** Bulk operation result in dark interface
- **Floor Taskboard (Dark):** Offline mode warning for night-shift operators
- **Inventory Management (Dark):** Low stock alert banner in dark mode
- **Quality Control (Dark):** Inspection batch error in dark interface
- **Customer Service (Dark):** SLA breach warning in dark-themed support portal

## 🎨 Visual Properties

### Appearance Variants

#### Info (Blue)
- **Visual description:** Dark blue background (#1E3A8A), bright blue left border (4px solid #60A5FA), info circle icon, light blue text (#DBEAFE)
- **Purpose:** Neutral informational messages, system status updates, helpful tips
- **Token names:** `messagebar.info.background.dark`, `messagebar.info.border.dark`, `messagebar.info.icon.dark`, `messagebar.info.text.dark`
- **Priority level:** Medium - Informational, non-urgent, can be dismissed

#### Success (Green)
- **Visual description:** Dark green background (#14532D), bright green left border (4px solid #34D399), checkmark icon, light green text (#D1FAE5)
- **Purpose:** Successful operations, confirmations, positive outcomes
- **Token names:** `messagebar.success.background.dark`, `messagebar.success.border.dark`, `messagebar.success.icon.dark`, `messagebar.success.text.dark`
- **Priority level:** Medium - Positive feedback, confirms user actions

#### Warning (Amber)
- **Visual description:** Dark amber background (#78350F), bright amber left border (4px solid #FBBF24), warning triangle icon, light amber text (#FEF3C7)
- **Purpose:** Cautionary messages, potential issues, recommendations
- **Token names:** `messagebar.warning.background.dark`, `messagebar.warning.border.dark`, `messagebar.warning.icon.dark`, `messagebar.warning.text.dark`
- **Priority level:** High - Requires attention, may need action

#### Error (Red)
- **Visual description:** Dark red background (#7F1D1D), bright red left border (4px solid #F87171), error X circle icon, light red text (#FEE2E2)
- **Purpose:** Errors, failures, critical issues requiring immediate action
- **Token names:** `messagebar.error.background.dark`, `messagebar.error.border.dark`, `messagebar.error.icon.dark`, `messagebar.error.text.dark`
- **Priority level:** Critical - Urgent action required, may block workflow

### Size Options

#### Compact (40px height)
- **Height:** 40px fixed height
- **Icon size:** 16×16px
- **Typography:** Body Small (12px), 400 weight
- **Padding:** 8px vertical, 16px horizontal
- **Shadow:** Enhanced 0 2px 8px rgba(0,0,0,0.5)
- **Use case:** Inline notifications within dense layouts, mobile viewports

#### Standard (56px height)
- **Height:** 56px fixed height
- **Icon size:** 20×20px
- **Typography:** Body Medium (14px), 400 weight
- **Padding:** 12px vertical, 20px horizontal
- **Shadow:** Enhanced 0 4px 12px rgba(0,0,0,0.6)
- **Use case:** Default size for most page-level notifications in dark mode

#### Prominent (72px height)
- **Height:** 72px fixed height
- **Icon size:** 24×24px
- **Typography:** Body Large (16px), 500 weight
- **Padding:** 16px vertical, 24px horizontal
- **Shadow:** Enhanced 0 6px 16px rgba(0,0,0,0.7)
- **Use case:** Critical system-wide announcements in dark interfaces

#### Multi-line (Auto height, 56px min)
- **Height:** Auto (minimum 56px, expands for content)
- **Icon size:** 20×20px
- **Typography:** Body Medium (14px), 400 weight
- **Padding:** 12px vertical, 20px horizontal
- **Shadow:** Enhanced 0 4px 12px rgba(0,0,0,0.6)
- **Use case:** Messages with multiple lines of text in dark mode

### Color Tokens

| Element | Light Mode Token | Dark Mode Token | Description |
|---------|------------------|-----------------|-------------|
| Info background | `messagebar.info.background` | `messagebar.info.background.dark` | Dark blue (#1E3A8A) for info messages |
| Info border | `messagebar.info.border` | `messagebar.info.border.dark` | Bright blue (#60A5FA) left accent border |
| Info icon | `messagebar.info.icon` | `messagebar.info.icon.dark` | Bright blue (#60A5FA) info circle icon |
| Info text | `messagebar.info.text` | `messagebar.info.text.dark` | Light blue (#DBEAFE) for readability |
| Success background | `messagebar.success.background` | `messagebar.success.background.dark` | Dark green (#14532D) for success messages |
| Success border | `messagebar.success.border` | `messagebar.success.border.dark` | Bright green (#34D399) left accent border |
| Success icon | `messagebar.success.icon` | `messagebar.success.icon.dark` | Bright green (#34D399) checkmark icon |
| Success text | `messagebar.success.text` | `messagebar.success.text.dark` | Light green (#D1FAE5) for readability |
| Warning background | `messagebar.warning.background` | `messagebar.warning.background.dark` | Dark amber (#78350F) for warning messages |
| Warning border | `messagebar.warning.border` | `messagebar.warning.border.dark` | Bright amber (#FBBF24) left accent border |
| Warning icon | `messagebar.warning.icon` | `messagebar.warning.icon.dark` | Bright amber (#FBBF24) triangle icon |
| Warning text | `messagebar.warning.text` | `messagebar.warning.text.dark` | Light amber (#FEF3C7) for readability |
| Error background | `messagebar.error.background` | `messagebar.error.background.dark` | Dark red (#7F1D1D) for error messages |
| Error border | `messagebar.error.border` | `messagebar.error.border.dark` | Bright red (#F87171) left accent border |
| Error icon | `messagebar.error.icon` | `messagebar.error.icon.dark` | Bright red (#F87171) X circle icon |
| Error text | `messagebar.error.text` | `messagebar.error.text.dark` | Light red (#FEE2E2) for readability |
| Close button background | `messagebar.close.background` | `messagebar.close.background.dark` | Transparent, hover shows gray-700 |
| Close button icon | `messagebar.close.icon` | `messagebar.close.icon.dark` | Light gray (#9CA3AF, gray-400) X icon |
| Action button text | `messagebar.action.text` | `messagebar.action.text.dark` | Light text matching variant |
| Action button background | `messagebar.action.background` | `messagebar.action.background.dark` | Transparent, hover shows tinted background |

## 🔄 States & Behaviors

### State: Default (Visible)
- **Visual change:** Message bar displays with enhanced contrast, bright left border, icon, light text, and optional action buttons
- **Trigger:** Message bar appears on page load or dynamically inserted after user action
- **Duration:** Persistent until user dismisses or condition resolves
- **Tokens:** Variant-specific dark background, border, icon, text tokens

### State: Entering (Appearing)
- **Visual change:** Message bar slides down from top (or fades in) over 300ms with ease-out animation
- **Trigger:** Message bar is programmatically inserted into page (new notification, error occurs)
- **Duration:** 300ms slide-down animation
- **Tokens:** `messagebar.animation.duration`, `messagebar.animation.easing`

### State: Hover (Close Button)
- **Visual change:** Close button background changes to dark gray (gray-700), cursor becomes pointer
- **Trigger:** Mouse cursor enters close button area (X icon in top-right)
- **Duration:** Instant transition (100ms)
- **Tokens:** `messagebar.close.background.hover.dark`, `messagebar.close.icon.hover.dark`

### State: Hover (Action Button)
- **Visual change:** Action button background shows lighter tinted color matching variant, text brightens
- **Trigger:** Mouse cursor enters action button ("Review Errors", "Retry", etc.)
- **Duration:** Instant transition (100ms)
- **Tokens:** `messagebar.action.background.hover.dark`, `messagebar.action.text.hover.dark`

### State: Pressed (Close Button)
- **Visual change:** Close button background darkens to gray-800, icon scales to 95%
- **Trigger:** Mouse down on close button
- **Duration:** 100ms press animation
- **Tokens:** `messagebar.close.background.pressed.dark`, `messagebar.close.scale`

### State: Pressed (Action Button)
- **Visual change:** Action button background darkens, text scales to 95%
- **Trigger:** Mouse down on action button
- **Duration:** 100ms press animation
- **Tokens:** `messagebar.action.background.pressed.dark`, `messagebar.action.scale`

### State: Focus (Close Button)
- **Visual change:** Close button gains 2px bright focus ring with 2px offset for visibility on dark background
- **Trigger:** Keyboard navigation focuses on close button (Tab key)
- **Duration:** Persistent while focused
- **Tokens:** `focus.ring.color.dark`, `focus.ring.width`, `focus.ring.offset`

### State: Focus (Action Button)
- **Visual change:** Action button gains 2px bright focus ring with 2px offset, matching variant color
- **Trigger:** Keyboard navigation focuses on action button (Tab key)
- **Duration:** Persistent while focused
- **Tokens:** `focus.ring.color.dark`, `focus.ring.width`, `focus.ring.offset`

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
- **Tokens:** `messagebar.action.loading.spinner.dark`, `messagebar.action.disabled.opacity.dark`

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
- Desktop: Text to background must achieve 4.5:1 minimum (WCAG AA) for all dark variants
- Desktop: Info text (#DBEAFE) to info background (#1E3A8A) achieves 7.5:1
- Desktop: Success text (#D1FAE5) to success background (#14532D) achieves 8.2:1
- Desktop: Warning text (#FEF3C7) to warning background (#78350F) achieves 7.8:1
- Desktop: Error text (#FEE2E2) to error background (#7F1D1D) achieves 8.5:1
- Mobile: All variants exceed 7:1 target (WCAG AAA)
- Icon to background: Bright icons achieve 3:1+ minimum for graphical elements
- Focus rings: Bright accent color must achieve 3:1 contrast against dark backgrounds

**Keyboard Navigation:**
- Tab: Moves focus to close button, then action button(s) if present
- Enter/Space: Activates focused button (closes message bar or triggers action)
- Escape: Dismisses message bar if dismissible
- Focus order: Close button → Action buttons (left to right) → next focusable element
- Focus must be clearly visible with 2px bright focus ring on dark backgrounds

**Screen Reader:**
- Required ARIA attributes: `role="alert"` for error/warning, `role="status"` for info/success
- Message announcement: Automatically announced when message bar appears (via role="alert")
- Close button: `aria-label="Close notification"` or `aria-label="Dismiss message"`
- Action button: Clear label describing action ("Review errors", "Retry upload", "Update settings")
- Icon: Decorative icon should have `aria-hidden="true"`, semantic meaning conveyed by text
- Multi-line messages: Entire message announced as single unit
- If multiple message bars: Each announced separately in order
- Dark mode does not change screen reader behavior

**Touch Targets:**
- Desktop: Close button minimum 32×32px, action buttons minimum 32px height
- Mobile: Close button minimum 44×44px, action buttons minimum 44px height
- Ensure adequate spacing between buttons (minimum 8px gap) to prevent mis-taps
- Full message bar height provides adequate touch target for dismissal (if click-to-dismiss enabled)

## 🎯 Usage Rules

### Mandatory Rules

1. **Use light text on dark backgrounds:** All text must be light colored (gray-100 to variant-specific light colors) for sufficient contrast
2. **Enhance border and icon brightness:** Borders and icons must be bright (blue-400, green-400, amber-400, red-400) for visibility on dark backgrounds
3. **Increase shadow strength:** Shadows must be 2-3× stronger (0.5-0.7 opacity) than light mode for depth perception on dark surfaces

### Best Practices

✅ **Do:**
- Use message bar for page-level or section-level notifications in dark interfaces
- Position at top of affected area (page top for system-wide, section top for local)
- Include clear action button when user can resolve issue ("Retry", "Review Errors")
- Stack multiple message bars vertically with 8px gap, most critical on top
- Auto-dismiss success messages after 5-10 seconds (or provide close button)
- Keep error and warning messages persistent until user dismisses or resolves issue
- Use bright icon to reinforce semantic meaning in dark mode
- Write actionable messages: "Order saved successfully" not "Success"
- Provide count in message when relevant ("3 errors found", "15 orders updated")
- Use enhanced shadows for strong depth perception in dark mode

❌ **Don't:**
- Don't use the same text colors as light mode → Use light text for visibility
- Don't use the same border brightness as light mode → Increase brightness significantly
- Don't use subtle shadows → Increase opacity for depth perception
- Don't use message bar for field-level validation → Use inline error text instead
- Don't use multiple colors in same message bar → Stick to one semantic variant
- Don't auto-dismiss error or warning messages → Users must acknowledge them
- Don't stack more than 3 message bars → Overwhelming and hard to process
- Don't use vague messages like "Error occurred" → Be specific
- Don't omit close button on non-critical messages → Users should control dismissal
- Don't place message bar in middle of page → Top of section/page is expected location

### Decision Matrix

| Scenario | Use This Variant | Reason |
|----------|------------------|--------|
| System maintenance notification (dark) | Info, Standard | Neutral information, not urgent |
| Order saved successfully (dark) | Success, Standard, auto-dismiss 5s | Positive confirmation, temporary |
| Form validation errors (dark, page-level) | Error, Standard, persistent | Critical, requires action |
| Low stock alert (dark) | Warning, Standard, persistent | Requires attention, not blocking |
| Offline mode active (dark) | Warning, Compact, persistent | Important context, non-blocking |
| Critical system failure (dark) | Error, Prominent, persistent | Urgent, blocks workflow |
| Bulk operation result (dark, success) | Success, Multi-line | Multiple items, needs detail |
| Bulk operation result (dark, partial failure) | Warning, Multi-line, action button | Mixed outcome, needs review |
| Feature deprecation notice (dark) | Info, Standard, dismissible | Informational, can be dismissed |
| Session timeout warning (dark) | Warning, Standard, action button | Time-sensitive, needs action |

## 📱 Platform-Specific Adaptations

### Mobile (≤768px)
- **Size override:** Use Compact (40px) height to save vertical space
- **Touch targets:** Expand close button to 44×44px minimum, action buttons to 44px height
- **Layout:** Stack action buttons vertically below text if multiple buttons present
- **Text wrapping:** Allow text to wrap to 2-3 lines maximum
- **Positioning:** Full width of viewport, flush with edges (no side margins)
- **Animation:** Faster animations (200ms) for more responsive feel
- **Shadow:** Stronger shadow (opacity 0.6) for better depth perception on mobile dark interfaces

### Desktop (>768px)
- **Size override:** Use Standard (56px) as default size
- **Hover states:** Show lighter hover effects on close and action buttons
- **Layout:** Inline action buttons horizontally next to text
- **Text wrapping:** Prefer single line, allow wrap to 2 lines if needed
- **Positioning:** Full width of container, may have side margins in constrained layouts
- **Animation:** Standard 300ms animations

### Dark Mode (Primary Documentation)
- **Background:** Dark tinted backgrounds (blue-900, green-900, amber-900, red-900)
- **Border:** Bright borders for visibility (blue-400 #60A5FA, green-400 #34D399, amber-400 #FBBF24, red-400 #F87171)
- **Text:** Light text colors (blue-50, green-50, amber-50, red-50) for high contrast
- **Icon:** Bright icons matching border colors for prominence
- **Close button:** Light gray icon (gray-400) on transparent, gray-700 on hover
- **Action button:** Light text with darker hover background (lighter than main background)
- **Contrast:** Ensure all text achieves 4.5:1+ contrast against dark tinted backgrounds
- **Shadow:** Enhanced shadows (0.5-0.7 opacity) for strong depth perception
- **Focus rings:** Bright accent color for visibility on dark backgrounds

## 🏭 ERP-Specific Guidelines

### Dashboard (Dark) - System Maintenance Notification
- **Variant:** Info, Standard (56px)
- **Size:** Full width at top of dark dashboard, below header
- **Placement:** Pinned to top, remains visible while scrolling (sticky positioning)
- **Quantity:** One system-wide message at a time
- **Special notes:** Message with light text: "Scheduled maintenance tonight 10PM-12AM. Save your work."; dismissible with close button; reappears on page refresh; includes "Learn More" link with bright blue color; enhanced shadow for depth in dark mode

### Order List (Dark) - Bulk Operation Result
- **Variant:** Success or Warning, Multi-line (auto height)
- **Size:** Full width at top of dark order list, above table
- **Placement:** Appears after bulk operation completes
- **Quantity:** One message per bulk operation
- **Special notes:** Success example with light text: "15 orders updated successfully"; Warning example: "13 orders updated, 2 failed - Review errors below"; action button "View Details" with bright text opens drawer; auto-dismiss success after 10 seconds; keep warnings persistent; enhanced contrast for dark mode

### Floor Taskboard (Dark) - Offline Mode Warning
- **Variant:** Warning, Compact (40px)
- **Size:** Full width at top of dark taskboard
- **Placement:** Appears immediately when connection lost
- **Quantity:** Single persistent warning
- **Special notes:** Message with light text: "You are offline. Changes will sync when connection restored."; shows sync icon with pulsing animation; updates to success message when reconnected: "Back online. 3 changes synced."; success auto-dismisses after 5 seconds; bright amber border for visibility

### Inventory Management (Dark) - Low Stock Alert
- **Variant:** Warning, Standard (56px)
- **Size:** Full width at top of dark inventory page
- **Placement:** Appears on page load if low stock items exist
- **Quantity:** One alert, can be dismissed but reappears on next visit
- **Special notes:** Message with light text: "23 items below minimum stock level - Review inventory now"; action button "View Items" filters list to low stock only; dismissible with close button; stores dismissal in session; bright amber colors for dark mode visibility

### Quality Control (Dark) - Inspection Data Load Error
- **Variant:** Error, Standard (56px)
- **Size:** Full width at top of dark inspection detail view
- **Placement:** Appears if inspection data fails to load
- **Quantity:** Single error message
- **Special notes:** Message with light text: "Failed to load inspection data for Batch #A123"; action button "Retry" attempts to reload data; shows loading spinner on retry; persistent until resolved; provides error code for support; bright red colors for dark mode prominence

### Customer Service (Dark) - SLA Breach Warning
- **Variant:** Warning, Prominent (72px)
- **Size:** Full width at top of dark ticket list
- **Placement:** Appears when tickets approaching SLA deadline detected
- **Quantity:** One warning with count
- **Special notes:** Message with light text: "5 tickets approaching SLA deadline - Take action now"; action button "View Tickets" filters list to at-risk tickets; updates count in real-time; persistent until all tickets resolved; includes countdown timer "Oldest: 2h 15m remaining"; prominent sizing and bright amber colors for dark mode visibility

## 🔗 Related Components

**Often used together:**
- **Button (Dark):** Action buttons within message bar for user actions (Retry, Review, Update)
- **Icon (Dark):** Bright semantic icons reinforce message type in dark mode
- **Link (Dark):** "Learn More" or "Details" links in bright colors for visibility
- **Toast (Dark):** Alternative for brief temporary notifications instead of persistent banner
- **Modal Dialog (Dark):** Escalation path for critical errors requiring full attention
- **Badge (Dark):** Count indicators within message text ("3 errors", "15 updated")

**Alternatives:**
- Use **Toast (Dark)** for brief action confirmations that auto-dismiss
- Use **Modal Dialog (Dark)** for critical blocking errors requiring immediate action
- Use **Info Label (Dark)** for inline field-level help or explanations
- Use **Tooltip (Dark)** for hover-based contextual help
- Use **Banner (Dark)** for persistent promotional or navigational content
- Use **Inline Error Text (Dark)** for individual field validation messages

## 📊 Component Checklist

- [ ] Message bar uses correct semantic color with dark variant (blue=info, green=success, amber=warning, red=error)
- [ ] All text uses light colors (gray-100 to variant-specific light colors) for visibility
- [ ] Left border (4px solid) is bright and clearly visible (blue-400, green-400, amber-400, red-400)
- [ ] Icon is bright and matches semantic meaning (info circle, checkmark, triangle, X circle)
- [ ] Text is concise (1-2 sentences maximum) and clearly communicates issue/status
- [ ] Close button has light icon (gray-400) with 32×32px clickable area (44×44px on mobile)
- [ ] Action button (if present) has bright text and clear label describing action
- [ ] Contrast ratios meet WCAG targets (4.5:1 minimum for all text on dark backgrounds)
- [ ] Shadow is enhanced (0.5-0.7 opacity) compared to light mode
- [ ] Component has appropriate ARIA role (role="alert" for errors/warnings, role="status" for info/success)
- [ ] Close button has descriptive aria-label ("Close notification" or "Dismiss message")
- [ ] Keyboard navigation works with bright focus rings visible on dark backgrounds
- [ ] Touch targets meet minimum sizes (32×32px desktop, 44×44px mobile)
- [ ] Entering animation is smooth (300ms slide-down)
- [ ] Dismissing animation is smooth (250ms slide-up and fade)
- [ ] Error and warning messages are persistent (not auto-dismissed)
- [ ] Success messages auto-dismiss after 5-10 seconds or have close button
- [ ] Multiple message bars stack vertically with 8px gap
- [ ] Message bar spans full width of container
- [ ] Dark mode tokens applied with enhanced colors and strong contrast
- [ ] Action button shows loading state if triggering async operation
- [ ] Component is positioned at top of affected area (page or section)

---
*Message Bar (Dark Mode) Specification | Framework-Agnostic | v1.0*