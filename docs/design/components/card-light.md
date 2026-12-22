# Card Component - Light Mode
> Content container for grouping related information

## 🎯 Purpose & Usage

**What it is:** Card is a container component that groups related content with visual boundaries. In SewERP, cards display orders, production tasks, QC reports, and dashboard widgets.

**When to use:**
- Order summaries in grid/list layouts
- Dashboard KPI widgets (revenue, production, QC stats)
- Production task cards on kanban boards
- Product/item cards in catalogs
- Settings sections and panels

**When NOT to use:**
- **Dense tables** → Use data table component
- **Single form** → Use form layout directly
- **Too many nested cards** → Flatten hierarchy

**ERP Context:**
- **Order Grid:** Each order as card with status, customer, amount
- **Dashboard Widgets:** KPI cards showing metrics with icons
- **Production Kanban:** Task cards in columns (To Do, In Progress, Done)
- **QC Report Cards:** Inspection results with photos

---

## 🎨 Visual Properties

### Appearance Variants

#### Elevated (Standard)
- **Visual:** White background, subtle shadow, 8px radius, 1px border
- **Purpose:** Default, raised appearance
- **Tokens:** `--color-bg-surface` (#FFFFFF), shadow-8, border #E5E5E5

#### Outlined
- **Visual:** White background, 1px border, no shadow
- **Purpose:** Flatter appearance, dense layouts
- **Tokens:** Background #FFFFFF, border #E5E5E5

#### Filled
- **Visual:** Subtle gray background, no border or shadow
- **Purpose:** Alternative style, less prominent
- **Tokens:** Background #F9F9F9

### Size Options

#### Compact
- **Padding:** 12px
- **Gap:** 8px between sections
- **Use case:** Dense grids, small widgets

#### Standard
- **Padding:** 16px
- **Gap:** 12px between sections
- **Use case:** Default, most cards

#### Comfortable
- **Padding:** 24px
- **Gap:** 16px between sections
- **Use case:** Prominent cards, settings panels

### Color Tokens

| Element | Light | Dark | Description |
|---------|-------|------|-------------|
| Background | #FFFFFF | #2A332C | Surface white |
| Border | #E5E5E5 | rgba(255,255,255,0.14) | Subtle outline |
| Shadow | 0 2px 8px rgba(0,0,0,0.08) | 0 2px 8px rgba(0,0,0,0.24) | Elevation |
| Header text | #1A1A1A | #FFFFFF | Title |
| Body text | #5C5C5C | #C7C7C7 | Content |
| Divider | #E5E5E5 | rgba(255,255,255,0.14) | Section separator |
| Hover overlay | rgba(0,0,0,0.04) | rgba(255,255,255,0.04) | If interactive |

---

## 🔄 States & Behaviors

### Default (Static)
- **Visual:** White background, shadow, border
- **Trigger:** Initial render
- **Duration:** Static
- **Tokens:** Standard surface colors

### Hover (If Interactive)
- **Visual:** Subtle overlay, slight shadow increase
- **Trigger:** Pointer enters card (only if clickable)
- **Duration:** 150ms transition
- **Tokens:** Overlay rgba(0,0,0,0.04), shadow-12
- **Note:** Most cards are non-interactive containers

### Selected/Active
- **Visual:** Accent border (Matcha), slight background tint
- **Trigger:** Card is selected/active state
- **Duration:** Static
- **Tokens:** Border #3F7D58, background slight Matcha tint

### Loading
- **Visual:** Skeleton content with shimmer animation
- **Trigger:** Data loading
- **Duration:** Until data loads
- **Tokens:** Skeleton uses #F0F0F0 shimmer

---

## 📐 Layout & Spacing

**Card Dimensions:**
- Width: Flexible (grid: 300-400px, list: 100%)
- Min height: Content-driven
- Padding: 12px (compact), 16px (standard), 24px (comfortable)
- Border: 1px #E5E5E5
- Radius: 8px
- Shadow: 0 2px 8px rgba(0,0,0,0.08)

**Internal Structure:**
- Header: Title, optional subtitle, optional actions (top-right)
- Body: Main content, flexible layout
- Footer: Actions, metadata, optional
- Dividers: 1px #E5E5E5 between sections

**Spacing:**
- Header to body: 12px gap
- Body sections: 12-16px gap
- Body to footer: 12px gap
- Items within sections: 8px gap

**External Spacing:**
- Grid: 16px gap between cards
- List: 12px gap between cards
- Page margins: 16-24px

---

## ♿ Accessibility Requirements

**Contrast:** Text must meet 4.5:1 on white background
**Screen Reader:** Use semantic HTML (article, section) or appropriate ARIA roles
**Keyboard:** If interactive, focusable with Tab, 2px focus ring
**Touch:** Entire card is tap target if interactive (minimum 44px height)

---

## 🎯 Usage Rules

### Mandatory Requirements
1. **Clear content hierarchy:** Title, body, footer structure
2. **Consistent padding:** Use standard sizes (12/16/24px)
3. **Semantic grouping:** Related content only

### Best Practices

**Do:**
- Use for grouping related information
- Keep card content focused (one topic/item)
- Use consistent card sizes in grids
- Include clear title/header
- Use dividers to separate sections
- Provide actions in header or footer

**Don't:**
- Nest cards too deeply (max 2 levels)
- Make cards too small (<200px wide)
- Overcrowd with content
- Use as generic wrapper for everything
- Forget responsive layouts (stack on mobile)

### Decision Matrix

| Scenario | Component | Reason |
|----------|-----------|--------|
| Order summary | Card | Grouped order info |
| Long data table | Table | Dense structured data |
| Dashboard KPI | Card | Single metric widget |
| Form sections | Card or fieldset | Group related fields |
| List of items | Cards or table | Cards for rich content, table for data |
| Settings panel | Card | Group related settings |

---

## 📱 Platform-Specific Adaptations

**Mobile:** 
- Stack cards vertically (100% width)
- Reduce padding (12-16px)
- Increase touch targets
- Simplify content

**Desktop:**
- Grid layouts (2-4 columns)
- Standard/comfortable padding (16-24px)
- Hover states if interactive

**Dark Mode:**
- Dark surface background (#2A332C)
- Light borders (rgba(255,255,255,0.14))
- Light text colors
- Stronger shadows

---

## 🏭 ERP-Specific Guidelines

**Order Card (Grid View):**
- Standard card, 16px padding
- Header: Order code + status badge
- Body: Customer name, deadline, amount
- Footer: View details button

**Dashboard KPI Card:**
- Compact card, 12px padding
- Header: Metric name + icon
- Body: Large number value + trend
- Footer: Time period label

**Production Task Card (Kanban):**
- Standard card, 16px padding
- Draggable if kanban board
- Header: Task title + priority badge
- Body: Description, assignee avatar
- Footer: Due date

**QC Report Card:**
- Comfortable card, 24px padding
- Header: Inspector + timestamp
- Body: Defect photo + description
- Footer: Accept/Reject actions

---

## 🔗 Related Components

**Often paired with:**
- **Badge:** Status indicators in card header
- **Button:** Actions in card footer
- **Avatar:** User attribution
- **Image:** Product photos, defect images

**Component alternatives:**
- **Table:** Use for dense structured data
- **List:** Use for simple linear content
- **Panel:** Use for page-level sections

---

## 📊 Implementation Checklist

- [ ] Card background is white (#FFFFFF)
- [ ] Border is 1px #E5E5E5
- [ ] Border radius is 8px
- [ ] Shadow is 0 2px 8px rgba(0,0,0,0.08)
- [ ] Padding is 12px (compact), 16px (standard), or 24px (comfortable)
- [ ] Header contains title and optional actions
- [ ] Body contains main content
- [ ] Footer contains actions or metadata (optional)
- [ ] Dividers are 1px #E5E5E5 between sections
- [ ] Internal spacing: 12-16px gaps between sections
- [ ] External spacing: 16px gap in grids, 12px in lists
- [ ] Text contrast meets 4.5:1 minimum
- [ ] If interactive: hover state, focus ring, cursor pointer
- [ ] If interactive: entire card is tap/click target
- [ ] Responsive: stacks vertically on mobile
- [ ] Dark mode: dark background, light borders
- [ ] Semantic HTML or appropriate ARIA roles

---

*Theme: Matcha Primary 🍵 Light Mode | Framework-Agnostic Specification*
