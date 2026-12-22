# Header Layout - Light Mode

## Overview
Header untuk Desktop dalam light mode dengan glassmorphism effect dan backdrop blur.

## Screen Reference
- **Source**: Desktop screen (Light Mode)
- **Frame ID**: 4 (Topbar)
- **Dimensions**: 1440×48px
- **Position**: Top of viewport, fixed

## Visual Specifications

### Container
- **Width**: 1440px (full viewport width)
- **Height**: 48px
- **Background**: 
  - Base: `#FCFDFC` @ 80% opacity
  - Border: `#FFFFFF` @ 72% opacity, 1px solid on all sides
  - Overlay: `#FFFFFF` @ 3.5% opacity (noise texture)
- **Effects**:
  - Backdrop blur: 60px radius
  - Drop shadow #1: `rgba(0,0,0,0.14)`, offset 0,1px, blur 2px
  - Drop shadow #2: `rgba(0,0,0,0.12)`, offset 0,0px, blur 2px
- **Border radius**: None (full width)
- **z-index**: High (always on top)

## Layout Structure

### Left Section (Brand)
1. **Logo Icon** (24px from left)
   - Size: 32×32px
   - Background: `#3F7D58` (brand green)
   - Border radius: 8px
   - Content: "S" letter, Plus Jakarta Sans Bold 16px, white
   - Position: 8px from top

2. **Brand Text** (68px from left)
   - Text: "SewERP"
   - Font: Plus Jakarta Sans Semi Bold 20px
   - Color: `#1A1A1A`
   - Size: 120×28px
   - Position: 10px from top

### Center Section (Search) - TANPA SEARCH BAR
*Catatan: Search bar tidak ditampilkan di header. Search diakses via Ctrl+K global shortcut.*

### Right Section (Actions & User)
3. **Theme Toggle Button** (1136px from left)
   - Size: 32×32px
   - Border radius: 4px
   - Icon: Sun/Moon (Lucide)
   - Icon size: 16.67×16.67px
   - Icon color: `#5C5C5C`
   - Background: Transparent (hover: light background)
   - Position: 8px from top

4. **Notification Button** (1176px from left)
   - Size: 32×32px
   - Border radius: 4px
   - Icon: Bell (Lucide)
   - Icon size: 14.97×16.33px
   - Icon color: `#5C5C5C`
   - Position: 8px from top
   
   **Notification Badge**:
   - Size: 16×16px circle
   - Background: `#C42B1C` (red)
   - Position: Top-right corner
   - Text: "3", Plus Jakarta Sans Semi Bold 12px, white
   - Text centered in badge

5. **User Profile Button** (1216px from left)
   - Size: 200×32px
   - Border radius: None
   - Position: 8px from top
   
   **Profile Components**:
   - **Avatar** (2px offset)
     - Size: 28×28px circle
     - Background: `#E8F5EC` (light green)
     - Text: "BS", Plus Jakarta Sans Semi Bold 12px, `#356B4B`
     - Border radius: 999px (perfect circle)
   
   - **User Name** (34px from left edge)
     - Text: "Budi Santoso (Admin)"
     - Font: Plus Jakarta Sans Semi Bold 14px
     - Color: `#1A1A1A`
     - Width: 147px
   
   - **Chevron Icon** (right aligned)
     - Icon: Chevron Down (Lucide)
     - Size: 10.68×5.85px
     - Color: `#5C5C5C`

### Bottom Border
6. **Hairline Separator**
   - Height: 1px
   - Width: 1440px (full width)
   - Color: `rgba(0,0,0,0.078)` (black @ 7.8%)
   - Position: Bottom edge (y=47)

## Spacing & Alignment
- **Left padding**: 24px (logo)
- **Right section**: 24px from right edge (1416px absolute)
- **Inter-element spacing** (right section): 8px gap between buttons
- **Vertical centering**: All elements centered vertically within 48px height

## Typography
- **Primary font**: Plus Jakarta Sans
- **Logo text**: Semi Bold 20px
- **User name**: Semi Bold 14px
- **Avatar initials**: Semi Bold 12px

## Colors
- **Background**: `#FCFDFC` @ 80%
- **Text primary**: `#1A1A1A`
- **Text secondary**: `#5C5C5C`
- **Brand primary**: `#3F7D58`
- **Brand light**: `#E8F5EC`
- **Alert**: `#C42B1C`

## Implementation Notes
- **Without search bar**: This is the preferred header variant
- Search functionality is accessible via Ctrl+K global shortcut
- Header should be sticky/fixed at top of viewport
- Backdrop blur may require fallback for older browsers
- Glassmorphism effect requires layering of semi-transparent backgrounds
- Noise overlay texture should be subtle (3.5% opacity)

## Related Documentation
- [Header Layout - Dark Mode](./header-dark.md)
- [Sidebar Layout - Light Mode](./sidebar-light.md)
- [Main Content Layout - Light Mode](./main-light.md)
