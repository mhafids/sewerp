# Link (Dark Mode)
> Clickable hyperlink for navigation within application or to external resources in dark theme

## 🎯 Purpose & Usage

**What it is:** A Link component is a clickable text element that navigates users to another page, section, or external URL. Dark mode variant optimized for low-light environments with enhanced contrast.

**When to use:** Navigate between pages; open external resources; inline citations; "Learn more" actions; breadcrumb navigation; footer links; table row actions; 24/7 operations; night shift interfaces.

**When NOT to use:** Actions that modify data (use button); form submissions (use button); toggle states (use switch); bright environments (use light mode).

**ERP Context:** Night shift order navigation, after-hours help documentation, 24/7 monitoring system links.

## 🎨 Visual Properties

### Appearance Variants
- **Inline Link:** Underlined text in matcha-primary-light within paragraph, enhanced underline on hover
- **Standalone Link:** Link outside text flow, may have icon with glow, bolder weight
- **Link with Icon:** Leading or trailing icon (arrow, external, download) with glow on hover
- **Quiet Link:** No underline at rest, underline with glow on hover (navigation menus)

### Size Options
- **Small:** 13px with 0.01em letter-spacing, 16px icon
- **Medium:** 14px with 0.015em letter-spacing, 20px icon (default)
- **Large:** 15px with 0.02em letter-spacing, 24px icon

### Color Tokens
| Element | Light Token | Dark Token |
|---------|-------------|------------|
| Link text | matcha-primary | matcha-primary-light |
| Link hover | matcha-primary-dark | matcha-primary-lighter |
| Link visited | matcha-secondary | matcha-secondary-light |
| Link active | matcha-primary-dark | matcha-primary-lighter |
| Underline | matcha-primary | matcha-primary-light |
| Disabled | matcha-disabled | matcha-disabled-dark |
| External icon | matcha-secondary | matcha-secondary-light |
| Hover glow | none | matcha-glow-dark |

## 🔄 States & Behaviors

**Default:** matcha-primary-light text with enhanced letter-spacing, underline (inline), cursor pointer
**Hover:** Lightens to matcha-primary-lighter, underline appears/thickens, subtle glow, 150ms transition
**Visited:** matcha-secondary-light
**Active/Pressed:** matcha-primary-lighter, slight scale 98%, enhanced glow
**Focus:** 3px waffle-focus-dark ring with glow, 2px offset, ring pulses every 2s
**Disabled:** matcha-disabled-dark, opacity 0.6, cursor not-allowed, no underline, no glow

## 📐 Layout & Spacing

**Icon gap:** 6px between text and icon
**Line height:** 1.5 for readability
**Underline offset:** 2px below text baseline
**Glow offset:** 2px for hover glow effect
**External spacing:** 4px margin in inline context

## ♿ Accessibility Requirements

**Contrast:** 7:1 text (WCAG AAA dark mode), 10:1 target for night shift
**Keyboard:** Tab to focus with glowing ring, Enter activates, focus ring 4.5:1 contrast
**Screen Reader:** `<a href="url">` with descriptive text, aria-label for icon-only, "external link" for external URLs, "opens in new window" if target="_blank"
**Touch:** 44×44px minimum on mobile
**Glow:** Enhancement only, does not replace contrast

## 🎯 Usage Rules

**Mandatory:** Semantic `<a>` element, provide href, descriptive text, 7:1 contrast in dark mode

**Do:** Enhanced letter-spacing (0.015em), subtle glow on hover, 7:1+ contrast, underline inline links, external icon with glow, visited state

**Don't:** Pure white text (use matcha-primary-light), rely on glow alone for state, reduce contrast below 7:1, use for actions (use button)

## 📱 Platform-Specific Adaptations

**Mobile:** 48px touch target, 15px text, prominent underline, enhanced glow, haptic feedback, night mode optimization
**Desktop:** 40px target, 14px text, hover with glow, cursor pointer
**Dark Mode:** matcha-primary-light text, enhanced letter-spacing, subtle glow effects, 0.6 disabled opacity, focus ring with glow

## 🏭 ERP-Specific Guidelines

**Night Shift Navigation:** "View order details" link with enhanced contrast (10:1) in warehouse tablets
**24/7 Help Documentation:** "Learn more" links with glow hover in monitoring dashboards
**After-Hours External Links:** "Supplier portal" with external icon and glow, opens in new tab
**Evening Invoice Access:** "Download PDF" with download icon and glow effect

## 🔗 Related Components

Button (Dark), Breadcrumb (Dark), Navigation Menu (Dark), Icon (Dark)

## 📊 Implementation Checklist

- [ ] Semantic `<a>` element with href
- [ ] Descriptive link text
- [ ] 7:1 contrast (WCAG AAA dark mode)
- [ ] Enhanced letter-spacing (0.015em)
- [ ] Subtle glow on hover
- [ ] Focus ring 4.5:1 contrast with glow
- [ ] External icon for external links
- [ ] Touch target 44×44px mobile
- [ ] 0.6 disabled opacity
- [ ] Night shift enhanced contrast (10:1)
