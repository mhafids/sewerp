# Presence Badge (Dark Mode)
> Real-time status indicator showing user availability with colored dot and optional label - optimized for dark interfaces

## 🎯 Purpose & Usage

**What it is:** A compact visual indicator that displays a user's current availability status (online, offline, away, busy, do not disturb) through a colored circular badge, specifically optimized for dark backgrounds with enhanced contrast and saturation.

**When to use:**
- Display real-time availability status of users in dark-themed contact lists, team directories, or collaboration interfaces
- Show connection status in dark mode messaging, video conferencing, or communication tools
- Indicate machine/device availability status in dark-themed equipment monitoring dashboards
- Mark technician availability in dark mode workforce management interfaces
- Signal operator status in dark mode production floor control systems
- Display customer service representative availability in dark mode support portals

**When NOT to use:**
- For notification counts or quantities → Use Counter Badge instead
- For task completion status → Use Status Badge component instead
- For system health indicators → Use Health Indicator component instead
- For process stage markers → Use Progress Stepper instead
- When status changes less than hourly → Use static Status Badge instead

**ERP Context:**
- **Dashboard (Dark):** Show online technicians count with enhanced presence badges in team availability widget
- **Order Management (Dark):** Display sales representative availability with improved contrast when assigning orders
- **Floor Taskboard (Dark):** Real-time operator presence status on dark production line assignments
- **Quality Control (Dark):** Inspector availability for quality check assignments with enhanced visibility
- **Maintenance (Dark):** Technician online/busy status for urgent repair ticket routing in night-shift mode
- **Customer Service (Dark):** Agent availability display in dark mode ticket assignment interface

## 🎨 Visual Properties

### Appearance Variants

#### Online (Available)
- **Visual description:** Bright Sakura pink circular dot with enhanced saturation (+10%) and dark gray border for contrast
- **Purpose:** Indicates user is actively available and can receive immediate communications
- **Token names:** `presence.online.background.dark` (enhanced Sakura pink), `presence.border.dark` (dark gray), `presence.shadow.dark`
- **Priority level:** High - Primary active state requiring immediate visibility in dark environments

