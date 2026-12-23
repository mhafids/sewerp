# Rating (Light Mode)
> Interactive star rating input for collecting user feedback or displaying quality scores

## 🎯 Purpose & Usage

**What it is:** A Rating component is an input control that allows users to rate something (product, service, experience) using a visual scale, typically represented by 1-5 stars. It can also display read-only ratings.

**When to use:**
- When collecting user feedback or satisfaction ratings (1-5 stars)
- For product or service quality ratings in reviews
- To display average ratings or scores visually
- When a visual rating is more intuitive than numeric input
- For quick feedback collection ("Rate this article")
- In forms where satisfaction or quality assessment is needed
- When displaying aggregated ratings with half-star precision

**When NOT to use:**
- For binary feedback → Use thumbs up/down or single checkbox
- For detailed feedback → Use text area with optional rating
- For complex multi-criteria evaluation → Use multiple rating components or form
- When precise numeric scores needed → Use numeric input or slider
- For non-quality metrics → Use appropriate input type
- When users shouldn't rate → Use read-only display only

**ERP Context:**
- **Vendor Performance:** Rate suppliers on delivery, quality, communication (1-5 stars each)
- **Customer Satisfaction:** Collect order fulfillment ratings in customer portal
- **Product Reviews:** Display average product ratings in inventory catalog

## 🎨 Visual Properties

### Appearance Variants

#### Interactive Rating (Editable)
- **Visual:** Row of 5 stars, unselected stars in mochi-border outline, selected stars filled with matcha-primary, hover shows preview of selection
- **Purpose:** Collecting user ratings in forms, reviews, feedback
- **Tokens:** Unselected star mochi-border 2px outline + sakura-primary fill, selected star matcha-primary fill, hover star matcha-soft fill
- **Priority:** Use for all user rating input

#### Read-Only Rating (Display)
- **Visual:** Row of filled and half-filled stars showing average or existing rating, no hover states, may include numeric label
- **Purpose:** Displaying existing ratings, averages, or scores
- **Tokens:** Filled star matcha-primary, half star uses gradient or half-fill, empty star mochi-border outline
- **Priority:** Use for displaying ratings without editing

#### Rating with Label
- **Visual:** Stars with numeric rating displayed to the right (e.g., "4.5 out of 5" or "4.5 (120 reviews)")
- **Purpose:** Providing context about the rating scale or number of reviews
- **Tokens:** Label text matcha-secondary 14px, positioned 8px right of stars
- **Priority:** Use when numeric value or review count adds clarity

#### Compact Rating
- **Visual:** Smaller stars (16px) with optional numeric label, used inline or in dense layouts
- **Purpose:** Space-constrained displays like table cells or cards
- **Tokens:** Stars 16px, minimal padding, label 12px
- **Priority:** Use in dense interfaces

### Size Options

#### Small (Compact)
- **Star size:** 16px
- **Spacing:** 4px between stars
- **Label font:** 12px regular
- **Touch target:** 24×24px per star minimum
- **Use case:** Dense tables, compact cards, inline ratings

#### Medium (Default)
- **Star size:** 24px
- **Spacing:** 6px between stars
- **Label font:** 14px regular
- **Touch target:** 32×32px per star minimum
- **Use case:** Standard forms, review interfaces, product displays

#### Large (Prominent)
- **Star size:** 32px
- **Spacing:** 8px between stars
- **Label font:** 15px medium
- **Touch target:** 44×44px per star minimum
- **Use case:** Touch interfaces, mobile forms, prominent feedback requests

### Color Tokens

| Element | Light Token | Dark Token | Description |
|---------|-------------|------------|-------------|
| Unselected star outline | mochi-border | mochi-border-dark | Empty star border |
| Unselected star fill | sakura-primary | anmitsu-base | Empty star interior |
| Selected star fill | matcha-primary | matcha-primary-light | Filled star color |
| Hover preview star fill | matcha-soft | matcha-soft-dark | Hover state preview |
| Half star fill | matcha-primary | matcha-primary-light | Partial star for decimals |
| Focus ring | waffle-focus | waffle-focus-dark | Keyboard focus |
| Label text | matcha-secondary | matcha-secondary-light | Rating label/count |
| Disabled star outline | mochi-disabled | mochi-disabled-dark | Inactive outline |
| Disabled star fill | mochi-disabled | mochi-disabled-dark | Inactive fill |
| Read-only selected star | matcha-primary | matcha-primary-light | Display-only filled |
| Read-only empty star | mochi-border | mochi-border-dark | Display-only empty |

