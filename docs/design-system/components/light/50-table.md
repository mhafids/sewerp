# Table
> Basic data table with header, body, rows, and cells for structured data presentation

## 🎯 Purpose & Usage

**What it is:**
A foundational tabular component that organizes information into rows and columns with clear visual hierarchy. Features header row (thead), body section (tbody), individual rows (tr), and cells (td/th) with consistent borders and spacing. Supports basic text, numbers, and simple inline elements without advanced interactions.

**When to use:**
- Displaying structured datasets with 2-50 rows that fit on screen
- Simple data comparison across multiple attributes
- Read-only information presentation without sorting or filtering
- Quick reference tables in forms, dashboards, or reports
- When data complexity doesn't warrant advanced data-grid features
- Static content where user doesn't need to manipulate data
- Lightweight alternative when performance matters over functionality

**When NOT to use:**
- Datasets exceeding 50 rows (use data-grid with pagination)
- Need for sorting, filtering, or column reordering (use data-grid)
- Editable cells requiring inline editing (use data-grid)
- Multi-select rows with checkboxes (use data-grid)
- Complex hierarchical data (use tree component)
- Single-column lists (use list component)
- Real-time updating data requiring cell-level updates

**ERP Context:**
Order List screen displays 20-30 orders per page with order number, customer, date, status, and total. Table provides quick visual scanning without overwhelming with interaction controls. Production tracking shows daily output by line and shift. QC inspection history presents last 10 inspections with pass/fail status. Inventory spot-check displays bin locations with current stock levels.

## 🎨 Visual Properties

### Appearance Variants

**Bordered (Default)**
Full cell borders creating grid pattern. Ash gray border lines at 1 pixel thickness between all cells. Header row has thicker 2 pixel bottom border in Charcoal gray. Provides maximum visual separation for dense numerical data.

**Striped**
Alternating row backgrounds without vertical borders. Odd rows use Porcelain white background, even rows use Vapor gray background. Horizontal borders only in Silver gray at 1 pixel. Reduces visual noise while maintaining row distinction.

**Minimal**
Horizontal borders only between rows. Pure white background for all cells. Ash gray borders at 1 pixel between rows, 2 pixel border under header. Cleanest appearance for simple datasets with strong content contrast.

**Compact**
Reduced padding variant of any appearance style. Cell padding decreases from 12 pixels to 8 pixels vertical, 16 pixels to 12 pixels horizontal. Fits more rows in viewport for dashboard widgets.

### Size Options

**Small**
- Cell padding: 6 pixels vertical, 10 pixels horizontal
- Font size: 13 pixels for body, 12 pixels for header
- Row height: 32 pixels minimum
- Border thickness: 1 pixel all borders
- Use case: Dense data in constrained spaces, dashboard widgets

**Medium (Default)**
- Cell padding: 12 pixels vertical, 16 pixels horizontal
- Font size: 15 pixels for body, 14 pixels for header
- Row height: 48 pixels minimum
- Border thickness: 1 pixel cell borders, 2 pixels header bottom
- Use case: Standard desktop data presentation, main content areas

**Large**
- Cell padding: 16 pixels vertical, 20 pixels horizontal
- Font size: 16 pixels for body, 15 pixels for header
- Row height: 56 pixels minimum
- Border thickness: 1 pixel cell borders, 2 pixels header bottom
- Use case: Mobile interfaces, touch-optimized layouts, accessibility focus

### Color Tokens

