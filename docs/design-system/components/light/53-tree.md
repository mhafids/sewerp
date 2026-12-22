# Tree
> Hierarchical data structure with expandable/collapsible nodes for parent-child relationships

## 🎯 Purpose & Usage

**What it is:**
A hierarchical tree view component that displays nested parent-child relationships with expand/collapse controls, indentation levels, connecting lines, and node icons. Supports multi-level nesting, single or multi-select, drag-to-reorder, lazy loading, and search filtering. Each node can have children, icons, labels, badges, and trailing actions. Renders vertical list with indented child nodes appearing below expanded parents.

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

**When NOT to use:**
- Flat single-level lists without hierarchy (use list component)
- Multi-column tabular data (use table or data-grid)
- Simple navigation menus without nesting (use list component)
- Extremely deep hierarchies exceeding 10 levels (consider alternative visualization)
- Large datasets requiring pagination or sorting (use data-grid with grouping)
- Image-heavy content in grid layout (use card-grid)

**ERP Context:**
Bill of materials displays product assemblies with subassemblies and components in nested structure with quantities. Organization structure shows departments with teams and employees in reporting hierarchy. Inventory categories present product taxonomy from main categories to subcategories to individual SKUs. Manufacturing process tree displays production steps with sub-steps and operations. Quality checklist shows inspection criteria with sub-items and measurement points.

## 🎨 Visual Properties

### Appearance Variants

**Default Tree**
Standard hierarchical tree with expand/collapse arrows, indentation levels, connecting lines, and node icons. Children indent 24 pixels per level. Ash gray connecting lines show parent-child relationships. Chevron right icon (collapsed) or chevron down icon (expanded) before parent nodes. Pure White background.

**Compact Tree**
Reduced spacing variant with 16 pixels indentation per level and smaller text (13 pixels). Minimal connecting lines. Useful for dense hierarchies in constrained spaces. Maintains expand/collapse functionality with smaller chevrons.

**Interactive Tree**
Enhanced variant with drag-to-reorder, inline editing, add/delete actions per node. Shows drag handle on hover, edit icon in trailing position. Supports restructuring hierarchy through drag and drop. Useful for user-managed hierarchies.

**Checkbox Tree**
Multi-select variant with checkboxes before each node. Supports parent-child selection relationships: selecting parent selects all children, indeterminate state when some children selected. Useful for filtering, permission settings, or bulk operations.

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

