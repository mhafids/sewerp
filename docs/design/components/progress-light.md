# Progress Component - Light Mode
> Visual indicator showing completion percentage of determinate operations

## 🎯 Purpose & Usage

**What it is:** Progress component shows completion percentage for operations with known duration. In SewERP, progress bars show file uploads, batch processing, production completion, and order fulfillment stages.

**When to use:**
- File uploads with percentage (photo uploads, document imports)
- Batch operations (processing 50 of 200 orders)
- Multi-step workflows (3 of 5 steps complete)
- Production progress (500 of 1000 pieces completed)

**When NOT to use:**
- **Unknown duration** → Use spinner for indeterminate operations

**ERP Context:**
- **Photo Upload:** Linear progress bar during QC defect photo upload
- **Batch Processing:** Progress bar for bulk order status updates
- **Production Dashboard:** Circular progress showing order completion percentage

---

## 🎨 Visual Properties

### Appearance Variants

#### Linear (Standard)
- **Visual:** Horizontal bar, filled portion shows progress, labeled with percentage
- **Purpose:** Default for most progress indicators
- **Tokens:** `--progress-track` (#E5E5E5), `--progress-fill` (#3F7D58 Matcha)

#### Circular (Alternative)
- **Visual:** Circular ring, arc fills clockwise, centered percentage
- **Purpose:** Compact display, dashboard widgets
- **Tokens:** Same as linear, circular SVG rendering

### Size Options

#### Thin (4px)
- **Height:** 4px track
- **Use case:** Subtle progress, page load indicators

#### Standard (8px)
- **Height:** 8px track
- **Use case:** Default, file uploads, standard operations

#### Thick (12px)
- **Height:** 12px track
- **Use case:** Prominent progress, primary operations

### Color Tokens

| Element | Light | Dark | Description |
|---------|-------|------|-------------|
| Track | #E5E5E5 | rgba(255,255,255,0.14) | Background bar |
| Fill | #3F7D58 | #6BCB94 | Matcha progress fill |
| Fill (warning) | #F59E0B | #F2C94C | Amber at 90%+ |
| Fill (success) | #16A34A | #6BCB94 | Green at 100% |
| Text | #1A1A1A | #FFFFFF | Percentage label |

---

## 🔄 States & Behaviors

### In Progress (0-99%)
- **Visual:** Partial fill, animates smoothly as percentage increases
- **Trigger:** Operation ongoing
- **Duration:** Updates every 100-500ms
- **Tokens:** `--progress-fill` Matcha

### Near Complete (90-99%)
- **Visual:** Fill turns amber to indicate almost done
- **Trigger:** Percentage >= 90%
- **Duration:** Until 100%
- **Tokens:** Amber fill

### Complete (100%)
- **Visual:** Full bar, turns green, may show checkmark
- **Trigger:** Operation complete
- **Duration:** 2000ms, then remove or reset
- **Tokens:** Green success fill

### Indeterminate
- **Visual:** Animated sliding bar (use spinner instead)
- **Note:** Prefer spinner for truly indeterminate operations

---

## 📐 Layout & Spacing

**Linear Dimensions:**
- Height: 4px (thin), 8px (standard), 12px (thick)
- Width: 100% container or fixed (200px minimum)
- Border radius: 999px (fully rounded ends)

**Circular Dimensions:**
- Diameter: 40px (small), 60px (medium), 80px (large)
- Stroke width: 4px (small), 6px (medium), 8px (large)

**Label Positioning:**
- Linear: Above or beside bar, 4px gap
- Circular: Centered inside circle

**External Spacing:**
- Above/below content: 8px gap
- With label: Label, 4px gap, progress bar

---

## ♿ Accessibility Requirements

**Contrast:** Track/fill must meet 3:1 UI contrast
**Screen Reader:** `role="progressbar"`, `aria-valuenow`, `aria-valuemin="0"`, `aria-valuemax="100"`, `aria-label="Uploading photo"`
**Announcement:** Screen reader announces percentage at 25%, 50%, 75%, 100%

---

## 🎯 Usage Rules

### Mandatory Requirements
1. **Show percentage:** Always display current percentage (45%, 87%)
2. **Smooth updates:** Animate fill changes, don't jump
3. **Completion feedback:** Visual change at 100% (green, checkmark)

### Best Practices

**Do:**
- Use linear for horizontal layouts
- Use circular for compact dashboards
- Show percentage text ("45% complete")
- Animate smoothly (200ms transitions)
- Turn green at 100%

**Don't:**
- Use for indeterminate operations (use spinner)
- Update too frequently (<100ms, causes jitter)
- Forget to remove after completion

---

## 📱 Platform-Specific Adaptations

**Mobile:** Standard (8px) or thick (12px) for visibility
**Desktop:** Thin (4px) or standard (8px)
**Dark Mode:** Light Matcha fill (#6BCB94), light track

---

## 🏭 ERP-Specific Guidelines

**Photo Upload (QC Mobile):**
- Linear, standard 8px, Matcha fill
- Shows "Uploading... 45%" label
- Turns green at 100%, brief checkmark, then thumbnail

**Batch Processing (Desktop):**
- Linear, thick 12px, prominent
- Shows "Processing 125 of 250 orders (50%)"
- Updates every 500ms as batch progresses

**Production Dashboard (Widget):**
- Circular, 60px diameter, centered percentage
- Shows order completion "750/1000 (75%)"
- Updates when production recorded

---

## 🔗 Related Components

**Alternatives:**
- **Spinner:** Use for indeterminate duration
- **Stepper:** Use for multi-step workflows

---

## 📊 Implementation Checklist

- [ ] Linear height is 4px, 8px, or 12px
- [ ] Circular diameter is 40px, 60px, or 80px
- [ ] Border radius 999px (linear) for rounded ends
- [ ] Fill uses Matcha (#3F7D58) default
- [ ] Track uses light gray (#E5E5E5)
- [ ] Percentage displayed ("45%" or "45 of 100")
- [ ] Smooth transitions (200ms) between updates
- [ ] Turns amber at 90%+, green at 100%
- [ ] Screen reader: role="progressbar", aria-valuenow, aria-valuemin, aria-valuemax
- [ ] Updates every 100-500ms (not more frequently)
- [ ] Dark mode uses light Matcha (#6BCB94)
- [ ] Completion state shows briefly before removal

---

*Theme: Matcha Primary 🍵 Light Mode | Framework-Agnostic Specification*