## 🔄 States & Behaviors

### Default State (No Rating)
- **Visual change:** 5 stars with mochi-border outline and sakura-primary fill (empty), no stars selected
- **Trigger:** Component initialization without pre-selected rating
- **Duration:** Persistent until user selects rating
- **Tokens:** All stars outline mochi-border 2px, fill sakura-primary

### Default State (With Rating)
- **Visual change:** X stars filled with matcha-primary (where X is the rating value), remaining stars outlined
- **Trigger:** Component initialized with existing rating value
- **Duration:** Persistent until user changes rating
- **Tokens:** Selected stars fill matcha-primary, unselected stars outline mochi-border

### Hover State (Interactive)
- **Visual change:** Stars from 1 to hovered position show matcha-soft preview fill, cursor becomes pointer, provides visual feedback of potential selection
- **Trigger:** Mouse enters star area
- **Duration:** Instantaneous (0ms), persists while hovering, updates as mouse moves across stars
- **Tokens:** Preview stars fill matcha-soft, cursor pointer

### Click State (Selection)
- **Visual change:** Stars from 1 to clicked position fill with matcha-primary, brief scale animation (105% then back to 100%), selected rating persists
- **Trigger:** Click on star position
- **Duration:** 200ms animation, rating persists until changed
- **Tokens:** Selected stars fill matcha-primary, transform scale(1.05) then scale(1.0)

### Focus State
- **Visual change:** 3px waffle-focus ring around entire rating component (all stars), 2px offset
- **Trigger:** Tab key navigation to rating component
- **Duration:** Persistent until blur, Arrow keys navigate between star positions, Space/Enter confirms selection
- **Tokens:** Outline 3px solid waffle-focus around component, offset 2px

### Keyboard Navigation State
- **Visual change:** Currently focused star position shows matcha-soft fill as preview, Left/Right arrows move focus between stars
- **Trigger:** Arrow key press when rating component focused
- **Duration:** Preview updates with each arrow key press
- **Tokens:** Focused star position fill matcha-soft

### Disabled State
- **Visual change:** All stars show mochi-disabled outline and fill, opacity 0.5, cursor not-allowed, no interaction possible
- **Trigger:** Programmatic disabled attribute, insufficient permissions, rating period closed
- **Duration:** Persistent until enabled
- **Tokens:** Stars outline/fill mochi-disabled, opacity 0.5, cursor not-allowed

### Read-Only State
- **Visual change:** Stars show rating but no hover effects, no cursor change, may include numeric label, half-star precision possible
- **Trigger:** Programmatic read-only attribute, displaying existing average or score
- **Duration:** Persistent, no user interaction
- **Tokens:** Filled stars matcha-primary, empty stars mochi-border outline, half-star gradient, cursor default

### Half-Star State (Read-Only)
- **Visual change:** Partial star uses gradient or clipped fill to show decimal rating (e.g., 4.5 stars shows 4 full + 1 half)
- **Trigger:** Decimal rating value in read-only mode
- **Duration:** Persistent display
- **Tokens:** Half-fill uses linear gradient matcha-primary to transparent at 50%

### Error State
- **Visual change:** Stars may show waffle-error outline, error message appears below in waffle-error text
- **Trigger:** Validation fails (required rating not provided)
- **Duration:** Persists until valid rating selected
- **Tokens:** Stars outline waffle-error 2px, error text waffle-error 13px below component

## 📐 Layout & Spacing

### Internal Spacing
- **Star spacing:** Small 4px, Medium 6px, Large 8px between stars
- **Label gap:** 8px between last star and label text
- **Star internal padding:** 2px for touch target expansion

### External Spacing
- **Bottom margin:** 16px below rating before next form element
- **Label spacing:** 8px above rating from label ("Rate this product:")
- **Error message spacing:** 4px above error message from stars

### Sizing Constraints
- **Component width:** (Star size + spacing) × 5 + label width
- **Minimum width:** 100px for 5 small stars
- **Maximum width:** No hard max (scales with star size and label)
- **Touch target per star:** Small 24×24px, Medium 32×32px, Large 44×44px
- **Label max-width:** 200px (truncates or wraps if longer)

