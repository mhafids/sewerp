# Main Content Layout - Light Mode

## Overview
Area konten utama (main content) untuk Desktop dalam light mode. Area ini menampilkan dashboard dengan KPI cards, funnel pipeline, dan widgets data.

## Screen Reference
- **Source**: Desktop screen (Light Mode)
- **Frame ID**: 33 (Dashboard)
- **Dimensions**: 1200×844px
- **Position**: x=240 (after sidebar), y=48 (below header)

## Layout Context
Main content area berada dalam layout 3-kolom:
- **Header**: 1440×48px, fixed top (glassmorphism) - [See header-light.md](./header-light.md)
- **Sidebar**: 240×1924px, fixed left (glassmorphism) - [See sidebar-light.md](./sidebar-light.md)
- **Main Content**: 1200×844px, scrollable area

## Container Specifications

### Main Content Container
- **Width**: 1200px (viewport width - sidebar width)
- **Height**: Variable (content-driven, min 844px)
- **Background**: `#F3F3F3` (light gray page background)
- **Padding**: 32px (top, left, right, bottom)
- **Position**: Relative, starts at x=240px y=48px
- **Overflow**: Scroll vertical, hidden horizontal

## Content Structure

### 1. Page Header Section
**Position**: Top of main area
**Height**: 64px (including spacing)

#### Title (x=32, y=32)
- **Text**: "Ringkasan Bisnis"
- **Font**: Plus Jakarta Sans Semi Bold 24px
- **Color**: `#1A1A1A`
- **Letter spacing**: -0.24px (tight)
- **Size**: 400×32px

#### Subtitle (x=32, y=64)
- **Text**: "Periode: November 2026"
- **Font**: Plus Jakarta Sans Regular 14px
- **Color**: `#5C5C5C`
- **Size**: 300×20px

#### Date Filter (x=984, y=32) - Right aligned
- **Size**: 184×32px
- **Background**: `#FFFFFF`
- **Border**: 1px solid `#D1D1D1`
- **Border radius**: 4px
- **Padding**: 12px horizontal

**Filter Components**:
- Text: "30 Hari Terakhir", Regular 14px, `#1A1A1A`
- Chevron icon: 10.68×5.85px, `#5C5C5C`

---

### 2. KPI Cards Row
**Position**: y=104 (72px from top after header)
**Layout**: 4 columns, equal width with 16px gaps
**Total width**: 1136px (4 × 272px + 3 × 16px)

#### KPI Card Structure (All cards)
- **Size**: 272×132px
- **Background**: `#FFFFFF`
- **Border**: 1px solid `#E5E5E5`
- **Border radius**: 8px
- **Padding**: 20px
- **Effects**:
  - Drop shadow #1: `rgba(0,0,0,0.14)`, offset 0,1px, blur 2px
  - Drop shadow #2: `rgba(0,0,0,0.12)`, offset 0,0px, blur 2px

#### Card 1: Omset (x=32)
- **Label**: "OMSET BULAN INI"
  - Font: Plus Jakarta Sans Semi Bold 12px
  - Color: `#5C5C5C`
  - Letter spacing: 0.48px (tracked)
  - Position: y=20

- **Value**: "Rp 142.500.000"
  - Font: Noto Sans Mono Semi Bold 24px
  - Color: `#1A1A1A`
  - Feature: Tabular numbers (tnum)
  - Position: y=44

- **Badge**: "+14% vs bln lalu"
  - Size: 136×24px
  - Background: `#E8F7EE` (light green)
  - Border radius: 4px
  - Text: Plus Jakarta Sans Regular 12px, `#0F7B3F` (green)
  - Position: y=84

#### Card 2: Order Aktif (x=320)
- **Label**: "ORDER AKTIF"
- **Value**: "18 Pesanan"
  - Font: Plus Jakarta Sans Semi Bold 24px, `#1A1A1A`
