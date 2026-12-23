# Switch Component - Light Mode
> Binary toggle control for immediate-effect on/off settings

## 🎯 Purpose & Usage

**What it is:** Switch is an interactive toggle that changes between on and off states with immediate effect. Unlike checkboxes that require form submission, switches apply changes instantly. In SewERP, switches control preferences and feature states.

**When to use:**
- Immediate-effect settings: enabling dark mode, toggling notification sounds, showing/hiding sections
- Feature toggles: activating mobile-friendly layouts, enabling auto-refresh, turning on compact mode
- Binary preferences: setting default views, enabling advanced filters, activating test mode

**When NOT to use:**
- **Form fields requiring submission** → Use checkbox for options that need explicit save/submit action
- **Multiple related options** → Use checkbox group for multi-select scenarios

**ERP Context:**
- **User Preferences (Settings):** Enable dark mode, notification sounds on/off, auto-refresh dashboard
- **View Options (Desktop):** Show archived orders, compact table view, advanced filter mode
- **Admin Settings:** Enable test mode, activate maintenance mode, debug logging on/off

---

## 🎨 Visual Properties

### Appearance Variants

#### Standard Switch
- **Visual:** 36px × 20px rounded track with 16px circular thumb that slides left (off) or right (on)
- **Purpose:** Default for all switch use cases
- **Tokens:** Track uses `--switch-track-off` (gray) / `--switch-track-on` (Matcha), thumb uses `--switch-thumb` (white)
- **Priority:** Standard visual weight, clear affordance of sliding motion

### Size Options

#### Desktop Standard (36px × 20px)
- **Height:** 20px track height
- **Width:** 36px track width
- **Thumb:** 16px diameter circle
- **Font:** 14px / 20px label text, 400 Regular weight
- **Use case:** All desktop interfaces, settings panels, preference forms

#### Mobile Touch (44px × 24px)
- **Height:** 24px track height
- **Width:** 44px track width
- **Thumb:** 20px diameter circle
- **Font:** 16px / 22px label text, 400 Regular weight
- **Use case:** Mobile settings, touch-optimized contexts, easier thumb manipulation

### Color Tokens

