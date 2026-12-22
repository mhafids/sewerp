# Teaching Popover
> Onboarding tutorial popover with step indicator, navigation controls, and progress tracking for guided product tours

## 🎯 Purpose & Usage

**What it is:** A specialized popover variant designed for onboarding and feature education, displaying tutorial content with step progression ("Step 2 of 5"), navigation buttons (Back/Next), and optional dismiss/skip actions, anchored to specific UI elements being explained.

**When to use:**
- Guide new users through initial product setup or critical workflows
- Introduce new features or interface changes to existing users
- Provide contextual help for complex multi-step processes
- Create interactive product tours highlighting key functionality
- Educate users on best practices or recommended workflows
- Onboard employees to internal ERP systems with guided tours
- Explain specialized tools or features that require instruction

**When NOT to use:**
- For general help or information → Use regular Popover or Tooltip instead
- For single-step explanations → Use regular Popover or Info Label instead
- For marketing or promotional content → Use Modal or Banner instead
- For error messages or alerts → Use Toast or Message Bar instead
- For optional tips that don't require progression → Use regular Popover instead
- When users are already familiar with the interface → Allow skipping tours

**ERP Context:**
- **Dashboard:** Welcome tour for new users highlighting key widgets and navigation (5-7 steps)
- **Order Management:** Feature tour introducing bulk actions and filtering (3-4 steps)
- **Floor Taskboard:** Onboarding tour for operators explaining task workflow (6-8 steps)
- **Inventory Management:** Tutorial for new stock adjustment process (4-5 steps)
- **Quality Control:** Inspector onboarding tour covering inspection checklist flow (5-6 steps)
- **Customer Service:** Agent training tour for ticket management interface (7-10 steps)

## 🎨 Visual Properties

### Appearance Variants

#### Standard Tour
- **Visual description:** White background, prominent step indicator ("2 of 5"), navigation buttons in footer, arrow pointer to target element
- **Purpose:** Linear guided tours with clear progression through defined steps
- **Token names:** `teaching.popover.background`, `teaching.step.indicator`, `teaching.navigation.buttons`
- **Priority level:** High - Primary onboarding pattern

#### Branching Tour
- **Visual description:** Similar to standard but footer shows multiple path options ("Choose your role: Admin / User")
- **Purpose:** Adaptive tours that branch based on user choices or roles
- **Token names:** `teaching.popover.background`, `teaching.branch.options`
- **Priority level:** Medium - Complex onboarding scenarios

#### Tooltip-style (Minimal)
- **Visual description:** Smaller popover, no step indicator, single "Got it" button, brief text
- **Purpose:** Quick feature highlights or tips within larger tours
- **Token names:** `teaching.tooltip.background`, `teaching.tooltip.button`
- **Priority level:** Low - Supplementary education

#### Modal-style (Full Focus)
- **Visual description:** Centered on screen with dark backdrop, larger size, more content space
- **Purpose:** Important orientation steps requiring full user attention before proceeding
- **Token names:** `teaching.modal.background`, `teaching.modal.scrim`, `teaching.modal.shadow`
- **Priority level:** Medium - Critical onboarding moments

### Size Options

#### Small (280px max width)
- **Max width:** 280px
- **Content padding:** 16px all sides
- **Arrow size:** 10×10px
- **Typography:** Body Small (12px) for content, Body XSmall (10px) for step indicator
- **Use case:** Brief tips, single-sentence instructions, tooltip-style hints

#### Medium (360px max width)
- **Max width:** 360px
- **Content padding:** 20px all sides
- **Arrow size:** 12×12px
- **Typography:** Body Medium (14px) for content, Body Small (12px) for step indicator
- **Use case:** Standard tour steps, default size for most onboarding scenarios

#### Large (480px max width)
- **Max width:** 480px
- **Content padding:** 24px all sides
- **Arrow size:** 14×14px
- **Typography:** Body Medium (14px) for content, images/videos allowed
- **Use case:** Detailed explanations, steps with screenshots, complex instructions

