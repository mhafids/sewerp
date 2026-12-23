# Accordion > Collapsible content sections for progressive disclosure

## 🎯 Purpose & Usage

Accordion is a vertically stacked navigation component that allows users to show and hide sections of related content. In SewERP (garment factory ERP system), accordions organize complex information hierarchies like order specifications, production stage details, QC checkpoint groups, payment history timelines, and multi-section forms.

Accordions enable progressive disclosure: showing high-level overview while hiding detailed content until needed. This reduces cognitive load and scrolling in information-dense interfaces.

**Core use cases:**
- Order detail specifications: Fabric details / Size matrix / Design attachments / Special instructions
- Production timeline: Expandable stage cards with operator logs and progress details
- QC checklist groups: Cutting checks / Sewing checks / Finishing checks / Packaging checks
- Customer order history: Expandable rows showing line items and payment details
- Multi-section forms: Collapsible fieldset groups for progressive form completion
- FAQ sections: Question headers with expandable answer content

**When to use:**
- Content has clear hierarchical sections (parent overview + child details)
- Screen space is limited; showing all content would require excessive scrolling
- Users need quick overview with option to drill into specifics
- Multiple related sections where only one or few need focus at a time

**When not to use:**
- All content is equally important (use tabs or separate pages instead)
- Only 2-3 short sections (just show all content expanded)
- Content must be scannable at once (use regular stacked sections)
- Frequent comparison between sections needed (expandable hides context)

---

## 🎨 Visual Properties

### Variants

**Single-Expand Mode (Accordion)**
- Only one panel can be open at a time
- Opening new panel automatically closes previous
- Used when sections are mutually exclusive or screen space is very limited

**Multi-Expand Mode (Independent)**
- Multiple panels can be open simultaneously
- Each panel toggles independently
- Used when users need to compare content across sections

**Bordered Variant**
- 1px border around entire accordion container
- Borders between items
- More defined structure for dense content

**Borderless Variant**
- No outer container border
- Subtle divider lines between items only
- Lighter visual weight for clean layouts

### Sizes

**Desktop:**
- Header height: 44px (collapsed), 48px (with subtitle)
- Icon size: 20px (chevron)
- Padding: 16px horizontal, 12px vertical
- Content padding: 16px all sides
- Gap between items: 0 (borders separate) or 8px (borderless)

**Mobile:**
- Header height: 56px (larger touch target)
- Icon size: 24px
- Padding: 16px horizontal, 16px vertical
- Content padding: 16px all sides
- Gap between items: 0 (borders) or 12px (borderless)

### Design Tokens (Light Mode)

**Container:**
- `--accordion-bg`: Pearl white `#FFFFFF` — Surface background
- `--accordion-border`: Sakura mist `#E5E5E5` — Border color
- `--accordion-radius`: 8px — Container radius

**Header:**
- `--accordion-header-bg`: Pearl white `#FFFFFF` — Default header background
- `--accordion-header-bg-hover`: Ghost whisper `rgba(0, 0, 0, 0.037)` — Hover overlay
- `--accordion-header-bg-pressed`: Ghost touch `rgba(0, 0, 0, 0.07)` — Pressed overlay
- `--accordion-header-bg-expanded`: Ash whisper `#F9F9F9` — Expanded state background

**Text:**
- `--accordion-text-heading`: Obsidian `#1A1A1A` — Heading text
- `--accordion-text-content`: Charcoal medium `#5C5C5C` — Body content text
- `--accordion-text-disabled`: Ash soft `#BDBDBD` — Disabled text

**Icon:**
- `--accordion-icon`: Charcoal medium `#5C5C5C` — Chevron default
- `--accordion-icon-expanded`: Matcha vibrant `#3F7D58` — Chevron when expanded

**Focus ring:**
- `--accordion-focus-ring`: Matcha vibrant `#3F7D58` — Focus outline
- `--accordion-focus-ring-width`: 2px
- `--accordion-focus-offset`: 2px