#### Offline
- **Visual description:** Medium-light gray circular dot (lighter than light mode) with dark gray border
- **Purpose:** Shows user is not connected or logged out of the system
- **Token names:** `presence.offline.background.dark` (lighter gray #9CA3AF), `presence.border.dark`, `presence.shadow.dark`
- **Priority level:** Low - Passive state indicating unavailability, enhanced for dark backgrounds

#### Away
- **Visual description:** Warm amber/yellow circular dot with enhanced saturation (+10%) and dark gray border
- **Purpose:** User is idle or temporarily unavailable but still logged in
- **Token names:** `presence.away.background.dark` (enhanced amber), `presence.border.dark`, `presence.shadow.dark`
- **Priority level:** Medium - Cautionary state suggesting delayed response with improved visibility

#### Busy
- **Visual description:** Bright red circular dot with enhanced saturation (+10%) and dark gray border
- **Purpose:** User is actively engaged and should not be interrupted
- **Token names:** `presence.busy.background.dark` (enhanced error red), `presence.border.dark`, `presence.shadow.dark`
- **Priority level:** High - Critical state preventing interruptions with strong contrast

#### Do Not Disturb (DND)
- **Visual description:** Bright red circular dot with white horizontal line icon and dark gray border
- **Purpose:** User explicitly requests no interruptions, stronger than busy status
- **Token names:** `presence.dnd.background.dark` (enhanced error red), `presence.dnd.icon.dark` (white), `presence.border.dark`
- **Priority level:** Critical - Strongest unavailability signal with maximum contrast

#### Unknown/Loading
- **Visual description:** Medium gray circular dot (lighter than offline) with pulsing opacity animation and dark gray border
- **Purpose:** Status is being fetched or cannot be determined
- **Token names:** `presence.unknown.background.dark` (medium-light gray), `presence.border.dark`, `presence.pulse.animation.dark`
- **Priority level:** Low - Temporary transitional state with neutral visibility

### Size Options

#### Extra Small (8×8px)
- **Diameter:** 8px circular badge
- **Border:** 1.5px dark gray stroke (`gray.700`)
- **Icon size:** 4px (DND line icon)
- **Shadow:** Enhanced 0 1px 3px rgba(0,0,0,0.4) for depth
- **Use case:** Dense lists, compact tables, mobile navigation where space is severely constrained

#### Small (12×12px)
- **Diameter:** 12px circular badge
- **Border:** 2px dark gray stroke (`gray.700`)
- **Icon size:** 6px (DND line icon)
- **Shadow:** Enhanced 0 2px 4px rgba(0,0,0,0.4)
- **Use case:** Default size for avatar overlays, inline user mentions, sidebar user lists in dark mode

#### Medium (16×16px)
- **Diameter:** 16px circular badge
- **Border:** 2px dark gray stroke (`gray.700`)
- **Icon size:** 8px (DND line icon)
- **Shadow:** Enhanced 0 2px 5px rgba(0,0,0,0.5)
- **Use case:** Standard standalone presence indicators, user profile cards, meeting participant lists

#### Large (24×24px)
- **Diameter:** 24px circular badge
- **Border:** 3px dark gray stroke (`gray.700`)
- **Icon size:** 12px (DND line icon)
- **Shadow:** Enhanced 0 3px 6px rgba(0,0,0,0.6)
- **Use case:** Hero sections, large avatar displays, prominent user status areas, accessibility-enhanced dark interfaces

### Color Tokens

| Element | Light Mode Token | Dark Mode Token | Description |
|---------|------------------|-----------------|-------------|
| Online background | `presence.online.background` | `presence.online.background.dark` | Enhanced Sakura pink (#C94870 +10% saturation) for available status |
| Offline background | `presence.offline.background` | `presence.offline.background.dark` | Lighter gray (#9CA3AF) for visibility on dark backgrounds |
| Away background | `presence.away.background` | `presence.away.background.dark` | Enhanced amber (#FBBF24 +10% saturation) for idle/away status |
| Busy background | `presence.busy.background` | `presence.busy.background.dark` | Enhanced error red (#EF4444 +10% saturation) for occupied state |
| DND background | `presence.dnd.background` | `presence.dnd.background.dark` | Enhanced error red (#EF4444 +10% saturation) for do not disturb |
| Unknown background | `presence.unknown.background` | `presence.unknown.background.dark` | Medium-light gray (#9CA3AF) for loading state |
| Border stroke | `presence.border` | `presence.border.dark` | Dark gray (#374151, gray.700) outline for contrast on dark surfaces |
| DND icon | `presence.dnd.icon` | `presence.dnd.icon.dark` | White (#FFFFFF) horizontal line |
| Shadow | `presence.shadow` | `presence.shadow.dark` | Enhanced depth (opacity 0.4-0.6) for dark backgrounds |
| Label text | `presence.label.text` | `presence.label.text.dark` | Light gray (#F3F4F6) for status label |
| Label background | `presence.label.background` | `presence.label.background.dark` | Dark gray (#374151) pill background |

## 🔄 States & Behaviors

### State: Default
- **Visual change:** Badge displays with enhanced saturation solid color fill matching status, dark gray border, and stronger shadow
- **Trigger:** Initial render based on user's current status data
- **Duration:** Persistent until status changes
- **Tokens:** Status-specific dark background token, `presence.border.dark`, `presence.shadow.dark`

### State: Hover (with label variant)
- **Visual change:** Dark-styled tooltip or label appears with light text on dark background showing status name ("Online", "Away", etc.) with 200ms fade-in
- **Trigger:** Mouse cursor enters badge area for 500ms
- **Duration:** 200ms fade-in, persistent while hovering, 150ms fade-out
- **Tokens:** `presence.label.background.dark`, `presence.label.text.dark`, `tooltip.shadow.dark`

### State: Focus
- **Visual change:** 2px focus ring appears around badge with 2px offset, using bright brand accent color for visibility on dark backgrounds
- **Trigger:** Keyboard navigation focuses on interactive badge
- **Duration:** Persistent while focused
- **Tokens:** `focus.ring.color.dark`, `focus.ring.width`, `focus.ring.offset`

### State: Pressed (interactive variant)
- **Visual change:** Badge scales down to 95% with 100ms ease-out, shadow intensifies and spreads slightly
- **Trigger:** Mouse down or touch start on clickable presence badge
- **Duration:** 100ms press animation
- **Tokens:** `presence.pressed.scale`, `presence.pressed.shadow.dark`

### State: Updating/Transitioning
- **Visual change:** Current badge fades to 50% opacity, new status badge fades in from 0% to 100% over 300ms with enhanced glow
- **Trigger:** Real-time status update received from presence service
- **Duration:** 300ms cross-fade animation
- **Tokens:** `presence.transition.duration`, `presence.transition.opacity`, `presence.transition.glow.dark`

### State: Pulsing (online variant)
- **Visual change:** Badge subtly pulses between 100% and 85% opacity every 2 seconds with slight glow effect to indicate active presence
- **Trigger:** Optional animation for online status to draw attention in dark interface
- **Duration:** 2-second infinite loop with ease-in-out timing
- **Tokens:** `presence.pulse.duration`, `presence.pulse.opacity.min`, `presence.pulse.opacity.max`, `presence.pulse.glow.dark`

### State: Error/Stale
- **Visual change:** Badge border changes from dark gray to warning orange, tooltip shows "Status may be outdated" in dark-styled tooltip
- **Trigger:** Presence data hasn't updated in expected timeframe (e.g., 5 minutes)
- **Duration:** Persistent until fresh data received
- **Tokens:** `presence.stale.border.dark`, `presence.stale.tooltip.background.dark`, `warning.text.dark`

### State: Disabled
- **Visual change:** Badge opacity reduced to 30% (lower than light mode for dark backgrounds), grayscale filter applied, border removed
- **Trigger:** User presence tracking is disabled or unavailable
- **Duration:** Persistent while disabled
- **Tokens:** `presence.disabled.opacity.dark`, `presence.disabled.filter`

### State: Loading
- **Visual change:** Badge shows unknown medium-light gray color with gentle pulsing animation between 50% and 100% opacity
- **Trigger:** Initial load before status data fetched, or during status fetch retry
- **Duration:** Repeating 1.5-second pulse until data loads, timeout after 10 seconds to error state
- **Tokens:** `presence.loading.background.dark`, `presence.loading.pulse.duration`

### State: Offline (dormant)
- **Visual change:** Badge maintains offline lighter gray color with slightly reduced opacity (70% instead of light mode's 80%)
- **Trigger:** User has been offline for extended period (>1 hour)
- **Duration:** Persistent until user reconnects
- **Tokens:** `presence.offline.dormant.opacity.dark`, `presence.offline.background.dark`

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
- Minimum size: 8×8px for legibility (even in dark mode)
- Maximum size: 24×24px (larger sizes lose semantic meaning)
- Border width scales: 1.5px (8px badge), 2px (12-16px), 3px (24px)
- Optional label pill width: auto-sized to content with max-width 120px, truncates with ellipsis

## ♿ Accessibility Requirements

**Contrast Ratios:**
- Desktop: Badge background to dark gray border must achieve 3:1 minimum (non-text element) - enhanced colors ensure compliance
- Desktop: Label text (light gray) to label background (dark gray) must achieve 4.5:1 minimum (WCAG AA)
- Mobile: Badge background colors enhanced (+10% saturation) to target 4.5:1 against dark gray border (WCAG AAA for larger elements)
- Dark mode: Border uses dark gray (#374151) to ensure contrast with both badge colors and typical dark backgrounds (#1F2937)

**Keyboard Navigation:**
- Tab: Moves focus to badge if interactive (clickable to change status)
- Enter/Space: Opens status selector menu if badge is interactive
- Escape: Closes status selector menu and returns focus to badge
- Arrow keys: Navigate through status options in selector menu
- Badge must have minimum 2px focus ring with bright accent color for visibility on dark backgrounds

**Screen Reader:**
- Required ARIA attributes: `role="img"`, `aria-label="User status: Online"` (or current status)
- If interactive: `role="button"`, `aria-haspopup="menu"`, `aria-expanded="false"`
- Live region for status changes: `aria-live="polite"`, `aria-atomic="true"` on parent container
- Announce full status on change: "User status changed to Busy"
- If status is stale/unknown: Include in label: "User status: Away, may be outdated"
- Dark mode does not change screen reader behavior

**Touch Targets:**
- Desktop: Badge alone is 12×12px default, but interactive area expanded to 32×32px minimum
- Mobile: Interactive touch target expanded to 48×48px minimum with transparent padding
- If overlaid on avatar, entire avatar becomes touch target (minimum 48×48px)
- Ensure badge is not too small to perceive on mobile (minimum 12×12px visible size, enhanced with stronger shadows in dark mode)

## 🎯 Usage Rules

### Mandatory Rules

1. **Always provide dark gray or high-contrast border:** The 2px dark gray stroke is required to separate badge from dark avatar backgrounds or varied dark UI surfaces
2. **Enhance color saturation by 10% minimum:** Dark mode requires increased color vibrancy to maintain visual prominence against dark backgrounds
3. **Increase shadow opacity:** Shadows must be 2-3× stronger (0.4-0.6 opacity) than light mode to create depth perception on dark surfaces

### Best Practices

✅ **Do:**
- Position badge at bottom-right corner of avatars for consistent recognition across light and dark modes
- Use pulsing animation with subtle glow effect in dark mode for "Online" status in critical contexts
- Provide dark-styled tooltip with light text on dark background to clarify status meaning
- Distinguish "Busy" and "DND" clearly with enhanced red saturation and white icon for DND
- Show "Unknown" state briefly during loading, default to "Offline" after timeout
- Scale badge proportionally with avatar size (8px badge for 32px avatar, 12px for 48px avatar)
- Use lighter gray for offline status (#9CA3AF) to ensure visibility on dark backgrounds
- Combine with dark mode Persona component to show full user identity with presence

❌ **Don't:**
- Don't use the same color saturation as light mode → Increases saturation by 10% for visibility
- Don't use white border in dark mode → Use dark gray border to avoid harsh contrast
- Don't reduce shadow strength in dark mode → Increase shadow opacity for depth
- Don't show presence on historical data or inactive user profiles → Omit badge if status is not real-time
- Don't use presence badges for non-human entities (machines, bots) without clear labeling → Use Status Badge instead
- Don't animate all badges simultaneously in large lists → Creates distracting visual noise
- Don't use pure black (#000000) for borders or backgrounds → Use dark gray (#374151) for better contrast

### Decision Matrix

| Scenario | Use This Variant | Reason |
|----------|------------------|--------|
| User is logged in and active (dark mode) | Online (enhanced Sakura pink) | Immediate availability with improved visibility on dark backgrounds |
| User is idle for 5+ minutes (dark mode) | Away (enhanced Amber) | Suggests delayed response with strong contrast |
| User is in a meeting or on a call (dark mode) | Busy (enhanced Red) | Discourages interruption with high visibility |
| User explicitly sets DND mode (dark mode) | Do Not Disturb (enhanced Red with white line) | Strongest signal with maximum contrast |
| User logged out or disconnected (dark mode) | Offline (lighter Gray #9CA3AF) | No expectation of immediate response, visible on dark surfaces |
| Status data is loading (dark mode) | Unknown (medium-light gray pulsing) | Temporary state while fetching data |
| Presence service is unavailable | Omit badge entirely | Avoid showing incorrect status |
| Showing availability in dark team list | Small (12px) with enhanced shadow | Standard compact representation with depth |
| Large profile card in dark hero section | Medium (16px) or Large (24px) standalone | Prominent display with strong contrast |
| Dark mobile app with limited space | Extra Small (8px) with enhanced shadow and touch target | Preserves space while maintaining visibility |

## 📱 Platform-Specific Adaptations

### Mobile (≤768px)
- **Size override:** Minimum badge size increases to 12×12px for visibility on small screens
- **Touch target:** Expand interactive area to 48×48px minimum with transparent padding
- **Layout changes:** Always show badge; hide optional label text to save space, show on long-press instead
- **Animation:** Reduce pulsing animation frequency to conserve battery (3-second interval instead of 2-second)
- **Positioning:** Increase overlap offset to -3px on avatars to ensure visibility at smaller sizes
- **Shadow:** Stronger shadow (opacity 0.5) for better depth perception on mobile dark interfaces

### Desktop (>768px)
- **Size override:** Use standard 12×12px for compact interfaces, 16×16px for spacious layouts
- **Mouse interactions:** Show dark-styled hover tooltip after 500ms delay with status name and optional last-active timestamp
- **Label option:** Display optional text label with light text on dark background inline for extra clarity in list views
- **Animation:** Full 2-second pulse animation with subtle glow effect allowed for online status
- **Context menu:** Right-click on presence badge (if interactive) opens user profile or communication options

### Dark Mode (Primary Documentation)
- **Color shifts:** Increase saturation of Online (pink), Away (amber), and Busy (red) by 10% for better visibility
- **Border adaptation:** Use dark gray border (#374151) consistently to ensure contrast with both badges and dark backgrounds
- **Contrast boost:** Ensure all status colors meet 3:1 contrast ratio against typical dark backgrounds (#1F2937) and 3:1 against dark gray border
- **Shadow adjustment:** Increase shadow opacity from 0.1-0.15 (light mode) to 0.4-0.6 (dark mode) for better depth perception
- **Label styling:** Use dark gray background (#374151) with light gray text (#F3F4F6) for readability
- **Glow effect:** Add subtle outer glow (1-2px spread) to online and busy states for enhanced prominence

## 🏭 ERP-Specific Guidelines

### Dashboard (Dark) - Team Availability Widget
- **Variant:** Online, Away, Busy, Offline states with enhanced saturation
- **Size:** Small (12×12px) overlaid on 48×48px avatar thumbnails with stronger shadows
- **Placement:** Bottom-right corner of each team member avatar in grid layout
- **Quantity:** Up to 20 team members visible in widget, scrollable for larger teams
- **Special notes:** Show aggregate count with light text on dark background ("5 online, 2 away, 3 offline") at widget header; clicking badge opens dark-themed user profile modal

### Order Management (Dark) - Sales Representative Assignment
- **Variant:** Online, Busy, Offline (prioritize available reps) with enhanced colors
- **Size:** Small (12×12px) inline with representative name in dark-styled dropdown list
- **Placement:** Left side of name text with 8px gap in dark assignment dropdown
- **Quantity:** 10-50 representatives in dropdown, sorted by availability (online first)
- **Special notes:** Disable selection of offline representatives with dark tooltip "Currently unavailable"; auto-refresh every 15 seconds; use lighter offline gray for visibility

### Floor Taskboard (Dark) - Operator Status Column
- **Variant:** Online, Busy, Away (real-time production floor monitoring) with enhanced contrast
- **Size:** Medium (16×16px) standalone in dedicated status column with strong shadows
- **Placement:** Dedicated "Status" column in dark task table, centered vertically
- **Quantity:** 20-100 operators visible in scrolling table view
- **Special notes:** Critical for night-shift monitoring; color-code row backgrounds (subtle dark tint) to match status for quick scanning; show timestamp on hover with dark tooltip ("Online since 20:15")

### Quality Control (Dark) - Inspector Assignment Interface
- **Variant:** Online, Busy, Offline with pulsing animation and glow for newly available inspectors
- **Size:** Small (12×12px) overlaid on 40×40px avatars in horizontal carousel with enhanced shadows
- **Placement:** Bottom-right of avatar in inspector carousel at top of dark QC dashboard
- **Quantity:** 5-10 inspectors visible in carousel, horizontal scroll for more
- **Special notes:** Pulse animation with subtle glow for 10 seconds when inspector transitions from busy to online; play subtle notification sound; use enhanced pink for high visibility

### Maintenance Module (Dark) - Technician Dispatch Board
- **Variant:** Online, Busy, DND, Away (critical for emergency night dispatch) with maximum contrast
- **Size:** Large (24×24px) in prominent technician cards on dark dispatch board
- **Placement:** Top-right corner of each technician card in Kanban-style board
- **Quantity:** 10-30 technicians across multiple columns (Available, Assigned, En Route, On Site)
- **Special notes:** DND status prevents auto-assignment by dispatch system; show location and ETA on dark hover tooltip; integrate with mobile GPS; use bright red with strong shadow for critical visibility

### Customer Service Portal (Dark) - Agent Availability Grid
- **Variant:** Online, Busy, Away, Offline (chat/call routing) with enhanced saturation
- **Size:** Medium (16×16px) in list view, Large (24×24px) in grid view with strong shadows
- **Placement:** Next to agent name and ID in dark support ticket assignment interface
- **Quantity:** 20-100 agents in scrollable list or grid
- **Special notes:** Show active ticket count on dark hover tooltip ("Busy - 3 active tickets"); auto-route new tickets to online agents; display average response time with light text

## 🔗 Related Components

**Often used together:**
- **Avatar (Dark):** Presence badge is almost always overlaid on dark-themed user avatar components to show identity + status
- **Persona (Dark):** Extended dark user identity component that combines avatar, name, secondary text, and presence badge
- **Counter Badge (Dark):** May appear alongside presence badge to show unread message count or notifications
- **Tooltip (Dark):** Dark-styled hover tooltip provides additional context (status name, last active time, custom status message)
- **Dropdown Menu (Dark):** Interactive presence badge may trigger dark status selector dropdown for user to change their own status

**Alternatives:**
- Use **Status Badge (Dark)** when showing task/process states (pending, completed, failed) rather than human availability
- Use **Health Indicator (Dark)** for system/device connectivity (online/offline) rather than user presence
- Use **Counter Badge (Dark)** for notification counts, not status indication
- Use **Icon (Dark)** (single color) if real-time presence is not critical and static status is sufficient

## 📊 Component Checklist

- [ ] Badge is perfectly circular with consistent diameter (8px, 12px, 16px, or 24px)
- [ ] Dark gray border is present (1.5-3px depending on size, using gray.700 #374151)
- [ ] All five status colors have enhanced saturation (+10%) for dark mode visibility
- [ ] DND variant includes white horizontal line icon centered in badge
- [ ] Offline status uses lighter gray (#9CA3AF) for visibility on dark backgrounds
- [ ] Contrast ratios meet WCAG targets (3:1 for badge, 4.5:1 for label text in dark mode)
- [ ] Shadow opacity is enhanced (0.4-0.6) compared to light mode (0.1-0.15)
- [ ] Touch targets meet minimum sizes (32×32px desktop, 48×48px mobile)
- [ ] Keyboard navigation works with bright focus ring visible on dark backgrounds
- [ ] Screen reader announces status correctly with aria-label including current state
- [ ] Status updates trigger polite live region announcement without interrupting user
- [ ] Dark mode tokens applied with enhanced saturation and dark gray borders
- [ ] Loading/unknown state shows pulsing animation with medium-light gray
- [ ] Stale data warning appears with orange border and dark-styled tooltip
- [ ] Badge scales proportionally with avatar size (maintain visual balance)
- [ ] Hover tooltip appears with light text on dark background showing status name
- [ ] Badge positioning is consistent (bottom-right corner when overlaid on avatar)
- [ ] Optional label text uses light gray text on dark gray background for clarity
- [ ] Pulsing animation includes subtle glow effect for online status in critical contexts
- [ ] Status transition animations are smooth with enhanced glow during cross-fade
- [ ] Error state is handled gracefully with appropriate dark styling
- [ ] Component integrates with real-time presence service with <30-second update intervals

---
*Presence Badge (Dark Mode) Specification | Framework-Agnostic | v1.0*