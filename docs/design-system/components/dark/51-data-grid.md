# Data-Grid (Dark Mode)
> Advanced sortable, filterable, paginated table with row selection, inline editing, and column customization optimized for low-light environments

## 🎯 Purpose & Usage

**What it is:**
A sophisticated data table component that extends basic table functionality with sorting, filtering, pagination, multi-select, inline editing, column reordering, and virtual scrolling capabilities in dark mode. Designed for datasets ranging from 50 to 10,000+ rows with real-time updates, complex interactions, and customizable data manipulation. Features selection checkboxes, sortable column headers, filter inputs, row actions, and persistent user preferences. Dark mode variant uses Void backgrounds with Silver text for reduced eye strain during extended nighttime operations.

**When to use:**
- Datasets exceeding 50 rows requiring pagination or virtual scrolling
- Users need to sort data by multiple columns with visual indicators
- Filtering data by text search, date ranges, or categorical values
- Multi-select rows for bulk operations (delete, export, update status)
- Inline editing cells with validation and save/cancel actions
- Column visibility toggling, reordering, or resizing by users
- Exporting data to CSV, Excel, or PDF formats
- Real-time data updates requiring cell-level refresh
- Complex ERP workflows with master-detail relationships
- Night shift operations requiring reduced screen brightness
- 24/7 manufacturing floor terminals with consistent dark interface

**When NOT to use:**
- Simple read-only data display under 50 rows (use basic table)
- Single-column lists without tabular structure (use list component)
- Hierarchical parent-child data (use tree component)
- Image-heavy content better suited to cards (use card-grid)
- Mobile-first interfaces with limited screen space (consider alternative patterns)
- Performance-critical contexts where simplicity matters (use basic table)
- Bright daylight environments where light mode provides better visibility

**ERP Context:**
Order List screen manages 500+ orders during night shift with sorting by date/status, filtering by customer/date range, and bulk status updates. Production schedule displays 200+ jobs on 24/7 floor terminals with inline priority editing, drag-to-reorder, and resource allocation. Inventory management shows 1000+ SKUs during overnight cycle counts with stock level filters, location sorting, and CSV export. QC inspection dashboard presents 300+ inspection records in low-light lab environments with pass/fail filtering, sortable by inspector, and drill-down to defect details.

## 🎨 Visual Properties

### Appearance Variants

**Standard Grid (Default)**
Full-featured data-grid with header toolbar, column headers, body rows, and footer pagination. Header toolbar contains search input, filter dropdowns, column visibility toggle, and action buttons. Column headers display sort indicators and filter icons. Graphite gray borders at 1 pixel between cells. Obsidian header backgrounds with Platinum text for comfortable viewing in low light.

**Compact Grid**
Reduced padding and simplified chrome for dashboard widgets. Removes header toolbar, maintains sortable column headers and pagination footer. Cell padding decreases to 8 pixels vertical, 12 pixels horizontal. Fits 50% more rows in same viewport height while maintaining dark mode readability.

**Editable Grid**
Inline editing variant with cell-level edit mode. Click cell to activate text input or dropdown. Save/cancel icons appear in edited cells. Row-level save/cancel buttons in last column. Edited cells display Amber border while unsaved (highly visible in dark mode).

**Tree Grid**
Hierarchical data display with expand/collapse controls. Parent rows show arrow icon, children indent 24 pixels per level. Maintains sorting, filtering, and selection on visible rows only. Useful for bill-of-materials, org charts, or category hierarchies in dark interface.

### Size Options

**Small**
- Cell padding: 6 pixels vertical, 10 pixels horizontal
- Font size: 13 pixels for body, 12 pixels for header
- Row height: 32 pixels minimum
- Checkbox size: 16 pixels
- Icon size: 16 pixels
- Use case: Dense data in constrained dashboard widgets

**Medium (Default)**
- Cell padding: 12 pixels vertical, 16 pixels horizontal
- Font size: 15 pixels for body, 14 pixels for header
- Row height: 48 pixels minimum
- Checkbox size: 20 pixels
- Icon size: 20 pixels
- Use case: Standard desktop data management interfaces

**Large**
- Cell padding: 16 pixels vertical, 20 pixels horizontal
- Font size: 16 pixels for body, 15 pixels for header
- Row height: 56 pixels minimum
- Checkbox size: 24 pixels
- Icon size: 24 pixels
- Use case: Touch-optimized tablets, accessibility-focused interfaces

### Color Tokens

