# Component Documentation Rewrite - Handoff Instructions

## Current Status: 38% Complete (10 of 26 files)

---

## ✅ COMPLETED & VERIFIED

These files are **100% framework-agnostic** and ready for use:

1. `button-light.md` (325 lines)
2. `button-dark.md` (327 lines)
3. `checkbox-light.md` (315 lines)
4. `checkbox-dark.md` (316 lines)
5. `switch-light.md` (322 lines)
6. `switch-dark.md` (323 lines)
7. `text-field-light.md` (304 lines)
8. `text-field-dark.md` (305 lines)
9. `text-area-light.md` (293 lines)
10. `spinner-light.md` (350 lines)

**Verification:**
```bash
grep -l "<fluent-\|```css\|```javascript" docs/design/components/{button,checkbox,switch,text-field,text-area,spinner}-light.md
# Should return: (no matches) ✅
```

---

## ❌ REMAINING WORK (16 files)

### Batch 1: Simple Components (5 files, ~2 hours)
These are shortest and simplest:
- `spinner-dark.md` - Copy spinner-light.md structure, swap tokens
- `badge-light.md` - Short component, minimal states
- `badge-dark.md` - Copy badge-light.md structure
- `avatar-light.md` - Simple circular image component
- `avatar-dark.md` - Copy avatar-light.md structure

### Batch 2: Medium Components (4 files, ~2 hours)
- `progress-light.md` - Linear/circular variants, determinate/indeterminate
- `progress-dark.md` - Copy progress-light.md structure
- `tooltip-light.md` - Positioning, accessibility critical
- `tooltip-dark.md` - Copy tooltip-light.md structure

### Batch 3: Complex Components (6 files, ~3 hours)
- `select-light.md` - Dropdown, keyboard navigation, search
- `select-dark.md` - Copy select-light.md structure
- `card-light.md` - Multiple sections, complex layout patterns
- `card-dark.md` - Copy card-light.md structure
- `text-area-dark.md` - **REWRITE existing file** (currently has code)
- Review all 26 files for consistency

---

## 🎯 HOW TO CONTINUE

### Step 1: Use Completed Files as Templates

Pick any completed file as your template. All follow identical structure:

```bash
# Example: Use button-light.md as template for badge-light.md
cp docs/design/components/button-light.md /tmp/template.md
```

### Step 2: Read Original Component File

```bash
# Extract component-specific details
cat docs/design/components/badge-light.md
```

