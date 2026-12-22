# Presence Badge
> Real-time status indicator showing user availability with colored dot and optional label

## 🎯 Purpose & Usage

**What it is:** A compact visual indicator that displays a user's current availability status (online, offline, away, busy, do not disturb) through a colored circular badge, often overlaid on avatars or displayed inline with user names.

**When to use:**
- Display real-time availability status of users in contact lists, team directories, or collaboration interfaces
- Show connection status in messaging, video conferencing, or communication tools
- Indicate machine/device availability status in equipment monitoring dashboards
- Mark technician availability in workforce management interfaces
- Signal operator status in production floor control systems
- Display customer service representative availability in support portals

**When NOT to use:**
- For notification counts or quantities → Use Counter Badge instead
- For task completion status → Use Status Badge component instead
- For system health indicators → Use Health Indicator component instead
- For process stage markers → Use Progress Stepper instead
- When status changes less than hourly → Use static Status Badge instead

**ERP Context:**
- **Dashboard:** Show online technicians count with presence badges in team availability widget
- **Order Management:** Display sales representative availability when assigning orders
- **Floor Taskboard:** Real-time operator presence status on production line assignments
- **Quality Control:** Inspector availability for quality check assignments
- **Maintenance:** Technician online/busy status for urgent repair ticket routing
- **Customer Service:** Agent availability display in ticket assignment interface

## 🎨 Visual Properties

### Appearance Variants

#### Online (Available)
- **Visual description:** Bright Sakura pink circular dot with solid fill and white border
- **Purpose:** Indicates user is actively available and can receive immediate communications
- **Token names:** `presence.online.background` (Sakura pink), `presence.border` (white), `presence.shadow`
- **Priority level:** High - Primary active state requiring immediate visibility

#### Offline
- **Visual description:** Medium gray circular dot with solid fill and white border
- **Purpose:** Shows user is not connected or logged out of the system
- **Token names:** `presence.offline.background` (slate gray), `presence.border`, `presence.shadow`
- **Priority level:** Low - Passive state indicating unavailability

#### Away
- **Visual description:** Warm amber/yellow circular dot with solid fill and white border
- **Purpose:** User is idle or temporarily unavailable but still logged in
- **Token names:** `presence.away.background` (amber), `presence.border`, `presence.shadow`
- **Priority level:** Medium - Cautionary state suggesting delayed response

#### Busy
- **Visual description:** Deep red circular dot with solid fill and white border
- **Purpose:** User is actively engaged and should not be interrupted
- **Token names:** `presence.busy.background` (error red), `presence.border`, `presence.shadow`
- **Priority level:** High - Critical state preventing interruptions

#### Do Not Disturb (DND)
- **Visual description:** Deep red circular dot with white horizontal line icon and white border
- **Purpose:** User explicitly requests no interruptions, stronger than busy status
- **Token names:** `presence.dnd.background` (error red), `presence.dnd.icon` (white), `presence.border`
- **Priority level:** Critical - Strongest unavailability signal

#### Unknown/Loading
- **Visual description:** Light gray circular dot with pulsing opacity animation and white border
- **Purpose:** Status is being fetched or cannot be determined
- **Token names:** `presence.unknown.background` (light gray), `presence.border`, `presence.pulse.animation`
- **Priority level:** Low - Temporary transitional state

### Size Options

#### Extra Small (8×8px)
- **Diameter:** 8px circular badge
- **Border:** 1.5px white stroke
- **Icon size:** 4px (DND line icon)
- **Shadow:** None (too small for visible shadow)
- **Use case:** Dense lists, compact tables, mobile navigation where space is severely constrained

#### Small (12×12px)
- **Diameter:** 12px circular badge
- **Border:** 2px white stroke
- **Icon size:** 6px (DND line icon)
- **Shadow:** 0 1px 2px rgba(0,0,0,0.1)
- **Use case:** Default size for avatar overlays, inline user mentions, sidebar user lists

#### Medium (16×16px)
- **Diameter:** 16px circular badge
- **Border:** 2px white stroke
- **Icon size:** 8px (DND line icon)
- **Shadow:** 0 1px 3px rgba(0,0,0,0.12)
- **Use case:** Standard standalone presence indicators, user profile cards, meeting participant lists

