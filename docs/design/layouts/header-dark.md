# Header Layout - Dark Mode

## Overview
Header untuk Desktop dalam dark mode dengan glassmorphism effect dan backdrop blur.

## Screen Reference
- **Source**: Desktop (Dark) screen
- **Frame ID**: 211 (Topbar)
- **Dimensions**: 1440×64px (lebih tinggi dari light mode)
- **Position**: Top of viewport, fixed

## Visual Specifications

### Container
- **Width**: 1440px (full viewport width)
- **Height**: 64px (16px lebih tinggi dari light mode)
- **Background**: 
  - Base: `#222B25` @ 74% opacity
  - Luminosity blend: `#FFFFFF` @ 4.5% opacity
  - Border: `#FFFFFF` @ 14% opacity, 1px solid on all sides
- **Effects**:
  - Backdrop blur: 60px radius
- **Border radius**: None (full width)
- **z-index**: High (always on top)

## Layout Structure

### Left Section (Brand)
1. **Logo Icon** (24px from left)
   - Size: 32×32px
   - Background: `#6BCB94` (bright green)
   - Border radius: 8px
   - Content: "S" letter, Plus Jakarta Sans Bold 18px, white
   - Position: 16px from top

2. **Brand Text** (68px from left)
   - Text: "SewERP"
   - Font: Plus Jakarta Sans Bold 20px (lebih tebal dari light mode)
   - Color: `#FFFFFF`
   - Size: 81×25px
   - Position: 20px from top

### Center Section (Search) - TANPA SEARCH BAR
*Catatan: Search bar tidak ditampilkan di header. Search diakses via Ctrl+K global shortcut.*

### Right Section (Actions & User)
3. **Theme Toggle Button** (1120px from left)
   - Size: 40×40px (lebih besar dari light mode)
   - Border radius: 10px
   - Icon: Moon (Lucide)
   - Icon size: 18×18px
   - Icon color: `#F2C94C` (yellow - indicating dark mode active)
   - Background: Transparent
   - Position: 12px from top

4. **Notification Button** (1168px from left)
   - Size: 40×40px
   - Border radius: 10px
   - Icon: Bell (Lucide)
   - Icon size: 18×20px
   - Icon color: `#C7C7C7`
   - Stroke weight: 1.75px
   - Position: 12px from top
   
   **Notification Badge**:
   - Size: 16×16px circle
   - Background: `#FF99A4` (soft pink)
   - Position: Top-right corner (x=24, y=2 relative)
   - Text: "3", Plus Jakarta Sans Bold 10px, white

5. **User Profile Button** (1216px from left)
   - Size: 200×40px
   - Border radius: None
   - Position: 12px from top
   
   **Profile Components**:
   - **Avatar** (4px offset)
     - Size: 32×32px circle (lebih besar dari light mode)
     - Background: `#2E372F` (dark surface)
     - Text: "BS", Plus Jakarta Sans Bold 12px, `#6BCB94`
     - Border radius: 999px (perfect circle)
   
   - **User Name** (44px from left edge)
     - Text: "Budi Santoso (Admin) ▾"
     - Font: Plus Jakarta Sans Medium 14px
     - Color: `#FFFFFF`
     - Width: 160px

## Spacing & Alignment
- **Left padding**: 24px (logo)
- **Right section**: 24px from right edge
- **Inter-element spacing** (right section): 8px gap between buttons
- **Vertical centering**: All elements centered vertically within 64px height
- **Element offset from top**: 12px (vs 8px in light mode)

## Typography
- **Primary font**: Plus Jakarta Sans
- **Logo text**: Bold 20px (vs Semi Bold in light)
- **User name**: Medium 14px (vs Semi Bold in light)
- **Avatar initials**: Bold 12px (vs Semi Bold in light)

## Colors
- **Background**: `#222B25` @ 74%
- **Text primary**: `#FFFFFF`
- **Text secondary**: `#C7C7C7`
- **Brand accent**: `#6BCB94` (bright green)
- **Avatar bg**: `#2E372F`
- **Alert**: `#FF99A4` (soft pink)
- **Theme icon**: `#F2C94C` (yellow)

## Key Differences from Light Mode

| Aspect | Light Mode | Dark Mode |
|--------|------------|----------|
| Height | 48px | 64px |
| Logo bg | `#3F7D58` | `#6BCB94` |
| Logo font | Bold 16px | Bold 18px |
| Brand text | Semi Bold, `#1A1A1A` | Bold, `#FFFFFF` |
| Button size | 32×32px | 40×40px |
| Button radius | 4px | 10px |
| Theme icon | Sun, `#5C5C5C` | Moon, `#F2C94C` |
| Notif badge | `#C42B1C` | `#FF99A4` |
| Avatar size | 28px | 32px |
| Avatar bg | `#E8F5EC` | `#2E372F` |
| User text | Semi Bold | Medium |

## Implementation Notes
- **Without search bar**: This is the preferred header variant
- Search functionality is accessible via Ctrl+K global shortcut
- Header should be sticky/fixed at top of viewport
- Height is 64px (16px taller than light mode) for better touch targets
- All interactive elements are 40×40px (minimum touch target)
- Backdrop blur may require fallback for older browsers
- Glassmorphism effect uses dual-layer background (base + luminosity blend)
- Moon icon indicates dark mode is active

## Related Documentation
- [Header Layout - Light Mode](./header-light.md)
- [Sidebar Layout - Dark Mode](./sidebar-dark.md)
- [Main Content Layout - Dark Mode](./main-dark.md)
