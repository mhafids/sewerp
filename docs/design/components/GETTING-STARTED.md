# Getting Started with Fluent UI Web Components
## SewERP Design System Implementation Guide

---

## 🚀 Quick Start (5 Minutes)

### 1. Install Package

Install via NPM package manager:
- Package name: `@fluentui/web-components`
- Recommended for production use
- Supports tree-shaking for smaller bundles

### 2. Register Components

Component registration follows this pattern:
1. Import the Fluent Design System provider
2. Import individual component definitions
3. Register only the components you need
4. This approach enables tree-shaking and reduces bundle size

**Example:** Register Button, TextField, and Checkbox for a basic form

### 3. Use in HTML

Components are used as custom HTML elements with standard HTML attributes:

**Basic structure:**
- Primary button with text "Buat Pesanan Baru"
- Outlined text field with placeholder "Cari nomor order..."
- Checked checkbox with label "Jahitan rapi dan kuat"

**HTML document structure:**
- Include design tokens stylesheet
- Load component registration script
- Use custom elements in body

---

## 📦 Installation Methods

### NPM (Recommended)
- Best for production builds
- Enables tree-shaking
- Version control via package.json

### Yarn
- Alternative package manager
- Same features as NPM

### CDN (Development Only)
- Quick prototyping option
- Not recommended for production
- ⚠️ **For production:** Self-host untuk performa dan reliability lebih baik, terutama di lantai pabrik dengan koneksi tidak stabil.

---

## 🎨 Setup Design Tokens

### Design Token Structure

Create a central token file that defines all design values:

**Root level (`:root`):**
- Primary accent colors (Matcha): base, hover, pressed, on-color
- Neutral colors: canvas, surface, text (primary, secondary)
- Typography: font family with fallback chain
- Spacing: 8px, 16px, 24px increments
- Radius: button (4px), card (8px)
- Shadow: elevation levels

