# Tabs > Horizontal navigation between related content panels

## 🎯 Purpose & Usage

Tabs organize content into multiple sections where only one section is visible at a time. In SewERP, tabs separate order detail views (Items / Timeline / Payments / Shipments), production stage filters (All / Cutting / Sewing / QC), customer detail sections (Profile / Orders / Payments), and form wizards.

**Core use cases:**
- Order detail sections: Items, Specifications, Timeline, Payments, Shipments
- Production queue filters: All Orders, Cutting, Sewing, QC, Packing
- Customer detail views: Profile, Order History, Payment History, Notes
- Dashboard views: Overview, Revenue, Production, Quality
- Settings panels: Account, Preferences, Notifications, Security

**When to use:**
- Content organization requires tabs pattern
- User needs to switch between related content panels
- Related content logically grouped into distinct categories

**When not to use:**
- Content needs simultaneous visibility (use accordion instead)
- Only 2 sections (consider removing tabs)

---

## 🎨 Visual Properties

### Variants

**Horizontal (default)**
- Description of Horizontal (default) variant
- Use case for this variant

**Vertical (sidebar-style)**
- Description of Vertical (sidebar-style) variant
- Use case for this variant

**Icon + Label**
- Description of Icon + Label variant
- Use case for this variant

**Icon Only**
- Description of Icon Only variant
- Use case for this variant

**With Badge/Counter**
- Description of With Badge/Counter variant
- Use case for this variant


### Sizes

**Desktop:**
- Height: 44px height
- Padding: 16px horizontal, 12px vertical
- Icon size: Variable per tab (20px desktop, 24px mobile)
- Min touch target: 32px

**Mobile:**
- Height: 56px height
- Padding: 16px horizontal, 16px vertical
- Icon size: 24px
- Min touch target: 48px (factory floor standard)

### Design Tokens (Dark Mode)

**Background:**
- `--color-bg-canvas`: Matcha night `#1B221D` — Canvas background
- `--color-bg-surface`: Matcha deep `#2A332C` — Surface background
- `--color-bg-subtle`: Matcha subtle `#2E372F` — Subtle background variant
- `--color-bg-hover`: Ghost glow `rgba(255, 255, 255, 0.06)` — Hover overlay
- `--color-bg-pressed`: Ghost press `rgba(255, 255, 255, 0.10)` — Pressed overlay

**Text:**
- `--color-text-primary`: Pearl white `#FFFFFF` — Primary text
- `--color-text-secondary`: Silver mist `#C7C7C7` — Secondary text
- `--color-text-tertiary`: Cloud silver `#A0A0A0` — Tertiary text
- `--color-text-disabled`: Ash steel `#6E6E6E` — Disabled text

**Stroke:**
- `--color-stroke-subtle`: Matcha shadow `#3C463E` — Subtle border
- `--color-stroke-default`: Ash medium `#5C5C5C` — Default border
- `--color-stroke-strong`: Ash light `#757575` — Strong border

**Accent:**
- `--color-accent-base`: Matcha bright `#6BCB94` — Primary accent
- `--color-accent-hover`: Matcha glow `#7DD9A5` — Accent hover
- `--color-accent-pressed`: Matcha radiant `#8FE0B0` — Accent pressed
- `--color-accent-text`: Matcha radiant `#8FE0B0` — Accent text color
- `--color-accent-on`: Matcha night `#0B120F` — Text on accent background

**Focus:**
- `--color-focus-ring`: Matcha bright `#8FE0B0` — Focus ring color

**Typography:**
- `--font-family-ui`: Plus Jakarta Sans fallback chain
- Font size: 14px (Body 1)
- Font weight: 600 (SemiBold for active/selected), 400 (Regular for default)
- Line height: 20px

**Spacing:**
- `--spacing-8`: 8px
- `--spacing-12`: 12px
- `--spacing-16`: 16px

**Border radius:**
- `--radius-4`: 4px — Small elements
- `--radius-8`: 8px — Cards and panels

---

## 🔄 States & Behaviors

### 1. Default (Rest)
**Visual description:**
Tabs in its default resting state. Pearl white `#FFFFFF` text on Matcha deep `#2A332C` background. Clear visual hierarchy with Ash medium `#5C5C5C` borders.

