# Info Label
> Inline help icon with tooltip that provides contextual explanations, field descriptions, and guidance without cluttering the interface

## 🎯 Purpose & Usage

**What it is:** A small, unobtrusive icon (typically an "i" in a circle) placed inline with text, labels, or UI elements that reveals a tooltip with helpful information when users hover, focus, or tap on it.

**When to use:**
- Provide contextual help or explanations for form fields, settings, or features
- Clarify terminology, abbreviations, or technical concepts inline
- Explain data formats, validation rules, or input requirements
- Offer additional details without cluttering primary interface with lengthy text
- Guide users through complex workflows with inline tips at decision points
- Display supplementary information that benefits some users but not all
- Explain consequences or implications of actions ("This cannot be undone")

**When NOT to use:**
- For critical information all users must see → Use inline text or Message Bar instead
- For page-level errors or alerts → Use Message Bar or Toast instead
- For multi-step onboarding → Use Teaching Popover instead
- For complex help content → Use Help Panel or link to documentation instead
- When tooltip content is very long → Use link to help article instead
- For decorative purposes → Omit unnecessary icons

**ERP Context:**
- **Dashboard:** Info label next to widget titles explaining metrics ("Revenue: Total confirmed orders minus returns")
- **Order Form:** Info label next to "PO Number" field ("Purchase Order number from customer, 8-15 characters")
- **Floor Taskboard:** Info label next to task priority ("High: Complete within 2 hours of assignment")
- **Inventory Management:** Info label next to "Reorder Point" ("Stock level that triggers automatic reorder")
- **Quality Control:** Info label next to inspection criteria ("Surface Finish: Grade A requires 0 defects per sq ft")
- **Customer Service:** Info label next to SLA timer ("Service Level Agreement: Response time contractual commitment")

## 🎨 Visual Properties

### Appearance Variants

#### Default (Neutral)
- **Visual description:** Gray info circle icon (16×16px), appears as "ⓘ" symbol, positioned inline with text
- **Purpose:** Standard contextual help, non-critical explanatory information
- **Token names:** `infolabel.icon.default`, `infolabel.icon.size`, `infolabel.tooltip.background`
- **Priority level:** Low - Supplementary information, optional for users

#### Attention (Orange)
- **Visual description:** Orange info circle icon, slightly more prominent to draw attention
- **Purpose:** Important guidance that users should notice, recommended practices
- **Token names:** `infolabel.icon.attention`, `infolabel.tooltip.background`, `infolabel.icon.size`
- **Priority level:** Medium - Helpful information users should consider

#### Critical (Red)
- **Visual description:** Red warning icon (triangle with exclamation), indicates important warnings
- **Purpose:** Warnings about irreversible actions, data loss risks, or critical implications
- **Token names:** `infolabel.icon.critical`, `infolabel.tooltip.background`, `infolabel.icon.size`
- **Priority level:** High - Important warnings users must understand before proceeding

### Size Options

#### Small (14×14px icon)
- **Icon size:** 14×14px
- **Tooltip max width:** 200px
- **Typography:** Body XSmall (10px) in tooltip
- **Use case:** Dense layouts, mobile interfaces, inline with small text (10-12px)

#### Medium (16×16px icon)
- **Icon size:** 16×16px
- **Tooltip max width:** 280px
- **Typography:** Body Small (12px) in tooltip
- **Use case:** Standard size for most form fields, default recommendation

#### Large (20×20px icon)
- **Icon size:** 20×20px
- **Tooltip max width:** 320px
- **Typography:** Body Medium (14px) in tooltip
- **Use case:** Prominent settings, headers, accessibility-enhanced interfaces

### Color Tokens

