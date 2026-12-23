# Persona (Dark Mode)
> Composite user identity component combining avatar, name, secondary text, and optional presence badge for rich user representation - optimized for dark interfaces

## 🎯 Purpose & Usage

**What it is:** A structured layout component that displays comprehensive user identity information by combining an avatar image, primary text (name/title), secondary text (role/email/status message), and optional presence indicator into a cohesive, recognizable unit, specifically optimized for dark backgrounds with enhanced contrast.

**When to use:**
- Display user profiles in dark-themed lists, directories, or contact interfaces
- Show current user identity in dark application headers or account menus
- Represent team members in dark project cards, assignment interfaces, or collaboration tools
- Display message senders in dark chat interfaces or comment threads
- Show assigned personnel in dark task cards, work orders, or tickets
- Present user information in dark search results or autocomplete dropdowns
- Display operator/technician identity in dark workforce management interfaces

**When NOT to use:**
- When only avatar is needed without text → Use Avatar component alone
- For non-human entities (machines, locations) → Use custom card layout instead
- When space is extremely limited → Use Avatar + Counter Badge or Presence Badge only
- For decorative user representations → Use Avatar component
- When identity is secondary to other information → Use inline text with small avatar

**ERP Context:**
- **Dashboard (Dark):** Current user persona in dark header navigation with name, role, and online status
- **Order Management (Dark):** Sales representative persona on dark order cards with name, department, and availability
- **Floor Taskboard (Dark):** Operator persona on dark task assignments with employee ID, shift, and presence status
- **Quality Control (Dark):** Inspector persona in dark QC assignment interface with name, certification level, and availability
- **Maintenance (Dark):** Technician persona in dark dispatch board with name, specialization, location, and online status
- **Customer Service (Dark):** Agent persona in dark ticket assignment with name, team, current workload, and availability

## 🎨 Visual Properties

### Appearance Variants

#### Horizontal (Default)
- **Visual description:** Avatar on left, text stacked vertically on right with light text colors, presence badge overlaid on avatar bottom-right
- **Purpose:** Standard layout for dark lists, cards, and most interfaces with balanced space usage
- **Token names:** `persona.horizontal.gap` (12px), `persona.text.gap` (4px), `persona.padding`
- **Priority level:** High - Primary layout pattern for 90% of use cases in dark mode

#### Vertical (Centered)
- **Visual description:** Avatar centered at top, light text centered below avatar, presence badge overlaid on avatar
- **Purpose:** Dark profile cards, team grids, or promotional displays requiring centered alignment
- **Token names:** `persona.vertical.gap` (8px), `persona.text.gap` (4px), `persona.padding`
- **Priority level:** Medium - Specialized layout for specific UI patterns

#### Compact (Dense)
- **Visual description:** Small avatar (32px), single-line light text (name only or truncated), tight spacing
- **Purpose:** Dense dark tables, narrow sidebars, or mobile interfaces with space constraints
- **Token names:** `persona.compact.gap` (8px), `persona.compact.padding`
- **Priority level:** Medium - Space-constrained dark environments

#### Expanded (Detailed)
- **Visual description:** Large avatar (64px+), multi-line secondary text with medium gray color, additional metadata (badges, timestamps)
- **Purpose:** Dark profile pages, detailed contact cards, or hero sections requiring comprehensive information
- **Token names:** `persona.expanded.gap` (16px), `persona.text.gap` (6px), `persona.padding`
- **Priority level:** Medium - High-information contexts in dark mode

### Size Options

#### Small (32px avatar)
- **Avatar:** 32×32px circular or square
- **Primary text:** Body Small (12px), 600 weight, single line with ellipsis, light gray color
- **Secondary text:** Body XSmall (10px), 400 weight, single line with ellipsis, medium gray color
- **Presence badge:** 8×8px dot overlaid on avatar with enhanced saturation
- **Layout gap:** 8px between avatar and text
- **Use case:** Dense dark lists, compact tables, mobile navigation drawers

#### Medium (48px avatar)
- **Avatar:** 48×48px circular or square
- **Primary text:** Body Medium (14px), 600 weight, single line with ellipsis, light gray color
- **Secondary text:** Body Small (12px), 400 weight, up to 2 lines with ellipsis, medium gray color
- **Presence badge:** 12×12px dot overlaid on avatar with enhanced saturation
- **Layout gap:** 12px between avatar and text
- **Use case:** Standard dark lists, cards, default size for most dark interfaces

