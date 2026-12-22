# Compound Button (Dark Mode)
> Button with primary text and supporting secondary descriptive text in a two-line layout for dark theme

## 🎯 Purpose & Usage

**What it is:** A Compound Button is a button component that displays both primary text (main action label) and secondary text (descriptive subtext or additional context) in a vertical layout, providing enhanced clarity for complex actions. Dark mode variant optimized for low-light environments with enhanced contrast and visibility.

**When to use:**
- When an action needs additional explanation or context beyond a simple label
- For complex operations where users benefit from seeing consequences or details
- In wizards or setup flows where each step needs description
- When space permits and clarity is more important than compactness
- For feature discovery where new or unfamiliar actions need explanation
- In mobile interfaces where larger touch targets with descriptions aid usability
- When multiple similar actions need differentiation through descriptions
- In low-light environments where dark mode reduces eye strain during extended use

**When NOT to use:**
- For simple, well-understood actions ("Save", "Cancel") → Use standard button
- When space is severely limited → Use standard button with tooltip
- In dense toolbars or compact interfaces → Use icon button with tooltip
- For frequently repeated actions where description becomes redundant → Use standard button
- When secondary text would be ignored by users → Simplify to standard button
- In data table rows where vertical space is premium → Use standard button or menu button
- In bright environments → Use light mode variant for better visibility

**ERP Context:**
- **Night Shift Setup:** "Import Inventory Data" with subtitle "Upload stock counts from scanning devices"
- **After-Hours Processing:** "Post End-of-Day" with subtitle "Close registers and generate daily financial summary"
- **24/7 Monitoring:** "Acknowledge All Alerts" with subtitle "Mark 12 system alerts as reviewed"

## 🎨 Visual Properties

### Appearance Variants

#### Primary Compound Button
- **Visual:** Matcha-primary-dark background with enhanced luminosity, two lines: larger primary text in sakura-primary, smaller secondary text in sakura-secondary at 85% opacity (higher than light mode), optional leading icon with glow
- **Purpose:** Main call-to-action with important contextual information in dark interface
- **Tokens:** Background matcha-primary-dark, primary text sakura-primary 15px semibold, secondary text sakura-secondary 13px regular at 85% opacity, border matcha-border-dark, subtle glow
- **Priority:** Highest - limit to 1 per screen section

#### Secondary Compound Button
- **Visual:** Transparent background with mochi-border-dark outline (enhanced opacity), two lines: primary text in matcha-primary-light, secondary text in matcha-secondary-light, optional leading icon
- **Purpose:** Alternative actions with helpful descriptions in dark theme
- **Tokens:** Background transparent, border mochi-border-dark, primary text matcha-primary-light 15px semibold, secondary text matcha-secondary-light 13px regular, hover mochi-hover-dark
- **Priority:** Medium - supporting actions

#### Subtle Compound Button
- **Visual:** Minimal styling with no border at rest, two lines of text with enhanced letter-spacing, background appears on hover with glow
- **Purpose:** Tertiary actions or navigation items with descriptions in dark interface
- **Tokens:** Background transparent, no border, primary text matcha-primary-light 14px medium, secondary text matcha-secondary-light 13px regular, hover mochi-soft-dark
- **Priority:** Low - for non-critical actions

### Size Options

#### Medium (Compact)
- **Height:** 56px
- **Padding:** 12px horizontal, 10px vertical
- **Primary font:** 14px semibold with 0.015em letter-spacing
- **Secondary font:** 12px regular with 0.01em letter-spacing
- **Icon:** 20px with 10px right margin and subtle glow
- **Use case:** Dense layouts, mobile interfaces, repeated compound buttons in dark mode

#### Large (Default)
- **Height:** 72px
- **Padding:** 16px horizontal, 12px vertical
- **Primary font:** 15px semibold with 0.02em letter-spacing
- **Secondary font:** 13px regular with 0.015em letter-spacing
- **Icon:** 24px with 12px right margin and glow when active
- **Use case:** Standard compound buttons, setup wizards, feature cards in dark theme

