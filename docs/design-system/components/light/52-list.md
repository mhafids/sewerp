# List
> Vertical container for displaying sequential items with dividers, icons, and optional actions

## 🎯 Purpose & Usage

**What it is:**
A structured vertical list container that displays a sequence of related items with consistent formatting, spacing, and visual separation. Features optional item icons, primary and secondary text labels, trailing actions or metadata, and horizontal dividers between items. Supports selectable items, loading states, and empty states. Simpler alternative to table or data-grid for single-dimension data presentation.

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

**When NOT to use:**
- Multi-column tabular data (use table or data-grid)
- Hierarchical parent-child relationships (use tree component)
- Large datasets requiring pagination or sorting (use data-grid)
- Image-heavy content in grid layout (use card-grid)
- Complex data manipulation with filtering (use data-grid)
- Extremely large lists exceeding 100 items (use virtualizer)

**ERP Context:**
Order status history displays sequential status changes with timestamps and user names in vertical timeline format. Recent activity feed shows last 20 actions taken in system with icons and descriptions. Quick access menu lists frequently used functions with icons and chevrons. Alert notifications present unread messages with priority badges. Production line selector displays available lines with current status indicators.

## 🎨 Visual Properties

### Appearance Variants

**Default List**
Standard list with horizontal dividers between items. Ash gray divider lines at 1 pixel thickness. Pure White background. Each item contains optional leading icon, primary text, optional secondary text, and optional trailing content. 16 pixels vertical padding per item.

**Dense List**
Compact variant with reduced spacing. 8 pixels vertical padding per item. Smaller text sizes (13 pixels primary, 12 pixels secondary). Useful for dashboard widgets or sidebar navigation where space is constrained. Maintains 1 pixel dividers.

**Bordered List**
Full border around entire list container with 1 pixel Ash border and 4 pixels border radius. Maintains internal dividers between items. Creates distinct visual grouping. Useful when list appears among other content requiring clear boundaries.

**Flush List**
No dividers between items, relies on spacing alone for separation. 20 pixels vertical padding per item creates breathing room. Clean appearance for simple lists with strong content contrast. Best for short lists with 3-5 items.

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

