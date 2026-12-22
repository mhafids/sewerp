# Table (Dark Mode)
> Basic data table with header, body, rows, and cells for structured data presentation optimized for low-light environments

## 🎯 Purpose & Usage

**What it is:**
A foundational tabular component that organizes information into rows and columns with clear visual hierarchy in dark mode. Features header row (thead), body section (tbody), individual rows (tr), and cells (td/th) with consistent borders and spacing. Supports basic text, numbers, and simple inline elements without advanced interactions. Dark mode variant uses Void backgrounds with Silver text for reduced eye strain during extended nighttime use.

**When to use:**
- Displaying structured datasets with 2-50 rows that fit on screen
- Simple data comparison across multiple attributes
- Read-only information presentation without sorting or filtering
- Quick reference tables in forms, dashboards, or reports
- When data complexity doesn't warrant advanced data-grid features
- Static content where user doesn't need to manipulate data
- Lightweight alternative when performance matters over functionality
- Night shift operations requiring reduced screen brightness

**When NOT to use:**
- Datasets exceeding 50 rows (use data-grid with pagination)
- Need for sorting, filtering, or column reordering (use data-grid)
- Editable cells requiring inline editing (use data-grid)
- Multi-select rows with checkboxes (use data-grid)
- Complex hierarchical data (use tree component)
- Single-column lists (use list component)
- Real-time updating data requiring cell-level updates
- Bright daylight environments where light mode provides better visibility

**ERP Context:**
Order List screen displays 20-30 orders per page during night shift operations with order number, customer, date, status, and total. Dark mode reduces eye fatigue for warehouse staff working evening hours. Production tracking shows daily output by line and shift on 24/7 manufacturing floor terminals. QC inspection history presents last 10 inspections with pass/fail status in low-light inspection areas. Inventory spot-check displays bin locations with current stock levels during overnight cycle counts.

## 🎨 Visual Properties

### Appearance Variants

**Bordered (Default)**
Full cell borders creating grid pattern on dark background. Graphite gray border lines at 1 pixel thickness between all cells. Header row has thicker 2 pixel bottom border in Steel gray. Provides maximum visual separation for dense numerical data without harsh bright lines.

**Striped**
Alternating row backgrounds without vertical borders. Odd rows use Void background, even rows use Midnight background. Horizontal borders only in Graphite gray at 1 pixel. Reduces visual noise while maintaining row distinction in low-light conditions.

**Minimal**
Horizontal borders only between rows. Void background for all cells. Graphite gray borders at 1 pixel between rows, 2 pixel border under header. Cleanest appearance for simple datasets with strong content contrast against dark background.

**Compact**
Reduced padding variant of any appearance style. Cell padding decreases from 12 pixels to 8 pixels vertical, 16 pixels to 12 pixels horizontal. Fits more rows in viewport for dashboard widgets while maintaining dark mode comfort.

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

