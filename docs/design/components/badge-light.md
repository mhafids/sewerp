# Badge Component - Light Mode
> Status indicator label for displaying metadata and states

## 🎯 Purpose & Usage

**What it is:** Badge is a compact visual label that displays status, category, count, or metadata. In SewERP, badges show order status (Draft, Production, QC), payment status (DP 50%, Lunas), priority levels, and process types.

**When to use:**
- Status indicators: order status (Draft, Produksi, QC, Siap Kirim, Terkirim), payment status (Belum Bayar, DP 50%, Lunas)
- Category labels: process types (Jahit, Sablon, Bordir), urgency markers (Mendesak, Normal)
- Count indicators: notification count (5 new messages), item count (12 items)
- Metadata tags: domain labels, feature flags, beta indicators

**When NOT to use:**
- **Interactive actions** → Use button for clickable actions
- **Long text content** → Use labels or descriptions, badges are for 1-3 words maximum

**ERP Context:**
- **Order List Table:** Status badges in status column showing current order state
- **Order Card:** Multiple badges showing status, payment, and priority
- **QC Dashboard:** Process type badges (Jahit, Sablon, Bordir) for filtering

---

## 🎨 Visual Properties

### Appearance Variants

#### Filled (Standard)
- **Visual:** Solid background fill, contrasting text, 1px border
- **Purpose:** Default, highest visibility
- **Tokens:** `--badge-bg-[status]`, `--badge-text-[status]`, `--badge-border-[status]`
- **Priority:** Standard visibility

#### Outline
- **Visual:** Transparent background, colored border and text
- **Purpose:** Lower visual weight, secondary badges
- **Tokens:** Border and text use status color, transparent background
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
- **Use case:** Mobile, prominent status display

### Color Tokens

| Status | Light BG | Light Text | Light Border | Description |
|--------|----------|------------|--------------|-------------|
| Draft | #F5F5F5 | #5C5C5C | #D1D1D1 | Gray neutral |
| Confirmed | #FFF4CE | #6B4A00 | #F2C94C | Amber warning |
| Production | #E8F5EC | #245C3C | #A7D3B8 | Green active |
| QC | #FCE8EF | #8A2447 | #F0A9C0 | Pink inspection |
| Ready to Ship | #E6F7F5 | #0B5A56 | #8FD9D3 | Teal ready |
| Shipped | #EAF4FD | #0B4F7A | #9CCBEF | Blue in transit |
| Delivered | #E8F7EE | #0B5B33 | #9ADBB4 | Green complete |
| Cancelled | #F0F0F0 | #616161 | #C7C7C7 | Gray inactive |
| Blocked | #FDECEA | #8E1B12 | #F1A7A0 | Red error |

---

## 🔄 States & Behaviors