#### Large (24×24px)
- **Diameter:** 24px circular badge
- **Border:** 3px white stroke
- **Icon size:** 12px (DND line icon)
- **Shadow:** 0 2px 4px rgba(0,0,0,0.15)
- **Use case:** Hero sections, large avatar displays, prominent user status areas, accessibility-enhanced interfaces

### Color Tokens

| Element | Light Mode Token | Dark Mode Token | Description |
|---------|------------------|-----------------|-------------|
| Online background | `presence.online.background` | `presence.online.background.dark` | Sakura pink (#B8325C) for available status |
| Offline background | `presence.offline.background` | `presence.offline.background.dark` | Slate gray (#6B7280) for disconnected state |
| Away background | `presence.away.background` | `presence.away.background.dark` | Amber (#F59E0B) for idle/away status |
| Busy background | `presence.busy.background` | `presence.busy.background.dark` | Error red (#DC2626) for occupied state |
| DND background | `presence.dnd.background` | `presence.dnd.background.dark` | Error red (#DC2626) for do not disturb |
| Unknown background | `presence.unknown.background` | `presence.unknown.background.dark` | Light gray (#D1D5DB) for loading state |
| Border stroke | `presence.border` | `presence.border.dark` | White (#FFFFFF) outline for contrast |
| DND icon | `presence.dnd.icon` | `presence.dnd.icon.dark` | White (#FFFFFF) horizontal line |
| Shadow | `presence.shadow` | `presence.shadow.dark` | Subtle depth for small badges |
| Label text | `presence.label.text` | `presence.label.text.dark` | Optional status label color |
| Label background | `presence.label.background` | `presence.label.background.dark` | Optional label pill background |

## 🔄 States & Behaviors

### State: Default
- **Visual change:** Badge displays with solid color fill matching status, white border, and subtle shadow
- **Trigger:** Initial render based on user's current status data
- **Duration:** Persistent until status changes
- **Tokens:** Status-specific background token, `presence.border`, `presence.shadow`

### State: Hover (with label variant)
- **Visual change:** Optional tooltip or label appears showing status name ("Online", "Away", etc.) with 200ms fade-in
- **Trigger:** Mouse cursor enters badge area for 500ms
- **Duration:** 200ms fade-in, persistent while hovering, 150ms fade-out
- **Tokens:** `presence.label.background`, `presence.label.text`, `tooltip.shadow`

### State: Focus
- **Visual change:** 2px focus ring appears around badge with 2px offset, using brand accent color
- **Trigger:** Keyboard navigation focuses on interactive badge
- **Duration:** Persistent while focused
- **Tokens:** `focus.ring.color`, `focus.ring.width`, `focus.ring.offset`

### State: Pressed (interactive variant)
- **Visual change:** Badge scales down to 95% with 100ms ease-out, shadow intensifies slightly
- **Trigger:** Mouse down or touch start on clickable presence badge
- **Duration:** 100ms press animation
- **Tokens:** `presence.pressed.scale`, `presence.pressed.shadow`

### State: Updating/Transitioning
- **Visual change:** Current badge fades to 50% opacity, new status badge fades in from 0% to 100% over 300ms
- **Trigger:** Real-time status update received from presence service
- **Duration:** 300ms cross-fade animation
- **Tokens:** `presence.transition.duration`, `presence.transition.opacity`

### State: Pulsing (online variant)
- **Visual change:** Badge subtly pulses between 100% and 85% opacity every 2 seconds to indicate active presence
- **Trigger:** Optional animation for online status to draw attention
- **Duration:** 2-second infinite loop with ease-in-out timing
- **Tokens:** `presence.pulse.duration`, `presence.pulse.opacity.min`, `presence.pulse.opacity.max`

### State: Error/Stale
- **Visual change:** Badge border changes from white to warning orange, tooltip shows "Status may be outdated"
- **Trigger:** Presence data hasn't updated in expected timeframe (e.g., 5 minutes)
- **Duration:** Persistent until fresh data received
- **Tokens:** `presence.stale.border`, `presence.stale.tooltip.background`, `warning.text`

### State: Disabled
- **Visual change:** Badge opacity reduced to 40%, grayscale filter applied, border removed
- **Trigger:** User presence tracking is disabled or unavailable
- **Duration:** Persistent while disabled
- **Tokens:** `presence.disabled.opacity`, `presence.disabled.filter`

### State: Loading
- **Visual change:** Badge shows unknown gray color with gentle pulsing animation between 60% and 100% opacity
- **Trigger:** Initial load before status data fetched, or during status fetch retry
- **Duration:** Repeating 1.5-second pulse until data loads, timeout after 10 seconds to error state
- **Tokens:** `presence.loading.background`, `presence.loading.pulse.duration`

### State: Offline (dormant)
- **Visual change:** Badge maintains offline gray color with slightly reduced opacity (80%)
- **Trigger:** User has been offline for extended period (>1 hour)
- **Duration:** Persistent until user reconnects
- **Tokens:** `presence.offline.dormant.opacity`, `presence.offline.background`

## 📐 Layout & Spacing

**Internal Spacing:**
- Badge has no internal padding (solid circular fill)
- DND icon (horizontal line) is centered with 2px margin on all sides from badge edge
- Optional label pill has 4px vertical padding and 8px horizontal padding
- Gap between badge and label: 6px (`spacing.xs`)

**External Spacing:**
- When overlaid on avatar: positioned at bottom-right corner with -2px offset (slight overlap)
- When inline with text: 8px gap to adjacent text (`spacing.sm`)
- When in list: 12px gap between badge and next element (`spacing.md`)
- Minimum clearance from container edge: 4px (`spacing.xxs`)

**Sizing Constraints:**
- Badge is always perfectly circular (1:1 aspect ratio)
- Minimum size: 8×8px for legibility
- Maximum size: 24×24px (larger sizes lose semantic meaning)
- Border width scales: 1.5px (8px badge), 2px (12-16px), 3px (24px)
- Optional label pill width: auto-sized to content with max-width 120px, truncates with ellipsis

## ♿ Accessibility Requirements

**Contrast Ratios:**
- Desktop: Badge background to white border must achieve 3:1 minimum (non-text element)
- Desktop: Label text to label background must achieve 4.5:1 minimum (WCAG AA)
- Mobile: Badge background colors enhanced to target 4.5:1 against white border (WCAG AAA for larger elements)
- Dark mode: Border may use dark gray instead of white if contrast with background is maintained

**Keyboard Navigation:**
- Tab: Moves focus to badge if interactive (clickable to change status)
- Enter/Space: Opens status selector menu if badge is interactive
- Escape: Closes status selector menu and returns focus to badge
- Arrow keys: Navigate through status options in selector menu
- Badge must have minimum 2px focus ring with sufficient contrast

**Screen Reader:**
- Required ARIA attributes: `role="img"`, `aria-label="User status: Online"` (or current status)
- If interactive: `role="button"`, `aria-haspopup="menu"`, `aria-expanded="false"`
- Live region for status changes: `aria-live="polite"`, `aria-atomic="true"` on parent container
- Announce full status on change: "User status changed to Busy"
- If status is stale/unknown: Include in label: "User status: Away, may be outdated"

**Touch Targets:**
- Desktop: Badge alone is 12×12px default, but interactive area expanded to 32×32px minimum
- Mobile: Interactive touch target expanded to 48×48px minimum with transparent padding
- If overlaid on avatar, entire avatar becomes touch target (minimum 48×48px)
- Ensure badge is not too small to perceive on mobile (minimum 12×12px visible size)

## 🎯 Usage Rules

### Mandatory Rules

1. **Always provide white or high-contrast border:** The 2px white stroke is required to separate badge from avatar backgrounds or varied UI surfaces
2. **Respect do-not-disturb status in automations:** Systems must not send intrusive notifications to users with DND status; defer non-urgent communications
3. **Update presence within 30-second intervals:** Real-time presence must reflect accurate status; stale data undermines trust in the system

### Best Practices

✅ **Do:**
- Position badge at bottom-right corner of avatars for consistent recognition
- Use pulsing animation sparingly (only for "Online" status and only in critical contexts)
- Provide tooltip or label on hover to clarify status meaning for new users
- Distinguish "Busy" and "DND" clearly: Busy allows urgent interruptions, DND does not
- Show "Unknown" state briefly during loading, default to "Offline" after timeout
- Scale badge proportionally with avatar size (8px badge for 32px avatar, 12px for 48px avatar)
- Combine with Persona component to show full user identity with presence

❌ **Don't:**
- Don't use red for both "Busy" and "Error" without differentiation → Use icon (line) for DND
- Don't show presence on historical data or inactive user profiles → Omit badge if status is not real-time
- Don't use presence badges for non-human entities (machines, bots) without clear labeling → Use Status Badge instead
- Don't animate all badges simultaneously in large lists → Creates distracting visual noise
- Don't allow manual status override without user authentication → Prevents impersonation
- Don't position badge at top-left or center of avatar → Breaks user expectation

### Decision Matrix

| Scenario | Use This Variant | Reason |
|----------|------------------|--------|
| User is logged in and active | Online (Sakura pink) | Immediate availability for communication |
| User is idle for 5+ minutes | Away (Amber) | Suggests delayed response time |
| User is in a meeting or on a call | Busy (Red) | Discourages interruption but allows urgent contact |
| User explicitly sets DND mode | Do Not Disturb (Red with line) | Strongest signal to defer all non-critical communications |
| User logged out or disconnected | Offline (Gray) | No expectation of immediate response |
| Status data is loading | Unknown (Gray pulsing) | Temporary state while fetching data |
| Presence service is unavailable | Omit badge entirely | Avoid showing incorrect status |
| Showing availability in team list | Small (12px) overlaid on avatar | Standard compact representation |
| Large profile card or hero section | Medium (16px) or Large (24px) standalone | Prominent display for primary user context |
| Mobile app with limited space | Extra Small (8px) with touch target expansion | Preserves screen space while maintaining usability |

## 📱 Platform-Specific Adaptations

### Mobile (≤768px)
- **Size override:** Minimum badge size increases to 12×12px for visibility on small screens
- **Touch target:** Expand interactive area to 48×48px minimum with transparent padding
- **Layout changes:** Always show badge; hide optional label text to save space, show on long-press instead
- **Animation:** Reduce pulsing animation frequency to conserve battery (3-second interval instead of 2-second)
- **Positioning:** Increase overlap offset to -3px on avatars to ensure visibility at smaller sizes

### Desktop (>768px)
- **Size override:** Use standard 12×12px for compact interfaces, 16×16px for spacious layouts
- **Mouse interactions:** Show hover tooltip after 500ms delay with status name and optional last-active timestamp
- **Label option:** Display optional text label ("Online", "Away", etc.) inline for extra clarity in list views
- **Animation:** Full 2-second pulse animation allowed for online status
- **Context menu:** Right-click on presence badge (if interactive) opens user profile or communication options

### Dark Mode
- **Color shifts:** Increase saturation of Online (pink), Away (amber), and Busy (red) by 10% for better visibility
- **Border adaptation:** Change white border to dark gray (`gray.800`) if badge is on light-colored avatar
- **Contrast boost:** Ensure all status colors meet 3:1 contrast ratio against typical dark backgrounds (#1F2937)
- **Shadow adjustment:** Increase shadow opacity from 0.1 to 0.3 for better depth perception
- **Label styling:** Use dark label background (`gray.800`) with light text (`gray.100`) for readability

## 🏭 ERP-Specific Guidelines

### Dashboard - Team Availability Widget
- **Variant:** Online, Away, Busy, Offline states
- **Size:** Small (12×12px) overlaid on 48×48px avatar thumbnails
- **Placement:** Bottom-right corner of each team member avatar in grid layout
- **Quantity:** Up to 20 team members visible in widget, scrollable for larger teams
- **Special notes:** Show aggregate count ("5 online, 2 away, 3 offline") at widget header; clicking badge opens user profile modal

### Order Management - Sales Representative Assignment
- **Variant:** Online, Busy, Offline (prioritize available reps)
- **Size:** Small (12×12px) inline with representative name in dropdown list
- **Placement:** Left side of name text with 8px gap in assignment dropdown
- **Quantity:** 10-50 representatives in dropdown, sorted by availability (online first)
- **Special notes:** Disable selection of offline representatives with tooltip "Currently unavailable"; auto-refresh every 15 seconds

### Floor Taskboard - Operator Status Column
- **Variant:** Online, Busy, Away (real-time production floor monitoring)
- **Size:** Medium (16×16px) standalone in dedicated status column
- **Placement:** Dedicated "Status" column in task table, centered vertically
- **Quantity:** 20-100 operators visible in scrolling table view
- **Special notes:** Critical for shift management; color-code row backgrounds (subtle tint) to match status for quick scanning; show timestamp on hover ("Online since 08:15 AM")

### Quality Control - Inspector Assignment Interface
- **Variant:** Online, Busy, Offline with pulsing animation for newly available inspectors
- **Size:** Small (12×12px) overlaid on 40×40px avatars in horizontal carousel
- **Placement:** Bottom-right of avatar in inspector carousel at top of QC dashboard
- **Quantity:** 5-10 inspectors visible in carousel, horizontal scroll for more
- **Special notes:** Pulse animation for 10 seconds when inspector transitions from busy to online; play subtle notification sound

### Maintenance Module - Technician Dispatch Board
- **Variant:** Online, Busy, DND, Away (critical for emergency dispatch)
- **Size:** Large (24×24px) in prominent technician cards on dispatch board
- **Placement:** Top-right corner of each technician card in Kanban-style board
- **Quantity:** 10-30 technicians across multiple columns (Available, Assigned, En Route, On Site)
- **Special notes:** DND status prevents auto-assignment by dispatch system; show location and ETA on hover; integrate with mobile GPS

### Customer Service Portal - Agent Availability Grid
- **Variant:** Online, Busy, Away, Offline (chat/call routing)
- **Size:** Medium (16×16px) in list view, Large (24×24px) in grid view
- **Placement:** Next to agent name and ID in support ticket assignment interface
- **Quantity:** 20-100 agents in scrollable list or grid
- **Special notes:** Show active ticket count on hover ("Busy - 3 active tickets"); auto-route new tickets to online agents; display average response time

## 🔗 Related Components

**Often used together:**
- **Avatar:** Presence badge is almost always overlaid on user avatar components to show identity + status
- **Persona:** Extended user identity component that combines avatar, name, secondary text, and presence badge
- **Counter Badge:** May appear alongside presence badge to show unread message count or notifications
- **Tooltip:** Hover tooltip provides additional context (status name, last active time, custom status message)
- **Dropdown Menu:** Interactive presence badge may trigger status selector dropdown for user to change their own status

**Alternatives:**
- Use **Status Badge** when showing task/process states (pending, completed, failed) rather than human availability
- Use **Health Indicator** for system/device connectivity (online/offline) rather than user presence
- Use **Counter Badge** for notification counts, not status indication
- Use **Icon** (single color) if real-time presence is not critical and static status is sufficient

## 📊 Component Checklist

- [ ] Badge is perfectly circular with consistent diameter (8px, 12px, 16px, or 24px)
- [ ] White or high-contrast border is present (1.5-3px depending on size)
- [ ] All five status colors are semantically correct (Online=pink, Away=amber, Busy=red, DND=red+icon, Offline=gray)
- [ ] DND variant includes horizontal line icon centered in badge
- [ ] Contrast ratios meet WCAG targets (3:1 for badge, 4.5:1 for label text)
- [ ] Touch targets meet minimum sizes (32×32px desktop, 48×48px mobile)
- [ ] Keyboard navigation works for interactive badges (focus ring, Enter/Space activation)
- [ ] Screen reader announces status correctly with aria-label including current state
- [ ] Status updates trigger polite live region announcement without interrupting user
- [ ] Dark mode tokens applied with enhanced saturation and adjusted border colors
- [ ] Loading/unknown state shows pulsing animation and transitions smoothly to actual status
- [ ] Stale data warning appears if status hasn't updated within expected timeframe
- [ ] Badge scales proportionally with avatar size (maintain visual balance)
- [ ] Hover tooltip appears with status name and optional last-active timestamp
- [ ] Badge positioning is consistent (bottom-right corner when overlaid on avatar)
- [ ] Optional label text is provided for accessibility and clarity in list views
- [ ] Pulsing animation is used sparingly (only for online status in critical contexts)
- [ ] Status transition animations are smooth (300ms cross-fade between states)
- [ ] Error state is handled gracefully (show offline or unknown, not broken badge)
- [ ] Component integrates with real-time presence service with <30-second update intervals

---
*Presence Badge Specification | Framework-Agnostic | v1.0*