| Element | Light Mode | Dark Mode | Purpose |
|---------|-----------|-----------|----------|
| Tree Background | Pure White (#FFFFFF) | Void (#0F1114) | Container background |
| Node Background Default | Pure White (#FFFFFF) | Void (#0F1114) | Individual node background |
| Node Background Hover | Ice (#E0F2FE) | Dusk (#1E3A5F) | Interactive feedback |
| Node Background Selected | Sky (#BAE6FD) | Navy (#0C2D48) | Selected node state |
| Node Text | Charcoal (#2C3E50) | Platinum (#E8EAED) | Node label text |
| Node Text Muted | Slate (#475569) | Silver (#CBD5E1) | Secondary info, counts |
| Chevron Default | Slate (#475569) | Silver (#CBD5E1) | Collapse/expand indicator |
| Chevron Active | Ocean (#0EA5E9) | Cyan (#22D3EE) | Hovered or focused chevron |
| Icon Default | Slate (#475569) | Silver (#CBD5E1) | Node type icons |
| Icon Parent | Ocean (#0EA5E9) | Cyan (#22D3EE) | Parent node icons |
| Connecting Lines | Ash (#E2E8F0) 1px | Graphite (#374151) 1px | Hierarchy lines |
| Checkbox Unchecked Border | Ash (#E2E8F0) | Graphite (#374151) | Checkbox border |
| Checkbox Checked Background | Ocean (#0EA5E9) | Cyan (#22D3EE) | Checked state |
| Checkbox Indeterminate | Ocean (#0EA5E9) | Cyan (#22D3EE) | Partial selection |
| Drag Handle | Mist (#94A3B8) | Steel (#4A5568) | Reorder indicator |
| Focus Ring | Ocean (#0EA5E9) 2px | Cyan (#22D3EE) 2px | Keyboard focus indicator |

## 🔄 States & Behaviors

### Default State (Collapsed Parent)
**Visual Change:** Parent node displays chevron right icon in Slate, node icon (folder, category), Charcoal label text, and optional badge showing child count. No child nodes visible. Connecting line extends down from node if siblings exist below. Pure White background.

**Trigger:** Initial render with collapsed nodes, manual collapse action

**Duration:** Persistent until node expanded

**Tokens Used:**
- Background: surface-primary (white)
- Text: text-heading (charcoal)
- Icon: icon-default (slate) for chevron, icon-parent (ocean) for folder
- Border: border-default (ash) for connecting lines

### Expanded Parent State
**Visual Change:** Chevron rotates 90 degrees clockwise to point down. Child nodes appear below parent, indented 24 pixels. Connecting line extends down to last child. Parent background remains Pure White. Children list expands with 200ms ease-out animation.

**Trigger:** Click chevron, keyboard Right arrow on focused node, programmatic expansion

**Duration:** Persistent until node collapsed, 200ms expand animation

**Tokens Used:**
- Icon: icon-default (slate) for chevron down
- Animation: expand-collapse 200ms ease-out
- Background: surface-primary (white) unchanged

### Node Hover State
**Visual Change:** Hovered node background transitions to Ice blue tint. Cursor changes to pointer. Chevron changes to Ocean blue. Optional trailing action icons (edit, delete, add child) appear on right edge. Maintains indentation and hierarchy structure.

**Trigger:** Mouse pointer enters node boundary

**Duration:** Instant on enter, 150ms fade out on leave

**Tokens Used:**
- Background: surface-hover (ice)
- Icon: icon-active (ocean) for chevron
- Icon: icon-secondary (slate) for action buttons

### Node Selected State
**Visual Change:** Selected node background changes to Sky blue tint. Node icon changes to Ocean blue (if parent) or remains Slate (if leaf). Text remains Charcoal for readability. Selected state persists and scrolls into view if needed. Connecting lines remain visible.

**Trigger:** Click on node, keyboard Enter/Space on focused node

**Duration:** Persistent until another node selected

**Tokens Used:**
- Background: surface-selected (sky)
- Text: text-heading (charcoal) unchanged
- Icon: icon-parent (ocean) for selected parent

### Node Focus State
**Visual Change:** 2 pixel Ocean blue border appears around focused node, offset 2 pixels inside node boundary. Focus ring doesn't disrupt layout or indentation. Works alongside selected state. Visible keyboard navigation indicator.

**Trigger:** Keyboard Tab to tree, Arrow key navigation between nodes

**Duration:** Persistent until focus moves to another node

**Tokens Used:**
- Border: border-focus (ocean) 2px
- Background: maintains current state (default/hover/selected)

### Checkbox Selected State (Multi-select)
**Visual Change:** Checkbox before node changes from unchecked (Ash border, white fill) to checked (Ocean background, white checkmark). If parent selected, all descendant checkboxes automatically check. Parent checkbox shows indeterminate state (Ocean dash) when some but not all children selected.

**Trigger:** Click checkbox, keyboard Space on focused node

**Duration:** Persistent until unchecked or parent state changes

**Tokens Used:**
- Checkbox: control-checked (ocean background, white checkmark)
- Checkbox: control-indeterminate (ocean background, white dash)
- Background: surface-primary (white) unchanged

### Loading State (Lazy Load)
**Visual Change:** Expanding parent shows loading spinner icon in place of chevron. Gray spinning icon at 20 pixels diameter. Node text appears muted in Slate. After load, spinner replaces with chevron down and children appear.

**Trigger:** Expand node with lazy-loaded children, before data fetched

**Duration:** Until children load successfully or error occurs

**Tokens Used:**
- Icon: icon-muted (mist) for spinner
- Animation: spin 1000ms linear infinite
- Text: text-primary (slate) for muted appearance

### Dragging State (Interactive Tree)
**Visual Change:** Dragged node appears semi-transparent at 60% opacity, lifted with shadow. Original position shows dotted outline placeholder. Valid drop targets highlight with Mint green border. Invalid drop targets show Crimson border. Connecting lines adjust during drag.

**Trigger:** Mouse down on drag handle, drag node with mouse

**Duration:** Until mouse released to drop or drag cancelled

**Tokens Used:**
- Shadow: shadow-elevated for dragged node
- Border: border-success (mint) for valid target, border-error (crimson) for invalid
- Opacity: 60% for dragged node

### Empty State (No Children)
**Visual Change:** Expanded parent node with no children shows muted message "No items" indented below parent in Slate gray text. Parent node still displays as expanded (chevron down) but with empty child area. Minimum 32 pixels height for empty area.

**Trigger:** Expand parent node with zero children

**Duration:** Persistent until children added or node collapsed

**Tokens Used:**
- Text: text-secondary (slate) at reduced opacity
- Background: surface-primary (white)

### Error State (Load Failed)
**Visual Change:** Failed node expansion shows Crimson error icon in place of chevron. Error message "Failed to load" appears below node in Crimson text. Retry button (secondary variant) appears inline. Node remains in attempt-to-expand state.

**Trigger:** Lazy load fails, network error, server error

**Duration:** Persistent until user triggers retry or collapses node

**Tokens Used:**
- Icon: icon-error (crimson)
- Text: text-error (crimson)
- Button: button-secondary variant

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
- Desktop Target: 4.5:1 for node text (Charcoal on White = 11.5:1)
- Desktop Minimum: 3:1 for icons and lines (Slate on White = 8.2:1)
- Mobile Target: 7:1 for node text (exceeds with 11.5:1)
- Chevron contrast: Slate on White = 8.2:1 exceeds requirements
- Connecting lines: Ash on White = 3.4:1 meets 3:1 minimum
- Hover state: Ice maintains 4.8:1 with Charcoal text
- Selected state: Sky maintains 4.6:1 with Charcoal text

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
- **Focus Indicators:** 2 pixel Ocean blue border visible on focused node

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

### Best Practices

**Do:**
- Use consistent icons for node types (folder for parent, document for leaf)
- Display parent-child relationships with connecting lines
- Show child count badges on collapsed parents ("3 items")
- Provide keyboard navigation for all tree operations
- Persist expanded/collapsed state in session storage
- Lazy load children for nodes with 100+ descendants
- Highlight search matches and expand ancestor nodes
- Use checkbox tree for multi-select operations
- Provide "Expand all" and "Collapse all" actions for large trees
- Sort nodes alphabetically or by custom order within each level

**Don't:**
- Don't hide chevrons on parent nodes (confuses which nodes are expandable)
- Don't exceed 10 levels of nesting (use breadcrumbs or separate views)
- Don't use tree for flat single-level lists (use list component)
- Don't make entire node clickable if checkbox present (conflicts with selection)
- Don't allow circular references (parent as its own descendant)
- Don't load all children for extremely large trees (use lazy loading)
- Don't use inconsistent indentation across levels
- Don't remove focus indicators during keyboard navigation

### Decision Matrix

| Scenario | Use Tree | Use Alternative | Reason |
|----------|----------|-----------------|--------|
| Bill of materials hierarchy | ✓ | - | Perfect use case |
| Organization chart | ✓ | - | Natural parent-child structure |
| File/folder structure | ✓ | - | Classic tree pattern |
| Flat list without nesting | - | List component | No hierarchy needed |
| Multi-column product data | - | Data-grid | Tabular structure better |
| Simple navigation menu | - | List component | Unnecessary complexity |
| Category taxonomy | ✓ | - | Nested categories |
| Decision flow | ✓ | - | Branching logic |
| 1000+ nodes | ✓ with virtualizer | - | Needs performance optimization |
| Extremely deep (15+ levels) | - | Alternative UI | Too deep for usability |

## 📱 Platform-Specific Adaptations

### Desktop (1024px and above)
- Use medium size (40 pixels node height) for optimal density
- Enable hover states for better interactivity feedback
- Display up to 10 levels of nesting comfortably
- Show connecting lines for clear hierarchy visualization
- Allow drag-to-reorder for interactive trees
- Support keyboard shortcuts (Arrow keys, *, Home/End)
- Display 20-30 nodes per viewport

### Tablet (768px - 1023px)
- Maintain medium size or increase to large for better touch targets
- Limit to 7 levels of nesting to prevent excessive indentation
- Increase chevron touch area to 48 pixels
- Consider hiding connecting lines for cleaner appearance
- Enable touch-friendly expand/collapse
- Display 15-20 nodes per viewport

### Mobile (<768px)
- Use large size (54 pixels node height) for touch accuracy
- Limit to 5 levels of nesting, provide breadcrumb navigation for deeper
- Increase all touch targets to 48 pixels minimum
- Hide connecting lines to maximize space
- Swipe gestures for expand/collapse (optional)
- Display 10-15 nodes per viewport
- Consider alternative visualization (expandable cards) for complex hierarchies

### Dark Mode Adaptations
- Tree background changes to Void
- Node backgrounds use Void with Midnight for hover
- Node text uses Platinum instead of Charcoal
- Chevrons and icons use Silver instead of Slate
- Active chevrons use Cyan instead of Ocean
- Parent icons use Cyan instead of Ocean
- Connecting lines use Graphite instead of Ash
- Selected nodes use Navy background instead of Sky
- Checkboxes use Cyan instead of Ocean when checked
- Focus rings use Cyan instead of Ocean
- Maintain 7:1+ contrast ratios for text readability

## 🏭 ERP-Specific Guidelines

### Bill of Materials
**Context:** Product detail view displays hierarchical BOM with assemblies, subassemblies, and components. Shows part numbers, quantities, and costs. Users expand to see breakdown, copy structure, or edit quantities. 5-7 levels deep.

**Variant:** Default tree with connecting lines

**Size:** Medium (40 pixels node height)

**Node Structure:**
- Chevron: Right (collapsed) or down (expanded)
- Icon: Ocean folder for assemblies, Slate document for components
- Label: Part number and description ("A-1000 - Main Assembly")
- Trailing: Quantity badge ("Qty: 2") and cost ("$45.00")

**Interactions:**
- Click chevron to expand/collapse
- Click node to select and show details in side panel
- Hover shows edit icon for inline quantity adjustment
- Right-click for context menu (copy, paste, delete subtree)

**Placement:** Main content area, left panel, 600 pixels width

### Organization Structure
**Context:** Admin interface displays company org chart with departments, teams, and employees. Shows reporting hierarchy with manager-subordinate relationships. Users navigate structure to view details or assign permissions. 4-5 levels deep.

**Variant:** Checkbox tree for permission assignment

**Size:** Medium (40 pixels node height)

**Node Structure:**
- Checkbox: For multi-select permission assignment
- Chevron: Right (collapsed) or down (expanded)
- Icon: Ocean building for departments, folder for teams, user avatar for employees
- Label: Name ("Engineering Department", "Frontend Team", "John Smith")
- Trailing: Employee count badge for departments/teams ("24 people")

**Interactions:**
- Check box to select for permission assignment (parent selection cascades to children)
- Click chevron to expand/collapse
- Click node to view details
- Indeterminate checkbox state when some children selected

**Placement:** Permission assignment modal, 500 pixels width, centered

### Inventory Categories
**Context:** Inventory management displays product taxonomy from main categories to subcategories to SKUs. Users navigate categories to find products, filter inventory reports, or reorganize taxonomy. 3-5 levels deep.

**Variant:** Interactive tree with drag-to-reorder

**Size:** Medium (40 pixels node height)

**Node Structure:**
- Drag handle: Appears on hover for reordering (Mist icon)
- Chevron: Right (collapsed) or down (expanded)
- Icon: Ocean folder for categories, Slate box for SKUs
- Label: Category or SKU name
- Trailing: Item count badge ("145 SKUs") and edit icon

**Interactions:**
- Drag handle to reorder nodes within same parent
- Click chevron to expand/collapse
- Click node to filter inventory view by category
- Hover shows edit and delete icons
- Lazy load SKUs when category expanded (100+ SKUs per category)

**Placement:** Left sidebar panel, 300 pixels width, full height

### Manufacturing Process
**Context:** Production setup displays manufacturing process hierarchy with main operations, sub-operations, and work steps. Shows estimated times and resources. Users configure process flow and assign resources. 3-4 levels deep.

**Variant:** Default tree with badges

**Size:** Medium (40 pixels node height)

**Node Structure:**
- Chevron: Right (collapsed) or down (expanded)
- Icon: Ocean cog for operations, Slate task for steps
- Label: Operation or step name ("Assembly", "Install Component A")
- Trailing: Duration badge ("45 min") and resource badge ("Line A")

**Interactions:**
- Click chevron to expand/collapse
- Click node to select and configure in right panel
- Hover shows duration and resource info
- Read-only structure (no drag-to-reorder)

**Placement:** Process configuration view, left panel, 500 pixels width

### Quality Checklist
**Context:** QC inspection interface displays hierarchical checklist with main criteria, sub-criteria, and measurement points. Inspectors expand sections and mark pass/fail for each point. 3 levels deep.

**Variant:** Checkbox tree with status icons

**Size:** Large (54 pixels node height) for touch-screen use

**Node Structure:**
- Checkbox: For pass/fail marking
- Chevron: Right (collapsed) or down (expanded)
- Icon: Ocean clipboard for criteria, Slate checkmark for points
- Label: Criteria or point description
- Trailing: Status badge (Matcha "Pass", Crimson "Fail", Mist "Not checked")

**Interactions:**
- Check box to mark as pass
- Click chevron to expand/collapse section
- Click node to view measurement details
- Parent shows indeterminate when some children pass, all checked when all pass

**Placement:** Inspection tablet interface, full width, touch-optimized

## 🔗 Related Components

**Often Used Together:**
- **Icon:** Node type indicators (folder, document, user, category)
- **Badge:** Child counts, status indicators, metadata
- **Checkbox:** Multi-select functionality in checkbox tree variant
- **Button:** Action buttons for add, delete, edit operations
- **Tooltip:** Shows full text for truncated labels
- **Search-box:** Filter tree nodes by label text
- **Breadcrumb:** Shows path from root to selected node

**Alternative Components:**
- **List:** For flat single-level data without hierarchy
- **Data-grid:** For multi-column tabular data with grouping
- **Menu:** For command hierarchies with keyboard shortcuts
- **Accordion:** For simple 2-level collapsible sections
- **Card-grid:** For image-heavy hierarchical content

**Container Components:**
- **Panel:** Wraps tree with header and footer sections
- **Split-view:** Master-detail layout with tree as master
- **Card:** Encloses tree in bordered container
- **Modal:** Dialog containing tree for selection workflows
- **Drawer:** Slide-out panel containing navigation tree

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
- [ ] Color tokens correctly applied for light and dark modes
- [ ] Chevron icons clearly indicate collapsed/expanded state
- [ ] Indentation consistent at 24 pixels per level (medium)
- [ ] Connecting lines visible and properly positioned
- [ ] Node icons appropriate for content type

**Interactive States:**
- [ ] Hover state implemented with Ice background
- [ ] Focus state shows visible 2 pixel Ocean border
- [ ] Selected state persists with Sky background
- [ ] Expand/collapse animates smoothly (200ms)
- [ ] Chevron rotates 90 degrees on expand
- [ ] Loading state shows spinner during lazy load
- [ ] Empty state displays message for childless parents
- [ ] Error state shows retry option for failed loads

**Hierarchy Features:**
- [ ] Chevrons appear on all parent nodes
- [ ] Children indent properly at each level
- [ ] Connecting lines show parent-child relationships
- [ ] Child count badges display on collapsed parents
- [ ] Lazy loading implemented for large child sets
- [ ] Maximum depth limited to 10 levels

**Checkbox Tree (if applicable):**
- [ ] Checkboxes appear before chevron on all nodes
- [ ] Parent selection cascades to all descendants
- [ ] Indeterminate state shows when some children selected
- [ ] Unchecking parent unchecks all descendants
- [ ] Checking last child automatically checks parent

**Keyboard Navigation:**
- [ ] Arrow keys navigate between visible nodes
- [ ] Arrow Right expands parent, Arrow Left collapses
- [ ] Home/End jump to first/last visible node
- [ ] Enter/Space selects node or toggles checkbox
- [ ] Asterisk (*) expands all siblings at level
- [ ] Focus indicators visible during navigation

**Accessibility:**
- [ ] Text contrast meets 4.5:1 minimum (Charcoal on White = 11.5:1)
- [ ] Icon contrast meets 3:1 minimum (Slate on White = 8.2:1)
- [ ] Focus indicators visible and meet 2 pixel minimum
- [ ] Screen reader announces tree structure, levels, expanded state
- [ ] Touch targets meet 48 pixels minimum on mobile
- [ ] Keyboard navigation fully functional

**Responsive Behavior:**
- [ ] Desktop displays up to 10 levels comfortably
- [ ] Tablet reduces to 7 levels or provides horizontal scroll
- [ ] Mobile uses large size (54 pixels) for touch targets
- [ ] Mobile limits to 5 levels with breadcrumb navigation
- [ ] Connecting lines hidden on mobile if needed

**ERP-Specific:**
- [ ] BOM displays part numbers, quantities, and costs
- [ ] Organization structure supports permission assignment
- [ ] Inventory categories enable drag-to-reorder
- [ ] Manufacturing process shows durations and resources
- [ ] Quality checklist uses large size for touch screens
- [ ] Icons appropriate for ERP context

**Performance:**
- [ ] Lazy loading for nodes with 100+ children
- [ ] Virtualization for trees with 500+ total nodes
- [ ] Expand/collapse animations performant
- [ ] Search functionality filters and expands matches
- [ ] State persistence in session storage

---
*Tree Component Specification | Framework-Agnostic | v1.0*