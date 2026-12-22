# Skeleton > Loading placeholder mimicking content geometry

## 🎯 Purpose & Usage

Skeleton is a loading state indicator that displays placeholder shapes mimicking the geometry of content being loaded. In SewERP (garment factory ERP system), skeletons provide visual continuity during data fetching for order lists, dashboard KPIs, production timelines, QC checklists, and customer details.

Skeletons reduce perceived loading time and prevent layout shift by occupying the exact space content will fill. They communicate "loading in progress" more effectively than blank screens or generic spinners.

**Core use cases:**
- Dashboard KPI cards: Rectangular blocks for titles, circles for values, bars for charts
- Order list table: Rows of varying-width rectangles matching column structure
- Order detail view: Title bar, metadata rows, specification blocks
- Production timeline: Stage cards with headers and progress bars
- QC checklist: Item rows with checkbox, label, and metadata
- Customer profile: Avatar circle, name line, address block

**When to use:**
- Initial page load while fetching data from backend
- Infinite scroll: Next page of items loading
- Tab switch: Content for new tab loading
- Filter/sort: Table re-rendering with new data
- Any async operation where content geometry is known in advance

**When not to use:**
- Operations <300ms (too fast for skeleton to register)
- Indeterminate content structure (use spinner instead)
- Error states (show error message, not skeleton)
- Empty states (show empty illustration, not skeleton)
- Inline form validation (use field-level feedback)

---

## 🎨 Visual Properties

### Variants

**Text Skeleton**
- Rounded rectangle matching text line dimensions
- Width: 100% (full line), 60-80% (partial line for natural variation)
- Height: Matches line-height of text it replaces
- Radius: 4px (Fluent standard)

**Avatar Skeleton**
- Circle matching avatar dimensions
- Diameter: 32px (small), 40px (medium), 56px (large)
- Radius: 50% (perfect circle)

**Card Skeleton**
- Rectangular block matching card dimensions
- Composed of multiple text/shape skeletons
- Radius: 8px (card radius)

**Chart Skeleton**
- Bars, lines, or pie segments approximating chart structure
- Animated shimmer suggests data visualization

**Image Skeleton**
- Rectangle matching image aspect ratio
- Radius: 4px (default), 8px (large images)

**Button Skeleton**
- Rounded rectangle matching button dimensions
- Height: 32px (desktop), 48px (mobile)
- Radius: 4px

### Sizes

**Text heights:**
- Caption (12px): 16px skeleton height
- Body (14px): 20px skeleton height
- Subtitle (16px): 22px skeleton height
- Title (20-24px): 28-32px skeleton height

**Avatar diameters:**
- Small: 32px
- Medium: 40px
- Large: 56px

**Card dimensions:**
- KPI card: 280px × 120px (desktop)
- Order row: Full table width × 48px
- Task card: 358px × variable height (mobile)

### Design Tokens (Dark Mode)

**Base colors:**
- `--skeleton-bg`: Shadow charcoal `#232A25` — Base skeleton fill on matcha-tinted dark background
- `--skeleton-shimmer`: Shimmer glow `rgba(255, 255, 255, 0.045)` — Animated gradient overlay (subtle luminosity)

**Animation:**
- `--skeleton-shimmer-duration`: 1.2s — Shimmer animation duration
- `--skeleton-shimmer-timing`: linear — Constant speed, no easing

**Geometry:**
- `--radius-4`: 4px — Default skeleton radius
- `--radius-8`: 8px — Card/large skeleton radius
- `--radius-round`: 50% — Avatar/icon skeleton radius

**Spacing:**
- `--spacing-4`: 4px — Gap between text lines
- `--spacing-8`: 8px — Gap between skeleton blocks
- `--spacing-12`: 12px — Gap between card sections

**Surface context:**
- `--color-bg-surface`: Matcha deep `#2A332C` — Surface background
- `--color-bg-canvas`: Matcha night `#1B221D` — Canvas background

---

## 🔄 States & Behaviors

### 1. Text Line Skeleton (Full Width)
**Visual description:**
- Rounded rectangle spanning full container width
- Shadow charcoal fill with shimmer glow gradient moving left to right
- Height matches text line-height (16px for caption, 20px for body)
- 4px radius on all corners
- 4px gap to next skeleton line
- Shimmer is subtle white luminosity (matches Acrylic luminosity layer)

