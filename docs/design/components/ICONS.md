# Icon Library Guide
## Fluent UI System Icons for SewERP

---

## 📋 Overview

SewERP Design System menggunakan **Fluent UI System Icons** sebagai library ikon eksklusif. Library ini dikembangkan oleh Microsoft dan menyediakan 2,000+ ikon dengan gaya konsisten, ukuran grid standar, dan dua variant (Regular & Filled) yang perfect untuk sistem berbasis Fluent Design.

**Penting:** Gunakan HANYA Fluent UI System Icons. **DILARANG** mencampur dengan Lucide, FontAwesome, Material Icons, Heroicons, atau emoji.

---

## 🎯 Why Fluent UI System Icons?

### 1. Design Consistency
- Dirancang khusus untuk Fluent Design System
- Optical sizing konsisten di semua ukuran
- Visual weight seimbang dengan Plus Jakarta Sans

### 2. Two Variants System
- **Regular:** Default state, outline style
- **Filled:** Active/selected state, solid fill
- Perfect untuk navigation active states

### 3. Size Grid
- 12px, 16px, 20px, 24px, 28px, 32px, 48px
- Aligned dengan 4px spacing grid
- Crisp rendering di semua ukuran

### 4. Open Source
- MIT License
- 2,000+ icons
- Actively maintained by Microsoft
- SVG format (scalable)

---

## 📦 Installation

### NPM Package

Install via package manager:
- Package: `@fluentui/svg-icons`
- Provides SVG assets and React components
- Tree-shakeable imports

### CDN (Development Only)

Available via CDN for quick prototyping.

⚠️ **Production:** Self-host icons untuk performance & reliability.

---

## 🎨 Icon Variants

### Regular (Outline)

**Usage:** Default state untuk semua komponen.

**Visual style:**
- Outline strokes
- Transparent interior
- 1.5px stroke weight
- Used for inactive/default states

**Example names:**
- Home24Regular
- Search20Regular
- Settings16Regular

### Filled (Solid)

**Usage:** Active/selected state (nav active, tab active, toggle on).

**Visual style:**
- Solid fill
- No strokes
- Used for active/selected states
- Higher visual weight

**Example names:**
- Home24Filled
- Search20Filled
- Settings16Filled

---

## 📐 Size Grid

### Standard Sizes

| Size | Usage |
|------|-------|
| **12px** | Status icons in badges, inline indicators |
| **16px** | Small buttons, inputs, table actions |
| **20px** | Sidebar nav, topbar, default button icons |
| **24px** | Mobile header, primary actions, page titles |
| **28px** | Large touch buttons |
| **32px** | Hero icons, empty states |
| **48px** | Splash screens, large empty states |

### Visual Guidelines

**12px icons:**
- Status badges only
- Paired with Caption 1 text (12px)
- Not standalone buttons

**16px icons:**
- Table row actions
- Input field icons
- Small buttons
- Compact UI elements

**20px icons:**
- Sidebar navigation (default)
- Topbar buttons
- Desktop standard size
- Button with text labels

**24px icons:**
- Mobile headers
- Primary action buttons
- Page section headers
- Touch-friendly size

---

## 🗺️ Icon Mapping (Lucide → Fluent)

Migrasi dari library lama ke Fluent UI System Icons:

### Navigation & Actions

| Old (Lucide) | Fluent Regular | Fluent Filled | Size |
|--------------|----------------|---------------|------|
| `LayoutDashboard` | `Home24Regular` | `Home24Filled` | 20 |
| `Users` | `People24Regular` | `People24Filled` | 20 |
| `ShoppingBag` | `ShoppingBag24Regular` | `ShoppingBag24Filled` | 20 |
| `Factory` | `Board24Regular` | `Board24Filled` | 20 |
| `ShieldCheck` | `ShieldCheckmark24Regular` | `ShieldCheckmark24Filled` | 20 |
| `CreditCard` | `Payment24Regular` | `Payment24Filled` | 20 |
| `Truck` | `VehicleTruck24Regular` | `VehicleTruck24Filled` | 20 |
| `UserCog` | `PersonSettings20Regular` | `PersonSettings20Filled` | 20 |
| `Search` | `Search24Regular` | - | 16/20 |
| `Menu` | `Navigation24Regular` | `Navigation24Filled` | 20 |

### UI Controls

| Old (Lucide) | Fluent Regular | Fluent Filled | Size |
|--------------|----------------|---------------|------|
| `Sun` | `WeatherSunny24Regular` | `WeatherSunny24Filled` | 20 |
| `Moon` | `WeatherMoon24Regular` | `WeatherMoon24Filled` | 20 |
| `Bell` | `Alert24Regular` | `Alert24Filled` | 20 |
| `ChevronDown` | `ChevronDown24Regular` | - | 16 |
| `Plus` | `Add24Regular` | `Add24Filled` | 16/20 |
| `X` | `Dismiss24Regular` | - | 16/20 |
| `Check` | `Checkmark24Regular` | - | 16 |
| `Filter` | `Filter24Regular` | `Filter24Filled` | 16 |

