# Color-Picker
> Interactive color selection interface with HSL/RGB sliders, hex input, and visual swatch for precise color choice

## 🎯 Purpose & Usage

**What it is:**
A comprehensive color selection component that allows users to choose colors through multiple input methods: HSL/RGB sliders, hex code input, hue gradient selector, saturation/lightness area, and recently used color swatches. Displays live preview of selected color with contrast ratio indicators. Supports alpha channel for transparency. Returns color values in multiple formats (hex, RGB, HSL, RGBA). Commonly appears in popovers or modal dialogs.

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

**When NOT to use:**
- Predefined color choices from limited palette (use swatch-picker)
- Simple color category selection without precision (use dropdown with color options)
- Read-only color display (use badge or color dot)
- Extremely limited color options (use radio buttons with color samples)
- When color accessibility/contrast is critical and free choice risky (use predefined accessible palette)

**ERP Context:**
Production line configuration allows managers to assign custom colors to different lines for visual dashboard identification. Status indicator customization enables teams to define color coding for order priorities or quality levels. Report builder permits users to select colors for chart series representing different product categories. Label system allows warehouse staff to create colored tags for inventory classification. Dashboard personalization lets users choose accent colors for widgets and alerts.

## 🎨 Visual Properties

### Appearance Variants

**Full Picker (Default)**
Complete color picker with all controls: hue gradient bar, saturation/lightness area, RGB/HSL sliders, hex input field, alpha slider, and preview swatch. Provides maximum control. Approximately 320 pixels wide by 400 pixels tall. Pure White background with Ash borders.

**Compact Picker**
Reduced interface with hue/saturation area and hex input only. Omits individual RGB/HSL sliders. 240 pixels wide by 280 pixels tall. Useful for constrained spaces like modals or popovers.

**Slider-Only Picker**
RGB or HSL sliders with hex input, no gradient areas. Linear interface 280 pixels wide by 200 pixels tall. Useful when precise numerical input preferred over visual selection.

**With Alpha Channel**
Standard picker plus alpha (opacity) slider at bottom. Shows checkerboard pattern behind preview swatch to indicate transparency. Essential for overlay colors or semi-transparent UI elements.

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

