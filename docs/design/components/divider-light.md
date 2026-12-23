# Divider > Visual separator for logical content sections

## 🎯 Purpose & Usage

Divider is a visual separator component that divides content into logical sections or groups. In SewERP (garment factory ERP system), dividers separate menu groups in the sidebar, sections within forms, items in lists, or panels in complex layouts.

Dividers provide subtle visual rhythm and hierarchy without adding cognitive load. They guide the eye through grouped information, making dense interfaces more scannable and organized.

**Core use cases:**
- Sidebar menu: Separate domain groups (CRM / Ordering / Production / QC)
- Forms: Divide multi-section forms (Customer Info / Specifications / Pricing)
- Lists: Separate item groups or categories
- Layouts: Delineate content panels or regions
- Toolbars: Separate action groups visually

**When to use:**
- Content has clear logical groupings that benefit from visual separation
- White space alone is insufficient to convey section boundaries
- Need subtle rhythm without heavy visual weight

**When not to use:**
- Between every list item (creates visual noise)
- When borders or cards already provide separation
- In dense data tables (use row styling instead)
- As decorative element without semantic purpose

---

## 🎨 Visual Properties

### Variants

**Horizontal Divider (Default)**
- Full-width line spanning container
- 1px height
- Subtle stroke color
- 12px vertical margin (default)

**Horizontal with Label**
- Centered text with lines on both sides
- Caption 1 typography (12px, 400 weight)
- Uppercase with letterspacing
- 12px gap between text and lines

**Vertical Divider**
- 1px width, 24px height
- Used in horizontal layouts (toolbars, button groups)
- 12px horizontal margin

**Strong Divider**
- Same geometry as default
- Stronger stroke color for higher contrast
- Used when default divider is too subtle

### Sizes

**Desktop:**
- Thickness: 1px (invariant)
- Margin vertical: 12px (default), 8px (compact), 16px (spacious)
- Vertical height: 24px (standard)
- Label gap: 12px

**Mobile:**
- Thickness: 1px (invariant)
- Margin vertical: 16px (default), 12px (compact)
- Vertical height: 24px
- Label gap: 12px

### Design Tokens (Light Mode)

**Stroke:**
- `--divider-stroke`: Sakura mist `#E5E5E5` — Subtle default stroke
- `--divider-stroke-strong`: Ash stone `#D1D1D1` — Stronger contrast stroke

**Label:**
- `--divider-text`: Charcoal soft `#6B6B6B` — Label text color

**Typography:**
- `--font-family-ui`: Plus Jakarta Sans fallback chain
- Font size: 12px (Caption 1)
- Font weight: 400 (Regular)
- Line height: 16px
- Text transform: uppercase
- Letter spacing: +0.04em

**Spacing:**
- `--spacing-12`: 12px — Default margin and label gap
- `--spacing-8`: 8px — Compact margin
- `--spacing-16`: 16px — Spacious margin

**Surface context:**
- `--color-bg-surface`: Pearl white `#FFFFFF` — Surface background
- `--color-bg-canvas`: Ash mist `#F3F3F3` — Canvas background

---

## 🔄 States & Behaviors

### 1. Default (Horizontal)
**Visual description:**
- Thin sakura mist line spanning full container width
- 1px height
- 12px margin top and bottom
- No background, pure stroke

**Token mapping:**
- Stroke: `--divider-stroke`
- Margin: `--spacing-12` vertical

**Interaction:** None (static visual element)

---

### 2. With Label (Centered)
**Visual description:**
- Uppercase caption text centered
- Charcoal soft color
- Lines extend from both sides of text to container edges
- 12px gap between text and lines
- Equal flex distribution on both sides

**Token mapping:**
- Text color: `--divider-text`
- Stroke: `--divider-stroke`
- Gap: `--spacing-12`
- Typography: Caption 1 uppercase

**Text content:** Short section labels (e.g., "SPECIFICATIONS", "TIMELINE", "QC CHECKPOINTS")

---

### 3. With Label (Start-Aligned)
**Visual description:**
- Label positioned at start (left in LTR)
- Line extends from end of text to container edge
- No line before text
- 12px gap after text

**Use case:** Section headers with left-aligned hierarchy

---

### 4. With Label (End-Aligned)
**Visual description:**
- Label positioned at end (right in LTR)
- Line extends from container start to text
- No line after text
- 12px gap before text

