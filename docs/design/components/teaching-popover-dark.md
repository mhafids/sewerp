# Teaching Popover (Dark Mode)
> Onboarding tutorial popover with step indicator, navigation controls, and progress tracking for guided product tours - optimized for dark interfaces

## 🎯 Purpose & Usage

**What it is:** A specialized popover variant designed for onboarding and feature education in dark mode, displaying tutorial content with step progression ("Step 2 of 5"), navigation buttons (Back/Next), and optional dismiss/skip actions, anchored to specific UI elements being explained, with enhanced contrast and visibility optimizations for dark backgrounds.

**When to use:**
- Guide new users through initial product setup or critical workflows in dark-themed applications
- Introduce new features or interface changes to existing users in dark mode
- Provide contextual help for complex multi-step processes in dark interfaces
- Create interactive product tours highlighting key functionality in dark UI
- Educate users on best practices or recommended workflows in dark mode
- Onboard employees to internal ERP systems with guided tours in dark theme
- Explain specialized tools or features that require instruction in dark interfaces

**When NOT to use:**
- For general help or information → Use regular Popover or Tooltip instead
- For single-step explanations → Use regular Popover or Info Label instead
- For marketing or promotional content → Use Modal or Banner instead
- For error messages or alerts → Use Toast or Message Bar instead
- For optional tips that don't require progression → Use regular Popover instead
- When users are already familiar with the interface → Allow skipping tours

**ERP Context:**
- **Dashboard (Dark):** Welcome tour for new users highlighting key widgets and navigation in dark mode (5-7 steps)
- **Order Management (Dark):** Feature tour introducing bulk actions and filtering in dark interface (3-4 steps)
- **Floor Taskboard (Dark):** Onboarding tour for night-shift operators explaining task workflow (6-8 steps)
- **Inventory Management (Dark):** Tutorial for new stock adjustment process in dark mode (4-5 steps)
- **Quality Control (Dark):** Inspector onboarding tour covering inspection checklist flow in dark interface (5-6 steps)
- **Customer Service (Dark):** Agent training tour for ticket management interface in dark theme (7-10 steps)

## 🎨 Visual Properties

### Appearance Variants

#### Standard Tour
- **Visual description:** Dark gray background, enhanced Sakura pink accent border, prominent step indicator, navigation buttons in footer, arrow pointer to target element
- **Purpose:** Linear guided tours with clear progression through defined steps in dark mode
- **Token names:** `teaching.popover.background.dark`, `teaching.step.indicator.dark`, `teaching.navigation.buttons.dark`
- **Priority level:** High - Primary onboarding pattern for dark interfaces

#### Branching Tour
- **Visual description:** Similar to standard but footer shows multiple path options with light text ("Choose your role: Admin / User")
- **Purpose:** Adaptive tours that branch based on user choices or roles in dark mode
- **Token names:** `teaching.popover.background.dark`, `teaching.branch.options.dark`
- **Priority level:** Medium - Complex onboarding scenarios in dark interfaces

#### Tooltip-style (Minimal)
- **Visual description:** Smaller dark popover, no step indicator, single "Got it" button, brief light text
- **Purpose:** Quick feature highlights or tips within larger tours in dark mode
- **Token names:** `teaching.tooltip.background.dark`, `teaching.tooltip.button.dark`
- **Priority level:** Low - Supplementary education in dark interfaces

#### Modal-style (Full Focus)
- **Visual description:** Centered on screen with very dark backdrop, larger size, more content space, light text
- **Purpose:** Important orientation steps requiring full user attention before proceeding in dark mode
- **Token names:** `teaching.modal.background.dark`, `teaching.modal.scrim.dark`, `teaching.modal.shadow.dark`
- **Priority level:** Medium - Critical onboarding moments in dark interfaces

### Size Options

#### Small (280px max width)
- **Max width:** 280px
- **Content padding:** 16px all sides
- **Arrow size:** 10×10px
- **Typography:** Body Small (12px) for content, Body XSmall (10px) for step indicator
- **Shadow:** Enhanced 0 6px 24px rgba(0,0,0,0.6)
- **Use case:** Brief tips, single-sentence instructions, tooltip-style hints in dark mode

#### Medium (360px max width)
- **Max width:** 360px
- **Content padding:** 20px all sides
- **Arrow size:** 12×12px
- **Typography:** Body Medium (14px) for content, Body Small (12px) for step indicator
- **Shadow:** Enhanced 0 8px 32px rgba(0,0,0,0.7)
- **Use case:** Standard tour steps, default size for most dark onboarding scenarios

