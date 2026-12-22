# Compound Button (Light Mode)
> Button with primary text and supporting secondary descriptive text in a two-line layout

## 🎯 Purpose & Usage

**What it is:** A Compound Button is a button component that displays both primary text (main action label) and secondary text (descriptive subtext or additional context) in a vertical layout, providing enhanced clarity for complex actions.

**When to use:**
- When an action needs additional explanation or context beyond a simple label
- For complex operations where users benefit from seeing consequences or details
- In wizards or setup flows where each step needs description
- When space permits and clarity is more important than compactness
- For feature discovery where new or unfamiliar actions need explanation
- In mobile interfaces where larger touch targets with descriptions aid usability
- When multiple similar actions need differentiation through descriptions

**When NOT to use:**
- For simple, well-understood actions ("Save", "Cancel") → Use standard button
- When space is severely limited → Use standard button with tooltip
- In dense toolbars or compact interfaces → Use icon button with tooltip
- For frequently repeated actions where description becomes redundant → Use standard button
- When secondary text would be ignored by users → Simplify to standard button
- In data table rows where vertical space is premium → Use standard button or menu button

**ERP Context:**
- **System Setup Wizard:** "Import Existing Data" with subtitle "Upload CSV or Excel files from your previous system"
- **Invoice Processing:** "Post and Email" with subtitle "Post invoice to ledger and send copy to customer"
- **Report Generation:** "Generate Annual Report" with subtitle "Includes P&L, Balance Sheet, and Cash Flow statements"

## 🎨 Visual Properties

### Appearance Variants

#### Primary Compound Button
- **Visual:** Matcha green background with two lines of text: larger primary text in sakura-primary, smaller secondary text in sakura-secondary (slightly transparent), optional leading icon
- **Purpose:** Main call-to-action with important contextual information
- **Tokens:** Background matcha-primary, primary text sakura-primary 15px semibold, secondary text sakura-secondary 13px regular at 80% opacity, border matcha-border
- **Priority:** Highest - limit to 1 per screen section

#### Secondary Compound Button
- **Visual:** Transparent background with mochi-border outline, two lines: primary text in matcha-primary, secondary text in matcha-secondary, optional leading icon
- **Purpose:** Alternative actions with helpful descriptions
- **Tokens:** Background transparent, border mochi-border, primary text matcha-primary 15px semibold, secondary text matcha-secondary 13px regular, hover mochi-hover
- **Priority:** Medium - supporting actions

#### Subtle Compound Button
- **Visual:** Minimal styling with no border at rest, two lines of text, only background appears on hover
- **Purpose:** Tertiary actions or navigation items with descriptions
- **Tokens:** Background transparent, no border, primary text matcha-primary 14px medium, secondary text matcha-secondary 13px regular, hover mochi-soft
- **Priority:** Low - for non-critical actions

### Size Options

#### Medium (Compact)
- **Height:** 56px
- **Padding:** 12px horizontal, 10px vertical
- **Primary font:** 14px semibold
- **Secondary font:** 12px regular
- **Icon:** 20px with 10px right margin
- **Use case:** Dense layouts, mobile interfaces, repeated compound buttons

#### Large (Default)
- **Height:** 72px
- **Padding:** 16px horizontal, 12px vertical
- **Primary font:** 15px semibold
- **Secondary font:** 13px regular
- **Icon:** 24px with 12px right margin
- **Use case:** Standard compound buttons, setup wizards, feature cards

#### Extra Large (Prominent)
- **Height:** 88px
- **Padding:** 20px horizontal, 16px vertical
- **Primary font:** 16px bold
- **Secondary font:** 14px regular
- **Icon:** 28px with 16px right margin
- **Use case:** Critical decisions, onboarding flows, mobile primary actions

### Color Tokens