**Use case:** Rare; primarily for RTL languages or specialized layouts

---

### 5. Vertical Divider
**Visual description:**
- 1px wide, 24px tall line
- Sakura mist stroke
- 12px margin left and right (in horizontal layout)
- Vertically centered within container

**Token mapping:**
- Stroke: `--divider-stroke`
- Width: 1px
- Height: 24px
- Margin: `--spacing-12` horizontal

**Use case:** Separating toolbar actions, button groups, inline metadata

---

### 6. Strong Variant
**Visual description:**
- Identical geometry to default
- Ash stone stroke (higher contrast)
- Used when default stroke is too subtle against canvas

**Token mapping:**
- Stroke: `--divider-stroke-strong`

**Use case:** High-density layouts, over canvas background, strong section breaks

---

### 7. Compact Spacing
**Visual description:**
- Same 1px stroke
- Reduced vertical margin: 8px (desktop) or 12px (mobile)
- Tighter visual rhythm

**Use case:** Dense lists, compact forms, table headers

---

### 8. Spacious Spacing
**Visual description:**
- Same 1px stroke
- Increased vertical margin: 16px (desktop/mobile)
- More breathing room

**Use case:** Prominent section breaks, long-form content, marketing pages

---

### 9. Over Canvas Background
**Visual description:**
- Divider rendered over ash mist canvas background
- May need strong variant for sufficient contrast
- Same stroke color, background provides context

**Token mapping:**
- Background: `--color-bg-canvas`
- Stroke: `--divider-stroke` or `--divider-stroke-strong`

---

### 10. Over Surface Background
**Visual description:**
- Divider rendered over pearl white surface
- Default subtle stroke is sufficient
- Clearest contrast

**Token mapping:**
- Background: `--color-bg-surface`
- Stroke: `--divider-stroke`

---

## 📐 Layout & Spacing

### Container Behavior
- Divider inherits container width for horizontal orientation
- Divider height is fixed at 24px for vertical orientation
- No intrinsic minimum width; adapts to parent

### Spacing Rules

**Vertical spacing (horizontal divider):**
- Default: 12px margin top and bottom
- Compact: 8px margin (desktop dense layouts)
- Spacious: 16px margin (long-form content)
- Mobile default: 16px margin for touch-friendly spacing

**Horizontal spacing (vertical divider):**
- Default: 12px margin left and right
- Compact: 8px margin in tight toolbars
- Always centered vertically within container

**Label spacing:**
- 12px gap between label text and line segments
- Label itself has no padding; gap is structural

### Alignment

**Horizontal divider:**
- Always full width of container
- No left/right inset unless explicitly constrained by parent

**Vertical divider:**
- Always vertically centered in container
- Height fixed at 24px regardless of container height

**Label alignment:**
- Center: Equal flex on both sides (most common)
- Start: Line only on right/end side
- End: Line only on left/start side

### Relationship to Siblings

**Between list items:**
- Divider sits between sibling items, not inside them
- Each item has no bottom border; divider is separate element

**Within forms:**
- Divider separates fieldset groups
- Positioned outside fieldset boundaries

**In sidebars:**
- Divider spans full sidebar width (240px)
- Separates menu item groups

---

## ♿ Accessibility Requirements

### ARIA Attributes

**Decorative divider (default):**
- `role="presentation"` or `role="separator"` with `aria-hidden="true"`
- No keyboard focus
- Not announced by screen readers

**Semantic divider (with label):**
- `role="separator"`
- `aria-label` matching visible label text
- Not focusable, but announced in document structure

**Focusable separator (rare):**
- `role="separator"`
- `tabindex="0"` only if resizable/interactive
- Not applicable to SewERP static dividers

### Semantic HTML

**Preferred structure:**
- `<hr>` element for horizontal rule (native semantic separator)
- Apply visual styling via design tokens
- Browsers understand `<hr>` as thematic break

**Label implementation:**
- Use `<span>` or `<div>` with appropriate text
- Text should be actual DOM content, not pseudo-element
- Ensures text is selectable and readable by assistive tech

### Keyboard Navigation

**Standard divider:**
- Not focusable
- Not in tab order
- Purely visual

**Resizable divider (future):**
- `tabindex="0"` to make focusable
- Arrow keys to resize adjacent panels
- Not implemented in current SewERP scope