#### Modal (600px max width, centered)
- **Max width:** 600px
- **Content padding:** 32px all sides
- **No arrow:** Centered on screen, not anchored to element
- **Typography:** Body Large (16px) for content
- **Use case:** Welcome screens, role selection, critical orientation steps

### Color Tokens

| Element | Light Mode Token | Dark Mode Token | Description |
|---------|------------------|-----------------|-------------|
| Background | `teaching.popover.background` | `teaching.popover.background.dark` | White for popover container |
| Border | `teaching.popover.border` | `teaching.popover.border.dark` | Sakura pink accent border |
| Arrow fill | `teaching.arrow.background` | `teaching.arrow.background.dark` | Matches background color |
| Arrow border | `teaching.arrow.border` | `teaching.arrow.border.dark` | Sakura pink accent |
| Shadow | `teaching.shadow` | `teaching.shadow.dark` | Strong shadow for prominence |
| Step indicator background | `teaching.step.background` | `teaching.step.background.dark` | Sakura pink for "2 of 5" badge |
| Step indicator text | `teaching.step.text` | `teaching.step.text.dark` | White text on pink background |
| Progress bar background | `teaching.progress.background` | `teaching.progress.background.dark` | Gray-200 for unfilled portion |
| Progress bar fill | `teaching.progress.fill` | `teaching.progress.fill.dark` | Sakura pink for completed portion |
| Title text | `teaching.title.text` | `teaching.title.text.dark` | Gray-900 for heading |
| Body text | `teaching.body.text` | `teaching.body.text.dark` | Gray-700 for description |
| Primary button | `teaching.button.primary.background` | `teaching.button.primary.background.dark` | Sakura pink for Next/Done |
| Primary button text | `teaching.button.primary.text` | `teaching.button.primary.text.dark` | White text |
| Secondary button | `teaching.button.secondary.background` | `teaching.button.secondary.background.dark` | Transparent for Back/Skip |
| Secondary button text | `teaching.button.secondary.text` | `teaching.button.secondary.text.dark` | Gray-600 text |
| Scrim/backdrop (modal) | `teaching.scrim.background` | `teaching.scrim.background.dark` | Semi-transparent black overlay |
| Highlight pulse | `teaching.highlight.pulse` | `teaching.highlight.pulse.dark` | Sakura pink glow on target element |

## 🔄 States & Behaviors

### State: Hidden (Tour Not Started)
- **Visual change:** Teaching popover not visible, tour has not been triggered
- **Trigger:** Initial state, user has not started tour or has completed/dismissed it
- **Duration:** Persistent until tour is started programmatically or by user action
- **Tokens:** N/A (popover not rendered)

### State: Appearing (Step Opening)
- **Visual change:** Popover fades in (opacity 0 to 1) with gentle scale (95% to 100%), arrow animates into position, target element highlights with pulsing glow
- **Trigger:** User starts tour or advances to next step
- **Duration:** 300ms fade and scale animation, 500ms highlight pulse
- **Tokens:** `teaching.animation.duration`, `teaching.animation.scale`, `teaching.highlight.pulse`

### State: Active (Step Displayed)
- **Visual change:** Popover fully visible with step indicator, navigation buttons enabled, target element highlighted with subtle border or glow
- **Trigger:** Appearing animation completes
- **Duration:** Persistent until user navigates to next/previous step or dismisses tour
- **Tokens:** Standard background, border, shadow, highlight tokens

### State: Transitioning (Between Steps)
- **Visual change:** Current popover fades out while next popover fades in at new position, highlight moves from old to new target element, step counter updates
- **Trigger:** User clicks Next or Back button
- **Duration:** 250ms fade-out, 100ms pause, 300ms fade-in (650ms total)
- **Tokens:** `teaching.transition.duration`, `teaching.transition.pause`, `teaching.highlight.move`

### State: Paused (User Interaction)
- **Visual change:** Popover remains visible but dims slightly, navigation buttons show loading or disabled state if user action is required before proceeding
- **Trigger:** Tour step requires user to complete an action (e.g., "Click the Save button to continue")
- **Duration:** Persistent until user completes required action
- **Tokens:** `teaching.paused.opacity`, `teaching.button.disabled.opacity`

