# Main Content Layout - Dark Mode

## Overview
Area konten utama (main content) untuk Desktop dalam dark mode. Area ini menampilkan dashboard dengan KPI cards, funnel pipeline, dan widgets data dalam tema gelap dengan aksen warna terang.

## Screen Reference
- **Source**: Desktop (Dark) screen
- **Frame ID**: 242 (Dashboard)
- **Dimensions**: 1200×844px
- **Position**: x=240 (after sidebar), y=64 (below header - header dark mode lebih tinggi)

## Layout Context
Main content area berada dalam layout 3-kolom:
- **Header**: 1440×64px, fixed top (glassmorphism dark) - [See header-dark.md](./header-dark.md)
- **Sidebar**: 240×1924px, fixed left (glassmorphism dark) - [See sidebar-dark.md](./sidebar-dark.md)
- **Main Content**: 1200×844px, scrollable area

## Container Specifications

### Main Content Container
- **Width**: 1200px (viewport width - sidebar width)
- **Height**: Variable (content-driven, min 844px)
- **Background**: `#1B221D` (dark background)
- **Padding**: 32px (top, left, right, bottom)
- **Position**: Relative, starts at x=240px y=64px
- **Overflow**: Scroll vertical, hidden horizontal

## Content Structure

### 1. Page Header Section
**Position**: Top of main area
**Height**: 64px (including spacing)

#### Title (x=32, y=32)
- **Text**: "Ringkasan Bisnis"
- **Font**: Plus Jakarta Sans Bold 24px (lebih tebal dari light mode)
- **Color**: `#FFFFFF`
- **Letter spacing**: 0% (tidak tight seperti light mode)
- **Size**: 400×30px

#### Subtitle (x=32, y=64)
- **Text**: "Periode: November 2026"
- **Font**: Plus Jakarta Sans Regular 14px
- **Color**: `#C7C7C7`
- **Size**: 300×18px

#### Date Filter (x=984, y=32) - Right aligned
- **Size**: 184×32px
- **Background**: `#2A332C` (dark surface)
- **Border**: 1px solid `#5C5C5C`
- **Border radius**: 8px (lebih bulat dari light mode)
- **Padding**: 12px horizontal

**Filter Components**:
- Text: "30 Hari Terakhir", Medium 14px, `#FFFFFF`
- Chevron icon: 10.68×5.85px, `#C7C7C7`

---

### 2. KPI Cards Row
**Position**: y=104 (72px from top after header)
**Layout**: 4 columns, equal width with 16px gaps
**Total width**: 1136px (4 × 272px + 3 × 16px)

#### KPI Card Structure (All cards)
- **Size**: 272×132px
- **Background**: `#2A332C` (dark card surface)
- **Border**: 1px solid `#3C463E` (subtle dark border)
- **Border radius**: 8px
- **Padding**: 20px
- **Effects**:
  - Drop shadow #1: `rgba(0,0,0,0.4)`, offset 0,1px, blur 2px
  - Drop shadow #2: `rgba(0,0,0,0.55)`, offset 0,0px, blur 2px
  - (Shadows lebih gelap/kuat dari light mode)

#### Card 1: Omset (x=32)
- **Label**: "OMSET BULAN INI"
  - Font: Plus Jakarta Sans Semi Bold 12px
  - Color: `#C7C7C7`
  - Position: y=20

- **Value**: "Rp 142.500.000"
  - Font: Noto Sans Mono Semi Bold 24px
  - Color: `#FFFFFF`
  - Feature: Tabular numbers (tnum)
  - Position: y=44

- **Badge**: "+14% vs bln lalu"
  - Size: 136×24px
  - Background: `#6BCB94` @ 14% opacity (soft green)
  - Border radius: 4px
  - Text: Plus Jakarta Sans Medium 12px, `#6BCB94` (bright green)
  - Position: y=88

#### Card 2: Order Aktif (x=320)
- **Label**: "ORDER AKTIF"
  - Color: `#C7C7C7`
- **Value**: "18 Pesanan"
  - Font: Plus Jakarta Sans Semi Bold 24px, `#FFFFFF`
- **Sub text**: "8 Jahit, 4 Sablon, 6 Lainnya"
  - Font: Plus Jakarta Sans Regular 12px, `#A0A0A0`
  - Position: y=90

#### Card 3: Bottleneck (x=608)
- **Label**: "BOTTLENECK WORKSHOP"
  - Color: `#C7C7C7`
- **Value**: "3 SPK Tertahan"
  - Font: Plus Jakarta Sans Semi Bold 24px
  - Color: `#FF99A4` (soft pink - alert)
- **Link**: "Cek Bottleneck"
  - Font: Plus Jakarta Sans Semi Bold 12px, `#FF99A4`
  - Icon: Arrow right 12×10.68px, `#FF99A4`
  - Position: y=84