| Element | Light Token | Dark Token | Description |
|---------|-------------|------------|-------------|
| Primary button background | matcha-primary | matcha-primary-dark | Main action background |
| Primary button primary text | sakura-primary | sakura-primary | Main action label |
| Primary button secondary text | sakura-secondary | sakura-secondary | Description text, 80% opacity |
| Primary button icon | sakura-primary | sakura-primary | Leading icon color |
| Primary button border | matcha-border | matcha-border-dark | Subtle border |
| Secondary button background | transparent | transparent | Outlined variant |
| Secondary button border | mochi-border | mochi-border-dark | Outline color |
| Secondary button primary text | matcha-primary | matcha-primary-light | Main label |
| Secondary button secondary text | matcha-secondary | matcha-secondary-light | Description |
| Subtle button primary text | matcha-primary | matcha-primary-light | Main label |
| Subtle button secondary text | matcha-secondary | matcha-secondary-light | Description |
| Hover overlay | rgba(0,0,0,0.08) | rgba(255,255,255,0.12) | Hover state |
| Focus ring | waffle-focus | waffle-focus-dark | Keyboard focus |
| Disabled background (primary) | mochi-disabled | mochi-disabled-dark | Inactive primary |
| Disabled text | matcha-disabled | matcha-disabled-dark | Inactive text |
| Icon disabled | matcha-disabled | matcha-disabled-dark | Inactive icon |

## 🔄 States & Behaviors

### Default State
- **Visual change:** Primary variant shows matcha-primary background with two lines of text in sakura colors; Secondary shows transparent with border and matcha text colors; optional icon on left side
- **Trigger:** Component initialization, idle state
- **Duration:** Persistent until interaction
- **Tokens:** Background matcha-primary or transparent, text colors as per variant, icon matches primary text color

### Hover State
- **Visual change:** 8% black overlay on primary variant (darkens), mochi-hover background on secondary/subtle variants, cursor becomes pointer, subtle lift effect may apply
- **Trigger:** Mouse enters button area
- **Duration:** Instantaneous (0ms), persists while hovering
- **Tokens:** Background overlay rgba(0,0,0,0.08) on primary, mochi-hover on secondary/subtle, cursor pointer

### Pressed State
- **Visual change:** 16% black overlay on background, slight scale reduction (98%), both text lines remain visible and readable
- **Trigger:** Mouse down on button
- **Duration:** 100ms transform, action executes on mouse up
- **Tokens:** Background overlay rgba(0,0,0,0.16), transform scale(0.98)

### Focus State
- **Visual change:** 3px waffle-focus ring around entire button, 2px offset from edge, button maintains default appearance
- **Trigger:** Tab key navigation
- **Duration:** Persistent until blur, Space/Enter executes action
- **Tokens:** Outline 3px solid waffle-focus, offset 2px

### Disabled State
- **Visual change:** Mochi-disabled background (primary variant) or transparent (secondary), matcha-disabled text for both lines, matcha-disabled icon, opacity 0.5, cursor not-allowed
- **Trigger:** Programmatic disabled attribute, insufficient permissions, dependent field incomplete
- **Duration:** Persistent until enabled
- **Tokens:** Background mochi-disabled or transparent, text/icon matcha-disabled, opacity 0.5, cursor not-allowed

### Loading State
- **Visual change:** Spinner appears on left side (replacing icon if present), both text lines remain visible but button is non-interactive, spinner uses sakura-primary color (primary variant) or matcha-primary (secondary)
- **Trigger:** Async operation initiated
- **Duration:** Persists until operation completes or errors
- **Tokens:** Spinner sakura-primary or matcha-primary, text remains visible at full opacity, background at 70% opacity, cursor wait

### Success State (Optional)
- **Visual change:** Brief green checkmark icon appears replacing spinner, background may flash matcha-success for 300ms, then returns to normal or disabled state
- **Trigger:** Successful async operation completion
- **Duration:** 300ms visual feedback, then transitions to next state
- **Tokens:** Checkmark icon matcha-success, background flash matcha-success-soft

### Error State (Optional)
- **Visual change:** Red border appears (2px), error icon may replace spinner, secondary text may change to error message briefly
- **Trigger:** Failed async operation
- **Duration:** Persists until user acknowledges or retries
- **Tokens:** Border waffle-error 2px, icon waffle-error, error message text waffle-error

## 📐 Layout & Spacing

### Internal Spacing
- **Horizontal padding:** Medium 12px, Large 16px, XL 20px
- **Vertical padding:** Medium 10px, Large 12px, XL 16px
- **Icon-text gap:** 10px (medium), 12px (large), 16px (xl)
- **Primary-secondary text gap:** 2px vertical spacing between lines
- **Text alignment:** Left-aligned by default, can be center-aligned for standalone buttons
- **Icon position:** Leading (left side) by default, top-aligned with primary text

### External Spacing
- **Margin right:** 12px when multiple compound buttons horizontally
- **Margin bottom:** 16px in vertical layouts (wizards, feature lists)
- **Clearance from form fields:** 20px minimum vertical space
- **Clearance from page edge:** 16px minimum on mobile, 24px on desktop

