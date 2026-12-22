# Field (Dark Mode)
> Form field wrapper combining label, input control, and validation feedback in dark theme

## 🎯 Purpose & Usage

**What it is:** A Field component wraps form input controls with label, helper text, error messages, and validation states into an accessible unit. Dark mode variant optimized for low-light environments.

**When to use:** All form inputs requiring labels, validation feedback, or helper text; building WCAG-compliant forms; standardizing form layouts; 24/7 operations; night shift data entry.

**When NOT to use:** Standalone buttons; non-form layouts; bright environments (use light mode).

**ERP Context:** Night shift order forms, after-hours inventory entry, 24/7 monitoring configuration.

## 🎨 Visual Properties

### Appearance Variants
- **Standard Field:** Label above input, helper text below label, error below input (matcha-primary-light label, matcha-secondary-light helper, waffle-error-light error)
- **With Character Count:** Count in top-right (matcha-secondary-light, waffle-error-light at limit)
- **With Required Indicator:** Asterisk (*) in waffle-error-light after label
- **Horizontal Field:** Label left, input right (compact forms)

### Size Options
- **Small:** 13px label, 12px helper, 6px spacing, 32px input
- **Medium:** 14px label, 13px helper, 8px spacing, 40px input (default)
- **Large:** 15px label, 14px helper, 10px spacing, 48px input

### Color Tokens
| Element | Light Token | Dark Token |
|---------|-------------|------------|
| Label text | matcha-primary | matcha-primary-light |
| Required asterisk | waffle-error | waffle-error-light |
| Helper text | matcha-secondary | matcha-secondary-light |
| Error text | waffle-error | waffle-error-light |
| Character count | matcha-secondary | matcha-secondary-light |
| Disabled label | matcha-disabled | matcha-disabled-dark |

## 🔄 States & Behaviors

**Default:** Label above input, helper text between, 8px spacing
**Focus:** Input shows waffle-focus-dark ring with glow
**Error:** waffle-error-light message below input, aria-invalid="true"
**Disabled:** matcha-disabled-dark label, 0.6 opacity
**Required:** Asterisk after label in waffle-error-light
**Character Count Warning:** waffle-warning-light at 80%+

## 📐 Layout & Spacing

**Internal:** 8px label-to-input, 4px input-to-error, 2px asterisk gap
**External:** 20px between fields, 32px between sections
**Width:** 200px min, 600px max, typically 400-500px

## ♿ Accessibility Requirements

**Contrast:** 7:1 label text (WCAG AAA), 4.5:1 helper/error (WCAG AA)
**Keyboard:** Tab to input, field wrapper not focusable
**Screen Reader:** `<label for="id">`, aria-describedby for helper/error, aria-required="true", aria-invalid="true"
**Touch:** 44×44px input minimum on mobile

## 🎯 Usage Rules

**Mandatory:** Associate label with input, link helper text with aria-describedby, link errors with aria-describedby + aria-invalid

**Do:** Use for all form inputs, label above input, sentence case labels, concise labels (1-5 words), helper text for context, show required asterisk, clear error messages, character counts for max length

**Don't:** Use placeholder as only label, vague errors, hide required indicators, color-only errors

## 📱 Platform-Specific Adaptations

**Mobile:** Vertical only, 24px spacing, 15px labels, 48px inputs, character count below
**Desktop:** Vertical default or horizontal for compact forms, 20px spacing, 14px labels
**Dark Mode:** matcha-primary-light labels, matcha-secondary-light helper, waffle-error-light errors, 0.6 disabled opacity, enhanced letter-spacing (0.015em)

## 🏭 ERP-Specific Guidelines

**Night Shift Order Entry:** Enhanced contrast (10:1) labels, "Customer" with search helper, real-time validation
**Evening Inventory:** "SKU" with character count (8/20), uniqueness validation, stock helper text
**24/7 Configuration:** "Tax Rate" with regional default helper, spin button with %, range validation
**After-Hours Registration:** "Email" with format validation, real-time uniqueness check, work email helper

## 🔗 Related Components

Label, Text Input, Dropdown, Checkbox, Radio Group, Text Area, Date Picker, Button, Form

## 📊 Implementation Checklist

- [ ] Label associated with input (for/id)
- [ ] Helper text linked (aria-describedby)
- [ ] Errors linked (aria-describedby + aria-invalid)
- [ ] Required asterisk shown
- [ ] Label text 7:1 contrast (WCAG AAA dark mode)
- [ ] Screen reader announces all elements
- [ ] Mobile vertical layout
- [ ] Dark tokens applied consistently
- [ ] Enhanced contrast for night shift (10:1)
- [ ] Real-time validation for critical fields