#### Card 4: Piutang (x=896)
- **Label**: "PIUTANG BELUM LUNAS"
  - Color: `#C7C7C7`
- **Value**: "Rp 38.200.000"
  - Font: Noto Sans Mono Semi Bold 24px, `#FFFFFF`
  - Tabular numbers
- **Link**: "Lihat Piutang"
  - Font: Plus Jakarta Sans Semi Bold 12px, `#8FE0B0` (light green)
  - Icon: Arrow right 12×10.68px, `#8FE0B0`
  - Position: y=84

---

### 3. Funnel Pipeline Widget
**Position**: x=32, y=260
**Size**: 1136×104px
**Card style**: Dark card (bg `#2A332C`, border `#3C463E`, shadows)

#### Title (y=16 relative)
- **Text**: "PERJALANAN PRODUKSI (FUNNEL PIPELINE)"
- **Font**: Plus Jakarta Sans Semi Bold 12px, `#C7C7C7`

#### Stages (5 columns, y=44 relative)
**Stage box dimensions**: 196×44px each
**Gap between stages**: 48px (including arrow space)
**Total stages**: 5

Each stage contains:
- **Indicator bar**: 3px wide, full height, left edge
- **Text**: Semi Bold 14px, padded 16px left
- **Background**: `#2E372F` (darker surface)
- **Border**: 1px solid `#3C463E`
- **Border radius**: 4px

**Stage colors** (brighter/saturated vs light mode):
1. Draft (3): `#C7C7C7` - light gray
2. Menunggu DP (4): `#F2C94C` - bright yellow
3. Produksi (8): `#6BCB94` - bright green (active)
4. QC (3): `#F48FB1` - bright pink
5. Siap Kirim (2): `#5FD3C8` - bright cyan

**Arrows between stages**:
- Icon: Chevron right 12×10.68px
- Color: `#A0A0A0`
- Position: Centered between stages

---

### 4. Bottom Row Widgets
**Position**: y=388
**Layout**: 2 columns (664px + 448px with 16px gap)

#### Widget A: Pesanan Mendesak (Left)
**Size**: 664×200px
**Position**: x=32
**Card style**: Dark card

**Title** (y=20 relative):
- "PESANAN MENDESAK (DEADLINE < 3 HARI)"
- Plus Jakarta Sans Semi Bold 12px, `#FFFFFF`

**Order rows** (2 rows, spacing 60px):

*Row 1 (y=56 relative):*
- Order code: "#1ZTI8TUUYR", Noto Sans Mono Semi Bold 14px, `#FFFFFF`
- Rest text: "- CV Maju Garment - Sisa 2 Hari", Regular 14px, `#FFFFFF`
- Stage badge: "Jahit", Semi Bold 12px, `#6BCB94`, right aligned
- Progress bar (y=84): 
  - Container: 624×8px, bg `#3C463E`, radius 999px
  - Fill: 468px width, bg `#6BCB94`

*Row 2 (y=116 relative):*
- Order code: "#1ZTI8ABCDE", Noto Sans Mono Semi Bold 14px, `#FFFFFF`
- Rest text: "- PT Sinar Abadi - Sisa 1 Hari", `#FFFFFF`
- Stage badge: "Sablon", `#F2C94C`
- "MENDESAK" badge:
  - Size: 104×24px
  - Background: `#FF99A4` @ 14% opacity
  - Border: 1px solid `#FF99A4` @ 38% opacity
  - Text: "MENDESAK" + icon, Semi Bold 12px, `#FF99A4`
  - Position: Right of text
- Progress bar: 312px width, `#F2C94C`

#### Widget B: Aktivitas Terbaru (Right)
**Size**: 448×200px
**Position**: x=720
**Card style**: Dark card

**Title** (y=20 relative):
- "AKTIVITAS TERBARU & AUDIT"
- Plus Jakarta Sans Semi Bold 12px, `#FFFFFF`

**Activity list** (3 items, spacing 44px, starts y=56):

*Item 1:*
- Text: "10:45 Joko menyelesaikan Jahit SPK", Regular 12px, `#C7C7C7`
- Code: "#1ZTI8TUUYR", Noto Sans Mono Semi Bold 12px, `#FFFFFF`
- Suffix: "(60 Pcs)", Regular 12px, `#C7C7C7`

*Item 2 (y=100):*
- Text: "09:30 Pembayaran DP dicatat:", `#C7C7C7`
- Amount: "Rp 5.000.000", Noto Sans Mono Semi Bold 12px, `#FFFFFF`

*Item 3 (y=144):*
- Text: "08:15 QC Lolos: Kaos Olahraga", `#C7C7C7`

---

### 5. Chart Widget (Full Width)
**Position**: x=32, y=612
**Size**: 1136×208px
**Card style**: Dark card with stronger shadow
- **Border radius**: 12px (lebih bulat)
- **Drop shadow**: `rgba(2,10,5,0.45)`, offset 0,6px, blur 20px

