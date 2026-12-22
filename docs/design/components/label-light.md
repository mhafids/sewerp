# Label (Light Mode)
> Text label for form input fields indicating field purpose

## 🎯 Purpose & Usage

**What it is:** A Label component is text that identifies and describes a form input field, associating with the input for accessibility.

**When to use:** Every form input field; checkboxes and radios; file uploads; any interactive form control requiring identification.

**When NOT to use:** Decorative text; headings (use heading component); standalone text (use text component).

**ERP Context:** "Customer Name", "Invoice Date", "Quantity", "Tax Rate" field labels.

## 🎨 Visual Properties

### Appearance Variants
- **Standard Label:** matcha-primary 14px semibold, positioned above input
- **Required Label:** With asterisk (*) in waffle-error after text
- **Optional Label:** With "(optional)" in matcha-secondary after text
- **Inline Label:** Positioned beside input (checkboxes, radios, switches)

### Size Options
- **Small:** 13px semibold
- **Medium:** 14px semibold (default)
- **Large:** 15px bold

### Color Tokens
| Element | Light Token | Dark Token |
|---------|-------------|------------|
| Label text | matcha-primary | matcha-primary-light |
| Required asterisk | waffle-error | waffle-error-light |
| Optional text | matcha-secondary | matcha-secondary-light |
| Disabled | matcha-disabled | matcha-disabled-dark |

## 🔄 States & Behaviors

**Default:** matcha-primary 14px semibold, positioned above input, 8px gap
**Disabled:** matcha-disabled, opacity 0.5
**Required:** Asterisk (*) in waffle-error after text, 2px gap
**Optional:** "(optional)" in matcha-secondary after text

## 📐 Layout & Spacing

**Position:** Above input (8px gap), or beside for checkboxes/radios (8px gap)
**Asterisk gap:** 2px after label text
**Optional text gap:** 4px after label text

## ♿ Accessibility Requirements

**Contrast:** 4.5:1 text (WCAG AA), 7:1 target
**Association:** `<label for="inputId">` or input wrapped by label
**Screen Reader:** Announces label text, "required" for asterisk, "optional" if present

## 🎯 Usage Rules

**Mandatory:** Associate with input (for/id or wrapper), always visible (not placeholder-only)

**Do:** Concise (1-5 words), sentence case, descriptive, required asterisk, optional indication

**Don't:** Vague labels, all caps, placeholder as only label, missing labels

## 📱 Platform-Specific Adaptations

**Mobile:** 15px for readability, may increase spacing
**Desktop:** 14px standard

## 🏭 ERP-Specific Guidelines

**Invoice Labels:** "Customer" (required), "Invoice Date" (required), "Notes" (optional)
**Product Labels:** "SKU" (required), "Name" (required), "Description" (optional)

## 🔗 Related Components

Field, Text Input, Checkbox, Radio, Dropdown

## 📊 Implementation Checklist

- [ ] Associated with input (for/id)
- [ ] 4.5:1 contrast (target 7:1)
- [ ] Required asterisk shown
- [ ] Sentence case
- [ ] 1-5 words
