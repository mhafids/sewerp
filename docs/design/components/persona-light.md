# Persona
> Composite user identity component combining avatar, name, secondary text, and optional presence badge for rich user representation

## 🎯 Purpose & Usage

**What it is:** A structured layout component that displays comprehensive user identity information by combining an avatar image, primary text (name/title), secondary text (role/email/status message), and optional presence indicator into a cohesive, recognizable unit.

**When to use:**
- Display user profiles in lists, directories, or contact interfaces
- Show current user identity in application headers or account menus
- Represent team members in project cards, assignment interfaces, or collaboration tools
- Display message senders in chat interfaces or comment threads
- Show assigned personnel in task cards, work orders, or tickets
- Present user information in search results or autocomplete dropdowns
- Display operator/technician identity in workforce management interfaces

**When NOT to use:**
- When only avatar is needed without text → Use Avatar component alone
- For non-human entities (machines, locations) → Use custom card layout instead
- When space is extremely limited → Use Avatar + Counter Badge or Presence Badge only
- For decorative user representations → Use Avatar component
- When identity is secondary to other information → Use inline text with small avatar

**ERP Context:**
- **Dashboard:** Current user persona in header navigation with name, role, and online status
- **Order Management:** Sales representative persona on order cards with name, department, and availability
- **Floor Taskboard:** Operator persona on task assignments with employee ID, shift, and presence status
- **Quality Control:** Inspector persona in QC assignment interface with name, certification level, and availability
- **Maintenance:** Technician persona in dispatch board with name, specialization, location, and online status
- **Customer Service:** Agent persona in ticket assignment with name, team, current workload, and availability

## 🎨 Visual Properties

### Appearance Variants

#### Horizontal (Default)
- **Visual description:** Avatar on left, text stacked vertically on right, presence badge overlaid on avatar bottom-right
- **Purpose:** Standard layout for lists, cards, and most interfaces with balanced space usage
- **Token names:** `persona.horizontal.gap` (12px), `persona.text.gap` (4px), `persona.padding`
- **Priority level:** High - Primary layout pattern for 90% of use cases

#### Vertical (Centered)
- **Visual description:** Avatar centered at top, text centered below avatar, presence badge overlaid on avatar
- **Purpose:** Profile cards, team grids, or promotional displays requiring centered alignment
- **Token names:** `persona.vertical.gap` (8px), `persona.text.gap` (4px), `persona.padding`
- **Priority level:** Medium - Specialized layout for specific UI patterns

#### Compact (Dense)
- **Visual description:** Small avatar (32px), single-line text (name only or truncated), tight spacing
- **Purpose:** Dense tables, narrow sidebars, or mobile interfaces with space constraints
- **Token names:** `persona.compact.gap` (8px), `persona.compact.padding`
- **Priority level:** Medium - Space-constrained environments

#### Expanded (Detailed)
- **Visual description:** Large avatar (64px+), multi-line secondary text, additional metadata (badges, timestamps)
- **Purpose:** Profile pages, detailed contact cards, or hero sections requiring comprehensive information
- **Token names:** `persona.expanded.gap` (16px), `persona.text.gap` (6px), `persona.padding`
- **Priority level:** Medium - High-information contexts

### Size Options

#### Small (32px avatar)
- **Avatar:** 32×32px circular or square
- **Primary text:** Body Small (12px), 600 weight, single line with ellipsis
- **Secondary text:** Body XSmall (10px), 400 weight, single line with ellipsis
- **Presence badge:** 8×8px dot overlaid on avatar
- **Layout gap:** 8px between avatar and text
- **Use case:** Dense lists, compact tables, mobile navigation drawers

#### Medium (48px avatar)
- **Avatar:** 48×48px circular or square
- **Primary text:** Body Medium (14px), 600 weight, single line with ellipsis
- **Secondary text:** Body Small (12px), 400 weight, up to 2 lines with ellipsis
- **Presence badge:** 12×12px dot overlaid on avatar
- **Layout gap:** 12px between avatar and text
- **Use case:** Standard lists, cards, default size for most interfaces

#### Large (64px avatar)
- **Avatar:** 64×64px circular or square
- **Primary text:** Heading H6 (16px), 600 weight, single line with ellipsis
- **Secondary text:** Body Medium (14px), 400 weight, up to 2 lines with ellipsis
- **Presence badge:** 16×16px dot overlaid on avatar
- **Layout gap:** 16px between avatar and text
- **Use case:** Profile cards, prominent user displays, header navigation