Note:
- Component-specific sizes (badge: 24px height, not 32px like button)
- Unique states (badge doesn't have hover/pressed)
- Domain-specific examples (order status badges, payment badges)

### Step 3: Apply Template Structure

Replace template content with component-specific info:

1. **Title & Description** - Component name and one-liner
2. **Purpose & Usage** - What/when/when NOT/ERP context
3. **Visual Properties** - Variants, sizes, color tokens (TABLE format)
4. **States & Behaviors** - Visual/Trigger/Duration/Tokens per state
5. **Layout & Spacing** - Internal/external/constraints
6. **Accessibility** - Contrast/keyboard/screen reader/touch
7. **Usage Rules** - Mandatory/Do/Don't/Decision matrix (TABLE)
8. **Platform-Specific** - Mobile/Desktop/Dark mode
9. **ERP Guidelines** - 2-3 screens with details
10. **Related Components** - Often paired/alternatives
11. **Checklist** - 7-12 implementation checkboxes

### Step 4: Convert Code to Visual Descriptions

**Find this (BAD):**
```html
<fluent-badge appearance="filled" color="success">
  <svg slot="start">...</svg>
  PRODUKSI
</fluent-badge>
```

**Replace with this (GOOD):**
```markdown
### Production Status Badge
- **Visual:** Light green background fill, dark green text, 24px height, 8px horizontal padding, 12px uppercase text, circular icon on left
- **Purpose:** Indicates order is in production phase
- **Tokens:** Background `--badge-production-bg` (#E8F5EC), Text `--badge-production-text` (#245C3C), Border `--badge-production-border` (#A7D3B8)
```

**Find this (BAD):**
```css
--badge-height-desktop: 24px;
--badge-padding-horizontal: 8px;
```

**Replace with this (GOOD):**
```markdown
#### Desktop Standard (24px)
- **Height:** 24px badge height
- **Padding:** 8px horizontal, no vertical padding (height set by line-height)
- **Font:** 12px / 16px uppercase text, SemiBold (600)
- **Icon:** 12px Fluent UI System Icon in start slot
- **Use case:** All desktop interfaces, tables, cards, forms
```

### Step 5: Reference Tokens Correctly

**Pattern:**
```markdown
Element uses `--token-name` which is [visual description] 
(#HEXVALUE in Light Mode, #HEXVALUE in Dark Mode per docs/design.md Table X.Y)
```

**Example:**
```markdown
Primary button background uses `--button-bg-primary` which is Matcha green accent
(#3F7D58 in Light Mode, #6BCB94 in Dark Mode per docs/design.md Table 1.3)
```

### Step 6: Create Dark Mode Version

**After completing light mode:**
```bash
# Copy light mode file
cp docs/design/components/badge-light.md docs/design/components/badge-dark.md

# Change title
sed -i 's/Light Mode/Dark Mode/' docs/design/components/badge-dark.md

# Update all token references to dark mode values
# Example: #3F7D58 → #6BCB94
# Example: #1A1A1A → #FFFFFF
```

Key dark mode changes:
- Accent colors: Dark Matcha → Light Matcha
- Text colors: Dark → Light
- Borders: Solid colors → Light translucent rgba
- Backgrounds: Light → Dark surfaces
- Shadows: Increased opacity

### Step 7: Verify Each File

```bash
# Check no code remains
grep -E "<fluent-|<span style|```css|```javascript|```html" docs/design/components/badge-light.md
# Should return: (no matches)

# Check token usage
grep -c "\-\-" docs/design/components/badge-light.md
# Should return: 20+ (many token references)

# Check all 11 sections present
grep -c "^## " docs/design/components/badge-light.md
# Should return: 11

# Check ERP context present
grep -i "order\|production\|qc\|factory" docs/design/components/badge-light.md
# Should return: multiple matches
```

---

## 📋 SECTION-BY-SECTION GUIDE

### Section 1: Title & Description
```markdown
# [Component Name] Component - Light Mode
> [Single-line description of what component does]
```

### Section 2: Purpose & Usage
```markdown
## 🎯 Purpose & Usage

**What it is:** [Definition in 1-2 sentences]

**When to use:**
- [Scenario 1]
- [Scenario 2]
- [Scenario 3]

**When NOT to use:**
- **[Anti-pattern]** → [Alternative component] [reason]
- **[Anti-pattern]** → [Alternative component] [reason]

**ERP Context:**
- **[Screen name]:** [How component is used]
- **[Screen name]:** [How component is used]
- **[Screen name]:** [How component is used]
```

### Section 3: Visual Properties
```markdown
## 🎨 Visual Properties

### Appearance Variants

#### [Variant Name]
- **Visual:** [What it looks like]
- **Purpose:** [When to use this variant]
- **Tokens:** [Token references]
- **Priority:** [Visual weight description]

### Size Options

#### [Size Name] ([dimensions])
- **Height:** [px]
- **Padding:** [horizontal] × [vertical]
- **Font:** [size] / [line-height], [weight]
- **Icon:** [size] [optional location]
- **Use case:** [When to use this size]

### Color Tokens

| Element | Light Token | Dark Token | Description |
|---------|-------------|------------|--------------|
| [Element] | `--token-name` (#HEX) | `--token-name` (#HEX) | [Description] |
```

### Section 4: States & Behaviors
```markdown
## 🔄 States & Behaviors

### [State Name]
- **Visual:** [What changes visually]
- **Trigger:** [What causes this state]
- **Duration:** [Animation timing or "static"]
- **Tokens:** [Tokens used in this state]
```

Common states:
- Default / Rest
- Hover
- Pressed / Active
- Focus (keyboard)
- Disabled
- Error (if applicable)
- Loading (if applicable)
- Success (if applicable)

### Sections 5-11: Follow Template

Remaining sections follow standard patterns. Copy from any completed file:
- Layout & Spacing
- Accessibility Requirements
- Usage Rules
- Platform-Specific Adaptations
- ERP-Specific Guidelines
- Related Components
- Implementation Checklist

---

## 🎨 TOKEN REFERENCE QUICK GUIDE

### Common Token Patterns

**Backgrounds:**
- `--component-bg-primary` - Main filled background
- `--component-bg-secondary` - Secondary fill
- `--component-bg-disabled` - Disabled state fill
- `--color-bg-surface` - Card/surface background
- `--color-bg-canvas` - Page background
- `--color-bg-hover` - Hover overlay
- `--color-bg-pressed` - Pressed overlay

**Borders:**
- `--component-border` - Default border
- `--component-border-hover` - Hover border
- `--component-border-focus` - Focus border
- `--component-border-error` - Error border
- `--color-stroke-default` - Generic stroke
- `--color-stroke-subtle` - Light stroke

**Text:**
- `--color-text-primary` - Main text
- `--color-text-secondary` - Labels, helper text
- `--color-text-tertiary` - Placeholders
- `--color-text-disabled` - Disabled text
- `--component-text-on-primary` - Text on accent background

**Accent/Brand:**
- `--button-bg-primary` / `--checkbox-bg-checked` etc. - Matcha accent
- `--color-accent-*` - Generic accent tokens
- Domain tokens for ordering, production, QC, fulfillment

**Focus:**
- `--component-focus-ring` - Focus indicator color (Matcha)
- `--component-focus-ring-width` - Usually 2px
- `--component-focus-ring-offset` - Usually 2px

---

## ⚠️ COMMON MISTAKES TO AVOID

### ❌ DON'T:
- Include HTML/CSS/JavaScript code examples
- Write hex colors in descriptions: "Set bg to #3F7D58"
- Reference specific frameworks: "In React, use useState..."
- Include import statements or setup code
- Use vague descriptions: "It looks nice"
- Forget ERP context (order management, production, QC)
- Skip accessibility section
- Miss decision matrix tables
- Omit mobile adaptations

### ✅ DO:
- Use visual descriptions: "Matcha green filled background"
- Reference tokens: "`--button-bg-primary` per docs/design.md Table 1.3"
- Use framework-agnostic language: "when activated", "on interaction"
- Describe behavior: "Border thickens to 2px on focus"
- Include detailed ERP examples: factory floor, QC mobile, order forms
- Specify WCAG compliance levels: "4.5:1 contrast (AA)"
- Provide decision matrices for component selection
- Detail mobile/desktop/dark mode differences

---

## 📊 PROGRESS TRACKING

```bash
# Check completion status
ls -1 docs/design/components/{button,checkbox,switch,text-field,text-area,spinner,select,badge,card,progress,tooltip,avatar}-{light,dark}.md 2>&1 | wc -l
# Target: 26 files
# Current: 10 completed
# Remaining: 16

# Verify no code in completed files
for file in docs/design/components/{button,checkbox,switch,text-field,text-area,spinner}-{light,dark}.md; do
  if grep -q "<fluent-\|```css\|```javascript" "$file" 2>/dev/null; then
    echo "❌ STILL HAS CODE: $file"
  else
    echo "✅ CLEAN: $(basename $file)"
  fi
done
```

---

## 🚀 RECOMMENDED ORDER

1. **spinner-dark.md** (easiest - copy spinner-light, swap tokens)
2. **badge-light.md** (simple, no interactions)
3. **badge-dark.md** (copy badge-light)
4. **avatar-light.md** (simple circular image)
5. **avatar-dark.md** (copy avatar-light)
6. **progress-light.md** (linear + circular variants)
7. **progress-dark.md** (copy progress-light)
8. **tooltip-light.md** (positioning + accessibility)
9. **tooltip-dark.md** (copy tooltip-light)
10. **select-light.md** (complex dropdown behavior)
11. **select-dark.md** (copy select-light)
12. **card-light.md** (multiple sections, complex)
13. **card-dark.md** (copy card-light)
14. **text-area-dark.md** (REWRITE existing file)

---

## ✅ FINAL CHECKLIST

Before considering complete:

- [ ] All 26 files exist
- [ ] No HTML tags in any file (`<fluent-`, `<span`, `<div>`)
- [ ] No CSS code blocks in any file (```css)
- [ ] No JavaScript code in any file (```javascript)
- [ ] Every file has 11 sections with emoji headers
- [ ] Every file references tokens (not raw hex in descriptions)
- [ ] Every file has ERP context (order/production/QC examples)
- [ ] Every file has accessibility section with WCAG levels
- [ ] Every file has decision matrix table
- [ ] Every file has platform adaptations (mobile/desktop/dark)
- [ ] Every file has implementation checklist at end
- [ ] Dark mode files correctly reference light tokens (#6BCB94 not #3F7D58)
- [ ] All files reference "docs/design.md" for token values
- [ ] File sizes are reasonable (250-400 lines typical)

---

**Next Action:** Start with spinner-dark.md (easiest) to build momentum, then proceed through simple→medium→complex components.

**Estimated Time Remaining:** 6-7 hours for 16 files

**Support:** Use any completed file as exact template. Structure is consistent across all components.

---

*Handoff from Subagent | 2026-12-04 | Ready for continuation*