### File & Document

| Old (Lucide) | Fluent Regular | Fluent Filled | Size |
|--------------|----------------|---------------|------|
| `Printer` | `Print24Regular` | `Print24Filled` | 16/20 |
| `Download` | `ArrowDownload24Regular` | - | 16 |
| `UploadCloud` | `ArrowUpload24Regular` | - | 16 |
| `FileText` | `DocumentPdf24Regular` | - | 16 |
| `File` | `Document24Regular` | `Document24Filled` | 16 |
| `Folder` | `Folder24Regular` | `Folder24Filled` | 16 |

### Status & Feedback

| Old (Lucide) | Fluent Regular | Fluent Filled | Size |
|--------------|----------------|---------------|------|
| `AlertTriangle` | `Warning24Regular` | `Warning24Filled` | 16/24 |
| `CheckCircle2` | `CheckmarkCircle24Regular` | `CheckmarkCircle24Filled` | 16/20 |
| `XCircle` | `DismissCircle24Regular` | `DismissCircle24Filled` | 16/20 |
| `AlertCircle` | `ErrorCircle24Regular` | `ErrorCircle24Filled` | 16 |
| `Info` | `Info24Regular` | `Info24Filled` | 16 |
| `AlertOctagon` | `AlertUrgent24Regular` | `AlertUrgent24Filled` | 16/24 |

### Communication

| Old (Lucide) | Fluent Regular | Fluent Filled | Size |
|--------------|----------------|---------------|------|
| `MessageSquare` | `Chat24Regular` | `Chat24Filled` | 16/20 |
| `Mail` | `Mail24Regular` | `Mail24Filled` | 16 |
| `Phone` | `Phone24Regular` | `Phone24Filled` | 16 |
| `Send` | `Send24Regular` | `Send24Filled` | 16/20 |

### Data & Analytics

| Old (Lucide) | Fluent Regular | Fluent Filled | Size |
|--------------|----------------|---------------|------|
| `BarChart3` | `ChartMultiple24Regular` | - | 20 |
| `History` | `History24Regular` | `History24Filled` | 20 |
| `ClipboardList` | `ClipboardTaskListLtr24Regular` | `ClipboardTaskListLtr24Filled` | 20/24 |
| `ClipboardCheck` | `ClipboardCheckmark24Regular` | `ClipboardCheckmark24Filled` | 20 |

### Actions

| Old (Lucide) | Fluent Regular | Fluent Filled | Size |
|--------------|----------------|---------------|------|
| `Pencil` | `Edit24Regular` | `Edit24Filled` | 16 |
| `Trash2` | `Delete24Regular` | `Delete24Filled` | 16 |
| `Eye` | `Eye24Regular` | `Eye24Filled` | 16 |
| `Copy` | `Copy24Regular` | `Copy24Filled` | 16 |
| `Camera` | `Camera24Regular` | `Camera24Filled` | 20/24 |
| `ScanLine` | `QrCode24Regular` | - | 20/24 |
| `RefreshCw` | `ArrowSync24Regular` | - | 16 |

### Time & Calendar

| Old (Lucide) | Fluent Regular | Fluent Filled | Size |
|--------------|----------------|---------------|------|
| `Clock` | `Clock24Regular` | - | 16 |
| `Calendar` | `CalendarLtr24Regular` | `CalendarLtr24Filled` | 16 |

### Business

| Old (Lucide) | Fluent Regular | Fluent Filled | Size |
|--------------|----------------|---------------|------|
| `Receipt` | `Receipt24Regular` | `Receipt24Filled` | 16/20 |
| `DollarSign` | `Money24Regular` | `Money24Filled` | 16/20 |
| `Package` | `Box24Regular` | `Box24Filled` | 16/20 |
| `Building2` | `Building24Regular` | `Building24Filled` | 16 |

---

## 🎨 Usage Patterns

### React Component Pattern

**Navigation item with state:**
- Import both Regular and Filled variants
- Conditionally render based on active state
- Filled icon for active, Regular for inactive
- Icon appears before label text

### HTML + SVG Pattern

**Button with leading icon:**
- SVG element in `slot="start"` for leading position
- 20px icon with text label
- Label text: "Buat Pesanan"

**Icon-only button:**
- Requires `aria-label` for accessibility
- SVG has `aria-hidden="true"`
- 16px icon size for compact actions
- Label describes action: "Edit pesanan"

### Color Inheritance

Icons inherit text color automatically:
- Use `fill: currentColor` on SVG
- Icons adapt to parent text color
- Respects hover/active states
- No hardcoded colors needed

---

## 🏭 ERP Context Examples

### Desktop Topbar

**Theme toggle button:**
- Subtle appearance
- 20px icon (WeatherSunny or WeatherMoon)
- Aria-label: "Toggle theme"