| Element | Dark Mode | Light Mode Reference | Purpose |
|---------|-----------|---------------------|----------|
| Header Background | Obsidian (#1A1D23) | Porcelain (#F8F9FA) | Distinguishes column labels |
| Header Text | Platinum (#E8EAED) | Charcoal (#2C3E50) | High contrast readability |
| Header Border | Steel (#4A5568) 2px | Charcoal (#2C3E50) 2px | Strong separation from body |
| Body Background | Void (#0F1114) | Pure White (#FFFFFF) | Clean data presentation |
| Body Text | Silver (#CBD5E1) | Slate (#475569) | Primary content color |
| Cell Border | Graphite (#374151) 1px | Ash (#E2E8F0) 1px | Subtle cell separation |
| Stripe Row (Even) | Midnight (#141821) | Vapor (#F1F5F9) | Alternating row distinction |
| Row Hover Background | Dusk (#1E3A5F) | Ice (#E0F2FE) | Interactive feedback |
| Selected Row Background | Navy (#0C2D48) | Sky (#BAE6FD) | Highlighted row state |
| Focus Border | Cyan (#22D3EE) 2px | Ocean (#0EA5E9) 2px | Keyboard navigation indicator |

## 🔄 States & Behaviors

### Default State
**Visual Change:** Body cells display Silver text on Void background with Graphite borders. Header cells show Platinum text on Obsidian background with 2 pixel Steel bottom border. Striped variant alternates Midnight background on even rows for improved scannability.

**Trigger:** Initial render, no user interaction

**Duration:** Persistent until interaction

**Tokens Used:**
- Background: surface-primary-dark (void), surface-secondary-dark (obsidian)
- Text: text-primary-dark (silver), text-heading-dark (platinum)
- Border: border-default-dark (graphite), border-strong-dark (steel)

### Row Hover State
**Visual Change:** Entire row background transitions to Dusk blue tint while maintaining text and border colors. Cursor changes to default pointer. Provides visual feedback for scannable rows without excessive brightness.

**Trigger:** Mouse pointer enters row boundary

**Duration:** Instant on enter (0ms), 150ms fade out on leave

**Tokens Used:**
- Background: surface-hover-dark (dusk)
- Text: text-primary-dark (silver) unchanged
- Border: border-default-dark (graphite) unchanged

### Row Pressed State
**Visual Change:** Row background deepens to Navy blue shade, slightly darker than hover. Creates tactile feedback for clickable rows leading to detail views without harsh brightness.

**Trigger:** Mouse button down on row

**Duration:** Instant on press, 100ms transition to hover on release

**Tokens Used:**
- Background: surface-pressed-dark (navy)
- Text: text-primary-dark (silver) unchanged
- Border: border-default-dark (graphite) unchanged

### Row Focus State
**Visual Change:** 2 pixel Cyan blue border appears around entire row outline, offset 2 pixels inside row boundary. Focus ring doesn't disrupt layout. Visible focus indicator for keyboard navigation with high contrast against dark background.

**Trigger:** Keyboard Tab navigation, programmatic focus

**Duration:** Persistent until focus moves, removed on blur

**Tokens Used:**
- Border: border-focus-dark (cyan) 2px
- Background: maintains current state (default/hover)
- Text: text-primary-dark (silver) unchanged

### Row Selected State
**Visual Change:** Row background changes to Navy blue tint, more saturated than hover. Optional Mint green checkmark icon appears in first cell. Selected state persists across interactions with comfortable contrast.

**Trigger:** Click on row (single-select mode), checkbox selection

**Duration:** Persistent until deselected by user action

**Tokens Used:**
- Background: surface-selected-dark (navy)
- Text: text-primary-dark (silver) unchanged
- Border: border-default-dark (graphite) unchanged
- Icon: icon-success-dark (mint) for checkmark

### Loading State
**Visual Change:** Skeleton shimmer animation appears in table body. Dark gray rectangular blocks occupy cell positions with gentle left-to-right wave animation at 1.5 second intervals. Header remains visible with reduced opacity.

**Trigger:** Data fetch initiated, before content renders

**Duration:** Until data loads successfully or error occurs

**Tokens Used:**
- Skeleton: surface-skeleton-dark (midnight) with shimmer overlay
- Animation: shimmer-wave-dark at 1500ms cycle
- Header: text-disabled-dark (graphite) for muted appearance

### Empty State
**Visual Change:** Table header displays normally. Body area shows centered message "No data available" in Silver gray text with optional illustration icon above. Minimum 200 pixels height maintained for visual balance against dark background.

**Trigger:** Zero rows returned from data source

**Duration:** Persistent until data becomes available

**Tokens Used:**
- Text: text-secondary-dark (silver) at reduced opacity
- Icon: icon-muted-dark (graphite) for empty state illustration
- Background: surface-primary-dark (void)

### Error State
**Visual Change:** Table body displays Coral red border at 2 pixels around perimeter. Error message appears in body center with Coral text: "Failed to load data" with retry button below. Softer red tone than light mode for eye comfort.

**Trigger:** Data fetch fails, network error, server error

**Duration:** Persistent until user triggers retry or dismisses

**Tokens Used:**
- Border: border-error-dark (coral) 2px
- Text: text-error-dark (coral)
- Button: button-secondary-dark variant
- Icon: icon-error-dark (coral) for alert symbol

### Disabled State
**Visual Change:** Entire table appears muted. Text changes to Graphite gray at 50% opacity. Borders lighten to Steel gray. Cursor changes to not-allowed. No interactive states respond. Maintains dark mode appearance.

**Trigger:** Disabled prop set, insufficient permissions, dependent field incomplete

**Duration:** Persistent until enabled programmatically

**Tokens Used:**
- Text: text-disabled-dark (graphite)
- Border: border-disabled-dark (steel)
- Background: surface-disabled-dark (midnight)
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
- Desktop Target: 7:1 for body text in dark mode (Silver on Void = 9.8:1)
- Desktop Minimum: 4.5:1 required (exceeds with 9.8:1)
- Mobile Target: 7:1 for body text maintained in dark mode
- Header contrast: Platinum on Obsidian = 12.4:1 exceeds requirements
- Hover state: Dusk background maintains 7.2:1 with Silver text
- Selected state: Navy background maintains 6.8:1 with Silver text
- Border contrast: Graphite on Void = 4.1:1 meets 3:1 minimum

**Keyboard Navigation:**
- **Tab:** Moves focus to table, then to first focusable row
- **Arrow Down/Up:** Navigates between rows when table has focus
- **Arrow Left/Right:** Moves focus between cells within row (optional)
- **Home/End:** Jumps to first/last row
- **Enter/Space:** Activates selected row (opens detail, triggers action)
- **Escape:** Clears selection, returns focus to table container
- **Focus Indicators:** 2 pixel Cyan border highly visible against dark backgrounds

**Screen Reader Support:**
- **Table Role:** Announced as "table with X columns and Y rows"
- **Header Cells:** Use th element with scope="col" attribute
- **Body Cells:** Use td element associated with header via scope
- **Caption:** Table caption element announces table purpose
- **Column Headers:** Read aloud before each cell value in column
- **Row Selection:** Announces "selected" state when row is selected
- **Empty State:** Reads "No data available" message
- **Loading State:** Announces "Loading table data" with aria-busy
- **Dark Mode:** Screen reader does not announce color scheme, behavior identical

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
3. **Apply semantic HTML** structure: table > thead > tbody > tr > th and td
4. **Maintain text alignment** conventions: left for text, right for numbers, center for icons/status
5. **Provide table caption** or aria-label describing table purpose for screen readers
6. **Keep row count under 50** for performance; use data-grid with pagination beyond this
7. **Set minimum column widths** to prevent text truncation, allow wrapping for narrow columns
8. **Use monospace font** for numerical columns to align decimal points vertically
9. **Ensure 7:1 contrast** in dark mode for extended viewing comfort
10. **Test with reduced brightness** to verify readability in actual dark environments

### Best Practices

**Do:**
- Use striped variant for tables with 10+ rows to improve scannability in dark mode
- Right-align numerical columns for easier comparison
- Highlight selected row with Navy background when clickable
- Include units in column headers (e.g., "Weight (kg)" not just "Weight")
- Use compact size for dashboard widgets with space constraints
- Provide empty state message when no data exists
- Sort data by most relevant column by default (e.g., date descending)
- Use consistent date/number formatting within columns
- Increase brightness slightly for critical alerts in dark mode
- Test on actual terminals/displays used in production environment

**Don't:**
- Don't use table for layout purposes; use CSS grid/flexbox instead
- Don't exceed 10 columns on desktop or 5 on mobile without scrolling
- Don't make non-interactive rows appear clickable with hover states
- Don't use color alone to convey information (add icons/text)
- Don't truncate text with ellipsis without tooltip on hover
- Don't nest tables inside table cells (use separate component)
- Don't alternate header and body sections multiple times
- Don't use table when list component better suits single-column data
- Don't use pure white text in dark mode (causes eye strain)
- Don't use harsh bright colors for borders or backgrounds

### Decision Matrix

| Scenario | Use Table (Dark) | Use Alternative | Reason |
|----------|------------------|-----------------|--------|
| Night shift operations | ✓ | - | Reduces eye strain |
| 10 rows, 5 columns, read-only | ✓ | - | Perfect use case |
| 100 rows with pagination | - | Data-grid (dark) | Needs pagination controls |
| Sortable columns | - | Data-grid (dark) | Needs sort interaction |
| Editable cells | - | Data-grid (dark) | Needs inline editing |
| Single column list | - | List component (dark) | Unnecessary table structure |
| Parent-child hierarchy | - | Tree component (dark) | Needs expand/collapse |
| Bright outdoor use | - | Light mode table | Dark mode reduces visibility |
| 24/7 manufacturing floor | ✓ | - | Comfortable for all shifts |
| Multi-select with checkboxes | - | Data-grid (dark) | Needs selection controls |

## 📱 Platform-Specific Adaptations

### Desktop (1024px and above)
- Use medium size (48 pixels row height) for optimal density
- Display all columns horizontally without scrolling when possible
- Enable row hover states with Dusk tint for better scannability
- Show 20-30 rows per page for typical screen height
- Allow column width adjustment by content (auto-sizing)
- Apply bordered or minimal variant based on data density
- Increase contrast for older monitors with poor black levels

### Tablet (768px - 1023px)
- Maintain medium size but consider reducing to small for more rows
- Enable horizontal scroll for tables exceeding viewport width
- Sticky first column option for context while scrolling
- Reduce column count or hide less critical columns
- Touch targets remain 48 pixels minimum for row interaction
- Dark mode particularly effective on OLED tablets for battery savings

### Mobile (<768px)
- Switch to large size (56 pixels row height) for touch accuracy
- Transform table to card stack layout: each row becomes a card
- Display column labels above each value within card
- OR enable horizontal scroll with minimum 320 pixels width
- Limit to 3-4 most critical columns in horizontal scroll mode
- Use compact data presentation within cards
- Dark mode reduces battery consumption on OLED/AMOLED screens

### Light Mode Fallback
- Provide system preference detection for auto dark/light switching
- Allow manual override in user settings
- Maintain identical layout and spacing in both modes
- Ensure all interactive states have equivalent contrast in both modes
- Test transitions between modes for smooth color shifts

## 🏭 ERP-Specific Guidelines

### Order List Screen (Night Shift)
**Context:** Main order management screen displays 20-30 orders per page during evening warehouse operations with order number, customer name, order date, status, and total amount. Night shift staff scan list to find specific orders, check status at a glance, and click rows to view details. Dark mode reduces eye fatigue during 8-hour shifts.

**Variant:** Striped table with Midnight alternating rows for improved scannability

**Size:** Medium (48 pixels row height) balances density with readability

**Columns:**
- Order # (100px, left-aligned, monospace font, Silver text)
- Customer (200px, left-aligned, truncate with tooltip, Silver text)
- Date (120px, left-aligned, format: MM/DD/YYYY, Silver text)
- Status (100px, center-aligned, badge component with dark variant inside cell)
- Total (120px, right-aligned, monospace font with currency symbol, Silver text)

**Interactions:**
- Hover state enabled with Dusk background for row selection feedback
- Click entire row to navigate to order detail view
- Selected state uses Navy background to indicate current order
- Focus ring uses Cyan for high visibility during keyboard navigation

**Placement:** Below search and filter controls, above pagination footer, full width of content area minus 32 pixels side margins

### Production Floor Dashboard (24/7 Operations)
**Context:** Real-time production tracking shows daily output by production line and shift. 10-15 rows visible simultaneously. Data updates every 60 seconds. Operators check at-a-glance status on terminals throughout facility. Dark mode used consistently across all shifts for uniform interface.

**Variant:** Bordered table with Graphite borders for clear cell separation

**Size:** Large (56 pixels row height) for touch-screen terminal visibility

**Columns:**
- Line (80px, center-aligned, Silver text)
- Shift (80px, center-aligned, Silver text)
- Target (100px, right-aligned, monospace, Silver text)
- Actual (100px, right-aligned, monospace, Mint green if met, Coral if below)
- Variance (100px, right-aligned, monospace, +/- indicator, Silver text)

**Interactions:**
- Read-only display, no hover or selection states
- Auto-refresh updates cell values without page reload
- Color-coded variance cells draw attention to issues (Mint/Coral for dark mode)

**Placement:** Centered in dashboard widget, 600 pixels width, displayed on 24-inch monitor

### QC Inspection History (Low-Light Lab)
**Context:** Quality control inspection log shows last 10 inspections in dimly-lit laboratory environment with inspector, timestamp, batch number, and pass/fail result. Used for audit trail and trend analysis. Dark mode essential for eye comfort in controlled lighting conditions.

**Variant:** Minimal table with horizontal borders only for clean appearance

**Size:** Small (32 pixels row height) for compact widget display

**Columns:**
- Batch # (100px, left-aligned, monospace, Silver text)
- Inspector (120px, left-aligned, Silver text)
- Date/Time (140px, left-aligned, format: MM/DD HH:MM, Silver text)
- Result (80px, center-aligned, Mint "Pass" or Coral "Fail")

**Interactions:**
- Read-only display for historical record
- Click row to view detailed inspection report (optional)
- Hover state with Dusk background if clickable, otherwise disabled

**Placement:** Right sidebar widget, 400 pixels width, below real-time alerts

### Inventory Spot-Check (Overnight Cycle Count)
**Context:** Warehouse spot-check interface displays 15-20 bin locations during overnight cycle counting activities with item, expected quantity, actual quantity, and variance. Used by night crew with minimal overhead lighting. Dark mode critical for maintaining night vision and reducing fatigue.

**Variant:** Striped table with Coral row highlight for discrepancies

**Size:** Medium (48 pixels row height)

**Columns:**
- Bin (80px, left-aligned, Silver text)
- Item (180px, left-aligned, truncate with tooltip, Silver text)
- Expected (100px, right-aligned, monospace, Silver text)
- Actual (100px, right-aligned, monospace, editable, Silver text)
- Variance (100px, right-aligned, monospace, Coral if non-zero)

**Interactions:**
- Actual column uses inline text input (requires data-grid for full implementation)
- Tab key navigates between editable cells
- Row highlights in Coral when variance detected (softer than light mode Crimson)
- Selected state uses Navy background for current row being edited
- Focus ring uses Cyan for high visibility during data entry

**Placement:** Main content area, full width minus 32 pixels margins, below header instructions

## 🔗 Related Components

**Often Used Together:**
- **Data-grid (dark):** Upgrade path when sorting, filtering, or pagination needed
- **Badge (dark):** Displays status values within table cells with dark mode variants
- **Button (dark):** Action buttons in last column for row-level operations
- **Checkbox (dark):** Multi-select functionality requires data-grid, single checkbox per row possible
- **Tooltip (dark):** Provides full text for truncated cell content on hover
- **Pagination (dark):** Controls below table for navigating multiple pages
- **Search-box (dark):** Filter table content by keyword in real-time

**Alternative Components:**
- **Data-grid (dark):** When need sorting, filtering, pagination, inline editing
- **List (dark):** For single-column data display without tabular structure
- **Tree (dark):** For hierarchical data with parent-child relationships
- **Card-grid (dark):** For image-heavy content better suited to card layout
- **Virtualizer (dark):** For extremely large datasets (1000+ rows) with virtual scrolling
- **Table (light):** For bright environments or daytime operations

**Container Components:**
- **Panel (dark):** Wraps table with header and footer sections
- **Card (dark):** Encloses table in bordered container with subtle shadow
- **Tab-panel (dark):** Organizes multiple tables in tabbed interface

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
- [ ] Dark mode color tokens correctly applied
- [ ] Borders use Graphite instead of Ash for dark backgrounds
- [ ] Row height meets minimum 48 pixels for accessibility
- [ ] Text uses Silver instead of Slate for readability

**Interactive States:**
- [ ] Hover state uses Dusk background instead of Ice
- [ ] Focus state shows visible 2 pixel Cyan border (not Ocean)
- [ ] Selected state uses Navy background instead of Sky
- [ ] Loading state shows dark skeleton animation
- [ ] Empty state displays helpful message in Silver text
- [ ] Error state uses Coral borders/text instead of Crimson

**Accessibility:**
- [ ] Text contrast meets 7:1 minimum for dark mode (Silver on Void = 9.8:1)
- [ ] Border contrast meets 3:1 minimum (Graphite on Void = 4.1:1)
- [ ] Keyboard navigation supports Tab, Arrow keys, Enter, Escape
- [ ] Focus indicators visible with Cyan color (high contrast against dark)
- [ ] Screen reader announces table structure identically to light mode
- [ ] Touch targets meet 48 pixels minimum on mobile

**Dark Mode Specific:**
- [ ] Avoids pure white text (#FFFFFF), uses Silver (#CBD5E1) instead
- [ ] Background uses Void (#0F1114) not pure black
- [ ] Borders use Graphite (#374151) for subtle separation
- [ ] Interactive states use blue tints (Dusk, Navy) with appropriate contrast
- [ ] Success indicators use Mint instead of Matcha
- [ ] Error indicators use Coral instead of Crimson
- [ ] Tested on actual display hardware used in production

**Responsive Behavior:**
- [ ] Desktop layout displays all columns comfortably
- [ ] Tablet enables horizontal scroll or hides less critical columns
- [ ] Mobile transforms to card stack or horizontal scroll
- [ ] Column widths adjust responsively or use fixed minimums
- [ ] Dark mode maintains readability across all breakpoints

**ERP-Specific:**
- [ ] Order List uses striped variant with Midnight alternating rows
- [ ] Production Dashboard uses bordered variant with large size
- [ ] QC History uses minimal variant with small size
- [ ] Numerical columns use monospace font and right alignment
- [ ] Status columns use badge component with dark variants
- [ ] Row click behavior specified for navigation to details
- [ ] Night shift use cases tested in actual low-light conditions

**Performance:**
- [ ] Row count stays under 50 for optimal rendering
- [ ] Column count limited to 10 on desktop, 5 on mobile
- [ ] Considers data-grid migration if needs exceed basic table
- [ ] Loading state prevents layout shift during data fetch
- [ ] Dark mode colors don't impact rendering performance

---
*Table Component Specification (Dark Mode) | Framework-Agnostic | v1.0*