#### Chart Title (y=16 relative)
- **Text**: "TREN OMSET & OUTPUT PRODUKSI (7 HARI TERAKHIR)"
- **Font**: Plus Jakarta Sans Semi Bold 12px, `#FFFFFF`

#### Legends (Right aligned, y=16)
- **Legend 1**: "Omset (Rp)"
  - Indicator: 8px circle, `#6BCB94`
  - Text: Semi Bold 12px, `#6BCB94`
  - Position: x=904

- **Legend 2**: "Output Jahit (Pcs)"
  - Indicator: 8×8px square, `#5FD3C8`
  - Text: Semi Bold 12px, `#5FD3C8`
  - Position: x=1000

#### Chart Area
**Position**: y=52 relative
**Size**: 1010×170px (chart canvas)

**Y-axis labels** (x=20, left-aligned, 70px width):
- "Rp 30 Jt", "Rp 20 Jt", "Rp 10 Jt", "Rp 0"
- Font: Noto Sans Mono Regular 12px, `#A0A0A0`
- Multi-line text (line height Auto)

**Grid lines** (horizontal):
- 4 lines at y=58, 96, 134, 170 (relative)
- Width: 1010px
- Height: 1px
- Color: `#3C463E`

**X-axis labels** (y=178):
- "Sen", "Sel", "Rab", "Kam", "Jum", "Sab", "Min"
- Font: Plus Jakarta Sans Regular 12px, `#A0A0A0`
- Single line text with spacing

**Bars** (cyan `#5FD3C8`):
- Width: 44px each
- Border radius: [6px, 6px, 0, 0] (top corners, lebih bulat)
- Opacity: 32% (most bars), 42% (tallest bar)
- Heights vary: 58px, 82px, 68px, 98px, 90px, 112px, 74px
- Positions: x=146, 290, 434, 578, 722, 866, 1010 (relative)

**Line** (green `#6BCB94`):
- Stroke weight: 3px (lebih tebal dari light mode)
- Stroke cap: round
- Stroke join: round
- Path: Connects 7 data points across bars
- Width: 864px

---

## Typography Scale

**Headings:**
- Page title: Plus Jakarta Sans Bold 24px (bukan Semi Bold)
- Widget titles: Plus Jakarta Sans Semi Bold 12px

**Body Text:**
- Primary: Plus Jakarta Sans Regular 14px
- Secondary: Plus Jakarta Sans Regular 12px
- Medium weight: Plus Jakarta Sans Medium (untuk beberapa elemen)

**Data/Monospace:**
- Large numbers: Noto Sans Mono Semi Bold 24px
- Order codes: Noto Sans Mono Semi Bold 14px
- Chart values: Noto Sans Mono Regular 12px
- Feature: Tabular numbers (tnum) for all numeric data

**Weights:**
- Bold: 700 (untuk title utama)
- Semi Bold: 600
- Medium: 500 (untuk beberapa text)
- Regular: 400

---

## Color Palette

**Backgrounds:**
- Page: `#1B221D` (dark base)
- Cards: `#2A332C` (dark surface)
- Stage boxes: `#2E372F` (darker surface)
- Filter: `#2A332C`

**Borders:**
- Card borders: `#3C463E` (subtle dark)
- Input borders: `#5C5C5C` (medium)
- Chart grid: `#3C463E`
- Progress bg: `#3C463E`

**Text:**
- Primary: `#FFFFFF`
- Secondary: `#C7C7C7`
- Tertiary: `#A0A0A0`

**Semantic Colors (Brighter/Saturated vs Light):**
- Success/Growth: `#6BCB94` (bright green), bg @ 14% opacity
- Brand/Active: `#6BCB94`, light variant `#8FE0B0`
- Alert/Error: `#FF99A4` (soft pink), bg @ 14% opacity, border @ 38% opacity
- Warning: `#F2C94C` (bright yellow)
- Info/Cyan: `#5FD3C8` (bright cyan)
- Purple: `#F48FB1` (bright pink)

**Data Visualization:**
- Primary (bars): `#5FD3C8` @ 32-42% opacity (cyan)
- Secondary (line): `#6BCB94` (green), stroke 3px
- Stage colors: Bright versions

---

## Color Comparison: Dark vs Light Mode

| Element | Light Mode | Dark Mode |
|---------|------------|----------|
| Page bg | `#F3F3F3` | `#1B221D` |
| Card bg | `#FFFFFF` | `#2A332C` |
| Primary text | `#1A1A1A` | `#FFFFFF` |
| Secondary text | `#5C5C5C` | `#C7C7C7` |
| Tertiary text | `#6B6B6B` | `#A0A0A0` |
| Border | `#E5E5E5` | `#3C463E` |
| Success | `#0F7B3F` | `#6BCB94` |
| Active | `#3F7D58` | `#6BCB94` |
| Alert | `#C42B1C` | `#FF99A4` |
| Warning | `#9A5B00` | `#F2C94C` |
| Teal | `#0F6E6A` | `#5FD3C8` |
| Purple | `#B8325C` | `#F48FB1` |