**Token mapping:**
- Background: `--skeleton-bg`
- Shimmer: `--skeleton-shimmer` gradient translating left to right
- Height: Matches typography line-height
- Radius: `--radius-4`
- Gap: `--spacing-4`

**Animation:**
- Shimmer gradient translates from -150px to +100% container width
- Duration: 1.2s linear infinite
- Creates illusion of light wave sweeping across skeleton

---

### 2. Text Line Skeleton (Partial Width)
**Visual description:**
- Same as full-width, but 60-80% of container width
- Used for final line of paragraph or variable-length text
- Creates more natural appearance than all full-width lines
- Left-aligned (right edge is ragged)

**Token mapping:**
- Same as full-width
- Width: 60-80% (randomize per line for organic feel)

**Use case:** Last line of multi-line text, names, metadata labels

---

### 3. Avatar Skeleton (Circle)
**Visual description:**
- Perfect circle with shadow charcoal fill
- Shimmer glow gradient sweeps across surface
- Diameter: 32px (small), 40px (medium), 56px (large)
- 50% radius for circular shape

**Token mapping:**
- Background: `--skeleton-bg`
- Shimmer: `--skeleton-shimmer`
- Radius: `--radius-round` (50%)
- Diameter: Based on avatar size variant

**Use case:** User profile avatars, customer list avatars, assigned operator icons

---

### 4. Rectangle Skeleton (Generic Block)
**Visual description:**
- Rounded rectangle for generic content block
- 4px radius for text/metadata blocks
- 8px radius for card-level skeletons
- Shimmer animation identical to text skeleton

**Token mapping:**
- Background: `--skeleton-bg`
- Shimmer: `--skeleton-shimmer`
- Radius: `--radius-4` or `--radius-8`

**Use case:** Buttons, badges, icons, generic content areas

---

### 5. Card Skeleton (Composite)
**Visual description:**
- Composed of multiple sub-skeletons arranged to mimic card layout
- Example: Title (full-width text) + subtitle (80% width text) + 2 columns of metadata (50% width each) + action button (120px × 32px)
- 8px radius for outer card container
- 12px internal spacing between sections
- 8px padding from card edges

**Token mapping:**
- Container radius: `--radius-8`
- Internal spacing: `--spacing-12`
- Sub-skeleton gaps: `--spacing-4` and `--spacing-8`

**Use case:** KPI cards, order cards, production stage cards

---

### 6. Table Row Skeleton
**Visual description:**
- Full-width row with column-aligned rectangles
- Columns widths match actual table column proportions
- 48px row height (desktop), 56px (mobile)
- 8px gap between columns
- 8px vertical gap between rows

**Token mapping:**
- Row height: 48px (desktop) or 56px (mobile)
- Column gap: `--spacing-8`
- Row gap: `--spacing-8`

**Use case:** Order list loading, customer list loading, QC log loading

---

### 7. Dashboard KPI Skeleton
**Visual description:**
- KPI card geometry: 280px × 120px
- Top section: Caption label (60% width × 16px)
- Middle section: Large title number (40% width × 32px)
- Bottom section: Subtitle metadata (70% width × 20px)
- 8px spacing between sections
- 16px padding from card edges

**Token mapping:**
- Card dimensions: 280px × 120px
- Padding: `--spacing-16`
- Section gaps: `--spacing-8`

**Use case:** Dashboard loading while fetching KPI data

---

### 8. Mobile Task Card Skeleton
**Visual description:**
- Full-width card (358px on 390px viewport with 16px margins)
- Header: Text line (80% width × 20px)
- Metadata row: 2 columns (each 40% width × 16px)
- Badge row: 3 small rectangles (60px × 24px each, 4px gap)
- Action bar: Full-width button (100% × 48px)
- 12px padding, 12px section gaps

**Token mapping:**
- Card width: 100% with 16px margins
- Padding: `--spacing-12`
- Section gaps: `--spacing-12`
- Button height: 48px (mobile touch target)

**Use case:** Factory floor taskboard loading, QC checklist loading

---