#### Extra Large (Prominent)
- **Height:** 88px
- **Padding:** 20px horizontal, 16px vertical
- **Primary font:** 16px bold with 0.02em letter-spacing
- **Secondary font:** 14px regular with 0.015em letter-spacing
- **Icon:** 28px with 16px right margin and enhanced glow
- **Use case:** Critical decisions, onboarding flows, mobile primary actions in dark mode

### Color Tokens

| Element | Light Token | Dark Token | Description |
|---------|-------------|------------|-------------|
| Primary button background | matcha-primary | matcha-primary-dark | Enhanced luminosity |
| Primary button primary text | sakura-primary | sakura-primary | High contrast label |
| Primary button secondary text | sakura-secondary | sakura-secondary | 85% opacity for visibility |
| Primary button icon | sakura-primary | sakura-primary | With subtle glow |
| Primary button border | matcha-border | matcha-border-dark | Enhanced definition |
| Primary button glow | none | matcha-glow-dark | Subtle depth effect |
| Secondary button background | transparent | transparent | Outlined variant |
| Secondary button border | mochi-border | mochi-border-dark | Enhanced opacity |
| Secondary button primary text | matcha-primary | matcha-primary-light | Brightened label |
| Secondary button secondary text | matcha-secondary | matcha-secondary-light | Enhanced visibility |
| Subtle button primary text | matcha-primary | matcha-primary-light | Brightened label |
| Subtle button secondary text | matcha-secondary | matcha-secondary-light | Enhanced readability |
| Hover overlay | rgba(0,0,0,0.08) | rgba(255,255,255,0.12) | Brighter in dark |
| Focus ring | waffle-focus | waffle-focus-dark | High contrast |
| Focus glow | none | waffle-glow-dark | Enhanced visibility |
| Disabled background (primary) | mochi-disabled | mochi-disabled-dark | Inactive primary |
| Disabled text | matcha-disabled | matcha-disabled-dark | Reduced opacity |
| Icon disabled | matcha-disabled | matcha-disabled-dark | Inactive icon |

## 🔄 States & Behaviors

### Default State
- **Visual change:** Primary variant shows matcha-primary-dark background with subtle glow, two lines of text in sakura colors at enhanced opacity; Secondary shows transparent with enhanced border; optional icon with glow
- **Trigger:** Component initialization, idle state
- **Duration:** Persistent until interaction
- **Tokens:** Background matcha-primary-dark or transparent, text colors as per variant with enhanced opacity, icon with glow, border enhanced

### Hover State
- **Visual change:** 12% white overlay on primary variant (lighter, more pronounced than light mode), mochi-hover-dark background on secondary/subtle variants, glow intensifies, cursor becomes pointer
- **Trigger:** Mouse enters button area
- **Duration:** Instantaneous (0ms), persists while hovering, glow transition 150ms
- **Tokens:** Background overlay rgba(255,255,255,0.12) on primary, mochi-hover-dark on secondary/subtle, glow enhanced, cursor pointer

### Pressed State
- **Visual change:** 20% white overlay on background, slight scale reduction (98%), glow intensifies further, both text lines remain visible and readable
- **Trigger:** Mouse down on button
- **Duration:** 100ms transform, action executes on mouse up
- **Tokens:** Background overlay rgba(255,255,255,0.20), transform scale(0.98), glow enhanced

### Focus State
- **Visual change:** 3px waffle-focus-dark ring around entire button with enhanced glow, 2px offset from edge, button maintains default appearance, ring pulses subtly
- **Trigger:** Tab key navigation
- **Duration:** Persistent until blur, Space/Enter executes action, ring pulses every 2s
- **Tokens:** Outline 3px solid waffle-focus-dark, offset 2px, glow waffle-glow-dark

### Disabled State
- **Visual change:** Mochi-disabled-dark background (primary variant) or transparent (secondary), matcha-disabled-dark text for both lines at 60% opacity (higher than light mode), matcha-disabled-dark icon, cursor not-allowed, no glow
- **Trigger:** Programmatic disabled attribute, insufficient permissions, dependent field incomplete
- **Duration:** Persistent until enabled
- **Tokens:** Background mochi-disabled-dark or transparent, text/icon matcha-disabled-dark, opacity 0.6, cursor not-allowed