**Typography:**
- `--font-family-ui`: Plus Jakarta Sans fallback chain
- Header: 14px / 600 / 20px line-height (Body 1 Strong)
- Content: 14px / 400 / 20px line-height (Body 1)
- Subtitle: 12px / 400 / 16px line-height (Caption 1)

**Spacing:**
- `--spacing-12`: 12px — Vertical header padding
- `--spacing-16`: 16px — Horizontal padding, content padding
- `--spacing-8`: 8px — Icon-to-text gap

**Animation:**
- `--accordion-transition-duration`: 200ms — Expand/collapse animation
- `--accordion-transition-easing`: cubic-bezier(0.33, 0, 0.67, 1) — Fluent easing

---

## 🔄 States & Behaviors

### 1. Accordion Item - Collapsed (Default)
**Visual description:**
- Pearl white header with obsidian text
- Chevron icon pointing right (90° from down)
- 44px header height on desktop, 56px on mobile
- Subtle sakura mist bottom border separating from next item
- Content panel height: 0 (hidden, not rendered or display:none)

**Token mapping:**
- Background: `--accordion-header-bg`
- Text: `--accordion-text-heading`
- Icon: `--accordion-icon` (chevron right)
- Border: `--accordion-border`

**Interaction:** Clickable header; entire header area is interactive

---

### 2. Accordion Item - Hover (Collapsed)
**Visual description:**
- Ghost whisper overlay appears over header
- Cursor changes to pointer
- Chevron icon remains right-pointing
- Slight visual lift indicating interactivity

**Token mapping:**
- Background: `--accordion-header-bg-hover` layered over base
- Text: `--accordion-text-heading`
- Icon: `--accordion-icon`

**Transition:** 150ms ease for smooth hover feedback

---

### 3. Accordion Item - Pressed (Collapsed)
**Visual description:**
- Ghost touch overlay (darker than hover)
- Chevron icon briefly scales down (0.95)
- Provides tactile feedback before expansion begins

**Token mapping:**
- Background: `--accordion-header-bg-pressed`
- Transform: scale(0.98) on header (subtle press effect)

**Duration:** 100ms, then transitions to expanded state

---

### 4. Accordion Item - Expanded
**Visual description:**
- Ash whisper background on header (differentiated from collapsed)
- Chevron rotated 90° clockwise, now pointing down
- Content panel height animates from 0 to auto (actual content height)
- 16px padding around content
- Content fades in with opacity transition (0 → 1)

**Token mapping:**
- Header background: `--accordion-header-bg-expanded`
- Icon: `--accordion-icon-expanded` (matcha accent)
- Icon rotation: 90° transform
- Content background: `--accordion-bg`
- Content text: `--accordion-text-content`

**Animation:**
- Height: 200ms cubic-bezier easing
- Rotation: 200ms synchronized with height
- Opacity: 150ms (delayed 50ms for smooth reveal)

---

### 5. Accordion Item - Expanded Hover
**Visual description:**
- Ash whisper background remains (expanded state)
- Ghost whisper hover overlay appears
- Chevron down icon color remains matcha accent
- Indicates header is still interactive (can collapse)

**Token mapping:**
- Background: `--accordion-header-bg-expanded` + `--accordion-header-bg-hover`
- Icon: `--accordion-icon-expanded`

---

### 6. Accordion Item - Focus (Keyboard)
**Visual description:**
- Matcha vibrant focus ring (2px) with 2px offset
- Appears on keyboard Tab navigation
- Ring follows header shape (8px radius if first/last item)
- Focus visible regardless of collapsed/expanded state

**Token mapping:**
- Outline: `--accordion-focus-ring`
- Outline width: `--accordion-focus-ring-width`
- Outline offset: `--accordion-focus-offset`

**Keyboard trigger:** Enter or Space to toggle expansion

---

### 7. Accordion Item - Disabled
**Visual description:**
- Header background remains pearl white but cursor is not-allowed
- Heading text color changes to ash soft (low contrast)
- Chevron icon grayed out to ash soft
- No hover or pressed states
- Content cannot be expanded