#### Extra Large (96px avatar)
- **Avatar:** 96×96px circular or square
- **Primary text:** Heading H5 (18px), 600 weight, single line with ellipsis
- **Secondary text:** Body Large (16px), 400 weight, up to 3 lines with ellipsis
- **Presence badge:** 20×20px dot overlaid on avatar
- **Layout gap:** 20px between avatar and text
- **Use case:** Profile pages, hero sections, detailed contact cards

### Color Tokens

| Element | Light Mode Token | Dark Mode Token | Description |
|---------|------------------|-----------------|-------------|
| Primary text color | `persona.primary.text` | `persona.primary.text.dark` | Gray-900 for name/title |
| Secondary text color | `persona.secondary.text` | `persona.secondary.text.dark` | Gray-600 for role/email/metadata |
| Background (hover) | `persona.background.hover` | `persona.background.hover.dark` | Gray-50 for interactive personas |
| Background (pressed) | `persona.background.pressed` | `persona.background.pressed.dark` | Gray-100 for active state |
| Background (selected) | `persona.background.selected` | `persona.background.selected.dark` | Sakura pink tint for selected state |
| Border (focus) | `persona.border.focus` | `persona.border.focus.dark` | Brand accent for keyboard focus |
| Divider (optional) | `persona.divider` | `persona.divider.dark` | Gray-200 for separating personas in lists |
| Badge background | `persona.badge.background` | `persona.badge.background.dark` | For custom metadata badges |
| Badge text | `persona.badge.text` | `persona.badge.text.dark` | For custom metadata badges |
| Skeleton loading | `persona.skeleton.base` | `persona.skeleton.base.dark` | Gray-200 for loading state |
| Skeleton highlight | `persona.skeleton.highlight` | `persona.skeleton.highlight.dark` | Gray-100 for shimmer effect |

## 🔄 States & Behaviors

### State: Default
- **Visual change:** Persona displays with avatar, primary text, secondary text, and optional presence badge in standard layout
- **Trigger:** Initial render with user data
- **Duration:** Persistent until interaction or state change
- **Tokens:** Standard text colors, no background, presence badge visible if applicable

### State: Hover (Interactive)
- **Visual change:** Background changes to light gray, cursor becomes pointer, subtle scale on avatar (102%)
- **Trigger:** Mouse cursor enters persona area on clickable persona
- **Duration:** Persistent while hovering, 150ms transition
- **Tokens:** `persona.background.hover`, `persona.avatar.hover.scale`, `persona.transition.duration`

### State: Pressed (Interactive)
- **Visual change:** Background darkens to medium gray, avatar scales to 98%, slight downward shift (1px)
- **Trigger:** Mouse down or touch start on clickable persona
- **Duration:** 100ms press animation
- **Tokens:** `persona.background.pressed`, `persona.pressed.scale`, `persona.pressed.shift`

### State: Focus (Interactive)
- **Visual change:** 2px focus ring appears around entire persona with 2px offset, using brand accent color
- **Trigger:** Keyboard navigation focuses on interactive persona
- **Duration:** Persistent while focused
- **Tokens:** `focus.ring.color`, `focus.ring.width`, `focus.ring.offset`

### State: Selected
- **Visual change:** Background changes to light Sakura pink tint, optional checkmark icon appears at top-right
- **Trigger:** User selects persona in multi-select list or marks as active choice
- **Duration:** Persistent while selected
- **Tokens:** `persona.background.selected`, `persona.selected.icon`, `persona.selected.border`

### State: Disabled
- **Visual change:** Entire persona opacity reduced to 50%, avatar grayscale filter applied, text muted
- **Trigger:** User is inactive, unavailable, or action is not permitted
- **Duration:** Persistent while disabled
- **Tokens:** `persona.disabled.opacity`, `persona.disabled.filter`, `persona.disabled.text`

### State: Loading (Skeleton)
- **Visual change:** Avatar shows gray circle with pulsing shimmer, text lines show gray bars with shimmer animation
- **Trigger:** Data is being fetched or component is in loading state
- **Duration:** Repeating shimmer animation until data loads, timeout after 10 seconds to error state
- **Tokens:** `persona.skeleton.base`, `persona.skeleton.highlight`, `persona.skeleton.animation.duration`