| Element | Light Mode Token | Dark Mode Token | Description |
|---------|------------------|-----------------|-------------|
| Icon default | `infolabel.icon.default` | `infolabel.icon.default.dark` | Gray-500 (#6B7280) for neutral info |
| Icon default hover | `infolabel.icon.default.hover` | `infolabel.icon.default.hover.dark` | Gray-700 (#374151) on hover |
| Icon attention | `infolabel.icon.attention` | `infolabel.icon.attention.dark` | Orange-500 (#F97316) for important tips |
| Icon attention hover | `infolabel.icon.attention.hover` | `infolabel.icon.attention.hover.dark` | Orange-600 (#EA580C) on hover |
| Icon critical | `infolabel.icon.critical` | `infolabel.icon.critical.dark` | Red-500 (#EF4444) for warnings |
| Icon critical hover | `infolabel.icon.critical.hover` | `infolabel.icon.critical.hover.dark` | Red-600 (#DC2626) on hover |
| Tooltip background | `infolabel.tooltip.background` | `infolabel.tooltip.background.dark` | White for tooltip container |
| Tooltip text | `infolabel.tooltip.text` | `infolabel.tooltip.text.dark` | Gray-900 (#111827) for readability |
| Tooltip border | `infolabel.tooltip.border` | `infolabel.tooltip.border.dark` | Gray-300 (#D1D5DB) outline |
| Tooltip shadow | `infolabel.tooltip.shadow` | `infolabel.tooltip.shadow.dark` | 0 4px 12px rgba(0,0,0,0.15) |
| Tooltip arrow | `infolabel.tooltip.arrow` | `infolabel.tooltip.arrow.dark` | Matches background color |

## 🔄 States & Behaviors

### State: Default (Idle)
- **Visual change:** Icon displays in default color (gray, orange, or red depending on variant), cursor is default
- **Trigger:** Initial render, icon visible but not interacted with
- **Duration:** Persistent until user interacts
- **Tokens:** Variant-specific icon color token

### State: Hover (Tooltip Appearing)
- **Visual change:** Icon darkens slightly, tooltip fades in after 500ms delay, positioned near icon with arrow pointer
- **Trigger:** Mouse cursor enters icon area
- **Duration:** 500ms delay before tooltip appears, 150ms fade-in animation
- **Tokens:** `infolabel.icon.hover`, `infolabel.tooltip.delay`, `infolabel.tooltip.animation.duration`

### State: Hover Active (Tooltip Visible)
- **Visual change:** Tooltip fully visible with arrow pointing to icon, icon remains in hover color
- **Trigger:** Hover delay completes, tooltip animation finishes
- **Duration:** Persistent while hovering over icon or tooltip
- **Tokens:** Tooltip background, text, border, shadow tokens

### State: Hover Exit (Tooltip Dismissing)
- **Visual change:** Tooltip fades out over 100ms, icon returns to default color
- **Trigger:** Mouse cursor leaves both icon and tooltip areas
- **Duration:** 100ms fade-out animation
- **Tokens:** `infolabel.tooltip.animation.duration.close`

### State: Focus (Keyboard)
- **Visual change:** Icon gains 2px focus ring with 2px offset, tooltip appears after 200ms (shorter delay than hover)
- **Trigger:** Keyboard navigation focuses on icon (Tab key)
- **Duration:** Persistent while focused, tooltip appears after 200ms
- **Tokens:** `focus.ring.color`, `focus.ring.width`, `focus.ring.offset`, `infolabel.tooltip.delay.focus`

### State: Pressed (Mobile/Touch)
- **Visual change:** Icon scales to 95%, tooltip appears immediately on tap (no delay)
- **Trigger:** Touch/tap on icon on mobile devices
- **Duration:** 100ms press animation, tooltip appears instantly
- **Tokens:** `infolabel.icon.pressed.scale`, `infolabel.icon.pressed.duration`

### State: Active (Tooltip Pinned)
- **Visual change:** Tooltip remains visible even when not hovering, icon shows active state
- **Trigger:** User clicks/taps icon to pin tooltip (mobile behavior or click-to-toggle)
- **Duration:** Persistent until user clicks icon again, clicks outside, or presses Escape
- **Tokens:** `infolabel.icon.active`, `infolabel.tooltip.pinned`

### State: Disabled
- **Visual change:** Icon opacity reduced to 40%, grayscale filter applied, tooltip does not appear
- **Trigger:** Associated field or feature is disabled
- **Duration:** Persistent while disabled
- **Tokens:** `infolabel.disabled.opacity`, `infolabel.disabled.filter`

### State: Loading (Tooltip Content)
- **Visual change:** Tooltip shows loading spinner if content is fetched asynchronously
- **Trigger:** Tooltip opens but content is being loaded from API
- **Duration:** Repeating spinner animation until content loads, timeout after 3 seconds
- **Tokens:** `infolabel.tooltip.loading.spinner`, `infolabel.tooltip.loading.background`

### State: Error (Tooltip Failed)
- **Visual change:** Tooltip shows "Unable to load help content" message with error icon
- **Trigger:** Tooltip content fails to load
- **Duration:** Persistent until tooltip dismissed or retry attempted
- **Tokens:** `infolabel.tooltip.error.text`, `infolabel.tooltip.error.icon`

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
- Desktop: Icon to background must achieve 4.5:1 minimum (WCAG AA) for graphical elements
- Desktop: Tooltip text to background must achieve 4.5:1 minimum (WCAG AA)
- Desktop: Default icon (gray-500 #6B7280) to white background achieves 4.6:1
- Mobile: Target 7:1 contrast ratio (WCAG AAA) by darkening icon and text colors
- Focus ring must achieve 3:1 contrast against background

**Keyboard Navigation:**
- Tab: Moves focus to info icon, making it focusable element
- Enter/Space: Opens tooltip (if click-to-toggle behavior) or no action (hover-only)
- Escape: Closes tooltip if open
- Tooltip appears automatically on focus (200ms delay, shorter than hover)
- Tooltip content is not keyboard-navigable (static text, no interactive elements)

**Screen Reader:**
- Required ARIA attributes: `role="button"`, `aria-label="Help: [topic]"`, `aria-describedby` linking to tooltip
- Icon must have descriptive label indicating purpose: "Help about PO Number format"
- Tooltip content linked via `aria-describedby` so screen readers can access without visual tooltip
- Alternative: Use `<button>` element with `aria-expanded="false"` when tooltip opens
- Tooltip itself: `role="tooltip"`, `id` matching `aria-describedby` reference
- Avoid "More info" or "Info" alone - be specific: "Help about minimum stock levels"

**Touch Targets:**
- Desktop: Icon visual size 16×16px, clickable area expanded to 24×24px minimum
- Mobile: Icon visual size 16×16px, clickable area expanded to 44×44px minimum
- Ensure adequate spacing from adjacent clickable elements (minimum 8px gap)
- Tooltip appears instantly on tap (no hover delay) for better mobile experience

## 🎯 Usage Rules

### Mandatory Rules

1. **Always provide keyboard access:** Icon must be focusable and tooltip must appear on focus, not just hover
2. **Keep tooltip content concise:** 1-3 sentences maximum, 50-100 words recommended
3. **Provide accessible label:** Use descriptive `aria-label` that explains what help is about, not just "Info"

### Best Practices

✅ **Do:**
- Place icon immediately after the label or term it explains (4px gap)
- Use default (gray) variant for most explanatory help content
- Use attention (orange) variant for recommended practices or important tips
- Use critical (red) variant only for warnings about data loss or irreversible actions
- Keep tooltip text clear, concise, and jargon-free
- Explain what, why, or how - give actionable guidance
- Position tooltip to avoid obscuring related content (smart positioning)
- Allow tooltip to remain visible when hovering over tooltip itself (not just icon)
- Use sentence case in tooltips, end with period

❌ **Don't:**
- Don't use info label for critical information all users need → Use inline text instead
- Don't repeat label text in tooltip → Provide additional information
- Don't use vague tooltips like "More info" → Be specific about content
- Don't put interactive elements (links, buttons) in tooltip → Tooltip should be static text
- Don't make tooltip too long (>150 words) → Link to help documentation instead
- Don't use info label as decoration → Only add when help content exists
- Don't place icon before label text → Breaks reading flow
- Don't use multiple info labels per line → Clutters interface
- Don't auto-show tooltip on page load → User-initiated only

### Decision Matrix

| Scenario | Use This Variant | Reason |
|----------|------------------|--------|
| Form field format explanation | Default (gray), Medium | Standard help, non-critical |
| Complex technical term definition | Default (gray), Medium | Supplementary knowledge |
| Recommended best practice | Attention (orange), Medium | Important tip users should notice |
| Data loss warning | Critical (red), Medium or Large | High priority, serious consequence |
| Mobile form field help | Default (gray), Small | Space-constrained, tap to view |
| Setting with implications | Attention (orange), Medium | Important to understand before changing |
| Irreversible action warning | Critical (red), Large | Critical, prominent warning |
| Dashboard metric explanation | Default (gray), Medium | Supplementary context |
| Validation rule description | Default (gray), Small to Medium | Helpful but not critical |
| Accessibility feature description | Default (gray), Large | Clear, easy to read |

## 📱 Platform-Specific Adaptations

### Mobile (≤768px)
- **Size override:** Use Small (14×14px) icon to save space
- **Touch target:** Expand clickable area to 44×44px minimum with transparent padding
- **Behavior:** Tap to open tooltip (no hover), tap outside or tap icon again to close
- **Delay:** No delay - tooltip appears instantly on tap
- **Positioning:** Tooltip may center on screen if icon is near edge
- **Dismissal:** Tap outside tooltip or tap icon again to close (not auto-dismiss)

### Desktop (>768px)
- **Size override:** Use Medium (16×16px) as default size
- **Hover delay:** 500ms delay before tooltip appears (prevents accidental triggers)
- **Hover persistence:** Tooltip remains visible when hovering over tooltip itself
- **Positioning:** Smart positioning near icon with arrow pointer
- **Focus:** Tooltip appears on keyboard focus with shorter 200ms delay
- **Dismissal:** Auto-dismiss when mouse leaves icon and tooltip area

### Dark Mode
- **Icon:** Lighter colors (gray-400 for default, orange-400 for attention, red-400 for critical)
- **Tooltip background:** Dark gray (gray-800) instead of white
- **Tooltip text:** Light gray (gray-100) for readability on dark background
- **Tooltip border:** Dark gray (gray-600) for subtle definition
- **Shadow:** Stronger shadow (opacity 0.3-0.4) for depth perception on dark backgrounds
- **Arrow:** Matches dark tooltip background
- **Focus ring:** Bright accent color for visibility on dark backgrounds

## 🏭 ERP-Specific Guidelines

### Dashboard - Widget Metric Explanation
- **Variant:** Default (gray), Medium (16×16px)
- **Size:** Medium icon inline with widget title
- **Placement:** 4px right margin from widget title text ("Revenue ⓘ")
- **Quantity:** One per widget title that benefits from explanation
- **Special notes:** Tooltip: "Total confirmed orders minus returns and refunds for current fiscal year"; appears on hover with 500ms delay; positioned above icon to avoid obscuring widget content; max 2 info labels per widget to avoid clutter

### Order Form - PO Number Field Help
- **Variant:** Default (gray), Medium (16×16px)
- **Size:** Medium icon inline with field label
- **Placement:** 4px right of "PO Number" label
- **Quantity:** One per form field that requires explanation
- **Special notes:** Tooltip: "Purchase Order number from customer. Required format: 8-15 alphanumeric characters."; appears on hover or focus; positioned to right or above field to avoid obscuring input; mobile: tap to show tooltip

### Floor Taskboard - Priority Level Explanation
- **Variant:** Attention (orange), Medium (16×16px)
- **Size:** Medium icon next to priority badge
- **Placement:** 4px right of priority label in task card
- **Quantity:** One per priority level in task details
- **Special notes:** Tooltip for "High": "Complete within 2 hours of assignment. Notify supervisor if delayed."; orange icon draws attention to important timing; positioned above to avoid obscuring task description; updates based on selected priority

### Inventory Management - Reorder Point Definition
- **Variant:** Default (gray), Medium (16×16px)
- **Size:** Medium icon inline with field label
- **Placement:** 4px right of "Reorder Point" label in item settings
- **Quantity:** One per specialized inventory field
- **Special notes:** Tooltip: "Stock level that triggers automatic purchase order. Set to lead time usage + safety stock."; positioned to right or above to avoid obscuring input; includes formula for calculating reorder point; links to inventory help docs ("Learn more")

### Quality Control - Inspection Criteria Help
- **Variant:** Default (gray), Large (20×20px)
- **Size:** Large icon for high visibility next to critical criteria
- **Placement:** Next to each inspection criterion in checklist
- **Quantity:** Multiple per inspection (5-10 criteria with help)
- **Special notes:** Tooltip for "Surface Finish": "Grade A: 0 defects per square foot. Grade B: Up to 2 minor defects. Grade C: Up to 5 defects."; large icon for easy tap on mobile devices during inspection; positioned to left or above criterion to avoid obscuring pass/fail buttons

### Customer Service - SLA Timer Explanation
- **Variant:** Attention (orange), Medium (16×16px)
- **Size:** Medium icon next to SLA countdown timer
- **Placement:** 4px right of SLA timer in ticket header
- **Quantity:** One per ticket with active SLA
- **Special notes:** Tooltip: "Service Level Agreement: Response time contractual commitment. This ticket requires first response within 4 hours."; orange icon emphasizes importance; tooltip includes SLA details and consequences of breach; positioned above timer to avoid obscuring ticket content

## 🔗 Related Components

**Often used together:**
- **Tooltip:** Info label triggers tooltip display, tooltip contains help content
- **Form Field:** Info labels commonly appear next to form field labels
- **Badge:** May appear next to badges to explain status or category meanings
- **Setting Toggle:** Info labels explain implications of enabling/disabling settings
- **Button:** May appear next to buttons to explain action consequences
- **Text:** Info labels inline with text to define terms or provide context

**Alternatives:**
- Use **Tooltip** directly on element for hover help without separate icon
- Use **Popover** for more complex help content with formatting, links, or actions
- Use **Teaching Popover** for multi-step onboarding and guided tours
- Use **Help Panel** for comprehensive help documentation or FAQs
- Use **Link** to external help docs for detailed instructions
- Use **Inline Text** for critical information all users must see (don't hide in tooltip)

## 📊 Component Checklist

- [ ] Icon size is appropriate (14px small, 16px medium, 20px large)
- [ ] Icon uses correct variant (gray for standard, orange for attention, red for critical)
- [ ] Icon is positioned 4px right of label or term it explains
- [ ] Clickable area expanded to 24×24px minimum (44×44px on mobile)
- [ ] Tooltip content is concise (1-3 sentences, 50-100 words)
- [ ] Tooltip appears on hover with 500ms delay (desktop) or tap (mobile)
- [ ] Tooltip appears on keyboard focus with 200ms delay
- [ ] Tooltip positioned to avoid obscuring related content
- [ ] Tooltip has arrow pointer indicating associated icon
- [ ] Icon has descriptive aria-label ("Help about [topic]" not just "Info")
- [ ] Tooltip content linked via aria-describedby for screen reader access
- [ ] Contrast ratios meet WCAG targets (4.5:1 for icon and tooltip text)
- [ ] Focus ring visible (2px ring with 2px offset) when keyboard focused
- [ ] Touch targets meet minimum sizes (24×24px desktop, 44×44px mobile)
- [ ] Hover on tooltip itself keeps tooltip visible (not just icon)
- [ ] Escape key closes tooltip if open
- [ ] Tooltip fades in smoothly (150ms) on appearance
- [ ] Tooltip fades out smoothly (100ms) on dismissal
- [ ] Mobile: Tooltip appears instantly on tap (no delay)
- [ ] Mobile: Tap outside or tap icon again to close tooltip
- [ ] Dark mode tokens applied with appropriate colors and contrast
- [ ] Disabled state reduces icon opacity and prevents tooltip from appearing

---
*Info Label Specification | Framework-Agnostic | v1.0*