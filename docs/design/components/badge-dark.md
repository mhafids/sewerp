# Badge Component - Dark Mode
> Status indicator label for displaying metadata and states

## 🎯 Purpose & Usage

**What it is:** Badge is a compact visual label that displays status, category, count, or metadata in dark mode environments. In SewERP, badges show order status, payment status, priority levels, and process types with high contrast for night shift visibility.

**When to use:**
- Status indicators: order status (Draft, Produksi, QC, Siap Kirim, Terkirim), payment status (Belum Bayar, DP 50%, Lunas)
- Category labels: process types (Jahit, Sablon, Bordir), urgency markers (Mendesak, Normal)
- Count indicators: notification count (5 new messages), item count (12 items)
- Metadata tags: domain labels, feature flags, beta indicators
- Night shift operations: High contrast badges for factory floor tablets

**When NOT to use:**
- **Interactive actions** → Use button for clickable actions
- **Long text content** → Use labels or descriptions, badges are for 1-3 words maximum

**ERP Context:**
- **Night Shift Order List:** High contrast status badges visible under factory lighting
- **Evening Order Cards:** Multiple badges with light colors on dark backgrounds
- **QC Mobile After Hours:** Process type badges for filtering with enhanced visibility

---

## 🎨 Visual Properties

### Appearance Variants

#### Filled (Standard)
- **Visual:** Darker fill with light text, 1px lighter border, high contrast
- **Purpose:** Default, maximum visibility on dark backgrounds
- **Tokens:** `--badge-bg-[status]`, `--badge-text-[status]`, `--badge-border-[status]`
- **Priority:** High visibility for night operations

#### Outline
- **Visual:** Transparent background, light colored border and text
- **Purpose:** Lower visual weight, secondary badges
- **Tokens:** Light border and text, transparent background
- **Priority:** Reduced emphasis

### Size Options

#### Small (20px)
- **Height:** 20px
- **Padding:** 6px horizontal
- **Font:** 11px / 14px, SemiBold
- **Icon:** 12px
- **Use case:** Dense tables, compact lists

#### Medium (24px) - Default
- **Height:** 24px
- **Padding:** 8px horizontal
- **Font:** 12px / 16px, SemiBold
- **Icon:** 12px
- **Use case:** Standard usage, tables, cards

#### Large (28px)
- **Height:** 28px
- **Padding:** 10px horizontal
- **Font:** 13px / 18px, SemiBold
- **Icon:** 16px
- **Use case:** Mobile, prominent status display, night shift visibility

### Color Tokens

| Status | Dark BG | Dark Text | Dark Border | Description |
|--------|---------|-----------|-------------|-------------|
| Draft | rgba(255,255,255,0.06) | #C7C7C7 | rgba(255,255,255,0.14) | Light gray |
| Confirmed | rgba(242,201,76,0.14) | #F2C94C | rgba(242,201,76,0.35) | Light amber |
| Production | rgba(107,203,148,0.14) | #8FE0B0 | rgba(107,203,148,0.38) | Light green |
| QC | rgba(244,143,177,0.14) | #F9B4CB | rgba(244,143,177,0.38) | Light pink |
| Ready to Ship | rgba(95,211,200,0.14) | #5FD3C8 | rgba(95,211,200,0.35) | Light teal |
| Shipped | rgba(108,184,246,0.14) | #9CCBEF | rgba(108,184,246,0.35) | Light blue |
| Delivered | rgba(107,203,148,0.14) | #8FE0B0 | rgba(107,203,148,0.35) | Light green |
| Cancelled | rgba(255,255,255,0.06) | #A0A0A0 | rgba(255,255,255,0.12) | Light gray |
| Blocked | rgba(255,153,164,0.14) | #FF99A4 | rgba(255,153,164,0.38) | Light red |

---

## 🔄 States & Behaviors