## ♿ Accessibility Requirements

### Contrast Requirements
- **Desktop minimum:** 3:1 for star outlines against background (WCAG AA for graphics)
- **Desktop target:** 4.5:1 for optimal visibility
- **Mobile minimum:** 3:1 for star outlines (WCAG AA for graphics)
- **Mobile target:** 4.5:1 for enhanced visibility
- **Focus indicator:** 3:1 minimum contrast against background
- **Filled stars:** Filled stars should be clearly distinguishable from empty stars
- **Label text:** 4.5:1 contrast for label text (WCAG AA)

### Keyboard Navigation
- **Tab:** Focus moves to rating component (all stars as single tab stop)
- **Right Arrow:** Move to next star position (increase rating)
- **Left Arrow:** Move to previous star position (decrease rating)
- **Space/Enter:** Confirm currently focused star rating
- **1-5 keys:** Directly select star rating (optional enhancement)
- **Escape:** Clear selection or blur component

### Screen Reader Support
- **Rating ARIA:** `<div role="radiogroup" aria-label="Rate [item]" aria-required="true/false">`
- **Each star:** `<input type="radio" role="radio" aria-label="[X] stars" aria-checked="true/false">` where X is the star position
- **State announcement:** Screen reader announces "Rate [item], radio group, [X] of 5 selected" or "no rating selected"
- **Selection announcement:** "[X] stars selected" when rating changed
- **Read-only announcement:** "[Item] rated [X] out of 5 stars" or "[X] point [Y] stars, based on [Z] reviews"
- **Required field:** `aria-required="true"` on radiogroup
- **Error state:** `aria-invalid="true"` and `aria-describedby` linking to error message
- **Disabled state:** `aria-disabled="true"` with announcement "Rating disabled"
- **Half-star:** "4 point 5 stars" or "4 and a half stars"

### Touch Targets
- **Desktop minimum:** 24×24px per star (small), 32×32px per star (medium)
- **Mobile minimum:** 44×44px per star (large size required)
- **Touch area:** Each star has independent touch target
- **Spacing:** Touch targets may overlap slightly, but each star is independently tappable

## 🎯 Usage Rules

### Mandatory Rules

1. **Clear scale:** Always use 5-star scale (industry standard, universally understood)
2. **Provide label:** Rating component must have descriptive label ("Rate this product:", "How satisfied are you?")
3. **Allow zero rating:** Clicking the same star again should deselect it (return to no rating) unless rating is required

### Best Practices

#### Do:
- **Do** use 5-star scale (standard: 1=poor, 5=excellent)
- **Do** show preview on hover before selection
- **Do** provide clear label describing what is being rated
- **Do** show numeric rating alongside stars for read-only displays ("4.5 out of 5")
- **Do** include review count for context ("4.5 (120 reviews)")
- **Do** use half-star precision for read-only averages (4.5 stars)
- **Do** allow deselection by clicking the same star again (unless required)
- **Do** animate selection for feedback
- **Do** use read-only variant for displaying existing ratings

#### Don't:
- **Don't** use more than 5 stars → Industry standard, avoid confusion
- **Don't** use fewer than 3 stars → Too limited for meaningful feedback
- **Don't** make stars too small → Minimum 16px for usability
- **Don't** use half-stars for input → Keep integer ratings for simplicity (1, 2, 3, 4, 5)
- **Don't** hide the numeric value in read-only mode → Provide both visual and numeric
- **Don't** use rating for non-quality metrics → Wrong mental model
- **Don't** make rating required without clear reason → Allow skip option
- **Don't** use different colors for different star positions → Keep consistent

### Decision Matrix

| Scenario | Use Rating | Alternative | Reason |
|----------|-----------|-------------|--------|
| Product quality feedback (1-5) | ✅ Yes | - | Standard rating pattern |
| Binary like/dislike | ❌ No | Thumbs up/down or checkbox | Too granular for binary |
| Detailed feedback collection | ⚠️ Maybe | Text area + optional rating | Rating alone insufficient |
| Display average product rating | ✅ Yes (read-only) | - | Visual + numeric effective |
| Vendor performance scoring | ✅ Yes | - | Multiple criteria, 1-5 each |
| NPS score (0-10) | ❌ No | Numeric input or scale | Different scale |
| Multi-criteria evaluation | ✅ Yes (multiple) | Form with multiple ratings | One rating per criterion |
| Precise numeric score needed | ❌ No | Numeric input | Rating too coarse |
| Quick satisfaction check | ✅ Yes | - | Fast, intuitive feedback |
| Read-only display in table | ✅ Yes (compact) | - | Visual scanning effective |

