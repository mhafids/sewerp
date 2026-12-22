# Spinner Component - Dark Mode
> Animated loading indicator for indeterminate-duration operations

## 🎯 Purpose & Usage

**What it is:** Spinner is an animated circular indicator that communicates an ongoing process without a known completion time. In SewERP, spinners indicate data loading, form submission, validation checks, and report generation in dark mode environments.

**When to use:**
- Indeterminate loading: fetching order data at night shift, loading dashboard in dark mode, retrieving customer list
- Async operations: saving form data during evening operations, processing payment, validating QC checklist
- Background tasks: generating end-of-day reports, sending notifications, uploading defect photos
- Night shift operations: factory floor tablets running in dark mode, QC mobile apps after hours

**When NOT to use:**
- **Known progress percentage** → Use progress bar component for file uploads, batch operations with completion percentage
- **Instant operations** → Don't show spinner for operations completing in <300ms (causes flicker)
- **Determinate processes** → Use progress bar when you can show 25%, 50%, 75% completion

**ERP Context:**
- **Night Shift Order List (Desktop):** Small light Matcha spinner in table row during inline edit save, medium spinner overlay while loading order data
- **Evening Form Submission (Mobile):** Large light spinner with "Menyimpan pesanan..." text during order creation on factory floor tablets
- **Dashboard Auto-Refresh (Desktop):** Medium spinners in KPI cards during night shift data refresh, light Matcha stands out on dark canvas
- **QC Mobile App (After Hours):** Large spinner during defect photo upload, light accent visible under factory lighting

---

## 🎨 Visual Properties

### Appearance Variants