#### Large (480px max width)
- **Max width:** 480px
- **Content padding:** 24px all sides
- **Arrow size:** 14×14px
- **Typography:** Body Medium (14px) for content, images/videos allowed
- **Shadow:** Enhanced 0 12px 40px rgba(0,0,0,0.8)
- **Use case:** Detailed explanations, steps with screenshots, complex instructions in dark mode

#### Modal (600px max width, centered)
- **Max width:** 600px
- **Content padding:** 32px all sides
- **No arrow:** Centered on screen, not anchored to element
- **Typography:** Body Large (16px) for content
- **Shadow:** Enhanced 0 16px 48px rgba(0,0,0,0.9)
- **Use case:** Welcome screens, role selection, critical orientation steps in dark mode

### Color Tokens

| Element | Light Mode Token | Dark Mode Token | Description |
|---------|------------------|-----------------|-------------|
| Background | `teaching.popover.background` | `teaching.popover.background.dark` | Dark gray (#1F2937, gray-800) for popover container |
| Border | `teaching.popover.border` | `teaching.popover.border.dark` | Enhanced Sakura pink accent border (+10% saturation) |
| Arrow fill | `teaching.arrow.background` | `teaching.arrow.background.dark` | Matches background color (gray-800) |
| Arrow border | `teaching.arrow.border` | `teaching.arrow.border.dark` | Enhanced Sakura pink accent |
| Shadow | `teaching.shadow` | `teaching.shadow.dark` | Stronger shadow (0.6-0.9 opacity) for prominence |
| Step indicator background | `teaching.step.background` | `teaching.step.background.dark` | Enhanced Sakura pink for "2 of 5" badge |
| Step indicator text | `teaching.step.text` | `teaching.step.text.dark` | White text on pink background |
| Progress bar background | `teaching.progress.background` | `teaching.progress.background.dark` | Dark gray (#374151, gray-700) for unfilled portion |
| Progress bar fill | `teaching.progress.fill` | `teaching.progress.fill.dark` | Enhanced Sakura pink for completed portion |
| Title text | `teaching.title.text` | `teaching.title.text.dark` | Light gray (#F3F4F6, gray-100) for heading |
| Body text | `teaching.body.text` | `teaching.body.text.dark` | Medium gray (#D1D5DB, gray-300) for description |
| Primary button | `teaching.button.primary.background` | `teaching.button.primary.background.dark` | Enhanced Sakura pink for Next/Done |
| Primary button text | `teaching.button.primary.text` | `teaching.button.primary.text.dark` | White text |
| Secondary button | `teaching.button.secondary.background` | `teaching.button.secondary.background.dark` | Transparent for Back/Skip |
| Secondary button text | `teaching.button.secondary.text` | `teaching.button.secondary.text.dark` | Light gray (#9CA3AF, gray-400) text |
| Scrim/backdrop (modal) | `teaching.scrim.background` | `teaching.scrim.background.dark` | Very dark semi-transparent overlay (0.8-0.9 opacity) |
| Highlight pulse | `teaching.highlight.pulse` | `teaching.highlight.pulse.dark` | Bright Sakura pink or white glow on target element |

## 🔄 States & Behaviors

### State: Hidden (Tour Not Started)
- **Visual change:** Teaching popover not visible, tour has not been triggered
- **Trigger:** Initial state, user has not started tour or has completed/dismissed it
- **Duration:** Persistent until tour is started programmatically or by user action
- **Tokens:** N/A (popover not rendered)

### State: Appearing (Step Opening)
- **Visual change:** Dark popover fades in (opacity 0 to 1) with gentle scale (95% to 100%), arrow animates into position, target element highlights with bright pulsing glow
- **Trigger:** User starts tour or advances to next step
- **Duration:** 300ms fade and scale animation, 500ms highlight pulse
- **Tokens:** `teaching.animation.duration`, `teaching.animation.scale`, `teaching.highlight.pulse.dark`

### State: Active (Step Displayed)
- **Visual change:** Dark popover fully visible with enhanced contrast, step indicator with bright pink, navigation buttons enabled, target element highlighted with bright border or glow
- **Trigger:** Appearing animation completes
- **Duration:** Persistent until user navigates to next/previous step or dismisses tour
- **Tokens:** Dark mode background, border, shadow, highlight tokens

### State: Transitioning (Between Steps)
- **Visual change:** Current popover fades out while next popover fades in at new position, bright highlight moves from old to new target element, step counter updates
- **Trigger:** User clicks Next or Back button
- **Duration:** 250ms fade-out, 100ms pause, 300ms fade-in (650ms total)
- **Tokens:** `teaching.transition.duration`, `teaching.transition.pause`, `teaching.highlight.move.dark`

### State: Paused (User Interaction)
- **Visual change:** Dark popover remains visible but dims slightly, navigation buttons show loading or disabled state if user action is required before proceeding
- **Trigger:** Tour step requires user to complete an action (e.g., "Click the Save button to continue")
- **Duration:** Persistent until user completes required action
- **Tokens:** `teaching.paused.opacity.dark`, `teaching.button.disabled.opacity.dark`

### State: Completing (Final Step)
- **Visual change:** Next button changes to "Done" or "Finish" button with enhanced pink, step indicator shows last step ("5 of 5"), optional celebration animation
- **Trigger:** User reaches final step of tour
- **Duration:** Persistent until user clicks Done button
- **Tokens:** `teaching.completion.button.background.dark`, `teaching.completion.animation.dark`

### State: Dismissing (User Closes Tour)
- **Visual change:** Dark popover fades out quickly with scale to 90%, bright highlight on target element fades, backdrop (if modal) fades out
- **Trigger:** User clicks Skip, Dismiss (X button), or Escape key
- **Duration:** 200ms fade and scale animation
- **Tokens:** `teaching.dismiss.duration`, `teaching.dismiss.scale`

### State: Error (Tour Failure)
- **Visual change:** Dark popover shows error message in light text "Unable to load tour" with retry button, error icon displayed
- **Trigger:** Tour data fails to load or target element cannot be found
- **Duration:** Persistent until user clicks retry or dismisses
- **Tokens:** `teaching.error.text.dark`, `teaching.error.icon.dark`, `teaching.error.button.dark`

### State: Skipped (User Skips Steps)
- **Visual change:** Dark confirmation dialog appears asking "Skip remaining steps?" with Cancel and Confirm buttons in light text
- **Trigger:** User clicks Skip button during tour
- **Duration:** 200ms fade-in, persistent until user confirms or cancels
- **Tokens:** `teaching.skip.dialog.background.dark`, `teaching.skip.button.confirm.dark`

### State: Resumed (Returning to Tour)
- **Visual change:** Dark popover appears at last viewed step with "Welcome back" message in light text, Resume or Restart options
- **Trigger:** User returns to application after partially completing tour
- **Duration:** Persistent until user chooses Resume or Restart
- **Tokens:** `teaching.resume.message.background.dark`, `teaching.resume.button.dark`

### State: Spotlight (Element Highlighting)
- **Visual change:** Target element gains bright white or enhanced Sakura pink glow with pulsing animation, surrounding UI heavily dimmed (0.8 opacity)
- **Trigger:** Popover appears and highlights specific UI element being explained
- **Duration:** Persistent while step is active, 2-second pulse loop
- **Tokens:** `teaching.spotlight.border.dark`, `teaching.spotlight.glow.dark`, `teaching.spotlight.pulse.duration`

### State: Interactive (Waiting for User Action)
- **Visual change:** Dark popover shows "Try it yourself" message in light text, Next button disabled until user performs action, bright action indicator points to target
- **Trigger:** Tour step requires hands-on practice before advancing
- **Duration:** Persistent until user completes required action
- **Tokens:** `teaching.interactive.message.dark`, `teaching.interactive.indicator.dark`, `teaching.button.disabled.dark`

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
- Desktop: Title text (light gray) to dark background must achieve 4.5:1 minimum (WCAG AA)
- Desktop: Body text (medium gray) to dark background must achieve 4.5:1 minimum (WCAG AA)
- Desktop: Step indicator text (white) to enhanced Sakura pink background must achieve 4.5:1 minimum
- Mobile: Target 7:1 contrast ratio (WCAG AAA) for all text elements by lightening text colors
- Border (enhanced Sakura pink) to dark background must achieve 3:1 for visibility
- Button text to button background must achieve 4.5:1 contrast ratio
- Focus rings: Bright accent color must achieve 3:1 contrast against dark backgrounds

**Keyboard Navigation:**
- Tab: Cycles through focusable elements within popover (Skip, Back, Next buttons)
- Enter/Space: Activates focused button (advance to next step)
- Escape: Dismisses tour entirely with skip confirmation dialog
- Arrow Left/Right: Navigate between Back and Next buttons
- Numbers 1-9: Jump to specific step if tour has fewer than 10 steps (optional)
- Focus must be trapped within popover while active (cannot tab to background UI)
- Focus rings must be bright and highly visible on dark backgrounds

**Screen Reader:**
- Required ARIA attributes: `role="dialog"`, `aria-modal="true"`, `aria-label="Onboarding tour"`
- Step announcement: "Step 2 of 5: Order Filtering" announced when step appears
- Progress announcement: "40% complete" announced after each step transition
- Button labels: "Previous step", "Next step", "Skip tour", "Complete tour" clearly labeled
- Target element: Use `aria-describedby` to link popover explanation to highlighted element
- If interactive step: Announce "Try clicking the Save button to continue" with live region
- Tour start: Announce "Starting onboarding tour. 5 steps. Press Escape to exit anytime."
- Dark mode does not change screen reader behavior

**Touch Targets:**
- Desktop: All buttons minimum 36×36px height
- Mobile: All buttons minimum 44×44px height with adequate spacing
- Skip/Close button: Minimum 32×32px desktop, 44×44px mobile, positioned in top-right corner
- Back/Next buttons: Full width layout on mobile for easier thumb reach

## 🎯 Usage Rules

### Mandatory Rules

1. **Use light text on dark backgrounds:** All text must be light gray (gray-100 for primary, gray-300 for body) for sufficient contrast
2. **Enhance border and highlight colors:** Sakura pink must have +10% saturation, highlights must be bright (white or bright pink) for visibility
3. **Increase shadow and spotlight strength:** Shadows must be 2-3× stronger (0.6-0.9 opacity), spotlight dimming must be heavier (0.8 opacity)

### Best Practices

✅ **Do:**
- Keep tour to 3-7 steps maximum for feature tours, 5-10 for complete onboarding
- Use clear, concise language (1-2 sentences per step, avoid jargon)
- Highlight specific UI elements with bright glow or white outline in dark mode
- Position popover to avoid obscuring the element being explained
- Provide "Try it yourself" interactive steps for key actions
- Allow users to replay tour from help menu after dismissing
- Use celebration animation or success message on tour completion
- Save tour completion status to avoid showing same tour repeatedly
- Branch tours based on user role or feature access (admin vs user tours)
- Test tour on mobile devices to ensure popovers fit on small screens
- Use enhanced pink and bright highlights for strong visibility in dark mode

❌ **Don't:**
- Don't use the same text colors as light mode → Use light gray for all text
- Don't use the same border saturation as light mode → Increase by 10% for visibility
- Don't use subtle shadows → Increase opacity for depth perception
- Don't use subtle spotlight dimming → Increase to 0.8 opacity for strong focus
- Don't create tours longer than 10 steps → Users will skip long tours
- Don't show tours immediately on every login → Allow opt-out or "Don't show again"
- Don't block critical functionality with modal-style tours → Use anchored popovers when possible
- Don't use technical jargon or assume prior knowledge → Write for beginners
- Don't omit progress indicator → Users need to know tour length
- Don't forget mobile responsiveness → Center popovers if target is off-screen

### Decision Matrix

| Scenario | Use This Variant | Reason |
|----------|------------------|--------|
| New user first login in dark mode (5-7 key features) | Standard Tour, Medium size | Complete onboarding, linear progression |
| New feature announcement (3-4 steps, dark) | Standard Tour, Small to Medium | Brief introduction, focused education |
| Complex workflow training in dark mode (8-10 steps) | Standard Tour with interactive steps | Hands-on learning, practice required |
| Role selection at start (dark) | Branching Tour, Modal style | Determines subsequent tour path |
| Quick tooltip hint in dark mode (single tip) | Tooltip-style, Small | Brief explanation, no progression |
| Welcome screen before dark dashboard | Modal-style, Large | Critical orientation, full attention |
| Mobile app onboarding (dark) | Standard Tour, centered | Touch-friendly, simplified steps |
| Admin-only feature tour (dark) | Standard Tour with role check | Conditional display based on permissions |
| Resuming incomplete tour (dark) | Resume dialog with options | Continuity, user choice |
| Critical safety procedure training (dark) | Modal-style with confirmation | Requires full attention, cannot skip |

## 📱 Platform-Specific Adaptations

### Mobile (≤768px)
- **Size override:** Use Medium or Large sizes, center on screen if target is not fully visible
- **Touch targets:** All buttons minimum 44×44px height
- **Layout:** Stack buttons vertically (Back on top, Next on bottom) for easier thumb reach
- **Arrow:** May omit arrow on small screens if popover is centered
- **Spotlight:** Dim background very heavily (0.9 opacity) to focus attention on mobile dark mode
- **Animation:** Faster transitions (200ms) for more responsive feel
- **Swipe gestures:** Support swipe left/right to navigate between steps
- **Shadow:** Stronger shadow (opacity 0.8) for better depth perception

### Desktop (>768px)
- **Size override:** Use Small to Medium as default, Large for detailed steps
- **Hover states:** Show lighter hover effects on buttons and skip link
- **Positioning:** Precise anchoring to target elements with smart repositioning
- **Arrow:** Always present, dynamically positioned based on popover location
- **Keyboard:** Full keyboard navigation with bright focus rings
- **Spotlight:** Heavy dimming (0.8 opacity) to maintain strong contrast

### Dark Mode (Primary Documentation)
- **Background:** Dark gray (gray-800 #1F2937) instead of white
- **Border:** Enhanced Sakura pink (+10% saturation) or bright accent color for visibility
- **Text:** Light gray (gray-100 #F3F4F6) for title, medium gray (gray-300 #D1D5DB) for body
- **Step indicator:** Maintains enhanced Sakura pink background with white text
- **Buttons:** Primary button uses bright Sakura pink, secondary uses transparent with light text (gray-400)
- **Spotlight:** Use bright white or enhanced pink outline on target element instead of shadow
- **Shadow:** Stronger shadow (opacity 0.6-0.9) for depth perception on dark backgrounds
- **Scrim:** Increase opacity to 0.8-0.9 for modal-style tours
- **Highlight glow:** Bright and prominent (white or bright pink) for visibility

## 🏭 ERP-Specific Guidelines

### Dashboard (Dark) - New User Welcome Tour
- **Variant:** Standard Tour, Medium size, 5-7 steps
- **Size:** Medium (360px) width, auto height
- **Placement:** Anchored to key UI elements (navigation, widgets, notifications)
- **Quantity:** Single tour per user, runs once on first login or via help menu
- **Special notes:** Step 1: Welcome modal with dark background introducing dashboard; Step 2-5: Anchored popovers with enhanced highlights on main navigation, widget customization, notification bell, user menu; Step 6: Completion with "Explore Dashboard" button; tour state saved in user preferences; "Don't show again" option in footer; bright highlights for visibility in dark mode

### Order Management (Dark) - Bulk Actions Feature Tour
- **Variant:** Standard Tour with interactive step, Small to Medium, 3-4 steps
- **Size:** Small (280px) for simple steps, Medium (360px) for interactive step
- **Placement:** Triggered when user selects multiple orders for first time
- **Quantity:** One-time tour, dismissible
- **Special notes:** Step 1: Points to checkbox with bright glow; Step 2: Points to actions dropdown; Step 3: Interactive - "Try selecting 2 orders and clicking 'Update Status'"; Step 4: Success message in light text; enhanced shadows and highlights for dark mode; tour triggers only once per user

### Floor Taskboard (Dark) - Night Shift Operator Onboarding
- **Variant:** Standard Tour with branching, Medium to Large, 6-8 steps
- **Size:** Medium (360px) for navigation steps, Large (480px) for detailed steps
- **Placement:** Starts with modal welcome, then anchored to taskboard elements
- **Quantity:** Required tour for new night-shift operators, cannot skip (safety critical)
- **Special notes:** Optimized for dark mode visibility; Step 1: Modal welcome with role confirmation; Step 2-3: Task card anatomy with bright highlights; Step 4: Drag-and-drop workflow (interactive); Step 5-6: Task details drawer, checklist completion; Step 7: Emergency procedures with large popover; Step 8: Completion with quiz confirmation; completion tracked in operator profile

### Inventory Management (Dark) - Stock Adjustment Tutorial
- **Variant:** Standard Tour with interactive steps, Medium, 4-5 steps
- **Size:** Medium (360px) width
- **Placement:** Triggered when user clicks "Adjust Stock" for first time
- **Quantity:** One-time feature tour, can skip
- **Special notes:** Step 1: Points to "Adjust Stock" button with bright highlight; Step 2: Explains adjustment types with light text; Step 3: Interactive - "Enter adjustment reason"; Step 4: Interactive - "Submit adjustment"; Step 5: Confirmation and audit log explanation; enhanced contrast for dark mode; tour can be replayed from help menu

### Quality Control (Dark) - Inspector Checklist Flow
- **Variant:** Standard Tour with hands-on practice, Medium to Large, 5-6 steps
- **Size:** Medium (360px) for overview, Large (480px) for detailed checklist steps
- **Placement:** Launches on first inspection assignment
- **Quantity:** Required for new inspectors, skippable for experienced users transferring from other facilities
- **Special notes:** Dark mode optimized; Step 1: Inspection dashboard overview; Step 2: Opening inspection from queue; Step 3-4: Checklist interaction with bright highlights; Step 5: Notes and signature capture; Step 6: Submission and reporting; includes practice inspection with dummy data; completion required before accessing live inspections

### Customer Service (Dark) - Ticket Management Tour
- **Variant:** Branching Tour based on agent tier, Medium to Large, 7-10 steps
- **Size:** Medium (360px) standard, Large (480px) for complex features
- **Placement:** Modal role selection, then anchored popovers
- **Quantity:** Role-specific tour (Tier 1 vs Tier 2 vs Supervisor)
- **Special notes:** Step 1: Modal "Select your role" with dark background (branches tour); Tier 1: Basic ticket assignment, status updates, canned responses (7 steps); Tier 2: Adds escalation, SLA management, customer history (10 steps); Supervisor: Adds team management, analytics dashboard (12 steps); tour adapts to permissions; enhanced highlights and shadows for dark mode; can switch roles and replay tour

## 🔗 Related Components

**Often used together:**
- **Button (Dark):** Trigger to start tour ("Take Tour", "Show Me How") in help menu or feature introduction banners
- **Modal Dialog (Dark):** Welcome screen before tour begins or completion celebration after tour ends
- **Popover (Dark):** Standard popover for general help, teaching popover for guided tours
- **Tooltip (Dark):** Brief hints that don't require tour progression
- **Progress Bar (Dark):** Visual progress indicator showing tour completion percentage
- **Checkbox (Dark):** "Don't show this again" option in tour footer
- **Spotlight Overlay (Dark):** Heavy dimming layer highlighting target element during tour

**Alternatives:**
- Use **Popover (Dark)** for single-step explanations without progression
- Use **Tooltip (Dark)** for brief hover hints that don't require interaction
- Use **Info Label (Dark)** for inline help icons with static content
- Use **Modal Dialog (Dark)** for important one-time announcements without walkthrough
- Use **Video Tutorial** for complex procedures better explained visually
- Use **Help Documentation (Dark)** for comprehensive reference material
- Use **Contextual Help Panel (Dark)** for always-available help without tour structure

## 📊 Component Checklist

- [ ] Teaching popover has dark background (gray-800) with enhanced Sakura pink accent border
- [ ] All text uses light colors (gray-100 for title, gray-300 for body)
- [ ] Step indicator uses enhanced Sakura pink background with white text
- [ ] Navigation buttons present in footer (Back, Next/Done, Skip) with light text
- [ ] Skip or Dismiss (X) button always available in top-right corner with light icon
- [ ] Arrow pointer correctly positioned toward target element with enhanced pink border
- [ ] Target element highlighted with bright spotlight, glow, or white outline
- [ ] Opening animation smooth (300ms fade and scale)
- [ ] Step transitions animate smoothly (250ms fade-out, 300ms fade-in)
- [ ] Shadow is enhanced (0.6-0.9 opacity) compared to light mode
- [ ] Spotlight dimming is heavy (0.8-0.9 opacity) for strong focus
- [ ] Escape key dismisses tour with confirmation if partially complete
- [ ] Focus trapped within popover with bright focus rings visible on dark background
- [ ] Screen reader announces step number and total ("Step 2 of 5")
- [ ] Screen reader announces step title and content on each step
- [ ] Interactive steps disable Next button until action completed
- [ ] Tour state persisted across sessions (remembers last step)
- [ ] Resume dialog appears with dark styling if user returns to incomplete tour
- [ ] Completion celebration or success message on final step
- [ ] Tour completion status saved to prevent repeated display
- [ ] All buttons meet minimum touch target sizes (36px desktop, 44px mobile)
- [ ] Contrast ratios meet WCAG targets (4.5:1 for text on dark backgrounds)
- [ ] Mobile layout stacks buttons vertically for easier thumb reach
- [ ] Popover repositions if target element scrolls out of view
- [ ] Error state handles missing target elements gracefully with light text
- [ ] Dark mode tokens applied with enhanced colors and strong contrast
- [ ] Tour can be replayed from help menu after completion

---
*Teaching Popover (Dark Mode) Specification | Framework-Agnostic | v1.0*