# Spinner Component - Light Mode
> Animated loading indicator for indeterminate-duration operations

## 🎯 Purpose & Usage

**What it is:** Spinner is an animated circular indicator that communicates an ongoing process without a known completion time. In SewERP, spinners indicate data loading, form submission, validation checks, and report generation.

**When to use:**
- Indeterminate loading: fetching order data, loading dashboard, retrieving customer list
- Async operations: saving form data, processing payment, validating QC checklist
- Background tasks: generating reports, sending notifications, uploading images

**When NOT to use:**
- **Known progress percentage** → Use progress bar component for file uploads, batch operations with completion percentage
- **Instant operations** → Don't show spinner for operations completing in <300ms (causes flicker)

**ERP Context:**
- **Order List (Desktop):** Small spinner in table row during inline edit save, medium spinner overlay while loading order data
- **Form Submission (Mobile):** Large spinner with "Menyimpan pesanan..." text during order creation
- **Dashboard (Desktop):** Medium spinners in KPI cards during data refresh

---

## 🎨 Visual Properties

### Appearance Variants

#### Circular (Standard)
- **Visual:** Rotating circular arc (270° visible, 90° gap), Matcha accent color, smooth linear rotation
- **Purpose:** Default for all loading scenarios
- **Tokens:** `--spinner-color-primary` (Matcha #3F7D58), 2-4px stroke width depending on size
- **Priority:** Standard visual weight, non-intrusive but visible

### Size Options

#### Small (16px)
- **Height:** 16px diameter
- **Stroke:** 2px width
- **Font:** 12px / 16px label text if present
- **Icon:** N/A (spinner is the icon)
- **Use case:** Inline with text, button loading state, table cell updates

#### Medium (20px)
- **Height:** 20px diameter
- **Stroke:** 2.5px width
- **Font:** 14px / 20px label text if present
- **Icon:** N/A
- **Use case:** Default size, form loading, card loading, most async operations

#### Large (32px)
- **Height:** 32px diameter
- **Stroke:** 3px width
- **Font:** 16px / 22px label text if present
- **Icon:** N/A
- **Use case:** Page-level loading, full-screen overlays, mobile primary loaders

#### Extra Large (48px)
- **Height:** 48px diameter
- **Stroke:** 4px width
- **Font:** 20px / 28px label text if present
- **Icon:** N/A
- **Use case:** Full-screen loading splash, initial app load, large empty states

### Color Tokens

| Element | Light Token | Dark Token | Description |
|---------|-------------|------------|--------------|
| Primary stroke | `--spinner-color-primary` (#3F7D58) | `--spinner-color-primary` (#6BCB94) | Matcha accent, animated arc |
| Track (optional) | `--spinner-color-secondary` (rgba(63,125,88,0.3)) | `--spinner-color-secondary` (rgba(107,203,148,0.3)) | Subtle background circle |
| On accent background | `--spinner-color-on-accent` (#FFFFFF) | `--spinner-color-on-accent` (#0B120F) | White spinner on Matcha button |
| Domain: Ordering | `--spinner-color-ordering` (#3F7D58) | `--spinner-color-ordering` (#6BCB94) | Matcha for order operations |
| Domain: Production | `--spinner-color-production` (#9A5B00) | `--spinner-color-production` (#F2C94C) | Amber for production tasks |
| Domain: QC | `--spinner-color-qc` (#B8325C) | `--spinner-color-qc` (#F48FB1) | Sakura for QC operations |
| Domain: Fulfillment | `--spinner-color-fulfillment` (#0F6E6A) | `--spinner-color-fulfillment` (#5FD3C8) | Teal for shipping operations |
| Label text | `--color-text-primary` (#1A1A1A) | `--color-text-primary` (#FFFFFF) | Accompanying text |

---

## 🔄 States & Behaviors

### Active (Spinning)
- **Visual:** Circular arc rotates continuously at 360° per 1000ms, smooth linear animation
- **Trigger:** Operation starts (fetch begins, form submits, validation runs)
- **Duration:** Continuous until operation completes or times out (recommend 30s max timeout)
- **Tokens:** `--spinner-color-primary`, rotation animation linear 1000ms infinite

### Completed (Hidden)
- **Visual:** Spinner disappears, replaced by content or success indicator
- **Trigger:** Operation completes successfully
- **Duration:** Instant removal or 100ms fade-out
- **Tokens:** Opacity 0 or display none

### Error (Replaced)
- **Visual:** Spinner disappears, replaced by error icon and message
- **Trigger:** Operation fails
- **Duration:** Instant replacement
- **Tokens:** Spinner removed, error state shown instead

### Reduced Motion
- **Visual:** Spinner becomes static pulsing circle or simple dot, no rotation
- **Trigger:** User enables "prefers-reduced-motion" system setting
- **Duration:** Static or slow pulse (2000ms cycle)
- **Tokens:** Same colors, no rotation, optional opacity pulse 0.4 to 1.0

---

## 📐 Layout & Spacing

**Spinner Sizes:**
- Small: 16px diameter, 2px stroke
- Medium: 20px diameter, 2.5px stroke
- Large: 32px diameter, 3px stroke
- Extra Large: 48px diameter, 4px stroke

**Label Spacing:**
- Horizontal layout: 8px gap between spinner and label text
- Vertical layout: 12px gap between spinner above and label below

**Centering:**
- Inline spinners: vertically aligned with adjacent text baseline
- Overlay spinners: centered both horizontally and vertically in container
- Full-screen spinners: centered in viewport

**External Spacing:**
- Inline with text: no additional margin
- Standalone with label: 12px vertical gap between spinner and text
- Overlay: 24px padding from container edges

**Container:**
- Inline: no container needed
- Overlay: semi-transparent scrim (rgba(0,0,0,0.24)) behind spinner and label
- Full-screen: opaque surface background with spinner and label centered

---

## ♿ Accessibility Requirements

**Contrast Ratios:**
- Spinner stroke must meet 3:1 against background (UI component contrast)
  - Matcha #3F7D58 on White #FFFFFF = 4.5:1 ✅
- Label text must meet 4.5:1
  - Text #1A1A1A on White #FFFFFF = 17.4:1 ✅

**Keyboard Navigation:**
- Spinners are non-interactive, no keyboard focus
- Underlying content should remain keyboard-accessible if possible

**Screen Reader:**
- **Role:** `role="status"` or `role="alert"` for critical operations
- **Label:** `aria-label="Loading order data"` or `aria-labelledby` referencing visible text
- **Live region:** `aria-live="polite"` to announce loading state changes
- **Busy state:** `aria-busy="true"` on container while loading
- **Announcement:** "Loading order data" announced when spinner appears; "Loading complete" when removed

**Reduced Motion:**
- Respect `prefers-reduced-motion` media query
- Replace rotation with static pulsing or non-animated indicator
- Never spin indefinitely without respecting motion preferences

---

## 🎯 Usage Rules

### Mandatory Requirements
1. **Always provide label:** Never show spinner without accompanying text ("Loading...", "Saving order...", "Processing payment...")
2. **Set timeout:** Don't spin indefinitely; timeout after 30 seconds and show error or retry option
3. **Respect reduced motion:** Provide static or slow-pulse alternative for users with motion sensitivity

### Best Practices

**Do:**
- Use specific loading messages ("Menyimpan pesanan..." not just "Loading...")
- Choose size appropriate to context (small inline, medium default, large page-level)
- Show spinner immediately when operation starts (don't wait for 300ms threshold)
- Remove spinner immediately when operation completes
- Use domain colors for context (Amber for production operations, Sakura for QC)
- Center spinner in its container (horizontal and vertical alignment)
- Provide scrim overlay for page-level spinners (prevents interaction with stale content)

**Don't:**
- Use spinner for operations with known progress (use progress bar instead)
- Show spinner for operations completing in <300ms (causes visual flicker)
- Use multiple spinners on same screen (consolidate to single loading state)
- Block entire UI unless absolutely necessary
- Forget to remove spinner on error (replace with error message)
- Spin forever without timeout (30s maximum recommended)
- Use spinner as decoration (only for actual loading states)

### Decision Matrix

| Scenario | Component | Size | Location |
|----------|-----------|------|----------|
| Table row inline edit saving | Spinner | Small 16px | In-cell, replaces edit button |
| Form submission | Spinner | Large 32px | Overlay center, with label |
| Dashboard KPI card loading | Spinner | Medium 20px | Card center |
| Page-level data fetch | Spinner | Large 32px | Page center overlay |
| Button async action | Spinner | Small 16px | Inside button, text becomes transparent |
| File upload with percentage | Progress bar | N/A | Below upload field |
| Initial app load | Spinner | Extra Large 48px | Full-screen center |

---

## 📱 Platform-Specific Adaptations

### Mobile (≤768px viewport)
- **Size:** Prefer large (32px) or extra large (48px) for better visibility under factory lighting
- **Label font:** 16px minimum for readability
- **Full-screen:** Use opaque surface background, not semi-transparent overlay
- **Timeout:** Shorter timeouts (20s) for mobile connections

### Desktop (>768px viewport)
- **Size:** Medium (20px) default, small (16px) inline, large (32px) for page-level
- **Label font:** 14px standard
- **Overlay:** Semi-transparent scrim (rgba(0,0,0,0.24)) behind spinner

### Dark Mode
- **Spinner stroke:** Light Matcha (#6BCB94) instead of dark Matcha for visibility
- **Label text:** White (#FFFFFF)
- **Track:** Light translucent (rgba(107,203,148,0.3))
- **On accent:** Dark text (#0B120F) on light Matcha background
- **Scrim:** Increased opacity (rgba(0,0,0,0.48)) for dark mode overlays

---

## 🏭 ERP-Specific Guidelines

### Order List Table (Desktop)
- **Variant:** Small spinner (16px)
- **Size:** 16px diameter, 2px stroke
- **Placement:** In table cell during inline edit save, replaces action button temporarily
- **Quantity:** 1 per active operation (never multiple spinners in table)
- **Notes:** Use Matcha color; show for duration of save operation; replace with success checkmark or error icon on completion

### Form Submission (Mobile)
- **Variant:** Large spinner (32px) with label
- **Size:** 32px diameter, 3px stroke, 16px label text
- **Placement:** Full-screen overlay, centered vertically and horizontally
- **Quantity:** 1 per form submission
- **Notes:** Opaque white background, "Menyimpan pesanan..." label below spinner, disable all form interaction during submission

### Dashboard KPI Refresh (Desktop)
- **Variant:** Medium spinner (20px)
- **Size:** 20px diameter, 2.5px stroke
- **Placement:** Centered in KPI card, replaces stale data
- **Quantity:** 1-4 (one per card refreshing)
- **Notes:** Domain-specific colors (Ordering Matcha, Production Amber, QC Sakura); cards refresh independently

---

## 🔗 Related Components

**Often paired with:**
- **Progress Bar:** Use progress bar for determinate operations (file uploads, batch processing); use spinner for indeterminate
- **Skeleton Content:** Use skeleton loaders for initial page load; use spinner for subsequent refresh operations
- **Button:** Spinner inside button during async action (button disabled, spinner replaces icon, text visible or transparent)

**Component alternatives:**
- **Progress Bar:** Use when completion percentage is known (file uploads, multi-step processes)
- **Skeleton Loader:** Use for initial content load to show page structure before data arrives
- **Pulsing Dot:** Use for subtle background sync indicators (less intrusive than spinner)

**When to choose spinner vs alternatives:**
- Spinner → Indeterminate duration, explicit user action triggered load, prominent loading state needed
- Progress bar → Determinate duration, known percentage, file uploads, batch operations
- Skeleton → Initial page load, showing content structure before data loads
- Pulsing dot → Background sync, subtle auto-refresh, non-critical updates

---

## 📊 Implementation Checklist

- [ ] Spinner sizes are 16px (small), 20px (medium), 32px (large), 48px (extra large)
- [ ] Stroke width scales with size (2px, 2.5px, 3px, 4px)
- [ ] Every spinner has accompanying label text (never spinner alone)
- [ ] Label uses `aria-label` or `aria-labelledby` for screen readers
- [ ] Container has `role="status"` and `aria-busy="true"` while loading
- [ ] Rotation animation is smooth linear (360° per 1000ms)
- [ ] Reduced motion alternative provided (static pulse, no rotation)
- [ ] Spinner removed immediately on operation complete (success or error)
- [ ] Timeout set (maximum 30 seconds), error shown if exceeded
- [ ] Dark mode uses light Matcha (#6BCB94) for visibility
- [ ] Overlay spinners use semi-transparent scrim (rgba(0,0,0,0.24))
- [ ] Mobile spinners are larger (32px minimum) for visibility
- [ ] Domain-specific colors used where appropriate (Ordering, Production, QC, Fulfillment)
- [ ] Spinner contrast meets 3:1 minimum against background

---

*Theme: Matcha Primary 🍵 Light Mode | Framework-Agnostic Specification | Aligned with docs/design.md*
