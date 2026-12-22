# Virtualizer
> Performance-optimized container that renders only visible items from large datasets using virtual scrolling

## 🎯 Purpose & Usage

**What it is:**
A virtualized scrolling container that efficiently renders large lists or grids (1000+ items) by only creating DOM elements for visible items plus a small buffer. As user scrolls, items are dynamically mounted and unmounted, maintaining constant memory footprint regardless of dataset size. Provides smooth 60fps scrolling with datasets containing 10,000+ items. Supports variable item heights, horizontal and vertical scrolling, grid layouts, and sticky headers.

**When to use:**
- Displaying extremely large lists exceeding 1000 items
- Infinite scrolling feeds or timelines with thousands of entries
- Product catalogs with 5000+ SKUs requiring fast browsing
- Log viewers displaying 10,000+ log lines
- Large data tables with 2000+ rows combined with data-grid
- Chat histories with years of message scrollback
- File explorers with thousands of files and folders
- Search results with hundreds of matches
- Performance-critical scenarios where smooth scrolling is essential

**When NOT to use:**
- Small datasets under 100 items (use standard list or table)
- Complex layouts with varying content (variable heights add complexity)
- When all items need simultaneous presence in DOM (use standard rendering)
- Simple pagination is acceptable alternative (use data-grid with pagination)
- Datasets under 500 items where standard rendering performs adequately
- Print layouts requiring all content visible simultaneously

**ERP Context:**
Inventory catalog displays 5000+ SKUs with virtual scrolling for instant navigation without pagination delays. Order history shows 3000+ orders per customer with years of data accessible via smooth scrolling. Production logs display 10,000+ timestamped events for troubleshooting without performance degradation. Audit trail viewer presents thousands of system events with filtering and virtual rendering. Transaction history renders decades of financial records with sub-second initial load.

## 🎨 Visual Properties

### Appearance Variants

**List Virtualizer**
Single-column vertical list with virtualized items. Renders 10-15 visible items plus 5 items buffer above/below viewport. Smooth scroll behavior with momentum. Pure White background. Maintains scroll position during data updates.

**Grid Virtualizer**
Multi-column grid layout with virtualized cells. Calculates visible rows and columns, renders buffer in all directions. Responsive column count based on container width. Useful for product catalogs, image galleries, or card grids.

**Table Virtualizer**
Virtualized table rows combined with data-grid component. Fixed header remains visible during scroll. Renders 20-30 visible rows plus buffer. Maintains column alignment and borders. Integrates with sorting and filtering.

**Infinite Scroll**
Continuous loading variant that fetches more data as user approaches bottom. Shows loading indicator when fetching. No explicit pagination controls. Useful for social feeds, search results, or activity streams.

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