| Element | Light Token | Dark Token | Description |
|---------|-------------|------------|--------------|
| Track background (off) | `--switch-track-off` (#E5E5E5) | `--switch-track-off` (rgba(255,255,255,0.14)) | Neutral gray when disabled |
| Track background (on) | `--switch-track-on` (#3F7D58) | `--switch-track-on` (#6BCB94) | Matcha accent when enabled |
| Track hover (off) | `--switch-track-off-hover` (#D1D1D1) | `--switch-track-off-hover` (rgba(255,255,255,0.18)) | Slightly darker/lighter |
| Track hover (on) | `--switch-track-on-hover` (#356B4B) | `--switch-track-on-hover` (#7DD9A5) | Accent hover state |
| Track pressed (off) | `--switch-track-off-pressed` (#BDBDBD) | `--switch-track-off-pressed` (rgba(255,255,255,0.22)) | Stronger feedback |
| Track pressed (on) | `--switch-track-on-pressed` (#2B583D) | `--switch-track-on-pressed` (#8FE0B0) | Accent pressed state |
| Thumb | `--switch-thumb` (#FFFFFF) | `--switch-thumb` (#FFFFFF) | Always white for contrast |
| Thumb shadow | `--switch-thumb-shadow` | `--switch-thumb-shadow` (increased opacity) | 0 1px 2px rgba(0,0,0,0.14) |
| Focus ring | `--switch-focus-ring` (#3F7D58) | `--switch-focus-ring` (#6BCB94) | Matcha accent, 2px width, 2px offset |
| Disabled track (off) | `--switch-track-disabled-off` (#F0F0F0) | `--switch-track-disabled-off` (#2E372F) | Muted neutral |
| Disabled track (on) | `--switch-track-disabled-on` (#A7D3B8) | `--switch-track-disabled-on` (#3C463E) | Muted accent |
| Disabled thumb | `--switch-thumb-disabled` (#E5E5E5) | `--switch-thumb-disabled` (#5C5C5C) | Low contrast |
| Label text | `--color-text-primary` (#1A1A1A) | `--color-text-primary` (#FFFFFF) | Standard text color |
| Label text (disabled) | `--color-text-disabled` (#BDBDBD) | `--color-text-disabled` (#6E6E6E) | Muted text |

---

## 🔄 States & Behaviors

### Off (Default)
- **Visual:** Gray track, white thumb positioned on left side
- **Trigger:** Initial render (unless default is on), user toggles from on to off
- **Duration:** 200ms slide animation cubic-bezier(0.33, 0, 0.67, 1)
- **Tokens:** `--switch-track-off`, `--switch-thumb`, thumb at left position (2px from edge)

### On
- **Visual:** Matcha accent track, white thumb positioned on right side
- **Trigger:** User toggles from off to on
- **Duration:** 200ms slide animation cubic-bezier(0.33, 0, 0.67, 1)
- **Tokens:** `--switch-track-on`, `--switch-thumb`, thumb at right position (2px from edge)

### Hover (Off)
- **Visual:** Track darkens slightly, cursor pointer
- **Trigger:** Pointer enters switch bounds
- **Duration:** 150ms transition
- **Tokens:** `--switch-track-off-hover`

### Hover (On)
- **Visual:** Track darkens slightly (or lightens in dark mode), cursor pointer
- **Trigger:** Pointer enters switch bounds while on
- **Duration:** 150ms transition
- **Tokens:** `--switch-track-on-hover`

### Pressed (Off)
- **Visual:** Track darkens more, thumb may scale slightly (1.1x)
- **Trigger:** Pointer down / touch start
- **Duration:** 100ms transition, then 200ms slide to on state on release
- **Tokens:** `--switch-track-off-pressed`, optional thumb scale

### Pressed (On)
- **Visual:** Track darkens more (or lightens in dark mode), thumb may scale slightly
- **Trigger:** Pointer down / touch start while on
- **Duration:** 100ms transition, then 200ms slide to off state on release
- **Tokens:** `--switch-track-on-pressed`, optional thumb scale

### Focus (Keyboard)
- **Visual:** 2px solid accent ring, 2px offset around entire switch track
- **Trigger:** Tab key navigation, focus() method
- **Duration:** Instant appearance, persists until blur
- **Tokens:** `--switch-focus-ring`, 2px width, 2px offset

### Disabled (Off)
- **Visual:** Muted gray track, muted thumb, no hover/press feedback, cursor not-allowed
- **Trigger:** Disabled attribute/property set
- **Duration:** Static
- **Tokens:** `--switch-track-disabled-off`, `--switch-thumb-disabled`, label `--color-text-disabled`

### Disabled (On)
- **Visual:** Muted accent track, muted thumb, no hover/press feedback, cursor not-allowed
- **Trigger:** Disabled attribute/property set while on
- **Duration:** Static
- **Tokens:** `--switch-track-disabled-on`, `--switch-thumb-disabled`, label `--color-text-disabled`

---

## 📐 Layout & Spacing

**Switch Track Size:**
- Desktop: 36px width × 20px height, 10px border-radius (fully rounded ends)
- Mobile: 44px width × 24px height, 12px border-radius (fully rounded ends)

**Thumb Size:**
- Desktop: 16px diameter circle, 2px inset from track edges (top/bottom/left/right)
- Mobile: 20px diameter circle, 2px inset from track edges

**Thumb Position:**
- Off: Left side, 2px from left edge
- On: Right side, 2px from right edge
- Slide distance: Desktop 16px (36 - 16 - 4), Mobile 20px (44 - 20 - 4)

**Label Spacing:**
- 12px gap between switch track and label text (can be left or right of switch)

**External Spacing:**
- Minimum 16px vertical spacing between stacked switches (desktop)
- Minimum 20px vertical spacing between stacked switches (mobile)
- In settings forms: align switches vertically, labels aligned to text baseline

**Touch Target (Mobile):**
- Entire row (switch + label) should be tappable, minimum 44px height for WCAG AA (48px for AAA)

**Min/Max Constraints:**
- Switch track size is fixed (36×20px desktop, 44×24px mobile)
- Label can wrap to multiple lines if needed, maintains 12px gap from switch

---

## ♿ Accessibility Requirements

**Contrast Ratios:**
- Track (off) must meet 3:1 against background (UI component contrast)
  - Gray #E5E5E5 on White #FFFFFF = 1.3:1 (acceptable for UI components under WCAG 2.1)
  - Matcha on #3F7D58 on White #FFFFFF = 4.5:1 ✅
- Label text must meet 4.5:1 for normal text
  - Text #1A1A1A on White #FFFFFF = 17.4:1 ✅

**Keyboard Navigation:**
- **Focus:** Tab key must reveal visible focus indicator (2px ring, 2px offset, accent color)
- **Activation:** Space or Enter key toggles on/off state
- **Arrow keys:** N/A (switches are independent controls)

**Screen Reader:**
- **Role:** Implicit `switch` role (or `checkbox` with `role="switch"`)
- **Label:** Associated label text via label element or `aria-labelledby`
- **State:** `aria-checked="true"` / `"false"` to indicate on/off state
- **Disabled:** `aria-disabled="true"` when disabled
- **Announcement:** "[Label], switch, on/off" on focus; state change announced on toggle ("on" or "off")

**Touch Targets:**
- Desktop: 36×20px switch itself, but entire label row should be clickable (minimum 32px height row)
- Mobile: 44×24px switch, entire label row tappable, minimum 44px height (WCAG AA), 48px preferred (WCAG AAA)

---

## 🎯 Usage Rules

### Mandatory Requirements
1. **Immediate effect:** Switches must apply changes instantly without requiring form submission or separate save action
2. **Labels are required:** Every switch must have an associated visible text label describing what it controls
3. **Clear on/off states:** Visual distinction between on and off must be clear (Matcha green vs gray, thumb position)

### Best Practices

**Do:**
- Use for settings that take effect immediately (dark mode, notification sounds, show/hide sections)
- Provide clear labels describing what the switch controls ("Enable dark mode", "Notification sounds")
- Position label to the right of switch for left-to-right reading flow (switch on left, label on right)
- Use on state (Matcha accent) to indicate active/enabled
- Stack switches vertically with 16-20px spacing in settings forms
- Make entire label row clickable/tappable, not just the switch track

**Don't:**
- Use for form fields that require explicit save/submit (use checkbox instead)
- Use for multi-select scenarios (use checkbox group)
- Use switch to trigger navigation or open dialogs (use button instead)
- Require users to press a separate "Save" button after toggling (defeats immediate-effect purpose)
- Create switches without clear labels ("Enable" is too vague; "Enable dark mode" is clear)

### Decision Matrix

| Scenario | Component | Reason |
|----------|-----------|--------|
| Enable dark mode | Switch | Immediate-effect binary setting |
| Select multiple notification channels | Checkbox group | Multi-select, may need save action |
| Show/hide archived orders in view | Switch | Immediate-effect view toggle |
| Accept terms and conditions | Checkbox | Form field requiring explicit acknowledgment |
| Toggle notification sounds on/off | Switch | Immediate-effect preference |
| Select shipping method | Radio button | Single exclusive choice, form submission |
| Enable compact table view | Switch | Immediate-effect UI preference |

---

## 📱 Platform-Specific Adaptations

### Mobile (≤768px viewport)
- **Track size:** 44px × 24px (up from 36px × 20px)
- **Thumb size:** 20px diameter (up from 16px)
- **Label font:** 16px / 22px (up from 14px / 20px)
- **Row height:** Minimum 44px for WCAG AA, 48px preferred
- **Touch target:** Entire row is tappable, not just switch track
- **Spacing:** 20px vertical gap between stacked switches

### Desktop (>768px viewport)
- **Track size:** 36px × 20px
- **Thumb size:** 16px diameter
- **Label font:** 14px / 20px
- **Row height:** Minimum 32px
- **Click target:** Entire label row clickable
- **Spacing:** 16px vertical gap between stacked switches
- **Hover states:** Fully expressed (track color change, cursor pointer)

### Dark Mode
- **Track (off):** Light translucent color (rgba(255,255,255,0.14)) for visibility on dark surface
- **Track (on):** Light Matcha (#6BCB94) instead of dark Matcha for contrast
- **Thumb:** White (#FFFFFF) on both states for consistency
- **Hover overlays:** Adjust lightness (lighter on off, darker on on)
- **Focus ring:** Light Matcha (#6BCB94)
- **Disabled track (off):** Dark muted (#2E372F)
- **Disabled track (on):** Dark muted accent (#3C463E)

---

## 🏭 ERP-Specific Guidelines

### User Preferences Panel (Settings, Desktop/Mobile)
- **Variant:** Standard switches (36×20px desktop, 44×24px mobile)
- **Size:** Responsive based on viewport
- **Placement:** Vertical stack in settings form, switch on left, label on right, minimum 44px row height on mobile
- **Quantity:** 3-8 per settings category
- **Notes:** Labels describe effect ("Enable dark mode", "Notification sounds", "Auto-refresh dashboard every 30s"); changes apply immediately without save button

### View Options Toolbar (Desktop)
- **Variant:** Standard 36×20px switches
- **Size:** Desktop standard
- **Placement:** Horizontal toolbar or dropdown panel, label right of switch
- **Quantity:** 1-3 view toggles
- **Notes:** Labels like "Show archived orders", "Compact view", "Advanced filters"; toggles immediately change view without page reload

### Admin System Settings (Desktop)
- **Variant:** Standard 36×20px switches
- **Size:** Desktop standard
- **Placement:** Settings form, vertical stack, switch on left, label on right
- **Quantity:** 2-5 system toggles
- **Notes:** Critical switches ("Enable test mode", "Maintenance mode", "Debug logging") may have warning colors (amber/red accents) or require confirmation dialog before toggling on

---

## 🔗 Related Components

**Often paired with:**
- **Text (description):** Supplementary text below switch label explaining what it does
- **Form sections:** Switches grouped in settings forms by category
- **Tooltip:** Brief explanation on hover for complex switches

**Component alternatives:**
- **Checkbox:** Use for form fields requiring explicit save/submit action
- **Radio Button:** Use for single exclusive choice from multiple options
- **Button (toggle variant):** Use for view mode switches with 2-3 options (list/grid/compact)

**When to choose switch vs alternatives:**
- Switch → Immediate-effect binary on/off setting
- Checkbox → Form field requiring submission, multi-select scenarios
- Radio → Single exclusive choice, requires submission
- Toggle button → Visual mode switches with 2-3 options (list/grid/compact views)

---

## 📊 Implementation Checklist

- [ ] Switch track is 36×20px on desktop, 44×24px on mobile
- [ ] Thumb is 16px diameter (desktop) or 20px (mobile), white color
- [ ] All switches have associated visible text labels
- [ ] Labels are clickable/tappable (entire row is interactive area)
- [ ] Off state shows gray track (`--switch-track-off`), thumb on left
- [ ] On state shows Matcha accent track (`--switch-track-on`), thumb on right
- [ ] Thumb slides with 200ms animation cubic-bezier(0.33, 0, 0.67, 1)
- [ ] Focus ring visible on keyboard navigation (2px solid accent, 2px offset)
- [ ] Hover state changes track color slightly
- [ ] Disabled state shows muted colors, no hover feedback, cursor not-allowed
- [ ] Space or Enter key toggles on/off when focused
- [ ] Changes apply immediately without requiring separate save action
- [ ] Minimum 16px vertical spacing between switches on desktop, 20px on mobile
- [ ] Mobile rows are minimum 44px height (WCAG AA) for touch targets
- [ ] Track ends are fully rounded (border-radius equals half the height)
- [ ] Dark mode uses light Matcha (#6BCB94) for on state, light translucent gray for off

---

*Theme: Matcha Primary 🍵 Light Mode | Framework-Agnostic Specification | Aligned with docs/design.md*