**Token mapping:**
Background: `--color-bg-surface`, Text: `--color-text-primary`, Border: `--stroke-default`

**Interaction:** Default non-interactive appearance

---

### 2. Hover
**Visual description:**
Cursor over interactive element. Ghost glow `rgba(255, 255, 255, 0.06)` overlay appears, providing subtle feedback. Text and borders remain same, only background changes.

**Token mapping:**
Overlay: `--color-bg-hover` layered over base background

**Interaction:** Hover triggers visual feedback

---

### 3. Pressed / Active
**Visual description:**
User clicks or taps element. Ghost press `rgba(255, 255, 255, 0.10)` overlay (stronger than hover). Brief scale transform (0.98) for tactile feedback. Active state uses Matcha bright `#6BCB94` accent.

**Token mapping:**
Overlay: `--color-bg-pressed`, Active accent: `--color-accent-base`

**Interaction:** Click/tap provides tactile response

---

### 4. Focus (Keyboard)
**Visual description:**
Element receives keyboard focus via Tab navigation. Matcha bright `#8FE0B0` focus ring (2px) with 2px offset. Ring follows element shape (radius matches component).

**Token mapping:**
Focus ring: `--color-focus-ring`, Width: 2px, Offset: 2px

**Interaction:** Keyboard focus indicates current element

---

### 5. Selected / Active
**Visual description:**
Element is currently selected or active state. Matcha bright `#6BCB94` background with Matcha night `#0B120F` text. Clear differentiation from non-selected siblings.

**Token mapping:**
Background: `--color-accent-base`, Text: `--color-accent-on`

**Interaction:** Selected state shows active choice

---

### 6. Disabled
**Visual description:**
Element is non-interactive. Text color changes to Ash steel `#6E6E6E`, cursor becomes not-allowed. Opacity 0.6 reduces visual prominence.

**Token mapping:**
Text: `--color-text-disabled`, Cursor: not-allowed, Opacity: 0.6

**Interaction:** Disabled prevents interaction

---

### 7. Loading
**Visual description:**
Content is being fetched or processed. Skeleton placeholders in Matcha subtle `#2E372F` with shimmer animation. Maintains layout to prevent shift.

**Token mapping:**
Skeleton: `--skeleton-bg`, Shimmer: `--skeleton-shimmer`

**Interaction:** Loading shows async operation

---

### 8. Error
**Visual description:**
Validation error or failed action. Red alert border and text. Error icon and message below element.

**Token mapping:**
Border: `--color-feedback-danger`, Text: `--color-feedback-danger`

**Interaction:** Error indicates validation failure

---



### 9. Tabs - With Icon
**Visual description:**
- Icon positioned to left or right of main content
- Icon size: 20px (desktop), 24px (mobile)
- 8px gap between icon and text/label
- Icon color inherits from text color in each state
- Icon provides visual reinforcement of action or category

**Token mapping:**
- Icon color: Inherits `--color-text-primary` or state-specific color
- Gap: `--spacing-8`

**Use case:** Domain identification, action type indication, visual hierarchy

---

### 10. Tabs - With Badge/Counter
**Visual description:**
- Small badge indicator showing count or status
- Badge: 20px height, 6px padding, matcha bright accent background
- Badge positioned top-right or inline after label
- Badge text: 12px SemiBold, matcha night color

**Token mapping:**
- Badge background: `--color-accent-base`
- Badge text: `--color-accent-on`
- Badge radius: `--radius-round` (pill shape)

**Use case:** Notification counts, unread indicators, item counts

---

### 11. Tabs - Compact Variant
**Visual description:**
- Reduced padding: 8px vertical instead of 12px
- Smaller font size: 12px instead of 14px
- Height: 32px (desktop) instead of 40-44px
- Used in dense layouts, toolbars, or space-constrained contexts

**Token mapping:**
- Padding: `--spacing-8`
- Font: Caption 1 (12px/16px)

**Use case:** Toolbars, dense tables, secondary navigation

---

### 12. Tabs - Full-Width (Mobile)
**Visual description:**
- Spans full container width (100%)
- Height: 56px for adequate touch target
- Centered text/content alignment
- Full-width provides easier tapping on mobile devices

