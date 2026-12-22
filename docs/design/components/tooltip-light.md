# Tooltip Component - Light Mode
> Hover popup providing additional context or information

## 🎯 Purpose & Usage

**What it is:** Tooltip is a small popup that appears on hover/focus, providing additional context, definitions, or help text. In SewERP, tooltips explain status meanings, provide field help, and show full text for truncated content.

**When to use:**
- Icon button labels (edit, delete, print icons need text explanation)
- Truncated text expansion (show full order code on hover)
- Field help (explain what "DP 50%" means)
- Status definitions (what does "QC In Progress" mean)

**When NOT to use:**
- **Critical information** → Always visible, never hide in tooltip
- **Long content** → Use modal or expandable section
- **Touch interfaces** → Tooltips don't work well on mobile, use visible labels

**ERP Context:**
- **Icon Buttons:** Tooltip shows "Edit Order" on hover over edit icon
- **Truncated Order Codes:** Full code "#1ZTI8TUUYR2024" shows in tooltip
- **Status Badges:** Hover shows "QC In Progress: Quality check currently being performed"

---

## 🎨 Visual Properties

### Appearance Variants

#### Standard (Dark)
- **Visual:** Dark background (#1A1A1A), white text, 2px arrow pointing to trigger
- **Purpose:** Default, highest readability
- **Tokens:** `--tooltip-bg` (#1A1A1A), `--tooltip-text` (#FFFFFF)

#### Light (Alternative)
- **Visual:** White background, dark text, subtle border
- **Purpose:** Less prominent, matches light UI
- **Tokens:** Background #FFFFFF, text #1A1A1A, border #E5E5E5

### Size Options

#### Small
- **Max width:** 200px
- **Padding:** 6px 8px
- **Font:** 12px / 16px
- **Use case:** Short labels (1-5 words)

#### Medium (Default)
- **Max width:** 300px
- **Padding:** 8px 12px
- **Font:** 13px / 18px
- **Use case:** Standard tooltips, 1-2 sentences

#### Large
- **Max width:** 400px
- **Padding:** 12px 16px
- **Font:** 14px / 20px
- **Use case:** Longer help text, definitions

### Color Tokens

| Element | Light | Dark | Description |
|---------|-------|------|-------------|
| Background | #1A1A1A | #FFFFFF | Dark tooltip on light UI |
| Text | #FFFFFF | #1A1A1A | White text for contrast |
| Border | none | 1px #E5E5E5 | Light variant only |
| Arrow | #1A1A1A | #FFFFFF | Matches background |
| Shadow | 0 4px 12px rgba(0,0,0,0.15) | 0 4px 12px rgba(0,0,0,0.1) | Subtle elevation |

---

## 🔄 States & Behaviors

### Hidden (Default)
- **Visual:** Not rendered
- **Trigger:** Initial state
- **Duration:** N/A

### Appearing
- **Visual:** Fades in, slight upward movement (8px)
- **Trigger:** Hover enters trigger element (300ms delay)
- **Duration:** 150ms fade-in
- **Tokens:** Opacity 0 to 1, translateY(8px) to 0

### Visible
- **Visual:** Fully opaque, positioned near trigger
- **Trigger:** After appearing animation
- **Duration:** While hovering
- **Tokens:** Opacity 1

### Disappearing
- **Visual:** Fades out quickly
- **Trigger:** Hover leaves trigger (immediate, no delay)
- **Duration:** 100ms fade-out
- **Tokens:** Opacity 1 to 0

---

## 📐 Layout & Spacing

**Tooltip Dimensions:**
- Max width: 200px (small), 300px (medium), 400px (large)
- Min width: 100px
- Height: Auto (content-driven)
- Padding: 6-12px vertical, 8-16px horizontal

**Arrow:**
- Size: 8px × 8px triangle (rotated 45° square)
- Position: Centered on trigger, points toward trigger

**Positioning:**
- Preferred: Above trigger, centered
- Fallback: Below, left, right (if no space above)
- Offset: 8px from trigger element
- Viewport awareness: Flips position to stay on screen

**Text:**
- Font: 12-14px, line-height 1.4-1.5
- Text align: Left
- Max lines: 4-5 lines, then scrollable (avoid)

**External Spacing:**
- 8px offset from trigger element
- 16px minimum from viewport edges

---

## ♿ Accessibility Requirements

**Contrast:** White text on dark tooltip = 15.8:1 ✅ WCAG AAA
**Screen Reader:** Tooltip text via `aria-describedby` or `title` attribute on trigger
**Keyboard:** Show on focus, hide on blur or Escape key
**Touch:** Not recommended for mobile, use visible labels instead
**Timing:** 300ms delay on hover prevents accidental triggers

---

## 🎯 Usage Rules

### Mandatory Requirements
1. **Concise text:** 1-2 sentences maximum, 10-15 words ideal
2. **Hover delay:** 300ms delay prevents accidental triggers
3. **Keyboard accessible:** Show on focus, hide on Escape
4. **Non-critical:** Never hide critical info in tooltips

### Best Practices

**Do:**
- Use for icon button labels ("Edit Order")
- Show full text for truncated content
- Keep text short (1-2 sentences)
- Position above trigger when possible
- 300ms hover delay
- Dark tooltip on light UI (better contrast)

**Don't:**
- Hide critical information in tooltips
- Use on mobile/touch (doesn't work well)
- Make tooltips too long (>3 sentences)
- Forget keyboard accessibility
- Use for complex interactions
- Nest tooltips inside tooltips

### Decision Matrix

| Scenario | Component | Reason |
|----------|-----------|--------|
| Icon button label | Tooltip | Short hover text |
| Field help text | Tooltip or visible helper | Tooltip if brief |
| Critical error | Visible message | Never hide |
| Truncated text | Tooltip | Show full on hover |
| Long explanation | Modal or popover | Too long for tooltip |
| Mobile label | Visible text | Tooltips don't work on touch |

---

## 📱 Platform-Specific Adaptations

**Desktop:** Standard tooltips, 300ms hover delay
**Mobile:** Avoid tooltips, use visible labels or tap-to-show popovers
**Dark Mode:** Light tooltip (white bg, dark text) on dark UI

---

## 🏭 ERP-Specific Guidelines

**Icon Button Labels (Desktop):**
- Small tooltip, "Edit Order" / "Delete" / "Print SPK"
- Dark background, white text, 300ms delay
- Positioned above button

**Truncated Order Codes (Table):**
- Medium tooltip, shows full code "#1ZTI8TUUYR2024"
- Appears on hover over truncated cell
- Monospace font in tooltip for codes

**Status Badge Definitions:**
- Medium tooltip, explains status meaning
- "QC In Progress: Quality check currently being performed by inspector"
- Positioned above badge

---

## 🔗 Related Components

**Alternatives:**
- **Popover:** Use for longer content, clickable trigger
- **Modal:** Use for complex interactions
- **Helper Text:** Use for always-visible field help

---

## 📊 Implementation Checklist

- [ ] Background is dark (#1A1A1A) on light UI
- [ ] Text is white (#FFFFFF) for contrast
- [ ] Max width 200-400px depending on size
- [ ] Padding 6-12px vertical, 8-16px horizontal
- [ ] 8px arrow pointing to trigger
- [ ] 300ms hover delay before appearing
- [ ] 150ms fade-in animation
- [ ] 100ms fade-out animation
- [ ] Positioned above trigger (preferred)
- [ ] Flips position if no space (viewport aware)
- [ ] 8px offset from trigger element
- [ ] Shows on keyboard focus
- [ ] Hides on Escape key
- [ ] Text is concise (1-2 sentences)
- [ ] Screen reader accessible via aria-describedby
- [ ] Not used on mobile/touch interfaces
- [ ] Shadow for subtle elevation

---

*Theme: Matcha Primary 🍵 Light Mode | Framework-Agnostic Specification*