| Element | Light Mode | Dark Mode | Purpose |
|---------|-----------|-----------|----------|
| Container Background | Pure White (#FFFFFF) | Void (#0F1114) | Scroll container |
| Item Background Default | Pure White (#FFFFFF) | Void (#0F1114) | Individual items |
| Item Background Hover | Ice (#E0F2FE) | Dusk (#1E3A5F) | Interactive feedback |
| Item Background Selected | Sky (#BAE6FD) | Navy (#0C2D48) | Selected state |
| Item Text | Charcoal (#2C3E50) | Platinum (#E8EAED) | Primary content |
| Divider | Ash (#E2E8F0) 1px | Graphite (#374151) 1px | Item separator |
| Scrollbar Track | Vapor (#F1F5F9) | Midnight (#141821) | Scroll track |
| Scrollbar Thumb | Silver (#CBD5E1) | Steel (#4A5568) | Scroll handle |
| Loading Indicator | Ocean (#0EA5E9) | Cyan (#22D3EE) | Fetching more data |
| Focus Ring | Ocean (#0EA5E9) 2px | Cyan (#22D3EE) 2px | Keyboard focus |

## 🔄 States & Behaviors

### Default State (Initial Render)
**Visual Change:** Container displays first 15-20 items (viewport height ÷ item height) plus 5-item buffer above and below. Remaining items represented by empty space maintaining scroll height. Scrollbar reflects total content height. Items render instantly without layout shift.

**Trigger:** Initial data load, component mount

**Duration:** Persistent, dynamically updates as user scrolls

**Tokens Used:**
- Background: surface-primary (white)
- Text: text-heading (charcoal)
- Border: border-default (ash) for dividers
- Scrollbar: scrollbar-track (vapor), scrollbar-thumb (silver)

### Scrolling State
**Visual Change:** As user scrolls, items smoothly enter/exit viewport. Items mounting above viewport push down visible content. Items mounting below extend content downward. Unmounted items leave empty space. Maintains 60fps scroll performance. Scrollbar thumb moves proportionally.

**Trigger:** User scrolls via mouse wheel, drag scrollbar, keyboard arrows, touch swipe

**Duration:** Continuous during scroll, stops when scroll ends

**Tokens Used:**
- Background: surface-primary (white) unchanged
- Animation: none (instant mount/unmount for performance)
- Scrollbar: scrollbar-thumb (silver) becomes darker on drag

### Item Hover State
**Visual Change:** Hovered item background transitions to Ice blue tint. Cursor changes to pointer if item interactive. Other items remain unaffected. Hover state works independently of virtualization.

**Trigger:** Mouse pointer enters item boundary

**Duration:** Instant on enter, 150ms fade out on leave

**Tokens Used:**
- Background: surface-hover (ice)
- Text: text-heading (charcoal) unchanged

### Item Selected State
**Visual Change:** Selected item background changes to Sky blue tint. Selection state persists even when item scrolls out of view and remounts. Multiple items can be selected if multi-select enabled. Selected items maintain state across virtualization.

**Trigger:** Click on item, keyboard Enter/Space

**Duration:** Persistent until deselected

**Tokens Used:**
- Background: surface-selected (sky)
- Text: text-heading (charcoal) unchanged

### Loading More State (Infinite Scroll)
**Visual Change:** As user approaches bottom (within 500 pixels), loading indicator appears below last item. Ocean blue spinner at 24 pixels diameter with rotating animation. Text "Loading more..." appears below spinner in Slate gray. New items append to list when loaded.

**Trigger:** User scrolls to within 500 pixels of bottom, threshold configurable

**Duration:** Until new data loads or end of data reached

**Tokens Used:**
- Icon: icon-primary (ocean) for spinner
- Animation: spin 1000ms linear infinite
- Text: text-primary (slate) for loading message

### Empty State (No Items)
**Visual Change:** Container displays centered message "No items to display" in Slate gray text with optional illustration icon above. Minimum 300 pixels height maintained. Scrollbar hidden when no content.

**Trigger:** Zero items in dataset

**Duration:** Persistent until items added

**Tokens Used:**
- Text: text-secondary (slate) at reduced opacity
- Icon: icon-muted (mist) for illustration
- Background: surface-primary (white)

### Error State (Load Failed)
**Visual Change:** Container displays Crimson error message "Failed to load items" with error icon. Retry button (secondary variant) appears below. If partial data loaded, error appears at bottom of list. Scrollbar reflects partial content.

**Trigger:** Initial load fails or infinite scroll fetch fails

**Duration:** Persistent until user triggers retry

**Tokens Used:**
- Text: text-error (crimson)
- Icon: icon-error (crimson)
- Button: button-secondary variant

### End Reached State (Infinite Scroll)
**Visual Change:** When all data loaded and user scrolls to bottom, message "No more items" appears in Slate gray text. No loading indicator. Scrollbar at bottom position. Prevents further fetch attempts.

**Trigger:** Infinite scroll reaches end of dataset

**Duration:** Persistent until data source changes

**Tokens Used:**
- Text: text-secondary (slate)
- Background: surface-primary (white)

### Skeleton Loading State
**Visual Change:** Before initial data loads, container displays skeleton placeholders for first viewport of items. Gray rectangular blocks with shimmer animation at item positions. Maintains layout structure. Transitions to real content when loaded.

**Trigger:** Component mounts before initial data available

**Duration:** Until initial data loads successfully

**Tokens Used:**
- Skeleton: surface-skeleton (vapor) with shimmer overlay
- Animation: shimmer-wave at 1500ms cycle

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
- Desktop Target: 4.5:1 for item text (Charcoal on White = 11.5:1)
- Desktop Minimum: 3:1 for dividers (Ash on White = 3.4:1)
- Mobile Target: 7:1 for item text (exceeds with 11.5:1)
- Scrollbar contrast: Silver on Vapor = 7.4:1 excellent
- Hover state: Ice maintains 4.8:1 with Charcoal text
- Selected state: Sky maintains 4.6:1 with Charcoal text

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
- **Focus Indicators:** 2 pixel Ocean blue border visible on focused item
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

### Best Practices

**Do:**
- Use fixed item heights for best performance (single calculation)
- Implement search/filter at data level, not by hiding items
- Show skeleton loading for first viewport before data loads
- Debounce scroll events for performance (10-16ms)
- Pre-calculate item heights for variable-height lists (measure once, cache)
- Use requestAnimationFrame for smooth scroll-triggered updates
- Provide "Scroll to top" button for long lists
- Persist scroll position when user navigates away and returns
- Optimize item rendering (memoize components, avoid inline functions)
- Use overscan/buffer to prevent white space during fast scrolling

**Don't:**
- Don't use virtualizer for small lists under 500 items
- Don't use with extremely complex item layouts (renders too expensive)
- Don't animate item mount/unmount (causes scroll jank)
- Don't use with CSS animations on items (performance issues)
- Don't implement pagination controls alongside infinite scroll (choose one pattern)
- Don't forget to handle resize events (recalculate visible items)
- Don't use auto-height items without height measurement caching
- Don't perform expensive calculations during scroll (causes jank)

### Decision Matrix

| Scenario | Use Virtualizer | Use Alternative | Reason |
|----------|-----------------|-----------------|--------|
| 5000+ item product catalog | ✓ | - | Performance essential |
| 10,000+ log lines | ✓ | - | Standard rendering fails |
| 50 item list | - | Standard list | Unnecessary complexity |
| 200 item list with pagination | - | Data-grid | Pagination handles performance |
| Infinite social feed | ✓ | - | Continuous data loading |
| Print view of data | - | Standard rendering | Need all items visible |
| 3000 item order history | ✓ | - | Smooth scrolling required |
| Complex variable layouts | - | Pagination | Virtualization too complex |
| Search results (100-500 items) | Either | - | Edge case, test both |
| File explorer (1000s files) | ✓ | - | Performance critical |

## 📱 Platform-Specific Adaptations

### Desktop (1024px and above)
- Use medium or small size items for density
- Display 20-30 items per viewport
- Custom styled scrollbar (12 pixels wide)
- Mouse wheel scrolling with momentum
- Keyboard navigation with Arrow keys, Page Up/Down
- Hover states enabled for better interactivity
- Buffer: 5-10 items above/below viewport

### Tablet (768px - 1023px)
- Use medium size items
- Display 15-20 items per viewport
- Native scrollbar for touch-friendly interaction
- Touch momentum scrolling
- Pull-to-refresh for updating content (optional)
- Buffer: 5 items above/below viewport
- Grid columns reduce to 2-3 for grid virtualizer

### Mobile (<768px)
- Use large size items (72 pixels) for touch accuracy
- Display 8-12 items per viewport
- Native scrollbar (hidden or minimal)
- Touch-optimized momentum scrolling
- Pull-to-refresh pattern standard on mobile
- Buffer: 3-5 items above/below viewport
- Grid reduces to 1-2 columns
- "Scroll to top" FAB button after scrolling 2 viewports

### Dark Mode Adaptations
- Container background changes to Void
- Item backgrounds use Void with Midnight for hover
- Item text uses Platinum instead of Charcoal
- Dividers use Graphite instead of Ash
- Selected items use Navy background instead of Sky
- Scrollbar track uses Midnight, thumb uses Steel
- Loading indicator uses Cyan instead of Ocean
- Focus rings use Cyan instead of Ocean
- Maintain 7:1+ contrast ratios for text readability

## 🏭 ERP-Specific Guidelines

### Inventory Catalog (5000+ SKUs)
**Context:** Inventory management displays complete catalog of 5000+ SKUs with virtual scrolling. Users browse categories, search products, and check stock levels. Standard pagination would require dozens of page loads; virtualization provides instant access.

**Variant:** List virtualizer with medium size items

**Size:** Medium (56 pixels item height, fixed)

**Item Structure:**
- Leading: Product thumbnail (40px square)
- Primary text: SKU and description
- Secondary text: Category and location
- Trailing: Stock quantity and status badge

**Configuration:**
- Total items: 5,432 SKUs
- Buffer: 10 items above/below (560 pixels)
- Visible items: ~15 items per viewport (840 pixels)
- Rendered items: 35 total (15 visible + 20 buffer)
- Display: "Showing 1-15 of 5,432 SKUs"

**Interactions:**
- Smooth scrolling with mouse wheel or scrollbar
- Click item to view details in side panel
- Search filters dataset server-side, virtualizer re-renders
- Scroll position persists when returning from detail view

**Placement:** Main content area, full width minus 32 pixels margins, 800 pixels height

### Order History (3000+ Orders)
**Context:** Customer account view displays complete order history spanning years. 3000+ orders per customer. Users scroll to find specific orders or review patterns. Virtualization enables instant loading despite large dataset.

**Variant:** List virtualizer with dividers

**Size:** Medium (56 pixels item height, fixed)

**Item Structure:**
- Primary text: Order number and date
- Secondary text: Items count and total amount
- Trailing: Status badge and chevron

**Configuration:**
- Total items: 3,247 orders
- Buffer: 5 items above/below (280 pixels)
- Visible items: ~18 items per viewport (1000 pixels)
- Rendered items: 28 total (18 visible + 10 buffer)
- Display: "Showing orders 1-18 of 3,247"

**Interactions:**
- Infinite scroll loads 50 orders at a time from server
- Loading indicator appears when approaching bottom
- Click order to navigate to detail page
- "Jump to date" feature scrolls to specific order date range

**Placement:** Customer account page, main content area, 1000 pixels height

### Production Logs (10,000+ Events)
**Context:** Production troubleshooting interface displays 10,000+ timestamped events from manufacturing line. Users scroll through logs to identify issues, search by error codes, or review specific time ranges. Standard rendering would crash browser.

**Variant:** List virtualizer with monospace text

**Size:** Small (32 pixels item height, fixed) for maximum density

**Item Structure:**
- Monospace text: timestamp, log level, message
- Color coding: Crimson for errors, Amber for warnings, Slate for info

**Configuration:**
- Total items: 12,458 log entries
- Buffer: 20 items above/below (640 pixels)
- Visible items: ~25 items per viewport (800 pixels)
- Rendered items: 65 total (25 visible + 40 buffer)
- Display: "Showing lines 1-25 of 12,458"

**Interactions:**
- Smooth scrolling through thousands of lines
- Search highlights matches, scrolls to first match
- Filter by log level updates dataset, virtualizer re-renders
- "Scroll to bottom" button for real-time log tailing
- Auto-scroll when new logs append (optional)

**Placement:** Troubleshooting dashboard, full width, 800 pixels height with monospace font

### Audit Trail Viewer (20,000+ Entries)
**Context:** Compliance audit interface displays comprehensive audit trail of system actions. 20,000+ entries spanning months or years. Users search by user, action type, or date range. Virtualization critical for performance and compliance (all data accessible without pagination).

**Variant:** Table virtualizer (virtualized rows with data-grid)

**Size:** Medium (48 pixels row height, fixed)

**Columns:**
- Timestamp (140px)
- User (120px)
- Action (200px)
- Entity (150px)
- Details (flex)

**Configuration:**
- Total items: 23,891 audit entries
- Buffer: 10 rows above/below (480 pixels)
- Visible rows: ~20 rows per viewport (960 pixels)
- Rendered rows: 40 total (20 visible + 20 buffer)
- Display: "Showing rows 1-20 of 23,891 audit entries"

**Interactions:**
- Smooth scrolling through years of audit data
- Fixed header remains visible during scroll
- Filter by user, action, date range updates dataset
- Export filtered results to CSV
- Click row to view detailed audit entry

**Placement:** Audit dashboard, full width, 960 pixels height

### Transaction History (Decades of Data)
**Context:** Financial reporting displays decades of transaction history. 50,000+ transactions across all time. Users review historical data, search by transaction type, or analyze patterns. Virtualization enables sub-second load times despite massive dataset.

**Variant:** List virtualizer with infinite scroll

**Size:** Medium (56 pixels item height, fixed)

**Item Structure:**
- Primary text: Transaction ID and type
- Secondary text: Date and time
- Trailing: Amount (right-aligned, monospace) and status

**Configuration:**
- Total items: 50,000+ transactions (loaded incrementally)
- Initial load: 100 transactions
- Infinite scroll: loads 50 at a time
- Buffer: 5 items above/below (280 pixels)
- Visible items: ~18 items per viewport (1000 pixels)
- Display: "Showing transactions 1-18"

**Interactions:**
- Infinite scroll loads more as user scrolls down
- Loading indicator shows "Loading more transactions..."
- Search loads matching transactions, disables infinite scroll
- Filter by date range, type, amount
- Click transaction to view details

**Placement:** Financial dashboard, main content area, 1000 pixels height

## 🔗 Related Components

**Often Used Together:**
- **List:** Item structure component rendered within virtualizer
- **Data-grid:** Combined for virtualized table rows with sorting/filtering
- **Search-box:** Filters dataset before virtualization
- **Infinite-loader:** Triggers data fetching as user scrolls
- **Skeleton:** Shows loading state for first viewport
- **Button:** "Scroll to top" FAB for long lists
- **Badge:** Status indicators within virtualized items

**Alternative Components:**
- **List:** For small datasets under 100 items (use instead of virtualizer)
- **Data-grid with pagination:** For 100-1000 items (simpler than virtualizer)
- **Table:** For small tables under 50 rows
- **Accordion:** For hierarchical data better suited to collapse/expand

**Container Components:**
- **Panel:** Wraps virtualizer with header and footer
- **Card:** Encloses virtualizer in bordered container
- **Split-view:** Master-detail with virtualized list as master
- **Modal:** Dialog containing virtualized list for selection

## 📊 Implementation Checklist

**Core Functionality:**
- [ ] Renders only visible items plus buffer zone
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
- [ ] Shows skeleton loading for initial viewport
- [ ] Implements infinite scroll with loading indicator
- [ ] Displays "Loading more..." message during fetch
- [ ] Shows "No more items" when end reached
- [ ] Handles loading errors with retry option
- [ ] Prevents multiple simultaneous fetch requests

**Interactive States:**
- [ ] Hover state works on visible items
- [ ] Selection state persists across virtualization
- [ ] Focus state visible on current item
- [ ] Keyboard navigation with auto-scroll
- [ ] Multi-select maintains state for all items

**Accessibility:**
- [ ] Text contrast meets 4.5:1 minimum (Charcoal on White = 11.5:1)
- [ ] Keyboard navigation fully functional
- [ ] Focus indicators visible (2 pixel Ocean border)
- [ ] Screen reader announces item count and position
- [ ] Touch targets meet 48 pixels minimum on mobile
- [ ] ARIA roles and labels properly implemented
- [ ] Virtualization transparent to assistive technologies

**Visual Design:**
- [ ] Selected size appropriate for context (small/medium/large)
- [ ] Color tokens correctly applied for light and dark modes
- [ ] Dividers between items (if applicable)
- [ ] Scrollbar styled consistently
- [ ] Loading indicators visible and styled
- [ ] Empty state provides helpful message

**Responsive Behavior:**
- [ ] Desktop uses medium/small size for density
- [ ] Tablet adapts to medium size
- [ ] Mobile uses large size (72 pixels) for touch
- [ ] Grid columns adjust responsively
- [ ] Scroll position maintained on resize

**ERP-Specific:**
- [ ] Inventory catalog handles 5000+ SKUs smoothly
- [ ] Order history virtualizes 3000+ orders
- [ ] Production logs render 10,000+ events
- [ ] Audit trail shows 20,000+ entries
- [ ] Transaction history supports decades of data
- [ ] Search/filter integrates with virtualization
- [ ] Export functionality works with large datasets

**Edge Cases:**
- [ ] Handles empty dataset gracefully
- [ ] Manages single-item dataset
- [ ] Deals with extremely tall items (1000+ pixels)
- [ ] Supports horizontal virtualization (if needed)
- [ ] Handles rapid scroll-to-bottom then scroll-up
- [ ] Works when container smaller than single item
- [ ] Manages dynamic item height changes

---
*Virtualizer Component Specification | Framework-Agnostic | v1.0*