### Sizing Constraints
- **Minimum width:** 200px to accommodate two-line text
- **Maximum width:** 400px (text wraps if longer)
- **Minimum height:** 56px (medium), 72px (large), 88px (xl)
- **Primary text:** Single line preferred, truncates with ellipsis if too long
- **Secondary text:** 1-2 lines maximum, wraps to second line if needed, truncates at 2 lines

## ♿ Accessibility Requirements

### Contrast Requirements
- **Desktop minimum:** 4.5:1 for primary text, 4.5:1 for secondary text (WCAG AA)
- **Desktop target:** 7:1 for primary text, 4.5:1 acceptable for secondary (WCAG AAA for primary)
- **Mobile minimum:** 4.5:1 for both text lines (WCAG AA)
- **Mobile target:** 7:1 for primary text (enhanced visibility)
- **Focus indicator:** 3:1 minimum contrast against both button and background
- **Secondary text opacity:** 80% minimum to maintain readability
- **Disabled state:** Exempt from contrast requirements but must be visually distinct

### Keyboard Navigation
- **Tab:** Focus moves to compound button
- **Space/Enter:** Executes button action
- **No complex interaction:** Compound button is single action despite two text lines

### Screen Reader Support
- **Button ARIA:** `<button>` with both primary and secondary text in accessible name
- **Text structure:** `<div class="primary">Primary Text</div><div class="secondary">Secondary Text</div>` both read as single button label
- **Alternative:** `aria-label="Primary Text. Secondary Text"` combines both for concise announcement
- **Icon label:** Icon should be decorative (`aria-hidden="true"`) since text is descriptive
- **Disabled state:** `aria-disabled="true"` with announcement "[Primary Text]. [Secondary Text], button, disabled"
- **Loading state:** `aria-busy="true"` with live region announcement "Loading"

### Touch Targets
- **Desktop minimum:** 56px height (medium size)
- **Mobile minimum:** 72px height (large size required)
- **Touch target spacing:** 12px minimum clearance between compound buttons
- **Full button clickable:** Entire button area including both text lines is touch target

## 🎯 Usage Rules

### Mandatory Rules

1. **Secondary text must add value:** Description must provide useful context, not repeat primary text
2. **Primary text must be concise:** 1-5 words maximum, should work standalone without secondary text
3. **Maintain single action:** Despite two text lines, button executes single action on click

### Best Practices

#### Do:
- **Do** use compound buttons for complex actions that benefit from explanation
- **Do** keep primary text short and action-oriented ("Import Data", "Generate Report")
- **Do** use secondary text to explain consequences or provide details
- **Do** include leading icon when it aids recognition (import icon, report icon)
- **Do** ensure secondary text is readable at 13px and 80% opacity
- **Do** use sentence case for both primary and secondary text
- **Do** limit compound buttons to 3-4 per screen to avoid overwhelming users
- **Do** align compound buttons vertically in lists for easy scanning

#### Don't:
- **Don't** use compound buttons for simple actions ("Save", "Cancel") → Use standard button
- **Don't** make secondary text redundant or repeat primary text → Adds no value
- **Don't** exceed 2 lines for secondary text → Becomes too tall and hard to scan
- **Don't** use in dense toolbars → Takes too much vertical space
- **Don't** place compound buttons horizontally in tight spaces → Hard to read
- **Don't** use different sizes inconsistently on same screen → Looks disorganized
- **Don't** make primary text multi-line → Keep it concise
- **Don't** use compound buttons in data table rows → Too much vertical space

### Decision Matrix

| Scenario | Use Compound Button | Alternative | Reason |
|----------|---------------------|-------------|--------|
| Complex action needing explanation | ✅ Yes | - | Description adds clarity |
| Simple save or cancel action | ❌ No | Standard button | No explanation needed |
| Setup wizard step selection | ✅ Yes | - | Descriptions help decision |
| Toolbar quick action | ❌ No | Icon button + tooltip | Space constrained |
| Mobile onboarding choices | ✅ Yes | - | Larger targets + context |
| Data table row action | ❌ No | Standard or menu button | Vertical space premium |
| Feature discovery page | ✅ Yes | - | Explanations aid understanding |
| Frequently used action | ❌ No | Standard button | Description redundant |
| Multiple similar actions | ✅ Yes | - | Descriptions differentiate |
| Dense interface | ❌ No | Standard button + help icon | Space efficiency |