**Token mapping:**
- Width: 100%
- Height: 56px minimum
- Padding: `--spacing-16` horizontal

**Use case:** Mobile forms, mobile action buttons, mobile navigation

---

### 13. Tabs - Over Canvas Background
**Visual description:**
- Rendered over matcha night canvas background
- May need stronger border for sufficient contrast
- Maintains same states but with adjusted visual weight

**Token mapping:**
- Background context: `--color-bg-canvas`
- Border: May use `--color-stroke-strong` for visibility

---

### 14. Tabs - Over Acrylic Material
**Visual description:**
- Rendered over Acrylic navigation chrome (topbar, sidebar, bottom sheet)
- Requires stronger borders due to Acrylic blur reducing contrast
- Bright colors ensure visibility over dynamic blurred backgrounds

**Token mapping:**
- Border: `--color-stroke-strong` required
- Background: May layer subtle overlay for separation

**Use case:** Navigation items in Acrylic sidebar, actions in Acrylic bottom sheets

---

## 📐 Layout & Spacing

### Container Behavior
- Tabs container adapts to parent width
- Maintains consistent internal spacing
- Respects grid and flex layouts

### Spacing Rules

**Internal padding:**
- Desktop: 12-16px depending on element density
- Mobile: 16px for adequate touch spacing

**Gaps between elements:**
- Adjacent items: 8px
- Grouped sections: 16px
- Major sections: 24px

### Alignment
- Text: Left-aligned by default
- Icons: Vertically centered with text
- Interactive elements: Full-width on mobile, auto-width on desktop

---


### Detailed Spacing Measurements

**Desktop (1440px viewport):**
- Container padding: 16px (standard), 24px (spacious), 12px (compact)
- Item gap: 8px (adjacent items), 16px (grouped sections)
- Icon-to-text gap: 8px (consistent across all icon placements)
- Border width: 1px (default), 2px (focus ring)
- Minimum interactive area: 32px × 32px

**Mobile (390px viewport):**
- Container padding: 16px (consistent)
- Item gap: 12px (larger for thumb-friendly spacing)
- Icon-to-text gap: 8px (maintained)
- Border width: 1px (default), 2px (focus ring)
- Minimum interactive area: 48px × 48px (factory floor requirement)

### Visual Rhythm & Alignment

**Horizontal alignment:**
- Text: Left-aligned in LTR languages
- Icons: Vertically centered with text baseline
- Badges: Top-right or inline-end position

**Vertical alignment:**
- Single-line content: Vertically centered within container
- Multi-line content: Top-aligned with consistent line-height

**Grid integration:**
- Respects parent grid columns and gaps
- Can span multiple columns if needed
- Maintains alignment with sibling components

### Responsive Breakpoints

**Breakpoint transitions:**
- <768px: Mobile layout and sizing
- 768px-1024px: Tablet layout (mobile sizing with desktop spacing)
- ≥1024px: Desktop layout and sizing

**Layout changes at breakpoints:**
- Mobile: Vertical stacking, full-width elements
- Tablet: Mixed layout, some horizontal arrangements
- Desktop: Horizontal arrangements, multi-column layouts

---

## ♿ Accessibility Requirements

### ARIA Attributes

**Required ARIA:**
- Appropriate role attributes
- `aria-label` or `aria-labelledby` for screen readers
- `aria-disabled` for disabled states
- `aria-expanded` for expandable elements

### Semantic HTML
- Use semantic HTML5 elements where appropriate
- Proper heading hierarchy
- Native form controls when possible

### Keyboard Navigation
- Tab: Navigate between interactive elements
- Enter/Space: Activate selected element
- Arrow keys: Navigate within component (if applicable)
- Esc: Cancel or close (if applicable)

### Screen Reader Behavior
- Announces element role and state
- Provides meaningful labels
- Conveys changes in state

### Contrast Requirements
- Text contrast: WCAG AA minimum (4.5:1)
- Interactive elements: WCAG AA (3:1)
- Focus indicators: Clearly visible

---


### Additional ARIA Patterns

**Landmark roles:**
- Use appropriate landmark roles for major sections
- Avoid overuse of landmarks (keep to major regions)