### Screen Reader Behavior

**Decorative divider:**
- Skipped entirely with `role="presentation"`
- Does not interrupt reading flow

**Labeled divider:**
- Announced as "separator" with label text
- Provides semantic structure cue
- Example: "Specifications, separator"

**Visual-only separation:**
- If divider is purely cosmetic, use `aria-hidden="true"`
- If it conveys semantic section change, leave accessible

### Contrast Requirements

**Divider stroke vs. background:**
- Sakura mist `#E5E5E5` on pearl white `#FFFFFF`: ~1.2:1 (intentionally subtle)
- Ash stone `#D1D1D1` on pearl white: ~1.5:1 (subtle but visible)
- Not required to meet WCAG 3:1 for non-text content (purely decorative)
- If divider is semantically important, ensure label text meets 4.5:1 contrast

**Label text:**
- Charcoal soft `#6B6B6B` on pearl white `#FFFFFF`: ~5.8:1 ✅ WCAG AA
- Charcoal soft on ash mist `#F3F3F3`: ~5.3:1 ✅ WCAG AA

---

## 🎯 Usage Rules

### Mandatory Rules

1. **Thickness invariant:** Divider stroke is always 1px. Never increase thickness for emphasis.

2. **No decorative overuse:** Dividers are functional separators, not decorative flourishes. Limit to meaningful section breaks.

3. **Label text uppercase:** When divider has label, text must be uppercase Caption 1 with +0.04em letterspacing.

4. **Semantic HTML:** Use `<hr>` element when divider represents thematic break in content.

5. **Full-width span:** Horizontal dividers span full container width unless layout grid constrains them.

6. **Vertical height fixed:** Vertical dividers are always 24px tall, regardless of container height.

7. **No stroke on label text:** Label text has no border or underline; lines are separate structural elements.

8. **Margin consistency:** Use design token spacing values (`--spacing-8`, `--spacing-12`, `--spacing-16`). No arbitrary pixel values.

### Best Practices

**When to use horizontal vs. vertical:**
- Horizontal: Stacked content, vertical flow, section breaks
- Vertical: Horizontal layouts, toolbars, inline metadata separators

**When to add label:**
- Section has explicit name that aids comprehension
- Label is short (1-3 words)
- Multiple similar sections need differentiation

**When to omit label:**
- Section boundary is obvious from surrounding content
- Label would be redundant with adjacent heading
- Dense layouts where label adds clutter

**Spacing selection:**
- Compact (8px/12px): High-density lists, table sections, compact forms
- Default (12px/16px): Standard content separation, general use
- Spacious (16px): Strong section breaks, long-form content, marketing pages

**Stroke strength:**
- Default subtle: Over white surfaces, low visual weight desired
- Strong: Over canvas background, need higher contrast, important section breaks

**Avoid anti-patterns:**
- ❌ Divider between every list item (use row styling instead)
- ❌ Multiple dividers with no content between them
- ❌ Dividers inside components that already have borders (cards, panels)
- ❌ Decorative dividers with no semantic meaning
- ❌ Colored or gradient dividers (not in SewERP design language)

### Decision Matrix

**Question:** Should this content have a divider?

| Scenario | Use Divider? | Rationale |
|----------|--------------|------------|
| Sidebar menu groups (CRM / Orders / Production) | ✅ Yes | Clear domain separation aids navigation |
| Form fieldset boundaries | ✅ Yes | Logical grouping of related fields |
| Every row in a data table | ❌ No | Creates visual noise; use row styling |
| Inside a bordered card | ❌ No | Card border already provides separation |
| Toolbar action groups | ✅ Yes (vertical) | Visually group related actions |
| Between card components | ❌ No | White space and card edges sufficient |
| Long-form article sections | ✅ Yes | Thematic breaks benefit from visual cue |
| Button group within toolbar | ⚠️ Maybe | Use if actions are semantically distinct groups |

**Question:** Should divider have a label?

| Scenario | Add Label? | Rationale |
|----------|------------|------------|
| Form section with adjacent `<h3>` heading | ❌ No | Heading already provides label; divider is redundant |
| Multiple similar sections (e.g., "Phase 1", "Phase 2") | ✅ Yes | Label differentiates otherwise identical sections |
| Sidebar menu group | ⚠️ Maybe | Useful if groups aren't obvious from icon alone |
| Anonymous section break in list | ❌ No | Divider is structural, not semantic |

