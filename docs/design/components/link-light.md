# Link (Light Mode)
> Clickable hyperlink for navigation within application or to external resources

## 🎯 Purpose & Usage

**What it is:** A Link component is a clickable text element that navigates users to another page, section, or external URL.

**When to use:** Navigate to other pages/sections; open external resources; inline citations; "Learn more" actions; breadcrumb navigation; footer links; table row actions.

**When NOT to use:** Actions that modify data (use button); form submissions (use button); toggle states (use switch/checkbox); complex actions needing prominence (use button).

**ERP Context:** Navigate to customer details, link to external supplier website, invoice PDF download, help documentation.

## 🎨 Visual Properties

### Appearance Variants
- **Inline Link:** Underlined text in matcha-primary within paragraph, underline on hover
- **Standalone Link:** Link outside text flow, may have icon, bolder weight
- **Link with Icon:** Leading or trailing icon (arrow, external, download)
- **Quiet Link:** No underline at rest, underline on hover (navigation menus)

### Size Options
- **Small:** 13px, 16px icon
- **Medium:** 14px, 20px icon (default)
- **Large:** 15px, 24px icon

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

## 🔄 States & Behaviors

**Default:** matcha-primary text, underline (inline) or no underline (standalone), cursor pointer
**Hover:** Darkens to matcha-primary-dark, underline appears/thickens, 150ms transition
**Visited:** matcha-secondary (browser default may override)
**Active/Pressed:** matcha-primary-dark, slight scale 98%
**Focus:** 3px waffle-focus ring, 2px offset
**Disabled:** matcha-disabled, opacity 0.5, cursor not-allowed, no underline

## 📐 Layout & Spacing

**Icon gap:** 6px between text and icon
**Line height:** 1.5 for readability in paragraphs
**Underline offset:** 2px below text baseline
**External spacing:** 4px margin in inline context

## ♿ Accessibility Requirements

**Contrast:** 4.5:1 text (WCAG AA), 7:1 target
**Keyboard:** Tab to focus, Enter activates, focus ring 3:1 contrast
**Screen Reader:** `<a href="url">` with descriptive text, aria-label for icon-only, "external link" announcement for external URLs, "opens in new window" if target="_blank"
**Touch:** 44×44px minimum on mobile

## 🎯 Usage Rules

**Mandatory:** Use semantic `<a>` element, provide href, descriptive link text (not "click here")

**Do:** Descriptive text, underline inline links, distinguish from buttons, external icon for external links, visited state for navigation

**Don't:** Use for actions (use button), "click here" text, link to current page without reason, too many links in paragraph, links as only color differentiator

## 📱 Platform-Specific Adaptations

**Mobile:** 48px touch target, 15px text, prominent underline, haptic feedback
**Desktop:** 40px target, 14px text, hover states, cursor pointer

## 🏭 ERP-Specific Guidelines

**Customer Details:** "View customer profile" link in order list
**Invoice PDF:** "Download PDF" with download icon
**External Supplier:** "Visit supplier website" with external icon
**Help Documentation:** "Learn more about tax calculations" inline link

## 🔗 Related Components

Button, Breadcrumb, Navigation Menu, Icon

## 📊 Implementation Checklist

- [ ] Semantic `<a>` element with href
- [ ] Descriptive link text
- [ ] 4.5:1 contrast (target 7:1)
- [ ] Underline for inline links
- [ ] Focus ring 3:1 contrast
- [ ] External icon for external links
- [ ] Touch target 44×44px mobile
- [ ] Screen reader announces link purpose