| Element | Light Mode | Dark Mode | Purpose |
|---------|-----------|-----------|----------|
| Container Background | Pure White (#FFFFFF) | Void (#0F1114) | Picker container |
| Border | Ash (#E2E8F0) 1px | Graphite (#374151) 1px | Container border |
| Label Text | Charcoal (#2C3E50) | Platinum (#E8EAED) | Field labels |
| Input Background | Pure White (#FFFFFF) | Void (#0F1114) | Hex input field |
| Input Border | Ash (#E2E8F0) | Graphite (#374151) | Input border |
| Input Text | Charcoal (#2C3E50) | Platinum (#E8EAED) | Hex code text |
| Slider Track | Vapor (#F1F5F9) | Midnight (#141821) | Slider background |
| Slider Thumb | Pure White (#FFFFFF) | Silver (#CBD5E1) | Draggable handle |
| Slider Thumb Border | Charcoal (#2C3E50) 2px | Platinum (#E8EAED) 2px | Handle outline |
| Preview Swatch Border | Ash (#E2E8F0) 2px | Graphite (#374151) 2px | Current color border |
| Checkerboard Light | Pure White (#FFFFFF) | Silver (#CBD5E1) | Transparency grid |
| Checkerboard Dark | Vapor (#F1F5F9) | Steel (#4A5568) | Transparency grid |
| Focus Ring | Ocean (#0EA5E9) 2px | Cyan (#22D3EE) 2px | Keyboard focus |
| Recent Swatch Border | Ash (#E2E8F0) 1px | Graphite (#374151) 1px | Saved colors |

## 🔄 States & Behaviors

### Default State (Initial Display)
**Visual Change:** Picker displays with current color selected. Hue bar shows full rainbow spectrum from red through rainbow to red. Saturation/lightness area shows current hue with white in top-left fading to full saturation at top-right and black at bottom. RGB sliders positioned at current values. Hex input shows current color code. Preview swatch displays current color with border.

**Trigger:** Picker opens, initial color loaded

**Duration:** Persistent until user interacts

**Tokens Used:**
- Background: surface-primary (white)
- Text: text-heading (charcoal)
- Border: border-default (ash)
- Input: input-default (white background, ash border)

### Hue Selection State
**Visual Change:** User drags circular handle along hue bar. Handle has white fill with Charcoal 2 pixel border. As handle moves, saturation/lightness area updates to show selected hue. RGB sliders adjust to new hue. Hex input updates in real-time. Preview swatch changes immediately. Smooth 60fps updates during drag.

**Trigger:** Mouse down on hue bar, drag handle, click position on hue bar

**Duration:** Continuous during drag, instant on click

**Tokens Used:**
- Slider thumb: surface-elevated (white) with border-strong (charcoal 2px)
- Animation: none for performance

### Saturation/Lightness Selection State
**Visual Change:** User drags circular crosshair handle within saturation/lightness area. Handle has white outer ring with Charcoal inner dot. Position indicates saturation (horizontal) and lightness (vertical). RGB/HSL sliders update. Hex input updates. Preview swatch changes. Smooth real-time updates.

**Trigger:** Mouse down in saturation area, drag handle, click position

**Duration:** Continuous during drag, instant on click

**Tokens Used:**
- Handle: surface-elevated (white ring) with border-strong (charcoal)
- Cursor: crosshair during hover/drag

### RGB Slider Interaction State
**Visual Change:** User drags slider thumb for Red, Green, or Blue channel. Thumb is white circle with Charcoal 2 pixel border. Slider track shows gradient from black (0) through mid-tone (128) to full color (255). Other sliders adjust if maintaining color harmony. Hex input updates. Preview swatch updates. Hue bar handle and saturation area update to match.

**Trigger:** Drag RGB slider thumb, click slider track

**Duration:** Continuous during drag, instant on click

**Tokens Used:**
- Track: slider-track (vapor to full color gradient)
- Thumb: slider-thumb (white) with border-strong (charcoal 2px)

### Hex Input Editing State
**Visual Change:** User clicks hex input field. Field border changes to Ocean blue 2 pixel border. Cursor appears in input. User types hex code (with or without # prefix). On valid input (3 or 6 hex digits), all pickers update: hue handle moves, saturation handle moves, RGB sliders adjust, preview swatch changes. Invalid input shows Crimson border.

**Trigger:** Focus on hex input, type valid hex code

**Duration:** Until focus leaves or Enter pressed

**Tokens Used:**
- Border: border-focus (ocean 2px) when focused
- Border: border-error (crimson 2px) when invalid
- Text: text-primary (charcoal)

### Alpha Slider State (With Transparency)
**Visual Change:** Alpha slider below color controls. Track shows selected color fading from fully transparent (left) to fully opaque (right) over checkerboard pattern. White thumb with Charcoal border draggable across track. Preview swatch shows selected opacity over checkerboard. RGBA values update in real-time.

**Trigger:** Drag alpha slider thumb, click alpha track

**Duration:** Continuous during drag, instant on click

**Tokens Used:**
- Track: checkerboard pattern with color gradient overlay
- Thumb: slider-thumb (white) with border-strong (charcoal 2px)
- Checkerboard: checkerboard-light (white) and checkerboard-dark (vapor)

### Recent Color Selection State
**Visual Change:** Recently used colors display as small swatches (32 pixels) below main picker. 8-10 swatches shown. Each has thin Ash border. Hover highlights swatch with Ocean blue border. Click swatch instantly updates all picker controls to that color. No animation for instant feedback.

**Trigger:** Click recent color swatch

**Duration:** Instant color application

**Tokens Used:**
- Swatch border: border-default (ash 1px)
- Hover border: border-focus (ocean 2px)
- Swatches: saved user colors

### Preview Swatch State
**Visual Change:** Large preview swatch (40 pixels default) displays currently selected color. Has 2 pixel Ash border. If alpha enabled, shows checkerboard pattern behind semi-transparent color. Updates in real-time as user adjusts any control. Provides clear feedback of final color choice.

**Trigger:** Any color adjustment (hue, saturation, RGB, hex, alpha)

**Duration:** Continuous real-time updates

**Tokens Used:**
- Border: border-default (ash 2px)
- Checkerboard: checkerboard-light and checkerboard-dark (if alpha enabled)
- Fill: user-selected color

### Focus State (Keyboard Navigation)
**Visual Change:** Focused element (slider, input, swatch) shows 2 pixel Ocean blue focus ring. Tab moves between interactive elements. Arrow keys adjust sliders incrementally (±1 for RGB, ±1° for hue). Space activates/deactivates focused element.

**Trigger:** Keyboard Tab, Arrow keys, Space

**Duration:** Persistent on focused element until focus moves

**Tokens Used:**
- Focus ring: border-focus (ocean 2px)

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
- Label text: Charcoal on White = 11.5:1 exceeds 4.5:1
- Input text: Charcoal on White = 11.5:1 exceeds 4.5:1
- Slider thumb border: Charcoal 2px on white thumb = 11.5:1
- Focus ring: Ocean on White = 4.9:1 meets 3:1 minimum for UI components
- Recent swatch borders: Ash on White = 3.4:1 meets 3:1 minimum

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

### Best Practices

**Do:**
- Display both RGB and hex values for user reference
- Show contrast ratio when color used against specific background
- Include eyedropper tool for sampling colors from screen (if browser supports)
- Persist recent colors in local storage across sessions
- Provide "Reset to default" option when applicable
- Label sliders clearly ("Red", "Green", "Blue" or "Hue", "Saturation", "Lightness")
- Update preview in real-time during dragging (60fps)
- Support common keyboard shortcuts (Tab, Arrow keys, Enter, Escape)
- Include suggested accessible color alternatives when selection fails contrast
- Display color name or closest CSS color name when possible

**Don't:**
- Don't allow selection of colors failing critical contrast requirements without warning
- Don't update too slowly during drag (causes laggy feel)
- Don't omit hex input (power users need it)
- Don't show picker without preview swatch
- Don't forget alpha channel for semi-transparent use cases
- Don't make slider thumbs too small to grab (minimum 32 pixels touch area)
- Don't hide recent colors (valuable for consistency)
- Don't use color picker for limited preset palette (use swatch-picker)

### Decision Matrix

| Scenario | Use Color-Picker | Use Alternative | Reason |
|----------|------------------|-----------------|--------|
| Theme customization | ✓ | - | Needs precise control |
| Chart series colors | ✓ | - | Custom color choice |
| Predefined palette (10 colors) | - | Swatch-picker | Limited options |
| Status color (5 options) | - | Dropdown | Few choices |
| Brand color selection | ✓ | - | Exact color needed |
| Label/tag creation | ✓ or Swatch | - | Depends on preset availability |
| Design tool | ✓ | - | Professional precision required |
| Accessibility-critical text | - | Accessible swatch-picker | Must ensure contrast |
| Dashboard accent color | ✓ | - | User personalization |
| Read-only color display | - | Badge | No selection needed |

## 📱 Platform-Specific Adaptations

### Desktop (1024px and above)
- Use full picker with all controls (hue, saturation, RGB/HSL sliders)
- Medium size (320px wide, 400px tall)
- Display in popover attached to trigger button
- Mouse drag for smooth color selection
- Hover states on all interactive elements
- Eyedropper tool if browser supports (Chrome, Edge)

### Tablet (768px - 1023px)
- Full or compact picker based on available space
- Medium size
- Display in modal or popover
- Touch-optimized slider thumbs (larger drag areas)
- Consider reducing to compact variant in tight spaces

### Mobile (<768px)
- Full-screen modal with large controls
- Large size (larger sliders, bigger input, 48px swatches)
- Hue bar and saturation area expand to full width
- 48 pixels minimum touch targets for all controls
- Native color picker integration where available (iOS/Android)
- Simplified to compact variant if full-screen not feasible

### Dark Mode Adaptations
- Container background changes to Void
- Borders use Graphite instead of Ash
- Label text uses Platinum instead of Charcoal
- Input backgrounds use Void with Graphite borders
- Slider tracks use Midnight instead of Vapor
- Slider thumbs use Silver instead of White
- Thumb borders use Platinum instead of Charcoal
- Focus rings use Cyan instead of Ocean
- Checkerboard uses Silver and Steel instead of White and Vapor
- Maintain color accuracy in gradient displays
- Preview swatch maintains selected color faithfully

## 🏭 ERP-Specific Guidelines

### Production Line Color Assignment
**Context:** Production manager configures dashboard to assign unique colors to 8 production lines for visual identification. Each line needs distinct color for at-a-glance status monitoring. Colors appear in charts, status indicators, and dashboard widgets.

**Variant:** Full picker with RGB sliders and recent colors

**Configuration:**
- Alpha channel: disabled (solid colors only)
- Recent colors: shows last 8 line colors assigned
- Contrast indicator: enabled (ensures visibility against white dashboard background)
- Suggested colors: distinct hues (0°, 45°, 90°, 135°, 180°, 225°, 270°, 315°)

**Usage:**
- Trigger: Click "Edit Color" button next to line name in settings
- Display: Popover below button, 320px width
- Preview: Shows color in context of line status widget
- Validation: Warns if chosen color too similar to existing line color
- Save: Updates all dashboard widgets immediately

**Placement:** Production settings modal, popover from color button

### Status Indicator Customization
**Context:** Operations team customizes status colors for order priorities (Low, Medium, High, Urgent). Colors applied to badges throughout system. Must meet WCAG AA contrast for white text.

**Variant:** Full picker with contrast ratio indicator

**Configuration:**
- Alpha channel: disabled
- Contrast checker: enabled, shows ratio for white text on selected color
- Minimum contrast: 4.5:1 required, warning shown if below
- Suggested colors: Pre-validated accessible colors (Matcha, Amber, Crimson, Ocean)
- Recent colors: Last 4 status colors used

**Usage:**
- Trigger: Click status badge preview in settings
- Display: Modal, 320px width, centered
- Preview: Live badge preview with white "HIGH" text on selected color
- Validation: Blocks save if contrast below 4.5:1 or offers auto-adjusted alternative
- Reset: Option to restore default status colors

**Placement:** System settings, status configuration section

### Chart Series Color Selection
**Context:** Report builder allows users to customize colors for chart series representing product categories, regions, or time periods. 5-8 series colors needed. Colors should be visually distinct.

**Variant:** Full picker with RGB sliders

**Configuration:**
- Alpha channel: optional (for overlapping area charts)
- Recent colors: Last 10 chart colors used
- Suggested palette: Distinct colors (Ocean, Matcha, Amber, Crimson, Plum, Teal)
- Color harmony: Shows complementary/analogous color suggestions

**Usage:**
- Trigger: Click series color swatch in chart settings
- Display: Popover below swatch, 320px width
- Preview: Updates chart series in real-time preview
- Distinctness check: Warns if color too similar to other series
- Apply: Updates report immediately

**Placement:** Report builder interface, chart configuration panel

### Label Creation with Colors
**Context:** Warehouse creates colored labels for inventory classification (Fragile, Perishable, Hazardous, etc.). Labels printed on physical tags and displayed in system. Need high saturation colors for visibility.

**Variant:** Compact picker with saturation area and hex input

**Configuration:**
- Alpha channel: disabled
- Suggested saturation: Minimum 60% for print visibility
- Recent colors: Last 12 label colors created
- Color library: Option to save label colors to shared palette

**Usage:**
- Trigger: Click "Choose Color" in label creation form
- Display: Modal, 280px width, centered
- Preview: Shows label as it will appear printed and on-screen
- Validation: Warns if saturation too low for print
- Save: Adds color to label definition

**Placement:** Inventory management, label creation modal

### Dashboard Widget Accent Color
**Context:** Users personalize dashboard by selecting accent color for widget borders, icons, and highlights. Single color applied across multiple widget instances. Should complement overall theme.

**Variant:** Full picker with HSL sliders

**Configuration:**
- Alpha channel: disabled
- Recent colors: User's last 8 accent color choices
- Theme integration: Shows how color works with light/dark theme
- Reset option: Restore default Ocean blue accent

**Usage:**
- Trigger: Click "Customize Colors" in dashboard settings
- Display: Popover from settings button, 320px width
- Preview: Live preview of accent color on actual widgets
- Persistence: Saves to user preferences
- Apply: Updates all dashboard widgets instantly

**Placement:** Dashboard settings panel, appearance section

## 🔗 Related Components

**Often Used Together:**
- **Swatch-picker:** Alternative for predefined color palettes
- **Button:** Trigger that opens color picker popover
- **Input:** Hex code text input within picker
- **Slider:** RGB/HSL channel controls
- **Popover:** Container for picker when triggered from button
- **Modal:** Full-screen container on mobile
- **Badge:** Preview of color choice in context
- **Tooltip:** Shows color values on hover

**Alternative Components:**
- **Swatch-picker:** When limited predefined palette sufficient (use instead of color-picker)
- **Dropdown with color options:** For 3-5 preset colors
- **Radio buttons with color samples:** For 2-4 simple color choices
- **Native input type="color":** Browser-native picker (limited customization)

**Container Components:**
- **Popover:** Standard container for picker from button trigger
- **Modal:** Full-screen container on mobile or primary color choice
- **Card:** Settings panel containing color customization
- **Form:** Color selection as part of larger configuration

## 📊 Implementation Checklist

**Core Functionality:**
- [ ] Hue gradient bar with draggable handle
- [ ] Saturation/lightness 2D area with crosshair handle
- [ ] RGB sliders with labeled channels
- [ ] Hex input with validation and error states
- [ ] Preview swatch showing current color
- [ ] Real-time synchronization of all controls
- [ ] Recent colors display (8-10 swatches)

**Color Formats:**
- [ ] Outputs hex format (#RRGGBB)
- [ ] Outputs RGB format (rgb(r, g, b))
- [ ] Outputs HSL format (hsl(h, s%, l%))
- [ ] Outputs RGBA format with alpha if enabled
- [ ] Accepts input in all supported formats
- [ ] Converts between formats accurately

**Alpha Channel (if enabled):**
- [ ] Alpha slider with opacity gradient
- [ ] Checkerboard pattern behind preview
- [ ] RGBA output format
- [ ] Transparency visualization

**Interactive States:**
- [ ] Smooth dragging on all sliders and areas (60fps)
- [ ] Hover states on interactive elements
- [ ] Focus states with Ocean blue 2px ring
- [ ] Pressed/active states during drag
- [ ] Invalid hex input shows Crimson border
- [ ] Recent color hover highlights with Ocean border

**Accessibility:**
- [ ] All labels have clear text ("Hue", "Red", "Hex code")
- [ ] Keyboard navigation with Tab/Arrow keys
- [ ] Focus indicators visible (2px Ocean ring)
- [ ] Screen reader announces color values
- [ ] Touch targets meet 48px minimum on mobile
- [ ] ARIA labels on all interactive elements
- [ ] Contrast ratio indicator (when applicable)

**Visual Design:**
- [ ] Container has Pure White background and Ash border
- [ ] Sliders have Vapor tracks and White thumbs
- [ ] Thumb borders are Charcoal 2px
- [ ] Preview swatch has 2px Ash border
- [ ] Recent swatches have 1px Ash borders
- [ ] Checkerboard uses White and Vapor
- [ ] Dark mode tokens correctly applied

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

**ERP-Specific:**
- [ ] Production line assignment: distinct colors suggested
- [ ] Status indicators: contrast validation enforced
- [ ] Chart series: color distinctness checking
- [ ] Label creation: minimum saturation validation
- [ ] Dashboard accent: theme integration preview
- [ ] Recent colors persist across sessions
- [ ] Integration with theme system

**Performance:**
- [ ] 60fps updates during drag operations
- [ ] Debounced updates for external state (if needed)
- [ ] Efficient gradient rendering
- [ ] No layout thrashing during updates
- [ ] Recent colors stored in local storage

---
*Color-Picker Component Specification | Framework-Agnostic | v1.0*