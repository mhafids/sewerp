# Text Area Component - Dark Mode
> Multi-line text input for capturing longer user content

## 🎯 Purpose & Usage

**What it is:** Text Area is a multi-line input control that allows users to enter and edit longer text content in dark mode environments. In SewERP, text areas capture addresses, notes, comments, and detailed descriptions during night shifts and low-light factory operations.

**When to use:**
- Multi-line text: delivery addresses, special instructions, internal notes during evening shifts
- Long descriptions: product specifications, defect descriptions, work orders in dark mode
- Comments and feedback: QC rejection reasons, production notes, customer requests on night shift tablets
- Night operations: Factory floor data entry, QC mobile inspections after hours

**When NOT to use:**
- **Short single-line text** → Use text field for names, codes, quantities (1-2 words)
- **Formatted content** → Use rich text editor for content needing bold, lists, links

**ERP Context:**
- **Order Form (Desktop/Mobile, Night Shift):** Delivery address entry during evening operations, special instructions, custom design notes
- **QC Form (Mobile, After Hours):** Defect description during night shift inspections, rejection reason, inspector comments under factory lighting
- **Production Notes (Desktop/Mobile):** Work order details for night crew, machine settings, material specifications

---

## 🎨 Visual Properties

### Appearance Variants

#### Outline (Standard)
- **Visual:** Transparent or dark surface background, 1px light border, label above, resizable vertically, light text
- **Purpose:** Default for all text areas in dark mode, clear boundaries on dark surface
- **Tokens:** `--textarea-border` (rgba(255,255,255,0.14)), `--textarea-bg` (transparent or #2A332C)
- **Priority:** Standard visual weight, familiar form input with high contrast

#### Filled
- **Visual:** Subtle dark background fill, bottom border only, label above
- **Purpose:** Alternative style for dense forms or specific contexts
- **Tokens:** `--textarea-bg-filled` (#2E372F), `--textarea-border-bottom` (rgba(255,255,255,0.14))
- **Priority:** Slightly reduced visual weight, more compact

### Size Options

#### Desktop Standard
- **Min Height:** 80px (approximately 4 lines of 14px/20px text)
- **Padding:** 8px horizontal, 8px vertical
- **Font:** 14px / 20px white input text, 12px / 16px light gray label
- **Resize:** Vertical only (user can drag to expand)
- **Use case:** All desktop forms during night shifts, standard keyboard input

#### Mobile Touch
- **Min Height:** 96px (approximately 4 lines at 16px font)
- **Padding:** 12px horizontal, 12px vertical  
- **Font:** 16px / 22px white input text (prevents iOS zoom), 12px / 16px light gray label
- **Resize:** Disabled on mobile (fixed height or auto-expand)
- **Use case:** Mobile forms on factory floor tablets at night, QC inspections after hours

#### Compact (Dense Forms)
- **Min Height:** 60px (approximately 3 lines)
- **Padding:** 6px horizontal, 6px vertical
- **Font:** 13px / 18px input text, 11px / 14px label
- **Resize:** Vertical only
- **Use case:** Dense admin interfaces, power user forms, space-constrained dialogs

#### Large (Emphasis)
- **Min Height:** 120px (approximately 6 lines)
- **Padding:** 12px horizontal, 12px vertical
- **Font:** 16px / 22px input text, 12px / 16px label
- **Resize:** Vertical only
- **Use case:** Primary content input, long-form notes, emphasis on text entry

### Color Tokens

| Element | Light Token | Dark Token | Description |
|---------|-------------|------------|--------------|
| Border (default) | `--textarea-border` (#D1D1D1) | `--textarea-border` (rgba(255,255,255,0.14)) | Light stroke on dark, 1px |
| Background | `--textarea-bg` (transparent or #FFFFFF) | `--textarea-bg` (transparent or #2A332C) | Transparent or dark surface |
| Border (hover) | `--textarea-border-hover` (#3F7D58) | `--textarea-border-hover` (#6BCB94) | Light accent preview |
| Border (focus) | `--textarea-border-focus` (#3F7D58) | `--textarea-border-focus` (#6BCB94) | Light accent, 2px width |
| Border (error) | `--textarea-border-error` (#C42B1C) | `--textarea-border-error` (#FF99A4) | Light red danger |
| Input text | `--color-text-primary` (#1A1A1A) | `--color-text-primary` (#FFFFFF) | White user-entered text |
| Label text | `--color-text-secondary` (#5C5C5C) | `--color-text-secondary` (#C7C7C7) | Light field label above |
| Placeholder | `--color-text-tertiary` (#6B6B6B) | `--color-text-tertiary` (#A0A0A0) | Light hint text |
| Character count | `--color-text-secondary` (#5C5C5C) | `--color-text-secondary` (#C7C7C7) | Light text, right-aligned |
| Character count (warning) | `--color-warning` (#9A5B00) | `--color-warning` (#F2C94C) | Light amber when near limit |
| Character count (error) | `--textarea-error-text` (#C42B1C) | `--textarea-error-text` (#FF99A4) | Light red when over limit |
| Error text | `--textarea-error-text` (#C42B1C) | `--textarea-error-text` (#FF99A4) | Light red error message |
| Disabled background | `--textarea-bg-disabled` (#F0F0F0) | `--textarea-bg-disabled` (#2E372F) | Dark muted fill |
| Disabled text | `--color-text-disabled` (#BDBDBD) | `--color-text-disabled` (#6E6E6E) | Low contrast |
| Disabled border | `--textarea-border-disabled` (#E5E5E5) | `--textarea-border-disabled` (rgba(255,255,255,0.08)) | Very muted stroke |
| Resize handle | `--color-stroke-default` (#D1D1D1) | `--color-stroke-default` (rgba(255,255,255,0.14)) | Bottom-right corner |
| Selection background | rgba(63,125,88,0.3) | rgba(107,203,148,0.3) | Text selection highlight |
| Scrollbar track | `--color-bg-subtle` (#F9F9F9) | `--color-bg-subtle` (#2E372F) | Scrollbar background |
| Scrollbar thumb | `--color-stroke-strong` (#BDBDBD) | `--color-stroke-strong` (#757575) | Scrollbar handle |

---

## 🔄 States & Behaviors

### Default (Empty)
- **Visual:** Light border 1px, light placeholder text visible, light label above, resize handle visible (desktop)
- **Trigger:** Initial render, cleared input
- **Duration:** Static
- **Tokens:** `--textarea-border` (rgba(255,255,255,0.14)), `--color-text-tertiary` (#A0A0A0) for placeholder

### Filled (With Value)
- **Visual:** Light border 1px, white user text visible, light label above, scrollbar if content exceeds height
- **Trigger:** User types text
- **Duration:** Static
- **Tokens:** `--textarea-border`, `--color-text-primary` (#FFFFFF) for input text

### Hover
- **Visual:** Border changes to light accent color (#6BCB94)
- **Trigger:** Pointer enters textarea bounds
- **Duration:** 150ms transition cubic-bezier(0.33, 0, 0.67, 1)
- **Tokens:** `--textarea-border-hover` (#6BCB94)

### Focus (Active)
- **Visual:** Border thickens to 2px light accent color, white cursor blinking in textarea
- **Trigger:** Click/tap textarea, Tab navigation
- **Duration:** Instant, persists until blur
- **Tokens:** `--textarea-border-focus` (#6BCB94), 2px width, white cursor

### Typing (User Input)
- **Visual:** White text appears as user types, cursor advances, scrollbar may appear
- **Trigger:** Keyboard input, paste, voice input
- **Duration:** Continuous during input
- **Tokens:** `--color-text-primary` (#FFFFFF), cursor blinking 1000ms cycle

### Character Count Warning
- **Visual:** Character counter turns light amber when 90% of maxlength reached
- **Trigger:** Character count >= 90% of maxlength
- **Duration:** Static until count decreases
- **Tokens:** `--color-warning` (#F2C94C) for counter text
- **Example:** "450 / 500" in light amber when 450+ characters entered

### Character Count Error
- **Visual:** Character counter turns light red when maxlength exceeded (if not enforced)
- **Trigger:** Character count > maxlength (soft limit)
- **Duration:** Static until count decreases
- **Tokens:** `--textarea-error-text` (#FF99A4) for counter text
- **Note:** Hard maxlength prevents input beyond limit; soft limit shows error but allows input

### Error (Validation)
- **Visual:** Light red border, error message below in light red text, optional error icon
- **Trigger:** Validation fails (required field empty, exceeds max length, contains invalid characters)
- **Duration:** Static until corrected and revalidated
- **Tokens:** `--textarea-border-error` (#FF99A4), `--textarea-error-text` (#FF99A4)

### Disabled
- **Visual:** Dark muted background, low-contrast text, cursor not-allowed, no hover/focus, no resize
- **Trigger:** Disabled attribute set
- **Duration:** Static
- **Tokens:** `--textarea-bg-disabled` (#2E372F), `--color-text-disabled` (#6E6E6E), `--textarea-border-disabled` (rgba(255,255,255,0.08))

### Read-only
- **Visual:** Similar to default but no cursor, no resize handle, subtle background tint
- **Trigger:** Read-only attribute set
- **Duration:** Static
- **Tokens:** `--color-bg-subtle` (#2E372F), normal text color, no focus ring
- **Use case:** Displaying existing content that shouldn't be edited (order confirmation, historical notes)

### Auto-expand (Mobile)
- **Visual:** Textarea grows vertically as content increases, no scrollbar, no resize handle
- **Trigger:** Content exceeds current height
- **Duration:** Instant expansion (or 150ms smooth growth)
- **Tokens:** Same as filled state
- **Behavior:** Height increases to accommodate content, up to maximum (e.g., 400px)

### Scrolling (Overflow)
- **Visual:** Scrollbar appears on right side when content exceeds height
- **Trigger:** Content height > textarea height
- **Duration:** Static while content overflows
- **Tokens:** `--color-bg-subtle` (#2E372F) for track, `--color-stroke-strong` (#757575) for thumb
- **Behavior:** Scrollbar styles match dark mode theme

---

## 📐 Layout & Spacing

**Min Height:**
- Compact: 60px (approximately 3 lines of 13px/18px text)
- Desktop Standard: 80px (approximately 4 lines of 14px/20px text)
- Mobile: 96px (approximately 4 lines of 16px/22px text)
- Large: 120px (approximately 6 lines of 16px/22px text)

**Max Height:**
- Desktop: 400px (enforced max before scrollbar)
- Mobile: 300px (enforced max before scrollbar or auto-expand limit)
- Auto-expand: Grows indefinitely or up to viewport limit

**Padding:**
- Compact: 6px horizontal, 6px vertical
- Desktop: 8px horizontal, 8px vertical
- Mobile: 12px horizontal, 12px vertical
- Large: 12px horizontal, 12px vertical

**Label:**
- Position: Above textarea, 4px gap
- Font: 12px / 16px SemiBold (Caption 1 Strong), light gray #C7C7C7
- Required indicator: Light red asterisk (*) after label text
- Optional indicator: Light gray "(optional)" after label text

**Character Count:**
- Position: Below textarea, right-aligned, 4px gap
- Font: 12px / 16px Regular (Caption 1), light gray #C7C7C7
- Format: "45 / 500" (current / maximum) or "45 characters" (no maximum)
- Warning: Turns light amber #F2C94C at 90% capacity
- Error: Turns light red #FF99A4 when over limit

**Error Message:**
- Position: Below textarea, left-aligned, 4px gap (same line as character count if both present)
- Font: 12px / 16px Regular (Caption 1), light red #FF99A4
- Icon: Optional Warning12Filled icon before message
- Stacking: If both error and character count, error on left, count on right

**Helper Text:**
- Position: Below textarea, left-aligned, 4px gap
- Font: 12px / 16px Regular (Caption 1), light gray #C7C7C7
- Purpose: Provide guidance ("Include landmarks and contact number")
- Priority: Replaced by error message when validation fails

**External Spacing:**
- Minimum 16px vertical spacing between stacked form fields (desktop)
- Minimum 20px vertical spacing between stacked form fields (mobile)
- In forms: consistent left alignment of labels and textareas

**Width:**
- Desktop: 100% container width or fixed (e.g., 500px for addresses, 600px for descriptions)
- Mobile: 100% container width (full bleed minus page padding)
- Minimum: 200px
- Maximum: 100% container or 800px (readability limit)

**Resize Handle:**
- Desktop: Visible in bottom-right corner, 16×16px target area
- Visual: Light gray diagonal lines (resize: vertical CSS property shows browser-native handle)
- Mobile: Hidden (resize: none)
- Interaction: Drag to increase height, snap to 20px increments

**Border:**
- Width: 1px default, 2px focus
- Radius: 4px (Windows 11 standard)
- Style: Solid
- Inset: Border is outside textarea content (box-sizing: border-box)

---

## ♿ Accessibility Requirements

**Contrast Ratios:**
- Input text: 4.5:1 minimum (White #FFFFFF on dark canvas #1B221D = 15.8:1 ✅ WCAG AAA)
- Label text: 4.5:1 minimum (Light gray #C7C7C7 on dark canvas #1B221D = 9.8:1 ✅ WCAG AAA)
- Placeholder: 4.5:1 minimum (Light gray #A0A0A0 on dark canvas #1B221D = 6.2:1 ✅ WCAG AA)
- Border: 3:1 minimum against background (UI component contrast, light border on dark surface sufficient)
- Error text: 4.5:1 minimum (Light red #FF99A4 on dark canvas #1B221D = 6.9:1 ✅ WCAG AA)

**Keyboard Navigation:**
- **Focus:** Tab key focuses textarea, visible 2px light accent border (#6BCB94)
- **Typing:** Standard multi-line text input behavior, Enter creates new line
- **Tab key in focused textarea:** Inserts tab character (optional implementation) or moves to next field (default browser behavior)
- **Escape:** Optional: clears input or cancels edit (not standard, requires explicit implementation)
- **Ctrl/Cmd + A:** Select all text
- **Ctrl/Cmd + Z/Y:** Undo/redo
- **Arrow keys:** Navigate cursor through text
- **Home/End:** Jump to line start/end
- **Page Up/Down:** Scroll content (if overflow)

**Screen Reader:**
- **Role:** Implicit `textbox` role with `aria-multiline="true"`
- **Label:** Associated via label element wrapping or `for` attribute, never use placeholder as label
- **Placeholder:** Announced as hint after label, not as label itself
- **Character count:** Linked via `aria-describedby`, announced as "45 of 500 characters"
- **Helper text:** Linked via `aria-describedby`, announced with label
- **Error message:** Linked via `aria-describedby`, announced with `aria-invalid="true"`
- **Required:** Indicate with `aria-required="true"` and visual asterisk (*) in label
- **Read-only:** Indicate with `aria-readonly="true"`
- **Disabled:** Indicate with `aria-disabled="true"`
- **Announcement pattern:** "[Label], edit text, multi-line, [current value], [helper text], [character count]"

**Touch Targets:**
- Desktop: 80px minimum height sufficient for click target
- Mobile: 96px minimum height for comfortable typing area
- Label: Entire label is clickable to focus textarea
- Resize handle: 16×16px minimum (desktop only)

**Focus Management:**
- Visible focus indicator required (2px light accent border)
- Focus indicator must have 3:1 contrast against adjacent colors
- Don't remove focus indicator (accessibility violation)
- Focus ring appears only on keyboard focus (not mouse click, optional refinement)

**Error Handling:**
- Error must be announced to screen readers via `aria-live` or `aria-describedby`
- Error must not rely on color alone (include icon and text)
- Error message must be specific ("Address is required" not "Invalid input")
- Clear errors when user begins correcting (live validation)

---

## 🎯 Usage Rules

### Mandatory Requirements

1. **Labels are required:** Every textarea must have a visible label above (never use placeholder as label)
   - Label format: "[Field Name]" with optional "*" for required or "(optional)" for optional
   - Example: "Delivery Address *" or "Additional Notes (optional)"

2. **Character limits shown:** If maxlength is set, display character count "current / max" below textarea
   - Format: "145 / 500" right-aligned below textarea
   - Turn amber at 90% (450/500), red if over soft limit
   - Update in real-time as user types

3. **Appropriate min height:** Minimum 4 visible lines (80px desktop, 96px mobile) to indicate multi-line input
   - Prevents confusion with single-line text field
   - Shows enough content to understand context without scrolling

4. **High contrast in dark mode:** White text (#FFFFFF) on dark canvas, light border (rgba(255,255,255,0.14)), minimum 15:1 contrast
   - Critical for factory floor visibility under varied lighting
   - Light Matcha accent (#6BCB94) for focus states

### Best Practices

**Do:**
- Use specific labels ("Delivery Address", "Special Instructions", "Defect Description", "Production Notes")
- Provide helpful placeholders ("Include landmarks, floor number, and contact person" for address)
- Show character count for fields with limits (500 for notes, 1000 for descriptions, 2000 for detailed specs)
- Allow vertical resize on desktop (users can expand if needed, respects user preference)
- Set reasonable maxlength (500 for short notes, 1000 for descriptions, 2000 for specifications, 5000 for detailed reports)
- Use auto-expand on mobile instead of resize handle (better UX, avoids resize handle tap issues)
- Provide helper text for complex requirements ("Format: [instructions]" or "Include: [required elements]")
- Use white text #FFFFFF for high visibility in dark mode
- Use light borders rgba(255,255,255,0.14) that stand out on dark surfaces
- Match scrollbar styling to dark theme (dark track, light thumb)

**Don't:**
- Use for single-line input (use text field instead, textarea implies multi-line)
- Make textarea too small (<4 lines visible, creates bad UX)
- Disable resize on desktop without good reason (users prefer control)
- Use vague labels ("Comments" vs "QC Inspector Comments", "Notes" vs "Production Setup Notes")
- Forget to handle overflow (scrollbar should appear when content exceeds height)
- Use placeholder as only label (accessibility violation, placeholder disappears on input)
- Enforce hard character limits too strictly (allow slight overflow, show warning)
- Forget to show character count when maxlength is set (users need to know limit)
- Use dark Matcha #3F7D58 in dark mode (use light Matcha #6BCB94 for visibility)
- Use low-contrast borders in dark mode (must be light and visible)

### Decision Matrix

| Scenario | Component | Min Height | Max Length | Resize |
|----------|-----------|------------|------------|--------|
| Delivery address (multi-line) | Text area | 80px (4 lines) | 500 | Vertical (desktop) |
| Customer name | Text field | N/A | 100 | No |
| Special delivery instructions | Text area | 80px | 1000 | Vertical |
| Product code | Text field | N/A | 20 | No |
| QC defect description | Text area | 96px (mobile) | 2000 | Auto-expand (mobile) |
| Quantity | Text field (number) | N/A | N/A | No |
| Production notes | Text area | 120px (large) | 5000 | Vertical |
| Email address | Text field (email) | N/A | 100 | No |
| Machine setup instructions | Text area | 120px | 3000 | Vertical |
| Order PO number | Text field | N/A | 50 | No |

---

## 📱 Platform-Specific Adaptations

### Mobile (≤768px viewport)

**Size Adjustments:**
- **Min Height:** 96px (up from 80px desktop) for approximately 4 lines at 16px font
- **Font:** 16px / 22px input text (prevents iOS auto-zoom on focus)
- **Padding:** 12px (up from 8px desktop) for comfortable text entry
- **Width:** 100% container width for easier typing

**Interaction Changes:**
- **Resize:** Disabled (resize: none), consider auto-expand based on content instead
- **Touch target:** Entire textarea height, minimum 96px
- **Keyboard:** Appropriate inputmode not applicable (textarea is always multiline text)
- **Auto-expand:** Textarea grows as user types, up to maximum (e.g., 300px), then scrollbar appears

**Visual Adjustments:**
- **Border:** Slightly thicker (1.5px instead of 1px) for better visibility on small screens
- **Focus ring:** 2px remains same, but ensure high contrast on mobile displays
- **Label font:** 12px same as desktop (don't scale down further)
- **Scrollbar:** Thinner (8px instead of 12px) to maximize content area

**Keyboard Behavior:**
- **iOS:** Keyboard appears with suggested words bar, textarea scrolls into view
- **Android:** Keyboard appears, textarea may resize viewport
- **Done button:** iOS shows "Done" in keyboard, closes keyboard on tap
- **Return key:** Inserts new line (not "Search" or "Go" like text fields)

**Performance:**
- **Auto-expand:** Throttle height adjustments to 60fps, avoid jank
- **Smooth scroll:** Use native scrolling (no custom JavaScript)
- **Input debounce:** Debounce character count updates to avoid excessive re-renders (100ms)

### Desktop (>768px viewport)

**Size Standards:**
- **Min Height:** 80px (approximately 4 lines at 14px/20px)
- **Font:** 14px / 20px input text
- **Padding:** 8px all sides
- **Width:** Varies by field purpose (500px for addresses, 600px for descriptions)

**Interaction:**
- **Resize:** Vertical only (resize: vertical), allows user control
- **Hover:** Border changes to light accent color (#6BCB94)
- **Scrollbar:** Standard width (12px), custom styling to match dark theme
- **Mouse:** Click to focus, drag resize handle to adjust height

**Keyboard:**
- **Tab in textarea:** Inserts tab character (optional) or moves to next field (default)
  - Consider: Ctrl+Tab to move to next field if Tab inserts character
- **Shortcuts:** Ctrl/Cmd + A (select all), Ctrl/Cmd + Z (undo), Ctrl/Cmd + Y (redo)
- **Line break:** Enter creates new line (Shift+Enter same as Enter in textarea)

**Advanced Features:**
- **Word count:** Optional word count in addition to character count ("145 words, 980 characters")
- **Formatting hints:** Helper text can suggest basic formatting ("Use - for lists")
- **Paste handling:** Preserve line breaks from pasted content
- **Spellcheck:** Browser native spellcheck enabled by default

### Dark Mode Specific Adaptations

**Color Palette:**
- **Input text:** White #FFFFFF (never gray, maximum contrast)
- **Label:** Light gray #C7C7C7 (secondary text)
- **Placeholder:** Light gray #A0A0A0 (tertiary text)
- **Border default:** Light rgba(255,255,255,0.14)
- **Border focus:** Light Matcha #6BCB94 (never dark Matcha #3F7D58)
- **Border error:** Light red #FF99A4
- **Background:** Transparent or dark surface #2A332C
- **Disabled background:** Dark muted #2E372F

**Contrast Enhancements:**
- **Minimum 15:1** for input text on canvas (white on dark)
- **Minimum 9:1** for label text on canvas (light gray on dark)
- **Minimum 6:1** for placeholder text (light gray on dark)
- **Border contrast:** Ensure light border visible on both canvas and surface backgrounds

**Selection Styling:**
- **Text selection:** Light Matcha rgba(107,203,148,0.3) background
- **Cursor:** White #FFFFFF, 1px width, blinking 1000ms cycle
- **Scrollbar thumb:** Light gray #757575 (visible against dark track #2E372F)

**Factory Floor Optimization:**
- **Night shift visibility:** White text chosen specifically for maximum contrast under varied lighting
- **High contrast:** 15.8:1 ratio ensures text visible even with screen glare
- **Light borders:** rgba(255,255,255,0.14) stand out on dark tablets
- **Color testing:** Verified under cool white LED (5000K) and warm LED (3000K) factory lighting
- **Tablet optimization:** Increased padding (12px mobile) for gloved hand typing

---

## 🏭 ERP-Specific Guidelines

### Order Form Address Field (Desktop Dark Mode)

**Context:** Night shift order entry, desktop admin interface, delivery address input

**Textarea Configuration:**
- **Variant:** Outline textarea
- **Size:** 80px min height, 500px width, vertical resize enabled
- **Label:** "Delivery Address *" (12px light gray #C7C7C7, red asterisk)
- **Placeholder:** "Include full address, landmarks, floor number, and contact person"
- **Helper:** "Format: Street, Building, Floor, City, Postal Code" (light gray below textarea)
- **Character limit:** 500 characters with counter ("145 / 500" right-aligned)
- **Validation:** Required field, minimum 20 characters
- **Notes:**
  - White text #FFFFFF for high visibility during night shift
  - Light border rgba(255,255,255,0.14) stands out on dark form background
  - Focus shows light Matcha #6BCB94 2px border
  - Vertical resize allows users to expand if detailed address needed
  - Auto-save every 30 seconds (with save indicator)

### QC Mobile Defect Description (Mobile Dark Mode)

**Context:** Quality control inspection, mobile tablet, defect reporting after hours

**Textarea Configuration:**
- **Variant:** Outline textarea with auto-expand
- **Size:** 96px min height, 100% width, auto-expand enabled (max 300px)
- **Label:** "Defect Description *" (12px light gray, red asterisk)
- **Placeholder:** "Describe the defect in detail: location, severity, quantity affected"
- **Helper:** "Include: defect type, location on garment, number of pieces" (light gray below)
- **Character limit:** 2000 characters with counter
- **Validation:** Required field, minimum 50 characters
- **Behavior:**
  - Auto-expand as user types (no scrollbar until 300px height)
  - 16px white text prevents iOS zoom
  - 12px padding for comfortable gloved-hand typing
  - Character counter turns amber at 1800 characters (90%)
  - Focus shows light Matcha border, highly visible under factory lighting
- **Notes:**
  - QC mobile app runs in dark mode by default for night shift inspections
  - Large touch target (96px minimum) suitable for factory floor use
  - Auto-expand eliminates need for manual resize on mobile
  - Pairs with photo upload below textarea

### Production Notes Field (Desktop/Mobile Universal)

**Context:** Production work order, detailed setup instructions, machine configuration

**Textarea Configuration:**
- **Variant:** Outline textarea, large size
- **Size:** 
  - Desktop: 120px min height, 600px width, vertical resize
  - Mobile: 144px min height, 100% width, auto-expand to 400px
- **Label:** "Production Notes" (no asterisk, optional field)
- **Placeholder:** "Machine settings, material specifications, special instructions for production team"
- **Helper:** "Include setup time, material waste estimates, and quality checkpoints"
- **Character limit:** 5000 characters with counter and word count
- **Format:** Character count ("1,245 / 5,000") and word count ("185 words")
- **Validation:** Optional field, no minimum
- **Notes:**
  - Large size emphasizes importance of detailed notes
  - Desktop: Vertical resize for power users who write extensive notes
  - Mobile: Auto-expand to accommodate long instructions
  - White text #FFFFFF ensures readability for night shift production teams
  - Markdown-style formatting hints in helper text ("Use - for lists, # for sections")
  - Auto-save every 60 seconds with "Saving..." indicator

### Special Instructions Field (Order Form, Desktop/Mobile)

**Context:** Customer special requests, custom design notes, handling instructions

**Textarea Configuration:**
- **Variant:** Outline textarea
- **Size:**
  - Desktop: 80px min height, 500px width
  - Mobile: 96px min height, 100% width
- **Label:** "Special Instructions (optional)" (light gray text)
- **Placeholder:** "Any special requests, custom designs, or handling instructions"
- **Helper:** None (placeholder is sufficient)
- **Character limit:** 1000 characters with counter
- **Validation:** Optional, no minimum
- **Notes:**
  - Marked "(optional)" to reduce form completion pressure
  - Generous 1000 character limit for detailed custom requests
  - White text visible in dark mode for night shift order processing
  - Auto-save enabled to prevent data loss

### Inspector Comments (QC Report, Desktop Dark Mode)

**Context:** Quality control report, inspector notes, batch inspection summary

**Textarea Configuration:**
- **Variant:** Outline textarea with read-only state for historical records
- **Size:** 100px min height, 100% width (within report card)
- **Label:** "Inspector Comments" (light gray)
- **Placeholder:** "General observations, recommendations, issues found"
- **Character limit:** 3000 characters
- **States:**
  - **Editable:** During active inspection (white text, light border, resizable)
  - **Read-only:** After report submitted (light gray text, subtle background, no resize)
- **Notes:**
  - Becomes read-only after QC report is finalized
  - Read-only state uses subtle dark background #2E372F tint
  - Historical comments remain visible in dark mode for night shift review
  - Timestamp shown above textarea ("Inspected by [Name] on [Date] at [Time]")

---

## 🔗 Related Components

**Often paired with:**

- **Text Field:** Single-line fields above/below textarea in forms (Name, Email above Address textarea)
  - **Pattern:** Short fields first, textarea last in form section
  - **Example:** Customer Name + Phone + Email + Delivery Address textarea

- **Button:** Submit button after form fields, appears below textarea
  - **Pattern:** Textarea → Helper/Error text → Button (8-16px gap)
  - **Example:** Special Instructions textarea → "Save Order" button

- **Character Counter:** Below textarea showing current/max character count
  - **Pattern:** Integrated component, right-aligned below textarea
  - **Example:** "450 / 500" turns amber at 450, red if over 500

- **File Upload:** Photo/document upload paired with descriptive textarea
  - **Pattern:** Textarea above, file upload below, or side-by-side on desktop
  - **Example:** Defect Description textarea + Photo Upload for QC reports

- **Label:** Required above every textarea, provides field context
  - **Pattern:** Label (12px light gray) → 4px gap → Textarea
  - **Example:** "Delivery Address *" label above textarea

**Component alternatives:**

- **Text Field:** Use for single-line short text (names, codes, quantities)
  - **Decision factor:** One line or multiple lines? One line = text field, multiple = textarea
  - **Example:** Customer name (1 line) → Text field. Address (3-5 lines) → Textarea

- **Rich Text Editor:** Use for formatted content (bold, lists, links, images)
  - **Decision factor:** Need formatting? Rich editor. Plain text sufficient? Textarea.
  - **Example:** Product description with bullets → Rich editor. Notes → Textarea.

- **Code Editor:** Use for code or structured data entry (JSON, SQL, config files)
  - **Decision factor:** Need syntax highlighting? Code editor. Plain text? Textarea.
  - **Example:** API configuration → Code editor. User comments → Textarea.

- **Markdown Editor:** Use for content needing structure but not full rich text
  - **Decision factor:** Technical users who know Markdown? Markdown editor. General users? Textarea or rich editor.
  - **Example:** Technical documentation → Markdown. Customer notes → Textarea.

- **Auto-complete Input:** Use for text with suggestions (addresses, names, tags)
  - **Decision factor:** Have suggestion dataset? Auto-complete. Free-form text? Textarea.
  - **Example:** City name (from list) → Auto-complete. Full address → Textarea.

**When to choose textarea vs alternatives:**

- **Textarea:** Multi-line plain text, 2+ paragraphs, addresses, notes, descriptions, comments
- **Text field:** Single-line, 1-2 words, names, codes, emails, URLs, numbers
- **Rich text editor:** Formatted content, newsletters, blog posts, marketing copy
- **Code editor:** Source code, configuration files, JSON/XML data, SQL queries
- **Markdown editor:** Technical documentation, README files, wiki content
- **Auto-complete:** Structured data from predefined list, addresses, tags, categories

**Anti-patterns (avoid):**

- Using textarea for single-line input (use text field instead)
- Using text field for multi-line content (creates bad UX, text gets cut off)
- Rich text editor for simple notes (overkill, complexity hurts usability)
- Textarea without character counter when maxlength set (users need to know limit)
- Multiple textareas stacked without labels (users can't distinguish purpose)
- Textarea without resize control on desktop (users prefer control over height)

---

## 📊 Implementation Checklist

### Visual & Layout
- [ ] Textarea min height is 80px desktop, 96px mobile (approximately 4 visible lines)
- [ ] All textareas have visible labels above (never placeholder-only)
- [ ] Required fields marked with red asterisk (*) after label in light red
- [ ] Optional fields marked with "(optional)" in light gray after label
- [ ] Labels use Caption 1 Strong (12px SemiBold), light gray #C7C7C7 in dark mode
- [ ] Input text is 14px desktop, 16px mobile, white #FFFFFF in dark mode
- [ ] Placeholder uses tertiary light color #A0A0A0, never as label replacement
- [ ] Padding is 8px desktop, 12px mobile (all sides)
- [ ] Border radius is 4px (Windows 11 standard)

### Border & Focus
- [ ] Default border is 1px, light rgba(255,255,255,0.14) in dark mode
- [ ] Hover state changes border to light accent #6BCB94
- [ ] Focus state shows 2px light accent border #6BCB94
- [ ] Error state shows light red border #FF99A4 and specific error message below
- [ ] Disabled state shows dark muted background #2E372F, very light border rgba(255,255,255,0.08)
- [ ] Border contrast meets 3:1 minimum against dark background (UI component contrast)

### Character Counter
- [ ] Character counter displayed for fields with maxlength ("145 / 500" format)
- [ ] Counter positioned right-aligned below textarea, 4px gap
- [ ] Counter updates in real-time as user types (debounced 100ms for performance)
- [ ] Counter turns light amber #F2C94C at 90% capacity (450/500)
- [ ] Counter turns light red #FF99A4 when over soft limit
- [ ] Counter uses light gray #C7C7C7 normally, 12px font

### Error Handling
- [ ] Error message shown below textarea, left-aligned, light red #FF99A4
- [ ] Error message is specific ("Address is required" not "Invalid")
- [ ] Error icon (Warning12Filled) optional before message
- [ ] Error announced to screen readers via `aria-describedby` and `aria-invalid="true"`
- [ ] Errors clear when user begins correcting (live validation)

### Resize & Scrolling
- [ ] Desktop allows vertical resize (resize: vertical), drag handle visible
- [ ] Mobile disables resize (resize: none), consider auto-expand instead
- [ ] Scrollbar appears when content exceeds height
- [ ] Scrollbar styled for dark mode (dark track #2E372F, light thumb #757575)
- [ ] Max height enforced (400px desktop, 300px mobile) before scrollbar

### Accessibility
- [ ] Input text contrast is 15.8:1 (white #FFFFFF on dark #1B221D) ✅ WCAG AAA
- [ ] Label contrast is 9.8:1 (light gray #C7C7C7 on dark #1B221D) ✅ WCAG AAA
- [ ] Placeholder contrast is 6.2:1 (light gray #A0A0A0 on dark #1B221D) ✅ WCAG AA
- [ ] Focus ring visible on keyboard navigation (2px light accent, 2px offset)
- [ ] Label associated via `for` attribute or wrapping label element
- [ ] Helper text linked via `aria-describedby`
- [ ] Character count linked via `aria-describedby`, announced as "145 of 500 characters"
- [ ] Required state indicated via `aria-required="true"` and visual asterisk
- [ ] Error state indicated via `aria-invalid="true"` and `aria-describedby` to error message
- [ ] `aria-multiline="true"` set (or implicit from textarea element)

### Mobile Specific
- [ ] Mobile textarea height is 96px minimum
- [ ] Mobile font is 16px (prevents iOS auto-zoom on focus)
- [ ] Mobile padding is 12px (comfortable for gloved hands)
- [ ] Mobile width is 100% container
- [ ] Mobile resize is disabled (resize: none)
- [ ] Mobile auto-expand considered for better UX (optional)
- [ ] Touch target is entire textarea area, minimum 96px height

### Dark Mode Specific
- [ ] Input text is white #FFFFFF (maximum contrast)
- [ ] Label is light gray #C7C7C7
- [ ] Placeholder is light gray #A0A0A0
- [ ] Border is light rgba(255,255,255,0.14) default
- [ ] Focus border is light Matcha #6BCB94 (never dark #3F7D58)
- [ ] Error border is light red #FF99A4
- [ ] Background is transparent or dark surface #2A332C
- [ ] Disabled background is dark muted #2E372F
- [ ] Text selection uses light Matcha rgba(107,203,148,0.3)
- [ ] Cursor is white #FFFFFF, blinking 1000ms cycle
- [ ] All colors meet WCAG contrast requirements on dark backgrounds

### Performance
- [ ] Character counter updates debounced (100ms) to avoid excessive re-renders
- [ ] Auto-expand (mobile) throttled to 60fps, no jank
- [ ] Scrolling uses native browser behavior (smooth, performant)
- [ ] No layout shift when error message appears (reserve space or use absolute positioning)

### Integration
- [ ] Textarea works correctly in forms (name, value attributes)
- [ ] Textarea works correctly with auto-save (onChange handlers)
- [ ] Textarea works correctly with validation (error states)
- [ ] Textarea works correctly in dark mode (light colors, high contrast)
- [ ] Smooth transitions: border color 150ms, focus instant, error appear 200ms
- [ ] Textarea maintains state across dark/light mode switches

---

*Theme: Matcha Primary 🍵 Dark Mode | Framework-Agnostic Specification | Aligned with docs/design.md*
*High contrast white text for night shift operations | Light Matcha accents for visibility on dark surfaces*