### Loading State
- **Visual change:** Spinner appears on left side with glow effect for visibility (replacing icon if present), both text lines remain visible but button is non-interactive, spinner uses sakura-primary color
- **Trigger:** Async operation initiated
- **Duration:** Persists until operation completes or errors
- **Tokens:** Spinner sakura-primary with glow, text remains visible at full opacity, background at 60% opacity (higher than light mode), cursor wait

### Success State (Optional)
- **Visual change:** Brief green checkmark icon with glow appears replacing spinner, background may flash matcha-success-dark for 300ms, then returns to normal or disabled state
- **Trigger:** Successful async operation completion
- **Duration:** 300ms visual feedback, then transitions to next state
- **Tokens:** Checkmark icon matcha-success with glow, background flash matcha-success-soft-dark

### Error State (Optional)
- **Visual change:** Red border appears (2px), error icon with glow may replace spinner, secondary text may change to error message briefly
- **Trigger:** Failed async operation
- **Duration:** Persists until user acknowledges or retries
- **Tokens:** Border waffle-error-dark 2px, icon waffle-error with glow, error message text waffle-error-light

## 📐 Layout & Spacing

### Internal Spacing
- **Horizontal padding:** Medium 12px, Large 16px, XL 20px
- **Vertical padding:** Medium 10px, Large 12px, XL 16px
- **Icon-text gap:** 10px (medium), 12px (large), 16px (xl)
- **Primary-secondary text gap:** 2px vertical spacing between lines
- **Text alignment:** Left-aligned by default, can be center-aligned for standalone buttons
- **Icon position:** Leading (left side) by default, top-aligned with primary text
- **Glow offset:** 2px for subtle glow effect around icon and button

### External Spacing
- **Margin right:** 12px when multiple compound buttons horizontally
- **Margin bottom:** 16px in vertical layouts (wizards, feature lists)
- **Clearance from form fields:** 20px minimum vertical space
- **Clearance from page edge:** 16px minimum on mobile, 24px on desktop
- **Glow consideration:** Additional 2px clearance for glow effect

### Sizing Constraints
- **Minimum width:** 200px to accommodate two-line text
- **Maximum width:** 400px (text wraps if longer)
- **Minimum height:** 56px (medium), 72px (large), 88px (xl)
- **Primary text:** Single line preferred, truncates with ellipsis if too long
- **Secondary text:** 1-2 lines maximum, wraps to second line if needed, truncates at 2 lines

## ♿ Accessibility Requirements

### Contrast Requirements
- **Desktop minimum:** 7:1 for primary text against dark background (WCAG AAA)
- **Desktop target:** 10:1 for primary text, 7:1 for secondary text (enhanced dark mode)
- **Mobile minimum:** 7:1 for both text lines (WCAG AAA enforced)
- **Mobile target:** 12:1 for primary text (maximum contrast)
- **Focus indicator:** 4.5:1 minimum contrast against both button and dark background
- **Secondary text opacity:** 85% minimum in dark mode (vs 80% in light) to maintain readability
- **Disabled state:** Exempt from contrast requirements but must maintain 0.6 opacity minimum
- **Glow enhancement:** Glow effects enhance but do not replace contrast requirements

### Keyboard Navigation
- **Tab:** Focus moves to compound button with glowing focus ring
- **Space/Enter:** Executes button action with brief white flash feedback
- **No complex interaction:** Compound button is single action despite two text lines

### Screen Reader Support
- **Button ARIA:** `<button>` with both primary and secondary text in accessible name
- **Text structure:** `<div class="primary">Primary Text</div><div class="secondary">Secondary Text</div>` both read as single button label
- **Alternative:** `aria-label="Primary Text. Secondary Text"` combines both for concise announcement
- **Icon label:** Icon should be decorative (`aria-hidden="true"`) since text is descriptive
- **Disabled state:** `aria-disabled="true"` with announcement "[Primary Text]. [Secondary Text], button, disabled"
- **Loading state:** `aria-busy="true"` with live region announcement "Loading"
- **Dark mode:** No special announcements needed; screen readers are theme-agnostic

### Touch Targets
- **Desktop minimum:** 56px height (medium size)
- **Mobile minimum:** 72px height (large size required)
- **Touch target spacing:** 12px minimum clearance between compound buttons
- **Full button clickable:** Entire button area including both text lines is touch target
- **Glow consideration:** Glow is visual only, does not affect touch target size

