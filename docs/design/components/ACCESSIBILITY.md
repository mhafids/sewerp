# Accessibility Guidelines
## WCAG 2.1 Compliance for SewERP Design System

---

## 📋 Overview

SewERP Design System dirancang untuk memenuhi **WCAG 2.1 Level AA** sebagai baseline, dengan target **Level AAA** untuk aplikasi mobile lantai pabrik. Aksesibilitas bukan fitur opsional - ini adalah persyaratan fundamental agar semua pekerja, terlepas dari kemampuan fisik atau kondisi lingkungan kerja, dapat menggunakan sistem dengan efektif.

### Why Accessibility Matters for SewERP

- **Factory Floor Environment:** Pekerja memakai sarung tangan, bekerja di bawah lampu terang, dan sering multitasking
- **Diverse Users:** Operator dengan berbagai usia dan kemampuan penglihatan
- **Legal Compliance:** Memenuhi regulasi ketenagakerjaan
- **Business Impact:** Worker yang produktif = output lebih tinggi

---

## 🎯 WCAG Levels

### Level A (Minimum - NOT ACCEPTABLE)
- Basic accessibility
- **SewERP NEVER uses Level A alone**

### Level AA (Required - Desktop)
- **Contrast:** 4.5:1 for normal text, 3:1 for large text
- **Keyboard:** Full keyboard navigation
- **Labels:** All inputs labeled
- **Focus:** Visible focus indicators
- **Target Size:** 24×24px minimum

### Level AAA (Target - Mobile/Factory)
- **Contrast:** 7:1 for normal text, 4.5:1 for large text
- **Target Size:** 44×44px minimum (SewERP uses 48×48px)
- **Enhanced contrast** in all conditions
- **Clear focus** indicators

---

## 🎨 Color Contrast Requirements

### Contrast Ratios

#### Desktop (WCAG AA - 4.5:1)

| Element | Colors | Ratio | Status |
|---------|--------|-------|--------|
| Primary text on canvas | `#1A1A1A` on `#F3F3F3` | 15.7:1 | ✅ AAA |
| Primary text on surface | `#1A1A1A` on `#FFFFFF` | 17.4:1 | ✅ AAA |
| Secondary text on surface | `#5C5C5C` on `#FFFFFF` | 6.7:1 | ✅ AAA |
| Tertiary text on surface | `#6B6B6B` on `#FFFFFF` | 5.4:1 | ✅ AAA |
| Matcha button text | `#FFFFFF` on `#3F7D58` | 4.9:1 | ✅ AA |
| Danger button text | `#FFFFFF` on `#C42B1C` | 5.7:1 | ✅ AAA |

#### Mobile/Factory (WCAG AAA - 7:1)

| Element | Colors | Ratio | Status |
|---------|--------|-------|--------|
| Primary text | `#1A1A1A` on `#FFFFFF` | 17.4:1 | ✅ AAA |
| Button text (Matcha Dark) | `#0B120F` on `#6BCB94` | 11.2:1 | ✅ AAA |
| QC text | `#0B5A56` on `#E6F7F5` | 7.3:1 | ✅ AAA |
| Production text | `#6B4A00` on `#FFF4CE` | 8.1:1 | ✅ AAA |

### Testing Contrast

**Luminance calculation:**
Contrast ratio is calculated using relative luminance of two colors. The formula involves converting RGB values to relative luminance, then comparing the brightest to darkest color.

**Steps:**
1. Convert RGB values to sRGB (0-1 range)
2. Apply gamma correction
3. Calculate relative luminance using weighted formula
4. Compare brightest vs darkest with offset
5. Result: ratio from 1:1 (no contrast) to 21:1 (maximum)

**Example:** `#1A1A1A` on `#FFFFFF` = 17.4:1 (excellent AAA contrast)

### Contrast Checklist

- [ ] Primary text: ≥ 4.5:1 (desktop) / ≥ 7:1 (mobile)
- [ ] Secondary text: ≥ 4.5:1
- [ ] Large text (≥18px bold / ≥24px): ≥ 3:1
- [ ] UI components (buttons, inputs): ≥ 3:1 against background
- [ ] Focus indicators: ≥ 3:1 against background
- [ ] Status icons: ≥ 3:1 (or paired with text)
- [ ] Charts/graphs: ≥ 3:1 for all data points

