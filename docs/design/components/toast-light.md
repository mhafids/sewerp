# Toast
> Temporary notification popup that appears briefly to confirm actions, display messages, or provide feedback before automatically dismissing

## 🎯 Purpose & Usage

**What it is:** A lightweight, non-blocking notification component that slides into view (typically bottom-right corner), displays a brief message with optional action button, and automatically dismisses after 3-7 seconds, providing feedback without interrupting the user's workflow.

**When to use:**
- Confirm successful completion of user actions ("Order saved", "Task completed", "File uploaded")
- Notify users of background processes completing ("Export ready", "Sync completed")
- Display brief error messages that don't require immediate action ("Connection lost", "Failed to save draft")
- Provide non-critical updates or status changes ("New message received", "User logged in")
- Offer optional undo actions for destructive operations ("Item deleted - Undo")
- Show progress updates for long-running operations ("Processing... 75% complete")
- Alert users to temporary conditions that resolve automatically ("Reconnected", "Auto-saved")

**When NOT to use:**
- For critical errors requiring immediate action → Use Modal Dialog or Message Bar instead
- For page-level validation errors → Use Message Bar instead
- For persistent status information → Use Message Bar or Status Badge instead
- For complex messages requiring user input → Use Modal Dialog instead
- For contextual help or explanations → Use Info Label or Tooltip instead
- When success/failure must be explicitly acknowledged → Use Modal Dialog instead
- For promotional announcements → Use Banner or Modal instead

**ERP Context:**
- **Dashboard:** Toast confirming widget settings saved ("Dashboard customization saved")
- **Order Management:** Toast after order status update ("Order #1234 marked as shipped")
- **Floor Taskboard:** Toast when task assigned ("Task assigned to John Smith - Undo")
- **Inventory Management:** Toast after stock adjustment ("Stock level updated for 5 items")
- **Quality Control:** Toast when inspection submitted ("Inspection #A123 submitted successfully")
- **Customer Service:** Toast when ticket created ("Ticket #5678 created - View ticket")

## 🎨 Visual Properties

### Appearance Variants

#### Info (Blue)
- **Visual description:** White background, blue left border (4px), blue info icon, dark text, optional action button
- **Purpose:** Neutral informational messages, system updates, status notifications
- **Token names:** `toast.info.background`, `toast.info.border`, `toast.info.icon`, `toast.info.text`
- **Priority level:** Medium - Informational, non-urgent

#### Success (Green)
- **Visual description:** White background, green left border (4px), green checkmark icon, dark text, optional action button
- **Purpose:** Successful operations, confirmations, positive outcomes (most common toast variant)
- **Token names:** `toast.success.background`, `toast.success.border`, `toast.success.icon`, `toast.success.text`
- **Priority level:** Medium - Positive feedback, confirms user actions

#### Warning (Amber)
- **Visual description:** White background, amber left border (4px), amber warning icon, dark text, optional action button
- **Purpose:** Cautionary messages, non-critical issues, warnings that don't block workflow
- **Token names:** `toast.warning.background`, `toast.warning.border`, `toast.warning.icon`, `toast.warning.text`
- **Priority level:** Medium-High - Requires awareness but not immediate action

#### Error (Red)
- **Visual description:** White background, red left border (4px), red error icon, dark text, optional retry button
- **Purpose:** Non-critical errors, failed operations that don't block workflow
- **Token names:** `toast.error.background`, `toast.error.border`, `toast.error.icon`, `toast.error.text`
- **Priority level:** High - Indicates failure but allows continued work

### Size Options

#### Compact (280px width)
- **Width:** 280px fixed width
- **Height:** Auto (minimum 48px)
- **Icon size:** 16×16px
- **Typography:** Body Small (12px)
- **Padding:** 12px all sides
- **Use case:** Brief single-line messages, mobile viewports

#### Standard (360px width)
- **Width:** 360px fixed width
- **Height:** Auto (minimum 56px)
- **Icon size:** 20×20px
- **Typography:** Body Medium (14px)
- **Padding:** 16px all sides
- **Use case:** Default size for most notifications, recommended for desktop

#### Wide (480px width)
- **Width:** 480px fixed width
- **Height:** Auto (minimum 64px)
- **Icon size:** 24×24px
- **Typography:** Body Medium (14px)
- **Padding:** 20px all sides
- **Use case:** Messages with action buttons, multi-line text, detailed feedback

### Color Tokens