**Live regions:**
- Use `aria-live="polite"` for status updates
- Use `aria-live="assertive"` only for critical alerts
- Ensure live region content is concise and meaningful

**Hidden content:**
- Use `aria-hidden="true"` for decorative elements
- Never hide interactive or meaningful content from screen readers
- Use `hidden` attribute for truly hidden content

### Advanced Keyboard Patterns

**Roving tabindex:**
- For component groups, only one item is in tab order
- Arrow keys move focus within group
- Tab/Shift+Tab moves between groups

**Keyboard shortcuts:**
- Document any keyboard shortcuts clearly
- Avoid conflicts with browser/OS shortcuts
- Provide alternative methods for shortcut actions

**Focus management:**
- Focus moves logically through interface
- Modal dialogs trap focus within dialog
- Focus returns to trigger element when closing overlays

### Screen Reader Testing Checklist

**Testing scenarios:**
- [ ] Navigate entire component with screen reader only
- [ ] Verify all interactive elements are announced
- [ ] Check state changes are announced appropriately
- [ ] Confirm instructions and labels are clear
- [ ] Test with NVDA (Windows), JAWS (Windows), VoiceOver (macOS/iOS)

**Common issues to avoid:**
- Missing labels on form controls
- Incorrect heading hierarchy
- Unlabeled icons or buttons
- Unclear focus indicator
- State changes not announced

---

## 🎯 Usage Rules

### Mandatory Rules

1. **Accessibility compliance:** Must meet WCAG AA standards
2. **Keyboard navigation:** All functionality accessible via keyboard
3. **Focus indicators:** Visible focus ring on all interactive elements
4. **Touch targets:** Minimum 48px on mobile (factory floor)
5. **Semantic HTML:** Use appropriate semantic elements
6. **ARIA attributes:** Required attributes present and correct
7. **Responsive:** Adapts to mobile and desktop viewports
8. **Design tokens:** Use only design token values, no hardcoded colors

### Best Practices

- Keep tabs simple and focused
- Provide clear visual feedback for all interactions
- Maintain consistent spacing and alignment
- Use appropriate variants for context
- Test with keyboard and screen readers
- Verify contrast ratios meet standards

### Decision Matrix

**Question:** When should I use Tabs?

| Scenario | Use Tabs? | Rationale |
|----------|-------------------------|------------|
| Order detail tabs switch between Items, Specs, Payments, Timeline | ✅ Yes | tabs pattern fits this use case |
| Production queue filtered by stage tabs (All / Cutting / Sewing / QC) | ✅ Yes | Appropriate for this context |
| QC dashboard tabs: Pending / In Progress / Completed / Rejected | ✅ Yes | Matches intended usage |

---


### Extended Best Practices

**Content guidelines:**
- Keep labels concise (1-3 words ideal)
- Use sentence case for labels (not Title Case)
- Avoid redundant words in sequential labels
- Provide helpful placeholder text when appropriate
- Write error messages that explain how to fix the issue

**Visual hierarchy:**
- Primary action uses accent color
- Secondary actions use outline or subtle variant
- Tertiary actions use text-only style
- Destructive actions use danger color (but require confirmation)

**Performance considerations:**
- Minimize reflows during state changes
- Use CSS transforms for animations (GPU-accelerated)
- Debounce rapid user interactions (search, scroll)
- Lazy load content below fold when appropriate

**Loading states:**
- Show skeleton placeholders for predictable layouts
- Use spinners only when layout is unknown
- Maintain layout stability (no shift) during load
- Timeout loading states after 10 seconds (show error)

**Error handling:**
- Validate on blur, not on every keystroke
- Show errors after user completes interaction
- Provide specific, actionable error messages
- Use inline errors (not just toast notifications)
- Highlight error fields with danger color

### Anti-Pattern Examples

**❌ Don't:**
- Use placeholder text as label (disappears when typing)
- Disable submit button until form is valid (frustrating)
- Use vague error messages ("Invalid input")
- Hide important actions behind too many menus
- Make touch targets smaller than 48px on mobile
- Use red/green as only distinguisher (colorblind issue)
- Remove focus indicators for "aesthetic" reasons
- Auto-advance focus (users lose control)