### State: Error (Failed to Load)
- **Visual change:** Avatar shows error placeholder icon (user silhouette on gray), text shows "Failed to load" message
- **Trigger:** User data fetch fails or avatar image fails to load
- **Duration:** Persistent until retry succeeds or user dismisses
- **Tokens:** `persona.error.avatar.background`, `persona.error.avatar.icon`, `persona.error.text`

### State: Offline (Presence Integration)
- **Visual change:** Presence badge shows offline gray, secondary text may update to show "Last seen" timestamp
- **Trigger:** User's presence status changes to offline
- **Duration:** Persistent while user is offline
- **Tokens:** Presence badge tokens, `persona.secondary.text` for timestamp

### State: Updating (Presence Change)
- **Visual change:** Presence badge animates scale (110%) and cross-fades to new status color over 300ms
- **Trigger:** Real-time presence update received
- **Duration:** 300ms transition animation
- **Tokens:** `presence.transition.duration`, `presence.transition.scale`

### State: Dragging (Drag-and-Drop)
- **Visual change:** Persona lifts with strong shadow, opacity 90%, rotates slightly (2 degrees), cursor changes to grab
- **Trigger:** User initiates drag operation on draggable persona
- **Duration:** Persistent while dragging, 200ms lift animation
- **Tokens:** `persona.drag.shadow`, `persona.drag.opacity`, `persona.drag.rotate`, `persona.drag.cursor`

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
- Desktop: Primary text (gray-900) to white background must achieve 4.5:1 minimum (WCAG AA)
- Desktop: Secondary text (gray-600) to white background must achieve 4.5:1 minimum (WCAG AA)
- Mobile: Target 7:1 contrast ratio (WCAG AAA) by darkening text colors if needed
- Selected state: Ensure primary text maintains 4.5:1 contrast against light pink background
- Disabled state: Acceptable to fall below 4.5:1 as component is inactive

**Keyboard Navigation:**
- Tab: Moves focus to persona if interactive (single focusable element)
- Enter/Space: Activates persona action (opens profile, selects user, initiates action)
- Escape: Closes any opened menu or modal triggered by persona activation
- Arrow keys: Navigate between personas in list (when implemented as focus management pattern)
- Persona must have minimum 2px focus ring with sufficient contrast

**Screen Reader:**
- Required ARIA attributes: `role="button"` if interactive, `role="group"` if non-interactive
- Provide comprehensive label: `aria-label="John Smith, Senior Developer, Online"` combining all visible information
- If presence badge is present: Include status in label ("Online", "Away", "Offline")
- If secondary text is metadata: Ensure it's part of accessible name or use `aria-describedby`
- For avatar image: `alt="John Smith"` matching primary text
- Loading state: `aria-busy="true"` and `aria-label="Loading user information"`
- Error state: `aria-label="Failed to load user information"`

**Touch Targets:**
- Desktop: Entire persona is interactive area, minimum 32×32px height
- Mobile: Entire persona is touch target, minimum 48×48px height
- Small personas (32px avatar): Add 8px vertical padding to reach 48px minimum height
- Ensure adequate spacing between personas in lists (minimum 4px gap) to prevent mis-taps

## 🎯 Usage Rules

### Mandatory Rules

1. **Always include primary text (name/title):** Persona without name is meaningless; avatar alone is not a persona
2. **Maintain consistent layout direction within interface:** Don't mix horizontal and vertical personas in same list or section
3. **Provide accessible name combining all visible information:** Screen reader users need full context in single announcement

### Best Practices

✅ **Do:**
- Use horizontal layout for lists and standard interfaces (90% of cases)
- Use vertical layout only for grids, profile cards, or centered displays
- Truncate long names with ellipsis and provide full name on hover tooltip
- Show presence badge when real-time availability is relevant (chat, collaboration tools)
- Use secondary text for role, department, or other identifying information
- Maintain consistent persona sizes within same interface section
- Combine with Counter Badge to show unread message count from that user
- Use skeleton loading state while fetching user data
- Provide alt text for avatar matching user's name

❌ **Don't:**
- Don't show persona without at least avatar + name → Incomplete identity representation
- Don't use more than 3 lines of text total → Creates excessive vertical space
- Don't mix circular and square avatars in same list → Inconsistent visual language
- Don't truncate secondary text too aggressively → Provide useful context
- Don't use tiny avatars (< 32px) with persona → Loses recognizability
- Don't put multiple presence badges on same persona → One status per user
- Don't make persona clickable without clear affordance (hover state) → Confusing interaction
- Don't use vertical layout in narrow containers → Wastes horizontal space