---

## ⌨️ Keyboard Navigation

### Required Support

#### Global Navigation
| Key | Action |
|-----|--------|
| `Tab` | Move focus forward |
| `Shift + Tab` | Move focus backward |
| `Enter` | Activate button/link |
| `Space` | Activate button/checkbox/switch |
| `Esc` | Close dialog/dropdown |
| `Arrow Keys` | Navigate menu/tabs/listbox |
| `/` or `Ctrl+K` | Open search/command palette |

#### Component-Specific

**Button:**
- `Enter` / `Space` → Activate

**Checkbox:**
- `Space` → Toggle checked

**Radio Group:**
- `Arrow Up/Down` → Select previous/next
- `Space` → Select current

**Tabs:**
- `Arrow Left/Right` → Navigate tabs
- `Home` → First tab
- `End` → Last tab

**Dialog:**
- `Esc` → Close dialog
- `Tab` → Cycle focus (trapped inside)

**Dropdown Menu:**
- `Arrow Up/Down` → Navigate items
- `Enter` → Select item
- `Esc` → Close menu
- `Home` → First item
- `End` → Last item

**Data Grid:**
- `Arrow Keys` → Navigate cells
- `Home` → First cell in row
- `End` → Last cell in row
- `Ctrl+Home` → First cell
- `Ctrl+End` → Last cell
- `Page Up/Down` → Scroll page

### Focus Management

**Always show focus indicators:**
- Use `:focus-visible` pseudo-class
- 2px solid outline in accent color
- 2px offset from element edge
- Never remove outline entirely

**Wrong approach:**
- Universal outline removal (outline: none on all elements)
- No visible focus indication
- Users can't track keyboard position

**Correct approaches:**
- Keep default focus styles
- Or provide custom focus indicator with sufficient contrast
- Use box-shadow as alternative to outline

### Focus Trap (Modal/Dialog)

**Focus trap behavior:**
1. Find all focusable elements inside modal
2. Identify first and last focusable element
3. Trap Tab navigation between first and last
4. Shift+Tab on first → focus last
5. Tab on last → focus first
6. Escape key closes modal
7. Focus first element on open

**Focusable selectors:**
- Enabled buttons
- Enabled inputs, selects, textareas
- Links with href
- Elements with tabindex ≥ 0

---

## 🏷️ ARIA Attributes

### Landmark Roles

**Page structure landmarks:**
- Header with `role="banner"`
- Main navigation with `role="navigation"` and `aria-label`
- Complementary sidebar with `role="complementary"` and `aria-label`
- Main content with `role="main"` and `aria-label`
- Footer with `role="contentinfo"`

### Component ARIA

#### Button

**Icon-only button (requires label):**
- Must have `aria-label` attribute
- Icon has `aria-hidden="true"`
- Label describes action clearly

**Button opening dialog:**
- `aria-haspopup="dialog"`
- `aria-controls` points to dialog ID
- Announces relationship to screen readers

**Toggle button:**
- `role="switch"` for toggle behavior
- `aria-pressed="false"` or `"true"`
- `aria-label` describes toggle purpose

#### Checkbox

**Standard checkbox:**
- `role="checkbox"`
- `aria-checked="true"` or `"false"`
- `aria-required="true"` if mandatory
- Label describes choice

#### Tabs

**Tab structure:**
- Container: `role="tablist"` with `aria-label`
- Each tab: `role="tab"`
- Active tab: `aria-selected="true"`
- Inactive tabs: `aria-selected="false"`
- Each tab: `aria-controls` points to panel ID
- Each tab: unique `id` for reference

**Panel structure:**
- `role="tabpanel"`
- `aria-labelledby` points to tab ID
- Unique `id` for reference

#### Dialog

**Dialog structure:**
- `role="dialog"`
- `aria-modal="true"` (traps focus)
- `aria-labelledby` points to title ID
- `aria-describedby` points to description ID (optional)