### State: Completing (Final Step)
- **Visual change:** Next button changes to "Done" or "Finish" button, step indicator shows last step ("5 of 5"), optional celebration animation (confetti, checkmark)
- **Trigger:** User reaches final step of tour
- **Duration:** Persistent until user clicks Done button
- **Tokens:** `teaching.completion.button.background`, `teaching.completion.animation`

### State: Dismissing (User Closes Tour)
- **Visual change:** Popover fades out quickly with scale to 90%, highlight on target element fades, backdrop (if modal) fades out
- **Trigger:** User clicks Skip, Dismiss (X button), or Escape key
- **Duration:** 200ms fade and scale animation
- **Tokens:** `teaching.dismiss.duration`, `teaching.dismiss.scale`

### State: Error (Tour Failure)
- **Visual change:** Popover shows error message "Unable to load tour" with retry button, error icon displayed
- **Trigger:** Tour data fails to load or target element cannot be found
- **Duration:** Persistent until user clicks retry or dismisses
- **Tokens:** `teaching.error.text`, `teaching.error.icon`, `teaching.error.button`

### State: Skipped (User Skips Steps)
- **Visual change:** Confirmation dialog appears asking "Skip remaining steps?" with Cancel and Confirm buttons
- **Trigger:** User clicks Skip button during tour
- **Duration:** 200ms fade-in, persistent until user confirms or cancels
- **Tokens:** `teaching.skip.dialog.background`, `teaching.skip.button.confirm`

### State: Resumed (Returning to Tour)
- **Visual change:** Popover appears at last viewed step with "Welcome back" message, Resume or Restart options
- **Trigger:** User returns to application after partially completing tour
- **Duration:** Persistent until user chooses Resume or Restart
- **Tokens:** `teaching.resume.message.background`, `teaching.resume.button`

### State: Spotlight (Element Highlighting)
- **Visual change:** Target element gains white outline or Sakura pink glow with pulsing animation, surrounding UI slightly dimmed
- **Trigger:** Popover appears and highlights specific UI element being explained
- **Duration:** Persistent while step is active, 2-second pulse loop
- **Tokens:** `teaching.spotlight.border`, `teaching.spotlight.glow`, `teaching.spotlight.pulse.duration`

### State: Interactive (Waiting for User Action)
- **Visual change:** Popover shows "Try it yourself" message, Next button disabled until user performs action, action indicator (hand cursor icon) points to target
- **Trigger:** Tour step requires hands-on practice before advancing
- **Duration:** Persistent until user completes required action
- **Tokens:** `teaching.interactive.message`, `teaching.interactive.indicator`, `teaching.button.disabled`

## 📐 Layout & Spacing

**Internal Spacing:**
- Header padding: 16px top/sides, 12px bottom (contains step indicator)
- Content padding: 20px (medium), 24px (large) all sides
- Footer padding: 12px top, 16px sides/bottom (contains navigation buttons)
- Step indicator margin: 8px bottom from title
- Progress bar height: 4px with 12px margin bottom
- Gap between buttons: 8px horizontal spacing
- Image/video margin: 16px top/bottom if present

**External Spacing:**
- Distance from target: 12px gap between popover and highlighted element
- Distance from viewport edge: 16px minimum clearance
- Arrow offset from edge: 16px minimum when popover is edge-constrained
- Z-index: 2000 (above standard popovers and modals)
- Spotlight overlay: Covers entire viewport at z-index 1999

**Sizing Constraints:**
- Minimum width: 240px for usability
- Maximum width: Varies by size (280px, 360px, 480px, 600px)
- Minimum height: 120px (title + minimal content + buttons)
- Maximum height: 70% of viewport height, then scrollable content
- Arrow size: 10×10px (small), 12×12px (medium), 14×14px (large)
- Button minimum height: 36px for adequate touch targets

## ♿ Accessibility Requirements

**Contrast Ratios:**
- Desktop: Title and body text to white background must achieve 4.5:1 minimum (WCAG AA)
- Desktop: Step indicator text (white) to Sakura pink background must achieve 4.5:1 minimum
- Mobile: Target 7:1 contrast ratio (WCAG AAA) for all text elements
- Border (Sakura pink) to white background must achieve 3:1 for visibility
- Button text to button background must achieve 4.5:1 contrast ratio