| Element | Light Mode | Dark Mode | Purpose |
|---------|-----------|-----------|----------|
| List Background | Pure White (#FFFFFF) | Void (#0F1114) | Container background |
| Item Background Default | Pure White (#FFFFFF) | Void (#0F1114) | Individual item background |
| Item Background Hover | Ice (#E0F2FE) | Dusk (#1E3A5F) | Interactive feedback |
| Item Background Selected | Sky (#BAE6FD) | Navy (#0C2D48) | Selected item state |
| Primary Text | Charcoal (#2C3E50) | Platinum (#E8EAED) | Main item label |
| Secondary Text | Slate (#475569) | Silver (#CBD5E1) | Supporting information |
| Trailing Text | Mist (#94A3B8) | Steel (#4A5568) | Metadata and timestamps |
| Icon Default | Slate (#475569) | Silver (#CBD5E1) | Leading icons |
| Icon Active | Ocean (#0EA5E9) | Cyan (#22D3EE) | Active or selected icon |
| Divider | Ash (#E2E8F0) 1px | Graphite (#374151) 1px | Item separator |
| Border | Ash (#E2E8F0) 1px | Graphite (#374151) 1px | Container border (bordered variant) |
| Focus Ring | Ocean (#0EA5E9) 2px | Cyan (#22D3EE) 2px | Keyboard focus indicator |

## 🔄 States & Behaviors

### Default State
**Visual Change:** List displays items vertically with 1 pixel Ash dividers between items. Each item shows leading icon in Slate (if present), Charcoal primary text, Slate secondary text below (if present), and Mist trailing text or icon on right edge. Pure White background throughout.

**Trigger:** Initial render with data loaded

**Duration:** Persistent until user interaction

**Tokens Used:**
- Background: surface-primary (white)
- Text: text-heading (charcoal), text-primary (slate), text-secondary (mist)
- Icon: icon-default (slate)
- Border: border-default (ash)

### Item Hover State
**Visual Change:** Hovered item background transitions to Ice blue tint. Cursor changes to pointer if item is interactive. Dividers above and below item remain visible. Primary text color unchanged, maintaining readability. Optional trailing chevron or action icon becomes more visible.

**Trigger:** Mouse pointer enters item boundary

**Duration:** Instant on enter, 150ms fade out on leave

**Tokens Used:**
- Background: surface-hover (ice)
- Text: text-heading (charcoal) unchanged
- Icon: icon-default (slate) unchanged

### Item Selected State
**Visual Change:** Selected item background changes to Sky blue tint, more saturated than hover. Leading icon color changes to Ocean blue to emphasize selection. Primary text remains Charcoal for readability. Selected state persists across interactions until deselected.

**Trigger:** Click on item (single-select mode), programmatic selection

**Duration:** Persistent until another item selected or deselected

**Tokens Used:**
- Background: surface-selected (sky)
- Text: text-heading (charcoal) unchanged
- Icon: icon-active (ocean)

### Item Focus State
**Visual Change:** 2 pixel Ocean blue border appears around focused item, offset 2 pixels inside item boundary. Focus ring doesn't disrupt layout or spacing. Visible keyboard navigation indicator that works alongside hover or selected states.

**Trigger:** Keyboard Tab navigation, Arrow key navigation within list

**Duration:** Persistent until focus moves to another item or element

**Tokens Used:**
- Border: border-focus (ocean) 2px
- Background: maintains current state (default/hover/selected)
- Text: text-heading (charcoal) unchanged

### Item Pressed State
**Visual Change:** Pressed item background deepens slightly from hover to Sky blue shade. Creates tactile feedback for clickable items. Brief state between mousedown and mouseup before navigation or action occurs.

**Trigger:** Mouse button down on interactive item

**Duration:** Instant on press, transitions to hover or navigation on release

**Tokens Used:**
- Background: surface-pressed (sky)
- Text: text-heading (charcoal) unchanged
- Icon: icon-default (slate) unchanged

### Loading State
**Visual Change:** Skeleton shimmer animation appears where items would display. Gray rectangular blocks occupy item positions with gentle left-to-right wave animation at 1.5 second intervals. Maintains list structure with spacing between skeleton items.

**Trigger:** Initial data fetch, before items loaded

**Duration:** Until items load successfully or error occurs

**Tokens Used:**
- Skeleton: surface-skeleton (vapor) with shimmer overlay
- Animation: shimmer-wave at 1500ms cycle
- Background: surface-primary (white)

### Empty State
**Visual Change:** List container displays centered message "No items found" in Slate gray text with optional illustration icon above. Minimum 150 pixels height maintained for visual balance. Bordered variant maintains border around empty container.

**Trigger:** Zero items in data source, no results after filtering

**Duration:** Persistent until items become available

**Tokens Used:**
- Text: text-secondary (slate) at reduced opacity
- Icon: icon-muted (mist) for empty state illustration
- Background: surface-primary (white)

### Error State
**Visual Change:** List container displays Crimson red border at 2 pixels around perimeter. Error message appears centered: "Failed to load items" with Crimson text. Retry button (secondary variant) appears below message. Optional error icon in Crimson.

**Trigger:** Data fetch fails, network error, server error

**Duration:** Persistent until user triggers retry or dismisses error

**Tokens Used:**
- Border: border-error (crimson) 2px
- Text: text-error (crimson)
- Icon: icon-error (crimson)
- Button: button-secondary variant

### Disabled Item State
**Visual Change:** Disabled item appears muted with Mist gray text at 50% opacity. Icon changes to Mist gray. No hover or pressed states respond. Cursor changes to not-allowed over disabled item. Item remains visible but non-interactive.

**Trigger:** Disabled prop on individual item, insufficient permissions, dependent condition unmet

**Duration:** Persistent until enabled programmatically or condition changes

**Tokens Used:**
- Text: text-disabled (mist)
- Icon: icon-disabled (mist)
- Background: surface-primary (white) unchanged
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
- Desktop Target: 4.5:1 for primary text (Charcoal on White = 11.5:1)
- Desktop Minimum: 3:1 for secondary text (Slate on White = 8.2:1)
- Mobile Target: 7:1 for primary text (exceeds with 11.5:1)
- Icon contrast: Slate on White = 8.2:1 exceeds requirements
- Divider contrast: Ash on White = 3.4:1 meets 3:1 minimum
- Hover state: Ice maintains 4.8:1 with Charcoal text
- Selected state: Sky maintains 4.6:1 with Charcoal text

**Keyboard Navigation:**
- **Tab:** Moves focus to list, then to first interactive item
- **Shift+Tab:** Reverse tab order
- **Arrow Down:** Moves focus to next item in list
- **Arrow Up:** Moves focus to previous item in list
- **Home:** Jumps to first item in list
- **End:** Jumps to last item in list
- **Enter/Space:** Activates focused item (triggers navigation or action)
- **Escape:** Clears selection (optional, based on use case)
- **Focus Indicators:** 2 pixel Ocean blue border visible on focused item

**Screen Reader Support:**
- **List Role:** Announced as "list with X items" or specific role (navigation, menu)
- **List Items:** Each item announced as "list item" with position (1 of 10)
- **Item Content:** Primary and secondary text read in sequence
- **Icons:** Icon purpose announced via aria-label (e.g., "document icon")
- **Selection State:** Announces "selected" when item is selected
- **Disabled Items:** Announces "disabled" or "unavailable"
- **Empty State:** Reads "No items found" message
- **Loading State:** Announces "Loading items" with aria-busy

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

### Best Practices

**Do:**
- Use leading icons consistently across all items for visual rhythm
- Left-align all text content for readability and scannability
- Truncate long primary text with ellipsis, show full text in tooltip
- Allow secondary text to wrap to 2 lines maximum before truncating
- Use muted color (Mist) for timestamps and metadata in trailing position
- Provide clear visual feedback for interactive items (hover, focus, selected)
- Group related lists with section headings
- Use flush variant for short lists (3-5 items) with strong content contrast
- Display most recent or important items at top of list

**Don't:**
- Don't use list for multi-column tabular data (use table instead)
- Don't exceed 20 items without scrolling or "Load more" pattern
- Don't make non-interactive items appear clickable with hover states
- Don't truncate important information without tooltip access
- Don't use color alone to convey status (add icons or text labels)
- Don't nest lists more than one level deep (consider tree component)
- Don't use inconsistent item heights within same list
- Don't apply dense variant to touch-primary interfaces

### Decision Matrix

| Scenario | Use List | Use Alternative | Reason |
|----------|----------|-----------------|--------|
| Navigation menu items | ✓ | - | Perfect use case |
| Activity feed with timestamps | ✓ | - | Sequential vertical display |
| Multi-column data comparison | - | Table/Data-grid | Need tabular structure |
| Parent-child hierarchy | - | Tree component | Need expand/collapse |
| 150+ items with filtering | - | Data-grid | Need pagination and search |
| Settings with toggle controls | ✓ | - | List with trailing switches |
| Contact cards with photos | ✓ or Card-grid | - | Either works, choose based on content |
| Search results | ✓ | - | Title and description per result |
| Task list with checkboxes | ✓ | - | List with leading checkboxes |
| Extremely long dataset (1000+) | - | Virtualizer | Performance optimization needed |

## 📱 Platform-Specific Adaptations

### Desktop (1024px and above)
- Use medium size (56 pixels item height) for optimal density
- Enable hover states for better interactivity feedback
- Display 15-20 items per viewport comfortably
- Allow mouse wheel scrolling for lists exceeding viewport
- Show tooltips on hover for truncated text
- Consider dense variant for sidebar navigation

### Tablet (768px - 1023px)
- Maintain medium size or increase to large for better touch targets
- Enable touch-friendly interactions (tap, swipe)
- Display 10-15 items per viewport
- Increase icon sizes slightly for better visibility
- Ensure trailing actions have adequate touch target size

### Mobile (<768px)
- Use large size (60 pixels item height) for touch accuracy
- Display 8-12 items per viewport
- Swipe gestures for item actions (swipe to delete, archive)
- Pull-to-refresh for updating list content
- Bottom sheet or modal for item actions instead of inline
- Reduce horizontal padding to 12-16 pixels for narrow screens
- Consider hiding secondary text if space constrained

### Dark Mode Adaptations
- List background changes to Void
- Item backgrounds use Void with Midnight for hover
- Primary text uses Platinum instead of Charcoal
- Secondary text uses Silver instead of Slate
- Trailing text uses Steel instead of Mist
- Icons use Silver instead of Slate
- Active icons use Cyan instead of Ocean
- Dividers use Graphite instead of Ash
- Selected items use Navy background instead of Sky
- Focus rings use Cyan instead of Ocean
- Maintain 7:1+ contrast ratios for text readability

## 🏭 ERP-Specific Guidelines

### Order Status History
**Context:** Order detail modal displays vertical timeline of status changes from creation to current state. Shows 5-10 status transitions with timestamps and user who made change. Users scan history to understand order progression and identify delays.

**Variant:** Default list with dividers

**Size:** Medium (56 pixels item height)

**Item Structure:**
- Leading icon: Status-specific badge icon (Matcha checkmark for completed, Ocean dot for in-progress)
- Primary text: Status name ("Order Placed", "Processing", "Shipped", "Delivered")
- Secondary text: User who triggered status change ("by John Smith")
- Trailing text: Timestamp ("2 hours ago" or "Jan 15, 10:30 AM")

**Interactions:**
- Read-only display, no hover or selection states
- Click item to expand details (optional, shows notes or location data)
- Most recent status at top, chronological order descending

**Placement:** Right panel of order detail modal, 350 pixels width, full modal height

### Recent Activity Feed
**Context:** Dashboard widget displays last 20 actions taken in system: orders created, inventory adjusted, production completed. Helps users track recent changes and identify issues quickly.

**Variant:** Flush list (no dividers) for clean appearance

**Size:** Small (48 pixels item height) for compact dashboard

**Item Structure:**
- Leading icon: Action-specific icon (document for order, box for inventory, cog for production)
- Primary text: Action description ("Order #1234 created")
- Secondary text: Additional context ("Customer: Acme Corp")
- Trailing text: Relative timestamp ("3 min ago", "1 hour ago")

**Interactions:**
- Hover state enabled
- Click item to navigate to relevant detail page
- Auto-refresh every 60 seconds for live updates

**Placement:** Dashboard widget, 400 pixels width, 600 pixels height with scroll

### Quick Access Menu
**Context:** Sidebar navigation lists 8-12 frequently used functions with icons and labels. Users click to navigate to different screens. Currently active screen indicated by selected state.

**Variant:** Flush list in sidebar

**Size:** Medium (56 pixels item height)

**Item Structure:**
- Leading icon: Function-specific icon (Ocean color when selected, Slate otherwise)
- Primary text: Function label ("Order List", "Inventory", "Production Schedule")
- Trailing icon: Chevron right icon (optional, indicates navigation)

**Interactions:**
- Hover state with Ice background
- Selected state with Sky background for current screen
- Click item to navigate to screen
- Keyboard Arrow key navigation supported

**Placement:** Left sidebar, 240 pixels width, below company logo

### Alert Notifications
**Context:** Notification panel displays unread system alerts: low stock warnings, overdue orders, quality failures. Priority badges indicate severity. Users dismiss notifications after reading.

**Variant:** Bordered list in dropdown panel

**Size:** Medium (56 pixels item height)

**Item Structure:**
- Leading icon: Alert type icon with color (Crimson for critical, Amber for warning)
- Primary text: Alert message ("SKU-123 below minimum stock")
- Secondary text: Additional details ("Current: 5 units, Min: 20 units")
- Trailing content: Dismiss X button, relative timestamp above

**Interactions:**
- Hover state enabled
- Click item to navigate to relevant screen
- Click dismiss X to remove notification
- Unread items have bold primary text
- Read items appear with normal weight text

**Placement:** Dropdown from bell icon in header, 400 pixels width, max 500 pixels height with scroll

### Production Line Selector
**Context:** Production scheduling interface displays list of 5-8 available production lines with current status. Planner selects line to assign job. Status badges show available/busy/down states.

**Variant:** Default list with dividers

**Size:** Medium (56 pixels item height)

**Item Structure:**
- Leading icon: Machine icon
- Primary text: Line name ("Line A", "Line B", "Line C")
- Secondary text: Current job number if busy ("Job #456 - Est. 2 hours remaining")
- Trailing content: Status badge (Matcha "Available", Amber "Busy", Crimson "Down")

**Interactions:**
- Hover state enabled for available lines only
- Click available line to select for job assignment
- Selected state persists on chosen line
- Busy and down lines appear disabled (no hover, reduced opacity)

**Placement:** Modal for job assignment, 450 pixels width, centered

## 🔗 Related Components

**Often Used Together:**
- **Icon:** Leading icons for visual identification of item type
- **Badge:** Status indicators in trailing position
- **Button:** Action buttons in trailing position (delete, edit, more)
- **Checkbox:** Leading checkboxes for multi-select lists
- **Avatar:** User profile images in leading position for contact lists
- **Tooltip:** Shows full text for truncated content on hover
- **Divider:** Explicit component for section separators within list

**Alternative Components:**
- **Table:** For multi-column data requiring tabular structure
- **Data-grid:** For large datasets with sorting, filtering, pagination
- **Tree:** For hierarchical data with parent-child relationships
- **Card-grid:** For image-heavy content in grid layout
- **Virtualizer:** For extremely large lists (1000+ items) requiring performance optimization
- **Menu:** For command lists with keyboard shortcuts and submenus

**Container Components:**
- **Panel:** Wraps list with header and footer sections
- **Card:** Encloses list in bordered container with shadow
- **Drawer:** Slide-out panel containing navigation list
- **Modal:** Dialog containing option selection list
- **Dropdown:** Popover containing selectable item list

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
- [ ] Color tokens correctly applied for light and dark modes
- [ ] Dividers use correct thickness (1 pixel)
- [ ] Item height meets minimum 48 pixels for interactive lists
- [ ] Icons consistent size and alignment across all items

**Interactive States:**
- [ ] Hover state implemented for interactive items with Ice background
- [ ] Focus state shows visible 2 pixel Ocean border indicator
- [ ] Selected state persists with Sky background until deselected
- [ ] Pressed state provides tactile feedback
- [ ] Disabled items appear muted with Mist text and no-cursor
- [ ] Loading state shows skeleton animation during data fetch
- [ ] Empty state displays helpful message when no items
- [ ] Error state shows clear message with retry option

**Accessibility:**
- [ ] Text contrast meets 4.5:1 minimum (Charcoal on White = 11.5:1)
- [ ] Icon contrast meets 3:1 minimum (Slate on White = 8.2:1)
- [ ] Keyboard navigation supports Tab, Arrow keys, Enter, Home/End
- [ ] Focus indicators visible and meet 2 pixel minimum thickness
- [ ] Screen reader announces list structure, item position, selection state
- [ ] Touch targets meet 48 pixels minimum on mobile
- [ ] Icons have accessible labels via aria-label or aria-describedby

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

**ERP-Specific:**
- [ ] Order Status History displays timeline with timestamps and users
- [ ] Recent Activity Feed shows last 20 actions with icons and descriptions
- [ ] Quick Access Menu indicates current screen with selected state
- [ ] Alert Notifications distinguish unread items with bold text
- [ ] Production Line Selector shows status badges and disables busy lines
- [ ] Icons appropriate for ERP context (documents, inventory, production)

**Performance:**
- [ ] List length limited to 100 items without virtualization
- [ ] Pagination or "Load more" pattern for longer lists
- [ ] Loading state prevents layout shift during data fetch
- [ ] Virtualizer considered for lists exceeding 100 items

---
*List Component Specification | Framework-Agnostic | v1.0*