## 🎯 Usage Rules

### Mandatory Rules

1. **Secondary text must add value:** Description must provide useful context, not repeat primary text
2. **Primary text must be concise:** 1-5 words maximum, should work standalone without secondary text
3. **Enhanced contrast in dark mode:** All text must meet WCAG AAA (7:1) minimum contrast in dark mode environments

### Best Practices

#### Do:
- **Do** use enhanced letter-spacing (0.015-0.02em) for better readability in dark mode
- **Do** apply subtle glow effects to icons and primary buttons for depth
- **Do** increase secondary text opacity to 85% (vs 80% in light mode) for visibility
- **Do** use brighter hover overlays (12% white) compared to light mode (8% black)
- **Do** test contrast ratios specifically for dark backgrounds
- **Do** provide glow effects on focus rings for enhanced visibility
- **Do** use 60% opacity for disabled states (not 50% like light mode)
- **Do** increase font weight by one step for better anti-aliasing

#### Don't:
- **Don't** use pure white text (sakura-primary maintains balanced brightness)
- **Don't** rely solely on glow effects to indicate state → Maintain contrast requirements
- **Don't** reduce contrast below 7:1 for any text elements
- **Don't** use dark mode compound buttons on light backgrounds → Ensure theme consistency
- **Don't** make glow effects too intense → Keep subtle for professionalism
- **Don't** forget to test in actual low-light conditions, not just simulated dark mode
- **Don't** make secondary text too long → Truncates at 2 lines maximum
- **Don't** apply same disabled opacity as light mode → Use 0.6 instead of 0.5

### Decision Matrix

| Scenario | Use Compound Button (Dark) | Alternative | Reason |
|----------|----------------------------|-------------|--------|
| Late-night complex action | ✅ Yes | - | Explanation aids clarity in dark mode |
| Simple save action | ❌ No | Standard button | No explanation needed |
| Night shift wizard | ✅ Yes | - | Descriptions help decision-making |
| Bright environment | ❌ No | Light mode variant | Poor contrast in bright light |
| 24/7 onboarding | ✅ Yes | - | Larger targets + context for all shifts |
| Data table row action | ❌ No | Standard/menu button | Vertical space premium |
| Feature discovery | ✅ Yes | - | Explanations aid understanding |
| Frequently used action | ❌ No | Standard button | Description redundant |
| OLED display | ✅ Yes | - | Reduces burn-in risk |
| Print or PDF export | ❌ No | Light mode variant | Better print quality |

## 📱 Platform-Specific Adaptations

### Mobile Adaptations (≤768px)
- **Size:** Default to Large (72px) for adequate touch target in dark mode
- **Width:** Full width minus 32px margin (responsive)
- **Font sizes:** Primary 15px, Secondary 13px with enhanced letter-spacing
- **Stacking:** Always stack compound buttons vertically with 16px gap
- **Icon size:** 24px with enhanced glow for clear visibility
- **Secondary text:** May truncate to single line on very narrow screens (320px)
- **Touch feedback:** Medium haptic feedback on press
- **Loading spinner:** Larger 24px spinner with glow for visibility
- **Night mode optimization:** Reduce overall brightness by 10% for OLED displays

### Desktop Adaptations (>768px)
- **Size:** Default to Large (72px) for standard use
- **Width:** Fixed width 280-360px typical, or fit-content with max-width
- **Hover states:** Full hover effect with overlay and glow enhancement
- **Multiple buttons:** Can be arranged horizontally if space permits (12px gap)
- **Tooltips:** Generally not needed since secondary text provides context
- **Focus states:** Prominent focus ring with glow for keyboard users
- **Glow effects:** More subtle on desktop, enhanced on hover

### Dark Mode Specific Considerations
- **OLED optimization:** Use true black (anmitsu-base) backgrounds where appropriate
- **Brightness adaptation:** Reduce luminosity by 15% if system brightness below 30%
- **Blue light reduction:** Warm color temperature applied to all bright elements after 10 PM
- **Glow intensity:** Auto-adjust glow based on ambient light sensor (if available)
- **Text rendering:** Increase font weight by one step (regular→medium) for better anti-aliasing
- **Secondary text opacity:** Use 85% instead of 80% for better visibility
- **Focus persistence:** Maintain focus indicators longer (3s vs 2s) for better tracking in dark
- **Animation smoothness:** Use longer transitions (200ms vs 150ms) for perceived smoothness
- **Contrast presets:** Provide "High Contrast Dark" mode that increases all contrasts to 10:1+