### 9. Shimmer Animation (Active)
**Visual description:**
- Subtle white luminosity gradient wave moving left to right continuously
- Gradient: Transparent → shimmer glow white/translucent → transparent
- Width: 150px gradient band
- Translate: -150px (start) to +100% (end)
- Duration: 1.2s linear infinite
- More subtle than light mode (matches dark Acrylic luminosity)

**Token mapping:**
- Shimmer color: `--skeleton-shimmer`
- Duration: `--skeleton-shimmer-duration`
- Timing: `--skeleton-shimmer-timing`

**Purpose:** Indicates loading in progress; creates illusion of movement

---

### 10. Shimmer Paused (Reduced Motion)
**Visual description:**
- Shimmer animation disabled for users with `prefers-reduced-motion: reduce`
- Static shadow charcoal fill, no moving gradient
- Same geometry as animated variant
- Pulsing opacity (85% → 100% → 85%) as alternative motion cue

**Token mapping:**
- Background: `--skeleton-bg`
- Opacity pulse: 0.85 → 1.0 → 0.85 over 2s

**Accessibility:** Respects user preference for reduced motion

---

### 11. Skeleton Over Canvas Background
**Visual description:**
- Skeleton rendered over matcha night canvas background
- Shadow charcoal base color ensures visibility
- Shimmer glow still visible due to white luminosity gradient

**Token mapping:**
- Background context: `--color-bg-canvas`
- Skeleton fill: `--skeleton-bg` (sufficient contrast)

---

### 12. Skeleton Over Surface Background
**Visual description:**
- Skeleton rendered over matcha deep surface
- Better contrast than over canvas
- Shimmer glow most visible on this background

**Token mapping:**
- Background context: `--color-bg-surface`
- Skeleton fill: `--skeleton-bg`

---

### 13. Skeleton Over Acrylic Material
**Visual description:**
- Skeleton rendered over Acrylic navigation chrome (topbar, sidebar, bottom sheet)
- Shadow charcoal base with shimmer glow ensures visibility
- Shimmer mimics Acrylic's own luminosity layer

**Token mapping:**
- Background context: Acrylic material with blur and tint
- Skeleton fill: `--skeleton-bg`
- Shimmer: `--skeleton-shimmer` (matches Acrylic luminosity)

**Use case:** Loading menu items in Acrylic sidebar, bottom sheet content

---

## 📐 Layout & Spacing

### Container Behavior
- Skeleton fills exact space content will occupy
- Prevents layout shift when real content loads
- Uses same grid/flex layout as actual content

### Spacing Rules

**Between text lines:**
- 4px vertical gap (matches text line spacing)

**Between skeleton blocks:**
- 8px gap (standard spacing between unrelated elements)

**Within card skeletons:**
- 12px section spacing (matches card internal padding)
- 16px padding from card edges

**Table row spacing:**
- 8px gap between rows (matches actual table row gap)
- 8px gap between columns (matches table cell padding)

### Alignment

**Text skeletons:**
- Left-aligned by default
- Full-width or partial-width (60-80% for final line)

**Avatar skeletons:**
- Left-aligned in lists
- Centered in profile headers

**Card skeletons:**
- Respect card container alignment (usually left or center)

### Relationship to Actual Content

**Exact geometry match:**
- Skeleton height must match actual content height
- Skeleton width matches content width (or container for full-width)
- Multi-line skeletons have same line count as actual text

