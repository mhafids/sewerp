# List (Dark Mode)
> Vertical container for displaying sequential items with dividers, icons, and optional actions optimized for low-light environments

## 🎯 Purpose & Usage

**What it is:**
A structured vertical list container that displays a sequence of related items with consistent formatting, spacing, and visual separation in dark mode. Features optional item icons, primary and secondary text labels, trailing actions or metadata, and horizontal dividers between items. Supports selectable items, loading states, and empty states. Simpler alternative to table or data-grid for single-dimension data presentation. Dark mode variant uses Void backgrounds with Silver text for reduced eye strain during extended nighttime use.

**When to use:**
- Displaying sequential information in single-column format
- Navigation menus with icons and labels
- Activity feeds or timelines with timestamps
- Settings panels with toggle switches or chevrons
- Search results with titles and descriptions
- Contact lists with names and details
- Notification lists with read/unread states
- Task lists with checkboxes and priorities
- Simple ordered or unordered collections under 100 items
- Night shift operations requiring reduced screen brightness
- 24/7 manufacturing floor terminals with consistent dark interface

**When NOT to use:**
- Multi-column tabular data (use table or data-grid)
- Hierarchical parent-child relationships (use tree component)
- Large datasets requiring pagination or sorting (use data-grid)
- Image-heavy content in grid layout (use card-grid)
- Complex data manipulation with filtering (use data-grid)
- Extremely large lists exceeding 100 items (use virtualizer)
- Bright daylight environments where light mode provides better visibility

**ERP Context:**
Order status history displays sequential status changes during night shift operations with timestamps and user names in vertical timeline format. Recent activity feed shows last 20 actions taken in system with icons and descriptions on 24/7 floor terminals. Quick access menu lists frequently used functions with icons and chevrons in dark sidebar. Alert notifications present unread messages with priority badges in low-light environments. Production line selector displays available lines with current status indicators during evening shifts.

## 🎨 Visual Properties

### Appearance Variants

**Default List**
Standard list with horizontal dividers between items. Graphite gray divider lines at 1 pixel thickness. Void background. Each item contains optional leading icon, primary text, optional secondary text, and optional trailing content. 16 pixels vertical padding per item. Comfortable for extended viewing in low light.

**Dense List**
Compact variant with reduced spacing. 8 pixels vertical padding per item. Smaller text sizes (13 pixels primary, 12 pixels secondary). Useful for dashboard widgets or sidebar navigation where space is constrained. Maintains 1 pixel Graphite dividers.

**Bordered List**
Full border around entire list container with 1 pixel Graphite border and 4 pixels border radius. Maintains internal dividers between items. Creates distinct visual grouping against dark backgrounds. Useful when list appears among other content requiring clear boundaries.

**Flush List**
No dividers between items, relies on spacing alone for separation. 20 pixels vertical padding per item creates breathing room. Clean appearance for simple lists with strong content contrast in dark mode. Best for short lists with 3-5 items.

### Size Options

**Small**
- Item padding: 8 pixels vertical, 12 pixels horizontal
- Primary text: 13 pixels font size
- Secondary text: 12 pixels font size
- Icon size: 16 pixels
- Trailing content: 12 pixels font size
- Use case: Sidebar navigation, compact widgets

**Medium (Default)**
- Item padding: 16 pixels vertical, 16 pixels horizontal
- Primary text: 15 pixels font size
- Secondary text: 13 pixels font size
- Icon size: 20 pixels
- Trailing content: 14 pixels font size
- Use case: Standard content areas, main navigation

**Large**
- Item padding: 20 pixels vertical, 20 pixels horizontal
- Primary text: 16 pixels font size
- Secondary text: 14 pixels font size
- Icon size: 24 pixels
- Trailing content: 15 pixels font size
- Use case: Touch-optimized interfaces, accessibility focus

### Color Tokens