## 🏭 ERP-Specific Guidelines

### Night Shift Inventory Import
- **Variant:** Primary compound button with enhanced glow
- **Size:** Extra Large (88px) for prominence on warehouse tablets
- **Placement:** Center of import wizard screen
- **Primary text:** "Import Inventory Data"
- **Secondary text:** "Upload stock counts from scanning devices (CSV or Excel)"
- **Quantity:** Single primary action with secondary "Skip" button
- **Notes:** Enhanced contrast (10:1) for warehouse lighting; large touch target for gloved hands; upload icon with glow; loading state shows upload progress; success checkmark after completion

### After-Hours Financial Close
- **Variant:** Primary compound button with warning indicator
- **Size:** Large (72px) in end-of-day dashboard
- **Placement:** Bottom-right of daily close checklist panel
- **Primary text:** "Post End-of-Day"
- **Secondary text:** "Close registers and generate daily financial summary"
- **Quantity:** Single primary compound button
- **Notes:** Disabled until all checklist items complete; requires confirmation dialog; loading state during posting (can take 30-60s); success state shows completion time; icon shows lock/close symbol with glow

### 24/7 Monitoring Alert Management
- **Variant:** Secondary compound button with count badge
- **Size:** Large (72px) in alert management panel
- **Placement:** Top of alert list in monitoring dashboard
- **Primary text:** "Acknowledge All Alerts"
- **Secondary text:** "Mark 12 system alerts as reviewed"
- **Quantity:** Single button, appears only when alerts present
- **Notes:** Secondary text updates with current alert count; click acknowledges all visible alerts; brief loading state; disappears after all acknowledged; icon shows checkmark-all with glow

### Evening Production Schedule
- **Variant:** Secondary compound buttons in vertical list
- **Size:** Large (72px) for each shift option
- **Placement:** Production planning interface, shift selector
- **Primary text:** "Night Shift (10 PM - 6 AM)", "Weekend Shift", "Extended Hours"
- **Secondary text:** "Allocate 15 orders to overnight crew", "Schedule 8 orders for Saturday production", "Add 4 hours to current shift"
- **Quantity:** 3-4 scheduling options
- **Notes:** Icons show clock/calendar with glow; clicking opens confirmation with crew availability; real-time updates if orders/crew change; selected option shows checkmark

### Mobile App Night Mode Onboarding
- **Variant:** Primary and secondary compound buttons
- **Size:** Extra Large (88px) for mobile prominence
- **Placement:** Vertical list in "Getting Started" screen
- **Primary text:** "Enable Offline Mode" (primary), "Take a Tour" (secondary)
- **Secondary text:** "Work without internet, sync when connected", "See how to scan, create orders, and view reports"
- **Quantity:** 2 main onboarding actions
- **Notes:** Icons (cloud-off, tour) with glow; full-width on mobile; "Enable" button activates offline mode immediately; "Tour" starts interactive tutorial; dismissible with "Skip" link

### Customer Portal Dark Theme
- **Variant:** Secondary compound buttons with pricing
- **Size:** Extra Large (88px) for subscription cards
- **Placement:** Subscription upgrade modal in dark theme
- **Primary text:** "Upgrade to Professional", "Upgrade to Enterprise"
- **Secondary text:** "$99/month • Unlimited orders • Priority support", "Custom pricing • Dedicated account manager • SLA"
- **Quantity:** 2 upgrade options
- **Notes:** Current plan indicator; "Contact Sales" for Enterprise; click opens checkout or contact form; icons show tier level with glow; full-width on mobile; pricing badge prominent

## 🔗 Related Components

### Often Used Together
- **Icon (Dark):** Leading icons with glow that reinforce button purpose
- **Badge (Dark):** Shows "New", "Recommended", or count indicator with glow
- **Loading Spinner (Dark):** Spinner with glow indicates async operations
- **Dialog (Dark):** Dark-themed dialogs open after compound button click
- **Wizard (Dark):** Compound buttons navigate between wizard steps
- **Card (Dark):** Compound buttons as card actions in dark theme

