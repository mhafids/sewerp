# Text (Light Mode)
> Styled text component for displaying content with consistent typography

## 🎯 Purpose & Usage

**What it is:** A Text component renders styled text content with consistent typography, supporting various sizes, weights, and semantic meanings.

**When to use:** Body text; descriptions; captions; emphasis text; error/success messages; inline text with specific styling; paragraphs; quotes.

**When NOT to use:** Headings (use heading component); labels for inputs (use label component); clickable text (use link); form inputs (use input components).

**ERP Context:** Product descriptions, invoice line item details, help text, error messages, status text.

## 🎨 Visual Properties

### Appearance Variants
- **Body:** matcha-primary 14px regular, 1.5 line-height
- **Small:** matcha-secondary 13px regular, 1.4 line-height
- **Large:** matcha-primary 16px regular, 1.6 line-height
- **Bold:** matcha-primary 14px semibold
- **Italic:** matcha-primary 14px italic
- **Code:** matcha-primary 13px monospace, mochi-soft background
- **Error:** waffle-error 14px regular
- **Success:** matcha-success 14px regular
- **Muted:** matcha-secondary 14px regular

### Size Options
- **Small:** 12-13px
- **Medium:** 14px (default)
- **Large:** 16-18px

### Color Tokens
| Element | Light Token | Dark Token |
|---------|-------------|------------|
| Body text | matcha-primary | matcha-primary-light |
| Muted text | matcha-secondary | matcha-secondary-light |
| Error text | waffle-error | waffle-error-light |
| Success text | matcha-success | matcha-success-light |
| Warning text | waffle-warning | waffle-warning-light |
| Code background | mochi-soft | mochi-soft-dark |
| Code text | matcha-primary | matcha-primary-light |

## 🔄 States & Behaviors

**Default:** matcha-primary 14px regular, 1.5 line-height
**Truncated:** Ellipsis (...) if max-width exceeded
**Wrapped:** Wraps to multiple lines naturally

## 📐 Layout & Spacing

**Line height:** 1.4-1.6 depending on size
**Paragraph spacing:** 16px between paragraphs
**Max width:** 65-75 characters for optimal readability

## ♿ Accessibility Requirements

**Contrast:** 4.5:1 body text (WCAG AA), 7:1 target
**Line height:** Minimum 1.5 for body text
**Max width:** 80 characters for readability
**Screen Reader:** Semantic HTML, `<p>`, `<span>`, `<strong>`, `<em>` elements

## 🎯 Usage Rules

**Mandatory:** Use semantic HTML elements, maintain contrast, appropriate line-height

**Do:** Sentence case for body text, appropriate semantic elements, 65-75 characters per line, 1.5 line-height

**Don't:** All caps for body text, insufficient contrast, lines too long, too tight line-height

## 📱 Platform-Specific Adaptations

**Mobile:** May increase base size to 15-16px for readability
**Desktop:** 14px standard

## 🏭 ERP-Specific Guidelines

**Product Description:** matcha-primary 14px, 1.5 line-height, max 600px width
**Error Messages:** waffle-error 14px, icon prefix, clear actionable text
**Status Text:** Color-coded (success: matcha-success, warning: waffle-warning, error: waffle-error)
**Help Text:** matcha-secondary 13px, provides context

## 🔗 Related Components

Label, Heading, Link, Paragraph

## 📊 Implementation Checklist

- [ ] 4.5:1 contrast (target 7:1)
- [ ] 1.5 line-height for body
- [ ] Semantic HTML elements
- [ ] Max 80 characters per line
- [ ] Appropriate text size
