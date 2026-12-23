# Button Component - Dark Mode
> Interactive element that triggers actions or navigation when activated

## 🎯 Purpose & Usage

**What it is:** Button is the fundamental interactive component that enables users to execute commands, submit forms, trigger workflows, or navigate between views. In SewERP, buttons drive critical factory operations.

**When to use:**
- Primary actions: "Buat Pesanan Baru", "Simpan Perubahan", "Validasi QC"
- Form submissions: saving order data, recording production progress, confirming payment
- Workflow triggers: starting production runs, initiating shipments, generating reports

**When NOT to use:**
- **Navigation between sections** → Use tabs or sidebar navigation items instead
- **Toggling settings on/off** → Use switch component for binary states

**ERP Context:**
- **Order Management (Desktop):** Primary "Buat Pesanan Baru" in toolbar, secondary "Cetak SPK" and "Export Excel", subtle "Filter" options
- **Production Floor (Mobile):** Full-width 48px "CATAT PROGRES CEPAT", urgent "LAPOR KENDALA MESIN" in warning colors
- **QC Inspection (Mobile):** Sequential actions "SELESAI & KIRIM KE QC", "TOLAK & REWORK" with clear visual hierarchy

---

## 🎨 Visual Properties

### Appearance Variants

#### Primary
- **Visual:** Filled with light Matcha green background, dark text, subtle shadow with increased opacity
- **Purpose:** Main call-to-action, one per section or screen
- **Tokens:** `--button-bg-primary` (#6BCB94), `--button-text-on-primary` (#0B120F), `--shadow-2` with dark mode opacity
- **Priority:** Highest visual weight, draws immediate attention against dark canvas

#### Outline (Secondary)
- **Visual:** Transparent background, 1px lighter border, light text color
- **Purpose:** Secondary actions that support but don't overshadow primary
- **Tokens:** `--button-border-secondary` (rgba(255,255,255,0.14)), `--button-text-secondary` (#FFFFFF)
- **Priority:** Medium visual weight, clear but not dominant

#### Subtle (Tertiary)
- **Visual:** Text-only, no border, minimal background until hover
- **Purpose:** Tertiary actions, cancel operations, dismissive actions
- **Tokens:** `--button-text-subtle` (#C7C7C7), `--button-bg-subtle-hover` (rgba(255,255,255,0.06))
- **Priority:** Lowest visual weight, available but not promoted

#### Transparent
- **Visual:** Completely transparent until interaction, used in specialized contexts
- **Purpose:** Menu items, toolbar icons, embedded actions
- **Tokens:** Inherits parent context colors
- **Priority:** Context-dependent, blends with surrounding UI

### Size Options

#### Desktop Standard (32px)
- **Height:** 32px
- **Padding:** 16px horizontal
- **Font:** 14px / 20px line-height, SemiBold (600)
- **Icon:** 20px for start/end slots
- **Use case:** All desktop interfaces, standard mouse/trackpad interaction

#### Mobile Touch (48px)
- **Height:** 48px minimum (WCAG touch target)
- **Padding:** 20px horizontal
- **Font:** 16px / 22px line-height, SemiBold (600)
- **Icon:** 20px, maintains visual balance at larger size
- **Use case:** Factory floor tablets, QC mobile inspection, glove-friendly

#### Compact (24px)
- **Height:** 24px
- **Padding:** 8px horizontal
- **Font:** 12px / 16px line-height, SemiBold (600)
- **Icon:** 16px
- **Use case:** Dense tables, inline actions, space-constrained contexts (use sparingly)

#### Icon-only (32px square)
- **Height:** 32px
- **Padding:** 0 (centered)
- **Font:** N/A
- **Icon:** 20px centered
- **Use case:** Edit, delete, more actions in table rows, toolbar quick actions

### Color Tokens

| Element | Light Token | Dark Token | Description |
|---------|-------------|------------|--------------|
| Primary background | `--button-bg-primary` (#3F7D58) | `--button-bg-primary` (#6BCB94) | Light Matcha green for contrast on dark canvas |
| Primary hover | `--button-bg-primary-hover` (#356B4B) | `--button-bg-primary-hover` (#7DD9A5) | Lightens by ~10% luminance in dark mode |
| Primary pressed | `--button-bg-primary-pressed` (#2B583D) | `--button-bg-primary-pressed` (#8FE0B0) | Lightens by ~20% luminance in dark mode |
| Text on primary | `--button-text-on-primary` (#FFFFFF) | `--button-text-on-primary` (#0B120F) | Dark text on light background, 4.5:1 contrast |
| Secondary background | `transparent` | `transparent` | Transparent until hover |
| Secondary border | `--button-border-secondary` (#D1D1D1) | `--button-border-secondary` (rgba(255,255,255,0.14)) | Lighter border for visibility on dark |
| Secondary text | `--button-text-secondary` (#1A1A1A) | `--button-text-secondary` (#FFFFFF) | Light text for dark canvas |
| Secondary hover overlay | `--button-bg-secondary-hover` (rgba(0,0,0,0.037)) | `--button-bg-secondary-hover` (rgba(255,255,255,0.06)) | Light overlay on dark surface |
| Secondary pressed overlay | `--button-bg-secondary-pressed` (rgba(0,0,0,0.07)) | `--button-bg-secondary-pressed` (rgba(255,255,255,0.10)) | Stronger light overlay |
| Subtle text | `--button-text-subtle` (#5C5C5C) | `--button-text-subtle` (#C7C7C7) | Secondary light text |
| Disabled background | `--button-bg-disabled` (#F0F0F0) | `--button-bg-disabled` (#2E372F) | Dark muted surface |
| Disabled text | `--button-text-disabled` (#BDBDBD) | `--button-text-disabled` (#6E6E6E) | Low contrast, clearly inactive |
| Focus ring | `--button-focus-ring` (#3F7D58) | `--button-focus-ring` (#6BCB94) | Light Matcha for visibility, 2px width, 2px offset |
| Primary shadow | `--button-shadow-primary` | `--button-shadow-primary` (increased opacity) | 0 1px 2px rgba(0,0,0,0.40), 0 0 2px rgba(0,0,0,0.35) |
| Primary hover shadow | `--button-shadow-primary-hover` | `--button-shadow-primary-hover` | 0 2px 4px rgba(0,0,0,0.40), 0 0 2px rgba(0,0,0,0.35) |

---

## 🔄 States & Behaviors

### Default (Rest)
- **Visual:** Base colors, no interaction feedback
- **Trigger:** Initial render, returned from other states
- **Duration:** Static
- **Tokens:** As defined in variant tables above

### Hover
- **Visual:** Background lightens (primary) or gains subtle light overlay (outline/subtle), shadow lifts slightly for primary
- **Trigger:** Pointer enters button bounds
- **Duration:** 150ms transition cubic-bezier(0.33, 0, 0.67, 1)
- **Tokens:** `*-hover` variants, `--button-shadow-primary-hover`

### Pressed (Active)
- **Visual:** Background lightens further, subtle scale transform (0.98), shadow returns to default
- **Trigger:** Pointer down / touch start while over button
- **Duration:** 100ms transition, instant on release
- **Tokens:** `*-pressed` variants

### Focus (Keyboard)
- **Visual:** 2px solid light Matcha ring, 2px offset from button edge, appears only with keyboard navigation
- **Trigger:** Tab key navigation, focus() method
- **Duration:** Instant appearance, persists until blur
- **Tokens:** `--button-focus-ring` (#6BCB94), `--button-focus-ring-width` (2px), `--button-focus-ring-offset` (2px)

### Disabled
- **Visual:** Dark muted background, low-contrast text, no hover/press feedback, cursor not-allowed, opacity 0.6
- **Trigger:** Disabled attribute/property set to true
- **Duration:** Static
- **Tokens:** `--button-bg-disabled` (#2E372F), `--button-text-disabled` (#6E6E6E), no shadow

### Loading
- **Visual:** Text becomes transparent, 16px spinner replaces content, button remains interactive area but non-clickable
- **Trigger:** Async operation in progress (form submission, API call)
- **Duration:** Until operation completes or fails
- **Tokens:** Spinner inherits text color, animated 600ms linear rotation

---

## 📐 Layout & Spacing

**Internal Padding:**
- Desktop: 16px horizontal, height 32px (padding creates height with line-height)
- Mobile: 20px horizontal, height 48px
- Compact: 8px horizontal, height 24px
- Icon-only: 0 padding, 32px × 32px square, icon centered

**Icon-Text Gap:**
- 8px between icon and text label (start or end slot)

**External Spacing:**
- Minimum 8px gap between adjacent buttons in button groups (horizontal or vertical)
- Mobile: 8px minimum vertical stack gap for touch ergonomics

**Width Behavior:**
- Desktop: auto-width by default, expands to fit text + padding + icon
- Mobile (factory contexts): 100% width for full-width primary actions
- Icon-only: fixed 32px width

**Min/Max Constraints:**
- Minimum width: 48px (ensures icon-only buttons meet touch target)
- Maximum width: none (content-driven), but mobile often constrained to 100% container
- Minimum height: 32px desktop, 48px mobile (WCAG touch target)

---

## ♿ Accessibility Requirements

**Contrast Ratios:**
- Desktop: Text must meet WCAG AA (4.5:1 for normal text, 3:1 for large text ≥24px or ≥18.66px bold)
  - Dark text (#0B120F) on light Matcha (#6BCB94) = 10.2:1 ✅
  - White (#FFFFFF) on dark canvas (#1B221D) = 15.8:1 ✅
- Mobile: Target WCAG AAA (7:1) for factory floor critical actions under varied lighting

**Keyboard Navigation:**
- **Focus:** Tab key must reveal visible focus indicator (2px light Matcha ring, 2px offset)
- **Activation:** Enter or Space key triggers button action
- **Escape:** N/A for buttons (relevant for dismissible dialogs triggered by buttons)

**Screen Reader:**
- **Role:** Implicit `button` role for semantic button elements
- **Label:** Visible text serves as accessible name; icon-only buttons require `aria-label`
- **State:** `aria-disabled="true"` for disabled state, `aria-busy="true"` during loading
- **Announcement:** "[Button Label], button" announced on focus; "pressed" announced on activation

**Touch Targets:**
- Desktop: 32px minimum height sufficient for mouse/trackpad
- Mobile: 48px × 48px minimum (WCAG 2.5.5 Level AAA), with 8px spacing between adjacent targets
- Factory floor: 48px enforced for glove-friendly interaction, high-contrast labels

---

## 🎯 Usage Rules

### Mandatory Requirements
1. **One primary per section:** Only one primary button visible per viewport section or modal; additional calls-to-action use outline or subtle
2. **Icon-only needs aria-label:** Any button without visible text must have `aria-label="Action description"` for screen readers
3. **Loading state disables interaction:** Buttons showing loading spinner must be non-interactive (disabled or pointer-events: none) to prevent double-submission

### Best Practices

**Do:**
- Use primary appearance for the single most important action ("Buat Pesanan Baru", "Simpan", "Kirim")
- Combine icon + text for clarity (Fluent UI System Icons, 20px, left-aligned in `start` slot)
- Provide immediate visual feedback on press (100ms pressed state, scale 0.98)
- Stack buttons vertically on mobile with 8px gap, full-width for primary actions
- Use uppercase labels for mobile factory buttons ("CATAT PROGRES CEPAT") to maximize legibility
- Disable buttons during async operations, show loading state

**Don't:**
- Place multiple primary buttons side-by-side (creates competing focus)
- Use buttons for navigation that should use links or tabs
- Remove focus indicators (critical for keyboard users)
- Create buttons smaller than 32px height on desktop or 48px on mobile
- Use color alone to convey meaning (pair with icons for status: success checkmark, error warning icon)

### Decision Matrix

| Scenario | Appearance | Size | Icon | Width |
|----------|------------|------|------|-------|
| Main CTA (create new order) | Primary | Desktop 32px / Mobile 48px | Add icon, start slot | Auto / Mobile 100% |
| Secondary action (print, export) | Outline | Desktop 32px | Relevant icon, start slot | Auto |
| Cancel / dismiss | Subtle | Desktop 32px / Mobile 48px | None or dismiss icon | Auto |
| Inline table edit | Icon-only | 32px square | Edit icon | 32px |
| Factory floor urgent action | Primary | 48px | Warning icon, start slot | 100% |
| Form submit | Primary | Desktop 32px / Mobile 48px | None or checkmark | Auto / Mobile 100% |
| Toolbar utility | Outline or subtle | 32px | Icon, start slot | Auto |

---

## 📱 Platform-Specific Adaptations

### Mobile (≤768px viewport)
- **Height:** 48px minimum for all interactive buttons (thumb-friendly)
- **Width:** Primary actions use 100% width; secondary actions can remain auto-width but stacked
- **Font size:** 16px (up from 14px desktop) to prevent iOS zoom on focus
- **Spacing:** 8px minimum vertical gap between stacked buttons
- **Labels:** Uppercase for critical actions ("CATAT PROGRES", "LAPOR KENDALA") to enhance visibility under factory lighting
- **Target area:** Ensure 48×48px minimum even if visual button appears smaller

### Desktop (>768px viewport)
- **Height:** 32px standard, 24px for compact/dense contexts
- **Width:** Auto-width with 16px horizontal padding
- **Font size:** 14px
- **Layout:** Horizontal button groups with 8px gap, left-aligned in toolbars
- **Hover states:** Fully expressed (hover shadow lift, background lighten)

### Dark Mode Specific
- **Primary background:** Light Matcha (#6BCB94) for sufficient contrast against dark canvas (#1B221D)
- **Text on primary:** Dark text (#0B120F) to maintain 4.5:1+ contrast on light primary background
- **Borders:** Outline buttons use lighter, more visible borders (rgba(255,255,255,0.14)) with 1px border on dark surface
- **Shadows:** Increased opacity (rgba(0,0,0,0.40) instead of 0.14) and rely on 1px borders for layer separation
- **Focus ring:** Light Matcha (#6BCB94) for high visibility on dark surfaces
- **Hover overlays:** Use light overlays (rgba(255,255,255,0.06/0.10)) instead of dark

---

## 🏭 ERP-Specific Guidelines

### Order Management Screen (Desktop)
- **Variant:** Primary "Buat Pesanan Baru" (light Matcha green), Outline "Cetak SPK" / "Export Excel", Subtle "Filter"
- **Size:** 32px height
- **Placement:** Horizontal toolbar above order table, left-aligned, 8px gap
- **Quantity:** 1 primary + 2-4 secondary/tertiary
- **Notes:** Primary uses Add24Regular icon; secondary use Print24Regular, ArrowDownload24Regular; borders more visible in dark mode

### Production Floor Taskboard (Mobile)
- **Variant:** Primary for main action ("CATAT PROGRES CEPAT"), Outline with warning colors for issues ("LAPOR KENDALA MESIN")
- **Size:** 48px height, 100% width
- **Placement:** Bottom of task card, stacked vertically, 8px gap
- **Quantity:** 1-2 per card
- **Notes:** Uppercase labels, Fluent icons (Add24Regular, Warning24Regular), production domain uses Amber accent for primary when needed

### QC Inspection Form (Mobile)
- **Variant:** Primary "SELESAI & KIRIM KE QC" (success green), Outline "TOLAK & REWORK" (danger red background tint)
- **Size:** 48px height, 100% width
- **Placement:** Bottom sheet footer, stacked vertically, 8px gap
- **Quantity:** 2 (approve + reject)
- **Notes:** QC domain uses Sakura accent for primary when needed; pair with CheckmarkCircle24Regular and DismissCircle24Regular icons

---

## 🔗 Related Components

**Often paired with:**
- **Text Field / Text Area:** Buttons submit forms containing these inputs
- **Dialog / Modal:** Buttons in dialog footers (primary confirm, subtle cancel)
- **Card:** Action buttons in card footers (view details, edit, delete)

**Component alternatives:**
- **Link:** Use for navigation to other pages/sections instead of button (semantic HTML benefit)
- **Switch:** Use for binary on/off toggles (preferences, enable/disable features)
- **Tab:** Use for switching between views within same page context

**When to choose button vs alternatives:**
- Button → Triggers action, submits form, executes command
- Link → Navigates to URL, changes page context
- Switch → Toggles binary state without navigation or submission
- Icon button → Space-constrained inline actions (edit, delete in table rows)

---

## 📊 Implementation Checklist

- [ ] Primary buttons use light Matcha tokens in dark mode (`--button-bg-primary` #6BCB94, `--button-text-on-primary` #0B120F)
- [ ] Only one primary button per section/screen (additional CTAs use outline)
- [ ] Focus ring visible on keyboard navigation (2px solid light Matcha, 2px offset)
- [ ] Disabled state shows dark muted colors, cursor not-allowed, no hover feedback
- [ ] Loading state renders spinner, disables interaction, maintains button dimensions
- [ ] Desktop buttons are 32px height; mobile buttons are 48px height minimum
- [ ] Icon-only buttons have `aria-label` for screen reader users
- [ ] Mobile buttons have 8px minimum spacing, 100% width for primary actions
- [ ] Hover transitions are 150ms cubic-bezier(0.33, 0, 0.67, 1)
- [ ] Pressed state includes subtle scale (0.98) and lighter background
- [ ] Icons use Fluent UI System Icons (20px), placed in start or end slot with 8px gap
- [ ] Contrast ratios meet WCAG AA minimum (4.5:1 for normal text)
- [ ] Touch targets on mobile meet 48×48px WCAG AAA guideline
- [ ] Shadows use increased opacity for dark mode (rgba(0,0,0,0.40))
- [ ] Outline borders use light color (rgba(255,255,255,0.14)) for visibility

---

*Theme: Matcha Primary 🍵 Dark Mode | Framework-Agnostic Specification | Aligned with docs/design.md*