### Component Alternatives

**Use Compound Button (Dark) when:**
- Operating in low-light environment (evening/night)
- User has enabled dark mode preference
- Complex action needs explanation or context
- Setup wizards or onboarding flows
- 24/7 operations spanning day/night shifts
- Multiple similar actions need differentiation
- Space permits two-line button

**Use Compound Button (Light) instead when:**
- Operating in bright office environment
- User prefers light theme
- Printing or exporting to PDF
- Presenting on projector

**Use Standard Button (Dark) instead when:**
- Simple, well-understood actions
- Space is limited (toolbars, dense UIs)
- Frequently repeated actions
- Description would be redundant

**Use Icon Button (Dark) instead when:**
- Toolbar actions with minimal space
- Icon clearly conveys action
- Tooltip can provide context

**Use Card (Dark) instead when:**
- Need more than 2 lines of description
- Multiple actions per option
- Richer content needed

## 📊 Implementation Checklist

### Component-Specific Checks
- [ ] Primary text is concise (1-5 words) and action-oriented
- [ ] Secondary text adds valuable context in dark mode
- [ ] Both text lines are readable with enhanced letter-spacing
- [ ] Secondary text opacity is 85% (not 80% like light mode)
- [ ] Secondary text truncates at 2 lines maximum with ellipsis
- [ ] Button executes single action despite two text lines
- [ ] Leading icon has subtle glow effect for visibility
- [ ] Minimum height of 56px for medium, 72px for large maintained
- [ ] Loading spinner includes glow for dark mode visibility
- [ ] Success/error states have appropriate glow effects

### Dark Mode Specific Checks
- [ ] Primary text meets 7:1 minimum contrast (WCAG AAA)
- [ ] Secondary text meets 7:1 contrast at 85% opacity
- [ ] Critical buttons meet 10:1 contrast for maximum visibility
- [ ] Glow effects applied but do not replace contrast requirements
- [ ] Enhanced letter-spacing (0.015-0.02em) for readability
- [ ] Hover overlays use 12% white (not 8% black)
- [ ] Disabled state uses 0.6 opacity (not 0.5)
- [ ] Font weights increased for better anti-aliasing
- [ ] Focus ring includes enhanced glow for visibility
- [ ] Component tested in actual dark environment

### Accessibility Checks
- [ ] Primary text meets 7:1 contrast against dark background
- [ ] Secondary text meets 7:1 contrast at 85% opacity
- [ ] Both text lines included in screen reader announcement
- [ ] Button is keyboard focusable with glowing focus ring
- [ ] Space/Enter executes action with brief visual feedback
- [ ] Focus ring contrast meets 4.5:1 against dark background
- [ ] Touch target meets 72px minimum on mobile
- [ ] Disabled state includes `aria-disabled="true"`
- [ ] Loading state includes `aria-busy="true"`
- [ ] Icon is decorative and aria-hidden

### Cross-Platform Checks
- [ ] Mobile defaults to Large or XL size (72-88px)
- [ ] Desktop uses Large size (72px) with appropriate contrast
- [ ] Mobile buttons are full-width or stacked vertically
- [ ] Desktop buttons can be horizontal if space permits
- [ ] Hover states function correctly without sticky hover
- [ ] Haptic feedback implemented on mobile platforms
- [ ] Dark theme tokens applied consistently
- [ ] Component tested in Safari (iOS night mode), Chrome, Firefox, Edge
- [ ] Secondary text truncates appropriately on narrow screens
- [ ] OLED displays tested for burn-in prevention
- [ ] Night shift/blue light reduction compatible

### ERP Integration Checks
- [ ] Compound buttons disabled until required conditions met
- [ ] Loading states shown during async operations with glow
- [ ] Success feedback (checkmark with glow) appears after completion
- [ ] Error states show clear indication with glow effects
- [ ] Confirmation dialogs appear for critical actions
- [ ] Icons with glow reinforce action purpose
- [ ] Wizard buttons advance to next step on click
- [ ] Count badges in secondary text update dynamically
- [ ] Enhanced contrast applied for night shift operations (10:1)