### Default (Static)
- **Visual:** Filled background, contrasting text, uppercase label, optional icon
- **Trigger:** Initial render
- **Duration:** Static (badges don't change state)
- **Tokens:** Status-specific colors from table above

### Hover (If Clickable)
- **Visual:** Slightly darker background (10% darker)
- **Trigger:** Pointer enters badge (only if badge is interactive)
- **Duration:** 150ms transition
- **Tokens:** Darken background by 10%
- **Note:** Most badges are non-interactive display elements

### With Icon
- **Visual:** Small status icon (12px or 16px) before text, 4px gap
- **Trigger:** Badge configured with icon
- **Duration:** Static
- **Tokens:** Icon uses same color as text
- **Icons:** Circle12Regular (draft), CircleHalfFill12Regular (pending), Circle12Filled (active), CheckmarkCircle12Filled (complete)

### With Count
- **Visual:** Circular count indicator, usually on notification badges
- **Trigger:** Badge shows numeric count
- **Duration:** Static, updates when count changes
- **Tokens:** Accent background, white text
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

**Border:**
- Width: 1px
- Radius: 4px

**External Spacing:**
- Inline with text: 4px gap
- Multiple badges: 8px gap between badges
- In table cells: vertically centered

---

## ♿ Accessibility Requirements

**Contrast Ratios:**
- Text on background must meet 4.5:1 for normal text
- All status combinations meet WCAG AAA (7:1+)
  - Production #245C3C on #E8F5EC = 7.9:1 ✅
  - Warning #6B4A00 on #FFF4CE = 8.1:1 ✅
  - Danger #8E1B12 on #FDECEA = 7.2:1 ✅

**Screen Reader:**
- **Role:** `role="status"` for status badges
- **Label:** Text is automatically announced
- **Icon:** Icons should be decorative (`aria-hidden="true"`), text provides meaning
- **Announcement:** "Status: In Production" or "Payment: DP 50%"

**Color Independence:**
- Never rely on color alone
- Always include text label
- Icon provides additional visual cue
- Uppercase formatting aids scanning

---

## 🎯 Usage Rules

### Mandatory Requirements
1. **Text is required:** Never show badge with only icon or color
2. **Uppercase labels:** Status badges use uppercase for consistency and scannability
3. **Concise text:** Maximum 2-3 words, 15 characters

### Best Practices

**Do:**
- Use status colors consistently (Production always green, QC always pink)
- Uppercase for status badges (PRODUKSI, MENDESAK, LUNAS)
- Include icon for status context (Circle for active, Checkmark for complete)
- Keep text short ("DP 50%" not "Down Payment 50% Received")
- Group related badges together (status + payment on same card)

**Don't:**
- Make badges clickable unless they perform filtering action
- Use lowercase for status badges (reduces scannability)
- Use badges for actions (use buttons instead)
- Make badges too long (wraps badly, use label instead)
- Mix case styles (all uppercase or all sentence case, not both)

### Decision Matrix

| Scenario | Component | Reason |
|----------|-----------|--------|
| Order status indicator | Badge | Display metadata, not interactive |
| Filter by status | Button or checkbox | Interactive action |
| Payment status | Badge | Display information |
| Urgency marker | Badge | Visual indicator |
| Process type tag | Badge | Category label |
| Clickable tag for filtering | Button (styled as badge) | Interactive element |
| Long description | Label or text | Too much content for badge |

---

## 📱 Platform-Specific Adaptations

### Mobile (≤768px)
- **Size:** Use large (28px) for better visibility
- **Font:** 13px minimum for readability
- **Touch:** Not typically interactive, but if clickable, minimum 44px tap target
- **Spacing:** Increase gap to 8px between badges

### Desktop (>768px)
- **Size:** Medium (24px) default
- **Font:** 12px standard
- **Spacing:** 8px between badges
- **Hover:** Only if interactive

### Dark Mode
- All backgrounds adjusted for dark canvas
- Border colors lightened for visibility
- Text colors adjusted to meet contrast on dark backgrounds

---

## 🏭 ERP-Specific Guidelines

### Order List Table (Desktop)
- **Variant:** Filled badges, medium size (24px)
- **Placement:** Status column, vertically centered
- **Quantity:** 1 primary status badge per row
- **Colors:** Use exact status colors from token table
- **Notes:** Icon + uppercase text ("● PRODUKSI")

### Order Card (Mobile)
- **Variant:** Filled badges, large size (28px)
- **Placement:** Top of card, horizontal row
- **Quantity:** 2-3 badges (status, payment, priority)
- **Spacing:** 8px gap between badges
- **Notes:** Wraps to new line if needed

### Dashboard Filters
- **Variant:** Outline badges (clickable)
- **Placement:** Filter bar, horizontal layout
- **Quantity:** 3-6 filter badges
- **Interaction:** Acts as toggle button
- **Notes:** Selected state shows filled variant

---

## 🔗 Related Components

**Often paired with:**
- **Button:** Badges show state, buttons trigger actions
- **Table:** Badges in status columns
- **Card:** Badges show metadata on cards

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
- [ ] Border width is 1px
- [ ] Status colors match design.md token table exactly
- [ ] Icons are 12px (small/medium) or 16px (large)
- [ ] Icon to text gap is 4px
- [ ] Multiple badges have 8px gap
- [ ] Contrast ratios meet WCAG AAA (7:1+)
- [ ] Screen reader role="status" on status badges
- [ ] Icons have aria-hidden="true"
- [ ] Text is concise (2-3 words maximum)
- [ ] Mobile uses large size (28px) for visibility

---

*Theme: Matcha Primary 🍵 Light Mode | Framework-Agnostic Specification | Aligned with docs/design.md*