| Element | Light Mode | Dark Mode | Purpose |
|---------|-----------|-----------|----------|
| Header Background | Porcelain (#F8F9FA) | Obsidian (#1A1D23) | Distinguishes column labels |
| Header Text | Charcoal (#2C3E50) | Platinum (#E8EAED) | High contrast readability |
| Header Border | Charcoal (#2C3E50) 2px | Steel (#4A5568) 2px | Strong separation from body |
| Body Background | Pure White (#FFFFFF) | Void (#0F1114) | Clean data presentation |
| Body Text | Slate (#475569) | Silver (#CBD5E1) | Primary content color |
| Cell Border | Ash (#E2E8F0) 1px | Graphite (#374151) 1px | Subtle cell separation |
| Stripe Row (Even) | Vapor (#F1F5F9) | Midnight (#141821) | Alternating row distinction |
| Row Hover Background | Ice (#E0F2FE) | Dusk (#1E3A5F) | Interactive feedback |
| Selected Row Background | Sky (#BAE6FD) | Navy (#0C2D48) | Highlighted row state |
| Focus Border | Ocean (#0EA5E9) 2px | Cyan (#22D3EE) 2px | Keyboard navigation indicator |

## 🔄 States & Behaviors

### Default State
**Visual Change:** Body cells display Slate text on Pure White background with Ash borders. Header cells show Charcoal text on Porcelain background with 2 pixel Charcoal bottom border. Striped variant alternates Vapor background on even rows.

**Trigger:** Initial render, no user interaction

**Duration:** Persistent until interaction

**Tokens Used:**
- Background: surface-primary (white), surface-secondary (porcelain)
- Text: text-primary (slate), text-heading (charcoal)
- Border: border-default (ash), border-strong (charcoal)

### Row Hover State
**Visual Change:** Entire row background transitions to Ice blue tint while maintaining text and border colors. Cursor changes to default pointer. Provides visual feedback for scannable rows.

**Trigger:** Mouse pointer enters row boundary

**Duration:** Instant on enter (0ms), 150ms fade out on leave

**Tokens Used:**
- Background: surface-hover (ice)
- Text: text-primary (slate) unchanged
- Border: border-default (ash) unchanged

### Row Pressed State
**Visual Change:** Row background deepens to Sky blue shade, slightly darker than hover. Creates tactile feedback for clickable rows leading to detail views.

**Trigger:** Mouse button down on row

**Duration:** Instant on press, 100ms transition to hover on release

**Tokens Used:**
- Background: surface-pressed (sky)
- Text: text-primary (slate) unchanged
- Border: border-default (ash) unchanged

### Row Focus State
**Visual Change:** 2 pixel Ocean blue border appears around entire row outline, offset 2 pixels inside row boundary. Focus ring doesn't disrupt layout. Visible focus indicator for keyboard navigation.

**Trigger:** Keyboard Tab navigation, programmatic focus

**Duration:** Persistent until focus moves, removed on blur

**Tokens Used:**
- Border: border-focus (ocean) 2px
- Background: maintains current state (default/hover)
- Text: text-primary (slate) unchanged

### Row Selected State
**Visual Change:** Row background changes to Sky blue tint, more saturated than hover. Optional Matcha green checkmark icon appears in first cell. Selected state persists across interactions.

**Trigger:** Click on row (single-select mode), checkbox selection

**Duration:** Persistent until deselected by user action

**Tokens Used:**
- Background: surface-selected (sky)
- Text: text-primary (slate) unchanged
- Border: border-default (ash) unchanged
- Icon: icon-success (matcha) for checkmark

### Loading State
**Visual Change:** Skeleton shimmer animation appears in table body. Gray rectangular blocks occupy cell positions with gentle left-to-right wave animation at 1.5 second intervals. Header remains visible.

**Trigger:** Data fetch initiated, before content renders

**Duration:** Until data loads successfully or error occurs

**Tokens Used:**
- Skeleton: surface-skeleton (vapor) with shimmer overlay
- Animation: shimmer-wave at 1500ms cycle
- Header: text-disabled (mist) for muted appearance

### Empty State
**Visual Change:** Table header displays normally. Body area shows centered message "No data available" in Slate gray text with optional illustration icon above. Minimum 200 pixels height maintained for visual balance.

**Trigger:** Zero rows returned from data source

**Duration:** Persistent until data becomes available

**Tokens Used:**
- Text: text-secondary (slate) at reduced opacity
- Icon: icon-muted (mist) for empty state illustration
- Background: surface-primary (white)

### Error State
**Visual Change:** Table body displays Crimson red border at 2 pixels around perimeter. Error message appears in body center with Crimson text: "Failed to load data" with retry button below.

**Trigger:** Data fetch fails, network error, server error

**Duration:** Persistent until user triggers retry or dismisses

**Tokens Used:**
- Border: border-error (crimson) 2px
- Text: text-error (crimson)
- Button: button-secondary variant
- Icon: icon-error (crimson) for alert symbol

### Disabled State
**Visual Change:** Entire table appears muted. Text changes to Mist gray at 50% opacity. Borders lighten to Silver gray. Cursor changes to not-allowed. No interactive states respond.

**Trigger:** Disabled prop set, insufficient permissions, dependent field incomplete

**Duration:** Persistent until enabled programmatically

**Tokens Used:**
- Text: text-disabled (mist)
- Border: border-disabled (silver)
- Background: surface-disabled (vapor)
- Cursor: not-allowed system cursor

## 📐 Layout & Spacing

**Internal Structure:**
- Cell padding: 12 pixels vertical, 16 pixels horizontal (medium size)
- Column gap: 0 pixels (borders provide separation)
- Row gap: 0 pixels (borders provide separation)
- Header cell padding: matches body cell padding
- Minimum column width: 80 pixels prevents text truncation
- Text alignment: left for text, right for numbers, center for status/icons

**External Spacing:**
- Margin bottom: 24 pixels below table for content separation
- Margin top: 16 pixels from preceding heading or content
- Side margins: 0 pixels (table expands to container width)
- Clearance from adjacent components: 32 pixels minimum

**Sizing Constraints:**
- Minimum width: 320 pixels (mobile viewport)
- Maximum width: 100% of container (responsive)
- Minimum row height: 48 pixels (medium size, accessibility)
- Header height: matches row height plus 2 pixel border
- Minimum table height: 200 pixels when empty
- Column width: auto-calculated by content, respects min-width

**Responsive Behavior:**
- Desktop (1024px+): Full table width, all columns visible
- Tablet (768-1023px): Horizontal scroll appears if needed, sticky first column optional
- Mobile (<768px): Converts to card stack layout OR horizontal scroll with 320px minimum

## ♿ Accessibility Requirements

**Contrast Standards:**
- Desktop Target: 4.5:1 for body text (Slate on White = 8.2:1)
- Desktop Minimum: 3:1 for borders and dividers (Ash on White = 3.4:1)
- Mobile Target: 7:1 for body text in bright conditions
- Header contrast: Charcoal on Porcelain = 11.5:1 exceeds requirements
- Hover state: Ice background maintains 4.8:1 with Slate text
- Selected state: Sky background maintains 4.6:1 with Slate text

**Keyboard Navigation:**
- **Tab:** Moves focus to table, then to first focusable row
- **Arrow Down/Up:** Navigates between rows when table has focus
- **Arrow Left/Right:** Moves focus between cells within row (optional)
- **Home/End:** Jumps to first/last row
- **Enter/Space:** Activates selected row (opens detail, triggers action)
- **Escape:** Clears selection, returns focus to table container
- **Focus Indicators:** 2 pixel Ocean blue border visible on focused row

**Screen Reader Support:**
- **Table Role:** Announced as "table with X columns and Y rows"
- **Header Cells:** Use th element with scope="col" attribute
- **Body Cells:** Use td element associated with header via scope
- **Caption:** Table caption element announces table purpose
- **Column Headers:** Read aloud before each cell value in column
- **Row Selection:** Announces "selected" state when row is selected
- **Empty State:** Reads "No data available" message
- **Loading State:** Announces "Loading table data" with aria-busy

**Touch Target Standards:**
- Desktop minimum: 32 pixels row height for mouse precision
- Mobile minimum: 48 pixels row height for finger tap accuracy
- Touch target spacing: 8 pixels minimum between interactive rows
- Increase to large size (56 pixels) for primary mobile use cases
- Interactive area extends full row width for easier selection

## 🎯 Usage Rules

### Mandatory Rules

1. **Always include header row** with column labels using th elements, never omit for context
2. **Use consistent column count** across all rows, merge cells sparingly with explicit colspan/rowspan
3. **Apply semantic HTML** structure: table > thead > tr > th and tbody > tr > td
4. **Maintain text alignment** conventions: left for text, right for numbers, center for icons/status
5. **Provide table caption** or aria-label describing table purpose for screen readers
6. **Keep row count under 50** for performance; use data-grid with pagination beyond this
7. **Set minimum column widths** to prevent text truncation, allow wrapping for narrow columns
8. **Use monospace font** for numerical columns to align decimal points vertically

### Best Practices

**Do:**
- Use striped variant for tables with 10+ rows to improve scannability
- Right-align numerical columns for easier comparison
- Highlight selected row with Sky background when clickable
- Include units in column headers (e.g., "Weight (kg)" not just "Weight")
- Use compact size for dashboard widgets with space constraints
- Provide empty state message when no data exists
- Sort data by most relevant column by default (e.g., date descending)
- Use consistent date/number formatting within columns

**Don't:**
- Don't use table for layout purposes; use CSS grid/flexbox instead
- Don't exceed 10 columns on desktop or 5 on mobile without scrolling
- Don't make non-interactive rows appear clickable with hover states
- Don't use color alone to convey information (add icons/text)
- Don't truncate text with ellipsis without tooltip on hover
- Don't nest tables inside table cells (use separate component)
- Don't alternate header and body sections multiple times
- Don't use table when list component better suits single-column data

### Decision Matrix

| Scenario | Use Table | Use Alternative | Reason |
|----------|-----------|-----------------|--------|
| 10 rows, 5 columns, read-only | ✓ | - | Perfect use case |
| 100 rows with pagination | - | Data-grid | Needs pagination controls |
| Sortable columns | - | Data-grid | Needs sort interaction |
| Editable cells | - | Data-grid | Needs inline editing |
| Single column list | - | List component | Unnecessary table structure |
| Parent-child hierarchy | - | Tree component | Needs expand/collapse |
| 2 columns, simple layout | ✓ | - | Table appropriate |
| Real-time updating cells | - | Data-grid | Needs cell-level updates |
| Multi-select with checkboxes | - | Data-grid | Needs selection controls |
| Financial report layout | ✓ | - | Static structured data |

## 📱 Platform-Specific Adaptations

### Desktop (1024px and above)
- Use medium size (48 pixels row height) for optimal density
- Display all columns horizontally without scrolling when possible
- Enable row hover states for better scannability
- Show 20-30 rows per page for typical screen height
- Allow column width adjustment by content (auto-sizing)
- Apply bordered or minimal variant based on data density

### Tablet (768px - 1023px)
- Maintain medium size but consider reducing to small for more rows
- Enable horizontal scroll for tables exceeding viewport width
- Sticky first column option for context while scrolling
- Reduce column count or hide less critical columns
- Touch targets remain 48 pixels minimum for row interaction

### Mobile (<768px)
- Switch to large size (56 pixels row height) for touch accuracy
- Transform table to card stack layout: each row becomes a card
- Display column labels above each value within card
- OR enable horizontal scroll with minimum 320 pixels width
- Limit to 3-4 most critical columns in horizontal scroll mode
- Use compact data presentation within cards

### Dark Mode Adaptations
- Header background changes to Obsidian with Platinum text
- Body background uses Void with Silver text
- Borders shift to Graphite for subtle separation
- Striped rows alternate Midnight for even rows
- Hover state uses Dusk blue tint instead of Ice
- Selected rows use Navy background instead of Sky
- Maintain 7:1+ contrast ratios for text readability
- Focus rings use Cyan instead of Ocean for visibility

## 🏭 ERP-Specific Guidelines

### Order List Screen
**Context:** Main order management screen displays 20-30 orders per page with order number, customer name, order date, status, and total amount. Users scan list to find specific orders, check status at a glance, and click rows to view details.

**Variant:** Striped table for improved row scannability with high-volume data

**Size:** Medium (48 pixels row height) balances density with readability

**Columns:**
- Order # (100px, left-aligned, monospace font)
- Customer (200px, left-aligned, truncate with tooltip)
- Date (120px, left-aligned, format: MM/DD/YYYY)
- Status (100px, center-aligned, badge component inside cell)
- Total (120px, right-aligned, monospace font with currency symbol)

**Interactions:**
- Hover state enabled for row selection feedback
- Click entire row to navigate to order detail view
- Selected state persists to indicate current order when returning

**Placement:** Below search and filter controls, above pagination footer, full width of content area minus 32 pixels side margins

### Production Floor Dashboard
**Context:** Real-time production tracking shows daily output by production line and shift. 10-15 rows visible simultaneously. Data updates every 60 seconds. Operators check at-a-glance status.

**Variant:** Bordered table for clear cell separation with numerical data

**Size:** Large (56 pixels row height) for touch-screen terminal visibility

**Columns:**
- Line (80px, center-aligned)
- Shift (80px, center-aligned)
- Target (100px, right-aligned, monospace)
- Actual (100px, right-aligned, monospace, Matcha green if met, Crimson if below)
- Variance (100px, right-aligned, monospace, +/- indicator)

**Interactions:**
- Read-only display, no hover or selection states
- Auto-refresh updates cell values without page reload
- Color-coded variance cells draw attention to issues

**Placement:** Centered in dashboard widget, 600 pixels width, displayed on 24-inch monitor

### QC Inspection History
**Context:** Quality control inspection log shows last 10 inspections with inspector, timestamp, batch number, and pass/fail result. Used for audit trail and trend analysis.

**Variant:** Minimal table for clean, professional appearance

**Size:** Small (32 pixels row height) for compact widget display

**Columns:**
- Batch # (100px, left-aligned, monospace)
- Inspector (120px, left-aligned)
- Date/Time (140px, left-aligned, format: MM/DD HH:MM)
- Result (80px, center-aligned, Matcha "Pass" or Crimson "Fail")

**Interactions:**
- Read-only display for historical record
- Click row to view detailed inspection report (optional)
- Hover state if clickable, otherwise disabled

**Placement:** Right sidebar widget, 400 pixels width, below real-time alerts

### Inventory Spot-Check
**Context:** Warehouse spot-check interface displays 15-20 bin locations with item, expected quantity, actual quantity, and variance. Used during cycle counting activities.

**Variant:** Striped table with Crimson row highlight for discrepancies

**Size:** Medium (48 pixels row height)

**Columns:**
- Bin (80px, left-aligned)
- Item (180px, left-aligned, truncate with tooltip)
- Expected (100px, right-aligned, monospace)
- Actual (100px, right-aligned, monospace, editable)
- Variance (100px, right-aligned, monospace, Crimson if non-zero)

**Interactions:**
- Actual column uses inline text input (requires data-grid for full implementation)
- Tab key navigates between editable cells
- Row highlights in Crimson when variance detected
- Selected state indicates current row being edited

**Placement:** Main content area, full width minus 32 pixels margins, below header instructions

## 🔗 Related Components

**Often Used Together:**
- **Data-grid:** Upgrade path when sorting, filtering, or pagination needed
- **Badge:** Displays status values within table cells (Approved, Pending, Rejected)
- **Button:** Action buttons in last column for row-level operations
- **Checkbox:** Multi-select functionality requires data-grid, but single checkbox per row possible
- **Tooltip:** Provides full text for truncated cell content on hover
- **Pagination:** Controls below table for navigating multiple pages
- **Search-box:** Filter table content by keyword in real-time

**Alternative Components:**
- **Data-grid:** When need sorting, filtering, pagination, inline editing (use instead of table)
- **List:** For single-column data display without tabular structure
- **Tree:** For hierarchical data with parent-child relationships
- **Card-grid:** For image-heavy content better suited to card layout
- **Virtualizer:** For extremely large datasets (1000+ rows) with virtual scrolling

**Container Components:**
- **Panel:** Wraps table with header and footer sections
- **Card:** Encloses table in bordered container with shadow
- **Tab-panel:** Organizes multiple tables in tabbed interface

## 📊 Implementation Checklist

**Structure & Semantics:**
- [ ] Uses semantic HTML table, thead, tbody, tr, th, td elements
- [ ] Table caption or aria-label describes table purpose
- [ ] Header cells use th with scope="col" attribute
- [ ] Consistent column count across all rows
- [ ] Text alignment follows conventions (left/right/center)

**Visual Design:**
- [ ] Selected appearance variant matches use case (bordered/striped/minimal)
- [ ] Appropriate size chosen for context (small/medium/large)
- [ ] Color tokens correctly applied for light and dark modes
- [ ] Borders use correct thickness (1px cells, 2px header)
- [ ] Row height meets minimum 48 pixels for accessibility

**Interactive States:**
- [ ] Hover state implemented for scannable rows
- [ ] Focus state shows visible 2 pixel border indicator
- [ ] Selected state persists across interactions if applicable
- [ ] Loading state shows skeleton animation during data fetch
- [ ] Empty state displays helpful message when no data
- [ ] Error state shows clear message with retry option

**Accessibility:**
- [ ] Text contrast meets 4.5:1 minimum (7:1 target for mobile)
- [ ] Border contrast meets 3:1 minimum for visibility
- [ ] Keyboard navigation supports Tab, Arrow keys, Enter, Escape
- [ ] Focus indicators visible and meet 2 pixel minimum thickness
- [ ] Screen reader announces table structure and cell associations
- [ ] Touch targets meet 48 pixels minimum on mobile

**Responsive Behavior:**
- [ ] Desktop layout displays all columns comfortably
- [ ] Tablet enables horizontal scroll or hides less critical columns
- [ ] Mobile transforms to card stack or horizontal scroll
- [ ] Column widths adjust responsively or use fixed minimums

**ERP-Specific:**
- [ ] Order List uses striped variant with appropriate columns
- [ ] Production Dashboard uses bordered variant with large size
- [ ] QC History uses minimal variant with small size
- [ ] Numerical columns use monospace font and right alignment
- [ ] Status columns use badge component for visual coding
- [ ] Row click behavior specified for navigation to details

**Performance:**
- [ ] Row count stays under 50 for optimal rendering
- [ ] Column count limited to 10 on desktop, 5 on mobile
- [ ] Considers data-grid migration if needs exceed basic table
- [ ] Loading state prevents layout shift during data fetch

---
*Table Component Specification | Framework-Agnostic | v1.0*