**General principle**: Dark mode uses brighter, more saturated colors for accents.

---

## Spacing System

**Container padding**: 32px all sides (sama dengan light mode)

**Vertical rhythm:**
- Section header to content: 32px
- Between KPI row and funnel: 24px
- Between funnel and bottom widgets: 24px
- Between bottom widgets and chart: 24px

**Horizontal gaps:**
- Between KPI cards: 16px
- Between funnel stages: 48px
- Between bottom widgets: 16px

**Card internal:**
- Padding: 20px
- Label to value: 24px
- Value to badge/link: Varies (84-90px from top)

**Widget internal:**
- Title to content: 20px
- Between list items: 44px (sedikit lebih besar)
- Between order rows: 60px
- Progress bar top margin: 8px

---

## Grid System

(Sama dengan light mode)

**Main content grid**: 1136px usable width (1200px - 64px padding)

**KPI Cards**: 4 columns
- Column width: 272px
- Gutter: 16px

**Bottom widgets**: 2 columns
- Left: 664px
- Right: 448px
- Gutter: 16px

**Chart**: Full width (1136px)

---

## Shadow & Effects Differences

**Light Mode Shadows:**
- Drop shadow #1: `rgba(0,0,0,0.14)`, offset 0,1px, blur 2px
- Drop shadow #2: `rgba(0,0,0,0.12)`, offset 0,0px, blur 2px

**Dark Mode Shadows:**
- Drop shadow #1: `rgba(0,0,0,0.4)`, offset 0,1px, blur 2px
- Drop shadow #2: `rgba(0,0,0,0.55)`, offset 0,0px, blur 2px
- Chart special: `rgba(2,10,5,0.45)`, offset 0,6px, blur 20px

*Dark mode uses stronger, more opaque shadows for depth.*

**Border Radius:**
- Light mode: 4px (filter), 8px (cards), 999px (pills)
- Dark mode: 8px (filter), 8px (cards), 12px (chart), 999px (pills)
- Dark mode bars: 6px top corners (vs 4px)

---

## Accessibility Notes

- All cards should be keyboard accessible
- Links must be focusable with visible focus indicators
- Color alone is not used to convey information
- Tabular numbers improve readability
- Maintain WCAG AA contrast ratios:
  - `#FFFFFF` on `#1B221D`: 17.6:1 ✓
  - `#C7C7C7` on `#1B221D`: 11.2:1 ✓
  - `#A0A0A0` on `#1B221D`: 7.1:1 ✓
  - `#FFFFFF` on `#2A332C`: 15.1:1 ✓
  - `#C7C7C7` on `#2A332C`: 9.6:1 ✓

**Dark mode has higher contrast ratios overall.**

---

## Implementation Notes

1. **Card shadows**: Stronger opacity in dark mode for better depth perception
2. **Colors**: Use brighter, more saturated accent colors
3. **Borders**: Subtle but visible (`#3C463E` works well on `#2A332C`)
4. **Chart bars**: Semi-transparent for layered effect
5. **Line weight**: Thicker (3px vs 2px) for better visibility
6. **Border radius**: Generally larger (more rounded)
7. **Text weights**: Title uses Bold (700) instead of Semi Bold (600)
8. **Progress bars**: Dark background (`#3C463E`) with bright fills
9. **Badges**: Semi-transparent colored backgrounds with matching text
10. **Icons**: Lighter colors (`#A0A0A0`, `#C7C7C7`) for visibility

---

## Theme Switching Considerations

**When implementing theme toggle:**

1. **CSS Variables**: Define all colors as CSS custom properties
2. **Transition**: Smooth color transitions (200ms ease)
3. **LocalStorage**: Persist user preference
4. **System preference**: Respect `prefers-color-scheme`
5. **Chart library**: Ensure chart colors update on theme change

**Example CSS structure:**
```css
:root[data-theme="light"] {
  --bg-page: #F3F3F3;
  --bg-card: #FFFFFF;
  --text-primary: #1A1A1A;
  --color-success: #0F7B3F;
  /* ... */
}

:root[data-theme="dark"] {
  --bg-page: #1B221D;
  --bg-card: #2A332C;
  --text-primary: #FFFFFF;
  --color-success: #6BCB94;
  /* ... */
}
```

---

## Related Documentation

- [Header Layout - Dark Mode](./header-dark.md)
- [Sidebar Layout - Dark Mode](./sidebar-dark.md)
- [Main Content Layout - Light Mode](./main-light.md)