**✅ Do:**
- Keep labels visible at all times
- Allow submission and show specific errors
- Write helpful messages ("Email must include @")
- Prioritize frequently-used actions
- Use 48px+ touch targets on mobile
- Use color + icon + text for status
- Always show visible focus indicators
- Let users control navigation pace

---

## 📱 Platform-Specific Considerations

### Desktop (1440px)

**Interaction:**
- Hover states visible and responsive
- Adequate spacing for mouse precision
- Keyboard shortcuts available

**Use cases:**
- Order detail tabs switch between Items, Specs, Payments, Timeline
- Production queue filtered by stage tabs (All / Cutting / Sewing / QC)

### Mobile (390px, Factory Floor & QC Portal)

**Touch targets:**
- Minimum 48px height for all interactive elements
- 8px minimum spacing between targets
- Full-width layouts for easy tapping

**Use cases:**
- QC dashboard tabs: Pending / In Progress / Completed / Rejected
- Factory floor operations with gloved hands

### Responsive Behavior
- <1024px: Mobile sizing and layouts
- ≥1024px: Desktop sizing and layouts
- Breakpoint adjustments maintain usability

---


### Desktop Interaction Patterns

**Mouse interactions:**
- Single click activates primary action
- Right-click opens context menu (if applicable)
- Hover shows tooltips after 500ms delay
- Drag-and-drop for reordering (if applicable)

**Keyboard shortcuts:**
- Ctrl+K: Global search / command palette
- Ctrl+S: Save (in forms)
- Ctrl+P: Print (in printable views)
- Esc: Cancel/close current operation
- F2: Edit selected item

**Multi-monitor considerations:**
- Modals center on current screen (not across monitors)
- Tooltips don't extend beyond screen bounds
- Full-screen modes respect monitor boundaries

### Mobile Touch Patterns

**Touch gestures:**
- Tap: Primary action
- Long-press: Show context menu (if applicable)
- Swipe: Navigate between tabs/pages (if applicable)
- Pull-to-refresh: Reload content (in lists)

**Touch target sizing:**
- Minimum: 48px × 48px (factory floor standard)
- Comfortable: 56px × 56px (preferred for primary actions)
- Spacing: 8px minimum between targets (prevents mis-taps)

**Glove-friendly design:**
- Larger touch targets (56px height)
- High contrast colors (visible through safety glasses)
- No hover-dependent interactions
- Adequate spacing prevents accidental taps
- Clear visual feedback on tap (pressed state)

### Progressive Web App (PWA) Considerations

**Offline functionality:**
- Cache static assets for offline use
- Show offline indicator when disconnected
- Queue mutations for sync when reconnected
- Provide offline-capable features where possible

**Install prompts:**
- Show install prompt after user engagement
- Explain benefits of installing (offline, faster)
- Don't block interface with install prompt

**Push notifications:**
- Request permission at appropriate time (not on first load)
- Allow users to customize notification preferences
- Provide clear notification content and actions

---

## 🏭 ERP-Specific Guidelines

### Domain Context

**Ordering:**
Order detail tabs switch between Items, Specs, Payments, Timeline

**Production:**
Production queue filtered by stage tabs (All / Cutting / Sewing / QC)

**QC (Quality Control):**
QC dashboard tabs: Pending / In Progress / Completed / Rejected

**Customers:**
Customer detail tabs: Profile / Orders / Payments / Notes

### Factory Floor Considerations (Mobile)

**Visibility:**
- High contrast for factory lighting
- Large touch targets for gloved hands
- Clear visual states

**Task urgency:**
- Critical actions prominently displayed
- Quick access to common operations

---


### Detailed Domain Workflows

**CRM / Customer Management:**
- Customer search and selection with blind-indexed PII
- Customer detail view with order history and payment summary
- Contact information with WhatsApp quick-action link
- Customer notes and tags for segmentation

**Ordering / Sales:**
- Order creation wizard with step-by-step validation
- Size matrix input for garment quantities (S, M, L, XL, XXL)
- Design file upload and approval workflow
- Pricing calculation with discount and tax
- Payment milestone tracking (DP 50%, Pelunasan 50%)

