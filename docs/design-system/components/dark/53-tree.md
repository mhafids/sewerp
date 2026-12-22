# Tree (Dark Mode)
> Hierarchical data structure with expandable/collapsible nodes for parent-child relationships optimized for low-light environments

## 🎯 Purpose & Usage

**What it is:**
A hierarchical tree view component that displays nested parent-child relationships with expand/collapse controls, indentation levels, connecting lines, and node icons in dark mode. Supports multi-level nesting, single or multi-select, drag-to-reorder, lazy loading, and search filtering. Each node can have children, icons, labels, badges, and trailing actions. Renders vertical list with indented child nodes appearing below expanded parents. Dark mode variant uses Void backgrounds with Silver text for reduced eye strain during extended nighttime operations.

**When to use:**
- Displaying hierarchical data with parent-child relationships
- File and folder structures with nested directories
- Organization charts with reporting hierarchies
- Bill of materials with component breakdowns
- Category taxonomies with subcategories
- Menu structures with nested submenus
- Decision trees with branching logic
- Product configurators with dependent options
- Data structures requiring expand/collapse navigation
- Night shift operations requiring reduced screen brightness
- 24/7 manufacturing floor terminals with consistent dark interface

**When NOT to use:**
- Flat single-level lists without hierarchy (use list component)
- Multi-column tabular data (use table or data-grid)
- Simple navigation menus without nesting (use list component)
- Extremely deep hierarchies exceeding 10 levels (consider alternative visualization)
- Large datasets requiring pagination or sorting (use data-grid with grouping)
- Image-heavy content in grid layout (use card-grid)
- Bright daylight environments where light mode provides better visibility

**ERP Context:**
Bill of materials displays product assemblies during night shift with subassemblies and components in nested structure with quantities. Organization structure shows departments with teams and employees in reporting hierarchy on 24/7 terminals. Inventory categories present product taxonomy from main categories to subcategories to individual SKUs in dark sidebar. Manufacturing process tree displays production steps with sub-steps and operations in low-light factory floor. Quality checklist shows inspection criteria with sub-items and measurement points on tablet interfaces.

## 🎨 Visual Properties

### Appearance Variants

**Default Tree**
Standard hierarchical tree with expand/collapse arrows, indentation levels, connecting lines, and node icons on Void background. Children indent 24 pixels per level. Graphite gray connecting lines show parent-child relationships. Chevron right icon (collapsed) or chevron down icon (expanded) before parent nodes in Silver color.

**Compact Tree**
Reduced spacing variant with 16 pixels indentation per level and smaller text (13 pixels). Minimal Graphite connecting lines. Useful for dense hierarchies in constrained spaces. Maintains expand/collapse functionality with smaller chevrons in dark mode.

**Interactive Tree**
Enhanced variant with drag-to-reorder, inline editing, add/delete actions per node. Shows drag handle on hover in Steel color, edit icon in trailing position. Supports restructuring hierarchy through drag and drop. Useful for user-managed hierarchies in dark interface.

**Checkbox Tree**
Multi-select variant with checkboxes before each node. Supports parent-child selection relationships: selecting parent selects all children, indeterminate state when some children selected. Checkboxes use Cyan checked state for visibility in dark mode.

### Size Options

**Small**
- Node padding: 6 pixels vertical, 8 pixels horizontal
- Font size: 13 pixels
- Icon size: 16 pixels
- Chevron size: 12 pixels
- Indentation: 16 pixels per level
- Use case: Sidebar navigation, compact widgets

**Medium (Default)**
- Node padding: 10 pixels vertical, 12 pixels horizontal
- Font size: 15 pixels
- Icon size: 20 pixels
- Chevron size: 16 pixels
- Indentation: 24 pixels per level
- Use case: Standard content areas, main views

**Large**
- Node padding: 14 pixels vertical, 16 pixels horizontal
- Font size: 16 pixels
- Icon size: 24 pixels
- Chevron size: 20 pixels
- Indentation: 32 pixels per level
- Use case: Touch-optimized interfaces, accessibility focus