**Token mapping:**
- Text: `--accordion-text-disabled`
- Icon: `--accordion-text-disabled`
- Cursor: not-allowed
- Opacity: 0.6 (optional for stronger disabled cue)

**Use case:** Section unavailable due to incomplete prerequisite (e.g., "Payment History" disabled until first payment recorded)

---

### 8. Accordion Item - Collapsing Animation
**Visual description:**
- Content fades out first (opacity 1 → 0 over 100ms)
- Height animates from current content height to 0 (200ms)
- Chevron rotates from down (expanded) to right (collapsed) simultaneously
- Header background transitions from ash whisper to pearl white

**Token mapping:**
- Same tokens as collapsed, animated in reverse

**Timing:** Total 200ms; opacity completes before height finishes for smooth exit

---

### 9. Accordion with Subtitle (Two-Line Header)
**Visual description:**
- Header height increases to 48px (desktop) or 60px (mobile)
- Main heading: Body 1 Strong (14px/600)
- Subtitle below: Caption 1 (12px/400) in charcoal medium color
- Chevron vertically centered relative to full header height
- Subtitle provides context (e.g., "3 items" or "Last updated 2h ago")

**Token mapping:**
- Heading: `--accordion-text-heading`
- Subtitle: `--accordion-text-content`
- Icon: Vertically centered

**Use case:** Order sections showing item count, QC checkpoints showing pass/fail summary

---

### 10. Accordion with Leading Icon
**Visual description:**
- Optional icon to left of heading text (e.g., domain icon)
- Icon size: 20px, colored to match domain (matcha for ordering, sakura for QC)
- 8px gap between icon and heading text
- Icon and text vertically centered
- Chevron remains on far right

**Token mapping:**
- Icon color: Domain-specific accent (e.g., `--color-domain-ordering`)
- Spacing: `--spacing-8` between icon and text

**Use case:** Multi-domain forms where each section represents different module

---

### 11. Accordion Single-Expand Mode
**Visual description:**
- Same visual appearance as multi-expand
- Behavioral difference: opening one item auto-closes others
- Previous expanded item collapses with animation before new opens
- Sequential animation: collapse completes, then expansion begins

**Token mapping:**
- Same as standard accordion

**Interaction:** Only one content panel visible at any time

**Use case:** Wizard-style forms, mutually exclusive options, constrained mobile space

---

### 12. Borderless Accordion Variant
**Visual description:**
- No outer container border
- Each item separated by thin divider (1px sakura mist)
- 8px vertical gap between items (instead of touching borders)
- Lighter visual weight
- Header has 8px radius on all corners when focused

**Token mapping:**
- No container border
- Divider: `--accordion-border`
- Item gap: `--spacing-8`

**Use case:** Cleaner layouts, FAQ sections, less formal content

---

## 📐 Layout & Spacing

### Container Behavior
- Accordion container is full-width by default
- Can be constrained by parent grid/flex layout
- Items stack vertically with no gaps (bordered) or 8px gaps (borderless)

### Spacing Rules

**Header padding:**
- Desktop: 12px vertical, 16px horizontal
- Mobile: 16px vertical, 16px horizontal

**Content padding:**
- All sides: 16px
- Keeps content inset from edges for readability

**Icon placement:**
- Chevron: 16px from right edge, vertically centered
- Leading icon (optional): 16px from left edge, 8px gap to text

**Gaps:**
- Between items (borderless): 8px (desktop), 12px (mobile)
- Between items (bordered): 0 (borders touch)

### Alignment

**Header content:**
- Text: Left-aligned
- Chevron: Right-aligned, vertically centered
- Leading icon (if present): Left of text, vertically centered

**Body content:**
- Left-aligned with 16px padding
- Respects parent container max-width

### Relationship to Siblings

**Stacking:**
- Items stack vertically in source order
- No horizontal layout variants (vertical only)

**Nesting:**
- Accordions can nest within accordion content (use sparingly)
- Nested accordions have same styling; avoid >2 levels of nesting

---