**Production / Manufacturing:**
- SPK (Surat Perintah Kerja) generation and printing
- Production stage tracking (Cutting → Sewing → QC → Packing)
- Operator assignment and workload balancing
- Real-time progress logging with quantity completed
- Issue reporting (machine breakdown, material shortage)

**QC / Quality Control:**
- Checklist-based inspection by production stage
- Pass/Fail/Rework decision with counts
- Defect logging with photo evidence and severity
- Rework tracking and re-inspection
- Final approval gate before shipment

**Billing / Financial:**
- Invoice generation with line items and calculations
- Payment recording with proof upload (transfer receipt)
- Payment method tracking (Cash, Transfer, Credit)
- Outstanding balance and payment history
- Automated reminders for overdue payments

**Fulfillment / Logistics:**
- Shipment preparation with packing checklist
- Courier selection and tracking number entry
- Surat Jalan (Delivery Note) printing (3 copies)
- Delivery confirmation with proof of delivery
- Returns and exchanges handling

### Factory Floor Specific Scenarios

**Operator Task Management:**
- Mobile taskboard showing assigned work orders
- Quick progress logging with numeric steppers (+10, +50)
- Photo capture for completed batches
- Issue reporting with predefined categories
- Next task preview and queue visibility

**QC Inspector Workflow:**
- Checklist inspection with pass/fail toggles
- Quick defect logging with camera integration
- Severity selection (Minor, Major, Critical)
- Batch acceptance or rejection decision
- Rework instructions for failed batches

**Supervisor Dashboard:**
- Real-time production status overview
- Bottleneck identification and alerts
- Operator performance metrics
- Quality metrics and defect trends
- Priority order highlighting

### Owner/Admin Hub Features

**Dashboard KPIs:**
- Revenue metrics (daily, weekly, monthly)
- Order pipeline visualization (funnel chart)
- Production throughput and efficiency
- Quality metrics and defect rates
- Payment collection status

**Order Management:**
- Master order list with advanced filters
- Bulk actions (export, print, status change)
- Order detail with full timeline and audit trail
- Payment milestone tracking with reminders
- Design approval workflow

**Analytics & Reporting:**
- Revenue trends and forecasting
- Production capacity utilization
- Quality trends and improvement tracking
- Customer lifetime value and segmentation
- Operator productivity reports

---

## 🔗 Related Components

- **Related Component 1:** Comparison and when to use each
- **Related Component 2:** How they work together
- **Related Component 3:** Alternative patterns

---


### Detailed Component Relationships

**Component A:**
- **Similarity:** Both provide [shared functionality]
- **Difference:** Component A is [specific use case], Tabs is [other use case]
- **When to use:** Use Component A when [criteria], Tabs when [criteria]
- **Can they coexist:** Yes/No, with [specific guidelines]

**Component B:**
- **Similarity:** Shared [visual pattern or interaction]
- **Difference:** Component B focuses on [aspect], Tabs emphasizes [aspect]
- **Integration:** Component B can [contain/trigger] Tabs
- **Example:** [Specific ERP scenario showing both components]

**Component C:**
- **Similarity:** Both are [category of component]
- **Difference:** Component C is [scope], Tabs is [scope]
- **Alternative:** Use Component C instead of Tabs when [criteria]
- **Complementary:** Use together when [scenario]

### Component Composition Patterns

**Pattern 1: Master-Detail**
- Tabs in master list
- Detail view opened in modal/panel
- Maintains context with breadcrumb

**Pattern 2: Filter + Results**
- Tabs provides filtering options
- Results update in real-time below
- Clear filters action resets state

**Pattern 3: Wizard Flow**
- Tabs as navigation between steps
- Progress indicator shows current position
- Previous step accessible for editing

---

## 📊 Implementation Checklist

### Design Review
- [ ] Uses design tokens (no hardcoded values)
- [ ] Correct component variant selected
- [ ] Appropriate sizing for platform
- [ ] Consistent spacing and alignment
- [ ] All states designed and specified

### Accessibility Review
- [ ] ARIA attributes correct and complete
- [ ] Semantic HTML structure
- [ ] Keyboard navigation functional
- [ ] Focus indicators visible
- [ ] Screen reader announcements tested
- [ ] Contrast ratios meet WCAG AA