### Color Tokens

| Element | Dark Mode | Light Mode Reference | Purpose |
|---------|-----------|---------------------|----------|
| Tree Background | Void (#0F1114) | Pure White (#FFFFFF) | Container background |
| Node Background Default | Void (#0F1114) | Pure White (#FFFFFF) | Individual node background |
| Node Background Hover | Dusk (#1E3A5F) | Ice (#E0F2FE) | Interactive feedback |
| Node Background Selected | Navy (#0C2D48) | Sky (#BAE6FD) | Selected node state |
| Node Text | Platinum (#E8EAED) | Charcoal (#2C3E50) | Node label text |
| Node Text Muted | Silver (#CBD5E1) | Slate (#475569) | Secondary info, counts |
| Chevron Default | Silver (#CBD5E1) | Slate (#475569) | Collapse/expand indicator |
| Chevron Active | Cyan (#22D3EE) | Ocean (#0EA5E9) | Hovered or focused chevron |
| Icon Default | Silver (#CBD5E1) | Slate (#475569) | Node type icons |
| Icon Parent | Cyan (#22D3EE) | Ocean (#0EA5E9) | Parent node icons |
| Connecting Lines | Graphite (#374151) 1px | Ash (#E2E8F0) 1px | Hierarchy lines |
| Checkbox Unchecked Border | Graphite (#374151) | Ash (#E2E8F0) | Checkbox border |
| Checkbox Checked Background | Cyan (#22D3EE) | Ocean (#0EA5E9) | Checked state |
| Checkbox Indeterminate | Cyan (#22D3EE) | Ocean (#0EA5E9) | Partial selection |
| Drag Handle | Steel (#4A5568) | Mist (#94A3B8) | Reorder indicator |
| Focus Ring | Cyan (#22D3EE) 2px | Ocean (#0EA5E9) 2px | Keyboard focus indicator |

## 🔄 States & Behaviors

### Default State (Collapsed Parent)
**Visual Change:** Parent node displays chevron right icon in Silver, node icon (folder, category) in Cyan, Platinum label text, and optional badge showing child count. No child nodes visible. Connecting line extends down from node if siblings exist below in Graphite. Void background provides comfortable viewing.

**Trigger:** Initial render with collapsed nodes, manual collapse action

**Duration:** Persistent until node expanded

**Tokens Used:**
- Background: surface-primary-dark (void)
- Text: text-heading-dark (platinum)
- Icon: icon-default-dark (silver) for chevron, icon-parent-dark (cyan) for folder
- Border: border-default-dark (graphite) for connecting lines

### Expanded Parent State
**Visual Change:** Chevron rotates 90 degrees clockwise to point down in Silver. Child nodes appear below parent, indented 24 pixels on Void background. Connecting line extends down to last child in Graphite. Parent background remains Void. Children list expands with 200ms ease-out animation.

**Trigger:** Click chevron, keyboard Right arrow on focused node, programmatic expansion

**Duration:** Persistent until node collapsed, 200ms expand animation

**Tokens Used:**
- Icon: icon-default-dark (silver) for chevron down
- Animation: expand-collapse 200ms ease-out
- Background: surface-primary-dark (void) unchanged

### Node Hover State
**Visual Change:** Hovered node background transitions to Dusk blue tint. Cursor changes to pointer. Chevron changes to Cyan blue for high visibility. Optional trailing action icons (edit, delete, add child) appear on right edge in Silver. Maintains indentation and hierarchy structure.

**Trigger:** Mouse pointer enters node boundary

**Duration:** Instant on enter, 150ms fade out on leave

**Tokens Used:**
- Background: surface-hover-dark (dusk)
- Icon: icon-active-dark (cyan) for chevron
- Icon: icon-secondary-dark (silver) for action buttons

### Node Selected State
**Visual Change:** Selected node background changes to Navy blue tint. Node icon changes to Cyan blue (if parent) or remains Silver (if leaf). Text remains Platinum for readability. Selected state persists and scrolls into view if needed. Connecting lines remain visible in Graphite.

**Trigger:** Click on node, keyboard Enter/Space on focused node

**Duration:** Persistent until another node selected

**Tokens Used:**
- Background: surface-selected-dark (navy)
- Text: text-heading-dark (platinum) unchanged
- Icon: icon-parent-dark (cyan) for selected parent

### Node Focus State
**Visual Change:** 2 pixel Cyan blue border appears around focused node, offset 2 pixels inside node boundary. Focus ring doesn't disrupt layout or indentation. Works alongside selected state. Highly visible keyboard navigation indicator against dark background.

**Trigger:** Keyboard Tab to tree, Arrow key navigation between nodes

**Duration:** Persistent until focus moves to another node

**Tokens Used:**
- Border: border-focus-dark (cyan) 2px
- Background: maintains current state (default/hover/selected)

### Checkbox Selected State (Multi-select)
**Visual Change:** Checkbox before node changes from unchecked (Graphite border, Void fill) to checked (Cyan background, Void checkmark). If parent selected, all descendant checkboxes automatically check with Cyan. Parent checkbox shows indeterminate state (Cyan dash) when some but not all children selected.

**Trigger:** Click checkbox, keyboard Space on focused node

**Duration:** Persistent until unchecked or parent state changes

**Tokens Used:**
- Checkbox: control-checked-dark (cyan background, void checkmark)
- Checkbox: control-indeterminate-dark (cyan background, void dash)
- Background: surface-primary-dark (void) unchanged

### Loading State (Lazy Load)
**Visual Change:** Expanding parent shows loading spinner icon in place of chevron. Gray spinning icon at 20 pixels diameter in Steel color. Node text appears muted in Silver. After load, spinner replaces with chevron down and children appear on Void background.

**Trigger:** Expand node with lazy-loaded children, before data fetched

**Duration:** Until children load successfully or error occurs

**Tokens Used:**
- Icon: icon-muted-dark (steel) for spinner
- Animation: spin 1000ms linear infinite
- Text: text-primary-dark (silver) for muted appearance

### Dragging State (Interactive Tree)
**Visual Change:** Dragged node appears semi-transparent at 60% opacity, lifted with shadow against dark background. Original position shows dotted outline placeholder in Steel. Valid drop targets highlight with Mint green border. Invalid drop targets show Coral border. Connecting lines adjust during drag.

**Trigger:** Mouse down on drag handle, drag node with mouse

**Duration:** Until mouse released to drop or drag cancelled

**Tokens Used:**
- Shadow: shadow-elevated-dark for dragged node
- Border: border-success-dark (mint) for valid target, border-error-dark (coral) for invalid
- Opacity: 60% for dragged node

### Empty State (No Children)
**Visual Change:** Expanded parent node with no children shows muted message "No items" indented below parent in Silver gray text. Parent node still displays as expanded (chevron down) but with empty child area on Void background. Minimum 32 pixels height for empty area.

**Trigger:** Expand parent node with zero children

**Duration:** Persistent until children added or node collapsed

**Tokens Used:**
- Text: text-secondary-dark (silver) at reduced opacity
- Background: surface-primary-dark (void)

### Error State (Load Failed)
**Visual Change:** Failed node expansion shows Coral error icon in place of chevron (softer than light mode Crimson). Error message "Failed to load" appears below node in Coral text. Retry button (secondary variant) appears inline. Node remains in attempt-to-expand state.

**Trigger:** Lazy load fails, network error, server error

**Duration:** Persistent until user triggers retry or collapses node

**Tokens Used:**
- Icon: icon-error-dark (coral)
- Text: text-error-dark (coral)
- Button: button-secondary-dark variant

## 📐 Layout & Spacing

**Internal Structure:**
- Node padding: 10 pixels vertical, 12 pixels horizontal (medium size)
- Indentation per level: 24 pixels (medium size)
- Chevron size: 16 pixels (medium size)
- Chevron margin right: 8 pixels before icon or text
- Node icon margin right: 8 pixels before label text
- Badge margin left: 8 pixels after label text
- Connecting line width: 1 pixel
- Connecting line position: 8 pixels from left edge of parent indentation
- Minimum node height: 40 pixels including padding (medium size)

**External Spacing:**
- Margin bottom: 24 pixels below tree for content separation
- Margin top: 16 pixels from preceding heading or content
- Side margins: 0 pixels (tree expands to container width)
- Clearance from adjacent components: 24 pixels minimum

**Sizing Constraints:**
- Minimum width: 240 pixels (accommodates 3 levels with typical text)
- Maximum width: 100% of container (responsive)
- Minimum node height: 40 pixels (medium size, accessibility)
- Maximum depth: 10 levels recommended (deeper requires horizontal scroll)
- Maximum nodes without virtualization: 500 nodes
- Label text: truncates with ellipsis if exceeds available width

**Responsive Behavior:**
- Desktop (1024px+): Full tree width, medium size, up to 10 levels
- Tablet (768-1023px): Full width, consider reducing max depth to 7 levels
- Mobile (<768px): Full width, large size, limit to 5 levels or horizontal scroll

## ♿ Accessibility Requirements

**Contrast Standards:**
- Desktop Target: 7:1 for node text in dark mode (Platinum on Void = 12.8:1)
- Desktop Minimum: 4.5:1 required (exceeds with 12.8:1)
- Mobile Target: 7:1 for node text maintained in dark mode
- Chevron contrast: Silver on Void = 9.8:1 excellent
- Icon contrast: Cyan on Void = 7.6:1 exceeds minimum
- Connecting lines: Graphite on Void = 4.1:1 meets 3:1 minimum
- Hover state: Dusk maintains 7.2:1 with Platinum text
- Selected state: Navy maintains 6.8:1 with Platinum text

**Keyboard Navigation:**
- **Tab:** Moves focus to tree, then to first node
- **Shift+Tab:** Reverse tab order, exits tree
- **Arrow Down:** Moves focus to next visible node (depth-first traversal)
- **Arrow Up:** Moves focus to previous visible node
- **Arrow Right:** Expands focused parent node, or moves to first child if already expanded
- **Arrow Left:** Collapses focused parent node, or moves to parent if already collapsed
- **Home:** Jumps to first node in tree (root)
- **End:** Jumps to last visible node in tree
- **Enter/Space:** Selects focused node or toggles checkbox
- **Asterisk (*):** Expands all sibling nodes at current level
- **Focus Indicators:** 2 pixel Cyan border highly visible against dark background

**Screen Reader Support:**
- **Tree Role:** Announced as "tree" or "tree grid" with item count
- **Tree Items:** Use role="treeitem" with aria-expanded for parents
- **Parent Nodes:** Announce "collapsed" or "expanded" state
- **Nesting Level:** Announce "level 1", "level 2", etc. via aria-level
- **Position Info:** Announce "item 1 of 5" via aria-posinset and aria-setsize
- **Selection:** Announce "selected" when node selected
- **Checkboxes:** Announce checked/unchecked/indeterminate states
- **Loading:** Announce "loading children" during lazy load
- **Empty:** Announce "no child items" for empty parents
- **Dark Mode:** Screen reader does not announce color scheme, behavior identical

**Touch Target Standards:**
- Desktop minimum: 32 pixels node height for mouse precision
- Mobile minimum: 48 pixels node height for finger tap accuracy
- Chevron touch area: extends to 32 pixels minimum even if icon smaller
- Checkbox touch area: 32 pixels minimum square
- Increase to large size (54 pixels) for primary mobile use cases
- Interactive area extends to left edge for full node selection

## 🎯 Usage Rules

### Mandatory Rules

1. **Use semantic tree roles** (role="tree", role="treeitem") or appropriate ARIA attributes
2. **Provide chevron indicators** for all parent nodes, never hide expand/collapse affordance
3. **Maintain consistent indentation** at 24 pixels per level (medium size)
4. **Show connecting lines** for visual hierarchy clarity (optional for minimal designs)
5. **Include aria-expanded** attribute on all parent nodes
6. **Provide aria-level** to indicate nesting depth for screen readers
7. **Limit tree depth** to 10 levels maximum for usability
8. **Show loading state** during lazy load operations
9. **Ensure 7:1 contrast** in dark mode for extended viewing comfort
10. **Test with reduced brightness** to verify readability in actual dark environments

### Best Practices

**Do:**
- Use consistent icons for node types (Cyan folder for parent, Silver document for leaf)
- Display parent-child relationships with Graphite connecting lines
- Show child count badges on collapsed parents ("3 items")
- Provide keyboard navigation for all tree operations
- Persist expanded/collapsed state in session storage
- Lazy load children for nodes with 100+ descendants
- Highlight search matches and expand ancestor nodes
- Use checkbox tree with Cyan checkboxes for multi-select operations
- Provide "Expand all" and "Collapse all" actions for large trees
- Sort nodes alphabetically or by custom order within each level
- Use Cyan for active elements (chevrons, icons, focus) for high visibility
- Test on actual terminals/displays used in production environment

**Don't:**
- Don't hide chevrons on parent nodes (confuses which nodes are expandable)
- Don't exceed 10 levels of nesting (use breadcrumbs or separate views)
- Don't use tree for flat single-level lists (use list component)
- Don't make entire node clickable if checkbox present (conflicts with selection)
- Don't allow circular references (parent as its own descendant)
- Don't load all children for extremely large trees (use lazy loading)
- Don't use inconsistent indentation across levels
- Don't remove focus indicators during keyboard navigation
- Don't use pure white text in dark mode (causes eye strain)
- Don't use harsh bright colors for connecting lines

### Decision Matrix

| Scenario | Use Tree (Dark) | Use Alternative | Reason |
|----------|-----------------|-----------------|--------|
| Night shift operations | ✓ | - | Reduces eye strain |
| Bill of materials hierarchy | ✓ | - | Perfect use case |
| Organization chart | ✓ | - | Natural parent-child structure |
| File/folder structure | ✓ | - | Classic tree pattern |
| Flat list without nesting | - | List component (dark) | No hierarchy needed |
| Multi-column product data | - | Data-grid (dark) | Tabular structure better |
| Simple navigation menu | - | List component (dark) | Unnecessary complexity |
| Bright outdoor use | - | Light mode tree | Dark mode reduces visibility |
| 24/7 manufacturing floor | ✓ | - | Comfortable for all shifts |
| 1000+ nodes | ✓ with virtualizer | - | Needs performance optimization |

## 📱 Platform-Specific Adaptations

### Desktop (1024px and above)
- Use medium size (40 pixels node height) for optimal density
- Enable hover states with Dusk tint for better interactivity feedback
- Display up to 10 levels of nesting comfortably
- Show Graphite connecting lines for clear hierarchy visualization
- Allow drag-to-reorder for interactive trees with Steel handles
- Support keyboard shortcuts (Arrow keys, *, Home/End)
- Display 20-30 nodes per viewport
- Increase contrast slightly for older monitors with poor black levels

### Tablet (768px - 1023px)
- Maintain medium size or increase to large for better touch targets
- Limit to 7 levels of nesting to prevent excessive indentation
- Increase chevron touch area to 48 pixels
- Consider hiding connecting lines for cleaner appearance
- Enable touch-friendly expand/collapse
- Display 15-20 nodes per viewport
- Dark mode particularly effective on OLED tablets for battery savings

### Mobile (<768px)
- Use large size (54 pixels node height) for touch accuracy
- Limit to 5 levels of nesting, provide breadcrumb navigation for deeper
- Increase all touch targets to 48 pixels minimum
- Hide connecting lines to maximize space
- Swipe gestures for expand/collapse (optional)
- Display 10-15 nodes per viewport
- Consider alternative visualization (expandable cards) for complex hierarchies
- Dark mode reduces battery consumption on OLED/AMOLED screens

### Light Mode Fallback
- Provide system preference detection for auto dark/light switching
- Allow manual override in user settings
- Maintain identical layout and spacing in both modes
- Ensure all interactive states have equivalent contrast in both modes
- Test transitions between modes for smooth color shifts

## 🏭 ERP-Specific Guidelines

### Bill of Materials (Night Shift)
**Context:** Product detail view displays hierarchical BOM during evening manufacturing operations with assemblies, subassemblies, and components. Shows part numbers, quantities, and costs. Users expand to see breakdown, copy structure, or edit quantities. 5-7 levels deep. Dark mode reduces eye fatigue during extended use.

**Variant:** Default tree with Graphite connecting lines

**Size:** Medium (40 pixels node height)

**Node Structure:**
- Chevron: Right (collapsed) or down (expanded) in Silver
- Icon: Cyan folder for assemblies, Silver document for components
- Label: Part number and description in Platinum ("A-1000 - Main Assembly")
- Trailing: Quantity badge ("Qty: 2") and cost ("$45.00") in Silver

**Interactions:**
- Click Cyan chevron to expand/collapse
- Click node to select with Navy background and show details in side panel
- Hover shows edit icon in Silver for inline quantity adjustment
- Right-click for context menu (copy, paste, delete subtree)

**Placement:** Main content area, left panel, 600 pixels width

### Organization Structure (24/7 Operations)
**Context:** Admin interface displays company org chart on 24/7 terminals with departments, teams, and employees. Shows reporting hierarchy with manager-subordinate relationships. Users navigate structure to view details or assign permissions. 4-5 levels deep. Dark mode used consistently across all shifts.

**Variant:** Checkbox tree with Cyan checkboxes for permission assignment

**Size:** Medium (40 pixels node height)

**Node Structure:**
- Checkbox: Cyan when checked for multi-select permission assignment
- Chevron: Right (collapsed) or down (expanded) in Silver
- Icon: Cyan building for departments, folder for teams, user avatar for employees
- Label: Name in Platinum ("Engineering Department", "Frontend Team", "John Smith")
- Trailing: Employee count badge for departments/teams ("24 people") in Silver

**Interactions:**
- Check Cyan box to select for permission assignment (parent selection cascades to children)
- Click Silver chevron to expand/collapse
- Click node to view details with Navy background
- Indeterminate Cyan checkbox state when some children selected

**Placement:** Permission assignment modal, 500 pixels width, centered

### Inventory Categories (Dark Sidebar)
**Context:** Inventory management displays product taxonomy in dark sidebar from main categories to subcategories to SKUs. Users navigate categories to find products, filter inventory reports, or reorganize taxonomy. 3-5 levels deep. Dark mode essential for extended viewing.

**Variant:** Interactive tree with drag-to-reorder using Steel handles

**Size:** Medium (40 pixels node height)

**Node Structure:**
- Drag handle: Appears on hover in Steel for reordering
- Chevron: Right (collapsed) or down (expanded) in Silver
- Icon: Cyan folder for categories, Silver box for SKUs
- Label: Category or SKU name in Platinum
- Trailing: Item count badge ("145 SKUs") in Silver and edit icon

**Interactions:**
- Drag Steel handle to reorder nodes within same parent
- Click Silver chevron to expand/collapse
- Click node with Navy background to filter inventory view by category
- Hover shows edit and delete icons in Silver
- Lazy load SKUs when category expanded (100+ SKUs per category)

**Placement:** Left sidebar panel, 300 pixels width, full height

### Manufacturing Process (Evening Shift)
**Context:** Production setup displays manufacturing process hierarchy during evening shift with main operations, sub-operations, and work steps. Shows estimated times and resources. Users configure process flow and assign resources. 3-4 levels deep. Dark mode comfortable for all shifts.

**Variant:** Default tree with badges

**Size:** Medium (40 pixels node height)

**Node Structure:**
- Chevron: Right (collapsed) or down (expanded) in Silver
- Icon: Cyan cog for operations, Silver task for steps
- Label: Operation or step name in Platinum ("Assembly", "Install Component A")
- Trailing: Duration badge ("45 min") and resource badge ("Line A") in Silver

**Interactions:**
- Click Silver chevron to expand/collapse
- Click node to select with Navy background and configure in right panel
- Hover shows duration and resource info
- Read-only structure (no drag-to-reorder)

**Placement:** Process configuration view, left panel, 500 pixels width

### Quality Checklist (Low-Light Lab)
**Context:** QC inspection interface displays hierarchical checklist in dimly-lit laboratory with main criteria, sub-criteria, and measurement points. Inspectors expand sections and mark pass/fail for each point. 3 levels deep. Dark mode essential for eye comfort in controlled lighting.

**Variant:** Checkbox tree with Cyan checkboxes and status icons

**Size:** Large (54 pixels node height) for touch-screen use

**Node Structure:**
- Checkbox: Cyan when checked for pass/fail marking
- Chevron: Right (collapsed) or down (expanded) in Silver
- Icon: Cyan clipboard for criteria, Silver checkmark for points
- Label: Criteria or point description in Platinum
- Trailing: Status badge (Mint "Pass", Coral "Fail", Steel "Not checked")

**Interactions:**
- Check Cyan box to mark as pass
- Click Silver chevron to expand/collapse section
- Click node to view measurement details with Navy background
- Parent shows Cyan indeterminate when some children pass, all checked when all pass

**Placement:** Inspection tablet interface, full width, touch-optimized

## 🔗 Related Components

**Often Used Together:**
- **Icon (dark):** Node type indicators (folder, document, user, category)
- **Badge (dark):** Child counts, status indicators, metadata
- **Checkbox (dark):** Multi-select functionality with Cyan checked state
- **Button (dark):** Action buttons for add, delete, edit operations
- **Tooltip (dark):** Shows full text for truncated labels
- **Search-box (dark):** Filter tree nodes by label text
- **Breadcrumb (dark):** Shows path from root to selected node

**Alternative Components:**
- **List (dark):** For flat single-level data without hierarchy
- **Data-grid (dark):** For multi-column tabular data with grouping
- **Menu (dark):** For command hierarchies with keyboard shortcuts
- **Accordion (dark):** For simple 2-level collapsible sections
- **Card-grid (dark):** For image-heavy hierarchical content
- **Tree (light):** For bright environments or daytime operations

**Container Components:**
- **Panel (dark):** Wraps tree with header and footer sections
- **Split-view (dark):** Master-detail layout with tree as master
- **Card (dark):** Encloses tree in bordered container
- **Modal (dark):** Dialog containing tree for selection workflows
- **Drawer (dark):** Slide-out panel containing navigation tree

## 📊 Implementation Checklist

**Structure & Semantics:**
- [ ] Uses semantic tree roles (role="tree", role="treeitem")
- [ ] Parent nodes include aria-expanded="true" or "false"
- [ ] All nodes include aria-level indicating nesting depth
- [ ] Nodes include aria-posinset and aria-setsize for position info
- [ ] Selected nodes marked with aria-selected="true"

**Visual Design:**
- [ ] Selected appearance variant matches use case
- [ ] Appropriate size chosen for context (small/medium/large)
- [ ] Dark mode color tokens correctly applied
- [ ] Chevron icons in Silver clearly indicate collapsed/expanded state
- [ ] Indentation consistent at 24 pixels per level (medium)
- [ ] Connecting lines visible in Graphite and properly positioned
- [ ] Node icons appropriate for content type (Cyan for parents, Silver for leaves)
- [ ] Text uses Platinum instead of Charcoal

**Interactive States:**
- [ ] Hover state uses Dusk background instead of Ice
- [ ] Focus state shows visible 2 pixel Cyan border (not Ocean)
- [ ] Selected state uses Navy background instead of Sky
- [ ] Expand/collapse animates smoothly (200ms)
- [ ] Chevron changes to Cyan on hover for visibility
- [ ] Loading state shows Steel spinner during lazy load
- [ ] Empty state displays message in Silver for childless parents
- [ ] Error state uses Coral (not Crimson) with retry option

**Hierarchy Features:**
- [ ] Chevrons appear on all parent nodes in Silver/Cyan
- [ ] Children indent properly at each level on Void background
- [ ] Connecting lines in Graphite show parent-child relationships
- [ ] Child count badges display on collapsed parents
- [ ] Lazy loading implemented for large child sets
- [ ] Maximum depth limited to 10 levels

**Checkbox Tree (if applicable):**
- [ ] Checkboxes appear before chevron on all nodes
- [ ] Checkboxes use Cyan checked state for visibility
- [ ] Parent selection cascades to all descendants
- [ ] Indeterminate state shows Cyan dash when some children selected
- [ ] Unchecking parent unchecks all descendants
- [ ] Checking last child automatically checks parent

**Keyboard Navigation:**
- [ ] Arrow keys navigate between visible nodes
- [ ] Arrow Right expands parent, Arrow Left collapses
- [ ] Home/End jump to first/last visible node
- [ ] Enter/Space selects node or toggles checkbox
- [ ] Asterisk (*) expands all siblings at level
- [ ] Focus indicators visible in Cyan during navigation

**Accessibility:**
- [ ] Text contrast meets 7:1 minimum in dark mode (Platinum on Void = 12.8:1)
- [ ] Icon contrast meets 3:1 minimum (Silver on Void = 9.8:1)
- [ ] Focus indicators visible with Cyan color (high contrast)
- [ ] Screen reader announces tree structure, levels, expanded state
- [ ] Touch targets meet 48 pixels minimum on mobile
- [ ] Keyboard navigation fully functional

**Dark Mode Specific:**
- [ ] Avoids pure white text (#FFFFFF), uses Platinum/Silver instead
- [ ] Background uses Void (#0F1114) not pure black
- [ ] Connecting lines use Graphite (#374151) for subtle separation
- [ ] Interactive states use blue tints (Dusk, Navy) with appropriate contrast
- [ ] Active elements use Cyan for high visibility
- [ ] Drag handles use Steel instead of Mist
- [ ] Error states use Coral instead of Crimson
- [ ] Tested on actual display hardware used in production

**Responsive Behavior:**
- [ ] Desktop displays up to 10 levels comfortably
- [ ] Tablet reduces to 7 levels or provides horizontal scroll
- [ ] Mobile uses large size (54 pixels) for touch targets
- [ ] Mobile limits to 5 levels with breadcrumb navigation
- [ ] Connecting lines hidden on mobile if needed
- [ ] Dark mode maintains readability across all breakpoints

**ERP-Specific:**
- [ ] BOM displays part numbers, quantities, and costs in dark mode
- [ ] Organization structure supports permission assignment with Cyan checkboxes
- [ ] Inventory categories enable drag-to-reorder with Steel handles
- [ ] Manufacturing process shows durations and resources
- [ ] Quality checklist uses large size for touch screens in low light
- [ ] Icons appropriate for ERP context
- [ ] Night shift use cases tested in actual low-light conditions

**Performance:**
- [ ] Lazy loading for nodes with 100+ children
- [ ] Virtualization for trees with 500+ total nodes
- [ ] Expand/collapse animations performant
- [ ] Search functionality filters and expands matches
- [ ] State persistence in session storage
- [ ] Dark mode colors don't impact rendering performance

---
*Tree Component Specification (Dark Mode) | Framework-Agnostic | v1.0*