## ♿ Accessibility Requirements

### ARIA Attributes

**Accordion container:**
- No specific role (native semantics via headings sufficient)

**Accordion item header (button):**
- `role="button"` (native `<button>` element preferred)
- `aria-expanded="false"` (collapsed) or `"true"` (expanded)
- `aria-controls="{content-panel-id}"` — Links to controlled content panel
- `aria-disabled="true"` if item is disabled

**Accordion content panel:**
- `id="{content-panel-id}"` — Matches `aria-controls`
- `role="region"` — Identifies expandable region
- `aria-labelledby="{header-id}"` — References header button
- `hidden` attribute when collapsed (not just `display:none` via CSS)

**Heading wrapper:**
- Use semantic heading level (`<h2>`, `<h3>`, etc.) based on page hierarchy
- Heading wraps button, not vice versa
- Maintains document outline for screen readers

### Semantic HTML Structure

**Recommended pattern:**
```
Container (div)
  Item (div)
    Heading (h2/h3/h4)
      Button (button, aria-expanded, aria-controls)
        Heading text
        Chevron icon (aria-hidden)
    Content panel (div, role="region", aria-labelledby, hidden when collapsed)
      Actual content
```

### Keyboard Navigation

**Tab navigation:**
- Tab: Move focus to next accordion header button
- Shift+Tab: Move focus to previous header button
- Focus indicator (ring) clearly visible

**Activation:**
- Enter or Space: Toggle expansion of focused item
- No other keyboard shortcuts required

**Single-expand mode:**
- Opening one item closes others automatically
- Focus remains on activated button

**Multi-expand mode:**
- Each item toggles independently
- Focus remains on activated button

### Screen Reader Behavior

**Collapsed state:**
- Screen reader announces: "[Heading text], button, collapsed"
- Conveys both the content label and interaction affordance

**Expanded state:**
- Screen reader announces: "[Heading text], button, expanded"
- When expanded, content panel is navigable
- Screen reader can read content normally

**Disabled state:**
- Screen reader announces: "[Heading text], button, disabled"
- Not activatable

**Subtitle:**
- If subtitle present, include in button text or use `aria-describedby`
- Example: "Order Items, button, collapsed, 5 items" (subtitle provides context)

### Animation & Motion

**Reduced motion:**
- When `prefers-reduced-motion: reduce` is active:
  - Height transition disabled (instant show/hide)
  - Chevron rotation disabled or instant
  - Opacity fade disabled
- Content appears/disappears immediately with no animation
- Maintains functionality; only motion is removed

**No seizure risk:**
- Expansion animation is slow (200ms)
- No rapid flickering or strobing
- Smooth easing curve (no abrupt jumps)

---

## 🎯 Usage Rules

### Mandatory Rules

1. **Semantic headings:** Accordion headers must use appropriate heading level (`<h2>`-`<h6>`) based on page hierarchy. Never skip levels.

2. **ARIA relationships:** Every header button must have `aria-expanded` and `aria-controls` linking to its content panel.

3. **Keyboard accessible:** All accordion items must be reachable and operable via Tab, Enter, and Space keys.

4. **Hidden content:** Collapsed content panels must use `hidden` attribute (not just `display:none` CSS) for proper screen reader behavior.

5. **Full-width headers:** Header click target is full width of accordion item (not just text), ensuring large touch/click area.

6. **Minimum touch target (mobile):** Header height must be ≥56px on mobile for factory floor ergonomics.

7. **Chevron rotation:** Chevron must rotate 90° to indicate expanded state. Right-pointing = collapsed, down-pointing = expanded.

8. **Animation duration:** Expansion/collapse animation must be ≤300ms. 200ms is optimal. Instant for `prefers-reduced-motion`.

### Best Practices

**When to use single-expand vs. multi-expand:**
- Single-expand: Wizard forms, mobile constrained space, mutually exclusive sections
- Multi-expand: Comparison needed, desktop with ample space, independent sections