**Content:**
- Title with unique ID
- Description with unique ID (if needed)
- Action buttons

#### Live Regions

**Alert (urgent):**
- `role="alert"`
- `aria-live="assertive"` (interrupts screen reader)
- `aria-atomic="true"` (reads entire content)
- Used for errors, success confirmations

**Status (less urgent):**
- `role="status"`
- `aria-live="polite"` (waits for pause)
- `aria-atomic="true"`
- Used for loading states, progress updates

**Loading state:**
- `aria-live="polite"`
- `aria-busy="true"` while loading
- Visually hidden text describes state

---

## 📱 Touch Target Size

### Requirements

| Platform | WCAG AA | WCAG AAA | SewERP |
|----------|---------|----------|--------|
| Desktop | 24×24px | - | 32×32px |
| Mobile | 24×24px | 44×44px | **48×48px** |
| Factory Floor | - | - | **48×48px** |

**Why 48px?** Pekerja sering memakai sarung tangan dan multitasking.

### Implementation Guidelines

**Desktop sizing:**
- Buttons: 32px minimum height and width
- Checkboxes: 32px minimum
- Switches: 32px minimum
- Icon buttons: 32px × 32px

**Mobile & Factory Floor sizing (max-width 768px):**
- All interactive elements: 48px minimum
- Buttons: 48px height, full width or min 48px width
- Checkboxes: 48px × 48px touch area
- Switches: 48px height
- Use `!important` to override component defaults if needed

**Minimum spacing:**
- 8px gap between adjacent touch targets
- Prevents accidental taps on wrong element
- Critical for mobile and gloved operation

---

## 🔊 Screen Reader Support

### Screen Reader Only Text

**Visually hidden class:**
Content hidden from screen but readable by screen readers:
- Positioned absolutely off-screen
- 1px × 1px size (not 0 to avoid being ignored)
- Clipped to 0 × 0 rectangle
- No visible overflow
- No wrapping
- No border

**Focusable variant:**
Becomes visible when keyboard focus reaches it:
- Returns to normal positioning
- Auto width and height
- Visible overflow
- Normal wrapping
- Used for "skip to main content" links

### Usage Examples

**Icon-only button:**
- Icon with `aria-hidden="true"`
- Visually hidden text describes action
- Screen reader reads: "Edit pesanan"

**Status indicator:**
- Visual badge/icon
- Screen reader text: "Status: "
- Visible text: "In Production"
- Full announcement: "Status: In Production"

**Loading spinner:**
- Visual spinner animation
- `aria-busy="true"` on container
- Visually hidden text: "Memuat data..."

**Skip to main content:**
- Visually hidden by default
- Becomes visible on keyboard focus
- Link jumps to main content area
- Improves keyboard navigation efficiency

### Announcement Patterns

**Success announcement (assertive):**
- Create element dynamically
- Set `role="alert"` and `aria-live="assertive"`
- Set text content
- Append to document body
- Remove after 3 seconds
- Interrupts screen reader immediately

**Status announcement (polite):**
- Use persistent status region
- Set `aria-live="polite"`
- Update text content when needed
- Waits for screen reader to pause
- Used for loading, progress updates

---

## 📝 Form Accessibility

### Label Association

**Correct approaches:**

**Explicit label (preferred):**
- Label with `for` attribute
- Points to input `id`
- Clicking label focuses input

**Implicit label:**
- Label wraps input
- No `for` needed
- Clicking label focuses input

**aria-label:**
- When visual label not desired
- Programmatic label only
- Screen readers read it

**Wrong approach:**
- Placeholder as only label
- No programmatic association
- Fails accessibility requirements

### Required Fields

**Visual and programmatic indication:**
- Visual asterisk (*) with aria-label "required"
- `required` attribute on input
- `aria-required="true"` for ARIA support
- Both are needed for full compatibility

### Error Messages

**Error association:**
- Input has `aria-invalid="true"` when error exists
- Input has `aria-describedby` pointing to error message ID
- Error message has unique ID
- Error message has `role="alert"` for announcement
- Screen reader announces error when focus enters field

### Fieldset Grouping