## 📱 Platform-Specific Adaptations

### Mobile Adaptations (≤768px)
- **Size:** Default to Large (32px stars, 44×44px touch targets)
- **Spacing:** Increase spacing to 8px between stars for easier tapping
- **Touch targets:** Minimum 44×44px per star enforced
- **Haptic feedback:** Light tap feedback on star selection
- **Label:** May stack above stars on narrow screens
- **Read-only:** Compact variant acceptable if clearly displaying (not collecting)

### Desktop Adaptations (>768px)
- **Size:** Default to Medium (24px stars, 32×32px touch targets)
- **Spacing:** Standard 6px between stars
- **Hover states:** Show preview fill on hover across stars
- **Cursor:** Pointer cursor over stars
- **Label:** Inline to left or right of stars
- **Keyboard:** Full keyboard navigation supported

### Dark Mode Adaptations
- **Empty star outline:** mochi-border-dark with enhanced opacity
- **Empty star fill:** anmitsu-base (true dark background)
- **Selected star fill:** matcha-primary-light for high contrast
- **Hover preview:** matcha-soft-dark for preview state
- **Label text:** matcha-secondary-light for readability
- **Focus ring:** waffle-focus-dark with higher contrast
- **Half-star gradient:** Enhanced for dark backgrounds
- **Disabled state:** 0.6 opacity instead of 0.5

## 🏭 ERP-Specific Guidelines

### Vendor Performance Rating
- **Variant:** Interactive rating with label
- **Size:** Medium (24px) in vendor evaluation form
- **Placement:** One rating per criterion (Delivery, Quality, Communication, Pricing)
- **Quantity:** 4-6 rating components in vendor scorecard
- **Notes:** Each criterion has own rating (1-5); labels clearly state criterion ("Rate delivery timeliness:"); shows aggregate score at bottom; validation requires all ratings completed; can save partial progress

### Customer Satisfaction Survey
- **Variant:** Interactive rating with prominent label
- **Size:** Large (32px) in post-order survey
- **Placement:** Center of satisfaction survey in customer portal
- **Quantity:** 1-3 rating components (overall satisfaction, delivery, product quality)
- **Notes:** Optional text feedback below rating; "Rate your experience:" prominent label; shows percentage completion; thank you message after submission; can skip survey

### Product Review Display (Catalog)
- **Variant:** Read-only rating with half-stars and review count
- **Size:** Small (16px) in product catalog cards, Medium (24px) on detail page
- **Placement:** Below product name in catalog, prominent on product detail page
- **Quantity:** One per product
- **Notes:** Shows average rating (e.g., 4.5) with half-star precision; displays review count ("(120 reviews)"); clicking opens reviews section; updates in real-time as new reviews added; color-coded: 4.5-5 excellent, 3.5-4.4 good, below 3.5 needs attention

### Service Order Completion
- **Variant:** Interactive rating in mobile app
- **Size:** Large (32px) for mobile technician app
- **Placement:** Service completion screen after technician marks job done
- **Quantity:** Single rating for service quality
- **Notes:** "Rate the service provided:" label; optional quick comments below; submission required to complete order; haptic feedback on selection; works offline, syncs later

### Support Ticket Resolution
- **Variant:** Interactive rating in email or portal
- **Size:** Medium (24px) in support portal
- **Placement:** Ticket closure notification or follow-up email
- **Quantity:** 1-2 ratings (resolution quality, support agent helpfulness)
- **Notes:** Embeddable in email with direct link; portal shows full rating interface; "How satisfied are you with the resolution?" label; optional detailed feedback; influences support metrics dashboard

### Inventory Item Quality Report
- **Variant:** Interactive rating in quality inspection form
- **Size:** Medium (24px) in quality control interface
- **Placement:** Quality inspection checklist for received inventory
- **Quantity:** Multiple ratings (packaging, item condition, documentation, accuracy)
- **Notes:** Each criterion rated 1-5; overall quality score auto-calculated; ratings below 3 trigger investigation workflow; photos can be attached; inspector name and timestamp recorded