## 📱 Platform-Specific Adaptations

### Mobile Adaptations (≤768px)
- **Size:** Default to Large (72px) for adequate touch target
- **Width:** Full width minus 32px margin (responsive)
- **Font sizes:** Primary 15px, Secondary 13px for readability
- **Stacking:** Always stack compound buttons vertically with 16px gap
- **Icon size:** 24px for clear visibility
- **Secondary text:** May truncate to single line on very narrow screens (320px)
- **Touch feedback:** Haptic feedback on press
- **Loading spinner:** Larger 24px spinner for visibility

### Desktop Adaptations (>768px)
- **Size:** Default to Large (72px) for standard use
- **Width:** Fixed width 280-360px typical, or fit-content with max-width
- **Hover states:** Full hover effect with overlay
- **Multiple buttons:** Can be arranged horizontally if space permits (12px gap)
- **Tooltips:** Generally not needed since secondary text provides context
- **Focus states:** Prominent focus ring for keyboard users

### Dark Mode Adaptations
- **Primary background:** matcha-primary-dark with enhanced luminosity
- **Primary text:** sakura-primary maintains high contrast
- **Secondary text:** sakura-secondary at 80% opacity remains readable
- **Secondary button border:** mochi-border-dark with enhanced opacity
- **Hover overlay:** rgba(255,255,255,0.12) instead of black
- **Focus ring:** waffle-focus-dark with higher contrast
- **Disabled state:** 0.6 opacity instead of 0.5 for visibility

## 🏭 ERP-Specific Guidelines

### System Setup Wizard (Onboarding)
- **Variant:** Secondary compound buttons in vertical list
- **Size:** Extra Large (88px) for prominence and clarity
- **Placement:** Center-aligned vertical list in wizard step
- **Primary text:** "Import Existing Data", "Start from Scratch", "Use Demo Data"
- **Secondary text:** "Upload CSV or Excel files from your previous system", "Manually configure and enter data as you go", "Explore with sample data (can delete later)"
- **Quantity:** 2-4 options per wizard step
- **Notes:** Icons (upload, plus, demo) aid recognition; full-width on mobile; selection advances wizard; tooltips not needed due to secondary text

### Invoice Processing Actions
- **Variant:** Primary and secondary compound buttons
- **Size:** Large (72px) in invoice review panel
- **Placement:** Bottom-right of invoice form, stacked vertically
- **Primary text:** "Post and Email" (primary), "Save Draft" (secondary)
- **Secondary text:** "Post to ledger and send copy to customer", "Save changes without posting"
- **Quantity:** 2 compound buttons
- **Notes:** Primary button with matcha-primary background; secondary with outline; "Post and Email" requires confirmation if amount > $10,000; loading state shows during posting; success checkmark briefly appears

### Report Generation Center
- **Variant:** Secondary compound buttons in grid layout
- **Size:** Large (72px) for each report type
- **Placement:** Grid of 2-3 columns on desktop, single column on mobile
- **Primary text:** "Annual Financial Report", "Tax Summary", "Audit Trail", "Inventory Valuation"
- **Secondary text:** "P&L, Balance Sheet, Cash Flow statements", "Prepare forms for tax filing", "Complete transaction history", "Current stock value by location"
- **Quantity:** 6-12 report options
- **Notes:** Icons (document, tax, audit, inventory) on left; clicking opens report parameters dialog; loading state if report generation takes time; hover shows last generated date in tooltip

### Production Order Creation
- **Variant:** Primary compound button with secondary cancel
- **Size:** Large (72px) in production order form
- **Placement:** Bottom of production order form modal
- **Primary text:** "Create Production Order" (primary)
- **Secondary text:** "Schedule production and allocate materials" (primary)
- **Quantity:** 1 primary compound button with standard "Cancel" button on left
- **Notes:** Disabled until all required fields complete (product, quantity, date); loading state during order creation; brief success state with checkmark; icon shows manufacturing symbol

### Customer Portal Subscription Selection
- **Variant:** Secondary compound buttons with pricing badges
- **Size:** Extra Large (88px) for prominence
- **Placement:** Vertical list of subscription tiers
- **Primary text:** "Basic Plan", "Professional Plan", "Enterprise Plan"
- **Secondary text:** "$29/month • 100 orders • 2 users • Email support", "$99/month • Unlimited orders • 10 users • Priority support", "Custom pricing • Unlimited everything • Dedicated account manager"
- **Quantity:** 3 subscription options
- **Notes:** Current plan shows "Current Plan" badge; "Upgrade" or "Downgrade" button appears on hover; full-width on mobile; icons show tier level; click opens confirmation dialog