**Content length:**
- Keep collapsed headers concise (1-2 lines)
- If header needs >2 lines, consider restructuring content
- Content panel can be any length; accordion enables scrolling

**Default expanded state:**
- First item expanded by default for initial context (optional)
- Or all collapsed if user should choose their path
- Never default all items to expanded (defeats purpose)

**Nesting accordions:**
- Avoid nesting if possible (increases cognitive load)
- Maximum 2 levels deep
- Nested accordion items should have smaller visual weight

**Loading states:**
- If content loads async, show skeleton within expanded panel
- Header remains interactive even while content loads
- Don't disable header during load

**Empty content:**
- If section has no content, either:
  - Disable the item with explanation in subtitle
  - Show empty state message within content panel
  - Hide the item entirely (if truly not applicable)

**Avoid anti-patterns:**
- ❌ Accordions with only 1-2 items (just show content)
- ❌ Hiding critical information that must be seen (use visible sections)
- ❌ Accordions within accordions within accordions (>2 levels)
- ❌ Disabling items without explanation why
- ❌ Using accordions for primary navigation (use tabs/menu instead)
- ❌ Making entire row clickable if row contains interactive elements (links, buttons)

### Decision Matrix

**Question:** Should this content use an accordion?

| Scenario | Use Accordion? | Rationale |
|----------|----------------|------------|
| Order detail with 5 specification sections | ✅ Yes | Reduces scrolling; users focus on relevant section |
| Form with 3 short fieldset groups | ❌ No | Just show all expanded; accordion adds unnecessary interaction |
| FAQ with 20 questions | ✅ Yes | Progressive disclosure prevents overwhelming page |
| Product features list | ❌ No | Users need to scan all features; accordion hides content |
| QC checklist with 4 stage groups | ✅ Yes | Operators focus on current stage; others collapsed |
| Navigation menu | ❌ No | Use dedicated menu component with flyouts |
| Multi-step wizard | ✅ Yes (single-expand) | Shows progress; only current step expanded |
| Comparison table between options | ❌ No | Users need simultaneous view; use tabs or table |
| Order history timeline | ✅ Yes | Each order row expands to show line items |
| Dashboard widget config | ⚠️ Maybe | Use modal or inline form if config is simple |

**Question:** Single-expand or multi-expand?

| Scenario | Mode | Rationale |
|----------|------|------------|
| Form wizard (Step 1 / Step 2 / Step 3) | Single-expand | Only one step active at a time; sequential flow |
| Order specification sections | Multi-expand | Users may need to reference fabric details while viewing size matrix |
| FAQ | Multi-expand | Users may want multiple answers open for comparison |
| Mobile settings menu | Single-expand | Limited screen space; focus on one setting group |
| Filter panel with categories | Multi-expand | Users apply filters from multiple categories simultaneously |

---

## 📱 Platform-Specific Considerations

### Desktop (1440px)

**Default sizing:**
- Header height: 44px (collapsed), 48px (with subtitle)
- Padding: 12px vertical, 16px horizontal
- Icon: 20px chevron

**Interaction:**
- Hover states clearly visible
- Cursor changes to pointer on header
- Click anywhere on header to toggle

**Use cases:**
- Order detail specification sections (fabric / sizes / attachments / notes)
- Production timeline with expandable stage logs
- Customer order history with expandable order details

### Mobile (390px, Factory Floor & QC Portal)

**Enhanced sizing:**
- Header height: 56px minimum (larger touch target)
- Padding: 16px vertical, 16px horizontal
- Icon: 24px chevron (more visible)

