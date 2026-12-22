# Color-Picker (Dark Mode)
> Interactive color selection interface with HSL/RGB sliders, hex input, and visual swatch for precise color choice optimized for low-light environments

## 🎯 Purpose & Usage

**What it is:**
A comprehensive color selection component optimized for dark mode that allows users to choose colors through multiple input methods: HSL/RGB sliders, hex code input, hue gradient selector, saturation/lightness area, and recently used color swatches. Displays live preview of selected color with contrast ratio indicators on Void background. Supports alpha channel for transparency. Returns color values in multiple formats (hex, RGB, HSL, RGBA). Commonly appears in popovers or modal dialogs. Dark mode variant uses Void backgrounds with Platinum text for reduced eye strain during extended nighttime use.

**When to use:**
- Theme customization allowing users to personalize interface colors
- Design tools requiring precise color selection
- Branding configuration for custom color schemes  
- Chart or graph customization with color coding
- Status indicator configuration with custom colors
- Report generation with user-defined color categories
- Label or tag creation with color assignment
- Dashboard widget customization
- Any scenario requiring user to select specific colors with precision
- Night shift operations requiring reduced screen brightness
- 24/7 manufacturing floor terminals with consistent dark interface

**When NOT to use:**
- Predefined color choices from limited palette (use swatch-picker)
- Simple color category selection without precision (use dropdown with color options)
- Read-only color display (use badge or color dot)
- Extremely limited color options (use radio buttons with color samples)
- When color accessibility/contrast is critical and free choice risky (use predefined accessible palette)
- Bright daylight environments where light mode provides better visibility

**ERP Context:**
Production line configuration allows managers to assign custom colors during night shift to different lines for visual dashboard identification. Status indicator customization enables teams to define color coding for order priorities on 24/7 terminals. Report builder permits users to select colors for chart series in dark interface. Label system allows warehouse staff to create colored tags during evening shifts. Dashboard personalization lets users choose accent colors for widgets in dark mode.

## 🎨 Visual Properties

### Appearance Variants

**Full Picker (Default)**
Complete color picker with all controls on Void background: hue gradient bar, saturation/lightness area, RGB/HSL sliders, hex input field, alpha slider, and preview swatch. Provides maximum control with Graphite borders. Approximately 320 pixels wide by 400 pixels tall for comfortable dark mode viewing.

**Compact Picker**
Reduced interface with hue/saturation area and hex input only. Omits individual RGB/HSL sliders. 240 pixels wide by 280 pixels tall. Useful for constrained spaces like modals or popovers in dark interface.

**Slider-Only Picker**
RGB or HSL sliders with hex input, no gradient areas. Linear interface 280 pixels wide by 200 pixels tall. Useful when precise numerical input preferred over visual selection in dark mode.

**With Alpha Channel**
Standard picker plus alpha (opacity) slider at bottom. Shows checkerboard pattern (Silver and Steel) behind preview swatch to indicate transparency. Essential for overlay colors or semi-transparent UI elements in dark themes.

### Size Options

**Small**
- Hue bar height: 12 pixels
- Saturation area: 180x150 pixels
- Slider height: 8 pixels
- Input field: 28 pixels height
- Swatch size: 32 pixels
- Use case: Popovers, tight spaces

**Medium (Default)**
- Hue bar height: 16 pixels
- Saturation area: 240x200 pixels
- Slider height: 10 pixels
- Input field: 36 pixels height
- Swatch size: 40 pixels
- Use case: Standard modals, settings panels

**Large**
- Hue bar height: 20 pixels
- Saturation area: 300x250 pixels
- Slider height: 12 pixels
- Input field: 44 pixels height
- Swatch size: 48 pixels
- Use case: Primary design tools, accessibility

### Color Tokens