### Decision Matrix

| Scenario | Use This Variant | Reason |
|----------|------------------|--------|
| User list in sidebar | Horizontal, Small (32px) | Space-efficient, scannable list |
| Team members on project card | Horizontal, Medium (48px) | Balanced information and space |
| Current user in header | Horizontal, Medium/Large (48-64px) | Prominent identity display |
| Profile page hero section | Vertical, Extra Large (96px) | Centered, detailed presentation |
| Team directory grid | Vertical, Medium/Large (48-64px) | Uniform grid layout |
| Chat message sender | Horizontal, Small/Medium (32-48px) | Inline with message content |
| Task assignment dropdown | Horizontal, Small (32px) with presence | Compact selection list |
| Contact search results | Horizontal, Medium (48px) | Clear, scannable results |
| Mobile navigation drawer | Horizontal, Medium (48px) | Adequate touch target size |
| Desktop table row | Horizontal, Small/Medium (32-48px) | Fits row height constraints |

## 📱 Platform-Specific Adaptations

### Mobile (≤768px)
- **Size override:** Minimum avatar size increases to 40px for visibility and touch targets
- **Touch target:** Entire persona height expands to 56px minimum with additional padding
- **Layout changes:** Always use horizontal layout; vertical layout wastes limited vertical space
- **Typography:** Reduce font sizes by 1 step (Medium → Small, Small → XSmall) if space is constrained
- **Truncation:** More aggressive text truncation (1 line secondary text maximum)
- **Presence badge:** Ensure 12×12px minimum size for visibility

### Desktop (>768px)
- **Size override:** Use medium (48px) as default size for most interfaces
- **Mouse interactions:** Show hover background and tooltip with full text if truncated
- **Typography:** Use standard sizes (Body Small 12px, Body Medium 14px, Heading H6 16px)
- **Multi-line:** Allow up to 2-3 lines of secondary text depending on size
- **Context menu:** Right-click on persona may open user actions menu (view profile, message, assign)

### Dark Mode
- **Text colors:** Primary text to light gray (gray-100), secondary text to medium gray (gray-400)
- **Hover background:** Dark gray (gray-800) instead of light gray
- **Pressed background:** Darker gray (gray-700) for active state
- **Selected background:** Dark Sakura pink tint (pink-900 with 20% opacity) for visibility
- **Focus ring:** Bright brand accent color for visibility on dark backgrounds
- **Skeleton loading:** Darker gray shades (gray-700 base, gray-600 highlight)
- **Dividers:** Dark gray (gray-700) for separating personas in lists

## 🏭 ERP-Specific Guidelines

### Dashboard - Current User Header
- **Variant:** Horizontal layout
- **Size:** Medium (48px avatar) or Large (64px avatar) depending on header height
- **Placement:** Top-right corner of header navigation, aligned right
- **Quantity:** Single persona showing current logged-in user
- **Special notes:** Clickable to open account menu; show presence badge if collaboration features enabled; secondary text shows user role or department; include dropdown arrow icon to indicate menu

### Order Management - Sales Representative Cards
- **Variant:** Horizontal layout with presence badge
- **Size:** Medium (48px avatar)
- **Placement:** Within order card, below order details section
- **Quantity:** One persona per order showing assigned sales rep
- **Special notes:** Show rep name, department, and availability; clickable to view rep profile or reassign order; presence badge indicates if rep is available for questions; secondary text includes phone extension

### Floor Taskboard - Operator Task Assignments
- **Variant:** Horizontal layout with presence badge and counter badge
- **Size:** Small (32px avatar) for compact task cards
- **Placement:** Bottom section of task card or in dedicated "Assigned To" column
- **Quantity:** 1-3 personas per task (may show multiple operators)
- **Special notes:** Show operator employee ID and shift in secondary text; presence badge shows online/busy/away status; counter badge shows operator's current active task count; draggable for reassignment