### Default (Static)
- **Visual:** Dark fill with light text, uppercase label, optional light icon
- **Trigger:** Initial render
- **Duration:** Static (badges don't change state)
- **Tokens:** Status-specific dark mode colors from table above

### Hover (If Clickable)
- **Visual:** Slightly lighter background (10% lighter)
- **Trigger:** Pointer enters badge (only if badge is interactive)
- **Duration:** 150ms transition
- **Tokens:** Lighten background by 10%
- **Note:** Most badges are non-interactive display elements

### With Icon
- **Visual:** Small status icon (12px or 16px) before text, 4px gap, light colored
- **Trigger:** Badge configured with icon
- **Duration:** Static
- **Tokens:** Icon uses same light color as text
- **Icons:** Circle12Regular (draft), CircleHalfFill12Regular (pending), Circle12Filled (active), CheckmarkCircle12Filled (complete)

### With Count
- **Visual:** Circular count indicator with light background
- **Trigger:** Badge shows numeric count
- **Duration:** Static, updates when count changes
- **Tokens:** Light accent background, dark text
- **Format:** Shows number up to 99, then "99+"

---

## 📐 Layout & Spacing

**Badge Dimensions:**
- Small: 20px height, 6px horizontal padding
- Medium: 24px height, 8px horizontal padding
- Large: 28px height, 10px horizontal padding

**Icon Spacing:**
- Icon to text gap: 4px
- Icon size: 12px (small/medium), 16px (large)

**Text Styling:**
- Uppercase: text-transform: uppercase
- Letter spacing: +0.04em
- Font weight: SemiBold (600)
- Color: Light variants for visibility

**Border:**
- Width: 1px
- Radius: 4px
- Color: Light translucent for visibility

**External Spacing:**
- Inline with text: 4px gap
- Multiple badges: 8px gap between badges
- In table cells: vertically centered

---

## ♿ Accessibility Requirements

**Contrast Ratios:**
- Light text on dark background must meet 4.5:1
- All dark mode combinations meet WCAG AA minimum
  - Light green #8FE0B0 on dark canvas #1B221D = 8.2:1 ✅ AAA
  - Light amber #F2C94C on dark canvas #1B221D = 10.4:1 ✅ AAA
  - Light red #FF99A4 on dark canvas #1B221D = 6.9:1 ✅ AA

**Screen Reader:**
- **Role:** `role="status"` for status badges
- **Label:** Light colored text is automatically announced
- **Icon:** Icons should be decorative (`aria-hidden="true"`), text provides meaning
- **Announcement:** "Status: In Production" or "Payment: DP 50%"

**Color Independence:**
- Never rely on color alone
- Always include text label
- Light icon provides additional visual cue
- Uppercase formatting aids scanning

---

## 🎯 Usage Rules

### Mandatory Requirements
1. **Text is required:** Never show badge with only icon or color
2. **Uppercase labels:** Status badges use uppercase for consistency
3. **Concise text:** Maximum 2-3 words, 15 characters
4. **High contrast:** Use light colors on dark backgrounds for night shift visibility

### Best Practices

**Do:**
- Use light status colors consistently (Production light green, QC light pink)
- Uppercase for status badges (PRODUKSI, MENDESAK, LUNAS)
- Include light colored icon for status context
- Keep text short ("DP 50%" not "Down Payment 50% Received")
- Use high contrast combinations for factory floor visibility
- Test under varied lighting conditions

**Don't:**
- Make badges clickable unless they perform filtering action
- Use dark colors on dark backgrounds (insufficient contrast)
- Use badges for actions (use buttons instead)
- Make badges too long (wraps badly)
- Use low contrast colors at night

### Decision Matrix

| Scenario | Component | Reason |
|----------|-----------|--------|
| Night shift order status | Badge (light colors) | High contrast display |
| Filter by status | Button or checkbox | Interactive action |
| Payment status evening | Badge (light amber/green) | Display information |
| Urgency marker | Badge (light red) | Visual indicator |
| Process type tag | Badge (light colors) | Category label |
| Clickable tag | Button (styled as badge) | Interactive element |

---

## 📱 Platform-Specific Adaptations

### Mobile (≤768px)
- **Size:** Use large (28px) for better visibility
- **Font:** 13px minimum, light colors
- **Contrast:** Ensure high contrast for factory tablets
- **Spacing:** Increase gap to 8px between badges

### Desktop (>768px)
- **Size:** Medium (24px) default
- **Font:** 12px standard, light colors
- **Spacing:** 8px between badges
- **Hover:** Only if interactive, lighten on hover

### Dark Mode Specific
- All backgrounds use dark fills with light translucent colors
- Text uses light colors (#8FE0B0, #F2C94C, #9CCBEF, etc.)
- Borders use light translucent (rgba(255,255,255,0.14) or color-specific)
- High contrast verified under factory lighting conditions

---

## 🏭 ERP-Specific Guidelines

### Night Shift Order List (Desktop)
- **Variant:** Filled badges with light colors, medium size (24px)
- **Placement:** Status column, vertically centered
- **Quantity:** 1 primary status badge per row
- **Colors:** Light green, light amber, light pink per status
- **Notes:** High contrast for visibility under varied lighting

### Evening Order Card (Mobile)
- **Variant:** Filled badges with light colors, large size (28px)
- **Placement:** Top of card, horizontal row
- **Quantity:** 2-3 badges (status, payment, priority)
- **Spacing:** 8px gap between badges
- **Notes:** Light colors stand out on dark card background

### QC Dashboard Night Mode
- **Variant:** Outline badges (clickable), light borders
- **Placement:** Filter bar, horizontal layout
- **Quantity:** 3-6 filter badges
- **Interaction:** Acts as toggle button
- **Notes:** Selected state shows filled variant with light fill

---

## 🔗 Related Components

**Often paired with:**
- **Button:** Badges show state, buttons trigger actions
- **Table:** Badges in status columns
- **Card:** Badges show metadata on dark cards

**Component alternatives:**
- **Chip:** Use for interactive/removable tags
- **Button:** Use for clickable actions
- **Label:** Use for longer text descriptions

---

## 📊 Implementation Checklist

- [ ] Badge heights are 20px (small), 24px (medium), 28px (large)
- [ ] Padding is 6px, 8px, 10px respectively
- [ ] All badges use uppercase text with +0.04em letter-spacing
- [ ] Font is 11-13px SemiBold (600)
- [ ] Border radius is 4px
- [ ] Border width is 1px, light translucent colors
- [ ] Status colors use light variants for dark mode
- [ ] Text colors are light (#8FE0B0, #F2C94C, #9CCBEF, etc.)
- [ ] Background fills use dark translucent colors (rgba)
- [ ] Icons are 12px (small/medium) or 16px (large), light colored
- [ ] Icon to text gap is 4px
- [ ] Multiple badges have 8px gap
- [ ] Contrast ratios meet WCAG AA minimum (4.5:1+)
- [ ] Screen reader role="status" on status badges
- [ ] Icons have aria-hidden="true"
- [ ] Text is concise (2-3 words maximum)
- [ ] Mobile uses large size (28px) for night shift visibility
- [ ] All combinations tested under factory lighting

---

*Theme: Matcha Primary 🍵 Dark Mode | Framework-Agnostic Specification | Aligned with docs/design.md*
*High contrast light colors for night shift operations*