| Element | Dark Mode | Light Mode Reference | Purpose |
|---------|-----------|---------------------|----------|
| Container Background | Void (#0F1114) | Pure White (#FFFFFF) | Picker container |
| Border | Graphite (#374151) 1px | Ash (#E2E8F0) 1px | Container border |
| Label Text | Platinum (#E8EAED) | Charcoal (#2C3E50) | Field labels |
| Input Background | Void (#0F1114) | Pure White (#FFFFFF) | Hex input field |
| Input Border | Graphite (#374151) | Ash (#E2E8F0) | Input border |
| Input Text | Platinum (#E8EAED) | Charcoal (#2C3E50) | Hex code text |
| Slider Track | Midnight (#141821) | Vapor (#F1F5F9) | Slider background |
| Slider Thumb | Silver (#CBD5E1) | Pure White (#FFFFFF) | Draggable handle |
| Slider Thumb Border | Platinum (#E8EAED) 2px | Charcoal (#2C3E50) 2px | Handle outline |
| Preview Swatch Border | Graphite (#374151) 2px | Ash (#E2E8F0) 2px | Current color border |
| Checkerboard Light | Silver (#CBD5E1) | Pure White (#FFFFFF) | Transparency grid |
| Checkerboard Dark | Steel (#4A5568) | Vapor (#F1F5F9) | Transparency grid |
| Focus Ring | Cyan (#22D3EE) 2px | Ocean (#0EA5E9) 2px | Keyboard focus |
| Recent Swatch Border | Graphite (#374151) 1px | Ash (#E2E8F0) 1px | Saved colors |

## 🔄 States & Behaviors

### Default State (Initial Display)
**Visual Change:** Picker displays with current color selected on Void background. Hue bar shows full rainbow spectrum from red through rainbow to red. Saturation/lightness area shows current hue with white in top-left fading to full saturation at top-right and black at bottom. RGB sliders positioned at current values. Hex input shows current color code in Platinum text. Preview swatch displays current color with Graphite border.

**Trigger:** Picker opens, initial color loaded

**Duration:** Persistent until user interacts

**Tokens Used:**
- Background: surface-primary-dark (void)
- Text: text-heading-dark (platinum)
- Border: border-default-dark (graphite)
- Input: input-default-dark (void background, graphite border)

### Hue Selection State
**Visual Change:** User drags circular handle along hue bar. Handle has Silver fill with Platinum 2 pixel border. As handle moves, saturation/lightness area updates to show selected hue. RGB sliders adjust to new hue. Hex input updates in real-time with Platinum text. Preview swatch changes immediately. Smooth 60fps updates during drag.

**Trigger:** Mouse down on hue bar, drag handle, click position on hue bar

**Duration:** Continuous during drag, instant on click

**Tokens Used:**
- Slider thumb: surface-elevated-dark (silver) with border-strong-dark (platinum 2px)
- Animation: none for performance

### Saturation/Lightness Selection State
**Visual Change:** User drags circular crosshair handle within saturation/lightness area. Handle has Silver outer ring with Platinum inner dot. Position indicates saturation (horizontal) and lightness (vertical). RGB/HSL sliders update. Hex input updates in Platinum. Preview swatch changes. Smooth real-time updates.

**Trigger:** Mouse down in saturation area, drag handle, click position

**Duration:** Continuous during drag, instant on click

**Tokens Used:**
- Handle: surface-elevated-dark (silver ring) with border-strong-dark (platinum)
- Cursor: crosshair during hover/drag

### RGB Slider Interaction State
**Visual Change:** User drags slider thumb for Red, Green, or Blue channel. Thumb is Silver circle with Platinum 2 pixel border. Slider track shows gradient from black (0) through mid-tone (128) to full color (255) on Midnight background. Other sliders adjust if maintaining color harmony. Hex input updates in Platinum. Preview swatch updates. Hue bar handle and saturation area update to match.

**Trigger:** Drag RGB slider thumb, click slider track

**Duration:** Continuous during drag, instant on click

**Tokens Used:**
- Track: slider-track-dark (midnight to full color gradient)
- Thumb: slider-thumb-dark (silver) with border-strong-dark (platinum 2px)

### Hex Input Editing State
**Visual Change:** User clicks hex input field. Field border changes to Cyan blue 2 pixel border. Cursor appears in input showing Platinum text. User types hex code (with or without # prefix). On valid input (3 or 6 hex digits), all pickers update: hue handle moves, saturation handle moves, RGB sliders adjust, preview swatch changes. Invalid input shows Coral border (softer than light mode Crimson).

**Trigger:** Focus on hex input, type valid hex code

**Duration:** Until focus leaves or Enter pressed

**Tokens Used:**
- Border: border-focus-dark (cyan 2px) when focused
- Border: border-error-dark (coral 2px) when invalid
- Text: text-primary-dark (platinum)

### Alpha Slider State (With Transparency)
**Visual Change:** Alpha slider below color controls on Void background. Track shows selected color fading from fully transparent (left) to fully opaque (right) over checkerboard pattern (Silver and Steel squares). Silver thumb with Platinum border draggable across track. Preview swatch shows selected opacity over checkerboard. RGBA values update in real-time.

**Trigger:** Drag alpha slider thumb, click alpha track

**Duration:** Continuous during drag, instant on click

**Tokens Used:**
- Track: checkerboard pattern (silver/steel) with color gradient overlay
- Thumb: slider-thumb-dark (silver) with border-strong-dark (platinum 2px)
- Checkerboard: checkerboard-light-dark (silver) and checkerboard-dark-dark (steel)

### Recent Color Selection State
**Visual Change:** Recently used colors display as small swatches (32 pixels) below main picker on Void background. 8-10 swatches shown. Each has thin Graphite border. Hover highlights swatch with Cyan blue border. Click swatch instantly updates all picker controls to that color. No animation for instant feedback.

**Trigger:** Click recent color swatch

**Duration:** Instant color application

**Tokens Used:**
- Swatch border: border-default-dark (graphite 1px)
- Hover border: border-focus-dark (cyan 2px)
- Swatches: saved user colors

### Preview Swatch State
**Visual Change:** Large preview swatch (40 pixels default) displays currently selected color on Void background. Has 2 pixel Graphite border. If alpha enabled, shows checkerboard pattern (Silver and Steel) behind semi-transparent color. Updates in real-time as user adjusts any control. Provides clear feedback of final color choice in dark mode.

**Trigger:** Any color adjustment (hue, saturation, RGB, hex, alpha)

**Duration:** Continuous real-time updates

**Tokens Used:**
- Border: border-default-dark (graphite 2px)
- Checkerboard: checkerboard-light-dark (silver) and checkerboard-dark-dark (steel) if alpha enabled
- Fill: user-selected color

### Focus State (Keyboard Navigation)
**Visual Change:** Focused element (slider, input, swatch) shows 2 pixel Cyan blue focus ring highly visible against dark background. Tab moves between interactive elements. Arrow keys adjust sliders incrementally (±1 for RGB, ±1° for hue). Space activates/deactivates focused element.

**Trigger:** Keyboard Tab, Arrow keys, Space

**Duration:** Persistent on focused element until focus moves

**Tokens Used:**
- Focus ring: border-focus-dark (cyan 2px)

## 📐 Layout & Spacing

**Internal Structure (Full Picker):**
- Container padding: 16 pixels all sides
- Hue bar: full width minus padding, 16 pixels height, 12 pixels margin bottom
- Saturation area: full width, 200 pixels height, 16 pixels margin bottom
- RGB sliders: stacked vertically, 8 pixels gap between, 16 pixels margin bottom
- Hex input: full width, 36 pixels height, 12 pixels margin bottom
- Alpha slider: full width (if enabled), 10 pixels height, 12 pixels margin bottom
- Preview swatch: 40 pixels square, 16 pixels margin bottom
- Recent colors: 32 pixels swatches, 8 pixels gap, wrap to multiple rows

**External Spacing:**
- Margin: typically 0 (appears in popover or modal)
- Popover offset: 8 pixels from trigger element
- Modal centering: centered in viewport

**Sizing Constraints:**
- Minimum width: 240 pixels (compact variant)
- Default width: 320 pixels (full picker)
- Maximum width: 400 pixels (large variant)
- Height: variable based on controls enabled (280-450 pixels)
- Hue bar minimum width: 200 pixels
- Saturation area minimum: 180x150 pixels

**Responsive Behavior:**
- Desktop (1024px+): Full picker, medium size
- Tablet (768-1023px): Full or compact picker based on context
- Mobile (<768px): Full-screen modal with large size controls

## ♿ Accessibility Requirements

**Contrast Standards:**
- Label text: Platinum on Void = 12.8:1 exceeds 7:1 target for dark mode
- Input text: Platinum on Void = 12.8:1 exceeds requirements
- Slider thumb border: Platinum 2px on silver thumb = 7.4:1
- Focus ring: Cyan on Void = 7.6:1 exceeds 3:1 minimum for UI components
- Recent swatch borders: Graphite on Void = 4.1:1 meets 3:1 minimum

**Keyboard Navigation:**
- **Tab:** Moves between interactive elements (hue, saturation, sliders, input, swatches)
- **Shift+Tab:** Reverse tab order
- **Arrow Keys:** Adjust focused slider (±1 RGB, ±1° hue, ±0.01 saturation/lightness)
- **Arrow Keys on Saturation:** Move crosshair in 2D area
- **Enter:** Applies color and closes picker (if in popover)
- **Escape:** Cancels selection and closes picker
- **Space:** Activates focused recent color swatch
- **Home/End:** Jump to slider min/max values

**Screen Reader Support:**
- **Role:** Use role="dialog" or role="group" with aria-label="Color picker"
- **Labels:** All sliders have aria-label ("Hue", "Red", "Green", "Blue", "Alpha")
- **Value:** Announce current values ("Hue 180 degrees", "Red 128")
- **Hex Input:** Labeled "Hex color code" with aria-describedby for format
- **Preview:** Announce "Selected color [hex code] [RGB values]"
- **Recent Colors:** Each swatch labeled with its color value
- **Live Updates:** Use aria-live="polite" for color value announcements
- **Dark Mode:** Screen reader does not announce color scheme, behavior identical

**Touch Target Standards:**
- Desktop: 32 pixels minimum for slider thumbs and swatches
- Mobile: 48 pixels minimum for all interactive elements
- Slider tracks: at least 44 pixels tap area height
- Hue bar: at least 44 pixels tap area on mobile
- Input fields: 44 pixels height minimum on mobile

## 🎯 Usage Rules

### Mandatory Rules

1. **Always provide hex input** as backup for users who know exact color codes
2. **Show preview swatch** displaying current selection prominently
3. **Update all controls synchronously** when any single control changes
4. **Validate hex input** and show error state for invalid codes
5. **Include contrast ratio indicator** when color used for text (WCAG AA/AAA)
6. **Store recently used colors** (8-10 swatches) for quick reselection
7. **Support alpha channel** when transparency needed (overlays, backgrounds)
8. **Provide keyboard navigation** for all picker interactions
9. **Ensure 7:1 contrast** in dark mode for extended viewing comfort
10. **Test with reduced brightness** to verify readability in actual dark environments

### Best Practices

**Do:**
- Display both RGB and hex values for user reference
- Show contrast ratio when color used against specific background
- Include eyedropper tool for sampling colors from screen (if browser supports)
- Persist recent colors in local storage across sessions
- Provide "Reset to default" option when applicable
- Label sliders clearly in Platinum text ("Red", "Green", "Blue" or "Hue", "Saturation", "Lightness")
- Update preview in real-time during dragging (60fps)
- Support common keyboard shortcuts (Tab, Arrow keys, Enter, Escape)
- Include suggested accessible color alternatives when selection fails contrast
- Display color name or closest CSS color name when possible
- Use Cyan for focus states for high visibility
- Test on actual terminals/displays used in production environment

**Don't:**
- Don't allow selection of colors failing critical contrast requirements without warning
- Don't update too slowly during drag (causes laggy feel)
- Don't omit hex input (power users need it)
- Don't show picker without preview swatch
- Don't forget alpha channel for semi-transparent use cases
- Don't make slider thumbs too small to grab (minimum 32 pixels touch area)
- Don't hide recent colors (valuable for consistency)
- Don't use color picker for limited preset palette (use swatch-picker)
- Don't use pure white backgrounds in dark mode (causes eye strain)
- Don't use harsh bright colors for borders or controls

### Decision Matrix

| Scenario | Use Color-Picker (Dark) | Use Alternative | Reason |
|----------|-------------------------|-----------------|--------|
| Night shift operations | ✓ | - | Reduces eye strain |
| Theme customization | ✓ | - | Needs precise control |
| Chart series colors | ✓ | - | Custom color choice |
| Predefined palette (10 colors) | - | Swatch-picker (dark) | Limited options |
| Status color (5 options) | - | Dropdown (dark) | Few choices |
| Brand color selection | ✓ | - | Exact color needed |
| Bright outdoor use | - | Light mode picker | Dark mode reduces visibility |
| 24/7 manufacturing floor | ✓ | - | Comfortable for all shifts |
| Design tool | ✓ | - | Professional precision required |
| Dashboard accent color | ✓ | - | User personalization |

## 📱 Platform-Specific Adaptations

### Desktop (1024px and above)
- Use full picker with all controls (hue, saturation, RGB/HSL sliders)
- Medium size (320px wide, 400px tall)
- Display in popover attached to trigger button
- Mouse drag for smooth color selection
- Hover states on all interactive elements
- Eyedropper tool if browser supports (Chrome, Edge)
- Increase contrast slightly for older monitors with poor black levels

### Tablet (768px - 1023px)
- Full or compact picker based on available space
- Medium size
- Display in modal or popover
- Touch-optimized slider thumbs (larger drag areas)
- Consider reducing to compact variant in tight spaces
- Dark mode particularly effective on OLED tablets for battery savings

### Mobile (<768px)
- Full-screen modal with large controls
- Large size (larger sliders, bigger input, 48px swatches)
- Hue bar and saturation area expand to full width
- 48 pixels minimum touch targets for all controls
- Native color picker integration where available (iOS/Android)
- Simplified to compact variant if full-screen not feasible
- Dark mode reduces battery consumption on OLED/AMOLED screens

### Light Mode Fallback
- Provide system preference detection for auto dark/light switching
- Allow manual override in user settings
- Maintain identical layout and spacing in both modes
- Ensure all interactive states have equivalent contrast in both modes
- Test transitions between modes for smooth color shifts
- Gradient displays remain accurate in both modes

## 🏭 ERP-Specific Guidelines

### Production Line Color Assignment (Night Shift)
**Context:** Production manager configures dashboard during evening shift to assign unique colors to 8 production lines for visual identification. Each line needs distinct color for at-a-glance status monitoring. Colors appear in charts, status indicators, and dashboard widgets. Dark mode reduces eye fatigue during extended use.

**Variant:** Full picker with RGB sliders and recent colors on Void background

**Configuration:**
- Alpha channel: disabled (solid colors only)
- Recent colors: shows last 8 line colors assigned with Graphite borders
- Contrast indicator: enabled (ensures visibility against Void dashboard background)
- Suggested colors: distinct hues (0°, 45°, 90°, 135°, 180°, 225°, 270°, 315°)

**Usage:**
- Trigger: Click "Edit Color" button next to line name in settings
- Display: Popover below button, 320px width, Void background
- Preview: Shows color in context of line status widget with dark theme
- Validation: Warns if chosen color too similar to existing line color
- Save: Updates all dashboard widgets immediately

**Placement:** Production settings modal, popover from color button

### Status Indicator Customization (24/7 Terminals)
**Context:** Operations team customizes status colors on 24/7 terminals for order priorities (Low, Medium, High, Urgent). Colors applied to badges throughout system. Must meet WCAG AA contrast for white text in dark mode.

**Variant:** Full picker with contrast ratio indicator

**Configuration:**
- Alpha channel: disabled
- Contrast checker: enabled, shows ratio for white text on selected color
- Minimum contrast: 4.5:1 required, warning shown if below
- Suggested colors: Pre-validated accessible colors (Mint, Amber, Coral, Cyan)
- Recent colors: Last 4 status colors used

**Usage:**
- Trigger: Click status badge preview in settings
- Display: Modal, 320px width, centered, Void background
- Preview: Live badge preview with white "HIGH" text on selected color
- Validation: Blocks save if contrast below 4.5:1 or offers auto-adjusted alternative
- Reset: Option to restore default status colors

**Placement:** System settings, status configuration section

### Chart Series Color Selection (Dark Interface)
**Context:** Report builder allows users to customize colors for chart series in dark interface representing product categories, regions, or time periods. 5-8 series colors needed. Colors should be visually distinct and work well on dark backgrounds.

**Variant:** Full picker with RGB sliders on Void background

**Configuration:**
- Alpha channel: optional (for overlapping area charts)
- Recent colors: Last 10 chart colors used with Graphite borders
- Suggested palette: Distinct colors optimized for dark mode (Cyan, Mint, Amber, Coral, Plum, Teal)
- Color harmony: Shows complementary/analogous color suggestions

**Usage:**
- Trigger: Click series color swatch in chart settings
- Display: Popover below swatch, 320px width, Void background
- Preview: Updates chart series in real-time preview on dark background
- Distinctness check: Warns if color too similar to other series
- Apply: Updates report immediately

**Placement:** Report builder interface, chart configuration panel

### Label Creation with Colors (Evening Shift)
**Context:** Warehouse creates colored labels during evening shift for inventory classification (Fragile, Perishable, Hazardous, etc.). Labels printed on physical tags and displayed in system. Need high saturation colors for visibility in both physical and digital formats.

**Variant:** Compact picker with saturation area and hex input on Void background

**Configuration:**
- Alpha channel: disabled
- Suggested saturation: Minimum 60% for print visibility
- Recent colors: Last 12 label colors created with Graphite borders
- Color library: Option to save label colors to shared palette

**Usage:**
- Trigger: Click "Choose Color" in label creation form
- Display: Modal, 280px width, centered, Void background
- Preview: Shows label as it will appear printed and on-screen in dark mode
- Validation: Warns if saturation too low for print
- Save: Adds color to label definition

**Placement:** Inventory management, label creation modal

### Dashboard Widget Accent Color (Dark Theme)
**Context:** Users personalize dashboard during night shifts by selecting accent color for widget borders, icons, and highlights in dark theme. Single color applied across multiple widget instances. Should complement overall dark theme.

**Variant:** Full picker with HSL sliders on Void background

**Configuration:**
- Alpha channel: disabled
- Recent colors: User's last 8 accent color choices with Graphite borders
- Theme integration: Shows how color works with dark theme specifically
- Reset option: Restore default Cyan accent for dark mode

**Usage:**
- Trigger: Click "Customize Colors" in dashboard settings
- Display: Popover from settings button, 320px width, Void background
- Preview: Live preview of accent color on actual dark theme widgets
- Persistence: Saves to user preferences
- Apply: Updates all dashboard widgets instantly

**Placement:** Dashboard settings panel, appearance section

## 🔗 Related Components

**Often Used Together:**
- **Swatch-picker (dark):** Alternative for predefined color palettes
- **Button (dark):** Trigger that opens color picker popover
- **Input (dark):** Hex code text input within picker
- **Slider (dark):** RGB/HSL channel controls
- **Popover (dark):** Container for picker when triggered from button
- **Modal (dark):** Full-screen container on mobile
- **Badge (dark):** Preview of color choice in context
- **Tooltip (dark):** Shows color values on hover

**Alternative Components:**
- **Swatch-picker (dark):** When limited predefined palette sufficient
- **Dropdown with color options (dark):** For 3-5 preset colors
- **Radio buttons with color samples (dark):** For 2-4 simple color choices
- **Native input type="color":** Browser-native picker (limited customization)
- **Color-picker (light):** For bright environments or daytime operations

**Container Components:**
- **Popover (dark):** Standard container for picker from button trigger
- **Modal (dark):** Full-screen container on mobile or primary color choice
- **Card (dark):** Settings panel containing color customization
- **Form (dark):** Color selection as part of larger configuration

## 📊 Implementation Checklist

**Core Functionality:**
- [ ] Hue gradient bar with draggable Silver handle (Platinum border)
- [ ] Saturation/lightness 2D area with crosshair handle
- [ ] RGB sliders with labeled channels in Platinum text
- [ ] Hex input with validation and error states (Coral for errors)
- [ ] Preview swatch showing current color with Graphite border
- [ ] Real-time synchronization of all controls
- [ ] Recent colors display (8-10 swatches with Graphite borders)

**Color Formats:**
- [ ] Outputs hex format (#RRGGBB)
- [ ] Outputs RGB format (rgb(r, g, b))
- [ ] Outputs HSL format (hsl(h, s%, l%))
- [ ] Outputs RGBA format with alpha if enabled
- [ ] Accepts input in all supported formats
- [ ] Converts between formats accurately

**Alpha Channel (if enabled):**
- [ ] Alpha slider with opacity gradient
- [ ] Checkerboard pattern (Silver and Steel) behind preview
- [ ] RGBA output format
- [ ] Transparency visualization

**Interactive States:**
- [ ] Smooth dragging on all sliders and areas (60fps)
- [ ] Hover states on interactive elements
- [ ] Focus states with Cyan 2px ring (high visibility)
- [ ] Pressed/active states during drag
- [ ] Invalid hex input shows Coral border (not Crimson)
- [ ] Recent color hover highlights with Cyan border

**Accessibility:**
- [ ] All labels have clear Platinum text ("Hue", "Red", "Hex code")
- [ ] Keyboard navigation with Tab/Arrow keys
- [ ] Focus indicators visible (2px Cyan ring)
- [ ] Screen reader announces color values
- [ ] Touch targets meet 48px minimum on mobile
- [ ] ARIA labels on all interactive elements
- [ ] Contrast ratio indicator (when applicable)

**Visual Design:**
- [ ] Container has Void background and Graphite border
- [ ] Sliders have Midnight tracks and Silver thumbs
- [ ] Thumb borders are Platinum 2px
- [ ] Preview swatch has 2px Graphite border
- [ ] Recent swatches have 1px Graphite borders
- [ ] Checkerboard uses Silver and Steel
- [ ] Text uses Platinum instead of Charcoal

**Dark Mode Specific:**
- [ ] Avoids pure white backgrounds and text
- [ ] Background uses Void (#0F1114) not pure black
- [ ] Borders use Graphite for subtle separation
- [ ] Slider thumbs use Silver instead of White
- [ ] Focus rings use Cyan for high visibility
- [ ] Error states use Coral instead of Crimson
- [ ] Gradient displays remain color-accurate
- [ ] Tested on actual display hardware used in production

**Validation:**
- [ ] Hex input validates format (3 or 6 hex digits)
- [ ] Invalid input shows error state
- [ ] Contrast ratio calculated for text colors
- [ ] Warns when contrast below WCAG requirements
- [ ] Suggests accessible alternatives

**Responsive Behavior:**
- [ ] Desktop: Full picker, 320px width, popover display
- [ ] Tablet: Full or compact based on space
- [ ] Mobile: Full-screen modal, large controls, 48px targets
- [ ] Dark mode maintains readability across all breakpoints

**ERP-Specific:**
- [ ] Production line assignment: distinct colors suggested for dark backgrounds
- [ ] Status indicators: contrast validation enforced for dark mode
- [ ] Chart series: color distinctness checking against dark backgrounds
- [ ] Label creation: minimum saturation validation
- [ ] Dashboard accent: dark theme integration preview
- [ ] Recent colors persist across sessions
- [ ] Integration with dark theme system
- [ ] Night shift use cases tested in actual low-light conditions

**Performance:**
- [ ] 60fps updates during drag operations
- [ ] Debounced updates for external state (if needed)
- [ ] Efficient gradient rendering
- [ ] No layout thrashing during updates
- [ ] Recent colors stored in local storage
- [ ] Dark mode colors don't impact rendering performance

---
*Color-Picker Component Specification (Dark Mode) | Framework-Agnostic | v1.0*