---

## 📱 Platform-Specific Considerations

### Desktop (1440px)

**Default behavior:**
- Horizontal dividers span full container width
- 12px vertical margin for standard rhythm
- Vertical dividers in toolbars: 24px height, 12px horizontal margin

**Sidebar dividers (240px wide):**
- Span full 240px sidebar width
- Separate menu groups (CRM / Ordering / Production / QC / Fulfillment)
- 12px vertical margin between groups
- No label (groups distinguished by icons and text)

**Form section dividers:**
- Span form column width (typically 600-800px)
- 16px vertical margin for spacious section breaks
- Optional centered label for explicit section names

**Data table dividers:**
- Rare; prefer row styling over dividers between rows
- May use divider between table header and body (1px, full width)
- Strong variant for higher contrast

### Mobile (390px, Factory Floor & QC Portal)

**Default behavior:**
- 16px vertical margin (larger than desktop for touch spacing)
- Full-width span (390px)
- Vertical dividers less common (mobile layouts are mostly vertical)

**Bottom sheet dividers:**
- Separate action groups within bottom sheet
- 16px vertical margin
- Strong variant over Acrylic surfaces

**List dividers (task lists, QC checklists):**
- Between major item groups, not individual items
- 16px vertical margin
- Subtle stroke to avoid overwhelming dense lists

**Form dividers:**
- Separate multi-step form sections
- 16px vertical margin
- Optional label for step identification ("STEP 1", "STEP 2")

**Touch target consideration:**
- Dividers are non-interactive; no touch target requirements
- Ensure dividers don't reduce spacing between interactive elements below 8px minimum

### Responsive Behavior

**Breakpoint adjustments:**
- Desktop (≥1024px): 12px default vertical margin
- Mobile (<1024px): 16px default vertical margin
- Stroke thickness remains 1px at all breakpoints

**Container adaptation:**
- Horizontal divider always fills container width
- No fixed pixel widths; use percentage or flex basis
- Vertical divider height remains 24px regardless of viewport

**Label visibility:**
- Labels remain visible at all breakpoints
- Text does not wrap; keep labels short (1-3 words)
- If label is too long for narrow mobile, truncate or remove label

---

## 🏭 ERP-Specific Guidelines

### Domain Context

**CRM / Customers:**
- Dividers between customer info sections (Contact / Address / History)
- Subtle stroke; customer data is high-density

**Ordering:**
- Dividers between order detail sections (Items / Specifications / Pricing)
- Labeled dividers for multi-stage order forms
- Matcha domain color applies to accent, not divider itself (dividers are always neutral)

**Production:**
- Dividers between production stages in timeline views
- Vertical dividers in operator taskboard toolbars
- Compact spacing for high-density factory floor displays

**QC (Quality Control):**
- Dividers between QC checkpoint groups
- Labeled dividers for inspection phases ("CUTTING", "SEWING", "FINISHING")
- Strong variant for visibility under factory lighting

**Billing:**
- Dividers between invoice sections (Items / Payments / Balance)
- Divider before "Total" row in pricing tables (strong variant)

**Fulfillment:**
- Dividers between packing stages in shipping workflow
- Vertical dividers between shipment metadata fields

### Factory Floor Considerations (Mobile)

**Visibility:**
- Prefer strong variant (`--divider-stroke-strong`) for better visibility under bright factory lighting
- Ensure label text meets WCAG AAA contrast (7:1) when possible

**Spacing:**
- Use 16px vertical margin to prevent accidental taps on adjacent interactive elements
- Dividers help operators scan dense task lists quickly

**Glove-friendly:**
- Dividers are non-interactive; no touch target requirements
- Ensure dividers don't reduce spacing between buttons below 8px

### Owner/Admin Hub (Desktop)

**Dashboard dividers:**
- Between KPI card groups (rare; cards provide own separation)
- Between dashboard sections (Funnel / Recent Orders / Alerts)

**Data table dividers:**
- Rarely used; prefer row hover states
- May use strong divider between table header and body

**Form dividers:**
- Separate complex multi-section forms (Order creation, User management)
- Use labeled dividers for explicit section names

---

## 🔗 Related Components