**Keyboard Navigation:**
- Tab: Cycles through focusable elements within popover (Skip, Back, Next buttons)
- Enter/Space: Activates focused button (advance to next step)
- Escape: Dismisses tour entirely with skip confirmation dialog
- Arrow Left/Right: Navigate between Back and Next buttons
- Numbers 1-9: Jump to specific step if tour has fewer than 10 steps (optional)
- Focus must be trapped within popover while active (cannot tab to background UI)

**Screen Reader:**
- Required ARIA attributes: `role="dialog"`, `aria-modal="true"`, `aria-label="Onboarding tour"`
- Step announcement: "Step 2 of 5: Order Filtering" announced when step appears
- Progress announcement: "40% complete" announced after each step transition
- Button labels: "Previous step", "Next step", "Skip tour", "Complete tour" clearly labeled
- Target element: Use `aria-describedby` to link popover explanation to highlighted element
- If interactive step: Announce "Try clicking the Save button to continue" with live region
- Tour start: Announce "Starting onboarding tour. 5 steps. Press Escape to exit anytime."

**Touch Targets:**
- Desktop: All buttons minimum 36×36px height
- Mobile: All buttons minimum 44×44px height with adequate spacing
- Skip/Close button: Minimum 32×32px desktop, 44×44px mobile, positioned in top-right corner
- Back/Next buttons: Full width layout on mobile for easier thumb reach

## 🎯 Usage Rules

### Mandatory Rules

1. **Always provide skip/dismiss option:** Users must be able to exit tour at any time without completing all steps
2. **Show progress indicator:** Step counter ("2 of 5") or progress bar required so users know tour length
3. **Persist tour state:** Remember user's position if they navigate away, offer to resume on return

### Best Practices

✅ **Do:**
- Keep tour to 3-7 steps maximum for feature tours, 5-10 for complete onboarding
- Use clear, concise language (1-2 sentences per step, avoid jargon)
- Highlight specific UI elements being explained with spotlight or glow
- Position popover to avoid obscuring the element being explained
- Provide "Try it yourself" interactive steps for key actions
- Allow users to replay tour from help menu after dismissing
- Use celebration animation or success message on tour completion
- Save tour completion status to avoid showing same tour repeatedly
- Branch tours based on user role or feature access (admin vs user tours)
- Test tour on mobile devices to ensure popovers fit on small screens

❌ **Don't:**
- Don't create tours longer than 10 steps → Users will skip long tours
- Don't show tours immediately on every login → Allow opt-out or "Don't show again"
- Don't block critical functionality with modal-style tours → Use anchored popovers when possible
- Don't use technical jargon or assume prior knowledge → Write for beginners
- Don't omit progress indicator → Users need to know tour length
- Don't forget mobile responsiveness → Center popovers if target is off-screen
- Don't auto-advance steps → Users need time to read and understand
- Don't nest tours or show multiple tours simultaneously → Overwhelming
- Don't omit skip button → Forcing completion frustrates experienced users

### Decision Matrix

| Scenario | Use This Variant | Reason |
|----------|------------------|--------|
| New user first login (5-7 key features) | Standard Tour, Medium size | Complete onboarding, linear progression |
| New feature announcement (3-4 steps) | Standard Tour, Small to Medium | Brief introduction, focused education |
| Complex workflow training (8-10 steps) | Standard Tour with interactive steps | Hands-on learning, practice required |
| Role selection at start | Branching Tour, Modal style | Determines subsequent tour path |
| Quick tooltip hint (single tip) | Tooltip-style, Small | Brief explanation, no progression |
| Welcome screen before dashboard | Modal-style, Large | Critical orientation, full attention |
| Mobile app onboarding | Standard Tour, centered | Touch-friendly, simplified steps |
| Admin-only feature tour | Standard Tour with role check | Conditional display based on permissions |
| Resuming incomplete tour | Resume dialog with options | Continuity, user choice |
| Critical safety procedure training | Modal-style with confirmation | Requires full attention, cannot skip |

