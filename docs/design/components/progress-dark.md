# Progress Component - Dark Mode
> Visual indicator showing completion percentage of determinate operations

## 🎯 Purpose & Usage

**What it is:** Progress component shows completion percentage for operations with known duration in dark mode. In SewERP, progress bars show file uploads, batch processing, production completion during night shifts.

**When to use:**
- Night shift file uploads with percentage
- Evening batch operations (processing orders)
- Multi-step workflows in dark mode
- Production progress during night operations

**When NOT to use:**
- **Unknown duration** → Use spinner for indeterminate operations

**ERP Context:**
- **Night QC Photo Upload:** Linear progress bar with light fill
- **Evening Batch Processing:** Progress bar for bulk operations
- **Production Dashboard Night:** Circular progress with high contrast

---

## 🎨 Visual Properties

### Appearance Variants

#### Linear (Standard)
- **Visual:** Horizontal bar, light filled portion shows progress on dark background
- **Purpose:** Default for most progress indicators
- **Tokens:** `--progress-track` (rgba(255,255,255,0.14)), `--progress-fill` (#6BCB94 light Matcha)

#### Circular (Alternative)
- **Visual:** Circular ring, light arc fills clockwise, centered percentage
- **Purpose:** Compact display, dashboard widgets
- **Tokens:** Same as linear, circular SVG rendering

### Size Options

#### Thin (4px)
- **Height:** 4px track
- **Use case:** Subtle progress indicators

#### Standard (8px)
- **Height:** 8px track
- **Use case:** Default, file uploads, standard operations

#### Thick (12px)
- **Height:** 12px track
- **Use case:** Prominent progress, high visibility

### Color Tokens

| Element | Light | Dark | Description |
|---------|-------|------|-------------|
| Track | #E5E5E5 | rgba(255,255,255,0.14) | Light track on dark |
| Fill | #3F7D58 | #6BCB94 | Light Matcha progress fill |
| Fill (warning) | #F59E0B | #F2C94C | Light amber at 90%+ |
| Fill (success) | #16A34A | #6BCB94 | Light green at 100% |
| Text | #1A1A1A | #FFFFFF | White percentage label |

---

## 🔄 States & Behaviors

### In Progress (0-99%)
- **Visual:** Partial light fill, animates smoothly
- **Trigger:** Operation ongoing
- **Duration:** Updates every 100-500ms
- **Tokens:** Light Matcha fill (#6BCB94)

### Near Complete (90-99%)
- **Visual:** Fill turns light amber
- **Trigger:** Percentage >= 90%
- **Duration:** Until 100%
- **Tokens:** Light amber fill (#F2C94C)

### Complete (100%)
- **Visual:** Full bar, light green, may show checkmark
- **Trigger:** Operation complete
- **Duration:** 2000ms, then remove
- **Tokens:** Light green success fill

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
- Linear: Above or beside bar, 4px gap, white text
- Circular: Centered inside circle, white text

**External Spacing:**
- Above/below content: 8px gap
- With label: Label, 4px gap, progress bar

---

## ♿ Accessibility Requirements

**Contrast:** Light fill on dark track meets contrast requirements
**Screen Reader:** `role="progressbar"`, `aria-valuenow`, `aria-valuemin="0"`, `aria-valuemax="100"`
**Announcement:** Announces percentage at 25%, 50%, 75%, 100%

---

## 🎯 Usage Rules

### Mandatory Requirements
1. **Show percentage:** Always display current percentage
2. **Smooth updates:** Animate fill changes
3. **High contrast:** Use light fills on dark backgrounds

### Best Practices

**Do:**
- Use light Matcha (#6BCB94) for high contrast
- Show percentage text in white
- Animate smoothly (200ms transitions)
- Turn light green at 100%

**Don't:**
- Use dark fills on dark backgrounds
- Update too frequently (<100ms)
- Forget completion feedback

---

## 📱 Platform-Specific Adaptations

**Mobile:** Standard (8px) or thick (12px) for night visibility
**Desktop:** Thin (4px) or standard (8px)
**Dark Mode:** Light Matcha fill, light track, high contrast

---

## 🏭 ERP-Specific Guidelines

**Night QC Photo Upload:**
- Linear, standard 8px, light Matcha fill
- Shows "Uploading... 45%" in white
- High contrast for night shift tablets

**Evening Batch Processing:**
- Linear, thick 12px, prominent light fill
- Shows "Processing 125 of 250 orders (50%)"
- Updates every 500ms

**Production Dashboard Night:**
- Circular, 60px, centered white percentage
- Shows order completion "750/1000 (75%)"
- Light Matcha arc on dark background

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
- [ ] Fill uses light Matcha (#6BCB94) in dark mode
- [ ] Track uses light translucent (rgba(255,255,255,0.14))
- [ ] Percentage displayed in white (#FFFFFF)
- [ ] Smooth transitions (200ms) between updates
- [ ] Turns light amber at 90%+, light green at 100%
- [ ] Screen reader: role="progressbar" with aria attributes
- [ ] Updates every 100-500ms
- [ ] High contrast verified for night operations
- [ ] Completion state shows briefly before removal

---

*Theme: Matcha Primary 🍵 Dark Mode | Framework-Agnostic Specification*
*High contrast light fills for night shift visibility*