### Mobile App Feature Discovery
- **Variant:** Subtle compound buttons in scrollable list
- **Size:** Large (72px) on mobile
- **Placement:** Vertical scrolling list of features in "What's New" screen
- **Primary text:** "Offline Mode", "Barcode Scanner", "Photo Attachments"
- **Secondary text:** "Work without internet, sync later", "Scan products for quick lookup", "Add photos to orders and reports"
- **Quantity:** 5-10 features
- **Notes:** Icons show feature type; tapping opens feature details or tutorial; "Try Now" link in secondary text opens feature; dismiss "X" button on right side

## 🔗 Related Components

### Often Used Together
- **Icon:** Leading icons that reinforce button purpose
- **Badge:** Shows "New" or "Recommended" indicator
- **Loading Spinner:** Indicates async operations
- **Dialog:** Opens after compound button click for confirmations
- **Wizard:** Compound buttons navigate between wizard steps
- **Card:** Compound buttons as card actions

### Component Alternatives

**Use Compound Button when:**
- Complex action needs explanation or context
- Setup wizards or onboarding flows
- Feature selection with descriptions
- Multiple similar actions need differentiation
- Space permits two-line button
- Mobile interfaces where larger targets + context help

**Use Standard Button instead when:**
- Simple, well-understood actions
- Space is limited (toolbars, dense UIs)
- Frequently repeated actions
- Description would be redundant
- Faster interaction preferred

**Use Icon Button instead when:**
- Toolbar actions with minimal space
- Icon clearly conveys action
- Tooltip can provide context
- Compact interface required

**Use Card with Button instead when:**
- Need more than 2 lines of description
- Multiple actions per option
- Richer content (images, lists) needed
- More prominent presentation required

**Use List Item instead when:**
- Navigating to detail pages
- Browsing options without immediate action
- Need checkbox or radio selection

## 📊 Implementation Checklist

### Component-Specific Checks
- [ ] Primary text is concise (1-5 words) and action-oriented
- [ ] Secondary text adds valuable context, not redundant information
- [ ] Both text lines are readable at specified font sizes
- [ ] Secondary text truncates at 2 lines maximum with ellipsis
- [ ] Button executes single action despite two text lines
- [ ] Leading icon (if present) is decorative and aria-hidden
- [ ] Minimum height of 56px for medium, 72px for large maintained
- [ ] Text alignment is consistent (left or center based on context)
- [ ] Loading spinner replaces icon and button remains non-interactive
- [ ] Success/error states provide appropriate feedback

### Accessibility Checks
- [ ] Primary text meets 4.5:1 contrast minimum (target 7:1)
- [ ] Secondary text meets 4.5:1 contrast at 80% opacity
- [ ] Both text lines are included in screen reader announcement
- [ ] Button is keyboard focusable with Tab key
- [ ] Space/Enter executes button action
- [ ] Focus ring visible and meets 3:1 contrast minimum
- [ ] Touch target meets 72px minimum on mobile
- [ ] Disabled state includes `aria-disabled="true"`
- [ ] Loading state includes `aria-busy="true"`
- [ ] Icon is decorative and doesn't interfere with text announcement

### Cross-Platform Checks
- [ ] Mobile uses Large or XL size (72-88px)
- [ ] Desktop uses Large size (72px) by default
- [ ] Mobile buttons are full-width or stacked vertically
- [ ] Desktop buttons can be horizontal if space permits
- [ ] Hover states function correctly on desktop
- [ ] Haptic feedback implemented on mobile
- [ ] Dark mode uses appropriate token variants
- [ ] Component tested in Safari, Chrome, Firefox, Edge
- [ ] Secondary text truncates appropriately on narrow screens

### ERP Integration Checks
- [ ] Compound buttons disabled until required conditions met
- [ ] Loading states shown during async operations (posting, generating)
- [ ] Success feedback (checkmark) appears briefly after completion
- [ ] Error states show clear error indication and message
- [ ] Confirmation dialogs appear for critical actions
- [ ] Icons reinforce action purpose (upload, generate, create)
- [ ] Wizard compound buttons advance to next step on click
- [ ] Subscription/plan selection shows current plan indicator
- [ ] "Try Now" or similar links in secondary text are interactive
