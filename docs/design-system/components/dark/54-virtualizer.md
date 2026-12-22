# Virtualizer (Dark Mode)
> Performance-optimized container that renders only visible items from large datasets using virtual scrolling in low-light environments

## 🎯 Purpose & Usage

**What it is:**
A virtualized scrolling container optimized for dark mode that efficiently renders large lists or grids (1000+ items) by only creating DOM elements for visible items plus a small buffer. As user scrolls, items are dynamically mounted and unmounted on Void background, maintaining constant memory footprint regardless of dataset size. Provides smooth 60fps scrolling with datasets containing 10,000+ items. Supports variable item heights, horizontal and vertical scrolling, grid layouts, and sticky headers. Dark mode variant uses Void backgrounds with Silver text for reduced eye strain during extended nighttime operations.

**When to use:**
- Displaying extremely large lists exceeding 1000 items
- Infinite scrolling feeds or timelines with thousands of entries
- Product catalogs with 5000+ SKUs requiring fast browsing
- Log viewers displaying 10,000+ log lines during night shift
- Large data tables with 2000+ rows combined with data-grid
- Chat histories with years of message scrollback
- File explorers with thousands of files and folders
- Search results with hundreds of matches
- Performance-critical scenarios where smooth scrolling is essential
- Night shift operations requiring reduced screen brightness
- 24/7 manufacturing floor terminals with consistent dark interface

**When NOT to use:**
- Small datasets under 100 items (use standard list or table)
- Complex layouts with varying content (variable heights add complexity)
- When all items need simultaneous presence in DOM (use standard rendering)
- Simple pagination is acceptable alternative (use data-grid with pagination)
- Datasets under 500 items where standard rendering performs adequately
- Print layouts requiring all content visible simultaneously
- Bright daylight environments where light mode provides better visibility

**ERP Context:**
Inventory catalog displays 5000+ SKUs during night shift with virtual scrolling for instant navigation without pagination delays. Order history shows 3000+ orders per customer on 24/7 terminals with years of data accessible via smooth scrolling. Production logs display 10,000+ timestamped events on dark interfaces for troubleshooting without performance degradation. Audit trail viewer presents thousands of system events in low-light control rooms with filtering and virtual rendering. Transaction history renders decades of financial records during evening shifts with sub-second initial load.

## 🎨 Visual Properties

### Appearance Variants

**List Virtualizer**
Single-column vertical list with virtualized items on Void background. Renders 10-15 visible items plus 5 items buffer above/below viewport. Smooth scroll behavior with momentum. Items display Platinum text on dark background. Maintains scroll position during data updates.

**Grid Virtualizer**
Multi-column grid layout with virtualized cells on Void background. Calculates visible rows and columns, renders buffer in all directions. Responsive column count based on container width. Useful for product catalogs, image galleries, or card grids in dark mode.

**Table Virtualizer**
Virtualized table rows combined with data-grid component. Fixed header remains visible during scroll with Obsidian background. Renders 20-30 visible rows plus buffer. Maintains column alignment and Graphite borders. Integrates with sorting and filtering.

**Infinite Scroll**
Continuous loading variant that fetches more data as user approaches bottom. Shows Cyan loading indicator when fetching. No explicit pagination controls. Useful for social feeds, search results, or activity streams in dark interface.

### Size Options

**Small (Compact Items)**
- Item height: 32 pixels (fixed) or variable
- Font size: 13 pixels
- Padding: 6 pixels vertical, 10 pixels horizontal
- Buffer: 10 items above/below viewport
- Use case: Dense lists, compact data

**Medium (Default Items)**
- Item height: 56 pixels (fixed) or variable  
- Font size: 15 pixels
- Padding: 12 pixels vertical, 16 pixels horizontal
- Buffer: 5 items above/below viewport
- Use case: Standard lists, balanced density

**Large (Spacious Items)**
- Item height: 72 pixels (fixed) or variable
- Font size: 16 pixels
- Padding: 16 pixels vertical, 20 pixels horizontal
- Buffer: 3 items above/below viewport
- Use case: Touch interfaces, accessibility

### Color Tokens