- **Sub text**: "8 Jahit, 4 Sablon, 6 Lainnya"
  - Font: Plus Jakarta Sans Regular 12px, `#6B6B6B`
  - Position: y=84

#### Card 3: Bottleneck (x=608)
- **Label**: "BOTTLENECK WORKSHOP"
- **Value**: "3 SPK Tertahan"
  - Font: Plus Jakarta Sans Semi Bold 24px
  - Color: `#C42B1C` (red - alert)
- **Link**: "Cek Bottleneck"
  - Font: Plus Jakarta Sans Semi Bold 12px, `#C42B1C`
  - Icon: Arrow right 12×10.68px, `#C42B1C`
  - Position: y=84

#### Card 4: Piutang (x=896)
- **Label**: "PIUTANG BELUM LUNAS"
- **Value**: "Rp 38.200.000"
  - Font: Noto Sans Mono Semi Bold 24px, `#1A1A1A`
  - Tabular numbers
- **Link**: "Lihat Piutang"
  - Font: Plus Jakarta Sans Semi Bold 12px, `#356B4B`
  - Icon: Arrow right 12×10.68px, `#356B4B`
  - Position: y=84

---

### 3. Funnel Pipeline Widget
**Position**: x=32, y=260
**Size**: 1136×104px
**Card style**: Same as KPI cards (white bg, border, shadows)

#### Title (y=16 relative)
- **Text**: "PERJALANAN PRODUKSI (FUNNEL PIPELINE)"
- **Font**: Plus Jakarta Sans Semi Bold 12px, `#5C5C5C`
- **Letter spacing**: 0.48px

#### Stages (5 columns, y=44 relative)
**Stage box dimensions**: 196×44px each
**Gap between stages**: 48px (including arrow space)
**Total stages**: 5

Each stage contains:
- **Indicator bar**: 3px wide, full height, left edge
- **Text**: Semi Bold 14px, padded 16px left
- **Background**: `#F9F9F9`
- **Border**: 1px solid `#E5E5E5`
- **Border radius**: 4px

**Stage colors**:
1. Draft (3): `#5C5C5C` - gray
2. Menunggu DP (4): `#9A5B00` - orange
3. Produksi (8): `#3F7D58` - green (active)
4. QC (3): `#B8325C` - magenta
5. Siap Kirim (2): `#0F6E6A` - teal

**Arrows between stages**:
- Icon: Chevron right 12×10.68px
- Color: `#6B6B6B`
- Position: Centered between stages

---

### 4. Bottom Row Widgets
**Position**: y=388
**Layout**: 2 columns (664px + 448px with 16px gap)

#### Widget A: Pesanan Mendesak (Left)
**Size**: 664×200px
**Position**: x=32
**Card style**: Same white card styling

**Title** (y=20 relative):
- "PESANAN MENDESAK (DEADLINE < 3 HARI)"
- Plus Jakarta Sans Semi Bold 12px, `#1A1A1A`
- Letter spacing: 0.48px

**Order rows** (2 rows, spacing 60px):

*Row 1 (y=56 relative):*
- Order code: "#1ZTI8TUUYR", Noto Sans Mono Semi Bold 14px, `#1A1A1A`
- Rest text: "- CV Maju Garment - Sisa 2 Hari", Regular 14px, `#1A1A1A`
- Stage badge: "Jahit", Semi Bold 12px, `#3F7D58`, right aligned
- Progress bar (y=84): 
  - Container: 624×8px, bg `#E5E5E5`, radius 999px
  - Fill: 468px width, bg `#3F7D58`

*Row 2 (y=116 relative):*
- Order code: "#1ZTI8ABCDE", Noto Sans Mono Semi Bold 14px
- Rest text: "- PT Sinar Abadi - Sisa 1 Hari"
- Stage badge: "Sablon", `#9A5B00`
- "MENDESAK" badge:
  - Size: 104×24px
  - Background: `#FDECEA` (light pink)
  - Border: 1px solid `#F1A7A0`
  - Text: "MENDESAK" + icon, Semi Bold 12px, `#8E1B12`
  - Position: Right of text
