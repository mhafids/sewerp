# Info Label (Dark Mode)
> Inline help icon with tooltip that provides contextual explanations, field descriptions, and guidance without cluttering dark interfaces

## 🎯 Purpose & Usage

**What it is:** A small, unobtrusive icon (typically an "i" in a circle) placed inline with text, labels, or UI elements that reveals a dark-styled tooltip with helpful information when users hover, focus, or tap on it, optimized for dark backgrounds with enhanced contrast.

**When to use:**
- Provide contextual help or explanations for form fields, settings, or features in dark-themed applications
- Clarify terminology, abbreviations, or technical concepts inline in dark interfaces
- Explain data formats, validation rules, or input requirements in dark mode
- Offer additional details without cluttering primary dark interface with lengthy text
- Guide users through complex workflows with inline tips in dark-themed applications
- Display supplementary information in dark UI that benefits some users but not all
- Explain consequences or implications of actions in dark interfaces

**When NOT to use:**
- For critical information all users must see → Use inline text or Message Bar instead
- For page-level errors or alerts → Use Message Bar or Toast instead
- For multi-step onboarding → Use Teaching Popover instead
- For complex help content → Use Help Panel or link to documentation instead
- When tooltip content is very long → Use link to help article instead
- For decorative purposes → Omit unnecessary icons

**ERP Context:**
- **Dashboard (Dark):** Info label next to widget titles explaining metrics in dark mode
- **Order Form (Dark):** Info label next to "PO Number" field in dark-themed forms
- **Floor Taskboard (Dark):** Info label next to task priority in night-shift interface
- **Inventory Management (Dark):** Info label next to "Reorder Point" in dark settings
- **Quality Control (Dark):** Info label next to inspection criteria in dark interface
- **Customer Service (Dark):** Info label next to SLA timer in dark support portal

## 🎨 Visual Properties

### Appearance Variants

#### Default (Neutral)
- **Visual description:** Light gray info circle icon (16×16px), appears as "ⓘ" symbol, positioned inline with text
- **Purpose:** Standard contextual help, non-critical explanatory information
- **Token names:** `infolabel.icon.default.dark`, `infolabel.icon.size`, `infolabel.tooltip.background.dark`
- **Priority level:** Low - Supplementary information, optional for users

#### Attention (Orange)
- **Visual description:** Bright orange info circle icon, more prominent to draw attention in dark mode
- **Purpose:** Important guidance that users should notice, recommended practices
- **Token names:** `infolabel.icon.attention.dark`, `infolabel.tooltip.background.dark`, `infolabel.icon.size`
- **Priority level:** Medium - Helpful information users should consider

#### Critical (Red)
- **Visual description:** Bright red warning icon (triangle with exclamation), indicates important warnings
- **Purpose:** Warnings about irreversible actions, data loss risks, or critical implications
- **Token names:** `infolabel.icon.critical.dark`, `infolabel.tooltip.background.dark`, `infolabel.icon.size`
- **Priority level:** High - Important warnings users must understand before proceeding

### Size Options

#### Small (14×14px icon)
- **Icon size:** 14×14px
- **Tooltip max width:** 200px
- **Typography:** Body XSmall (10px) in tooltip
- **Shadow:** Enhanced 0 4px 16px rgba(0,0,0,0.6)
- **Use case:** Dense layouts, mobile interfaces, inline with small text

#### Medium (16×16px icon)
- **Icon size:** 16×16px
- **Tooltip max width:** 280px
- **Typography:** Body Small (12px) in tooltip
- **Shadow:** Enhanced 0 6px 20px rgba(0,0,0,0.7)
- **Use case:** Standard size for most form fields, default recommendation

#### Large (20×20px icon)
- **Icon size:** 20×20px
- **Tooltip max width:** 320px
- **Typography:** Body Medium (14px) in tooltip
- **Shadow:** Enhanced 0 8px 24px rgba(0,0,0,0.8)
- **Use case:** Prominent settings, headers, accessibility-enhanced dark interfaces