**Card:**
- Cards provide stronger visual separation with borders, shadows, and backgrounds
- Use cards instead of dividers when content groups need stronger delineation
- Dividers are more subtle; cards are more prominent

**Tabs:**
- Tabs organize content into switchable panels
- Dividers organize content within a single continuous scroll
- Tabs are interactive navigation; dividers are static visual rhythm

**Accordion:**
- Accordions collapse/expand sections interactively
- Dividers provide static visual separation
- Use accordion when content is optional/progressive; dividers when all content is visible

**Breadcrumb:**
- Breadcrumbs show hierarchical navigation path
- Breadcrumbs use chevron separators between items
- Dividers use lines; breadcrumbs use inline chevrons

**List:**
- Lists contain repeated items (orders, tasks, customers)
- Dividers separate item groups within lists
- Avoid dividers between every item; use row styling instead

**Fieldset:**
- Fieldsets group related form fields semantically
- Dividers visually separate fieldsets from each other
- Fieldset has legend; divider has optional label

**Toolbar:**
- Toolbars contain action buttons and controls
- Vertical dividers separate action groups within toolbar
- Toolbar provides container; divider provides separation

---

## 📊 Implementation Checklist

### Design Review
- [ ] Divider has clear semantic purpose (not purely decorative)
- [ ] Divider uses correct orientation (horizontal for vertical flow, vertical for horizontal layout)
- [ ] Stroke thickness is exactly 1px (invariant)
- [ ] Stroke color uses design token (`--divider-stroke` or `--divider-stroke-strong`)
- [ ] Vertical spacing uses token values (8px / 12px / 16px)
- [ ] Horizontal divider spans full container width
- [ ] Vertical divider height is exactly 24px
- [ ] Label (if present) is uppercase Caption 1 with +0.04em letterspacing
- [ ] Label gap is 12px on both sides (centered) or one side (aligned)
- [ ] Divider does not reduce spacing between interactive elements below 8px minimum

### Accessibility Review
- [ ] Decorative divider has `role="presentation"` or `aria-hidden="true"`
- [ ] Semantic divider uses `<hr>` element or `role="separator"`
- [ ] Labeled divider has `aria-label` matching visible text
- [ ] Divider is not in keyboard tab order (unless resizable, not applicable to SewERP)
- [ ] Label text (if present) meets WCAG AA contrast (4.5:1 minimum)
- [ ] Screen reader testing confirms divider is skipped (decorative) or announced correctly (semantic)

### Responsive Review
- [ ] Desktop: 12px default vertical margin
- [ ] Mobile: 16px default vertical margin
- [ ] Horizontal divider adapts to container width at all breakpoints
- [ ] Vertical divider height remains 24px at all breakpoints
- [ ] Label text does not wrap (truncate or remove if too long for mobile)

### Content Review
- [ ] Divider is not used between every list item (creates visual noise)
- [ ] Divider is not inside components that already have borders (cards, panels)
- [ ] Divider label (if present) is short and meaningful (1-3 words)
- [ ] Multiple dividers are not stacked with no content between them
- [ ] Divider adds value; removing it would degrade content hierarchy

### Code Review
- [ ] Divider uses semantic `<hr>` element when representing thematic break
- [ ] Styling uses design token custom properties, not hardcoded hex values
- [ ] No inline styles; all styling via design token classes or props
- [ ] Divider renders correctly over both surface (`#FFFFFF`) and canvas (`#F3F3F3`) backgrounds
- [ ] Label text is DOM content, not CSS pseudo-element (for accessibility)

### Factory Floor Review (Mobile)
- [ ] Strong variant used if default divider is too subtle under factory lighting
- [ ] Label text meets WCAG AAA contrast (7:1) when possible
- [ ] Dividers help operators scan task lists quickly
- [ ] Dividers do not reduce spacing between touch targets below 8px minimum

### Cross-Browser Testing
- [ ] Divider renders at exactly 1px in Chrome, Firefox, Safari, Edge
- [ ] Label centering is consistent across browsers
- [ ] Vertical divider centers correctly in flex/grid containers
- [ ] `<hr>` element styling is normalized (default margin/border removed)

---

*Theme: Matcha Primary 🍵 Light Mode | Framework-Agnostic Specification | Aligned with SewERP Design System v2.0 (Fluent Acrylic) | Last updated: December 2026*