| Element | Light Mode Token | Dark Mode Token | Description |
|---------|------------------|-----------------|-------------|
| Info background | `toast.info.background` | `toast.info.background.dark` | White for toast container |
| Info border | `toast.info.border` | `toast.info.border.dark` | Blue (#3B82F6) left accent |
| Info icon | `toast.info.icon` | `toast.info.icon.dark` | Blue (#3B82F6) info icon |
| Info text | `toast.info.text` | `toast.info.text.dark` | Gray-900 for readability |
| Success background | `toast.success.background` | `toast.success.background.dark` | White for toast container |
| Success border | `toast.success.border` | `toast.success.border.dark` | Green (#10B981) left accent |
| Success icon | `toast.success.icon` | `toast.success.icon.dark` | Green (#10B981) checkmark |
| Success text | `toast.success.text` | `toast.success.text.dark` | Gray-900 for readability |
| Warning background | `toast.warning.background` | `toast.warning.background.dark` | White for toast container |
| Warning border | `toast.warning.border` | `toast.warning.border.dark` | Amber (#F59E0B) left accent |
| Warning icon | `toast.warning.icon` | `toast.warning.icon.dark` | Amber (#F59E0B) triangle |
| Warning text | `toast.warning.text` | `toast.warning.text.dark` | Gray-900 for readability |
| Error background | `toast.error.background` | `toast.error.background.dark` | White for toast container |
| Error border | `toast.error.border` | `toast.error.border.dark` | Red (#EF4444) left accent |
| Error icon | `toast.error.icon` | `toast.error.icon.dark` | Red (#EF4444) X circle |
| Error text | `toast.error.text` | `toast.error.text.dark` | Gray-900 for readability |
| Close button | `toast.close.icon` | `toast.close.icon.dark` | Gray-500 X icon |
| Close button hover | `toast.close.icon.hover` | `toast.close.icon.hover.dark` | Gray-700 on hover |
| Action button text | `toast.action.text` | `toast.action.text.dark` | Matches variant color |
| Action button hover | `toast.action.background.hover` | `toast.action.background.hover.dark` | Tinted hover background |
| Shadow | `toast.shadow` | `toast.shadow.dark` | 0 10px 40px rgba(0,0,0,0.15) |
| Progress bar | `toast.progress.background` | `toast.progress.background.dark` | Light gray unfilled |
| Progress bar fill | `toast.progress.fill` | `toast.progress.fill.dark` | Matches variant color |

## 🔄 States & Behaviors

### State: Hidden (Not Triggered)
- **Visual change:** Toast does not exist in DOM, no visual presence
- **Trigger:** Initial state before toast is triggered
- **Duration:** N/A - no component rendered
- **Tokens:** N/A

### State: Entering (Appearing)
- **Visual change:** Toast slides in from right edge and fades in (opacity 0 to 1) over 300ms with ease-out
- **Trigger:** User action completes, background process finishes, or programmatic trigger
- **Duration:** 300ms slide and fade-in animation
- **Tokens:** `toast.animation.enter.duration`, `toast.animation.enter.easing`, `toast.animation.enter.translate`

### State: Active (Displaying)
- **Visual change:** Toast fully visible at bottom-right corner (default), auto-dismiss timer counting down
- **Trigger:** Entering animation completes
- **Duration:** 5 seconds default (configurable 3-10 seconds based on content length)
- **Tokens:** Standard background, border, icon, text, shadow tokens

### State: Hover (Paused)
- **Visual change:** Toast remains visible, auto-dismiss timer pauses, close button shows hover state
- **Trigger:** Mouse cursor enters toast area
- **Duration:** Persistent while hovering, timer resumes when hover ends
- **Tokens:** `toast.close.icon.hover`, `toast.action.background.hover`

### State: Progress (Timer Countdown)
- **Visual change:** Optional progress bar at bottom of toast fills from right to left as timer counts down
- **Trigger:** Toast is active and auto-dismiss timer is running
- **Duration:** Synchronized with auto-dismiss duration (5 seconds)
- **Tokens:** `toast.progress.fill`, `toast.progress.background`, `toast.progress.height` (4px)

### State: Action Button Hover
- **Visual change:** Action button background shows tinted color, text may darken, cursor becomes pointer
- **Trigger:** Mouse cursor enters action button ("Undo", "View", "Retry")
- **Duration:** Instant transition (100ms)
- **Tokens:** `toast.action.background.hover`, `toast.action.text.hover`

### State: Action Button Pressed
- **Visual change:** Action button background darkens, button scales to 95%
- **Trigger:** Mouse down on action button
- **Duration:** 100ms press animation
- **Tokens:** `toast.action.background.pressed`, `toast.action.scale`

### State: Dismissing (Manual Close)
- **Visual change:** Toast slides out to right edge and fades out (opacity 1 to 0) over 250ms with ease-in
- **Trigger:** User clicks close button (X), clicks action button, or presses Escape
- **Duration:** 250ms slide and fade-out animation
- **Tokens:** `toast.animation.exit.duration`, `toast.animation.exit.easing`, `toast.animation.exit.translate`

### State: Dismissing (Auto-dismiss)
- **Visual change:** Toast slides out to right edge and fades out over 250ms after timer expires
- **Trigger:** Auto-dismiss timer completes (5 seconds default)
- **Duration:** 250ms slide and fade-out animation
- **Tokens:** `toast.animation.exit.duration`, `toast.animation.exit.easing`

### State: Stacked (Multiple Toasts)
- **Visual change:** Multiple toasts stack vertically with 12px gap, newest appears below previous
- **Trigger:** New toast triggered while existing toast is still visible
- **Duration:** Each toast has independent timer, up to 3 toasts visible simultaneously
- **Tokens:** `toast.stack.gap`, `toast.stack.max.count`

### State: Loading (Action Button)
- **Visual change:** Action button shows spinner icon, text changes to "Loading...", button disabled
- **Trigger:** User clicks action button that triggers async operation (Retry, Undo)
- **Duration:** Persistent until operation completes or fails
- **Tokens:** `toast.action.loading.spinner`, `toast.action.disabled.opacity`

## 📐 Layout & Spacing

**Internal Spacing:**
- Padding: 12px (compact), 16px (standard), 20px (wide) all sides
- Icon margin: 12px right margin from text
- Text to action button gap: 16px horizontal spacing
- Close button: 8px padding, positioned 8px from top-right corner
- Progress bar: 4px height at bottom edge, 0px margin
- Multi-line text: 4px line-height spacing between lines

**External Spacing:**
- Position: 16px from bottom edge, 16px from right edge (default)
- Stack gap: 12px vertical spacing between multiple toasts
- Maximum stack: 3 toasts visible simultaneously, oldest auto-dismissed if limit exceeded
- Minimum clearance: 16px from viewport edges on all sides

**Sizing Constraints:**
- Width: 280px (compact), 360px (standard), 480px (wide)
- Minimum height: 48px (compact), 56px (standard), 64px (wide)
- Maximum height: 200px, then scrollable (rare, prefer concise messages)
- Icon size: 16×16px (compact), 20×20px (standard), 24×24px (wide)
- Close button: 32×32px clickable area, 16×16px icon
- Action button: Minimum 32px height, auto width with 12px horizontal padding

## ♿ Accessibility Requirements

**Contrast Ratios:**
- Desktop: Text (gray-900) to background (white) must achieve 4.5:1 minimum (WCAG AA)
- Desktop: Icons and borders must achieve 3:1 minimum for graphical elements
- Mobile: Target 7:1 contrast ratio (WCAG AAA) for all text
- Action button text must achieve 4.5:1 contrast against background
- Progress bar fill must achieve 3:1 contrast against unfilled background

**Keyboard Navigation:**
- Toast is not keyboard focusable by default (non-blocking notification)
- If action button is present: Tab moves focus to action button, Enter/Space activates
- Escape key: Dismisses currently visible toast(s)
- Close button: Keyboard focusable with visible focus ring if toast contains action button
- Avoid keyboard traps - toast should not capture focus from main content

**Screen Reader:**
- Required ARIA attributes: `role="status"` for info/success, `role="alert"` for warning/error
- Auto-announcement: Toast message automatically announced when appears (via role)
- Action button: Clear label describing action ("Undo delete", "View order", "Retry upload")
- Close button: `aria-label="Dismiss notification"`
- Multiple toasts: Each announced separately in order of appearance
- Toast content: Concise message announced as single unit
- Avoid redundant "Toast notification" prefix - announce message directly

**Touch Targets:**
- Desktop: Close button 32×32px, action button minimum 32px height
- Mobile: Close button 44×44px, action button minimum 44px height
- Adequate spacing between close and action buttons (minimum 8px gap)
- Entire toast area should not be clickable (only close and action buttons)

## 🎯 Usage Rules

### Mandatory Rules

1. **Keep messages concise:** 1 sentence maximum (10-15 words), no more than 2 lines
2. **Auto-dismiss non-critical toasts:** Success and info toasts must auto-dismiss after 5 seconds (errors may persist longer or require dismissal)
3. **Limit simultaneous toasts:** Maximum 3 toasts visible at once, auto-dismiss oldest when limit exceeded

### Best Practices

✅ **Do:**
- Use success variant for confirming completed actions ("Order saved", "Task completed")
- Use info variant for neutral status updates ("Syncing...", "Connection restored")
- Use warning variant for non-blocking issues ("Auto-save failed", "Connection unstable")
- Use error variant for failed operations that don't block workflow ("Upload failed", "Cannot send")
- Include action button for undo operations ("Item deleted - Undo")
- Include action button for navigation ("Order created - View order")
- Position at bottom-right corner (default, least intrusive)
- Stack multiple toasts vertically (newest below previous)
- Pause auto-dismiss timer on hover to allow users to read
- Show progress bar for auto-dismiss countdown
- Write actionable messages: "Order #1234 saved" not "Success"

❌ **Don't:**
- Don't use toast for critical errors blocking workflow → Use Modal Dialog instead
- Don't use toast for validation errors → Use inline field errors or Message Bar instead
- Don't make toast messages longer than 2 lines → Keep concise or use Modal
- Don't stack more than 3 toasts → Becomes overwhelming
- Don't use toast for information users must acknowledge → Use Modal Dialog instead
- Don't omit close button (X) → Users should control dismissal
- Don't use vague messages like "Success" → Be specific: "Order #1234 saved"
- Don't auto-dismiss error toasts too quickly → Users need time to read errors
- Don't position toast in center of screen → Blocks content and workflow
- Don't put complex forms or multiple actions in toast → Use Modal or Drawer instead

### Decision Matrix

| Scenario | Use This Variant | Reason |
|----------|------------------|--------|
| Order saved successfully | Success, Standard, 5s auto-dismiss | Positive confirmation, brief |
| Item deleted (reversible) | Success, Wide, 7s, "Undo" button | Confirmation with undo option |
| Background sync completed | Info, Standard, 5s auto-dismiss | Neutral status update |
| Auto-save failed | Warning, Standard, 7s, "Retry" button | Non-critical issue, can retry |
| Upload failed | Error, Wide, 10s, "Retry" button | Failure needs attention, can retry |
| Task assigned to user | Success, Wide, 5s, "View task" button | Confirmation with navigation option |
| Connection lost | Warning, Standard, until dismissed | Persistent issue affecting work |
| Export ready for download | Success, Wide, 7s, "Download" button | Completion with action option |
| Form submitted | Success, Standard, 5s auto-dismiss | Simple confirmation |
| Cannot load data | Error, Wide, 10s, "Retry" button | Failure blocking feature, can retry |

## 📱 Platform-Specific Adaptations

### Mobile (≤768px)
- **Size override:** Use Compact (280px) or Standard (360px) width, never wider than viewport
- **Position:** Bottom-center instead of bottom-right for better visibility
- **Touch targets:** Close button 44×44px, action button 44px height
- **Stacking:** Maximum 2 toasts on mobile (screen space limited)
- **Duration:** Slightly longer auto-dismiss (6-7s) to account for smaller text
- **Animation:** Slide up from bottom instead of from right
- **Swipe:** Support swipe right to dismiss toast quickly

### Desktop (>768px)
- **Size override:** Use Standard (360px) as default, Wide (480px) with action button
- **Position:** Bottom-right corner (least intrusive, expected location)
- **Hover:** Show hover states on close and action buttons
- **Stacking:** Maximum 3 toasts visible
- **Duration:** Standard 5s auto-dismiss
- **Animation:** Slide in from right edge
- **Keyboard:** Escape key dismisses all visible toasts

### Dark Mode
- **Background:** Dark gray (gray-800) instead of white
- **Border:** Brighter borders (blue-400, green-400, amber-400, red-400) for visibility
- **Text:** Light gray (gray-100) for readability on dark background
- **Icon:** Brighter icons matching border colors
- **Close button:** Light gray icon (gray-400) on transparent, gray-600 on hover
- **Action button:** Light text with darker hover background
- **Shadow:** Stronger shadow (opacity 0.3-0.5) for depth perception
- **Progress bar:** Darker unfilled background (gray-700), bright fill matching variant

## 🏭 ERP-Specific Guidelines

### Dashboard - Widget Settings Saved
- **Variant:** Success, Standard (360px)
- **Size:** Standard width, single-line message
- **Placement:** Bottom-right corner, 16px from edges
- **Quantity:** One toast per save action
- **Special notes:** Message: "Dashboard customization saved"; 5 second auto-dismiss; no action button needed; appears immediately after clicking save button; includes checkmark icon

### Order Management - Status Update Confirmation
- **Variant:** Success, Wide (480px)
- **Size:** Wide to accommodate action button
- **Placement:** Bottom-right corner
- **Quantity:** One per order status update
- **Special notes:** Message: "Order #1234 marked as shipped"; action button "View Order" navigates to order detail; 7 second auto-dismiss; progress bar shows countdown; multiple toasts stack if updating multiple orders

### Floor Taskboard - Task Assignment
- **Variant:** Success, Wide (480px)
- **Size:** Wide with undo action button
- **Placement:** Bottom-right corner
- **Quantity:** One per assignment action
- **Special notes:** Message: "Task assigned to John Smith"; action button "Undo" reverses assignment; 7 second auto-dismiss with progress bar; hover pauses timer to allow undo; clicking undo shows new toast "Assignment cancelled"

### Inventory Management - Stock Adjustment Confirmation
- **Variant:** Success, Standard (360px)
- **Size:** Standard width, may show count
- **Placement:** Bottom-right corner
- **Quantity:** One toast for batch adjustments
- **Special notes:** Message: "Stock level updated for 5 items"; 5 second auto-dismiss; no action button; bulk operations show single consolidated toast instead of multiple toasts

### Quality Control - Inspection Submission
- **Variant:** Success, Wide (480px)
- **Size:** Wide with action button
- **Placement:** Bottom-right corner
- **Quantity:** One per inspection submitted
- **Special notes:** Message: "Inspection #A123 submitted successfully"; action button "View Report" opens inspection report in drawer; 7 second auto-dismiss; includes checkmark icon; critical for inspector workflow feedback

### Customer Service - Ticket Creation
- **Variant:** Success, Wide (480px)
- **Size:** Wide with navigation action
- **Placement:** Bottom-right corner
- **Quantity:** One per ticket created
- **Special notes:** Message: "Ticket #5678 created"; action button "View Ticket" navigates to ticket detail page; 7 second auto-dismiss; allows agent to continue workflow or immediately view ticket; includes ticket number for reference

## 🔗 Related Components

**Often used together:**
- **Button:** Triggers actions that display success/error toasts
- **Message Bar:** Alternative for persistent page-level notifications
- **Modal Dialog:** Escalation for critical errors that toast can't handle
- **Icon:** Semantic icons (info, success, warning, error) in toast
- **Progress Bar:** Optional countdown indicator for auto-dismiss timer
- **Badge:** May include count in toast message ("5 items updated")

**Alternatives:**
- Use **Message Bar** for persistent notifications requiring attention
- Use **Modal Dialog** for critical alerts requiring acknowledgment
- Use **Info Label** for inline contextual help
- Use **Status Badge** for persistent status display
- Use **Notification Center** for aggregated notification history
- Use **Banner** for system-wide announcements

## 📊 Component Checklist

- [ ] Toast uses correct semantic color (blue=info, green=success, amber=warning, red=error)
- [ ] Left border (4px solid) matches semantic color
- [ ] Icon is present and matches semantic meaning (info, checkmark, triangle, X circle)
- [ ] Message is concise (1 sentence, 10-15 words, maximum 2 lines)
- [ ] Close button (X) is present in top-right corner (32×32px desktop, 44×44px mobile)
- [ ] Auto-dismiss timer set appropriately (5s success/info, 7-10s warning/error)
- [ ] Progress bar visible at bottom showing auto-dismiss countdown
- [ ] Hover on toast pauses auto-dismiss timer
- [ ] Action button (if present) has clear label ("Undo", "View", "Retry")
- [ ] Toast positioned at bottom-right corner (desktop) or bottom-center (mobile)
- [ ] Entering animation smooth (300ms slide-in and fade)
- [ ] Dismissing animation smooth (250ms slide-out and fade)
- [ ] Multiple toasts stack vertically with 12px gap (maximum 3)
- [ ] Component has appropriate ARIA role (role="status" or role="alert")
- [ ] Screen reader announces toast message automatically
- [ ] Escape key dismisses visible toasts
- [ ] Contrast ratios meet WCAG targets (4.5:1 for text)
- [ ] Touch targets meet minimum sizes (32×32px desktop, 44×44px mobile)
- [ ] Dark mode tokens applied with appropriate colors and contrast
- [ ] Shadow provides depth perception (stronger in dark mode)
- [ ] Toast does not block critical content or workflow
- [ ] Loading state shown if action button triggers async operation

---
*Toast Specification | Framework-Agnostic | v1.0*