- Progress bar: 312px width, `#9A5B00`

#### Widget B: Aktivitas Terbaru (Right)
**Size**: 448×200px
**Position**: x=720
**Card style**: Same white card styling

**Title** (y=20 relative):
- "AKTIVITAS TERBARU & AUDIT"
- Plus Jakarta Sans Semi Bold 12px, `#1A1A1A`
- Letter spacing: 0.48px

**Activity list** (3 items, spacing 40px, starts y=56):

*Item 1:*
- Text: "10:45 Joko menyelesaikan Jahit SPK", Regular 12px, `#5C5C5C`
- Code: "#1ZTI8TUUYR", Noto Sans Mono Semi Bold 12px, `#1A1A1A`
- Suffix: "(60 Pcs)", Regular 12px, `#5C5C5C`

*Item 2 (y=96):*
- Text: "09:30 Pembayaran DP dicatat:"
- Amount: "Rp 5.000.000", Noto Sans Mono Semi Bold 12px, `#1A1A1A`

*Item 3 (y=136):*
- Text: "08:15 QC Lolos: Kaos Olahraga"

---

### 5. Chart Widget (Full Width)
**Position**: x=32, y=612
**Size**: 1136×208px
**Card style**: Same white card styling

#### Chart Title (y=16 relative)
- **Text**: "TREN OMSET & OUTPUT PRODUKSI (7 HARI TERAKHIR)"
- **Font**: Plus Jakarta Sans Semi Bold 12px, `#1A1A1A`
- **Letter spacing**: 0.48px

#### Legends (Right aligned, y=16)
- **Legend 1**: "Omset (Rp)"
  - Indicator: 8px circle, `#3F7D58`
  - Text: Semi Bold 12px, `#3F7D58`
  - Position: x=904

- **Legend 2**: "Output Jahit (Pcs)"
  - Indicator: 8×8px square, radius 1px, `#0F6E6A`
  - Text: Semi Bold 12px, `#0F6E6A`
  - Position: x=1000

#### Chart Area
**Position**: y=50 relative
**Size**: 1010×170px (chart canvas)

**Y-axis labels** (x=20, right-aligned, 70px width):
- "Rp 30 Jt", "Rp 20 Jt", "Rp 10 Jt", "Rp 0"
- Font: Noto Sans Mono Regular 12px, `#6B6B6B`
- Spacing: 38px between labels

**Grid lines** (horizontal):
- 4 lines at y=58, 96, 134, 170 (relative)
- Width: 1010px
- Height: 1px
- Color: `#E5E5E5`

**X-axis labels** (y=178, centered under bars):
- "Sen", "Sel", "Rab", "Kam", "Jum", "Sab", "Min"
- Font: Plus Jakarta Sans Regular 12px, `#6B6B6B`
- Width: 64px each (centered)
- Spacing: 144px between centers

**Bars** (teal `#0F6E6A`):
- Width: 44px each
- Border radius: [4px, 4px, 0, 0] (top corners only)
- Heights vary: 58px, 82px, 68px, 98px, 90px, 112px, 74px
- Positions: x=146, 290, 434, 578, 722, 866, 1010 (relative)

**Line** (green `#3F7D58`):
- Stroke weight: 2px
- Stroke cap: round
- Stroke join: round
- Path: Connects 7 data points across bars
- Width: 864px

---

## Typography Scale

**Headings:**
- Page title: Plus Jakarta Sans Semi Bold 24px, letter-spacing -0.24px
- Widget titles: Plus Jakarta Sans Semi Bold 12px, letter-spacing 0.48px

**Body Text:**
- Primary: Plus Jakarta Sans Regular 14px
- Secondary: Plus Jakarta Sans Regular 12px
- Small: Plus Jakarta Sans Regular 12px