**Example: Order row skeleton**
- Column 1 (Order #): 120px width
- Column 2 (Customer): 200px width
- Column 3 (Date): 100px width
- Column 4 (Status): 100px width
- Column 5 (Amount): 120px width
- Total row height: 48px

**Prevents layout shift:**
- When real content loads, skeleton is replaced without page jump
- Container dimensions remain identical

---

## ♿ Accessibility Requirements

### ARIA Attributes

**Loading state announcement:**
- Container has `aria-busy="true"` while skeleton is visible
- Container has `aria-label="Loading order list"` or similar
- Skeleton elements themselves have `aria-hidden="true"` (decorative)

**Live region for completion:**
- When content loads, announce "Order list loaded" via `aria-live="polite"`
- Remove `aria-busy` attribute

### Semantic HTML

**Skeleton container:**
- Use semantic container matching actual content (e.g., `<div role="list">` for list skeleton)
- Skeleton elements are non-semantic divs with `aria-hidden="true"`

**Loading state communication:**
- Screen reader announces "Loading" when skeleton appears
- Screen reader announces "Loaded" when real content replaces skeleton

### Keyboard Navigation

**Skeleton is non-interactive:**
- Not focusable
- Not in tab order
- No keyboard interaction

**Focus management:**
- Focus remains on trigger element (e.g., tab button that triggered load)
- When content loads, focus can optionally move to first interactive element in loaded content

### Screen Reader Behavior

**Skeleton appearance:**
- Screen reader announces: "Loading [content description]" via `aria-label` on container
- Individual skeleton shapes are hidden with `aria-hidden="true"`

**Content load:**
- Screen reader announces: "[Content description] loaded" via `aria-live` region
- Real content is then readable normally

**Example:**
1. User clicks "Orders" tab
2. Screen reader: "Loading order list"
3. Skeleton displays visually (screen reader ignores shapes)
4. Data loads, skeleton replaced with table
5. Screen reader: "Order list loaded. Table with 15 rows."

### Animation & Motion

**Reduced motion support:**
- Shimmer animation disabled when `prefers-reduced-motion: reduce`
- Fallback: Subtle pulsing opacity (85% → 100% → 85%)
- Static skeleton is still visible and functional

**No seizure risk:**
- Shimmer frequency is slow (1.2s duration)
- No rapid flashing or strobing
- Smooth linear motion, no abrupt changes
- Shimmer is more subtle in dark mode (lower luminosity)

---

## 🎯 Usage Rules

### Mandatory Rules

1. **Exact geometry match:** Skeleton dimensions must match actual content dimensions precisely to prevent layout shift.

2. **Minimum duration 300ms:** Only show skeleton if loading takes >300ms. Faster loads should be instant.

3. **Maximum duration 10s:** If loading exceeds 10s, replace skeleton with error message or timeout notice.

4. **Shimmer animation:** Always include shimmer gradient animation to indicate loading progress (disabled for reduced motion users).

5. **ARIA busy state:** Container must have `aria-busy="true"` while skeleton is visible.

6. **Hide from screen readers:** Skeleton shapes have `aria-hidden="true"`. Only container label is announced.

7. **Replace, don't fade:** When content loads, replace skeleton instantly, not gradual fade. Prevents dual content.

8. **Match color mode:** Skeleton uses dark mode tokens in dark mode. Never use light mode gray skeleton in dark UI.

9. **Subtle shimmer in dark mode:** Dark skeleton shimmer is more subtle than light mode (matches Acrylic luminosity).

### Best Practices

**When to show multiple skeleton rows:**
- Show 5-10 skeleton rows for lists (don't show 100 rows)
- Suggests content without overwhelming viewport
- Infinite scroll can show 3-5 skeleton rows as next page loads

**Skeleton fidelity:**
- High fidelity: Exact replica of content (dashboard cards, order detail)
- Medium fidelity: Approximate structure (table rows with column widths)
- Low fidelity: Generic rectangles (acceptable for simple text content)
- Higher fidelity = better UX but more implementation effort

**Skeleton placement:**
- Skeleton appears exactly where content will appear
- No separate "loading" section or modal
- Skeleton is inline, embedded in page layout

**Skeleton count:**
- Show realistic number of items (not 100 skeleton rows)
- For lists: 5-10 items suggests content without being overwhelming
- For single item (order detail): Show one skeleton card

**Skeleton variation:**
- Vary text skeleton widths (60-80% for final lines) for organic appearance
- Don't make all skeletons identical rectangles (too mechanical)
- Mimic natural content variation

**Dark mode shimmer:**
- Shimmer uses white luminosity (matches Acrylic)
- More subtle than light mode (lower opacity)
- Still visible under factory lighting on mobile devices

**Loading states hierarchy:**
1. <300ms: No loading indicator (instant feel)
2. 300ms-3s: Skeleton content (most common)
3. 3s-10s: Skeleton + optional progress message ("Loading large dataset...")
4. >10s: Error or timeout message replaces skeleton

**Avoid anti-patterns:**
- ❌ Blank dark screen (disorienting, no progress cue)
- ❌ Generic spinner on dark background (overused, provides no context)
- ❌ Skeleton that doesn't match actual content geometry (causes layout shift)
- ❌ Skeleton visible for <300ms (too fast, creates flicker)
- ❌ Skeleton without shimmer animation (looks like broken content)
- ❌ Fading between skeleton and content (creates jarring dual-content moment)
- ❌ Using light mode skeleton colors in dark mode (breaks visual continuity)

### Decision Matrix

**Question:** Should this loading state use skeleton?

| Scenario | Use Skeleton? | Rationale |
|----------|---------------|------------|
| Dashboard KPIs loading on initial page load | ✅ Yes | Known geometry, benefits from structure preview |
| Order list loading (5-100 rows) | ✅ Yes | Table structure is known, skeleton prevents blank screen |
| Order detail loading | ✅ Yes | Card layout is fixed, skeleton maintains layout |
| Inline form validation (<500ms) | ❌ No | Too fast for skeleton; use field-level feedback |
| Search results (<1s) | ⚠️ Maybe | Use skeleton if >500ms; spinner if <500ms |
| Modal content loading | ✅ Yes | Modal structure is known, skeleton fills modal body |
| Infinite scroll next page | ✅ Yes | 3-5 skeleton rows at scroll boundary |
| Tab switch with new data | ✅ Yes | Tab content structure is known |
| Image lazy loading | ✅ Yes | Image dimensions known, skeleton prevents jump |
| Generic async operation | ❌ No | Use spinner if structure is unknown |

---

## 📱 Platform-Specific Considerations

### Desktop (1440px)

**Dashboard skeleton:**
- 4 KPI cards in row (280px × 120px each, 16px gap)
- Funnel chart skeleton (approximate bar structure)
- Table skeleton: 10 rows of 48px height
- Shadow charcoal skeletons over matcha deep cards

**Order list skeleton:**
- Full-width table with 5 columns
- 10 skeleton rows (48px each, 8px gap)
- Column widths match actual table columns
- Rendered over matcha deep surface

**Order detail skeleton:**
- Header section: Title + metadata row
- Items section: 3 item rows
- Specifications section: 2-column layout
- Pricing section: Rows of label-value pairs
- Action bar: 2 buttons (primary + outline)

**Acrylic navigation skeleton:**
- Sidebar menu items loading: 8 skeleton rows in Acrylic sidebar
- Shimmer glow mimics Acrylic luminosity layer

### Mobile (390px, Factory Floor & QC Portal)

**Task list skeleton:**
- 5 task card skeletons (358px × variable height)
- Each card: Header + metadata + badge row + button
- 16px gap between cards
- Shadow charcoal skeletons over matcha deep cards

**QC checklist skeleton:**
- 8 checklist item skeletons
- Each item: Checkbox (24px circle) + label (80% width) + metadata (60% width)
- 12px gap between items

**Bottom sheet skeleton:**
- Sheet header: Title (70% width × 22px)
- Content: 3-5 action item rows (full-width × 56px each)
- Action bar: Full-width button (48px height)
- Rendered over Acrylic bottom sheet material

**Touch-friendly:**
- Skeleton row heights match mobile touch targets (48-56px)
- 8px minimum spacing between skeleton elements

**Factory lighting:**
- Shimmer glow visible under bright factory lights
- Shadow charcoal base provides sufficient contrast on dark screens

### Responsive Behavior

**Breakpoint adjustments:**
- Desktop: Multi-column layouts, 48px row heights
- Mobile: Single-column layouts, 56px row heights
- Skeleton structure changes with breakpoint (not just scaling)

**Example: Order list**
- Desktop: Table with 5 columns, 10 rows
- Mobile: Stacked cards, 5 cards

**Viewport adaptation:**
- Skeleton width adapts to container (use percentage widths)
- Skeleton height fixed (matches content line-height)

---

## 🏭 ERP-Specific Guidelines

### Domain Context

**CRM / Customers:**
- Customer list: Avatar circle + name line + metadata row per item
- Customer detail: Large avatar + contact block + address block + order history table

**Ordering:**
- Order list: Table skeleton with 5 columns (Order #, Customer, Date, Status, Amount)
- Order detail: Header + items table + specifications block + pricing block
- Order creation form: Multi-section skeleton matching form fieldsets

**Production:**
- Production timeline: 5 stage cards with header + progress bar + metadata
- Task list: Operator name + task description + progress + action button per row

**QC (Quality Control):**
- QC checklist: Checkbox + checkpoint label + metadata + result badge per item
- Defect log: Image thumbnail + description + severity badge + timestamp per row

**Billing:**
- Invoice list: Table skeleton similar to order list
- Invoice detail: Header + line items + payment history + balance summary

**Fulfillment:**
- Shipment list: Order # + customer + destination + status + tracking per row
- Packing checklist: Item name + qty + status per row

### Factory Floor Considerations (Mobile)

**Visibility:**
- Shimmer glow visible under bright factory lighting
- Shadow charcoal base color contrasts well on dark screens
- More subtle shimmer than light mode prevents glare

**Task urgency:**
- Show 5 skeleton cards maximum (operators need quick task access)
- Loading >3s shows "Loading tasks..." message above skeleton

**Glove-friendly:**
- Skeleton is non-interactive (no touch target requirements)
- When content loads, actual buttons meet 48px minimum touch target

### Owner/Admin Hub (Desktop)

**Dashboard:**
- 4 KPI card skeletons (revenue, orders, production, QC)
- Funnel skeleton (5 stage bars approximating chart)
- Recent orders table skeleton (5 rows)
- Alert list skeleton (3 alert cards)
- All rendered over matcha deep surface

**Data-heavy views:**
- Show 10 skeleton rows for tables (suggests content without overwhelming)
- Use high-fidelity skeletons matching exact column structure

**Form creation:**
- Multi-section skeleton for order/customer creation forms
- Skeleton appears when navigating to form page (not on field interaction)

**Acrylic chrome:**
- Topbar and sidebar use Acrylic material
- Menu items loading show shadow charcoal skeletons with shimmer glow

---

## 🔗 Related Components

**Spinner:**
- Spinner is generic circular loading indicator
- Skeleton provides structured placeholder matching content
- Use spinner when content structure is unknown; skeleton when known

**Progress Bar:**
- Progress bar shows determinate progress (0-100%)
- Skeleton shows indeterminate loading (unknown duration)
- Use progress bar for file uploads; skeleton for data fetching

**Empty State:**
- Empty state shown when NO data exists (intentional absence)
- Skeleton shown when data IS loading (temporary absence)
- When data loads and is empty, replace skeleton with empty state illustration

**Error State:**
- Error state shown when loading FAILS
- Skeleton shown while loading IN PROGRESS
- If loading exceeds timeout or errors, replace skeleton with error message

**Card:**
- Card is content container with border and shadow
- Card skeleton mimics card structure during load
- Skeleton shape matches card; real card replaces skeleton

**Table:**
- Table contains structured data in rows and columns
- Table skeleton shows row structure during load
- Skeleton rows have same column structure as actual table

**List:**
- List contains repeated items
- List skeleton shows 5-10 item placeholders
- Skeleton items mimic actual item structure

---

## 📊 Implementation Checklist

### Design Review
- [ ] Skeleton geometry exactly matches actual content dimensions
- [ ] Skeleton uses dark mode design tokens (`--skeleton-bg`, `--skeleton-shimmer`)
- [ ] Shimmer animation duration is 1.2s linear
- [ ] Shimmer gradient translates left to right across full skeleton width
- [ ] Shimmer uses subtle white luminosity (matches Acrylic luminosity layer)
- [ ] Text skeleton height matches typography line-height
- [ ] Avatar skeleton uses 50% radius (perfect circle)
- [ ] Card skeleton radius matches actual card radius (8px)
- [ ] Skeleton row count is realistic (5-10 for lists, not 100)
- [ ] Text skeleton widths vary naturally (60-80% for final lines)
- [ ] Skeleton appears inline where content will load (not separate section)
- [ ] Shadow charcoal base color provides sufficient contrast on all dark backgrounds

### Accessibility Review
- [ ] Skeleton container has `aria-busy="true"` during load
- [ ] Skeleton container has descriptive `aria-label` ("Loading order list")
- [ ] Individual skeleton shapes have `aria-hidden="true"`
- [ ] Completion announced via `aria-live="polite"` region
- [ ] `aria-busy` removed when content loads
- [ ] Skeleton is not in keyboard tab order
- [ ] Focus management tested (focus remains on trigger or moves to loaded content)
- [ ] Screen reader announces loading state clearly
- [ ] Shimmer animation disabled when `prefers-reduced-motion: reduce`
- [ ] Reduced-motion fallback uses subtle opacity pulse instead

### Animation Review
- [ ] Shimmer animation is smooth and continuous (no stuttering)
- [ ] Shimmer gradient width is 150px
- [ ] Shimmer translates from -150px to +100% container width
- [ ] Animation timing is linear (no easing)
- [ ] Animation loops infinitely until content loads
- [ ] Shimmer is more subtle than light mode (lower opacity white luminosity)
- [ ] Reduced-motion users see pulsing opacity (85% → 100% → 85% over 2s)
- [ ] No rapid flashing (seizure safety verified)
- [ ] Animation performs smoothly on low-end devices
- [ ] Shimmer visible under factory lighting on mobile

### Responsive Review
- [ ] Desktop skeleton shows appropriate structure for 1440px viewport
- [ ] Mobile skeleton shows appropriate structure for 390px viewport
- [ ] Skeleton structure changes at breakpoint (not just scaling)
- [ ] Skeleton row heights: 48px (desktop), 56px (mobile)
- [ ] Skeleton adapts to container width (percentage or flex)
- [ ] Multi-column desktop layouts become single-column on mobile

### Content Review
- [ ] Skeleton is only shown if loading exceeds 300ms
- [ ] Skeleton is replaced with error if loading exceeds 10s
- [ ] Skeleton row count is 5-10 for lists (realistic, not overwhelming)
- [ ] Skeleton fidelity matches content importance (high for dashboard, medium for lists)
- [ ] Skeleton is replaced instantly when content loads (no fade transition)
- [ ] No layout shift when skeleton is replaced with actual content

### Code Review
- [ ] Skeleton uses dark mode design token custom properties, not hardcoded hex
- [ ] Shimmer animation uses CSS transform (GPU-accelerated)
- [ ] Skeleton elements are semantic-free divs (not fake content)
- [ ] Loading state management prevents race conditions (old skeleton lingering after content loads)
- [ ] Skeleton CSS is shared/reusable across similar components
- [ ] Dark mode tokens are distinct from light mode (not same gray)
- [ ] Shimmer luminosity matches Acrylic material luminosity layer

### Performance Review
- [ ] Shimmer animation uses `transform` (not `left` or `margin`)
- [ ] Skeleton DOM is minimal (not hundreds of nested divs)
- [ ] Skeleton CSS is lightweight (<5KB for all variants)
- [ ] Skeleton renders quickly (<100ms to paint)
- [ ] No excessive repaints during shimmer animation
- [ ] Reduced-motion fallback is less CPU-intensive than shimmer

### Factory Floor Review (Mobile)
- [ ] Skeleton visible under bright factory lighting
- [ ] Loading >3s shows supplementary "Loading..." text
- [ ] Skeleton row count limited to 5 (operators need quick access)
- [ ] Touch target spacing maintained when content loads (8px minimum)
- [ ] Shimmer glow visible but not glaring under bright lights

### Dark Mode Specific
- [ ] Skeleton uses shadow charcoal base, not light gray
- [ ] Shimmer uses white luminosity, not colored gradient
- [ ] Shimmer is more subtle than light mode (lower opacity)
- [ ] Skeleton visible on matcha deep surface and matcha night canvas
- [ ] Skeleton visible over Acrylic material (sidebar, topbar, bottom sheets)
- [ ] No jarring contrast with dark UI (skeleton blends naturally)

### Cross-Browser Testing
- [ ] Shimmer animation renders in Chrome, Firefox, Safari, Edge
- [ ] Gradient position interpolates smoothly (no jumps)
- [ ] Skeleton dimensions consistent across browsers
- [ ] Reduced-motion fallback works in all browsers
- [ ] No sub-pixel rendering issues causing skeleton jitter
- [ ] Dark mode colors render correctly (no color shift or banding)

---

*Theme: Matcha Primary 🍵 Dark Mode | Framework-Agnostic Specification | Aligned with SewERP Design System v2.0 (Fluent Acrylic) | Last updated: December 2026*