### Responsive Review
- [ ] Desktop: Correct sizing and spacing
- [ ] Mobile: Touch targets ≥48px
- [ ] Layouts adapt to viewport
- [ ] Content readable at all sizes

### Content Review
- [ ] Labels clear and concise
- [ ] Instructions provided where needed
- [ ] Error messages helpful
- [ ] Empty states handled

### Code Review
- [ ] Design tokens used throughout
- [ ] No inline styles or hardcoded values
- [ ] Responsive CSS implemented
- [ ] Accessibility attributes present
- [ ] Cross-browser tested

### Factory Floor Review (Mobile)
- [ ] Touch targets ≥48px for gloved hands
- [ ] High contrast for visibility
- [ ] Text size ≥16px minimum
- [ ] Adequate spacing prevents mis-taps

### Cross-Browser Testing
- [ ] Chrome: Renders correctly
- [ ] Firefox: Renders correctly
- [ ] Safari: Renders correctly
- [ ] Edge: Renders correctly
- [ ] Mobile browsers tested

---


### Extended Implementation Checklist

#### Design System Integration
- [ ] Component follows SewERP design token system
- [ ] All colors reference design tokens (no hardcoded hex)
- [ ] Typography uses defined scales and weights
- [ ] Spacing uses 4px/8px/12px/16px/24px increments
- [ ] Border radius uses 4px/8px/12px values
- [ ] Shadows use defined elevation levels

#### Visual Polish
- [ ] Transitions smooth and consistent (150-200ms)
- [ ] Hover states clearly visible
- [ ] Active/pressed states provide tactile feedback
- [ ] Loading states prevent layout shift (CLS = 0)
- [ ] Empty states are helpful and actionable
- [ ] Error states are specific and constructive

#### Responsive Design
- [ ] Mobile layout tested at 390px width
- [ ] Tablet layout tested at 768px width
- [ ] Desktop layout tested at 1440px width
- [ ] Touch targets ≥48px on mobile
- [ ] Text remains readable at all sizes (≥16px mobile)
- [ ] No horizontal scroll at any breakpoint

#### Accessibility Deep Dive
- [ ] Component operable with keyboard alone
- [ ] All interactive elements have visible focus
- [ ] Focus order is logical and predictable
- [ ] Screen reader announces all state changes
- [ ] ARIA roles and attributes correct
- [ ] Color is not the only visual differentiator
- [ ] Animations respect prefers-reduced-motion
- [ ] Tested with NVDA, JAWS, or VoiceOver

#### Content & Microcopy
- [ ] Labels are concise and clear
- [ ] Instructions provided where needed
- [ ] Error messages are specific and helpful
- [ ] Success messages confirm action taken
- [ ] Loading messages indicate what's happening
- [ ] Empty state messages suggest next action

#### Performance
- [ ] Component loads quickly (<100ms first paint)
- [ ] Interactions respond immediately (<50ms)
- [ ] Animations run at 60fps
- [ ] No memory leaks from event listeners
- [ ] Images optimized and lazy-loaded
- [ ] Minimal bundle size impact

#### Factory Floor Validation (Mobile)
- [ ] Visible under bright factory lighting
- [ ] Operable with work gloves
- [ ] No accidental taps (adequate spacing)
- [ ] Critical actions require confirmation
- [ ] Offline capability for essential features
- [ ] Minimal data usage (factory WiFi may be slow)

#### Cross-Platform Testing
- [ ] Chrome (Windows, macOS, Android)
- [ ] Firefox (Windows, macOS)
- [ ] Safari (macOS, iOS)
- [ ] Edge (Windows)
- [ ] Mobile browsers (Chrome, Safari on actual devices)

#### Documentation
- [ ] Usage examples documented
- [ ] Props/attributes documented
- [ ] States and variants documented
- [ ] Accessibility notes included
- [ ] ERP-specific examples provided

---

*Theme: Matcha Primary 🍵 Dark Mode | Framework-Agnostic Specification | Aligned with SewERP Design System v2.0 (Fluent Acrylic) | Last updated: December 2026*