## 📱 Platform-Specific Adaptations

### Mobile (≤768px)
- **Size override:** Use Medium or Large sizes, center on screen if target is not fully visible
- **Touch targets:** All buttons minimum 44×44px height
- **Layout:** Stack buttons vertically (Back on top, Next on bottom) for easier thumb reach
- **Arrow:** May omit arrow on small screens if popover is centered
- **Spotlight:** Dim background more heavily (0.7 opacity) to focus attention on mobile
- **Animation:** Faster transitions (200ms) for more responsive feel
- **Swipe gestures:** Support swipe left/right to navigate between steps

### Desktop (>768px)
- **Size override:** Use Small to Medium as default, Large for detailed steps
- **Hover states:** Show hover effects on buttons and skip link
- **Positioning:** Precise anchoring to target elements with smart repositioning
- **Arrow:** Always present, dynamically positioned based on popover location
- **Keyboard:** Full keyboard navigation with Tab, Arrow keys, Escape, number keys
- **Spotlight:** Subtle dimming (0.3 opacity) to maintain context of surrounding UI

### Dark Mode
- **Background:** Dark gray (gray-800) instead of white
- **Border:** Brighter Sakura pink or accent color for visibility
- **Text:** Light gray (gray-100) for title, medium gray (gray-400) for body
- **Step indicator:** Maintains Sakura pink background with white text
- **Buttons:** Primary button uses bright Sakura pink, secondary uses transparent with light text
- **Spotlight:** Use white/light outline on target element instead of shadow
- **Shadow:** Stronger shadow (opacity 0.5-0.6) for depth perception
- **Scrim:** Increase opacity to 0.8 for modal-style tours

## 🏭 ERP-Specific Guidelines

### Dashboard - New User Welcome Tour
- **Variant:** Standard Tour, Medium size, 5-7 steps
- **Size:** Medium (360px) width, auto height
- **Placement:** Anchored to key UI elements (navigation, widgets, notifications)
- **Quantity:** Single tour per user, runs once on first login or via help menu
- **Special notes:** Step 1: Welcome modal introducing dashboard; Step 2-5: Anchored popovers highlighting main navigation, widget customization, notification bell, user menu; Step 6: Completion with "Explore Dashboard" button; tour state saved in user preferences; "Don't show again" option in footer

### Order Management - Bulk Actions Feature Tour
- **Variant:** Standard Tour with interactive step, Small to Medium, 3-4 steps
- **Size:** Small (280px) for simple steps, Medium (360px) for interactive step
- **Placement:** Triggered when user selects multiple orders for first time
- **Quantity:** One-time tour, dismissible
- **Special notes:** Step 1: "Select multiple orders" (points to checkbox); Step 2: "Bulk actions menu" (points to actions dropdown); Step 3: Interactive - "Try selecting 2 orders and clicking 'Update Status'"; Step 4: Success message "Great! You can now process orders faster"; tour triggers only once per user

### Floor Taskboard - Operator Onboarding Tour
- **Variant:** Standard Tour with branching, Medium to Large, 6-8 steps
- **Size:** Medium (360px) for navigation steps, Large (480px) for detailed steps with images
- **Placement:** Starts with modal welcome, then anchored to taskboard elements
- **Quantity:** Required tour for new operators, cannot skip (safety critical)
- **Special notes:** Step 1: Modal welcome with role confirmation; Step 2-3: Task card anatomy (status, priority, assignee); Step 4: Drag-and-drop workflow (interactive); Step 5-6: Task details drawer, checklist completion; Step 7: Emergency procedures (large popover with images); Step 8: Completion with quiz confirmation; completion tracked in operator profile

### Inventory Management - Stock Adjustment Tutorial
- **Variant:** Standard Tour with interactive steps, Medium, 4-5 steps
- **Size:** Medium (360px) width
- **Placement:** Triggered when user clicks "Adjust Stock" for first time
- **Quantity:** One-time feature tour, can skip
- **Special notes:** Step 1: Points to "Adjust Stock" button; Step 2: Explains adjustment types (increase/decrease/set); Step 3: Interactive - "Enter adjustment reason"; Step 4: Interactive - "Submit adjustment"; Step 5: Confirmation and audit log explanation; tour can be replayed from help menu