| Element | Dark Mode | Light Mode Reference | Purpose |
|---------|-----------|---------------------|----------|
| Header Toolbar Background | Midnight (#141821) | Vapor (#F1F5F9) | Control area separation |
| Header Toolbar Text | Platinum (#E8EAED) | Charcoal (#2C3E50) | Control labels and values |
| Column Header Background | Obsidian (#1A1D23) | Porcelain (#F8F9FA) | Column label area |
| Column Header Text | Platinum (#E8EAED) | Charcoal (#2C3E50) | Column labels |
| Column Header Border | Graphite (#374151) 1px | Ash (#E2E8F0) 1px | Column separation |
| Sort Indicator Active | Cyan (#22D3EE) | Ocean (#0EA5E9) | Active sort column |
| Sort Indicator Inactive | Steel (#4A5568) | Mist (#94A3B8) | Sortable but inactive |
| Body Background | Void (#0F1114) | Pure White (#FFFFFF) | Data area |
| Body Text | Silver (#CBD5E1) | Slate (#475569) | Primary content |
| Cell Border | Graphite (#374151) 1px | Ash (#E2E8F0) 1px | Cell separation |
| Stripe Row (Even) | Midnight (#141821) | Vapor (#F1F5F9) | Alternating rows |
| Row Hover Background | Dusk (#1E3A5F) | Ice (#E0F2FE) | Interactive feedback |
| Row Selected Background | Navy (#0C2D48) | Sky (#BAE6FD) | Selected rows |
| Checkbox Unchecked Border | Graphite (#374151) | Ash (#E2E8F0) | Checkbox border |
| Checkbox Checked Background | Cyan (#22D3EE) | Ocean (#0EA5E9) | Checked state |
| Edit Mode Border | Amber (#F59E0B) 2px | Amber (#F59E0B) 2px | Cell being edited |
| Focus Border | Cyan (#22D3EE) 2px | Ocean (#0EA5E9) 2px | Keyboard focus |
| Footer Background | Midnight (#141821) | Vapor (#F1F5F9) | Pagination area |
| Footer Text | Silver (#CBD5E1) | Slate (#475569) | Page info and controls |

## 🔄 States & Behaviors

### Default State
**Visual Change:** Grid displays with header toolbar at top (search, filters, actions) on Midnight background, column headers with sort indicators on Obsidian background, body rows with checkbox column on Void background, and footer pagination on Midnight background. No rows selected. Sort indicator shows current sort column with Cyan up/down arrow. Striped rows alternate Midnight background for even rows.

**Trigger:** Initial render with data loaded

**Duration:** Persistent until user interaction

**Tokens Used:**
- Background: surface-primary-dark (void), surface-secondary-dark (midnight/obsidian)
- Text: text-primary-dark (silver), text-heading-dark (platinum)
- Border: border-default-dark (graphite)
- Icon: icon-primary-dark (cyan) for active sort

### Column Sort State
**Visual Change:** Clicked column header displays Cyan blue up arrow (ascending) or down arrow (descending) icon. Column header background darkens slightly to Dusk tint. Previously sorted column's indicator changes to Steel gray inactive state. Rows re-order with 300ms smooth transition animation.

**Trigger:** Click on column header, keyboard Enter/Space on focused header

**Duration:** Persistent until different column sorted, 300ms transition animation

**Tokens Used:**
- Icon: icon-active-dark (cyan) for sorted column
- Icon: icon-inactive-dark (steel) for sortable but not sorted
- Background: surface-hover-dark (dusk) on sorted column header
- Animation: sort-transition 300ms ease-out

### Row Selection State
**Visual Change:** Checkbox in first column changes from unchecked (Graphite border, Void fill) to checked (Cyan background, Void checkmark). Selected row background changes to Navy blue tint. Header checkbox shows indeterminate state (Cyan dash) when some rows selected, full check when all selected. Selection count appears in header toolbar: "3 of 50 selected" in Platinum text.

**Trigger:** Click checkbox, click row (if single-select mode), keyboard Space on focused row

**Duration:** Persistent until deselected, cleared, or bulk action applied

**Tokens Used:**
- Background: surface-selected-dark (navy) for selected rows
- Checkbox: control-checked-dark (cyan background, void checkmark)
- Checkbox: control-indeterminate-dark (cyan background, void dash)
- Text: text-info-dark (cyan) for selection count

### Filter Active State
**Visual Change:** Column header with active filter displays Cyan blue filter icon badge. Filtered rows remain visible, others hidden. Footer shows "Showing 15 of 200 results (filtered)" message in Silver text. Filter icon count badge shows "3" if multiple filters applied. Header toolbar filter inputs display current filter values with Cyan accents.

**Trigger:** Enter text in filter input, select dropdown filter value, apply date range

**Duration:** Persistent until filter cleared or modified

**Tokens Used:**
- Icon: icon-active-dark (cyan) for filter badge
- Badge: badge-info-dark with count
- Text: text-secondary-dark (silver) for filter message
- Background: surface-hover-dark (dusk) on filtered column header

### Inline Edit State
**Visual Change:** Clicked cell transforms to editable input field with 2 pixel Amber border (highly visible against dark background). Cell expands height if needed for validation message. Save (Mint checkmark) and cancel (Coral X) icons appear on right edge. Invalid input shows Coral border with error message below cell in Coral text.

**Trigger:** Double-click cell, keyboard Enter/F2 on focused cell

**Duration:** Until saved with Enter/checkmark or cancelled with Escape/X icon

**Tokens Used:**
- Border: border-warning-dark (amber) 2px for edit mode
- Border: border-error-dark (coral) 2px for validation error
- Icon: icon-success-dark (mint) for save
- Icon: icon-error-dark (coral) for cancel
- Text: text-error-dark (coral) for validation message

### Row Hover State
**Visual Change:** Entire row background transitions to Dusk blue tint. Checkbox becomes more visible with brighter Cyan border. Action menu icon (three vertical dots) appears on row right edge in Silver. Cursor changes to pointer if row is clickable.

**Trigger:** Mouse pointer enters row boundary

**Duration:** Instant on enter, 150ms fade out on leave

**Tokens Used:**
- Background: surface-hover-dark (dusk)
- Icon: icon-secondary-dark (silver) for action menu
- Border: border-hover-dark (cyan) for checkbox

### Loading State
**Visual Change:** Skeleton shimmer animation appears in grid body. Dark gray rectangular blocks occupy cell positions with gentle wave animation at 1.5 second intervals on Midnight background. Header toolbar and column headers remain visible but muted. Spinner icon displays in footer with "Loading data..." message in Silver text.

**Trigger:** Initial data fetch, page change, sort change, filter application

**Duration:** Until data loads successfully or error occurs

**Tokens Used:**
- Skeleton: surface-skeleton-dark (midnight) with shimmer overlay
- Animation: shimmer-wave-dark at 1500ms cycle
- Icon: icon-muted-dark (steel) for spinner
- Text: text-disabled-dark (steel) for loading message

### Empty/No Results State
**Visual Change:** Grid body displays centered message "No results found" in Silver text with optional illustration icon in Steel. If filters active: "No results match your filters" with Cyan "Clear filters" button below. Header toolbar and column headers remain visible. Footer shows "0 of 0 results" in Silver.

**Trigger:** Zero rows returned from data source, no results after filtering

**Duration:** Persistent until data becomes available or filters cleared

**Tokens Used:**
- Text: text-secondary-dark (silver) for message
- Icon: icon-muted-dark (steel) for illustration
- Button: button-secondary-dark for clear filters action

### Error State
**Visual Change:** Grid body displays Coral red border at 2 pixels around perimeter. Error message appears centered: "Failed to load data" in Coral text with error details below. Coral alert icon appears left of message. "Retry" button (secondary variant) appears below. Header and footer remain visible but muted.

**Trigger:** Data fetch fails, network error, server error response

**Duration:** Persistent until user triggers retry or dismisses error

**Tokens Used:**
- Border: border-error-dark (coral) 2px
- Text: text-error-dark (coral)
- Icon: icon-error-dark (coral)
- Button: button-secondary-dark variant

### Bulk Action State
**Visual Change:** When rows selected, header toolbar displays bulk action bar overlaying normal controls. Navy blue background with Platinum text shows selection count and action buttons: "5 selected" with Delete, Export, Update Status buttons. Cancel icon (X) on right clears selection. Selected rows maintain Navy background.

**Trigger:** One or more rows selected via checkbox

**Duration:** Until selection cleared or bulk action executed

**Tokens Used:**
- Background: surface-selected-dark (navy) for action bar
- Text: text-on-color-dark (platinum) for action bar text
- Button: button-primary-dark and button-secondary-dark variants
- Icon: icon-on-color-dark (platinum) for cancel

## 📐 Layout & Spacing

**Internal Structure:**
- Header toolbar height: 56 pixels with 16 pixels padding
- Column header height: 48 pixels with 12 pixels vertical, 16 pixels horizontal padding
- Cell padding: 12 pixels vertical, 16 pixels horizontal (medium size)
- Checkbox column width: 48 pixels (fixed)
- Action column width: 48 pixels (fixed, appears on row hover)
- Minimum column width: 100 pixels prevents excessive truncation
- Column gap: 0 pixels (borders provide separation)
- Row gap: 0 pixels (borders provide separation)
- Footer height: 56 pixels with 16 pixels padding

**External Spacing:**
- Margin bottom: 24 pixels below grid for content separation
- Margin top: 16 pixels from preceding heading or content
- Side margins: 0 pixels (grid expands to container width)
- Clearance from adjacent components: 32 pixels minimum

**Sizing Constraints:**
- Minimum width: 600 pixels (shows checkbox + 3 columns comfortably)
- Maximum width: 100% of container (responsive)
- Minimum row height: 48 pixels (medium size, accessibility)
- Minimum grid height: 300 pixels including header/footer
- Maximum rows per page: 100 (use pagination or virtual scroll beyond)
- Column width: auto-calculated with min 100px, respects user resize

**Responsive Behavior:**
- Desktop (1024px+): Full grid width, all columns visible, 50 rows per page
- Tablet (768-1023px): Horizontal scroll appears, sticky checkbox and first column, 25 rows per page
- Mobile (<768px): Stacked card layout recommended over grid, or horizontal scroll with 320px minimum

## ♿ Accessibility Requirements

**Contrast Standards:**
- Desktop Target: 7:1 for body text in dark mode (Silver on Void = 9.8:1)
- Desktop Minimum: 4.5:1 required (exceeds with 9.8:1)
- Mobile Target: 7:1 for body text maintained in dark mode
- Header contrast: Platinum on Obsidian = 12.4:1 exceeds requirements
- Icon contrast: Cyan on Void = 7.6:1 exceeds minimum
- Checkbox contrast: Cyan on Void = 7.6:1 excellent
- Selected state: Navy maintains 6.8:1 with Silver text
- Border contrast: Graphite on Void = 4.1:1 meets 3:1 minimum

**Keyboard Navigation:**
- **Tab:** Moves through interactive elements: toolbar controls, column headers, checkboxes, editable cells, pagination
- **Shift+Tab:** Reverse tab order
- **Arrow Keys:** Navigate between cells when grid has focus (row/column navigation)
- **Home/End:** Jump to first/last cell in row
- **Ctrl+Home/End:** Jump to first/last cell in grid
- **Space:** Toggle checkbox selection on focused row
- **Enter:** Activate cell edit mode, submit inline edit, trigger row action
- **Escape:** Cancel inline edit, clear selection, close filter menus
- **Ctrl+A:** Select all visible rows
- **Shift+Click:** Range select rows from last selected to clicked
- **Focus Indicators:** 2 pixel Cyan border highly visible against dark backgrounds

**Screen Reader Support:**
- **Grid Role:** Announced as "data grid with X columns and Y rows"
- **Column Headers:** Use th with scope="col" and aria-sort for sorted columns
- **Sortable Headers:** Announced as "sortable, currently sorted ascending/descending"
- **Checkboxes:** Labeled with row identifier, announce checked/unchecked state
- **Selection Count:** Announced as "3 of 50 rows selected"
- **Filter Active:** Announces "column filtered, showing 15 of 200 results"
- **Pagination:** Announces "page 2 of 10, showing rows 51 to 100"
- **Inline Edit:** Announces "edit mode active" and validation errors
- **Loading State:** aria-busy="true" with "Loading data" announcement
- **Empty State:** Reads empty message and clear filters action
- **Dark Mode:** Screen reader does not announce color scheme, behavior identical

**Touch Target Standards:**
- Desktop minimum: 32 pixels for clickable headers, checkboxes, buttons
- Mobile minimum: 48 pixels for all interactive elements
- Touch target spacing: 8 pixels minimum between adjacent controls
- Increase to large size (56 pixels rows) for primary touch interfaces
- Checkbox touch area extends beyond visual size to 48 pixels minimum

## 🎯 Usage Rules

### Mandatory Rules

1. **Always include pagination** or virtual scrolling for datasets exceeding 50 rows
2. **Provide column headers** with clear labels, never omit for context
3. **Use checkbox column** for multi-select, positioned as first column always
4. **Show selection count** in header toolbar when any rows selected
5. **Indicate sort state** visually with arrow icons on sorted column header
6. **Display active filters** with badges or highlighted filter controls
7. **Maintain row height** at minimum 48 pixels for accessibility
8. **Provide keyboard navigation** for all interactive elements and cell navigation
9. **Show loading state** during data fetch with skeleton or spinner
10. **Handle errors gracefully** with retry option and clear error messages
11. **Ensure 7:1 contrast** in dark mode for extended viewing comfort
12. **Test with reduced brightness** to verify readability in actual dark environments

### Best Practices

**Do:**
- Use striped rows for grids with 10+ rows to improve scannability in dark mode
- Right-align numerical columns for easier comparison
- Provide column visibility toggle for grids with 8+ columns
- Enable column resizing by dragging column header borders
- Persist user preferences (sort, filters, column order) in session storage
- Show row count and page info in footer: "Showing 1-50 of 500"
- Provide CSV/Excel export for data analysis outside interface
- Use inline editing for quick updates, modal for complex edits
- Implement debounced search (300ms delay) to reduce API calls
- Highlight edited but unsaved rows with Amber indicator
- Use Cyan for interactive elements (sort, filter, selection) for high visibility
- Test on actual terminals/displays used in production environment

**Don't:**
- Don't use data-grid for simple tables under 50 rows (use basic table)
- Don't exceed 15 columns without horizontal scroll or column hiding
- Don't make entire row clickable if checkboxes used (conflicts with selection)
- Don't sort on initial load without visual indicator of active sort
- Don't apply filters without "Clear all filters" action
- Don't allow column reordering without visual drag feedback
- Don't use color alone for status (add icons or text labels)
- Don't auto-save inline edits without user confirmation
- Don't paginate without showing total count and current page
- Don't nest grids inside grid cells (use modal or separate view)
- Don't use pure white text in dark mode (causes eye strain)
- Don't use harsh bright colors for borders or backgrounds

### Decision Matrix

| Scenario | Use Data-Grid (Dark) | Use Alternative | Reason |
|----------|----------------------|-----------------|--------|
| Night shift operations | ✓ | - | Reduces eye strain |
| 100+ rows with sorting needed | ✓ | - | Core use case |
| Multi-select for bulk actions | ✓ | - | Requires checkbox selection |
| Inline editing required | ✓ | - | Editable grid variant |
| Simple read-only 20 rows | - | Basic table (dark) | Unnecessary complexity |
| Single-column list | - | List component (dark) | No tabular structure needed |
| Parent-child hierarchy | - | Tree component (dark) | Needs expand/collapse |
| Mobile-first interface | - | Card list (dark) | Better mobile UX |
| Bright outdoor use | - | Light mode data-grid | Dark mode reduces visibility |
| 24/7 manufacturing floor | ✓ | - | Comfortable for all shifts |
| Export to CSV/Excel needed | ✓ | - | Built-in export actions |

## 📱 Platform-Specific Adaptations

### Desktop (1024px and above)
- Use medium size (48 pixels row height) for optimal density
- Display 50 rows per page by default
- Enable all interaction features: sort, filter, inline edit, column resize
- Show hover states with Dusk tint for enhanced discoverability
- Allow multi-column sorting with Shift+click
- Provide keyboard shortcuts for power users (Ctrl+F for filter)
- Display 8-12 columns comfortably depending on content width
- Increase contrast slightly for older monitors with poor black levels

### Tablet (768px - 1023px)
- Maintain medium size but consider 25 rows per page
- Enable horizontal scroll with sticky first column and checkbox column
- Simplify header toolbar: collapse filters to dropdown menu
- Touch-optimized column resize handles (wider drag area)
- Reduce default column count to 5-6 visible columns
- Show column visibility toggle for hiding less critical columns
- Increase touch target size for checkboxes and sort indicators
- Dark mode particularly effective on OLED tablets for battery savings

### Mobile (<768px)
- Transform grid to vertical card stack layout (recommended)
- Each row becomes a card with column labels above values
- Display 10-15 cards per page
- Swipe actions for quick operations (delete, edit, select)
- Sticky search bar at top, filters in expandable drawer
- Bottom sheet for bulk actions when multiple cards selected
- OR provide horizontal scroll grid with 320px minimum width and large size (56px rows)
- Dark mode reduces battery consumption on OLED/AMOLED screens

### Light Mode Fallback
- Provide system preference detection for auto dark/light switching
- Allow manual override in user settings
- Maintain identical layout and spacing in both modes
- Ensure all interactive states have equivalent contrast in both modes
- Test transitions between modes for smooth color shifts

## 🏭 ERP-Specific Guidelines

### Order List Screen (Night Shift)
**Context:** Main order management interface displays 500+ orders during evening warehouse operations. Users need to find orders by customer, date, or status; sort by multiple criteria; bulk update statuses; and export for accounting. High-frequency use by night shift order processing team. Dark mode reduces eye fatigue during 8-hour shifts.

**Variant:** Standard grid with full header toolbar on Midnight background

**Size:** Medium (48 pixels row height)

**Columns (10 total, 8 visible by default):**
1. Checkbox (48px, fixed, Cyan when checked)
2. Order # (120px, sortable, filterable, monospace, Silver text)
3. Customer (200px, sortable, filterable, truncate with tooltip, Silver text)
4. Order Date (140px, sortable, filterable with date range picker, Silver text)
5. Ship Date (140px, sortable, filterable with date range picker, hidden by default)
6. Status (120px, filterable dropdown, badge component with dark variants)
7. Priority (100px, sortable, filterable, badge component with dark variants, hidden by default)
8. Items (80px, sortable, right-aligned, monospace, Silver text)
9. Total (140px, sortable, filterable range, right-aligned, currency, Silver text)
10. Actions (48px, fixed, appears on hover with Dusk background)

**Interactions:**
- Default sort: Order Date descending with Cyan down arrow
- Multi-select with Cyan checkboxes for bulk status update
- Quick filters: Status dropdown (All, Pending, Processing, Shipped, Delivered)
- Text search across Order #, Customer name with Cyan focus ring
- Click row to navigate to order detail modal
- Action menu: Edit, Duplicate, Cancel Order, Print Invoice
- Export: CSV export with selected or filtered rows
- Bulk action bar: Navy background with Platinum text when rows selected

**Pagination:** 50 rows per page, displays "Showing 1-50 of 547 orders" in Silver text

**Placement:** Main content area, full width minus 64 pixels side margins (32px each), below page header

### Production Schedule (24/7 Operations)
**Context:** Production planning shows 200+ jobs across multiple machines and shifts on manufacturing floor terminals. Planner needs to view schedule, adjust priorities, reassign resources, and identify bottlenecks. Real-time updates as jobs complete. Dark mode used consistently across all shifts for uniform interface.

**Variant:** Editable grid with inline editing on Void background

**Size:** Medium (48 pixels row height)

**Columns (9 total):**
1. Checkbox (48px, fixed, Cyan when checked)
2. Job # (100px, sortable, filterable, monospace, Silver text)
3. Part # (120px, sortable, filterable, Silver text)
4. Quantity (100px, sortable, right-aligned, monospace, Silver text)
5. Machine (120px, sortable, filterable dropdown, inline editable with Amber border)
6. Priority (100px, sortable, inline editable dropdown: Low/Med/High, Amber border when editing)
7. Start Time (140px, sortable, format: MM/DD HH:MM, Silver text)
8. Est. Duration (100px, sortable, right-aligned, Silver text)
9. Status (100px, filterable, badge component with dark variants, auto-updates)

**Interactions:**
- Default sort: Start Time ascending with Cyan up arrow
- Inline edit Priority and Machine columns with Amber border and Mint/Coral save/cancel
- Drag-to-reorder rows to adjust schedule sequence (optional)
- Filter by Machine, Priority, Status with Cyan filter badges
- Cell color coding: overdue jobs show darker Coral background
- Real-time status updates without page reload
- Bulk action: Reassign Machine for selected jobs with Navy action bar

**Pagination:** 25 rows per page, virtual scrolling option for continuous view

**Placement:** Main content area, 1200px width, centered

### Inventory Management (Overnight Cycle Count)
**Context:** Warehouse inventory overview displays 1000+ SKUs during overnight cycle counting. Inventory manager needs to monitor stock levels, identify low stock, filter by location/category, and export for analysis. Dark mode critical for maintaining night vision and reducing fatigue.

**Variant:** Standard grid with column visibility toggle

**Size:** Small (32 pixels row height) for maximum density

**Columns (12 total, 7 visible by default):**
1. Checkbox (40px, fixed, Cyan when checked)
2. SKU (120px, sortable, filterable, monospace, Silver text)
3. Description (220px, sortable, filterable, truncate, Silver text)
4. Category (120px, sortable, filterable dropdown, hidden by default)
5. Location (100px, sortable, filterable dropdown, Silver text)
6. On Hand (100px, sortable, right-aligned, monospace, Silver text)
7. Reserved (100px, sortable, right-aligned, monospace, hidden by default)
8. Available (100px, sortable, right-aligned, monospace, Silver text)
9. Min Stock (100px, sortable, right-aligned, hidden by default)
10. Max Stock (100px, sortable, right-aligned, hidden by default)
11. Last Count (120px, sortable, hidden by default)
12. Status (100px, filterable, badge: OK/Low/Out with dark variants)

**Interactions:**
- Default sort: SKU ascending with Cyan up arrow
- Filter by Category, Location, Status with Cyan filter badges
- Text search across SKU, Description with Cyan focus ring
- Conditional formatting: Available < Min Stock shows darker Amber background
- Column visibility toggle in header toolbar
- Export: CSV/Excel with all columns (including hidden)
- Bulk action: Initiate cycle count for selected items with Navy action bar

**Pagination:** 100 rows per page with virtual scrolling option

**Placement:** Main content area, full width minus 32 pixels margins

### QC Inspection Dashboard (Low-Light Lab)
**Context:** Quality control tracking displays 300+ inspection records in dimly-lit laboratory environment. QC manager needs to analyze trends, filter by inspector/result, drill down to defect details, and export compliance reports. Dark mode essential for eye comfort in controlled lighting conditions.

**Variant:** Standard grid with tree-grid expansion for defect details

**Size:** Medium (48 pixels row height)

**Columns (8 total):**
1. Checkbox (48px, fixed, Cyan when checked)
2. Expand (32px, fixed, Cyan arrow icon for defect details)
3. Inspection # (120px, sortable, filterable, monospace, Silver text)
4. Batch # (120px, sortable, filterable, monospace, Silver text)
5. Inspector (140px, sortable, filterable dropdown, Silver text)
6. Date/Time (160px, sortable, filterable date range, Silver text)
7. Result (100px, filterable dropdown, badge: Pass/Fail with dark variants)
8. Defects (80px, sortable, right-aligned, expandable, Silver text)

**Interactions:**
- Default sort: Date/Time descending with Cyan down arrow
- Click Cyan expand icon to show nested defect detail rows (indent 24px, Midnight background)
- Filter by Inspector, Result, Date range with Cyan filter badges
- Quick filter: Show only failures
- Conditional formatting: Fail rows show darker Coral background
- Drill-down: Click Inspection # to open detailed report modal
- Export: PDF compliance report with selected inspections

**Pagination:** 50 rows per page

**Placement:** Main content area, 1000px width, centered

## 🔗 Related Components

**Often Used Together:**
- **Table (dark):** Simpler alternative for datasets under 50 rows
- **Checkbox (dark):** Multi-select functionality in first column
- **Badge (dark):** Status indicators within cells with dark variants
- **Button (dark):** Action buttons in header toolbar and action column
- **Input (dark):** Filter controls in header toolbar
- **Dropdown (dark):** Column filters and inline edit selectors
- **Tooltip (dark):** Full text for truncated cell content
- **Modal (dark):** Detail views when clicking rows, complex edit forms
- **Pagination (dark):** Navigation controls in footer
- **Search-box (dark):** Text search in header toolbar

**Alternative Components:**
- **Table (dark):** For simple read-only data under 50 rows
- **List (dark):** For single-column data display
- **Tree (dark):** For hierarchical data as primary structure
- **Card-grid (dark):** For image-heavy content or mobile-first interfaces
- **Virtualizer (dark):** For extremely large datasets (10,000+ rows) with minimal interactions
- **Data-grid (light):** For bright environments or daytime operations

**Container Components:**
- **Panel (dark):** Wraps grid with header and footer sections
- **Card (dark):** Encloses grid in bordered container with subtle shadow
- **Tab-panel (dark):** Organizes multiple grids in tabbed interface
- **Split-view (dark):** Master-detail layout with grid as master list

## 📊 Implementation Checklist

**Structure & Functionality:**
- [ ] Uses semantic HTML table structure with ARIA grid roles
- [ ] Checkbox column positioned as first column (fixed width)
- [ ] Column headers include sort indicators and filter access
- [ ] Header toolbar contains search, filters, column toggle, actions
- [ ] Footer includes pagination controls and row count display
- [ ] Action column appears on row hover (optional, based on use case)

**Sorting:**
- [ ] Column headers clearly indicate sortable columns
- [ ] Active sort column shows Cyan directional arrow (up/down)
- [ ] Sort state persists across pagination
- [ ] Multi-column sorting supported with Shift+click (optional)
- [ ] Screen reader announces sort state changes

**Filtering:**
- [ ] Filter controls accessible in header toolbar or column headers
- [ ] Active filters display Cyan badges or highlighted state
- [ ] "Clear all filters" action available when any filter active
- [ ] Filter state persists across pagination
- [ ] Footer shows filtered count: "Showing X of Y (filtered)" in Silver text

**Selection:**
- [ ] Checkboxes have 48 pixels minimum touch target
- [ ] Header checkbox selects/deselects all visible rows
- [ ] Header checkbox shows indeterminate state for partial selection
- [ ] Selection count displays in header toolbar in Platinum text
- [ ] Bulk action bar uses Navy background with Platinum text
- [ ] Selection state persists across pagination (optional)
- [ ] Checkboxes use Cyan checked state for visibility

**Inline Editing:**
- [ ] Editable cells indicated visually (cursor change, Dusk hover)
- [ ] Edit mode shows 2 pixel Amber border
- [ ] Save/cancel controls visible (Mint/Coral icons)
- [ ] Validation errors display clearly with Coral text
- [ ] Tab key navigates between editable cells
- [ ] Unsaved changes indicated before page navigation

**Pagination:**
- [ ] Shows current page, total pages, and row range in Silver text
- [ ] Provides first/previous/next/last navigation
- [ ] Allows rows-per-page selection (25, 50, 100)
- [ ] Maintains sort and filter state across page changes
- [ ] Virtual scrolling option for datasets exceeding 1000 rows

**Accessibility:**
- [ ] Text contrast meets 7:1 minimum in dark mode (Silver on Void = 9.8:1)
- [ ] Icon contrast meets 3:1 minimum (Cyan on Void = 7.6:1)
- [ ] Keyboard navigation supports Tab, Arrow keys, Enter, Escape
- [ ] Focus indicators visible with Cyan color (high contrast)
- [ ] Screen reader announces grid structure, sort state, filter state, selection count
- [ ] Touch targets meet 48 pixels minimum on mobile
- [ ] ARIA grid, row, gridcell roles applied correctly

**Visual Design:**
- [ ] Selected size appropriate for context (small/medium/large)
- [ ] Dark mode color tokens correctly applied
- [ ] Striped rows use Midnight alternating background
- [ ] Row height meets minimum 48 pixels for accessibility
- [ ] Loading state shows dark skeleton or spinner animation
- [ ] Empty state provides helpful message in Silver text
- [ ] Error state shows Coral message with retry option
- [ ] Interactive elements use Cyan for visibility

**Dark Mode Specific:**
- [ ] Avoids pure white text (#FFFFFF), uses Silver/Platinum instead
- [ ] Background uses Void (#0F1114) not pure black
- [ ] Borders use Graphite (#374151) for subtle separation
- [ ] Interactive states use blue tints (Dusk, Navy) with appropriate contrast
- [ ] Success indicators use Mint instead of Matcha
- [ ] Error indicators use Coral instead of Crimson
- [ ] Sort/filter icons use Cyan for high visibility
- [ ] Tested on actual display hardware used in production

**Responsive Behavior:**
- [ ] Desktop layout displays comfortably with chosen column count
- [ ] Tablet enables horizontal scroll with sticky key columns
- [ ] Mobile transforms to card stack or horizontal scroll grid
- [ ] Column visibility toggle available for grids with 8+ columns
- [ ] Touch targets increase to 48 pixels on mobile
- [ ] Dark mode maintains readability across all breakpoints

**ERP-Specific:**
- [ ] Order List implements sorting, filtering, bulk status update
- [ ] Production Schedule enables inline editing with Amber borders
- [ ] Inventory Management includes column visibility toggle and export
- [ ] QC Dashboard supports tree-grid expansion for defect details
- [ ] Numerical columns use monospace font and right alignment
- [ ] Status columns use badge component with dark variants
- [ ] Real-time updates implemented for live data scenarios
- [ ] Night shift use cases tested in actual low-light conditions

**Performance:**
- [ ] Pagination or virtual scrolling for datasets exceeding 50 rows
- [ ] Debounced search input (300ms delay) reduces API calls
- [ ] Renders only visible rows with virtual scrolling (1000+ rows)
- [ ] Column visibility toggle unloads hidden column data
- [ ] Loading state prevents layout shift during data fetch
- [ ] Dark mode colors don't impact rendering performance

---
*Data-Grid Component Specification (Dark Mode) | Framework-Agnostic | v1.0*