**Dark mode (`:root[data-theme="dark"]`):**
- Override accent colors with brighter matcha (#6BCB94)
- Dark canvas and surface with matcha tint
- Adjusted text colors for readability
- Increased shadow opacity for better definition

### Font Loading

**Plus Jakarta Sans loading strategy:**
- Preload critical font weights (Regular, SemiBold)
- Self-host fonts for offline capability
- Use WOFF2 format for best compression
- Apply `font-display: swap` for better UX

**Font face declarations:**
- Regular (400): Body text
- Medium (500): Captions
- SemiBold (600): Headings and buttons

---

## 🌓 Dark Mode Setup

### Theme Toggle Implementation

**Theme initialization:**
1. Read saved theme from localStorage (default: 'light')
2. Apply `data-theme` attribute to root element
3. All CSS tokens respond to this attribute

**Theme toggle function:**
1. Get current theme from root attribute
2. Calculate next theme (light ↔ dark)
3. Update root attribute
4. Save preference to localStorage

**Toggle button:**
- Subtle appearance for minimal visual weight
- Icon shows current mode (sun for light, moon for dark)
- 20px icon size for topbar

---

## 📱 Responsive Setup

### Mobile-First Approach

**Base styles (Mobile - 390px):**
- Button height: 48px (minimum touch target)
- Full width buttons (100%)
- Font size: 16px (prevents zoom on iOS)
- Vertical button groups (column layout)
- 8px gap between elements

**Desktop breakpoint (768px and up):**
- Button height: 32px (compact for mouse use)
- Auto-width buttons (content-based)
- Font size: 14px (desktop standard)
- Horizontal button groups (row layout)

---

## 🏗️ Project Structure

**Recommended directory organization:**

**styles/:**
- `design-tokens.css` - All token definitions
- `fonts.css` - Font face declarations
- `global.css` - Base styles and resets
- `components/` - Component-specific overrides

**scripts/:**
- `main.js` - Component registration
- `theme-toggle.js` - Dark mode handler
- `utils.js` - Helper functions

**components/:**
- Feature-specific directories (order-form, qc-checklist, etc.)
- Organized by business domain

---

## 🎯 First Component: Order Form

### Form Structure

A typical order form contains:

**Customer field:**
- Text field for customer name
- Required attribute for validation
- Placeholder text for guidance

**Product selection:**
- Select dropdown with options (Kaos Polo, Kemeja, Jaket)
- Single choice from predefined list

**Quantity input:**
- Number field with min/max constraints
- Default value: 100
- Shows steppers for increment/decrement

**Urgent flag:**
- Checkbox for marking urgent orders
- Optional selection

**Action buttons:**
- Cancel button (subtle appearance)
- Save button (primary appearance with Matcha green)

### Form Styling

**Form container:**
- Max width: 600px for readability
- Card-style surface with solid background
- 24px padding for content spacing
- 8px border radius for card appearance
- Shadow level 2 for subtle elevation

**Typography:**
- Heading (h2): 24px, weight 600
- 24px bottom margin for separation

**Form fields:**
- Full width (100%)
- 16px bottom margin between fields
- Consistent height for alignment

**Action buttons:**
- Flexbox layout for alignment
- 8px gap between buttons
- Right-aligned on desktop
- Stacked full-width on mobile

### Form Interaction Handling

**Submit flow:**
1. Prevent default form submission
2. Disable submit button (prevents double-submit)
3. Update button text to "Menyimpan..."
4. Collect form data
5. Send to API endpoint
6. Show success/error notification
7. Re-enable button
8. Reset form on success

---

## 🎨 Styling Components

### Method 1: CSS Custom Properties (Recommended)

Components expose CSS custom properties for styling:
- Modify component appearance via tokens
- Respects component internal structure
- Most flexible approach

### Method 2: Part Selectors

Target Shadow DOM parts directly:
- Use `::part()` pseudo-element
- Access internal elements explicitly exposed
- More specific than custom properties

### Method 3: Class-based Variants

Create domain-specific classes:
- Ordering domain: Use matcha green (#3F7D58)
- QC domain: Use sakura pink (#B8325C)
- Production domain: Use amber (#9A5B00)
- Apply via class name on component

---

## 🧪 Testing Setup

### Unit Testing Pattern

**Test structure:**
1. Import test framework and component
2. Create component instance programmatically
3. Append to document
4. Assert properties and content
5. Verify default appearance

### End-to-End Testing Pattern

**E2E test flow:**
1. Navigate to application URL
2. Locate form fields by component name and attribute
3. Fill in test data
4. Submit form via primary button
5. Wait for success notification
6. Assert notification contains expected text

---

## 🐛 Common Issues & Solutions

### Issue 1: Components Not Rendering

**Problem:** Custom element tags appear as plain text in browser.

**Root cause:** Fluent Design System not registered or component definitions not imported.

**Solution:** Ensure design system provider is initialized and components are registered before DOM renders.

### Issue 2: Styling Not Applied

**Problem:** CSS rules don't affect component appearance.

**Root cause:** Shadow DOM encapsulation blocks external CSS.

**Wrong approach:** Targeting component tag directly with standard CSS properties.

**Correct approaches:**
- Use CSS custom properties (component exposes these)
- Use `::part()` selector for exposed Shadow DOM parts

### Issue 3: Plus Jakarta Sans Not Loading

**Problem:** Font falls back to system default.

**Root cause:** Font files not found or CORS issues.

**Solution:** 
- Preload font files in HTML head
- Use correct path to WOFF2 files
- Add `crossorigin` attribute
- Verify 200 status in Network tab (not 404)

### Issue 4: Mobile Touch Targets Too Small

**Problem:** Buttons difficult to tap on mobile devices.

**Root cause:** Desktop sizing (32px) used on mobile.

**Solution:** Apply mobile-specific sizing (48px minimum) using media query at max-width 768px. Use `!important` if needed to override component defaults.

---

## 📚 Next Steps

### Learn Components
1. ✅ [Button](./button-dark.md) - Master primary component
2. ✅ [Text Field](./text-field-dark.md) - Input basics
3. ✅ [Checkbox](./checkbox-dark.md) - Selection controls
4. 📖 [Card](./card-dark.md) - Layout containers
5. 📖 [Badge](./badge-dark.md) - Status indicators

### Build Features
1. 🏗️ Order creation form
2. 🏗️ QC checklist
3. 🏗️ Production dashboard
4. 🏗️ Status badges
5. 🏗️ Data tables

### Advanced Topics
1. 🎨 [Acrylic Material](./ACRYLIC-MATERIAL.md)
2. ♿ [Accessibility](./ACCESSIBILITY.md)
3. 📱 Mobile optimization
4. ⚡ Performance tuning

---

## 🔗 Resources

- [Complete Token Reference](./DESIGN-TOKENS.md)
- [Component Index](./COMPONENTS-INDEX.md)
- [Typography Guide](./TYPOGRAPHY.md)
- [Icon Library](./ICONS.md)
- [SewERP design.md](../../../docs/design.md)

---

## 💡 Tips for Success

1. **Start Small:** Master Button, TextField, Checkbox first
2. **Use Tokens:** Always use design tokens, never hardcode
3. **Think Mobile:** Design for 48px touch targets on factory floor
4. **Test Dark Mode:** Verify both light and dark themes
5. **Check Contrast:** WCAG AA minimum, AAA for mobile
6. **Self-host Fonts:** Better performance on slow factory connections
7. **Document Domain Logic:** Add ERP context comments in code

---

*Getting Started Guide | SewERP Design System | Last updated: December 2026*