**Touch interaction:**
- Full-width header is tappable
- No hover state (touch doesn't hover)
- Active/pressed state provides tactile feedback

**Use cases:**
- QC checklist groups (Cutting / Sewing / Finishing / Packaging)
- Production task details expandable from taskboard
- Order items expandable from order list

**Thumb-friendly:**
- 56px height ensures comfortable tap with gloved hands
- Adequate spacing between items prevents mis-taps

### Responsive Behavior

**Breakpoint adjustments:**
- <1024px: Mobile sizing (56px header, 16px padding)
- ≥1024px: Desktop sizing (44px header, 12px padding)

**Content adaptation:**
- Content within panels is responsive (wraps, stacks)
- Tables within accordions may need horizontal scroll on mobile
- Forms within accordions stack fields vertically on mobile

---

## 🏭 ERP-Specific Guidelines

### Domain Context

**CRM / Customers:**
- Customer detail accordion: Contact Info / Address / Order History / Notes
- Order history rows expandable to show line items and payments

**Ordering:**
- Order detail accordion: Items / Specifications / Payments / Shipments
- Size matrix within "Items" section
- Design attachments within "Specifications" section

**Production:**
- Production timeline: Expandable stage cards (Cutting / Sewing / QC / Packing)
- Each stage shows operator logs, duration, issues when expanded
- SPK details accordion: Work instructions / Size breakdown / Materials

**QC (Quality Control):**
- QC checklist groups accordion: Cutting checks / Sewing checks / Finishing checks / Packaging checks
- Each group expands to show individual checkpoint items
- Defect log accordion: Each defect entry expands to show photos and notes

**Billing:**
- Payment history accordion: Each payment row expands to show receipt, method, date
- Invoice sections: Items / Payments / Balance summary

**Fulfillment:**
- Shipment history accordion: Each shipment expands to show tracking and delivery proof

### Factory Floor Considerations (Mobile)

**Visibility:**
- High contrast between collapsed and expanded states
- Matcha accent on expanded chevron clearly indicates active state
- Adequate font size (16px) for readability under factory lighting

**Task focus:**
- QC staff collapses completed checkpoint groups, focuses on current
- Production staff expands current stage, sees next stage preview

**Glove-friendly:**
- 56px minimum header height accommodates gloved fingers
- Large chevron icon (24px) easy to see
- Full-width tap target prevents mis-taps

### Owner/Admin Hub (Desktop)

**Information density:**
- Order detail uses accordion to pack multiple sections without excessive scrolling
- Dashboard widgets can use mini-accordions for filter/config panels

**Quick access:**
- Keyboard shortcuts: Tab through headers, Enter/Space to expand
- Command palette (`Ctrl+K`) can link directly to expanded sections

**Comparison workflows:**
- Multi-expand mode allows comparing order specifications side-by-side
- Expandable rows in order list table for quick detail view

---

## 🔗 Related Components

**Tabs:**
- Tabs organize content into switchable panels (only one visible at a time)
- Accordions stack content vertically; tabs arrange horizontally
- Use tabs when categories are equal priority; accordion when hierarchical

**Collapsible Card:**
- Single-item accordion behavior
- Card has expand/collapse toggle in header
- Use for standalone expandable widgets; accordion for grouped items

**Drawer/Sidebar:**
- Off-canvas panel that slides in from edge
- Accordion collapses in-place; drawer overlays/pushes content
- Use drawer for navigation/tools; accordion for in-context content

**Expandable Table Rows:**
- Table rows that expand to show nested detail
- Similar to accordion behavior but within table structure
- Use for master-detail pattern in data tables

**Disclosure Widget:**
- Generic term for any expandable section
- Accordion is specific implementation with multiple stacked items

**Tree View:**
- Hierarchical structure with expand/collapse nodes
- Accordion is flat (1-2 levels); tree is deep hierarchy
- Use tree for folder structures; accordion for sections

**Stepper/Wizard:**
- Multi-step form with sequential progression
- Often uses single-expand accordion for step visibility
- Stepper adds navigation controls; accordion is pure content organization

---

## 📊 Implementation Checklist

### Design Review
- [ ] Accordion items use appropriate semantic heading levels (`<h2>`-`<h6>`)
- [ ] Headers use Body 1 Strong typography (14px/600/20px)
- [ ] Content uses Body 1 typography (14px/400/20px)
- [ ] Header height: 44px (desktop), 56px (mobile)
- [ ] Chevron icon: 20px (desktop), 24px (mobile)
- [ ] Chevron points right when collapsed, down when expanded
- [ ] Expanded header has ash whisper background differentiation
- [ ] Expanded chevron uses matcha accent color
- [ ] Content padding: 16px all sides
- [ ] Expansion animation duration: 200ms
- [ ] Focus ring: 2px matcha vibrant with 2px offset

### Accessibility Review
- [ ] Header buttons have `aria-expanded="true"`/`"false"`
- [ ] Header buttons have `aria-controls` pointing to content panel ID
- [ ] Content panels have `role="region"`
- [ ] Content panels have `aria-labelledby` pointing to header ID
- [ ] Collapsed content panels have `hidden` attribute
- [ ] Semantic heading structure maintained (no skipped levels)
- [ ] Keyboard navigation works (Tab, Enter, Space)
- [ ] Focus indicator clearly visible on all items
- [ ] Screen reader announces "button, expanded/collapsed" state
- [ ] Disabled items have `aria-disabled="true"` and not-allowed cursor

### Animation Review
- [ ] Expansion animation: height 0→auto, opacity 0→1, rotation 0→90°
- [ ] Collapse animation: reverse of expansion
- [ ] Animation duration ≤200ms
- [ ] Easing: cubic-bezier(0.33, 0, 0.67, 1)
- [ ] `prefers-reduced-motion: reduce` disables all animation (instant show/hide)
- [ ] No rapid flashing or strobing (seizure safety)
- [ ] Animation performs smoothly on low-end devices

### Interaction Review
- [ ] Full-width header is clickable (not just text)
- [ ] Hover state visible on desktop (ghost whisper overlay)
- [ ] Pressed state visible (ghost touch overlay, brief scale)
- [ ] Single-expand mode: opening one closes others
- [ ] Multi-expand mode: items toggle independently
- [ ] Focus remains on activated button after expansion
- [ ] No double-click required; single click/tap toggles

### Responsive Review
- [ ] Desktop: 44px header, 12px vertical padding
- [ ] Mobile: 56px header, 16px vertical padding
- [ ] Content within panels is responsive (wraps/stacks appropriately)
- [ ] Touch targets on mobile ≥56px height
- [ ] Adequate spacing between items on mobile (prevents mis-taps)

### Content Review
- [ ] Headers are concise (1-2 lines maximum)
- [ ] Subtitles provide useful context (item counts, status)
- [ ] Content is not hidden behind accordion unless appropriate
- [ ] Critical information is not buried in collapsed sections
- [ ] Nesting is ≤2 levels (avoid accordion within accordion within accordion)
- [ ] Empty sections are either disabled with explanation or hidden
- [ ] Default state (all collapsed vs. first expanded) is intentional

### Code Review
- [ ] Uses design token custom properties, not hardcoded hex values
- [ ] Height animation uses `max-height` or `grid-template-rows` (not `height: auto` directly)
- [ ] Chevron rotation uses CSS transform (GPU-accelerated)
- [ ] `hidden` attribute toggled programmatically (not just CSS display)
- [ ] ARIA attributes updated synchronously with visual state
- [ ] No memory leaks from animation listeners

### Factory Floor Review (Mobile)
- [ ] Header height ≥56px for gloved hands
- [ ] Chevron icon 24px (visible under factory lighting)
- [ ] High contrast between collapsed and expanded states
- [ ] Text size ≥16px for readability
- [ ] Matcha accent on expanded chevron clearly visible
- [ ] Adequate spacing between items (8-12px) prevents mis-taps

### Cross-Browser Testing
- [ ] Expansion animation smooth in Chrome, Firefox, Safari, Edge
- [ ] Chevron rotation synchronized with height animation
- [ ] Focus ring renders correctly in all browsers
- [ ] `hidden` attribute respected by screen readers
- [ ] Reduced motion preference detected and applied
- [ ] No layout shift during expansion (CLS = 0)

---

*Theme: Matcha Primary 🍵 Light Mode | Framework-Agnostic Specification | Aligned with SewERP Design System v2.0 (Fluent Acrylic) | Last updated: December 2026*