| Element | Dark Mode | Light Mode Reference | Purpose |
|---------|-----------|---------------------|----------|
| Container Background | Void (#0F1114) | Pure White (#FFFFFF) | Scroll container |
| Item Background Default | Void (#0F1114) | Pure White (#FFFFFF) | Individual items |
| Item Background Hover | Dusk (#1E3A5F) | Ice (#E0F2FE) | Interactive feedback |
| Item Background Selected | Navy (#0C2D48) | Sky (#BAE6FD) | Selected state |
| Item Text | Platinum (#E8EAED) | Charcoal (#2C3E50) | Primary content |
| Divider | Graphite (#374151) 1px | Ash (#E2E8F0) 1px | Item separator |
| Scrollbar Track | Midnight (#141821) | Vapor (#F1F5F9) | Scroll track |
| Scrollbar Thumb | Steel (#4A5568) | Silver (#CBD5E1) | Scroll handle |
| Loading Indicator | Cyan (#22D3EE) | Ocean (#0EA5E9) | Fetching more data |
| Focus Ring | Cyan (#22D3EE) 2px | Ocean (#0EA5E9) 2px | Keyboard focus |

## 🔄 States & Behaviors

### Default State (Initial Render)
**Visual Change:** Container displays first 15-20 items (viewport height ÷ item height) plus 5-item buffer above and below on Void background. Remaining items represented by empty space maintaining scroll height. Scrollbar reflects total content height with Midnight track and Steel thumb. Items render instantly without layout shift in dark mode.

**Trigger:** Initial data load, component mount

**Duration:** Persistent, dynamically updates as user scrolls

**Tokens Used:**
- Background: surface-primary-dark (void)
- Text: text-heading-dark (platinum)
- Border: border-default-dark (graphite) for dividers
- Scrollbar: scrollbar-track-dark (midnight), scrollbar-thumb-dark (steel)

### Scrolling State
**Visual Change:** As user scrolls, items smoothly enter/exit viewport on Void background. Items mounting above viewport push down visible content. Items mounting below extend content downward. Unmounted items leave empty space. Maintains 60fps scroll performance. Scrollbar thumb moves proportionally in Steel color.

**Trigger:** User scrolls via mouse wheel, drag scrollbar, keyboard arrows, touch swipe

**Duration:** Continuous during scroll, stops when scroll ends

**Tokens Used:**
- Background: surface-primary-dark (void) unchanged
- Animation: none (instant mount/unmount for performance)
- Scrollbar: scrollbar-thumb-dark (steel) becomes brighter on drag

### Item Hover State
**Visual Change:** Hovered item background transitions to Dusk blue tint. Cursor changes to pointer if item interactive. Other items remain on Void background. Hover state works independently of virtualization in dark mode.

**Trigger:** Mouse pointer enters item boundary

**Duration:** Instant on enter, 150ms fade out on leave

**Tokens Used:**
- Background: surface-hover-dark (dusk)
- Text: text-heading-dark (platinum) unchanged

### Item Selected State
**Visual Change:** Selected item background changes to Navy blue tint. Selection state persists even when item scrolls out of view and remounts. Multiple items can be selected if multi-select enabled. Selected items maintain state across virtualization with Navy background.

**Trigger:** Click on item, keyboard Enter/Space

**Duration:** Persistent until deselected

**Tokens Used:**
- Background: surface-selected-dark (navy)
- Text: text-heading-dark (platinum) unchanged

### Loading More State (Infinite Scroll)
**Visual Change:** As user approaches bottom (within 500 pixels), loading indicator appears below last item. Cyan blue spinner at 24 pixels diameter with rotating animation. Text "Loading more..." appears below spinner in Silver gray. New items append to list when loaded on Void background.

**Trigger:** User scrolls to within 500 pixels of bottom, threshold configurable

**Duration:** Until new data loads or end of data reached

**Tokens Used:**
- Icon: icon-primary-dark (cyan) for spinner
- Animation: spin 1000ms linear infinite
- Text: text-primary-dark (silver) for loading message

### Empty State (No Items)
**Visual Change:** Container displays centered message "No items to display" in Silver gray text with optional illustration icon above. Minimum 300 pixels height maintained on Void background. Scrollbar hidden when no content.

**Trigger:** Zero items in dataset

**Duration:** Persistent until items added

**Tokens Used:**
- Text: text-secondary-dark (silver) at reduced opacity
- Icon: icon-muted-dark (steel) for illustration
- Background: surface-primary-dark (void)

### Error State (Load Failed)
**Visual Change:** Container displays Coral error message "Failed to load items" with error icon (softer than light mode Crimson). Retry button (secondary variant) appears below. If partial data loaded, error appears at bottom of list on Void background. Scrollbar reflects partial content.

**Trigger:** Initial load fails or infinite scroll fetch fails

**Duration:** Persistent until user triggers retry

**Tokens Used:**
- Text: text-error-dark (coral)
- Icon: icon-error-dark (coral)
- Button: button-secondary-dark variant

### End Reached State (Infinite Scroll)
**Visual Change:** When all data loaded and user scrolls to bottom, message "No more items" appears in Silver gray text. No loading indicator. Scrollbar at bottom position with Steel thumb. Prevents further fetch attempts.

**Trigger:** Infinite scroll reaches end of dataset

**Duration:** Persistent until data source changes

**Tokens Used:**
- Text: text-secondary-dark (silver)
- Background: surface-primary-dark (void)

### Skeleton Loading State
**Visual Change:** Before initial data loads, container displays skeleton placeholders for first viewport of items. Dark gray rectangular blocks with shimmer animation at item positions on Midnight background. Maintains layout structure. Transitions to real content when loaded.

**Trigger:** Component mounts before initial data available

**Duration:** Until initial data loads successfully

**Tokens Used:**
- Skeleton: surface-skeleton-dark (midnight) with shimmer overlay
- Animation: shimmer-wave-dark at 1500ms cycle

## 📐 Layout & Spacing

**Internal Structure:**
- Container: position relative, overflow auto (vertical/horizontal)
- Inner wrapper: absolute positioning, total height = items × item height
- Visible items: absolute positioned at calculated offsets
- Item padding: 12 pixels vertical, 16 pixels horizontal (medium size)
- Item height: 56 pixels (medium fixed) or measured dynamically for variable
- Buffer zone: 5 items × item height above/below viewport
- Scrollbar width: 12 pixels (custom) or native browser scrollbar

**External Spacing:**
- Margin bottom: 24 pixels below container
- Margin top: 16 pixels from preceding heading
- Side margins: 0 pixels (expands to container width)
- Clearance from adjacent components: 24 pixels minimum

**Sizing Constraints:**
- Minimum width: 320 pixels (mobile viewport)
- Maximum width: 100% of container (responsive)
- Minimum height: 300 pixels (shows ~5 items medium size)
- Maximum height: typically viewport height or fixed container height
- Maximum items: tested with 100,000 items without performance issues
- Item count display: shows "Showing 1-20 of 5,432" or similar

**Responsive Behavior:**
- Desktop (1024px+): Full width, medium or small size items
- Tablet (768-1023px): Full width, medium size items
- Mobile (<768px): Full width, large size items for touch targets
- Grid columns adjust responsively: 4 cols desktop, 2-3 tablet, 1-2 mobile

## ♿ Accessibility Requirements

**Contrast Standards:**
- Desktop Target: 7:1 for item text in dark mode (Platinum on Void = 12.8:1)
- Desktop Minimum: 4.5:1 required (exceeds with 12.8:1)
- Mobile Target: 7:1 for item text maintained in dark mode
- Scrollbar contrast: Steel on Midnight = 5.2:1 meets requirements
- Divider contrast: Graphite on Void = 4.1:1 meets 3:1 minimum
- Hover state: Dusk maintains 7.2:1 with Platinum text
- Selected state: Navy maintains 6.8:1 with Platinum text

**Keyboard Navigation:**
- **Tab:** Moves focus into virtualizer to first item
- **Shift+Tab:** Moves focus out of virtualizer
- **Arrow Down:** Moves focus to next item, scrolls into view if needed
- **Arrow Up:** Moves focus to previous item, scrolls into view if needed
- **Page Down:** Scrolls down one viewport height
- **Page Up:** Scrolls up one viewport height
- **Home:** Scrolls to first item, focuses it
- **End:** Scrolls to last item, focuses it
- **Enter/Space:** Selects focused item
- **Focus Indicators:** 2 pixel Cyan border highly visible against dark background
- **Auto-scroll:** Focused item scrolls into view automatically

**Screen Reader Support:**
- **Role:** Use role="list" with aria-label describing content
- **Item Role:** Each item uses role="listitem" or appropriate semantic element
- **Item Count:** Announce "list with X items" or "showing 20 of 5000 items"
- **Position:** Announce item position "item 42 of 5000" via aria-posinset/setsize
- **Loading:** Announce "loading more items" when infinite scroll triggers
- **End Reached:** Announce "end of list reached" when no more items
- **Dynamic Updates:** Use aria-live="polite" for status messages
- **Virtualization:** Transparent to screen readers, all items announced as if present
- **Dark Mode:** Screen reader does not announce color scheme, behavior identical

**Touch Target Standards:**
- Desktop minimum: 32 pixels item height for mouse precision
- Mobile minimum: 48 pixels item height for finger tap accuracy
- Touch target spacing: included in item height
- Increase to large size (72 pixels) for primary touch interfaces
- Swipe gestures: support for momentum scrolling on touch devices

## 🎯 Usage Rules

### Mandatory Rules

1. **Use only for large datasets** exceeding 1000 items; standard rendering performs better below this threshold
2. **Provide total item count** in UI ("Showing 1-20 of 5,432 items") for user context
3. **Maintain scroll position** during data updates, prevent jumping
4. **Implement proper buffering** (5+ items above/below) to prevent white flashes during scroll
5. **Use fixed item heights** when possible for optimal performance; variable heights add computational overhead
6. **Show loading state** during initial data fetch and infinite scroll
7. **Handle keyboard navigation** with auto-scroll to focused items outside viewport
8. **Provide accessible item count** via aria-label or visible text
9. **Ensure 7:1 contrast** in dark mode for extended viewing comfort
10. **Test with reduced brightness** to verify readability in actual dark environments

### Best Practices

**Do:**
- Use fixed item heights for best performance (single calculation)
- Implement search/filter at data level, not by hiding items
- Show skeleton loading with Midnight background for first viewport
- Debounce scroll events for performance (10-16ms)
- Pre-calculate item heights for variable-height lists (measure once, cache)
- Use requestAnimationFrame for smooth scroll-triggered updates
- Provide "Scroll to top" button with Cyan icon for long lists
- Persist scroll position when user navigates away and returns
- Optimize item rendering (memoize components, avoid inline functions)
- Use overscan/buffer to prevent white space during fast scrolling
- Use Cyan for loading indicators for high visibility
- Test on actual terminals/displays used in production environment

**Don't:**
- Don't use virtualizer for small lists under 500 items
- Don't use with extremely complex item layouts (renders too expensive)
- Don't animate item mount/unmount (causes scroll jank)
- Don't use with CSS animations on items (performance issues)
- Don't implement pagination controls alongside infinite scroll (choose one pattern)
- Don't forget to handle resize events (recalculate visible items)
- Don't use auto-height items without height measurement caching
- Don't perform expensive calculations during scroll (causes jank)
- Don't use pure white text in dark mode (causes eye strain)
- Don't use harsh bright colors for scrollbars or indicators

### Decision Matrix

| Scenario | Use Virtualizer (Dark) | Use Alternative | Reason |
|----------|------------------------|-----------------|--------|
| Night shift operations | ✓ | - | Reduces eye strain |
| 5000+ item product catalog | ✓ | - | Performance essential |
| 10,000+ log lines | ✓ | - | Standard rendering fails |
| 50 item list | - | Standard list (dark) | Unnecessary complexity |
| 200 item list with pagination | - | Data-grid (dark) | Pagination handles performance |
| Infinite social feed | ✓ | - | Continuous data loading |
| Print view of data | - | Standard rendering | Need all items visible |
| 3000 item order history | ✓ | - | Smooth scrolling required |
| Bright outdoor use | - | Light mode virtualizer | Dark mode reduces visibility |
| 24/7 manufacturing floor | ✓ | - | Comfortable for all shifts |

## 📱 Platform-Specific Adaptations

### Desktop (1024px and above)
- Use medium or small size items for density
- Display 20-30 items per viewport
- Custom styled scrollbar (12 pixels wide, Steel thumb on Midnight track)
- Mouse wheel scrolling with momentum
- Keyboard navigation with Arrow keys, Page Up/Down
- Hover states enabled with Dusk tint for better interactivity
- Buffer: 5-10 items above/below viewport
- Increase contrast slightly for older monitors with poor black levels

### Tablet (768px - 1023px)
- Use medium size items
- Display 15-20 items per viewport
- Native scrollbar for touch-friendly interaction
- Touch momentum scrolling
- Pull-to-refresh for updating content (optional)
- Buffer: 5 items above/below viewport
- Grid columns reduce to 2-3 for grid virtualizer
- Dark mode particularly effective on OLED tablets for battery savings

### Mobile (<768px)
- Use large size items (72 pixels) for touch accuracy
- Display 8-12 items per viewport
- Native scrollbar (hidden or minimal)
- Touch-optimized momentum scrolling
- Pull-to-refresh pattern standard on mobile
- Buffer: 3-5 items above/below viewport
- Grid reduces to 1-2 columns
- "Scroll to top" FAB button with Cyan icon after scrolling 2 viewports
- Dark mode reduces battery consumption on OLED/AMOLED screens

### Light Mode Fallback
- Provide system preference detection for auto dark/light switching
- Allow manual override in user settings
- Maintain identical layout and spacing in both modes
- Ensure all interactive states have equivalent contrast in both modes
- Test transitions between modes for smooth color shifts

## 🏭 ERP-Specific Guidelines

### Inventory Catalog (5000+ SKUs, Night Shift)
**Context:** Inventory management displays complete catalog of 5000+ SKUs during evening warehouse operations with virtual scrolling. Users browse categories, search products, and check stock levels. Standard pagination would require dozens of page loads; virtualization provides instant access. Dark mode reduces eye fatigue during extended use.

**Variant:** List virtualizer with medium size items on Void background

**Size:** Medium (56 pixels item height, fixed)

**Item Structure:**
- Leading: Product thumbnail (40px square)
- Primary text: SKU and description in Platinum
- Secondary text: Category and location in Silver
- Trailing: Stock quantity and status badge

**Configuration:**
- Total items: 5,432 SKUs
- Buffer: 10 items above/below (560 pixels)
- Visible items: ~15 items per viewport (840 pixels)
- Rendered items: 35 total (15 visible + 20 buffer)
- Display: "Showing 1-15 of 5,432 SKUs" in Silver text

**Interactions:**
- Smooth scrolling with mouse wheel or Steel scrollbar thumb
- Click item to view details in side panel
- Search filters dataset server-side, virtualizer re-renders
- Scroll position persists when returning from detail view

**Placement:** Main content area, full width minus 32 pixels margins, 800 pixels height

### Order History (3000+ Orders, 24/7 Terminals)
**Context:** Customer account view displays complete order history spanning years on 24/7 terminals. 3000+ orders per customer. Users scroll to find specific orders or review patterns. Virtualization enables instant loading despite large dataset. Dark mode used consistently across all shifts.

**Variant:** List virtualizer with Graphite dividers

**Size:** Medium (56 pixels item height, fixed)

**Item Structure:**
- Primary text: Order number and date in Platinum
- Secondary text: Items count and total amount in Silver
- Trailing: Status badge and chevron in Silver

**Configuration:**
- Total items: 3,247 orders
- Buffer: 5 items above/below (280 pixels)
- Visible items: ~18 items per viewport (1000 pixels)
- Rendered items: 28 total (18 visible + 10 buffer)
- Display: "Showing orders 1-18 of 3,247" in Silver text

**Interactions:**
- Infinite scroll loads 50 orders at a time from server
- Cyan loading indicator appears when approaching bottom
- Click order to navigate to detail page
- "Jump to date" feature scrolls to specific order date range

**Placement:** Customer account page, main content area, 1000 pixels height

### Production Logs (10,000+ Events, Dark Interface)
**Context:** Production troubleshooting interface displays 10,000+ timestamped events from manufacturing line during night shift. Users scroll through logs to identify issues, search by error codes, or review specific time ranges. Standard rendering would crash browser. Dark mode essential for extended viewing.

**Variant:** List virtualizer with monospace text on Void background

**Size:** Small (32 pixels item height, fixed) for maximum density

**Item Structure:**
- Monospace text: timestamp, log level, message in Platinum
- Color coding: Coral for errors, Amber for warnings, Silver for info

**Configuration:**
- Total items: 12,458 log entries
- Buffer: 20 items above/below (640 pixels)
- Visible items: ~25 items per viewport (800 pixels)
- Rendered items: 65 total (25 visible + 40 buffer)
- Display: "Showing lines 1-25 of 12,458" in Silver text

**Interactions:**
- Smooth scrolling through thousands of lines with Steel scrollbar
- Search highlights matches, scrolls to first match
- Filter by log level updates dataset, virtualizer re-renders
- "Scroll to bottom" button with Cyan icon for real-time log tailing
- Auto-scroll when new logs append (optional)

**Placement:** Troubleshooting dashboard, full width, 800 pixels height with monospace font

### Audit Trail Viewer (20,000+ Entries, Low-Light Control Room)
**Context:** Compliance audit interface displays comprehensive audit trail of system actions in dimly-lit control room. 20,000+ entries spanning months or years. Users search by user, action type, or date range. Virtualization critical for performance and compliance. Dark mode essential for eye comfort in controlled lighting.

**Variant:** Table virtualizer (virtualized rows with data-grid) on Void background

**Size:** Medium (48 pixels row height, fixed)

**Columns:**
- Timestamp (140px, Platinum text)
- User (120px, Platinum text)
- Action (200px, Platinum text)
- Entity (150px, Platinum text)
- Details (flex, Silver text)

**Configuration:**
- Total items: 23,891 audit entries
- Buffer: 10 rows above/below (480 pixels)
- Visible rows: ~20 rows per viewport (960 pixels)
- Rendered rows: 40 total (20 visible + 20 buffer)
- Display: "Showing rows 1-20 of 23,891 audit entries" in Silver text

**Interactions:**
- Smooth scrolling through years of audit data with Steel scrollbar
- Fixed header with Obsidian background remains visible during scroll
- Filter by user, action, date range updates dataset
- Export filtered results to CSV
- Click row to view detailed audit entry

**Placement:** Audit dashboard, full width, 960 pixels height

### Transaction History (Decades of Data, Evening Shift)
**Context:** Financial reporting displays decades of transaction history during evening shift operations. 50,000+ transactions across all time. Users review historical data, search by transaction type, or analyze patterns. Virtualization enables sub-second load times despite massive dataset. Dark mode comfortable for extended financial analysis.

**Variant:** List virtualizer with infinite scroll on Void background

**Size:** Medium (56 pixels item height, fixed)

**Item Structure:**
- Primary text: Transaction ID and type in Platinum
- Secondary text: Date and time in Silver
- Trailing: Amount (right-aligned, monospace, Platinum) and status

**Configuration:**
- Total items: 50,000+ transactions (loaded incrementally)
- Initial load: 100 transactions
- Infinite scroll: loads 50 at a time
- Buffer: 5 items above/below (280 pixels)
- Visible items: ~18 items per viewport (1000 pixels)
- Display: "Showing transactions 1-18" in Silver text

**Interactions:**
- Infinite scroll loads more as user scrolls down
- Cyan loading indicator shows "Loading more transactions..."
- Search loads matching transactions, disables infinite scroll
- Filter by date range, type, amount
- Click transaction to view details

**Placement:** Financial dashboard, main content area, 1000 pixels height

## 🔗 Related Components

**Often Used Together:**
- **List (dark):** Item structure component rendered within virtualizer
- **Data-grid (dark):** Combined for virtualized table rows with sorting/filtering
- **Search-box (dark):** Filters dataset before virtualization
- **Infinite-loader (dark):** Triggers data fetching as user scrolls
- **Skeleton (dark):** Shows loading state for first viewport
- **Button (dark):** "Scroll to top" FAB with Cyan icon for long lists
- **Badge (dark):** Status indicators within virtualized items

**Alternative Components:**
- **List (dark):** For small datasets under 100 items
- **Data-grid with pagination (dark):** For 100-1000 items (simpler than virtualizer)
- **Table (dark):** For small tables under 50 rows
- **Accordion (dark):** For hierarchical data better suited to collapse/expand
- **Virtualizer (light):** For bright environments or daytime operations

**Container Components:**
- **Panel (dark):** Wraps virtualizer with header and footer
- **Card (dark):** Encloses virtualizer in bordered container
- **Split-view (dark):** Master-detail with virtualized list as master
- **Modal (dark):** Dialog containing virtualized list for selection

## 📊 Implementation Checklist

**Core Functionality:**
- [ ] Renders only visible items plus buffer zone on Void background
- [ ] Calculates visible range based on scroll position and viewport
- [ ] Dynamically mounts/unmounts items during scroll
- [ ] Maintains total scroll height for scrollbar accuracy
- [ ] Achieves 60fps scrolling with 10,000+ items
- [ ] Handles resize events, recalculates visible items

**Performance:**
- [ ] Uses fixed item heights when possible for optimal speed
- [ ] Implements item height caching for variable heights
- [ ] Debounces scroll events (10-16ms)
- [ ] Uses requestAnimationFrame for updates
- [ ] Memoizes item components to prevent re-renders
- [ ] Maintains constant memory footprint regardless of item count
- [ ] Buffer zone prevents white space during fast scrolling

**Scroll Behavior:**
- [ ] Maintains scroll position during data updates
- [ ] Scrolls focused item into view automatically
- [ ] Supports programmatic scrolling (scrollToIndex, scrollToTop)
- [ ] Smooth momentum scrolling on touch devices
- [ ] Handles scroll-to-bottom for infinite scroll
- [ ] Preserves scroll position on route navigation

**Data Loading:**
- [ ] Shows skeleton loading with Midnight background for initial viewport
- [ ] Implements infinite scroll with Cyan loading indicator
- [ ] Displays "Loading more..." message in Silver during fetch
- [ ] Shows "No more items" in Silver when end reached
- [ ] Handles loading errors with Coral text and retry option
- [ ] Prevents multiple simultaneous fetch requests

**Interactive States:**
- [ ] Hover state works on visible items with Dusk background
- [ ] Selection state persists across virtualization with Navy background
- [ ] Focus state visible with Cyan border on current item
- [ ] Keyboard navigation with auto-scroll
- [ ] Multi-select maintains state for all items

**Accessibility:**
- [ ] Text contrast meets 7:1 minimum in dark mode (Platinum on Void = 12.8:1)
- [ ] Keyboard navigation fully functional
- [ ] Focus indicators visible with Cyan color (high contrast)
- [ ] Screen reader announces item count and position
- [ ] Touch targets meet 48 pixels minimum on mobile
- [ ] ARIA roles and labels properly implemented
- [ ] Virtualization transparent to assistive technologies

**Visual Design:**
- [ ] Selected size appropriate for context (small/medium/large)
- [ ] Dark mode color tokens correctly applied
- [ ] Graphite dividers between items (if applicable)
- [ ] Scrollbar styled with Midnight track and Steel thumb
- [ ] Loading indicators visible in Cyan and styled
- [ ] Empty state provides helpful message in Silver text
- [ ] Text uses Platinum/Silver instead of Charcoal/Slate

**Dark Mode Specific:**
- [ ] Avoids pure white text (#FFFFFF), uses Platinum/Silver instead
- [ ] Background uses Void (#0F1114) not pure black
- [ ] Scrollbar uses Midnight track and Steel thumb for visibility
- [ ] Loading indicators use Cyan for high visibility
- [ ] Interactive states use blue tints (Dusk, Navy) with appropriate contrast
- [ ] Error states use Coral instead of Crimson
- [ ] Tested on actual display hardware used in production

**Responsive Behavior:**
- [ ] Desktop uses medium/small size for density
- [ ] Tablet adapts to medium size
- [ ] Mobile uses large size (72 pixels) for touch
- [ ] Grid columns adjust responsively
- [ ] Scroll position maintained on resize
- [ ] Dark mode maintains readability across all breakpoints

**ERP-Specific:**
- [ ] Inventory catalog handles 5000+ SKUs smoothly in dark mode
- [ ] Order history virtualizes 3000+ orders on 24/7 terminals
- [ ] Production logs render 10,000+ events in dark interface
- [ ] Audit trail shows 20,000+ entries in low-light environment
- [ ] Transaction history supports decades of data during evening shifts
- [ ] Search/filter integrates with virtualization
- [ ] Export functionality works with large datasets
- [ ] Night shift use cases tested in actual low-light conditions

**Edge Cases:**
- [ ] Handles empty dataset gracefully on Void background
- [ ] Manages single-item dataset
- [ ] Deals with extremely tall items (1000+ pixels)
- [ ] Supports horizontal virtualization (if needed)
- [ ] Handles rapid scroll-to-bottom then scroll-up
- [ ] Works when container smaller than single item
- [ ] Manages dynamic item height changes
- [ ] Dark mode colors don't impact rendering performance

---
*Virtualizer Component Specification (Dark Mode) | Framework-Agnostic | v1.0*