### Color Tokens

| Element | Light Mode Token | Dark Mode Token | Description |
|---------|------------------|-----------------|-------------|
| Icon default | `infolabel.icon.default` | `infolabel.icon.default.dark` | Light gray (#9CA3AF, gray-400) for neutral info |
| Icon default hover | `infolabel.icon.default.hover` | `infolabel.icon.default.hover.dark` | Lighter gray (#D1D5DB, gray-300) on hover |
| Icon attention | `infolabel.icon.attention` | `infolabel.icon.attention.dark` | Bright orange (#FB923C, orange-400) for important tips |
| Icon attention hover | `infolabel.icon.attention.hover` | `infolabel.icon.attention.hover.dark` | Lighter orange (#FDBA74, orange-300) on hover |
| Icon critical | `infolabel.icon.critical` | `infolabel.icon.critical.dark` | Bright red (#F87171, red-400) for warnings |
| Icon critical hover | `infolabel.icon.critical.hover` | `infolabel.icon.critical.hover.dark` | Lighter red (#FCA5A5, red-300) on hover |
| Tooltip background | `infolabel.tooltip.background` | `infolabel.tooltip.background.dark` | Dark gray (#1F2937, gray-800) for tooltip container |
| Tooltip text | `infolabel.tooltip.text` | `infolabel.tooltip.text.dark` | Light gray (#F3F4F6, gray-100) for readability |
| Tooltip border | `infolabel.tooltip.border` | `infolabel.tooltip.border.dark` | Dark gray (#4B5563, gray-600) outline |
| Tooltip shadow | `infolabel.tooltip.shadow` | `infolabel.tooltip.shadow.dark` | Enhanced 0 4px 12px rgba(0,0,0,0.6-0.8) |
| Tooltip arrow | `infolabel.tooltip.arrow` | `infolabel.tooltip.arrow.dark` | Matches dark background color |

## 🔄 States & Behaviors

### State: Default (Idle)
- **Visual change:** Icon displays in light color (gray, orange, or red depending on variant), cursor is default
- **Trigger:** Initial render, icon visible but not interacted with
- **Duration:** Persistent until user interacts
- **Tokens:** Variant-specific dark icon color token

### State: Hover (Tooltip Appearing)
- **Visual change:** Icon lightens/brightens, dark tooltip fades in after 500ms delay, positioned near icon with arrow pointer
- **Trigger:** Mouse cursor enters icon area
- **Duration:** 500ms delay before tooltip appears, 150ms fade-in animation
- **Tokens:** `infolabel.icon.hover.dark`, `infolabel.tooltip.delay`, `infolabel.tooltip.animation.duration`

### State: Hover Active (Tooltip Visible)
- **Visual change:** Dark tooltip fully visible with enhanced shadow, arrow pointing to icon, icon remains in hover color
- **Trigger:** Hover delay completes, tooltip animation finishes
- **Duration:** Persistent while hovering over icon or tooltip
- **Tokens:** Dark tooltip background, text, border, shadow tokens

### State: Hover Exit (Tooltip Dismissing)
- **Visual change:** Tooltip fades out over 100ms, icon returns to default color
- **Trigger:** Mouse cursor leaves both icon and tooltip areas
- **Duration:** 100ms fade-out animation
- **Tokens:** `infolabel.tooltip.animation.duration.close`

### State: Focus (Keyboard)
- **Visual change:** Icon gains 2px bright focus ring with 2px offset, tooltip appears after 200ms (shorter delay than hover)
- **Trigger:** Keyboard navigation focuses on icon (Tab key)
- **Duration:** Persistent while focused, tooltip appears after 200ms
- **Tokens:** `focus.ring.color.dark`, `focus.ring.width`, `focus.ring.offset`, `infolabel.tooltip.delay.focus`

### State: Pressed (Mobile/Touch)
- **Visual change:** Icon scales to 95%, tooltip appears immediately on tap (no delay)
- **Trigger:** Touch/tap on icon on mobile devices
- **Duration:** 100ms press animation, tooltip appears instantly
- **Tokens:** `infolabel.icon.pressed.scale`, `infolabel.icon.pressed.duration`

### State: Active (Tooltip Pinned)
- **Visual change:** Dark tooltip remains visible even when not hovering, icon shows active state
- **Trigger:** User clicks/taps icon to pin tooltip (mobile behavior or click-to-toggle)
- **Duration:** Persistent until user clicks icon again, clicks outside, or presses Escape
- **Tokens:** `infolabel.icon.active.dark`, `infolabel.tooltip.pinned.dark`

### State: Disabled
- **Visual change:** Icon opacity reduced to 30% (lower than light mode), grayscale filter applied, tooltip does not appear
- **Trigger:** Associated field or feature is disabled
- **Duration:** Persistent while disabled
- **Tokens:** `infolabel.disabled.opacity.dark`, `infolabel.disabled.filter`

### State: Loading (Tooltip Content)
- **Visual change:** Dark tooltip shows loading spinner if content is fetched asynchronously
- **Trigger:** Tooltip opens but content is being loaded from API
- **Duration:** Repeating spinner animation until content loads, timeout after 3 seconds
- **Tokens:** `infolabel.tooltip.loading.spinner.dark`, `infolabel.tooltip.loading.background.dark`

### State: Error (Tooltip Failed)
- **Visual change:** Dark tooltip shows "Unable to load help content" message in light text with error icon
- **Trigger:** Tooltip content fails to load
- **Duration:** Persistent until tooltip dismissed or retry attempted
- **Tokens:** `infolabel.tooltip.error.text.dark`, `infolabel.tooltip.error.icon.dark`

## 📐 Layout & Spacing

**Internal Spacing (Tooltip):**
- Padding: 8px (small), 10px (medium), 12px (large) all sides
- Text line-height: 1.5 for readability
- Arrow size: 6×6px pointing toward icon
- Maximum width: 200px (small), 280px (medium), 320px (large)
- Minimum width: 120px to avoid overly narrow tooltips

**External Spacing:**
- Icon margin: 4px left margin from adjacent text (inline positioning)
- Tooltip distance from icon: 8px gap between tooltip and icon
- Tooltip offset: Arrow centered on icon when possible
- Vertical alignment: Icon aligns with baseline or center of adjacent text

**Sizing Constraints:**
- Icon size: 14×14px (small), 16×16px (medium), 20×20px (large)
- Icon clickable area: Minimum 24×24px (expanded beyond visual icon for easier clicking)
- Tooltip maximum height: 300px, then scrollable if content exceeds
- Tooltip minimum height: 32px (single line of text with padding)

## ♿ Accessibility Requirements

**Contrast Ratios:**
- Desktop: Icon to dark background must achieve 4.5:1 minimum (WCAG AA) for graphical elements
- Desktop: Tooltip text to dark background must achieve 4.5:1 minimum (WCAG AA)
- Desktop: Default icon (gray-400 #9CA3AF) to dark background (#111827) achieves 5.2:1
- Desktop: Tooltip text (gray-100 #F3F4F6) to dark background (gray-800 #1F2937) achieves 8.1:1
- Mobile: All variants exceed 7:1 target (WCAG AAA)
- Focus ring: Bright accent color must achieve 3:1 contrast against dark backgrounds

**Keyboard Navigation:**
- Tab: Moves focus to info icon, making it focusable element
- Enter/Space: Opens tooltip (if click-to-toggle behavior) or no action (hover-only)
- Escape: Closes tooltip if open
- Tooltip appears automatically on focus (200ms delay, shorter than hover)
- Tooltip content is not keyboard-navigable (static text, no interactive elements)
- Focus rings must be bright and highly visible on dark backgrounds

**Screen Reader:**
- Required ARIA attributes: `role="button"`, `aria-label="Help: [topic]"`, `aria-describedby` linking to tooltip
- Icon must have descriptive label indicating purpose: "Help about PO Number format"
- Tooltip content linked via `aria-describedby` so screen readers can access without visual tooltip
- Alternative: Use `<button>` element with `aria-expanded="false"` when tooltip opens
- Tooltip itself: `role="tooltip"`, `id` matching `aria-describedby` reference
- Avoid "More info" or "Info" alone - be specific: "Help about minimum stock levels"
- Dark mode does not change screen reader behavior

**Touch Targets:**
- Desktop: Icon visual size 16×16px, clickable area expanded to 24×24px minimum
- Mobile: Icon visual size 16×16px, clickable area expanded to 44×44px minimum
- Ensure adequate spacing from adjacent clickable elements (minimum 8px gap)
- Tooltip appears instantly on tap (no hover delay) for better mobile experience

## 🎯 Usage Rules

### Mandatory Rules

1. **Use light icons on dark backgrounds:** Icons must be light gray (gray-400) or brighter for sufficient contrast
2. **Use light text in dark tooltips:** Tooltip text must be light gray (gray-100) for readability
3. **Enhance shadows:** Tooltips must have stronger shadows (0.6-0.8 opacity) than light mode for depth perception

### Best Practices

✅ **Do:**
- Place icon immediately after the label or term it explains (4px gap)
- Use default (light gray) variant for most explanatory help content
- Use attention (bright orange) variant for recommended practices or important tips
- Use critical (bright red) variant only for warnings about data loss or irreversible actions
- Keep tooltip text clear, concise, and jargon-free
- Explain what, why, or how - give actionable guidance
- Position tooltip to avoid obscuring related content (smart positioning)
- Allow tooltip to remain visible when hovering over tooltip itself (not just icon)
- Use sentence case in tooltips, end with period
- Use enhanced shadows for strong depth perception in dark mode

❌ **Don't:**
- Don't use the same icon colors as light mode → Use light gray (gray-400) or brighter
- Don't use the same text colors as light mode → Use light gray (gray-100) in tooltips
- Don't use subtle shadows → Increase opacity for depth perception
- Don't use info label for critical information all users need → Use inline text instead
- Don't repeat label text in tooltip → Provide additional information
- Don't use vague tooltips like "More info" → Be specific about content
- Don't put interactive elements (links, buttons) in tooltip → Tooltip should be static text
- Don't make tooltip too long (>150 words) → Link to help documentation instead
- Don't use info label as decoration → Only add when help content exists
- Don't place icon before label text → Breaks reading flow

### Decision Matrix

| Scenario | Use This Variant | Reason |
|----------|------------------|--------|
| Form field format explanation (dark) | Default (light gray), Medium | Standard help, non-critical |
| Complex technical term definition (dark) | Default (light gray), Medium | Supplementary knowledge |
| Recommended best practice (dark) | Attention (bright orange), Medium | Important tip users should notice |
| Data loss warning (dark) | Critical (bright red), Medium or Large | High priority, serious consequence |
| Mobile form field help (dark) | Default (light gray), Small | Space-constrained, tap to view |
| Setting with implications (dark) | Attention (bright orange), Medium | Important to understand before changing |
| Irreversible action warning (dark) | Critical (bright red), Large | Critical, prominent warning |
| Dashboard metric explanation (dark) | Default (light gray), Medium | Supplementary context |
| Validation rule description (dark) | Default (light gray), Small to Medium | Helpful but not critical |
| Accessibility feature description (dark) | Default (light gray), Large | Clear, easy to read |

## 📱 Platform-Specific Adaptations

### Mobile (≤768px)
- **Size override:** Use Small (14×14px) icon to save space
- **Touch target:** Expand clickable area to 44×44px minimum with transparent padding
- **Behavior:** Tap to open tooltip (no hover), tap outside or tap icon again to close
- **Delay:** No delay - tooltip appears instantly on tap
- **Positioning:** Tooltip may center on screen if icon is near edge
- **Dismissal:** Tap outside tooltip or tap icon again to close (not auto-dismiss)
- **Shadow:** Stronger shadow (opacity 0.7) for better depth perception on mobile dark interfaces

### Desktop (>768px)
- **Size override:** Use Medium (16×16px) as default size
- **Hover delay:** 500ms delay before tooltip appears (prevents accidental triggers)
- **Hover persistence:** Tooltip remains visible when hovering over tooltip itself
- **Positioning:** Smart positioning near icon with arrow pointer
- **Focus:** Tooltip appears on keyboard focus with shorter 200ms delay
- **Dismissal:** Auto-dismiss when mouse leaves icon and tooltip area

### Dark Mode (Primary Documentation)
- **Icon:** Light colors (gray-400 for default, orange-400 for attention, red-400 for critical)
- **Tooltip background:** Dark gray (gray-800 #1F2937) instead of white
- **Tooltip text:** Light gray (gray-100 #F3F4F6) for readability on dark background
- **Tooltip border:** Dark gray (gray-600 #4B5563) for subtle definition
- **Shadow:** Stronger shadow (opacity 0.6-0.8) for depth perception on dark backgrounds
- **Arrow:** Matches dark tooltip background (gray-800)
- **Focus ring:** Bright accent color for visibility on dark backgrounds
- **Hover states:** Lighter icons on hover (gray-300, orange-300, red-300)

## 🏭 ERP-Specific Guidelines

### Dashboard (Dark) - Widget Metric Explanation
- **Variant:** Default (light gray), Medium (16×16px)
- **Size:** Medium icon inline with widget title
- **Placement:** 4px right margin from widget title text in dark mode
- **Quantity:** One per widget title that benefits from explanation
- **Special notes:** Dark tooltip with light text: "Total confirmed orders minus returns and refunds for current fiscal year"; appears on hover with 500ms delay; positioned above icon to avoid obscuring widget content; enhanced shadow for depth in dark mode

### Order Form (Dark) - PO Number Field Help
- **Variant:** Default (light gray), Medium (16×16px)
- **Size:** Medium icon inline with field label
- **Placement:** 4px right of "PO Number" label in dark form
- **Quantity:** One per form field that requires explanation
- **Special notes:** Dark tooltip with light text: "Purchase Order number from customer. Required format: 8-15 alphanumeric characters."; appears on hover or focus; positioned to right or above field; mobile: tap to show tooltip; strong contrast for dark mode

### Floor Taskboard (Dark) - Priority Level Explanation
- **Variant:** Attention (bright orange), Medium (16×16px)
- **Size:** Medium icon next to priority badge in night-shift interface
- **Placement:** 4px right of priority label in task card
- **Quantity:** One per priority level in task details
- **Special notes:** Dark tooltip for "High" with light text: "Complete within 2 hours of assignment. Notify supervisor if delayed."; bright orange icon draws attention in dark mode; positioned above to avoid obscuring task description; enhanced visibility for night-shift operators

### Inventory Management (Dark) - Reorder Point Definition
- **Variant:** Default (light gray), Medium (16×16px)
- **Size:** Medium icon inline with field label
- **Placement:** 4px right of "Reorder Point" label in dark item settings
- **Quantity:** One per specialized inventory field
- **Special notes:** Dark tooltip with light text: "Stock level that triggers automatic purchase order. Set to lead time usage + safety stock."; positioned to right or above to avoid obscuring input; includes formula for calculating reorder point; enhanced shadow for dark mode depth

### Quality Control (Dark) - Inspection Criteria Help
- **Variant:** Default (light gray), Large (20×20px)
- **Size:** Large icon for high visibility next to critical criteria in dark interface
- **Placement:** Next to each inspection criterion in checklist
- **Quantity:** Multiple per inspection (5-10 criteria with help)
- **Special notes:** Dark tooltip with light text for "Surface Finish": "Grade A: 0 defects per square foot. Grade B: Up to 2 minor defects. Grade C: Up to 5 defects."; large icon for easy tap on mobile devices during inspection; positioned to left or above criterion; strong contrast and shadows for dark mode

### Customer Service (Dark) - SLA Timer Explanation
- **Variant:** Attention (bright orange), Medium (16×16px)
- **Size:** Medium icon next to SLA countdown timer in dark interface
- **Placement:** 4px right of SLA timer in ticket header
- **Quantity:** One per ticket with active SLA
- **Special notes:** Dark tooltip with light text: "Service Level Agreement: Response time contractual commitment. This ticket requires first response within 4 hours."; bright orange icon emphasizes importance in dark mode; tooltip includes SLA details and consequences of breach; positioned above timer; enhanced visibility

## 🔗 Related Components

**Often used together:**
- **Tooltip (Dark):** Info label triggers dark tooltip display, tooltip contains help content
- **Form Field (Dark):** Info labels commonly appear next to dark form field labels
- **Badge (Dark):** May appear next to badges to explain status or category meanings
- **Setting Toggle (Dark):** Info labels explain implications of enabling/disabling settings
- **Button (Dark):** May appear next to buttons to explain action consequences
- **Text (Dark):** Info labels inline with text to define terms or provide context

**Alternatives:**
- Use **Tooltip (Dark)** directly on element for hover help without separate icon
- Use **Popover (Dark)** for more complex help content with formatting, links, or actions
- Use **Teaching Popover (Dark)** for multi-step onboarding and guided tours
- Use **Help Panel (Dark)** for comprehensive help documentation or FAQs
- Use **Link (Dark)** to external help docs for detailed instructions
- Use **Inline Text (Dark)** for critical information all users must see (don't hide in tooltip)

## 📊 Component Checklist

- [ ] Icon uses light color appropriate for dark mode (gray-400 for default, orange-400 for attention, red-400 for critical)
- [ ] Icon size is appropriate (14px small, 16px medium, 20px large)
- [ ] Icon is positioned 4px right of label or term it explains
- [ ] Clickable area expanded to 24×24px minimum (44×44px on mobile)
- [ ] Tooltip has dark background (gray-800) with light text (gray-100)
- [ ] Tooltip content is concise (1-3 sentences, 50-100 words)
- [ ] Tooltip appears on hover with 500ms delay (desktop) or tap (mobile)
- [ ] Tooltip appears on keyboard focus with 200ms delay
- [ ] Tooltip positioned to avoid obscuring related content
- [ ] Tooltip has arrow pointer indicating associated icon
- [ ] Tooltip shadow is enhanced (0.6-0.8 opacity) for depth in dark mode
- [ ] Icon has descriptive aria-label ("Help about [topic]" not just "Info")
- [ ] Tooltip content linked via aria-describedby for screen reader access
- [ ] Contrast ratios meet WCAG targets (4.5:1 for icon and tooltip text on dark backgrounds)
- [ ] Focus ring is bright and visible (2px ring with 2px offset) on dark backgrounds
- [ ] Touch targets meet minimum sizes (24×24px desktop, 44×44px mobile)
- [ ] Hover on tooltip itself keeps tooltip visible (not just icon)
- [ ] Escape key closes tooltip if open
- [ ] Tooltip fades in smoothly (150ms) on appearance
- [ ] Tooltip fades out smoothly (100ms) on dismissal
- [ ] Mobile: Tooltip appears instantly on tap (no delay)
- [ ] Mobile: Tap outside or tap icon again to close tooltip
- [ ] Dark mode tokens applied with light icons, light text, and enhanced shadows
- [ ] Disabled state reduces icon opacity to 30% and prevents tooltip from appearing

---
*Info Label (Dark Mode) Specification | Framework-Agnostic | v1.0*