## 🔗 Related Components

### Often Used Together
- **Label:** Descriptive label above or beside rating ("Rate this product:")
- **Field:** Wrapper component with label, rating, and error/hint messages
- **Form:** Rating within form submission flows
- **Button:** Submit button to confirm rating and optional feedback
- **Text Area:** Optional detailed feedback alongside rating
- **Badge:** Shows count or average in read-only displays ("4.5" badge)
- **Tooltip:** Additional context on hover for rating criteria

### Component Alternatives

**Use Rating when:**
- Quality or satisfaction feedback (1-5 scale)
- Displaying average scores visually
- Quick, intuitive feedback collection
- Standard review interfaces
- Multi-criteria evaluation (one rating per criterion)

**Use Thumbs Up/Down instead when:**
- Binary like/dislike feedback
- Simple approval/rejection
- Less granular feedback acceptable
- Faster interaction desired

**Use NPS Score Input instead when:**
- Specific NPS methodology (0-10 scale)
- Likelihood to recommend metric
- Different scale convention required

**Use Slider instead when:**
- Continuous scale needed (not discrete stars)
- Visual range representation important
- Non-standard scale (0-100)

**Use Checkbox Group instead when:**
- Multi-select feedback (not exclusive)
- Multiple aspects can be true simultaneously
- Not a rating/quality metric

**Use Numeric Input instead when:**
- Precise numeric score needed
- Custom scale (0-10, 0-100)
- Star metaphor inappropriate

## 📊 Implementation Checklist

### Component-Specific Checks
- [ ] 5-star scale used (industry standard)
- [ ] Stars are clickable independently for rating selection
- [ ] Hover shows preview of potential rating selection
- [ ] Clicking star fills stars from 1 to clicked position
- [ ] Clicking same star again deselects rating (unless required)
- [ ] Selection animates with brief scale effect
- [ ] Descriptive label present ("Rate [item]:")
- [ ] Read-only variant shows half-star precision for decimals (4.5)
- [ ] Read-only variant includes numeric label ("4.5 out of 5")
- [ ] Review count shown for context ("(120 reviews)")
- [ ] Error message appears if validation fails (required but empty)

### Accessibility Checks
- [ ] Rating has role="radiogroup" with descriptive aria-label
- [ ] Each star has role="radio" with aria-label "[X] stars"
- [ ] Tab moves focus to rating component (single tab stop)
- [ ] Left/Right arrows navigate between star positions
- [ ] Space/Enter confirms selection
- [ ] Screen reader announces rating changes
- [ ] Focus ring visible and meets 3:1 contrast
- [ ] Required field has aria-required="true"
- [ ] Error state uses aria-invalid and aria-describedby
- [ ] Touch targets meet 44×44px on mobile, 32×32px on desktop
- [ ] Star outlines meet 3:1 contrast (target 4.5:1)
- [ ] Label text meets 4.5:1 contrast
- [ ] Read-only rating announces correctly with half-star precision

### Cross-Platform Checks
- [ ] Mobile uses Large size (32px stars, 44×44px touch targets)
- [ ] Desktop uses Medium size (24px stars, 32×32px touch targets)
- [ ] Mobile spacing increased to 8px between stars
- [ ] Desktop spacing standard 6px between stars
- [ ] Hover states function on desktop
- [ ] Haptic feedback implemented on mobile
- [ ] Dark mode uses appropriate token variants
- [ ] Component tested in Safari, Chrome, Firefox, Edge
- [ ] Labels stack appropriately on narrow screens
- [ ] Read-only compact variant works in dense layouts

### ERP Integration Checks
- [ ] Multi-criteria ratings clearly labeled per criterion
- [ ] Aggregate scores calculated correctly
- [ ] Validation requires all ratings if mandatory
- [ ] Partial progress savable in long forms
- [ ] Review count updates in real-time for read-only displays
- [ ] Color-coding applied to average ratings (excellent/good/poor)
- [ ] Ratings below threshold trigger workflows (quality investigation)
- [ ] Optional feedback text area provided alongside rating
- [ ] Email-embeddable rating links work correctly
- [ ] Offline support for mobile field service ratings
