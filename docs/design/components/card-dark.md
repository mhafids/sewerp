# Card Component - Dark Mode
> Content container for grouping related information

## 🎯 Purpose & Usage

**What it is:** Card is a container component that groups related content with visual boundaries in dark mode. In SewERP, cards display orders, production tasks, QC reports, and dashboard widgets with high contrast for night operations.

**When to use:**
- Order summaries during night shift
- Dashboard KPI widgets in dark mode
- Production task cards on evening kanban boards
- QC report cards with high contrast
- Settings sections in dark interface

**When NOT to use:**
- **Dense tables** → Use data table component
- **Single form** → Use form layout directly
- **Too many nested cards** → Flatten hierarchy

**ERP Context:**
- **Night Order Grid:** Each order as card with high contrast status
- **Evening Dashboard:** KPI cards with light text and icons
- **Production Kanban Night:** Task cards with high visibility
- **QC Report Cards After Hours:** Inspection results with light text

---

## 🎨 Visual Properties

### Appearance Variants

#### Elevated (Standard)
- **Visual:** Dark surface background, stronger shadow, 8px radius, light border
- **Purpose:** Default, raised appearance on dark canvas
- **Tokens:** `--color-bg-surface` (#2A332C), shadow, light border

#### Outlined
- **Visual:** Dark surface background, 1px light border, no shadow
- **Purpose:** Flatter appearance, dense layouts
- **Tokens:** Background #2A332C, light border

#### Filled
- **Visual:** Slightly lighter dark background, no border
- **Purpose:** Alternative style, less prominent
- **Tokens:** Background #2E372F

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
| Background | #FFFFFF | #2A332C | Dark surface |
| Border | #E5E5E5 | rgba(255,255,255,0.14) | Light outline |
| Shadow | 0 2px 8px rgba(0,0,0,0.08) | 0 2px 8px rgba(0,0,0,0.24) | Stronger elevation |
| Header text | #1A1A1A | #FFFFFF | White title |
| Body text | #5C5C5C | #C7C7C7 | Light content |
| Divider | #E5E5E5 | rgba(255,255,255,0.14) | Light separator |
| Hover overlay | rgba(0,0,0,0.04) | rgba(255,255,255,0.04) | Light overlay if interactive |

---

## 🔄 States & Behaviors

### Default (Static)
- **Visual:** Dark background, light border, shadow
- **Trigger:** Initial render
- **Duration:** Static
- **Tokens:** Dark surface colors

### Hover (If Interactive)
- **Visual:** Light subtle overlay, shadow increase
- **Trigger:** Pointer enters (only if clickable)
- **Duration:** 150ms transition
- **Tokens:** Light overlay rgba(255,255,255,0.04), stronger shadow

### Selected/Active
- **Visual:** Light accent border (Matcha), slight background tint
- **Trigger:** Card is selected/active
- **Duration:** Static
- **Tokens:** Light Matcha border #6BCB94, slight tint

### Loading
- **Visual:** Dark skeleton with shimmer
- **Trigger:** Data loading
- **Duration:** Until data loads
- **Tokens:** Dark skeleton shimmer

---

## 📐 Layout & Spacing

**Card Dimensions:**
- Width: Flexible (grid: 300-400px, list: 100%)
- Min height: Content-driven
- Padding: 12px (compact), 16px (standard), 24px (comfortable)
- Border: 1px light rgba(255,255,255,0.14)
- Radius: 8px
- Shadow: 0 2px 8px rgba(0,0,0,0.24)

**Internal Structure:**
- Header: White title, optional subtitle, optional actions
- Body: Main content with light text
- Footer: Actions, metadata (optional)
- Dividers: 1px light between sections

**Spacing:**
- Header to body: 12px gap
- Body sections: 12-16px gap
- Body to footer: 12px gap
- Items within: 8px gap

**External Spacing:**
- Grid: 16px gap between cards
- List: 12px gap between cards
- Page margins: 16-24px

---

## ♿ Accessibility Requirements

**Contrast:** White text on dark background = 15.8:1 ✅ WCAG AAA
**Screen Reader:** Semantic HTML or appropriate ARIA roles
**Keyboard:** If interactive, focusable with Tab, 2px light focus ring
**Touch:** Entire card is tap target if interactive (minimum 44px height)

---

## 🎯 Usage Rules

### Mandatory Requirements
1. **Clear hierarchy:** Title, body, footer structure
2. **Consistent padding:** Standard sizes (12/16/24px)
3. **High contrast:** Light text on dark backgrounds

### Best Practices

**Do:**
- Use dark surface background (#2A332C)
- Use light borders (rgba(255,255,255,0.14))
- Use white text for titles (#FFFFFF)
- Use light gray for body text (#C7C7C7)
- Include clear title/header
- Use light dividers between sections
- Provide high contrast actions

**Don't:**
- Use dark borders on dark backgrounds
- Use low-contrast text colors
- Nest cards too deeply
- Overcrowd with content
- Forget responsive layouts

---

## 📱 Platform-Specific Adaptations

**Mobile:**
- Stack cards vertically (100% width)
- Reduce padding (12-16px)
- Increase touch targets
- High contrast for night visibility

**Desktop:**
- Grid layouts (2-4 columns)
- Standard/comfortable padding (16-24px)
- Light hover states if interactive

**Dark Mode Specific:**
- Dark surface background (#2A332C)
- Light borders (rgba(255,255,255,0.14))
- White titles, light gray body text
- Stronger shadows for elevation
- Light Matcha for accents (#6BCB94)

---

## 🏭 ERP-Specific Guidelines

**Night Order Card (Grid View):**
- Standard card, 16px padding, dark surface
- Header: Order code + light status badge
- Body: Customer name, deadline, amount (light text)
- Footer: View details button (light accent)

**Evening Dashboard KPI Card:**
- Compact card, 12px padding
- Header: Metric name + light icon
- Body: Large white number + trend
- Footer: Time period label (light gray)

**Production Task Card Night (Kanban):**
- Standard card, 16px padding, dark surface
- Draggable if kanban
- Header: Task title + light priority badge
- Body: Description, avatar (light text)
- Footer: Due date (light text)

**QC Report Card After Hours:**
- Comfortable card, 24px padding
- Header: Inspector + timestamp (white text)
- Body: Defect photo + description (light text)
- Footer: Accept/Reject actions (high contrast)

---

## 🔗 Related Components

**Often paired with:**
- **Badge:** Light status indicators in header
- **Button:** Light accent actions in footer
- **Avatar:** User attribution with light border
- **Image:** Photos with high contrast

**Component alternatives:**
- **Table:** Use for dense structured data
- **List:** Use for simple linear content
- **Panel:** Use for page-level sections

---

## 📊 Implementation Checklist

- [ ] Card background is dark surface (#2A332C)
- [ ] Border is 1px light (rgba(255,255,255,0.14))
- [ ] Border radius is 8px
- [ ] Shadow is 0 2px 8px rgba(0,0,0,0.24) (stronger)
- [ ] Padding is 12px (compact), 16px (standard), or 24px (comfortable)
- [ ] Header contains white title and optional actions
- [ ] Body contains main content with light text
- [ ] Footer contains actions or metadata (optional)
- [ ] Dividers are 1px light between sections
- [ ] Internal spacing: 12-16px gaps
- [ ] External spacing: 16px gap in grids
- [ ] Text contrast: white titles, light gray body
- [ ] If interactive: light hover overlay, light focus ring
- [ ] If interactive: entire card is tap/click target
- [ ] Responsive: stacks vertically on mobile
- [ ] High contrast verified for night operations
- [ ] Semantic HTML or appropriate ARIA roles

---

*Theme: Matcha Primary 🍵 Dark Mode | Framework-Agnostic Specification*
*High contrast light text and borders for night shift operations*