### Quality Control - Inspector Checklist Flow
- **Variant:** Standard Tour with hands-on practice, Medium to Large, 5-6 steps
- **Size:** Medium (360px) for overview, Large (480px) for detailed checklist steps
- **Placement:** Launches on first inspection assignment
- **Quantity:** Required for new inspectors, skippable for experienced users transferring from other facilities
- **Special notes:** Step 1: Inspection dashboard overview; Step 2: Opening inspection from queue; Step 3-4: Checklist interaction (pass/fail, photo upload); Step 5: Notes and signature capture; Step 6: Submission and reporting; includes practice inspection with dummy data; completion required before accessing live inspections

### Customer Service - Ticket Management Tour
- **Variant:** Branching Tour based on agent tier, Medium to Large, 7-10 steps
- **Size:** Medium (360px) standard, Large (480px) for complex features
- **Placement:** Modal role selection, then anchored popovers
- **Quantity:** Role-specific tour (Tier 1 vs Tier 2 vs Supervisor)
- **Special notes:** Step 1: Modal "Select your role" (branches tour); Tier 1: Basic ticket assignment, status updates, canned responses (7 steps); Tier 2: Adds escalation, SLA management, customer history (10 steps); Supervisor: Adds team management, analytics dashboard (12 steps); tour adapts to permissions; can switch roles and replay tour

## 🔗 Related Components

**Often used together:**
- **Button:** Trigger to start tour ("Take Tour", "Show Me How") in help menu or feature introduction banners
- **Modal Dialog:** Welcome screen before tour begins or completion celebration after tour ends
- **Popover:** Standard popover for general help, teaching popover for guided tours
- **Tooltip:** Brief hints that don't require tour progression
- **Progress Bar:** Visual progress indicator showing tour completion percentage
- **Checkbox:** "Don't show this again" option in tour footer
- **Spotlight Overlay:** Dimming layer highlighting target element during tour

**Alternatives:**
- Use **Popover** for single-step explanations without progression
- Use **Tooltip** for brief hover hints that don't require interaction
- Use **Info Label** for inline help icons with static content
- Use **Modal Dialog** for important one-time announcements without walkthrough
- Use **Video Tutorial** for complex procedures better explained visually
- Use **Help Documentation** for comprehensive reference material
- Use **Contextual Help Panel** for always-available help without tour structure

## 📊 Component Checklist

- [ ] Teaching popover has white background with Sakura pink accent border
- [ ] Step indicator clearly shows current progress ("2 of 5" or progress bar)
- [ ] Navigation buttons present in footer (Back, Next/Done, Skip)
- [ ] Skip or Dismiss (X) button always available in top-right corner
- [ ] Arrow pointer correctly positioned toward target element
- [ ] Target element highlighted with spotlight, glow, or border
- [ ] Opening animation smooth (300ms fade and scale)
- [ ] Step transitions animate smoothly (250ms fade-out, 300ms fade-in)
- [ ] Escape key dismisses tour with confirmation if partially complete
- [ ] Focus trapped within popover during tour (cannot tab to background)
- [ ] Screen reader announces step number and total ("Step 2 of 5")
- [ ] Screen reader announces step title and content on each step
- [ ] Interactive steps disable Next button until action completed
- [ ] Tour state persisted across sessions (remembers last step)
- [ ] Resume dialog appears if user returns to incomplete tour
- [ ] Completion celebration or success message on final step
- [ ] Tour completion status saved to prevent repeated display
- [ ] All buttons meet minimum touch target sizes (36px desktop, 44px mobile)
- [ ] Contrast ratios meet WCAG targets (4.5:1 for text)
- [ ] Mobile layout stacks buttons vertically for easier thumb reach
- [ ] Popover repositions if target element scrolls out of view
- [ ] Error state handles missing target elements gracefully
- [ ] Dark mode tokens applied with appropriate colors and contrast
- [ ] Tour can be replayed from help menu after completion

---
*Teaching Popover Specification | Framework-Agnostic | v1.0*