**Data/Monospace:**
- Large numbers: Noto Sans Mono Semi Bold 24px
- Order codes: Noto Sans Mono Semi Bold 14px
- Chart values: Noto Sans Mono Regular 12px
- Feature: Tabular numbers (tnum) for all numeric data

**Weights:**
- Semi Bold: 600
- Regular: 400

---

## Color Palette

**Backgrounds:**
- Page: `#F3F3F3`
- Cards: `#FFFFFF`
- Stage boxes: `#F9F9F9`

**Borders:**
- Card borders: `#E5E5E5`
- Input borders: `#D1D1D1`
- Chart grid: `#E5E5E5`

**Text:**
- Primary: `#1A1A1A`
- Secondary: `#5C5C5C`
- Tertiary: `#6B6B6B`

**Semantic Colors:**
- Success/Growth: `#0F7B3F`, bg `#E8F7EE`
- Brand/Active: `#3F7D58`, `#356B4B`
- Alert/Error: `#C42B1C`, `#8E1B12`, bg `#FDECEA`, border `#F1A7A0`
- Warning: `#9A5B00`
- Info/Teal: `#0F6E6A`
- Purple: `#B8325C`

**Data Visualization:**
- Primary (bars): `#0F6E6A` (teal)
- Secondary (line): `#3F7D58` (green)
- Stage colors: See funnel pipeline section

---

## Spacing System

**Container padding**: 32px all sides

**Vertical rhythm:**
- Section header to content: 32px
- Between KPI row and funnel: 24px (156px total gap)
- Between funnel and bottom widgets: 24px
- Between bottom widgets and chart: 24px

**Horizontal gaps:**
- Between KPI cards: 16px
- Between funnel stages: 48px (visual, includes arrow)
- Between bottom widgets: 16px

**Card internal:**
- Padding: 20px
- Label to value: 24px
- Value to badge/link: 16px

**Widget internal:**
- Title to content: 20px
- Between list items: 40px
- Between order rows: 60px
- Progress bar top margin: 8px

---

## Grid System

**Main content grid**: 1136px usable width (1200px - 64px padding)

**KPI Cards**: 4 columns
- Column width: 272px
- Gutter: 16px
- Formula: (1136 - 3×16) / 4 = 272px

**Bottom widgets**: 2 columns (custom)
- Left: 664px (58.5%)
- Right: 448px (39.4%)
- Gutter: 16px

**Chart**: Full width (1136px)

---

## Responsive Behavior

(Desktop only - mobile uses different layout pattern)

**Scroll behavior:**
- Header: Sticky/fixed at top
- Sidebar: Fixed at left
- Main content: Scrollable vertical

**Min-width**: 1440px total
- Sidebar: 240px
- Main: 1200px

---

## Accessibility Notes

- All cards should be keyboard accessible
- Links ("Cek Bottleneck", "Lihat Piutang") must be focusable
- Color alone is not used to convey information (labels accompany colors)
- Tabular numbers improve readability for data comparison
- Maintain WCAG AA contrast ratios:
  - `#1A1A1A` on `#FFFFFF`: 15.3:1 ✓
  - `#5C5C5C` on `#FFFFFF`: 7.0:1 ✓
  - `#6B6B6B` on `#FFFFFF`: 5.7:1 ✓

---

## Implementation Notes

1. **Card shadows**: Use box-shadow with two layers for subtle depth
2. **Tabular numbers**: Enable OpenType feature `tnum` for all numeric data
3. **Progress bars**: Use CSS linear gradients or width animation
4. **Chart**: Implement with Chart.js or similar library
5. **Icons**: Use Lucide icons or inline SVG
6. **Responsive**: This layout is desktop-only (≥1440px)
7. **Loading states**: Consider skeleton screens for data widgets
8. **Empty states**: Define fallbacks for zero-data scenarios

---

## Related Documentation

- [Header Layout - Light Mode](./header-light.md)
- [Sidebar Layout - Light Mode](./sidebar-light.md)
- [Main Content Layout - Dark Mode](./main-dark.md)
