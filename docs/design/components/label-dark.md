# Label (Dark Mode)
> Text label for form input fields indicating field purpose in dark theme

## 🎯 Purpose & Usage

**What it is:** A Label component identifies and describes form input fields, associating with inputs for accessibility. Dark mode variant optimized for low-light environments.

**When to use:** Every form input field; checkboxes and radios; file uploads; any interactive form control; 24/7 operations; night shift data entry.

**When NOT to use:** Decorative text; headings; standalone text; bright environments (use light mode).

**ERP Context:** Night shift order forms, after-hours configuration, 24/7 monitoring labels.

## 🎨 Visual Properties

### Appearance Variants
- **Standard Label:** matcha-primary-light 14px semibold with 0.015em letter-spacing, above input
- **Required Label:** With asterisk (*) in waffle-error-light after text
- **Optional Label:** With "(optional)" in matcha-secondary-light after text
- **Inline Label:** Positioned beside input (checkboxes, radios, switches)

### Size Options
- **Small:** 13px semibold, 0.01em letter-spacing
- **Medium:** 14px semibold, 0.015em letter-spacing (default)
- **Large:** 15px bold, 0.02em letter-spacing

### Color Tokens
| Element | Light Token | Dark Token |
|---------|-------------|------------|
| Label text | matcha-primary | matcha-primary-light |
| Required asterisk | waffle-error | waffle-error-light |
| Optional text | matcha-secondary | matcha-secondary-light |
| Disabled | matcha-disabled | matcha-disabled-dark |

## 🔄 States & Behaviors

**Default:** matcha-primary-light 14px semibold with enhanced letter-spacing, above input, 8px gap
**Disabled:** matcha-disabled-dark, opacity 0.6
**Required:** Asterisk (*) in waffle-error-light after text, 2px gap
**Optional:** "(optional)" in matcha-secondary-light after text

## 📐 Layout & Spacing

**Position:** Above input (8px gap), or beside for checkboxes/radios (8px gap)
**Asterisk gap:** 2px after label text
**Optional text gap:** 4px after label text

## ♿ Accessibility Requirements

**Contrast:** 7:1 text (WCAG AAA dark mode), 10:1 target for night shift
**Association:** `<label for="inputId">` or input wrapped by label
**Screen Reader:** Announces label text, "required" for asterisk, "optional" if present

## 🎯 Usage Rules

**Mandatory:** Associate with input, always visible, 7:1 contrast in dark mode

**Do:** Enhanced letter-spacing (0.015em), 7:1+ contrast, concise (1-5 words), sentence case, required asterisk

**Don't:** Pure white text (use matcha-primary-light), reduce contrast below 7:1, placeholder as only label

## 📱 Platform-Specific Adaptations

**Mobile:** 15px for readability, enhanced letter-spacing, may increase spacing
**Desktop:** 14px standard, enhanced letter-spacing
**Dark Mode:** matcha-primary-light, 0.015em letter-spacing, 0.6 disabled opacity, waffle-error-light asterisk

## 🏭 ERP-Specific Guidelines

**Night Shift Labels:** Enhanced contrast (10:1) for warehouse tablets, "Customer" (required), "Quantity" (required)
**24/7 Configuration:** "Tax Rate" (required), "Discount" (optional), enhanced visibility
**After-Hours Forms:** "Email" (required), "Notes" (optional), clear required indicators

## 🔗 Related Components

Field (Dark), Text Input (Dark), Checkbox (Dark), Radio (Dark), Dropdown (Dark)

## 📊 Implementation Checklist

- [ ] Associated with input (for/id)
- [ ] 7:1 contrast (WCAG AAA dark mode)
- [ ] Enhanced letter-spacing (0.015em)
- [ ] Required asterisk shown
- [ ] Sentence case
- [ ] 1-5 words
- [ ] 0.6 disabled opacity
- [ ] Night shift enhanced contrast (10:1)