**Notifications button:**
- 20px Alert icon
- Badge overlay showing count ("3")
- Aria-label: "Notifications"

**Profile menu:**
- Avatar with initials ("BS")
- 16px ChevronDown icon
- Aria-label: "User menu"

### Sidebar Navigation

**Navigation list structure:**
- Active item: 20px Filled icon
- Inactive items: 20px Regular icons
- Icon before text label

**Example items:**
- Dashboard (active): Home24Filled
- Pesanan: ShoppingBag24Regular
- Produksi: Board24Regular
- Inspeksi QC: ShieldCheckmark24Regular

### Order Table Actions

**Action button group:**
- View: Eye24Regular (16px)
- Edit: Edit24Regular (16px)
- Print: Print24Regular (16px)
- Each with descriptive aria-label

### Mobile Bottom Nav

**Tab buttons:**
- Active tab: 20px Filled icon
- Inactive tabs: 20px Regular icons
- Icon above text label
- Touch target: 48px minimum

**Example tabs:**
- Tugas (active): ClipboardTaskListLtr24Filled
- Antrean: Clock24Regular
- QC: ShieldCheckmark24Regular
- Riwayat: History24Regular

### Status Badges

**Badge composition:**
- 12px icon (Circle, CircleHalfFill, Airplane, Checkmark)
- Icon before text label
- Uppercase text

**Examples:**
- Draft: Circle12Regular + "DRAFT"
- Produksi: Circle12Filled + "PRODUKSI"
- QC: Circle12Filled + "QC"
- Dikirim: Airplane12Filled + "DIKIRIM"
- Terkirim: CheckmarkCircle12Filled + "TERKIRIM"

---

## ♿ Accessibility

### Icon-Only Buttons

**Wrong approach:**
- Button with only icon
- No accessible name
- Screen readers can't describe action

**Correct approach:**
- Add `aria-label` to button
- Add `aria-hidden="true"` to icon SVG
- Label describes action clearly
- Example: "Edit pesanan"

### Decorative Icons

**Icons with text labels:**
- Icon is decorative (visual enhancement)
- Text provides the information
- Add `aria-hidden="true"` to icon
- Screen reader reads text only

### Status Icons

**Status indicators:**
- Wrap in container with `role="status"`
- Icon has `aria-hidden="true"`
- Text describes status
- Example: "Pesanan berhasil disimpan"

---

## 🎭 Icon Variants Usage

### Navigation Items

**Pattern:**
- Define icon object with regular and filled properties
- Render filled variant when active
- Render regular variant when inactive
- Maintains visual consistency

**Example:**
- Home icon object: { regular, filled }
- Active state: Home24Filled
- Inactive state: Home24Regular

### Toggle States

**Theme toggle pattern:**
- Show moon icon when dark mode active
- Show sun icon when light mode active
- Both use Filled variant for visibility
- Aria-label describes resulting action

---

## 📚 Icon Library Resources

### Browse Icons
- [Fluent UI Icons Browser](https://aka.ms/fluentui-system-icons)
- Search by keyword, filter by size
- Copy SVG or React component code

### Package
- [NPM Package](https://www.npmjs.com/package/@fluentui/svg-icons)
- [GitHub Repository](https://github.com/microsoft/fluentui-system-icons)

### Design Assets
- [Figma Plugin](https://www.figma.com/community/plugin/1114921109256069785/Fluent-UI-Icons)
- Download all icons as SVG
- Sketch, Adobe XD libraries available

---

## ✅ Icon Checklist

### Before Using Icons:
- [ ] Install `@fluentui/svg-icons` package
- [ ] Use ONLY Fluent icons (no mixing)
- [ ] Choose correct size (12, 16, 20, 24)
- [ ] Use Regular for default, Filled for active
- [ ] Add `aria-hidden="true"` for decorative icons
- [ ] Add `aria-label` for icon-only buttons
- [ ] Let icon inherit `currentColor`
- [ ] Self-host SVG sprites for production

### Common Mistakes:
- ❌ Mixing icon libraries (Lucide + Fluent)
- ❌ Using wrong sizes (19px, 22px)
- ❌ Hardcoding fill colors
- ❌ Missing accessible names
- ❌ Using emoji as icons
- ❌ Using Filled for default state
- ❌ Using Regular for active state

---

## 🔧 Migration Strategy

Migrasi dari Lucide ke Fluent:

**Step 1: Find all icon imports**
- Search codebase for icon library imports
- Document which icons are used
- Note their contexts (navigation, actions, status)

**Step 2: Map to Fluent equivalents**
- Use mapping table above
- Find closest visual match
- Note size requirements
- Identify active/inactive states

**Step 3: Replace imports**
- Update import statements
- Change icon names
- Adjust sizes if needed
- Add variant logic (Regular/Filled)

**Step 4: Test thoroughly**
- Visual regression testing
- Accessibility audit
- Mobile touch target verification
- Screen reader testing

---

*Icon Library Guide | Fluent UI System Icons | Last updated: December 2026*