#### Circular (Standard)
- **Visual:** Rotating circular arc (270° visible, 90° gap), light Matcha accent color, smooth linear rotation, visible on dark canvas
- **Purpose:** Default for all loading scenarios in dark mode
- **Tokens:** `--spinner-color-primary` (light Matcha #6BCB94), 2-4px stroke width depending on size, high contrast against dark surface
- **Priority:** Standard visual weight, non-intrusive but highly visible in dark environments

#### With Track (Optional Background)
- **Visual:** Full circle background track in translucent light Matcha, animated arc on top
- **Purpose:** Provides visual container reference, shows full circular path
- **Tokens:** Track uses `--spinner-color-secondary` (rgba(107,203,148,0.3)), arc uses `--spinner-color-primary`
- **Priority:** Slightly higher visual weight, useful for emphasizing loading state

#### On Accent Background
- **Visual:** Dark spinner on light Matcha background (button loading state)
- **Purpose:** Loading state within colored buttons or surfaces
- **Tokens:** `--spinner-color-on-accent` (dark #0B120F) for visibility on light Matcha
- **Priority:** Maintains contrast when spinner appears on accent-colored elements

#### Domain-Specific Colors
- **Visual:** Spinners match domain color schemes for context
- **Purpose:** Visual association with operation domain (Ordering, Production, QC, Fulfillment)
- **Tokens:** `--spinner-color-ordering` (light Matcha), `--spinner-color-production` (Amber), `--spinner-color-qc` (Sakura), `--spinner-color-fulfillment` (Teal)
- **Priority:** Contextual, helps users identify which subsystem is loading

### Size Options

#### Extra Small (12px) - New for Dense UI
- **Height:** 12px diameter
- **Stroke:** 1.5px width
- **Font:** 11px / 14px label text if present
- **Icon:** N/A (spinner is the icon)
- **Use case:** Dense tables, compact badges, micro-interactions, inline status indicators
- **Rotation speed:** 1200ms per full rotation (slightly faster for visibility at small size)
- **Accessibility note:** May not meet visibility requirements; use sparingly, always with label

#### Small (16px)
- **Height:** 16px diameter
- **Stroke:** 2px width
- **Font:** 12px / 16px label text if present (light color #C7C7C7)
- **Icon:** N/A
- **Use case:** Inline with text, button loading state, table cell updates, secondary actions
- **Rotation speed:** 1000ms per full rotation
- **Visibility:** Good visibility on dark backgrounds, light Matcha stands out

#### Medium (20px) - Default
- **Height:** 20px diameter
- **Stroke:** 2.5px width
- **Font:** 14px / 20px label text if present (light color #C7C7C7)
- **Icon:** N/A
- **Use case:** Default size, form loading, card loading, most async operations, standard loading states
- **Rotation speed:** 1000ms per full rotation
- **Visibility:** Excellent visibility, recommended default for dark mode

#### Large (32px)
- **Height:** 32px diameter
- **Stroke:** 3px width
- **Font:** 16px / 22px label text if present (white #FFFFFF)
- **Icon:** N/A
- **Use case:** Page-level loading, full-screen overlays, mobile primary loaders, prominent operations
- **Rotation speed:** 1000ms per full rotation
- **Visibility:** High visibility even under poor lighting, excellent for factory floor

#### Extra Large (48px)
- **Height:** 48px diameter
- **Stroke:** 4px width
- **Font:** 20px / 28px label text if present (white #FFFFFF)
- **Icon:** N/A
- **Use case:** Full-screen loading splash, initial app load, large empty states, critical operations
- **Rotation speed:** 1000ms per full rotation
- **Visibility:** Maximum visibility, suitable for distant viewing on factory floor displays

#### Jumbo (64px) - Special Cases
- **Height:** 64px diameter
- **Stroke:** 5px width
- **Font:** 24px / 32px label text if present (white #FFFFFF)
- **Icon:** N/A
- **Use case:** Large displays, kiosk modes, presentation screens, lobby displays
- **Rotation speed:** 1200ms per full rotation (slower for smooth appearance at large size)
- **Visibility:** Visible from across room, suitable for public displays

### Color Tokens

| Element | Light Token | Dark Token | Description |
|---------|-------------|------------|--------------|
| Primary stroke | `--spinner-color-primary` (#3F7D58) | `--spinner-color-primary` (#6BCB94) | Light Matcha accent, animated arc, high contrast on dark |
| Track (optional) | `--spinner-color-secondary` (rgba(63,125,88,0.3)) | `--spinner-color-secondary` (rgba(107,203,148,0.3)) | Subtle light background circle |
| On accent background | `--spinner-color-on-accent` (#FFFFFF) | `--spinner-color-on-accent` (#0B120F) | Dark spinner on light Matcha button |
| Domain: Ordering | `--spinner-color-ordering` (#3F7D58) | `--spinner-color-ordering` (#6BCB94) | Light Matcha for order operations |
| Domain: Production | `--spinner-color-production` (#9A5B00) | `--spinner-color-production` (#F2C94C) | Light Amber for production tasks |
| Domain: QC | `--spinner-color-qc` (#B8325C) | `--spinner-color-qc` (#F48FB1) | Light Sakura for QC operations |
| Domain: Fulfillment | `--spinner-color-fulfillment` (#0F6E6A) | `--spinner-color-fulfillment` (#5FD3C8) | Light Teal for shipping operations |
| Label text | `--color-text-primary` (#1A1A1A) | `--color-text-primary` (#FFFFFF) | White accompanying text |
| Label text secondary | `--color-text-secondary` (#5C5C5C) | `--color-text-secondary` (#C7C7C7) | Light gray for less critical text |
| Scrim overlay | rgba(0,0,0,0.24) | rgba(0,0,0,0.48) | Dark overlay behind spinner, increased opacity for dark mode |
| Surface background | `--color-bg-surface` (#FFFFFF) | `--color-bg-surface` (#2A332C) | Dark surface for spinner container |
| Canvas background | `--color-bg-canvas` (#F3F3F3) | `--color-bg-canvas` (#1B221D) | Dark canvas behind everything |

---

## 🔄 States & Behaviors

### Active (Spinning)
- **Visual:** Circular arc rotates continuously at 360° per 1000ms, smooth linear animation, light Matcha highly visible on dark canvas
- **Trigger:** Operation starts (fetch begins, form submits, validation runs)
- **Duration:** Continuous until operation completes or times out (recommend 30s max timeout, 20s for mobile)
- **Tokens:** `--spinner-color-primary` (#6BCB94), rotation animation linear 1000ms infinite
- **Accessibility:** Announced via `aria-live="polite"` region as "Loading [operation name]"
- **Performance:** GPU-accelerated transform animation, minimal CPU usage
- **Dark mode specific:** Light stroke remains highly visible even under varied factory lighting

### Completed (Hidden)
- **Visual:** Spinner disappears, replaced by content or success indicator
- **Trigger:** Operation completes successfully
- **Duration:** Instant removal or 100ms fade-out transition
- **Tokens:** Opacity 0 or display none, success state may show checkmark in light Matcha
- **Accessibility:** Announced as "Loading complete" or "[Operation] completed"
- **Transition:** Fade opacity from 1 to 0 over 100ms, then remove from DOM
- **Success indicator:** Optional checkmark icon (Checkmark20Filled) in light Matcha for 1000ms before content appears

### Error (Replaced)
- **Visual:** Spinner disappears, replaced by error icon (Warning20Filled or ErrorCircle20Filled) and message in light red
- **Trigger:** Operation fails (network error, validation failure, server error)
- **Duration:** Instant replacement
- **Tokens:** Spinner removed, error icon uses `--color-danger` (#FF99A4) light red for dark mode, error text in light red
- **Accessibility:** Announced as "Error: [specific message]" with `aria-live="assertive"`
- **Retry option:** Error state includes retry button or link, spinner reappears on retry
- **User action:** Clear call-to-action to resolve error or retry operation

### Timeout (Warning State)
- **Visual:** Spinner slows rotation (2000ms per rotation), changes to warning color (light amber), shows timeout message
- **Trigger:** Operation exceeds expected duration (e.g., 15s for fetch, 25s for submission)
- **Duration:** Continues until hard timeout (30s) or completion
- **Tokens:** `--color-warning` (#F2C94C) light amber, slower rotation indicates extended wait
- **Accessibility:** Announced as "Loading is taking longer than expected"
- **User feedback:** Message like "This is taking longer than usual..." with optional cancel button
- **Escape hatch:** Provide cancel/abort option if operation supports it

### Paused (Developer Tool)
- **Visual:** Spinner stops rotating, maintains current position, appears frozen
- **Trigger:** Pause attribute set (debugging, development, presentation mode)
- **Duration:** Until pause removed
- **Tokens:** Same colors, no animation, static position
- **Use case:** Development debugging, automated testing, screenshot capture
- **Not for production:** Paused spinners confuse users; only for development

### Reduced Motion
- **Visual:** Spinner becomes static pulsing circle or simple dot, no rotation, opacity pulses between 0.4 and 1.0
- **Trigger:** User enables "prefers-reduced-motion" system setting
- **Duration:** Static or slow pulse (2000ms cycle), never rotates
- **Tokens:** Same light Matcha color, no rotation animation, optional opacity pulse
- **Accessibility:** Respects user's motion sensitivity preferences
- **Alternative:** Some implementations show three pulsing dots instead of circle
- **Performance:** Lower CPU usage, respects battery/accessibility needs

### Loading Skeleton Hybrid
- **Visual:** Spinner appears above or alongside skeleton content placeholders
- **Trigger:** Initial page load where layout is known but data is loading
- **Duration:** Until content loads and replaces skeleton
- **Tokens:** Spinner in light Matcha, skeleton uses light translucent gray shapes
- **Context:** Dashboard cards, table rows, form sections
- **User benefit:** Shows page structure immediately while indicating active loading
- **Transition:** Skeleton fades out as real content fades in, spinner disappears

### Inline Context (Button/Input)
- **Visual:** Small 16px spinner replaces icon or appears next to text within interactive element
- **Trigger:** Async action triggered from button, input validation running
- **Duration:** Until action completes
- **Tokens:** Light Matcha on dark button, dark on light Matcha button (uses `--spinner-color-on-accent`)
- **Layout:** Button text may become transparent (spinner only) or remain visible (spinner + text)
- **Interaction:** Button disabled while spinner visible, cursor not-allowed
- **Size:** Always small (16px) to fit within button/input bounds

---

## 📐 Layout & Spacing

**Spinner Sizes:**
- Extra Small: 12px diameter, 1.5px stroke (dense UI only)
- Small: 16px diameter, 2px stroke (inline, buttons)
- Medium: 20px diameter, 2.5px stroke (default, cards)
- Large: 32px diameter, 3px stroke (page-level, mobile primary)
- Extra Large: 48px diameter, 4px stroke (full-screen, critical)
- Jumbo: 64px diameter, 5px stroke (displays, kiosks)

**Stroke Width Scaling:**
- Ratio: approximately 1/8 of diameter maintains visual consistency
- Minimum: 1.5px (12px spinner)
- Maximum: 5px (64px spinner)
- Stroke-linecap: round (smooth circle ends)
- Stroke-dasharray: creates 270° arc with 90° gap

**Label Spacing:**
- Horizontal layout: 12px gap between spinner and label text (spinner left, text right)
- Vertical layout: 16px gap between spinner above and label below (centered alignment)
- Label position: Below for large/xlarge spinners, right for small/medium
- Label alignment: Center-aligned with spinner both horizontally and vertically

**Centering:**
- Inline spinners: vertically aligned with adjacent text baseline, slight downward shift (2px) for optical alignment
- Overlay spinners: centered both horizontally and vertically in container using flexbox or grid
- Full-screen spinners: centered in viewport, fixed position, accounts for viewport height units
- Card spinners: centered in card content area, maintains card padding

**Container Dimensions:**
- Inline: no container needed, spinner size is actual size
- Overlay: container is full parent dimensions, spinner centered within
- Full-screen: container is 100vw × 100vh, spinner and label centered
- With label: container height accommodates spinner + gap + label (vertical layout)

**External Spacing:**
- Inline with text: no additional margin, relies on text flow
- Standalone with label: 16px padding around entire spinner+label group
- Overlay: 32px padding from container edges (minimum)
- Mobile full-screen: 24px padding from screen edges
- Multiple spinners: minimum 24px gap if multiple contexts require separate spinners (avoid if possible)

**Container Styling:**
- Inline: no container styling
- Overlay: dark scrim background rgba(0,0,0,0.48), backdrop-blur 8px (subtle), border-radius 8px (if card-based overlay)
- Full-screen: dark canvas background #1B221D (solid, not transparent), no blur needed
- Card overlay: dark surface background #2A332C with shadow-16, 8px radius

**Z-Index Layering:**
- Inline: no z-index needed (normal flow)
- Card overlay: z-index 10 above card content
- Page overlay: z-index 100 above page content
- Modal spinner: z-index 1001 above modal scrim (z-index 1000)
- Full-screen: z-index 9999 above all application content

**Responsive Behavior:**
- Desktop: Use specified sizes (medium default)
- Tablet: Increase by 1 size level (medium → large)
- Mobile: Use large (32px) or extra-large (48px) for visibility
- Mobile landscape: Maintain mobile sizes, adjust label to side instead of below

---

## ♿ Accessibility Requirements

**Contrast Ratios:**
- Spinner stroke must meet 3:1 against background (UI component contrast)
  - Light Matcha #6BCB94 on dark canvas #1B221D = 7.8:1 ✅ **Exceeds WCAG AAA**
  - Light Matcha #6BCB94 on dark surface #2A332C = 5.1:1 ✅ **WCAG AA**
- Label text must meet 4.5:1 for normal text, 3:1 for large text (≥24px)
  - White #FFFFFF on dark canvas #1B221D = 15.8:1 ✅ **WCAG AAA**
  - Light gray #C7C7C7 on dark canvas #1B221D = 9.8:1 ✅ **WCAG AAA**
- Spinner on accent: Dark #0B120F on light Matcha #6BCB94 = 10.2:1 ✅ **WCAG AAA**

**Keyboard Navigation:**
- Spinners are non-interactive, no keyboard focus required
- Underlying content should remain keyboard-accessible if possible (don't trap focus)
- Overlay spinners: trap focus within overlay if it blocks critical content
- Escape key: Should dismiss spinner overlay if operation is cancellable
- Tab order: Spinner container should be excluded from tab order (tabindex="-1")

**Screen Reader:**
- **Role:** `role="status"` for non-critical operations, `role="alert"` for critical/blocking operations
- **Label:** `aria-label="Loading order data"` or `aria-labelledby="spinner-label"` referencing visible text
- **Live region:** `aria-live="polite"` for status, `aria-live="assertive"` for critical alerts
- **Busy state:** `aria-busy="true"` on container or parent element while loading
- **Announcement timing:** Announce loading state after 1000ms delay (avoid announcing instant loads)
- **Completion announcement:** "Loading complete" or "Order data loaded" when spinner disappears
- **Error announcement:** "Error loading order data: [specific error]" with assertive live region
- **Percentage updates:** If operation becomes determinate, announce percentage at 25%, 50%, 75%, 100%

**Reduced Motion:**
- Respect `prefers-reduced-motion: reduce` media query
- Replace rotation with static pulsing (opacity 0.4 to 1.0 over 2000ms)
- Alternative: Three pulsing dots instead of circular spinner
- Never spin indefinitely without respecting motion preferences
- Provide static "Loading..." text as absolute fallback

**Touch Targets:**
- Spinners themselves are not touch targets (non-interactive)
- Cancel/retry buttons near spinner: minimum 44×44px touch target (WCAG AA), 48×48px preferred (AAA)
- Spinner overlay: entire overlay may be tap-to-cancel if operation supports abortion
- Mobile: Provide clear tap target to cancel long-running operations

**Focus Management:**
- When spinner appears as overlay: trap focus within overlay or move focus to spinner container
- When spinner disappears: return focus to trigger element or first element of loaded content
- Modal spinners: Focus moves to modal container, spinner announced via live region
- Full-screen spinners: Focus moves to spinner container, keyboard users can't navigate away

**Timeout Considerations:**
- Maximum spin time: 30 seconds for desktop, 20 seconds for mobile (slower connections)
- Warning at 15 seconds: "Loading is taking longer than expected"
- Hard timeout: Show error state with retry option
- Infinite spinners: Only for real-time operations (live dashboards), must have pause/stop control

**Color Blindness:**
- Light Matcha spinner: distinguishable from background by luminance contrast, not just hue
- Domain colors: Each has unique luminance even in grayscale (Production amber is brighter than QC sakura)
- Error state: Use icon (Warning, Error) in addition to red color
- Success state: Use checkmark icon in addition to green color

---

## 🎯 Usage Rules

### Mandatory Requirements

1. **Always provide label:** Never show spinner without accompanying text ("Loading...", "Saving order...", "Processing payment...", "Validating data...")
   - Exception: Inline button spinners where button text provides context ("Save" button with spinner)
   - Minimum: Generic "Loading..." if specific operation unknown
   - Best: Specific operation "Loading order #1ZTI8TUUYR details..."

2. **Set timeout:** Don't spin indefinitely; timeout after 30 seconds (desktop) or 20 seconds (mobile) and show error or retry option
   - Warning at 50% of timeout (15s desktop, 10s mobile)
   - Hard timeout with clear error message and retry button
   - Exception: Real-time dashboards may spin indefinitely but must have stop/pause control

3. **Respect reduced motion:** Provide static or slow-pulse alternative for users with motion sensitivity
   - Detect `prefers-reduced-motion: reduce` media query
   - Replace rotation with opacity pulse or static indicator
   - Never ignore this preference

4. **High contrast in dark mode:** Light Matcha #6BCB94 must be used (not dark Matcha) for visibility on dark canvas #1B221D
   - Minimum 7:1 contrast ratio (exceeds WCAG AAA)
   - Visible under varied factory lighting conditions
   - Distinguishable from background even in grayscale

### Best Practices

**Do:**
- Use specific loading messages ("Menyimpan pesanan #1ZTI8TUUYR..." not just "Saving...")
- Choose size appropriate to context (small inline, medium default, large page-level, xlarge full-screen)
- Show spinner immediately when operation starts (don't wait for 300ms threshold unless operation might complete instantly)
- Remove spinner immediately when operation completes (no artificial delay)
- Use domain colors for context (light Amber for production operations, light Sakura for QC, light Matcha for ordering)
- Center spinner in its container (horizontal and vertical alignment)
- Provide scrim overlay for page-level spinners (dark rgba(0,0,0,0.48) prevents interaction with stale content)
- Announce loading state to screen readers with 1000ms delay
- Show warning message if loading exceeds expected duration (15s)
- Use light Matcha (not dark) for high visibility on dark backgrounds
- Increase spinner size for mobile (large 32px minimum) for visibility under factory lighting
- Provide cancel/retry options for long-running operations

**Don't:**
- Use spinner for operations with known progress (use progress bar instead: file uploads, batch processing, multi-step workflows)
- Show spinner for operations completing in <300ms (causes visual flicker, jarring to users)
- Use multiple spinners on same screen (consolidate to single loading state, use skeleton content for sections)
- Block entire UI unless absolutely necessary (use overlay only for operations that must block interaction)
- Forget to remove spinner on error (replace with error message, don't leave spinner running)
- Spin forever without timeout (30s maximum desktop, 20s mobile, then show error state)
- Use spinner as decoration (only for actual loading states, never static)
- Use dark Matcha #3F7D58 in dark mode (insufficient contrast, use light Matcha #6BCB94)
- Show spinner without label (accessibility violation, users need to know what's loading)
- Trap focus without escape mechanism (provide cancel button or Escape key handler)
- Ignore prefers-reduced-motion (causes motion sickness for sensitive users)

### Decision Matrix

| Scenario | Component | Size | Location | Label |
|----------|-----------|------|----------|-------|
| Table row inline edit saving | Spinner | Small 16px | In-cell, replaces edit button | "Saving..." (optional, implied by button context) |
| Form submission | Spinner | Large 32px | Overlay center, with label | "Menyimpan pesanan..." |
| Dashboard KPI card loading | Spinner | Medium 20px | Card center | "Loading revenue data..." |
| Page-level data fetch | Spinner | Large 32px | Page center overlay | "Loading order list..." |
| Button async action | Spinner | Small 16px | Inside button, replaces icon | Button text remains or becomes transparent |
| File upload with percentage | Progress bar | N/A | Below upload field | "Uploading defect-photo.jpg 45%" |
| Initial app load | Spinner | Extra Large 48px | Full-screen center | "Loading SewERP..." |
| Mobile factory floor operation | Spinner | Large 32px or XL 48px | Full-screen center | "MEMPROSES DATA..." (uppercase) |
| Night shift dashboard refresh | Spinner | Medium 20px | Card center | "Refreshing..." |
| Inline validation (async) | Spinner | Small 16px | End of input field | "Validating..." or no label (icon implies) |
| Background sync indicator | Pulsing dot | 8px | Corner/status bar | No label (subtle indication) |
| Modal dialog loading | Spinner | Medium 20px | Modal center | "Loading form data..." |
| Infinite scroll loading more | Spinner | Medium 20px | Bottom of list | "Loading more orders..." |
| Search results loading | Spinner | Medium 20px | Results area center | "Searching orders..." |

---

## 📱 Platform-Specific Adaptations

### Mobile (≤768px viewport)

**Size Adjustments:**
- Default to large (32px) instead of medium (20px) for better visibility
- Full-screen operations use extra large (48px)
- Inline spinners remain small (16px) but increase label font to 16px
- Touch target considerations: Cancel buttons must be 48×48px minimum

**Visibility Enhancements:**
- Use light Matcha #6BCB94 with higher stroke width (add 0.5px: 2.5px → 3px)
- Increase contrast against dark backgrounds
- Avoid subtle animations that may not be visible under factory lighting
- Label text minimum 16px (prevents iOS auto-zoom on focus)

**Layout Changes:**
- Full-screen spinners: Opaque dark background (not translucent), prevents content bleed
- Vertical layout: Spinner above label (not beside) for portrait orientation
- Landscape: Spinner beside label (horizontal layout) to save vertical space
- Bottom sheet spinners: 32px large, centered in sheet content area

**Interaction:**
- Provide cancel button for operations >5 seconds (mobile users on spotty connections)
- Tap-to-cancel: Full overlay may be tappable to cancel operation (with confirmation)
- Swipe-to-dismiss: Optional gesture to cancel long-running operations
- Haptic feedback: Subtle vibration when operation completes or errors

**Performance:**
- Use CSS transform (not position) for rotation: GPU-accelerated, smooth on mobile
- Avoid backdrop-blur on older mobile devices (performance impact)
- Reduce animation frame rate on low-end devices (60fps → 30fps)
- Throttle screen reader announcements to avoid overwhelming mobile VoiceOver/TalkBack

**Connection Awareness:**
- Shorter timeouts on mobile: 20 seconds instead of 30 seconds
- Show connection status with spinner: "Loading (slow connection)..."
- Offline indicator: Replace spinner with offline message if network unavailable
- Retry with exponential backoff: 1s, 2s, 4s, 8s delays before retry attempts

### Desktop (>768px viewport)

**Size Standards:**
- Small (16px): Inline, buttons, table cells
- Medium (20px): Default, cards, sections
- Large (32px): Page-level, prominent operations
- Extra Large (48px): Full-screen, critical operations

**Visual Refinement:**
- Use standard stroke widths (2px, 2.5px, 3px, 4px)
- Hover states: Cursor wait/progress when over spinner overlay
- Backdrop blur: 8px blur on overlay scrim for depth (performs well on desktop)
- Smooth animations: 60fps rotation, no frame drops

**Layout:**
- Horizontal label placement: Spinner left, label right (12px gap)
- Overlay centering: Perfect center using flexbox, accounts for scrollbars
- Multi-column layouts: Spinner in relevant column, doesn't block other columns
- Modal spinners: Centered in modal, modal scrim behind spinner overlay

**Keyboard:**
- Escape key dismisses spinner overlay if operation is cancellable
- Focus trap: Keep focus within overlay, return to trigger on completion
- Skip link: Provide "Skip to content" if spinner is taking too long

**Advanced Features:**
- Progress estimation: Show estimated time remaining after 5 seconds ("About 10 seconds remaining...")
- Cancel with confirmation: Confirm before cancelling critical operations
- Background operations: Move spinner to notification area for non-blocking operations

### Dark Mode Specific Adaptations

**Color Palette:**
- Primary spinner: Light Matcha #6BCB94 (never dark Matcha #3F7D58)
- Track: Light translucent rgba(107,203,148,0.3)
- Label: White #FFFFFF for primary text, light gray #C7C7C7 for secondary
- Scrim: Increased opacity rgba(0,0,0,0.48) instead of 0.24
- Error: Light red #FF99A4 instead of dark red
- Warning: Light amber #F2C94C instead of dark amber
- Success: Light green #6BCB94 (same as spinner) for consistency

**Contrast Enhancements:**
- Minimum 7:1 contrast ratio for light Matcha on dark canvas (exceeds WCAG AAA)
- Label text minimum 9:1 contrast (white on dark)
- Border around spinner if on dark surface: 1px light rgba(107,203,148,0.3)
- Glow effect: Optional 0px 0px 8px rgba(107,203,148,0.3) for extra visibility

**Shadow Adjustments:**
- Increase shadow opacity: Use rgba(0,0,0,0.60) instead of 0.24 for overlay shadows
- Spinner shadow: Subtle 0px 2px 8px rgba(107,203,148,0.2) for lift
- Scrim shadow: 0px 0px 24px rgba(0,0,0,0.80) for depth

**Material Adaptations:**
- Acrylic overlays: Use dark Acrylic (tint rgba(34,43,37,0.74), luminosity rgba(255,255,255,0.045))
- Spinner on Acrylic: Increase stroke by 0.5px for visibility through blur
- Noise texture: Increase noise opacity to 0.045 (from 0.035) for texture visibility

**Factory Floor Optimization:**
- Night shift visibility: Light Matcha chosen specifically for visibility under varied lighting
- High contrast: 7.8:1 ratio ensures spinner visible even with glare on tablet screens
- Size recommendations: Use large (32px) minimum for mobile factory floor use
- Color testing: Verified under cool white LED (5000K) and warm LED (3000K) factory lighting

---

## 🏭 ERP-Specific Guidelines

### Night Shift Order List Table (Desktop Dark Mode)

**Context:** Overnight operations, desktop admin interface, table with inline editing

**Spinner Configuration:**
- **Variant:** Small spinner (16px), light Matcha accent
- **Size:** 16px diameter, 2px stroke, light #6BCB94
- **Placement:** In table cell during inline edit save, replaces action button (Edit icon) temporarily
- **Label:** No visible label (button context implies "Saving...")
- **Duration:** 500-2000ms typical for inline save operation
- **Quantity:** 1 per active operation (never multiple spinners in table)
- **Behavior:** 
  - User clicks Edit icon → icon changes to small spinner
  - Input remains focused, editable during save
  - On success: Spinner → Checkmark (500ms) → Edit icon returns
  - On error: Spinner → Error icon (red) → Edit icon returns, error tooltip appears
- **Accessibility:** `aria-live="polite"` region announces "Saving order #[code]" and "Order saved"
- **Notes:** High visibility of light Matcha critical for night shift workers; spinner must be obvious even with screen dimming

### Evening Form Submission (Mobile Dark Mode)

**Context:** Factory floor tablets, end-of-shift order creation, touch interface

**Spinner Configuration:**
- **Variant:** Large spinner (32px) with label, light Matcha accent
- **Size:** 32px diameter, 3px stroke, light #6BCB94, label 16px white text
- **Placement:** Full-screen overlay, centered vertically and horizontally
- **Label:** "Menyimpan pesanan..." (white #FFFFFF text, 16px, centered below spinner, 16px gap)
- **Duration:** 2-5 seconds typical for form submission with photo uploads
- **Quantity:** 1 full-screen spinner, blocks all interaction
- **Behavior:**
  - User taps "Simpan" button → Full-screen overlay appears with spinner
  - Overlay uses opaque dark canvas #1B221D background (not translucent)
  - Scrim rgba(0,0,0,0.48) prevents interaction with form behind
  - On success: Spinner → Checkmark (1000ms) → Navigate to order detail
  - On error: Spinner → Error message with retry button
- **Accessibility:** 
  - `role="alert"` for critical operation
  - `aria-live="assertive"` announces "Saving order" immediately
  - Focus trapped in overlay, returns to form on error
  - Screen reader announces completion or error
- **Notes:** 
  - Opaque background prevents "ghost" content visibility that could confuse workers
  - Large size ensures visibility even with gloves on tablet
  - 16px label text prevents iOS auto-zoom
  - Uppercase "MENYIMPAN PESANAN..." optional for extra emphasis

### Dashboard Auto-Refresh (Desktop Dark Mode, Night Shift)

**Context:** Real-time KPI dashboard, automatic refresh every 30 seconds, night operations

**Spinner Configuration:**
- **Variant:** Medium spinner (20px), domain-specific colors
- **Size:** 20px diameter, 2.5px stroke
- **Placement:** Centered in KPI card, replaces stale data temporarily
- **Label:** "Refreshing..." or "Updating..." (14px light gray #C7C7C7)
- **Duration:** 500-1500ms typical for dashboard refresh
- **Quantity:** 1-4 (one per card refreshing), cards refresh independently
- **Colors:**
  - Revenue card: Light Matcha #6BCB94 (Ordering domain)
  - Production card: Light Amber #F2C94C (Production domain)
  - QC card: Light Sakura #F48FB1 (QC domain)
  - Fulfillment card: Light Teal #5FD3C8 (Fulfillment domain)
- **Behavior:**
  - Auto-refresh every 30s, spinner appears briefly
  - User can manually refresh: Click refresh icon → spinner replaces icon
  - Smooth transition: Fade out old data (200ms) → spinner (500-1500ms) → fade in new data (200ms)
  - On error: Spinner → Error icon, card shows "Failed to refresh" with timestamp of last successful refresh
- **Accessibility:**
  - `aria-live="polite"` region announces "Refreshing [card name]"
  - Don't announce every 30s auto-refresh (too chatty), only user-initiated refreshes
  - Visual-only indicator for automatic refreshes
- **Notes:**
  - Domain colors help night shift workers quickly identify which subsystem is refreshing
  - Cards refresh independently so dashboard never fully blocks
  - Stale data remains visible until new data ready (spinner overlays old data, doesn't replace)
  - If refresh fails, old data persists with "Last updated [time]" indicator

### QC Mobile App After Hours (Mobile Dark Mode)

**Context:** Quality control inspection, defect photo upload, night shift QC team

**Spinner Configuration:**
- **Variant:** Large spinner (32px) with progress text, light Sakura accent
- **Size:** 32px diameter, 3px stroke, light Sakura #F48FB1 (QC domain color)
- **Placement:** Center of upload area, above upload field
- **Label:** "Uploading defect photo... 45%" (percentage updates as upload progresses)
- **Duration:** 3-10 seconds for photo upload (factory WiFi can be slow)
- **Quantity:** 1 per upload operation
- **Behavior:**
  - User selects photo → spinner appears with "Uploading..."
  - Operation becomes determinate after 500ms → show percentage
  - Percentage updates at 10%, 25%, 50%, 75%, 90%, 100%
  - On completion: Spinner → Checkmark (500ms) → Thumbnail appears
  - On error: Spinner → Error icon → Retry button
  - **Consider:** Switching to progress bar if percentage becomes available
- **Accessibility:**
  - `aria-live="polite"` announces percentage at 25%, 50%, 75%, 100%
  - Don't announce every percentage update (too chatty)
  - `aria-busy="true"` on upload container
- **Notes:**
  - Light Sakura #F48FB1 identifies this as QC operation
  - Large size necessary for visibility on factory floor at night
  - Percentage provides concrete feedback for slow uploads
  - Cancel button appears after 2 seconds: "Cancel Upload" (48×48px touch target)
  - If upload fails, preserve photo locally and offer "Retry" when connection improves

### Background Sync Indicator (System-Wide)

**Context:** Subtle indicator for background data synchronization, all screens

**Spinner Configuration:**
- **Variant:** Extra small (12px) or pulsing dot (8px)
- **Size:** 12px diameter, 1.5px stroke OR 8px pulsing dot
- **Placement:** Top-right corner of screen, next to notification bell icon
- **Label:** No visible label (tooltip on hover: "Syncing data...")
- **Duration:** Continuous during background sync, may run for 30-60 seconds
- **Quantity:** 1 system-wide indicator
- **Behavior:**
  - Background sync starts → small spinner or pulsing dot appears
  - Doesn't block UI, non-intrusive
  - On completion: Fades out over 500ms
  - On error: Changes to warning icon (amber), tooltip shows "Sync failed"
- **Accessibility:**
  - Not announced (background operation, not critical)
  - Screen reader users can query status bar if needed
- **Notes:**
  - Very subtle, doesn't distract from main tasks
  - Provides ambient awareness of system activity
  - Only visible to users who look for it
  - Alternative: Pulsing dot instead of rotating spinner for minimal motion

### Production Floor Taskboard (Mobile Dark Mode)

**Context:** Factory floor tablets, production workers, task completion workflow

**Spinner Configuration:**
- **Variant:** Large spinner (32px), light Amber accent (Production domain)
- **Size:** 32px diameter, 3px stroke, light Amber #F2C94C
- **Placement:** Center of task card during status update
- **Label:** "MEMPROSES..." (uppercase, 16px white text)
- **Duration:** 1-3 seconds for task status update
- **Quantity:** 1 per task card being updated
- **Behavior:**
  - Worker taps "SELESAI" button → spinner appears in card
  - Card dims slightly (opacity 0.6) to indicate processing
  - Other cards remain interactive (spinner doesn't block entire board)
  - On success: Spinner → Checkmark (1000ms) → Card moves to "Completed" column
  - On error: Spinner → Error message "Gagal menyimpan, coba lagi"
- **Accessibility:**
  - `aria-live="assertive"` announces "Memperbarui status tugas"
  - Focus remains on card during update
  - Completion announced: "Tugas selesai"
- **Notes:**
  - Light Amber identifies Production domain operations
  - Uppercase label for maximum visibility under factory lighting
  - Large 32px size suitable for gloved hands and distant viewing
  - If multiple workers update tasks simultaneously, each card shows independent spinner

### Full-Screen Initial Load (App Startup, Dark Mode)

**Context:** Application startup, first load after login, splash screen

**Spinner Configuration:**
- **Variant:** Extra Large spinner (48px), light Matcha accent
- **Size:** 48px diameter, 4px stroke, light #6BCB94
- **Placement:** Center of viewport (100vw × 100vh)
- **Label:** "Loading SewERP..." (20px white text, centered below spinner, 24px gap)
- **Duration:** 2-5 seconds typical for initial app load
- **Quantity:** 1 full-screen spinner
- **Behavior:**
  - App launch → Splash screen with large spinner
  - Loads user data, permissions, initial dashboard data
  - Progress indicator optional: "Loading... (2/4)" if multi-stage
  - On completion: Fade out entire splash (500ms) → Dashboard fades in
  - On error: Spinner → Error message "Gagal memuat aplikasi" with retry button
- **Accessibility:**
  - `role="alert"` for critical app load
  - `aria-live="assertive"` announces "Loading SewERP application"
  - No other interactive elements present, entire focus on loading
  - Completion announced: "Application loaded, welcome [user name]"
- **Notes:**
  - Extra large size makes strong first impression
  - Brand color (light Matcha) reinforces SewERP identity
  - Opaque dark background #1B221D (not transparent)
  - Consider animated logo + spinner for brand experience
  - Timeout after 15 seconds: Show "Loading is taking longer than expected" with diagnostic info

---

## 🔗 Related Components

**Often paired with:**

- **Progress Bar (Linear/Circular):** Use progress bar for determinate operations (file uploads, batch processing); use spinner for indeterminate. Consider starting with spinner, switching to progress bar when percentage becomes available.
  - **Transition pattern:** Spinner (0-500ms while determining duration) → Progress bar (once percentage known)
  - **Example:** Photo upload starts with spinner, switches to progress bar at 10%

- **Skeleton Content:** Use skeleton loaders for initial page load to show structure; use spinner for subsequent refresh operations.
  - **Pattern:** Initial load shows skeleton + spinner, subsequent refreshes show spinner only
  - **Example:** Dashboard shows skeleton cards + spinner on first load, spinner-only on refresh

- **Button (Loading State):** Spinner inside button during async action (button disabled, spinner replaces icon, text visible or transparent)
  - **Pattern:** Button → Button with spinner + dimmed text → Button with checkmark (500ms) → Original button
  - **Example:** "Save" button shows small 16px spinner during form submission

- **Empty State:** When data fails to load, spinner is replaced by empty state illustration with retry action
  - **Pattern:** Spinner (loading) → Empty state (no data or error) → Spinner (retrying)
  - **Example:** Order list spinner → "No orders found" empty state

- **Toast/Notification:** Completion or error state may show toast notification after spinner disappears
  - **Pattern:** Spinner → Toast (success/error message, 3000ms) → Dismiss
  - **Example:** "Order saved successfully" toast after spinner completes

**Component alternatives:**

- **Progress Bar:** Use when completion percentage is known (file uploads, batch operations, multi-step processes with known steps)
  - **Decision factor:** Can you calculate percentage? Use progress bar. Unknown duration? Use spinner.
  - **Example:** Photo upload (percentage known) → Progress bar. API fetch (duration unknown) → Spinner

- **Skeleton Loader:** Use for initial content load to show page structure before data arrives, reduces perceived wait time
  - **Decision factor:** First load with known layout? Skeleton + spinner. Subsequent refresh? Spinner only.
  - **Example:** Dashboard first load → Skeleton. Dashboard refresh → Spinner in cards.

- **Pulsing Dot:** Use for subtle background sync indicators, less intrusive than spinner
  - **Decision factor:** Background operation not critical? Pulsing dot. User-initiated operation? Spinner.
  - **Example:** Auto-save → Pulsing dot. Manual save → Spinner.

- **Shimmer Effect:** Use for content placeholders that animate, alternative to skeleton + spinner
  - **Decision factor:** Want to show structure and loading in one? Shimmer. Separate structure and indicator? Skeleton + spinner.
  - **Example:** Social media feed loading → Shimmer cards. Data table loading → Skeleton rows + spinner.

- **Loading Text Only:** Use when visual spinner not needed, text-only indication sufficient (rare)
  - **Decision factor:** Minimal UI? Text only. Standard UI? Spinner + text.
  - **Example:** Command-line interface → Text only. Web/mobile UI → Spinner.

**When to choose spinner vs alternatives:**

- **Spinner:** Indeterminate duration, explicit user action triggered load, prominent loading state needed, unknown completion time
- **Progress bar:** Determinate duration, known percentage, file uploads, batch operations, multi-step processes
- **Skeleton:** Initial page load, showing content structure before data loads, reducing perceived wait time
- **Pulsing dot:** Background sync, subtle auto-refresh, non-critical updates, ambient awareness
- **Shimmer:** Content placeholders with integrated loading indication, modern aesthetic preference
- **Text only:** Minimal interface, accessibility-first design, context where visual indicators not standard

**Combination patterns:**

1. **Skeleton → Content:** Initial load shows skeleton placeholders (no spinner needed if skeleton is clear)
2. **Spinner → Progress Bar:** Start indeterminate, switch to determinate when percentage known
3. **Spinner → Skeleton → Content:** Spinner appears briefly, then skeleton while structure loads, then content
4. **Spinner + Skeleton:** Spinner above skeleton content, used for page-level loads
5. **Spinner → Toast:** Spinner during operation, toast notification on completion
6. **Spinner → Empty State:** Spinner during load, empty state if no data or error

**Anti-patterns (avoid):**

- Multiple spinners: Use single spinner or skeleton, not multiple spinners on one screen
- Spinner + Progress bar: Never show both for same operation (choose one)
- Static spinner: Spinner must animate; if paused, it's confusing
- Unlabeled spinner: Always provide text label or context
- Infinite spinner: Always have timeout and error state
- Spinner on instant operations: Don't show spinner for operations <300ms

---

## 📊 Implementation Checklist

### Visual & Animation
- [ ] Spinner sizes are 12px (xs), 16px (small), 20px (medium), 32px (large), 48px (xlarge), 64px (jumbo)
- [ ] Stroke width scales with size (1.5px, 2px, 2.5px, 3px, 4px, 5px respectively)
- [ ] Rotation animation is smooth linear (360° per 1000ms, 60fps)
- [ ] Stroke-linecap is round (smooth circle ends)
- [ ] Stroke-dasharray creates 270° visible arc with 90° gap
- [ ] Dark mode uses light Matcha #6BCB94 (not dark #3F7D58)
- [ ] Light Matcha #6BCB94 on dark canvas #1B221D = 7.8:1 contrast (exceeds WCAG AAA)
- [ ] Optional track uses light translucent rgba(107,203,148,0.3)

### Labels & Context
- [ ] Every spinner has accompanying label text (never spinner alone)
- [ ] Label uses white #FFFFFF for primary text, light gray #C7C7C7 for secondary
- [ ] Label is specific ("Loading order #1ZTI8TUUYR details..." not just "Loading...")
- [ ] Label positioned below spinner (vertical layout) or right (horizontal layout)
- [ ] Label spacing is 16px gap (vertical) or 12px gap (horizontal)
- [ ] Inline button spinners may omit visible label if button text provides context

### Accessibility
- [ ] Container has `role="status"` (non-critical) or `role="alert"` (critical)
- [ ] Label uses `aria-label` or `aria-labelledby` for screen readers
- [ ] Container has `aria-live="polite"` (status) or `aria-live="assertive"` (alert)
- [ ] Parent element has `aria-busy="true"` while loading
- [ ] Loading state announced after 1000ms delay (avoid announcing instant loads)
- [ ] Completion announced: "Loading complete" or specific "[Operation] completed"
- [ ] Error state uses `aria-live="assertive"` and specific error message
- [ ] Reduced motion alternative provided (static pulse, no rotation)
- [ ] `prefers-reduced-motion: reduce` media query respected
- [ ] Focus management: trap focus in overlay, return to trigger on completion

### Timeouts & Error Handling
- [ ] Warning shown at 15 seconds (desktop) or 10 seconds (mobile): "Taking longer than expected..."
- [ ] Hard timeout set at 30 seconds (desktop) or 20 seconds (mobile)
- [ ] Timeout shows error state with retry button (not infinite spinner)
- [ ] Error state replaces spinner with error icon and message
- [ ] Retry button is 44×44px minimum (WCAG AA), 48×48px preferred (AAA)
- [ ] Cancel button provided for operations >5 seconds if operation supports abortion
- [ ] Spinner removed immediately on completion (success or error)

### Layout & Positioning
- [ ] Inline spinners vertically aligned with adjacent text baseline
- [ ] Overlay spinners centered horizontally and vertically in container
- [ ] Full-screen spinners centered in viewport using fixed position
- [ ] Overlay uses dark scrim rgba(0,0,0,0.48) background
- [ ] Full-screen uses opaque dark canvas #1B221D (not translucent)
- [ ] Z-index appropriate: card overlay (10), page overlay (100), modal spinner (1001), full-screen (9999)
- [ ] Container dimensions accommodate spinner + label + spacing

### Mobile Adaptations
- [ ] Mobile spinners default to large (32px) instead of medium (20px)
- [ ] Full-screen mobile operations use extra large (48px)
- [ ] Label text minimum 16px on mobile (prevents iOS auto-zoom)
- [ ] Touch targets for cancel/retry buttons are 48×48px minimum
- [ ] Opaque backgrounds used (not translucent) for full-screen spinners
- [ ] Shorter timeouts: 20 seconds mobile vs 30 seconds desktop
- [ ] Vertical layout: spinner above label for portrait orientation

### Dark Mode Specific
- [ ] Primary spinner color is light Matcha #6BCB94
- [ ] Never use dark Matcha #3F7D58 in dark mode (insufficient contrast)
- [ ] Label text is white #FFFFFF or light gray #C7C7C7
- [ ] Scrim overlay is rgba(0,0,0,0.48) (increased from light mode 0.24)
- [ ] Error state uses light red #FF99A4 (not dark red)
- [ ] Warning state uses light amber #F2C94C (not dark amber)
- [ ] Domain colors are light variants (light Amber, light Sakura, light Teal)
- [ ] Minimum 7:1 contrast ratio maintained (spinner on canvas)
- [ ] Optional subtle glow: 0px 0px 8px rgba(107,203,148,0.3)

### Domain Colors
- [ ] Ordering domain uses light Matcha #6BCB94
- [ ] Production domain uses light Amber #F2C94C
- [ ] QC domain uses light Sakura #F48FB1
- [ ] Fulfillment domain uses light Teal #5FD3C8
- [ ] Domain colors used consistently across dashboard cards
- [ ] All domain colors meet 4.5:1 contrast minimum on dark backgrounds

### Performance
- [ ] Rotation uses CSS transform (GPU-accelerated), not position changes
- [ ] Animation frame rate is 60fps on modern devices
- [ ] Backdrop-blur used sparingly (performance impact on mobile)
- [ ] Spinner removed from DOM after completion (not just hidden)
- [ ] Screen reader announcements throttled (avoid overwhelming users)

### Integration
- [ ] Spinner appears immediately when operation starts (no delay)
- [ ] Spinner works correctly within buttons (small size, replaces icon)
- [ ] Spinner works correctly in overlays (centered, with scrim)
- [ ] Spinner works correctly full-screen (opaque background, centered)
- [ ] Spinner works correctly in dark mode (light colors, high contrast)
- [ ] Smooth transitions: fade in (100ms), fade out (100ms)
- [ ] Success indicator optional: checkmark appears for 500-1000ms before content

---

*Theme: Matcha Primary 🍵 Dark Mode | Framework-Agnostic Specification | Aligned with docs/design.md*
*High contrast light Matcha #6BCB94 for visibility on dark canvas | Factory floor optimized for night shift operations*