#### Large (64px avatar)
- **Avatar:** 64×64px circular or square
- **Primary text:** Heading H6 (16px), 600 weight, single line with ellipsis, light gray color
- **Secondary text:** Body Medium (14px), 400 weight, up to 2 lines with ellipsis, medium gray color
- **Presence badge:** 16×16px dot overlaid on avatar with enhanced saturation
- **Layout gap:** 16px between avatar and text
- **Use case:** Dark profile cards, prominent user displays, header navigation

#### Extra Large (96px avatar)
- **Avatar:** 96×96px circular or square
- **Primary text:** Heading H5 (18px), 600 weight, single line with ellipsis, light gray color
- **Secondary text:** Body Large (16px), 400 weight, up to 3 lines with ellipsis, medium gray color
- **Presence badge:** 20×20px dot overlaid on avatar with enhanced saturation
- **Layout gap:** 20px between avatar and text
- **Use case:** Dark profile pages, hero sections, detailed contact cards

### Color Tokens

| Element | Light Mode Token | Dark Mode Token | Description |
|---------|------------------|-----------------|-------------|
| Primary text color | `persona.primary.text` | `persona.primary.text.dark` | Light gray (#F3F4F6, gray-100) for name/title |
| Secondary text color | `persona.secondary.text` | `persona.secondary.text.dark` | Medium gray (#9CA3AF, gray-400) for role/email/metadata |
| Background (hover) | `persona.background.hover` | `persona.background.hover.dark` | Dark gray (#1F2937, gray-800) for interactive personas |
| Background (pressed) | `persona.background.pressed` | `persona.background.pressed.dark` | Darker gray (#111827, gray-900) for active state |
| Background (selected) | `persona.background.selected` | `persona.background.selected.dark` | Dark Sakura pink tint (pink-900 20% opacity) for selected state |
| Border (focus) | `persona.border.focus` | `persona.border.focus.dark` | Bright brand accent for keyboard focus visibility |
| Divider (optional) | `persona.divider` | `persona.divider.dark` | Dark gray (#374151, gray-700) for separating personas |
| Badge background | `persona.badge.background` | `persona.badge.background.dark` | For custom metadata badges |
| Badge text | `persona.badge.text` | `persona.badge.text.dark` | For custom metadata badges |
| Skeleton loading | `persona.skeleton.base` | `persona.skeleton.base.dark` | Dark gray (#374151, gray-700) for loading state |
| Skeleton highlight | `persona.skeleton.highlight` | `persona.skeleton.highlight.dark` | Medium gray (#4B5563, gray-600) for shimmer effect |

## 🔄 States & Behaviors

### State: Default
- **Visual change:** Persona displays with avatar, light primary text, medium gray secondary text, and optional enhanced presence badge in standard layout
- **Trigger:** Initial render with user data
- **Duration:** Persistent until interaction or state change
- **Tokens:** Dark mode text colors, no background, enhanced presence badge visible if applicable

### State: Hover (Interactive)
- **Visual change:** Background changes to dark gray, cursor becomes pointer, subtle scale on avatar (102%)
- **Trigger:** Mouse cursor enters persona area on clickable persona
- **Duration:** Persistent while hovering, 150ms transition
- **Tokens:** `persona.background.hover.dark`, `persona.avatar.hover.scale`, `persona.transition.duration`

### State: Pressed (Interactive)
- **Visual change:** Background darkens to darker gray, avatar scales to 98%, slight downward shift (1px)
- **Trigger:** Mouse down or touch start on clickable persona
- **Duration:** 100ms press animation
- **Tokens:** `persona.background.pressed.dark`, `persona.pressed.scale`, `persona.pressed.shift`

### State: Focus (Interactive)
- **Visual change:** 2px bright focus ring appears around entire persona with 2px offset, using bright brand accent color
- **Trigger:** Keyboard navigation focuses on interactive persona
- **Duration:** Persistent while focused
- **Tokens:** `focus.ring.color.dark`, `focus.ring.width`, `focus.ring.offset`

### State: Selected
- **Visual change:** Background changes to dark Sakura pink tint (20% opacity), optional checkmark icon appears at top-right
- **Trigger:** User selects persona in multi-select list or marks as active choice
- **Duration:** Persistent while selected
- **Tokens:** `persona.background.selected.dark`, `persona.selected.icon.dark`, `persona.selected.border.dark`

### State: Disabled
- **Visual change:** Entire persona opacity reduced to 40% (lower than light mode), avatar grayscale filter applied, text muted
- **Trigger:** User is inactive, unavailable, or action is not permitted
- **Duration:** Persistent while disabled
- **Tokens:** `persona.disabled.opacity.dark`, `persona.disabled.filter`, `persona.disabled.text.dark`

### State: Loading (Skeleton)
- **Visual change:** Avatar shows dark gray circle with pulsing shimmer, text lines show dark gray bars with lighter shimmer animation
- **Trigger:** Data is being fetched or component is in loading state
- **Duration:** Repeating shimmer animation until data loads, timeout after 10 seconds to error state
- **Tokens:** `persona.skeleton.base.dark`, `persona.skeleton.highlight.dark`, `persona.skeleton.animation.duration`

### State: Error (Failed to Load)
- **Visual change:** Avatar shows error placeholder icon (user silhouette on dark gray), text shows "Failed to load" message in medium gray
- **Trigger:** User data fetch fails or avatar image fails to load
- **Duration:** Persistent until retry succeeds or user dismisses
- **Tokens:** `persona.error.avatar.background.dark`, `persona.error.avatar.icon.dark`, `persona.error.text.dark`

### State: Offline (Presence Integration)
- **Visual change:** Enhanced presence badge shows lighter offline gray, secondary text may update to show "Last seen" timestamp
- **Trigger:** User's presence status changes to offline
- **Duration:** Persistent while user is offline
- **Tokens:** Enhanced presence badge dark tokens, `persona.secondary.text.dark` for timestamp

### State: Updating (Presence Change)
- **Visual change:** Enhanced presence badge animates scale (110%) and cross-fades to new status color over 300ms with glow
- **Trigger:** Real-time presence update received
- **Duration:** 300ms transition animation
- **Tokens:** `presence.transition.duration`, `presence.transition.scale`, `presence.transition.glow.dark`

### State: Dragging (Drag-and-Drop)
- **Visual change:** Persona lifts with stronger shadow, opacity 85%, rotates slightly (2 degrees), cursor changes to grab
- **Trigger:** User initiates drag operation on draggable persona
- **Duration:** Persistent while dragging, 200ms lift animation
- **Tokens:** `persona.drag.shadow.dark`, `persona.drag.opacity.dark`, `persona.drag.rotate`, `persona.drag.cursor`

## 📐 Layout & Spacing

**Internal Spacing (Horizontal Layout):**
- Gap between avatar and text stack: 8px (small), 12px (medium), 16px (large), 20px (extra large)
- Gap between primary and secondary text: 4px (small/medium), 6px (large/extra large)
- Padding around entire persona (interactive only): 8px (small), 12px (medium), 16px (large)
- Text container aligns vertically centered with avatar center

**Internal Spacing (Vertical Layout):**
- Gap between avatar and text stack: 8px (all sizes)
- Gap between primary and secondary text: 4px (small/medium), 6px (large/extra large)
- Padding around entire persona: 12px (small), 16px (medium), 20px (large)
- All elements horizontally centered

**External Spacing:**
- Margin between personas in list: 0px (use dividers) or 8px (without dividers)
- Minimum clearance from container edge: 12px (`spacing.md`)
- When in card: 16px padding from card edge to persona
- When in grid: 16px gap between persona cards

**Sizing Constraints:**
- Minimum width (horizontal): Avatar size + gap + 120px text width
- Maximum width (horizontal): Avatar size + gap + 400px text width, then text wraps or truncates
- Primary text: Single line with ellipsis overflow (always)
- Secondary text: 1-3 lines depending on size, then ellipsis overflow
- Avatar: Always maintains aspect ratio (1:1 for circle, specified ratio for custom shapes)

## ♿ Accessibility Requirements

**Contrast Ratios:**
- Desktop: Primary text (light gray #F3F4F6) to dark background must achieve 4.5:1 minimum (WCAG AA)
- Desktop: Secondary text (medium gray #9CA3AF) to dark background must achieve 4.5:1 minimum (WCAG AA)
- Mobile: Target 7:1 contrast ratio (WCAG AAA) by lightening text colors if needed
- Selected state: Ensure primary text maintains 4.5:1 contrast against dark pink tinted background
- Disabled state: Acceptable to fall below 4.5:1 as component is inactive
- Focus ring: Bright accent color must achieve 3:1 contrast against dark backgrounds

**Keyboard Navigation:**
- Tab: Moves focus to persona if interactive (single focusable element)
- Enter/Space: Activates persona action (opens profile, selects user, initiates action)
- Escape: Closes any opened menu or modal triggered by persona activation
- Arrow keys: Navigate between personas in list (when implemented as focus management pattern)
- Persona must have minimum 2px bright focus ring with sufficient contrast on dark backgrounds

**Screen Reader:**
- Required ARIA attributes: `role="button"` if interactive, `role="group"` if non-interactive
- Provide comprehensive label: `aria-label="John Smith, Senior Developer, Online"` combining all visible information
- If presence badge is present: Include status in label ("Online", "Away", "Offline")
- If secondary text is metadata: Ensure it's part of accessible name or use `aria-describedby`
- For avatar image: `alt="John Smith"` matching primary text
- Loading state: `aria-busy="true"` and `aria-label="Loading user information"`
- Error state: `aria-label="Failed to load user information"`
- Dark mode does not change screen reader behavior

**Touch Targets:**
- Desktop: Entire persona is interactive area, minimum 32×32px height
- Mobile: Entire persona is touch target, minimum 48×48px height
- Small personas (32px avatar): Add 8px vertical padding to reach 48px minimum height
- Ensure adequate spacing between personas in lists (minimum 4px gap) to prevent mis-taps

## 🎯 Usage Rules

### Mandatory Rules

1. **Use light text colors on dark backgrounds:** Primary text must be light gray (gray-100), secondary text medium gray (gray-400) for sufficient contrast
2. **Enhance presence badge saturation:** All presence badge colors must have +10% saturation compared to light mode for visibility
3. **Increase shadow strength:** Shadows must be 2-3× stronger (0.5-0.7 opacity) than light mode for depth perception on dark surfaces

### Best Practices

✅ **Do:**
- Use horizontal layout for lists and standard dark interfaces (90% of cases)
- Use vertical layout only for grids, profile cards, or centered displays
- Truncate long names with ellipsis and provide full name on dark hover tooltip
- Show enhanced presence badge when real-time availability is relevant (chat, collaboration tools)
- Use medium gray secondary text for role, department, or other identifying information
- Maintain consistent persona sizes within same interface section
- Combine with Counter Badge (dark) to show unread message count from that user
- Use dark skeleton loading state while fetching user data
- Provide alt text for avatar matching user's name
- Use dark gray hover background for interactive personas

❌ **Don't:**
- Don't use the same text colors as light mode → Use light gray for primary, medium gray for secondary
- Don't use light backgrounds on dark personas → Use dark gray for hover/pressed states
- Don't use low-contrast secondary text → Ensure 4.5:1 contrast ratio minimum
- Don't show persona without at least avatar + name → Incomplete identity representation
- Don't use more than 3 lines of text total → Creates excessive vertical space
- Don't mix circular and square avatars in same list → Inconsistent visual language
- Don't use tiny avatars (< 32px) with persona → Loses recognizability
- Don't make persona clickable without clear affordance (hover state) → Confusing interaction
- Don't use vertical layout in narrow containers → Wastes horizontal space

### Decision Matrix

| Scenario | Use This Variant | Reason |
|----------|------------------|--------|
| User list in dark sidebar | Horizontal, Small (32px) | Space-efficient, scannable list with light text |
| Team members on dark project card | Horizontal, Medium (48px) | Balanced information and space |
| Current user in dark header | Horizontal, Medium/Large (48-64px) | Prominent identity display |
| Dark profile page hero section | Vertical, Extra Large (96px) | Centered, detailed presentation |
| Team directory grid (dark) | Vertical, Medium/Large (48-64px) | Uniform grid layout |
| Dark chat message sender | Horizontal, Small/Medium (32-48px) | Inline with message content |
| Dark task assignment dropdown | Horizontal, Small (32px) with enhanced presence | Compact selection list |
| Contact search results (dark) | Horizontal, Medium (48px) | Clear, scannable results |
| Dark mobile navigation drawer | Horizontal, Medium (48px) | Adequate touch target size |
| Dark desktop table row | Horizontal, Small/Medium (32-48px) | Fits row height constraints |

## 📱 Platform-Specific Adaptations

### Mobile (≤768px)
- **Size override:** Minimum avatar size increases to 40px for visibility and touch targets
- **Touch target:** Entire persona height expands to 56px minimum with additional padding
- **Layout changes:** Always use horizontal layout; vertical layout wastes limited vertical space
- **Typography:** Reduce font sizes by 1 step (Medium → Small, Small → XSmall) if space is constrained
- **Truncation:** More aggressive text truncation (1 line secondary text maximum)
- **Presence badge:** Ensure 12×12px minimum size with enhanced saturation for visibility
- **Shadow:** Stronger shadow (opacity 0.6) for better depth perception on mobile dark interfaces

### Desktop (>768px)
- **Size override:** Use medium (48px) as default size for most dark interfaces
- **Mouse interactions:** Show dark hover background and tooltip with full text if truncated
- **Typography:** Use standard sizes with light colors (Body Small 12px, Body Medium 14px, Heading H6 16px)
- **Multi-line:** Allow up to 2-3 lines of secondary text depending on size
- **Context menu:** Right-click on persona may open dark-styled user actions menu (view profile, message, assign)

### Dark Mode (Primary Documentation)
- **Text colors:** Primary text to light gray (gray-100 #F3F4F6), secondary text to medium gray (gray-400 #9CA3AF)
- **Hover background:** Dark gray (gray-800 #1F2937) instead of light gray
- **Pressed background:** Darker gray (gray-900 #111827) for active state
- **Selected background:** Dark Sakura pink tint (pink-900 with 20% opacity) for visibility
- **Focus ring:** Bright brand accent color for visibility on dark backgrounds
- **Skeleton loading:** Darker gray shades (gray-700 base, gray-600 highlight) with shimmer
- **Dividers:** Dark gray (gray-700 #374151) for separating personas in lists
- **Presence badges:** Enhanced saturation (+10%) and appropriate dark borders for all status colors
- **Shadow enhancement:** Increase shadow opacity from 0.1-0.15 (light mode) to 0.5-0.7 (dark mode)

## 🏭 ERP-Specific Guidelines

### Dashboard (Dark) - Current User Header
- **Variant:** Horizontal layout
- **Size:** Medium (48px avatar) or Large (64px avatar) depending on header height
- **Placement:** Top-right corner of dark header navigation, aligned right
- **Quantity:** Single persona showing current logged-in user
- **Special notes:** Clickable to open dark account menu; show enhanced presence badge if collaboration features enabled; secondary text shows user role or department in medium gray; include dropdown arrow icon to indicate menu

### Order Management (Dark) - Sales Representative Cards
- **Variant:** Horizontal layout with enhanced presence badge
- **Size:** Medium (48px avatar)
- **Placement:** Within dark order card, below order details section
- **Quantity:** One persona per order showing assigned sales rep
- **Special notes:** Show rep name in light gray, department in medium gray, and availability; clickable to view rep profile or reassign order; enhanced presence badge indicates if rep is available for questions; secondary text includes phone extension

### Floor Taskboard (Dark) - Operator Task Assignments
- **Variant:** Horizontal layout with enhanced presence badge and counter badge
- **Size:** Small (32px avatar) for compact task cards
- **Placement:** Bottom section of dark task card or in dedicated "Assigned To" column
- **Quantity:** 1-3 personas per task (may show multiple operators)
- **Special notes:** Show operator employee ID and shift in medium gray secondary text; enhanced presence badge shows online/busy/away status; counter badge shows operator's current active task count; draggable for reassignment with stronger shadow effect

### Quality Control (Dark) - Inspector Assignment Interface
- **Variant:** Horizontal layout with enhanced presence badge
- **Size:** Medium (48px avatar) in list view, Large (64px) in detailed view
- **Placement:** Scrollable dark list of available inspectors with filter/search at top
- **Quantity:** 10-50 inspectors in list, sorted by availability
- **Special notes:** Show inspector name in light gray, certification level ("Level 2 QC Inspector") in medium gray, and availability; enhanced presence badge critical for real-time availability; show current workload in secondary text ("2 active inspections"); clicking selects inspector for assignment with dark hover background

### Maintenance Module (Dark) - Technician Dispatch Board
- **Variant:** Horizontal layout in list view, Vertical layout in grid/card view
- **Size:** Medium (48px) for list, Large (64px) for cards
- **Placement:** Kanban-style dark board with columns for Available, Assigned, En Route, On Site
- **Quantity:** 10-30 technicians across multiple columns
- **Special notes:** Show technician name in light gray, specialization ("HVAC Specialist") in medium gray, and location; enhanced presence badge shows online/busy/DND status; secondary text includes ETA or current job site; draggable between columns with strong shadow for status updates; click to view technician details or assign to work order

### Customer Service (Dark) - Agent Assignment Interface
- **Variant:** Horizontal layout with enhanced presence badge and metadata badges
- **Size:** Medium (48px avatar)
- **Placement:** Agent list in dark ticket assignment sidebar or modal
- **Quantity:** 20-100 agents, filterable by team/status/workload
- **Special notes:** Show agent name in light gray, team ("Tier 1 Support") in medium gray, and current status; enhanced presence badge indicates availability; secondary text shows current active ticket count and average response time; additional dark-styled badge shows language skills ("EN, ES"); auto-assign to online agents with lowest workload; click to manually assign ticket with dark hover background

### Team Directory (Dark) - Employee Search
- **Variant:** Horizontal layout
- **Size:** Medium (48px avatar) in list results, Large (64px) in profile view
- **Placement:** Dark search results list with highlight on matching text
- **Quantity:** Variable, paginated results (20 per page)
- **Special notes:** Show employee name in light gray, department and job title in medium gray; searchable by name, email, department, or role; click to view full employee profile; show enhanced presence badge if real-time collaboration features are active; highlight search query matches with bright accent color

## 🔗 Related Components

**Often used together:**
- **Avatar (Dark):** Core sub-component of dark persona, displays user image or initials
- **Presence Badge (Dark):** Enhanced badge overlaid on avatar to show real-time availability status
- **Counter Badge (Dark):** May appear on persona to show unread messages from that user
- **Button (Dark):** Persona may be wrapped in dark button for clickable interactions
- **Dropdown Menu (Dark):** Triggered by clicking persona to show dark-styled user actions or account menu
- **Tooltip (Dark):** Shows full text in dark tooltip if name or secondary text is truncated
- **Tag/Badge (Dark):** Additional dark metadata badges (skills, roles, certifications) may appear below secondary text

**Alternatives:**
- Use **Avatar (Dark) alone** when space is limited and name is shown elsewhere or not needed
- Use **Avatar + Text (inline, dark)** for extremely compact representations without secondary information
- Use **Custom Card (Dark)** for complex user profiles with many data fields beyond persona scope
- Use **List Item with Avatar (Dark)** when persona is part of larger list item with additional actions/content

## 📊 Component Checklist

- [ ] Avatar is present with correct size (32px, 48px, 64px, or 96px)
- [ ] Primary text (name/title) uses light gray color (gray-100) for dark mode
- [ ] Primary text truncates with ellipsis if too long and shows dark tooltip on hover
- [ ] Secondary text uses medium gray color (gray-400) and provides useful context
- [ ] Secondary text respects line limits (1-3 lines) and truncates with ellipsis
- [ ] Layout direction is consistent within interface section (all horizontal or all vertical)
- [ ] Enhanced presence badge overlaid on avatar bottom-right if real-time status is relevant
- [ ] Avatar and text are properly aligned (centered vertically in horizontal layout)
- [ ] Contrast ratios meet WCAG targets (4.5:1 for text against dark backgrounds)
- [ ] Touch targets meet minimum sizes (32×32px desktop, 48×48px mobile)
- [ ] Keyboard navigation works with bright focus ring visible on dark backgrounds
- [ ] Screen reader announces comprehensive label including name, role, and status
- [ ] Avatar alt text matches user's name
- [ ] Dark mode tokens applied with light text and dark background colors
- [ ] Shadow opacity is enhanced (0.5-0.7) compared to light mode
- [ ] Loading state shows dark skeleton with shimmer animation (gray-700 base, gray-600 highlight)
- [ ] Error state handles failed data fetch or image load gracefully with dark styling
- [ ] Hover state provides dark gray background for interactive personas
- [ ] Selected state uses dark Sakura pink tinted background (20% opacity)
- [ ] Disabled state reduces opacity to 40% and applies grayscale filter
- [ ] Spacing between avatar and text is consistent with size variant
- [ ] Component handles long names and text gracefully with truncation
- [ ] Draggable personas show lift effect with stronger shadow and appropriate cursor

---
*Persona (Dark Mode) Specification | Framework-Agnostic | v1.0*