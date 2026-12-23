# Tooltip Component - Dark Mode
> Hover popup providing additional context or information

## 🎯 Purpose & Usage

**What it is:** Tooltip is a small popup that appears on hover/focus in dark mode, providing additional context with high contrast. In SewERP, tooltips explain status meanings, provide field help, and show full text for truncated content during night shifts.

**When to use:**
- Icon button labels (edit, delete, print icons need text explanation)
- Truncated text expansion (show full order code on hover)
- Field help (explain what "DP 50%" means)
- Status definitions during night operations

**When NOT to use:**
- **Critical information** → Always visible
- **Long content** → Use modal or expandable section
- **Touch interfaces** → Use visible labels on mobile

**ERP Context:**
- **Night Shift Icon Buttons:** Tooltip shows "Edit Order" with high contrast
- **Evening Truncated Codes:** Full code shows in light tooltip
- **Status Badges Dark Mode:** Hover shows status definition in light tooltip

---

## 🎨 Visual Properties

### Appearance Variants

#### Light (Standard for Dark Mode)
- **Visual:** Light background (#FFFFFF), dark text, subtle border, high contrast
- **Purpose:** Default for dark UI, maximum readability
- **Tokens:** `--tooltip-bg` (#FFFFFF), `--tooltip-text` (#1A1A1A)

### Size Options

#### Small
- **Max width:** 200px
- **Padding:** 6px 8px
- **Font:** 12px / 16px
- **Use case:** Short labels

#### Medium (Default)
- **Max width:** 300px
- **Padding:** 8px 12px
- **Font:** 13px / 18px
- **Use case:** Standard tooltips

#### Large
- **Max width:** 400px
- **Padding:** 12px 16px
- **Font:** 14px / 20px
- **Use case:** Longer help text

### Color Tokens

| Element | Light | Dark | Description |
|---------|-------|------|-------------|
| Background | #1A1A1A | #FFFFFF | Light tooltip on dark UI |
| Text | #FFFFFF | #1A1A1A | Dark text for contrast |
| Border | none | 1px rgba(0,0,0,0.1) | Subtle border |
| Arrow | #1A1A1A | #FFFFFF | Matches background |
| Shadow | rgba(0,0,0,0.15) | rgba(0,0,0,0.3) | Stronger shadow |

---

## 🔄 States & Behaviors

### Hidden (Default)
- **Visual:** Not rendered
- **Trigger:** Initial state

### Appearing
- **Visual:** Fades in, slight upward movement
- **Trigger:** Hover enters (300ms delay)
- **Duration:** 150ms fade-in

### Visible
- **Visual:** Fully opaque, light background, dark text
- **Trigger:** After appearing
- **Duration:** While hovering

### Disappearing
- **Visual:** Fades out quickly
- **Trigger:** Hover leaves (immediate)
- **Duration:** 100ms fade-out

---

## 📐 Layout & Spacing

**Tooltip Dimensions:**
- Max width: 200px (small), 300px (medium), 400px (large)
- Min width: 100px
- Height: Auto
- Padding: 6-12px vertical, 8-16px horizontal

**Arrow:**
- Size: 8px × 8px triangle
- Position: Centered on trigger

**Positioning:**
- Preferred: Above trigger, centered
- Fallback: Below, left, right
- Offset: 8px from trigger
- Viewport aware

**Text:**
- Font: 12-14px, line-height 1.4-1.5
- Text align: Left
- Color: Dark (#1A1A1A) for readability

**External Spacing:**
- 8px offset from trigger
- 16px from viewport edges

---

## ♿ Accessibility Requirements

**Contrast:** Dark text on light tooltip = 15.8:1 ✅ WCAG AAA
**Screen Reader:** Tooltip text via `aria-describedby`
**Keyboard:** Show on focus, hide on Escape
**Touch:** Not recommended, use visible labels
**Timing:** 300ms delay prevents accidental triggers

---

## 🎯 Usage Rules

### Mandatory Requirements
1. **Concise text:** 1-2 sentences maximum
2. **Hover delay:** 300ms delay
3. **Keyboard accessible:** Show on focus
4. **High contrast:** Light tooltip on dark UI

### Best Practices

**Do:**
- Use light tooltip on dark UI
- Keep text short
- Position above trigger
- 300ms hover delay
- Dark text for readability

**Don't:**
- Use dark tooltip on dark UI (poor contrast)
- Hide critical information
- Use on mobile/touch
- Make tooltips too long

---

## 📱 Platform-Specific Adaptations

**Desktop:** Standard light tooltips, 300ms delay
**Mobile:** Avoid, use visible labels
**Dark Mode:** Light tooltip (white bg, dark text) for high contrast

---

## 🏭 ERP-Specific Guidelines

**Night Shift Icon Buttons:**
- Small light tooltip, "Edit Order"
- White background, dark text
- High contrast for night operations

**Evening Truncated Codes:**
- Medium light tooltip, full code
- Monospace font
- High visibility

**Status Badge Definitions Night:**
- Medium light tooltip
- Explains status meaning
- Positioned above badge

---

## 🔗 Related Components

**Alternatives:**
- **Popover:** Longer content
- **Modal:** Complex interactions
- **Helper Text:** Always visible

---

## 📊 Implementation Checklist

- [ ] Background is light (#FFFFFF) on dark UI
- [ ] Text is dark (#1A1A1A) for contrast
- [ ] Max width 200-400px
- [ ] Padding 6-12px vertical, 8-16px horizontal
- [ ] 8px arrow pointing to trigger
- [ ] 300ms hover delay
- [ ] 150ms fade-in, 100ms fade-out
- [ ] Positioned above trigger (preferred)
- [ ] Viewport aware positioning
- [ ] 8px offset from trigger
- [ ] Shows on keyboard focus
- [ ] Hides on Escape key
- [ ] Text is concise (1-2 sentences)
- [ ] Screen reader accessible
- [ ] Not used on mobile
- [ ] Shadow for elevation on dark background
- [ ] High contrast verified for night shift

---

*Theme: Matcha Primary 🍵 Dark Mode | Framework-Agnostic Specification*
*High contrast light tooltips for night operations*