| Element | Dark Mode | Light Mode Reference | Purpose |
|---------|-----------|---------------------|----------|
| List Background | Void (#0F1114) | Pure White (#FFFFFF) | Container background |
| Item Background Default | Void (#0F1114) | Pure White (#FFFFFF) | Individual item background |
| Item Background Hover | Dusk (#1E3A5F) | Ice (#E0F2FE) | Interactive feedback |
| Item Background Selected | Navy (#0C2D48) | Sky (#BAE6FD) | Selected item state |
| Primary Text | Platinum (#E8EAED) | Charcoal (#2C3E50) | Main item label |
| Secondary Text | Silver (#CBD5E1) | Slate (#475569) | Supporting information |
| Trailing Text | Steel (#4A5568) | Mist (#94A3B8) | Metadata and timestamps |
| Icon Default | Silver (#CBD5E1) | Slate (#475569) | Leading icons |
| Icon Active | Cyan (#22D3EE) | Ocean (#0EA5E9) | Active or selected icon |
| Divider | Graphite (#374151) 1px | Ash (#E2E8F0) 1px | Item separator |
| Border | Graphite (#374151) 1px | Ash (#E2E8F0) 1px | Container border (bordered variant) |
| Focus Ring | Cyan (#22D3EE) 2px | Ocean (#0EA5E9) 2px | Keyboard focus indicator |

## 🔄 States & Behaviors

### Default State
**Visual Change:** List displays items vertically with 1 pixel Graphite dividers between items. Each item shows leading icon in Silver (if present), Platinum primary text, Silver secondary text below (if present), and Steel trailing text or icon on right edge. Void background throughout provides comfortable viewing in low light.

**Trigger:** Initial render with data loaded

**Duration:** Persistent until user interaction

**Tokens Used:**
- Background: surface-primary-dark (void)
- Text: text-heading-dark (platinum), text-primary-dark (silver), text-secondary-dark (steel)
- Icon: icon-default-dark (silver)
- Border: border-default-dark (graphite)

### Item Hover State
**Visual Change:** Hovered item background transitions to Dusk blue tint. Cursor changes to pointer if item is interactive. Dividers above and below item remain visible. Primary text color unchanged, maintaining readability. Optional trailing chevron or action icon becomes more visible.

**Trigger:** Mouse pointer enters item boundary

**Duration:** Instant on enter, 150ms fade out on leave

**Tokens Used:**
- Background: surface-hover-dark (dusk)
- Text: text-heading-dark (platinum) unchanged
- Icon: icon-default-dark (silver) unchanged

### Item Selected State
**Visual Change:** Selected item background changes to Navy blue tint, more saturated than hover. Leading icon color changes to Cyan blue to emphasize selection. Primary text remains Platinum for readability. Selected state persists across interactions until deselected.

**Trigger:** Click on item (single-select mode), programmatic selection

**Duration:** Persistent until another item selected or deselected

**Tokens Used:**
- Background: surface-selected-dark (navy)
- Text: text-heading-dark (platinum) unchanged
- Icon: icon-active-dark (cyan)

### Item Focus State
**Visual Change:** 2 pixel Cyan blue border appears around focused item, offset 2 pixels inside item boundary. Focus ring doesn't disrupt layout or spacing. Visible keyboard navigation indicator that works alongside hover or selected states. High contrast against dark background.

**Trigger:** Keyboard Tab navigation, Arrow key navigation within list

**Duration:** Persistent until focus moves to another item or element

**Tokens Used:**
- Border: border-focus-dark (cyan) 2px
- Background: maintains current state (default/hover/selected)
- Text: text-heading-dark (platinum) unchanged

### Item Pressed State
**Visual Change:** Pressed item background deepens slightly from hover to Navy blue shade. Creates tactile feedback for clickable items. Brief state between mousedown and mouseup before navigation or action occurs.

**Trigger:** Mouse button down on interactive item

**Duration:** Instant on press, transitions to hover or navigation on release

**Tokens Used:**
- Background: surface-pressed-dark (navy)
- Text: text-heading-dark (platinum) unchanged
- Icon: icon-default-dark (silver) unchanged

### Loading State
**Visual Change:** Skeleton shimmer animation appears where items would display. Dark gray rectangular blocks occupy item positions with gentle left-to-right wave animation at 1.5 second intervals on Midnight background. Maintains list structure with spacing between skeleton items.

**Trigger:** Initial data fetch, before items loaded

**Duration:** Until items load successfully or error occurs

**Tokens Used:**
- Skeleton: surface-skeleton-dark (midnight) with shimmer overlay
- Animation: shimmer-wave-dark at 1500ms cycle
- Background: surface-primary-dark (void)

### Empty State
**Visual Change:** List container displays centered message "No items found" in Silver gray text with optional illustration icon above in Steel. Minimum 150 pixels height maintained for visual balance. Bordered variant maintains Graphite border around empty container.

**Trigger:** Zero items in data source, no results after filtering

**Duration:** Persistent until items become available

**Tokens Used:**
- Text: text-secondary-dark (silver) at reduced opacity
- Icon: icon-muted-dark (steel) for empty state illustration
- Background: surface-primary-dark (void)

### Error State
**Visual Change:** List container displays Coral red border at 2 pixels around perimeter. Error message appears centered: "Failed to load items" with Coral text. Retry button (secondary variant) appears below message. Optional error icon in Coral. Softer red tone than light mode for eye comfort.

**Trigger:** Data fetch fails, network error, server error

**Duration:** Persistent until user triggers retry or dismisses error

**Tokens Used:**
- Border: border-error-dark (coral) 2px
- Text: text-error-dark (coral)
- Icon: icon-error-dark (coral)
- Button: button-secondary-dark variant

### Disabled Item State
**Visual Change:** Disabled item appears muted with Steel gray text at 50% opacity. Icon changes to Steel gray. No hover or pressed states respond. Cursor changes to not-allowed over disabled item. Item remains visible but non-interactive in dark mode.

**Trigger:** Disabled prop on individual item, insufficient permissions, dependent condition unmet

**Duration:** Persistent until enabled programmatically or condition changes

**Tokens Used:**
- Text: text-disabled-dark (steel)
- Icon: icon-disabled-dark (steel)
- Background: surface-primary-dark (void) unchanged
- Cursor: not-allowed system cursor

## 📐 Layout & Spacing

**Internal Structure:**
- Item padding: 16 pixels vertical, 16 pixels horizontal (medium size)
- Leading icon margin: 12 pixels right of icon, creates space before text
- Text gap: 4 pixels between primary and secondary text lines
- Trailing content margin: 12 pixels left, pushes content to right edge
- Divider position: bottom edge of each item (except last item)
- Divider thickness: 1 pixel
- Minimum item height: 56 pixels including padding (medium size)

**External Spacing:**
- Margin bottom: 24 pixels below list for content separation
- Margin top: 16 pixels from preceding heading or content
- Side margins: 0 pixels (list expands to container width)
- Clearance from adjacent components: 24 pixels minimum

**Sizing Constraints:**
- Minimum width: 240 pixels (accommodates typical text content)
- Maximum width: 100% of container (responsive)
- Minimum item height: 56 pixels (medium size, accessibility)
- Maximum items without scrolling: 20 items recommended
- Maximum items before virtualizer: 100 items
- Primary text: single line with ellipsis truncation if needed
- Secondary text: 1-2 lines maximum, wraps then truncates

**Responsive Behavior:**
- Desktop (1024px+): Full list width, medium or large size
- Tablet (768-1023px): Full width, consider medium size
- Mobile (<768px): Full width, large size for touch targets
- Horizontal padding adjusts for narrow viewports (minimum 12px)

## ♿ Accessibility Requirements

**Contrast Standards:**
- Desktop Target: 7:1 for primary text in dark mode (Platinum on Void = 12.8:1)
- Desktop Minimum: 4.5:1 required (exceeds with 12.8:1)
- Mobile Target: 7:1 for primary text maintained in dark mode
- Secondary text: Silver on Void = 9.8:1 exceeds requirements
- Icon contrast: Silver on Void = 9.8:1 excellent
- Divider contrast: Graphite on Void = 4.1:1 meets 3:1 minimum
- Hover state: Dusk maintains 7.2:1 with Platinum text
- Selected state: Navy maintains 6.8:1 with Platinum text

**Keyboard Navigation:**
- **Tab:** Moves focus to list, then to first interactive item
- **Shift+Tab:** Reverse tab order
- **Arrow Down:** Moves focus to next item in list
- **Arrow Up:** Moves focus to previous item in list
- **Home:** Jumps to first item in list
- **End:** Jumps to last item in list
- **Enter/Space:** Activates focused item (triggers navigation or action)
- **Escape:** Clears selection (optional, based on use case)
- **Focus Indicators:** 2 pixel Cyan border highly visible against dark backgrounds

**Screen Reader Support:**
- **List Role:** Announced as "list with X items" or specific role (navigation, menu)
- **List Items:** Each item announced as "list item" with position (1 of 10)
- **Item Content:** Primary and secondary text read in sequence
- **Icons:** Icon purpose announced via aria-label (e.g., "document icon")
- **Selection State:** Announces "selected" when item is selected
- **Disabled Items:** Announces "disabled" or "unavailable"
- **Empty State:** Reads "No items found" message
- **Loading State:** Announces "Loading items" with aria-busy
- **Dark Mode:** Screen reader does not announce color scheme, behavior identical

**Touch Target Standards:**
- Desktop minimum: 32 pixels item height for mouse precision
- Mobile minimum: 48 pixels item height for finger tap accuracy
- Touch target spacing: included in item height, no additional spacing needed
- Increase to large size (60 pixels) for primary mobile use cases
- Interactive area extends full item width for easier selection

## 🎯 Usage Rules

### Mandatory Rules

1. **Use semantic list elements** (ul/ol with li) or appropriate ARIA roles (role="list" role="listitem")
2. **Provide consistent item structure** across all items in list (same content elements)
3. **Maintain minimum item height** of 48 pixels for accessibility on interactive lists
4. **Include visible labels** for icon-only trailing actions (via tooltip or aria-label)
5. **Use dividers or spacing** to visually separate items, never rely on color alone
6. **Limit list length** to 100 items maximum; use pagination or virtualizer beyond this
7. **Provide empty state** message when no items available
8. **Show loading state** during data fetch with skeleton animation
9. **Ensure 7:1 contrast** in dark mode for extended viewing comfort
10. **Test with reduced brightness** to verify readability in actual dark environments

### Best Practices

**Do:**
- Use leading icons consistently across all items for visual rhythm
- Left-align all text content for readability and scannability
- Truncate long primary text with ellipsis, show full text in tooltip
- Allow secondary text to wrap to 2 lines maximum before truncating
- Use muted color (Steel) for timestamps and metadata in trailing position
- Provide clear visual feedback for interactive items (hover, focus, selected)
- Group related lists with section headings
- Use flush variant for short lists (3-5 items) with strong content contrast
- Display most recent or important items at top of list
- Use Cyan for active/selected icons for high visibility
- Test on actual terminals/displays used in production environment

**Don't:**
- Don't use list for multi-column tabular data (use table instead)
- Don't exceed 20 items without scrolling or "Load more" pattern
- Don't make non-interactive items appear clickable with hover states
- Don't truncate important information without tooltip access
- Don't use color alone to convey status (add icons or text labels)
- Don't nest lists more than one level deep (consider tree component)
- Don't use inconsistent item heights within same list
- Don't apply dense variant to touch-primary interfaces
- Don't use pure white text in dark mode (causes eye strain)
- Don't use harsh bright colors for icons or backgrounds

### Decision Matrix

| Scenario | Use List (Dark) | Use Alternative | Reason |
|----------|-----------------|-----------------|--------|
| Night shift operations | ✓ | - | Reduces eye strain |
| Navigation menu items | ✓ | - | Perfect use case |
| Activity feed with timestamps | ✓ | - | Sequential vertical display |
| Multi-column data comparison | - | Table/Data-grid (dark) | Need tabular structure |
| Parent-child hierarchy | - | Tree component (dark) | Need expand/collapse |
| 150+ items with filtering | - | Data-grid (dark) | Need pagination and search |
| Settings with toggle controls | ✓ | - | List with trailing switches |
| Bright outdoor use | - | Light mode list | Dark mode reduces visibility |
| 24/7 manufacturing floor | ✓ | - | Comfortable for all shifts |
| Task list with checkboxes | ✓ | - | List with leading checkboxes |

## 📱 Platform-Specific Adaptations

### Desktop (1024px and above)
- Use medium size (56 pixels item height) for optimal density
- Enable hover states with Dusk tint for better interactivity feedback
- Display 15-20 items per viewport comfortably
- Allow mouse wheel scrolling for lists exceeding viewport
- Show tooltips on hover for truncated text
- Consider dense variant for sidebar navigation
- Increase contrast slightly for older monitors with poor black levels

### Tablet (768px - 1023px)
- Maintain medium size or increase to large for better touch targets
- Enable touch-friendly interactions (tap, swipe)
- Display 10-15 items per viewport
- Increase icon sizes slightly for better visibility
- Ensure trailing actions have adequate touch target size
- Dark mode particularly effective on OLED tablets for battery savings

### Mobile (<768px)
- Use large size (60 pixels item height) for touch accuracy
- Display 8-12 items per viewport
- Swipe gestures for item actions (swipe to delete, archive)
- Pull-to-refresh for updating list content
- Bottom sheet or modal for item actions instead of inline
- Reduce horizontal padding to 12-16 pixels for narrow screens
- Consider hiding secondary text if space constrained
- Dark mode reduces battery consumption on OLED/AMOLED screens

### Light Mode Fallback
- Provide system preference detection for auto dark/light switching
- Allow manual override in user settings
- Maintain identical layout and spacing in both modes
- Ensure all interactive states have equivalent contrast in both modes
- Test transitions between modes for smooth color shifts

## 🏭 ERP-Specific Guidelines

### Order Status History (Night Shift)
**Context:** Order detail modal displays vertical timeline of status changes during evening warehouse operations from creation to current state. Shows 5-10 status transitions with timestamps and user who made change. Users scan history to understand order progression and identify delays. Dark mode reduces eye fatigue during extended viewing.

**Variant:** Default list with Graphite dividers

**Size:** Medium (56 pixels item height)

**Item Structure:**
- Leading icon: Status-specific badge icon (Mint checkmark for completed, Cyan dot for in-progress)
- Primary text: Status name in Platinum ("Order Placed", "Processing", "Shipped", "Delivered")
- Secondary text: User who triggered status change in Silver ("by John Smith")
- Trailing text: Timestamp in Steel ("2 hours ago" or "Jan 15, 10:30 AM")

**Interactions:**
- Read-only display, no hover or selection states
- Click item to expand details (optional, shows notes or location data)
- Most recent status at top, chronological order descending

**Placement:** Right panel of order detail modal, 350 pixels width, full modal height

### Recent Activity Feed (24/7 Operations)
**Context:** Dashboard widget displays last 20 actions taken in system on manufacturing floor terminals: orders created, inventory adjusted, production completed. Helps users track recent changes and identify issues quickly. Dark mode used consistently across all shifts.

**Variant:** Flush list (no dividers) for clean appearance on Void background

**Size:** Small (48 pixels item height) for compact dashboard

**Item Structure:**
- Leading icon: Action-specific icon in Silver (document for order, box for inventory, cog for production)
- Primary text: Action description in Platinum ("Order #1234 created")
- Secondary text: Additional context in Silver ("Customer: Acme Corp")
- Trailing text: Relative timestamp in Steel ("3 min ago", "1 hour ago")

**Interactions:**
- Hover state enabled with Dusk background
- Click item to navigate to relevant detail page
- Auto-refresh every 60 seconds for live updates

**Placement:** Dashboard widget, 400 pixels width, 600 pixels height with scroll

### Quick Access Menu (Dark Sidebar)
**Context:** Sidebar navigation lists 8-12 frequently used functions with icons and labels in dark interface. Users click to navigate to different screens. Currently active screen indicated by selected state with Cyan icon.

**Variant:** Flush list in dark sidebar

**Size:** Medium (56 pixels item height)

**Item Structure:**
- Leading icon: Function-specific icon (Cyan color when selected, Silver otherwise)
- Primary text: Function label in Platinum ("Order List", "Inventory", "Production Schedule")
- Trailing icon: Chevron right icon in Steel (optional, indicates navigation)

**Interactions:**
- Hover state with Dusk background
- Selected state with Navy background and Cyan icon for current screen
- Click item to navigate to screen
- Keyboard Arrow key navigation supported with Cyan focus rings

**Placement:** Left sidebar, 240 pixels width, below company logo

### Alert Notifications (Low-Light Environment)
**Context:** Notification panel displays unread system alerts in dimly-lit control room: low stock warnings, overdue orders, quality failures. Priority badges indicate severity. Users dismiss notifications after reading. Dark mode essential for maintaining focus in controlled lighting.

**Variant:** Bordered list in dropdown panel with Graphite border

**Size:** Medium (56 pixels item height)

**Item Structure:**
- Leading icon: Alert type icon with color (Coral for critical, Amber for warning)
- Primary text: Alert message in Platinum ("SKU-123 below minimum stock")
- Secondary text: Additional details in Silver ("Current: 5 units, Min: 20 units")
- Trailing content: Dismiss X button in Steel, relative timestamp above

**Interactions:**
- Hover state enabled with Dusk background
- Click item to navigate to relevant screen
- Click dismiss X to remove notification
- Unread items have bold Platinum primary text
- Read items appear with normal weight Platinum text at reduced opacity

**Placement:** Dropdown from bell icon in header, 400 pixels width, max 500 pixels height with scroll

### Production Line Selector (Evening Shift)
**Context:** Production scheduling interface displays list of 5-8 available production lines with current status during evening shift. Planner selects line to assign job. Status badges show available/busy/down states in dark mode.

**Variant:** Default list with Graphite dividers

**Size:** Medium (56 pixels item height)

**Item Structure:**
- Leading icon: Machine icon in Silver
- Primary text: Line name in Platinum ("Line A", "Line B", "Line C")
- Secondary text: Current job number if busy in Silver ("Job #456 - Est. 2 hours remaining")
- Trailing content: Status badge (Mint "Available", Amber "Busy", Coral "Down")

**Interactions:**
- Hover state with Dusk background enabled for available lines only
- Click available line to select for job assignment
- Selected state with Navy background and Cyan icon persists on chosen line
- Busy and down lines appear disabled (no hover, Steel text, reduced opacity)

**Placement:** Modal for job assignment, 450 pixels width, centered

## 🔗 Related Components

**Often Used Together:**
- **Icon (dark):** Leading icons for visual identification of item type
- **Badge (dark):** Status indicators in trailing position with dark variants
- **Button (dark):** Action buttons in trailing position (delete, edit, more)
- **Checkbox (dark):** Leading checkboxes for multi-select lists
- **Avatar (dark):** User profile images in leading position for contact lists
- **Tooltip (dark):** Shows full text for truncated content on hover
- **Divider (dark):** Explicit component for section separators within list

**Alternative Components:**
- **Table (dark):** For multi-column data requiring tabular structure
- **Data-grid (dark):** For large datasets with sorting, filtering, pagination
- **Tree (dark):** For hierarchical data with parent-child relationships
- **Card-grid (dark):** For image-heavy content in grid layout
- **Virtualizer (dark):** For extremely large lists (1000+ items) requiring performance optimization
- **Menu (dark):** For command lists with keyboard shortcuts and submenus
- **List (light):** For bright environments or daytime operations

**Container Components:**
- **Panel (dark):** Wraps list with header and footer sections
- **Card (dark):** Encloses list in bordered container with subtle shadow
- **Drawer (dark):** Slide-out panel containing navigation list
- **Modal (dark):** Dialog containing option selection list
- **Dropdown (dark):** Popover containing selectable item list

## 📊 Implementation Checklist

**Structure & Semantics:**
- [ ] Uses semantic HTML ul/ol with li elements or appropriate ARIA roles
- [ ] List role announced by screen readers with item count
- [ ] Consistent item structure across all items in list
- [ ] Primary text clearly identifies each item
- [ ] Secondary text provides supporting information (optional)

**Visual Design:**
- [ ] Selected appearance variant matches use case (default/dense/bordered/flush)
- [ ] Appropriate size chosen for context (small/medium/large)
- [ ] Dark mode color tokens correctly applied
- [ ] Dividers use Graphite instead of Ash for dark backgrounds
- [ ] Item height meets minimum 48 pixels for interactive lists
- [ ] Icons consistent size and alignment across all items
- [ ] Text uses Platinum/Silver instead of Charcoal/Slate

**Interactive States:**
- [ ] Hover state uses Dusk background instead of Ice
- [ ] Focus state shows visible 2 pixel Cyan border (not Ocean)
- [ ] Selected state uses Navy background with Cyan icon
- [ ] Pressed state provides tactile feedback
- [ ] Disabled items appear muted with Steel text
- [ ] Loading state shows dark skeleton animation
- [ ] Empty state displays helpful message in Silver text
- [ ] Error state uses Coral borders/text instead of Crimson

**Accessibility:**
- [ ] Text contrast meets 7:1 minimum in dark mode (Platinum on Void = 12.8:1)
- [ ] Icon contrast meets 3:1 minimum (Silver on Void = 9.8:1)
- [ ] Keyboard navigation supports Tab, Arrow keys, Enter, Home/End
- [ ] Focus indicators visible with Cyan color (high contrast against dark)
- [ ] Screen reader announces list structure, item position, selection state
- [ ] Touch targets meet 48 pixels minimum on mobile
- [ ] Icons have accessible labels via aria-label or aria-describedby

**Dark Mode Specific:**
- [ ] Avoids pure white text (#FFFFFF), uses Platinum/Silver instead
- [ ] Background uses Void (#0F1114) not pure black
- [ ] Dividers use Graphite (#374151) for subtle separation
- [ ] Interactive states use blue tints (Dusk, Navy) with appropriate contrast
- [ ] Active icons use Cyan for high visibility
- [ ] Alert colors use softer tones (Coral instead of Crimson)
- [ ] Tested on actual display hardware used in production

**Content:**
- [ ] Primary text provides clear, concise item identification
- [ ] Secondary text adds supporting details without redundancy
- [ ] Long text truncates with ellipsis and shows full content in tooltip
- [ ] Timestamps use relative format ("2 hours ago") or absolute ("Jan 15, 10:30 AM")
- [ ] Icons consistently represent item types or actions

**Responsive Behavior:**
- [ ] Desktop layout uses medium size for optimal density
- [ ] Tablet maintains readability with medium or large size
- [ ] Mobile uses large size for touch accuracy (60 pixels item height)
- [ ] Horizontal padding adjusts for narrow viewports
- [ ] Scrolling enabled when items exceed viewport height
- [ ] Dark mode maintains readability across all breakpoints

**ERP-Specific:**
- [ ] Order Status History displays timeline with timestamps in Steel
- [ ] Recent Activity Feed shows last 20 actions with Silver icons
- [ ] Quick Access Menu indicates current screen with Cyan icon
- [ ] Alert Notifications distinguish unread items with bold Platinum text
- [ ] Production Line Selector shows status badges and disables busy lines
- [ ] Icons appropriate for ERP context (documents, inventory, production)
- [ ] Night shift use cases tested in actual low-light conditions

**Performance:**
- [ ] List length limited to 100 items without virtualization
- [ ] Pagination or "Load more" pattern for longer lists
- [ ] Loading state prevents layout shift during data fetch
- [ ] Virtualizer considered for lists exceeding 100 items
- [ ] Dark mode colors don't impact rendering performance

---
*List Component Specification (Dark Mode) | Framework-Agnostic | v1.0*