**Related field groups:**
- Wrap in `<fieldset>` element
- Add `<legend>` as group label
- Screen readers announce legend with each field
- Example: "Informasi Pengiriman" group with address fields

---

## 🎥 Motion & Animation

### Respect User Preferences

**Default behavior:**
- Smooth transitions enabled
- 150ms duration with easing
- Enhances visual feedback

**Reduced motion preference:**
- Media query: `prefers-reduced-motion: reduce`
- Disable all transitions
- Disable all animations
- Keep essential animations like focus indicators
- Instant state changes instead of animated

### Safe Animation Guidelines

✅ **Safe:**
- Fade in/out
- Slide in/out (< 200px)
- Scale (0.95 - 1.05)
- Color transitions

❌ **Avoid:**
- Spinning (> 360°)
- Parallax scrolling
- Autoplay videos
- Flashing (> 3 times/second)
- Large movements

---

## 🧪 Testing Tools

### Browser Extensions

1. **axe DevTools** (Chrome/Firefox)
   - Automated WCAG testing
   - 50+ accessibility rules

2. **WAVE** (Chrome/Firefox/Edge)
   - Visual feedback
   - Contrast checker

3. **Lighthouse** (Chrome DevTools)
   - Accessibility score
   - Performance impact

### Manual Testing

**Keyboard-only test:**
1. Unplug mouse
2. Navigate entire app with Tab/Shift+Tab
3. Activate all actions with Enter/Space
4. Close all dialogs with Esc

**Screen reader test (NVDA - Windows):**
1. Install NVDA (free)
2. Enable screen reader
3. Navigate with arrows
4. Listen to all announcements

**Screen reader test (VoiceOver - macOS):**
1. Enable VoiceOver (Cmd+F5)
2. Navigate with VO+Arrow keys
3. Verify all content announced

**Color contrast test:**
1. Use browser extension or tool
2. Test all text against backgrounds
3. Test focus indicators
4. Test under factory lighting

### Automated Testing Pattern

Integrate accessibility testing into CI/CD:
1. Navigate to page under test
2. Inject axe-core library
3. Run accessibility checks
4. Assert no violations found
5. Generate detailed report
6. Fail build if violations exist

---

## ✅ Accessibility Checklist

### Every Component MUST:

- [ ] **Keyboard:** Fully navigable with keyboard
- [ ] **Focus:** Visible focus indicator (2px, offset 2px)
- [ ] **Labels:** All inputs/buttons have accessible names
- [ ] **ARIA:** Appropriate roles and attributes
- [ ] **Contrast:** WCAG AA minimum (4.5:1)
- [ ] **Touch:** 32×32px desktop, 48×48px mobile
- [ ] **Motion:** Respects prefers-reduced-motion
- [ ] **Screen Reader:** All content announced properly

### Forms MUST:

- [ ] All inputs labeled
- [ ] Required fields indicated
- [ ] Error messages associated with inputs
- [ ] Validation on submit, not on blur
- [ ] Success confirmation announced

### Interactive Components MUST:

- [ ] Keyboard-activatable
- [ ] Focus-visible
- [ ] State changes announced
- [ ] Loading states indicated
- [ ] Errors recoverable

---

## 📚 Resources

### Official Guidelines
- [WCAG 2.1](https://www.w3.org/WAI/WCAG21/quickref/)
- [ARIA Authoring Practices](https://www.w3.org/WAI/ARIA/apg/)
- [WebAIM Articles](https://webaim.org/articles/)

### Testing Tools
- [axe DevTools](https://www.deque.com/axe/devtools/)
- [WAVE Browser Extension](https://wave.webaim.org/extension/)
- [Lighthouse](https://developers.google.com/web/tools/lighthouse)
- [Contrast Checker](https://webaim.org/resources/contrastchecker/)

### Screen Readers
- [NVDA (Windows - Free)](https://www.nvaccess.org/)
- [JAWS (Windows - Paid)](https://www.freedomscientific.com/products/software/jaws/)
- [VoiceOver (macOS/iOS - Built-in)](https://www.apple.com/accessibility/voiceover/)

---

*Accessibility Guidelines | WCAG 2.1 AA/AAA | Last updated: December 2026*