### Quality Control - Inspector Assignment Interface
- **Variant:** Horizontal layout with presence badge
- **Size:** Medium (48px avatar) in list view, Large (64px) in detailed view
- **Placement:** Scrollable list of available inspectors with filter/search at top
- **Quantity:** 10-50 inspectors in list, sorted by availability
- **Special notes:** Show inspector name, certification level ("Level 2 QC Inspector"), and availability; presence badge critical for real-time availability; show current workload in secondary text ("2 active inspections"); clicking selects inspector for assignment

### Maintenance Module - Technician Dispatch Board
- **Variant:** Horizontal layout in list view, Vertical layout in grid/card view
- **Size:** Medium (48px) for list, Large (64px) for cards
- **Placement:** Kanban-style board with columns for Available, Assigned, En Route, On Site
- **Quantity:** 10-30 technicians across multiple columns
- **Special notes:** Show technician name, specialization ("HVAC Specialist"), and location; presence badge shows online/busy/DND status; secondary text includes ETA or current job site; draggable between columns for status updates; click to view technician details or assign to work order

### Customer Service - Agent Assignment Interface
- **Variant:** Horizontal layout with presence badge and metadata badges
- **Size:** Medium (48px avatar)
- **Placement:** Agent list in ticket assignment sidebar or modal
- **Quantity:** 20-100 agents, filterable by team/status/workload
- **Special notes:** Show agent name, team ("Tier 1 Support"), and current status; presence badge indicates availability; secondary text shows current active ticket count and average response time; additional badge shows language skills ("EN, ES"); auto-assign to online agents with lowest workload; click to manually assign ticket

### Team Directory - Employee Search
- **Variant:** Horizontal layout
- **Size:** Medium (48px avatar) in list results, Large (64px) in profile view
- **Placement:** Search results list with highlight on matching text
- **Quantity:** Variable, paginated results (20 per page)
- **Special notes:** Show employee name, department, and job title; searchable by name, email, department, or role; click to view full employee profile; show presence badge if real-time collaboration features are active; highlight search query matches in name/secondary text

## 🔗 Related Components

**Often used together:**
- **Avatar:** Core sub-component of persona, displays user image or initials
- **Presence Badge:** Overlaid on avatar to show real-time availability status
- **Counter Badge:** May appear on persona to show unread messages from that user
- **Button:** Persona may be wrapped in button for clickable interactions
- **Dropdown Menu:** Triggered by clicking persona to show user actions or account menu
- **Tooltip:** Shows full text if name or secondary text is truncated
- **Tag/Badge:** Additional metadata badges (skills, roles, certifications) may appear below secondary text

**Alternatives:**
- Use **Avatar alone** when space is limited and name is shown elsewhere or not needed
- Use **Avatar + Text (inline)** for extremely compact representations without secondary information
- Use **Custom Card** for complex user profiles with many data fields beyond persona scope
- Use **List Item with Avatar** when persona is part of larger list item with additional actions/content

## 📊 Component Checklist

- [ ] Avatar is present with correct size (32px, 48px, 64px, or 96px)
- [ ] Primary text (name/title) is displayed and not empty
- [ ] Primary text truncates with ellipsis if too long and shows tooltip on hover
- [ ] Secondary text provides useful context (role, department, email, or metadata)
- [ ] Secondary text respects line limits (1-3 lines) and truncates with ellipsis
- [ ] Layout direction is consistent within interface section (all horizontal or all vertical)
- [ ] Presence badge overlaid on avatar bottom-right if real-time status is relevant
- [ ] Avatar and text are properly aligned (centered vertically in horizontal layout)
- [ ] Contrast ratios meet WCAG targets (4.5:1 for text, 3:1 for graphical elements)
- [ ] Touch targets meet minimum sizes (32×32px desktop, 48×48px mobile)
- [ ] Keyboard navigation works for interactive personas (focus ring, Enter/Space activation)
- [ ] Screen reader announces comprehensive label including name, role, and status
- [ ] Avatar alt text matches user's name
- [ ] Dark mode tokens applied with appropriate text and background colors
- [ ] Loading state shows skeleton with shimmer animation
- [ ] Error state handles failed data fetch or image load gracefully
- [ ] Hover state provides visual feedback for interactive personas
- [ ] Selected state is visually distinct with background color change
- [ ] Disabled state reduces opacity and applies grayscale filter
- [ ] Spacing between avatar and text is consistent with size variant
- [ ] Component handles long names and text gracefully with truncation
- [ ] Draggable personas show lift effect and appropriate cursor

---
*Persona Specification | Framework-Agnostic | v1.0*