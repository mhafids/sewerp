# Acrylic Material Implementation Guide
## Fluent Design System for SewERP

---

## 📋 Overview

Acrylic adalah material signature dari Fluent Design System yang menciptakan kesan depth dan hierarchy melalui **5 lapisan** yang bekerja bersamaan: tint, luminosity, backdrop blur, noise, dan border. Material ini memberikan kesan "frosted glass" yang sophisticated sambil tetap mempertahankan keterbacaan konten di belakangnya.

**Penting:** Acrylic adalah material **mahal secara performa** dan hanya boleh digunakan untuk **navigasi dan permukaan transient**. Konten padat seperti tabel, form, dan kartu data **WAJIB menggunakan solid surfaces**.

---

## 🎨 Anatomy of Acrylic (5 Layers)

Acrylic SewERP terdiri dari **5 lapisan yang WAJIB ada semua**:

### Layer 1: Tint (Base Color)

**Light Mode:** `rgba(252, 253, 252, 0.70)`  
**Dark Mode:** `rgba(34, 43, 37, 0.74)` - Matcha tinted

**Purpose:** Warna dasar permukaan dengan transparansi 70-74%.

**Why matcha-tinted:** Dark mode menggunakan base `#222B25` (matcha green) untuk konsistensi dengan surface cards, bukan abu netral.

---

### Layer 2: Luminosity (White Overlay)

**Light Mode:** `rgba(255, 255, 255, 0.42)`  
**Dark Mode:** `rgba(255, 255, 255, 0.045)`

**Purpose:** Selubung putih transparan untuk mengangkat kontras tanpa menghilangkan warna di belakangnya.

**Why different opacity:** Light mode butuh luminosity lebih kuat (42%) untuk tetap terlihat bright; dark mode hanya butuh sedikit (4.5%) untuk tidak terlalu terang.

---

### Layer 3: Backdrop Blur + Saturation

**Blur:** `60px`  
**Saturation:** `125%`

**Purpose:** Blur 60px membuat konten di belakang melebur; saturation 125% memperkaya warna.

**Why 60px:** Nilai ini meniru flyout Windows 11 - cukup blur untuk depth tapi tidak sampai kabur total.

**Browser property:** `backdrop-filter: blur(60px) saturate(125%)`

---

### Layer 4: Noise Texture

**Light Mode:** `0.035` (3.5% opacity)  
**Dark Mode:** `0.045` (4.5% opacity)

**Purpose:** Noise halus (120px tile) dengan blend mode `overlay` untuk menghilangkan kesan plastik.

**How it works:**
- Generate 120×120px noise texture
- Random grayscale pixels
- Apply as background image
- Set opacity via token
- Use `overlay` blend mode
- Tile seamlessly

---

### Layer 5: Borders (Inner + Outer)

**Inner Border (Specular Highlight):**
- Light: `rgba(255, 255, 255, 0.72)`
- Dark: `rgba(255, 255, 255, 0.09)`

**Outer Stroke:**
- Light: `rgba(0, 0, 0, 0.08)`
- Dark: `rgba(0, 0, 0, 0.45)`

**Purpose:** 
- Inner border (1px inside): Specular highlight untuk "glass" effect
- Outer stroke (1px outside): Memisahkan dari konten di belakang

---

## 🏗️ CSS Implementation

### Complete Acrylic Structure

**Base element styling:**
- Position: relative (for pseudo-elements)
- Background: tint token
- Backdrop filter: blur + saturation
- Border: outer stroke token
- Box shadow inset: inner border token

**Noise layer (::before):**
- Absolute positioning covering entire element
- Background: noise texture as data URL
- Background size: 120px tile
- Opacity: noise token
- Mix blend mode: overlay
- Pointer events: none (click-through)

**Luminosity layer (::after):**
- Absolute positioning covering entire element
- Background: luminosity token
- Pointer events: none (click-through)

**Content layer:**
- Position: relative
- Z-index: 1 (above pseudo-elements)
- Maintains normal layout

---

## ✅ Where to Use Acrylic

### Navigation Chrome

**Topbar:**
- Height: 48px
- Acrylic surface class
- Shadow level 2
- Contains brand, theme toggle, notifications, profile

**Sidebar:**
- Width: 240px
- Acrylic surface class
- Shadow level 2
- Contains navigation menu items

**Mobile Header:**
- Height: 56px
- Acrylic surface class
- Contains hamburger, brand, scanner, avatar

**Mobile Bottom Nav:**
- Height: 64px
- Acrylic surface class
- Contains tab buttons for primary sections

### Transient Surfaces

**Dropdown Menu:**
- Acrylic surface
- Shadow level 16
- Short-lived overlay
- Menu items list

**Modal Dialog:**
- Backdrop: acrylic scrim
- Dialog: acrylic surface
- Shadow level 28
- Focus trap inside

**Bottom Sheet:**
- Acrylic surface
- 12px top corner radius
- Shadow level 28
- Swipeable on mobile

**Command Palette:**
- Acrylic surface
- Shadow level 64
- Full-screen overlay
- Search input + command list

---

## ❌ Where NOT to Use Acrylic

### Content Surfaces (MUST BE SOLID)

**Data tables:**
- ❌ Wrong: Acrylic background
- ✅ Correct: Solid surface token
- Reason: Dense text needs maximum readability

**Forms:**
- ❌ Wrong: Acrylic background
- ✅ Correct: Solid surface token
- Reason: Inputs need clear focus and contrast

**KPI cards:**
- ❌ Wrong: Acrylic background
- ✅ Correct: Solid surface token
- Reason: Financial numbers must be crystal clear

**Order cards:**
- ❌ Wrong: Acrylic background
- ✅ Correct: Solid surface token
- Reason: Business data needs maximum contrast

**Why:** Acrylic mengurangi kontras dan keterbacaan. Konten yang perlu dibaca lama (tabel order, form input, angka KPI) WAJIB solid.

---

## 🎯 Elevation Levels

### Acrylic + Shadow Pairing

| Surface | Acrylic | Shadow | Scrim |
|---------|---------|--------|-------|
| Topbar | ✅ | `--shadow-2` | ❌ |
| Sidebar | ✅ | `--shadow-2` | ❌ |
| Mobile Header | ✅ | `--shadow-2` | ❌ |
| Mobile Bottom Nav | ✅ | `--shadow-2` | ❌ |
| Dropdown | ✅ | `--shadow-16` | ❌ |
| Popover | ✅ | `--shadow-16` | ❌ |
| Tooltip | ✅ (subtle) | `--shadow-8` | ❌ |
| Modal | ✅ | `--shadow-28` | ✅ |
| Bottom Sheet | ✅ | `--shadow-28` | ✅ |
| Command Palette | ✅ | `--shadow-64` | ✅ |

### Scrim (Modal Backdrop)

**Light Mode:** `rgba(0, 0, 0, 0.24)`  
**Dark Mode:** `rgba(0, 0, 0, 0.48)`

**Usage:**
Full-screen overlay behind modals, bottom sheets, and command palette. Dims background content and provides click-to-close functionality.

---

## 🔧 Fallback Strategy

### When to Fallback

1. **No backdrop-filter support** (older browsers)
2. **User enables "Reduce transparency"** (`prefers-reduced-transparency`)
3. **Forced colors mode** (`forced-colors: active`)
4. **Performance issues** (low-end devices)

### Fallback Implementation

**Progressive Enhancement approach:**

**Base (fallback) styling:**
- Solid surface background
- Standard border
- No transparency
- Maximum readability

**Enhanced with @supports:**
- Check for `backdrop-filter` support
- Apply acrylic layers only if supported
- Maintains functionality without enhancement

**Respect user preferences:**
- Media query for reduced transparency
- Remove all transparency
- Use solid backgrounds
- Disable backdrop filter

**Forced colors mode:**
- Use system colors (Canvas, CanvasText)
- Remove all effects
- Hide pseudo-elements
- Maximum contrast

---

## ⚡ Performance Considerations

### Cost of Acrylic

**Per-frame rendering cost:**
- Backdrop Blur: ~15ms per frame (expensive)
- Noise Layer: ~2ms per frame
- Luminosity: ~1ms per frame
- Borders: ~1ms per frame
- **Total: ~19ms per frame**

**60 FPS budget:** 16.67ms per frame  
**Result:** Acrylic CAN drop frames if overused!

### Optimization Rules

1. **Limit to 3 Acrylic layers max** on screen at once
2. **Don't animate Acrylic surfaces** (no sliding, fading)
3. **Don't stack Acrylic on Acrylic** without scrim between
4. **Use `will-change` sparingly**
5. **Disable on low-end devices**

### Device Detection

**Low-end device detection:**
- Check `navigator.deviceMemory` (GB)
- Check `navigator.hardwareConcurrency` (CPU cores)
- Consider low-end: ≤4GB RAM or ≤2 cores
- Add `no-acrylic` class to disable

**Fallback styling:**
- `.no-acrylic` class overrides
- Solid background
- No backdrop filter
- Maintains layout and functionality

---

## 🎨 Customization

### Adjust Blur Intensity

**More blur for privacy:**
- Increase blur to 80px
- More obscured background
- Less recognizable content

**Less blur for better readability:**
- Decrease blur to 40px
- More visible background
- Better context awareness

### Adjust Tint Opacity

**More opaque (less transparent):**
- Increase opacity to 85% (from 70%)
- Less background visible
- Higher contrast with content behind

**More transparent:**
- Decrease opacity to 60% (from 70%)
- More background visible
- Stronger glass effect

### Context-Aware Tint

**Busy backgrounds:**
- Increase tint opacity to 85%
- Add extra scrim layer
- Improves text readability
- Background: `rgba(0, 0, 0, 0.12)` extra layer

---

## 🧪 Testing Checklist

### Visual Testing
- [ ] Acrylic terlihat "frosted glass" bukan flat
- [ ] Noise texture terlihat (tidak terlalu halus)
- [ ] Inner border specular highlight terlihat
- [ ] Konten di belakang blur tapi masih recognizable
- [ ] Teks di atas Acrylic tetap WCAG AA (4.5:1 minimum)

### Functional Testing
- [ ] Acrylic HANYA di nav & transient surfaces
- [ ] Tables, forms, cards data menggunakan SOLID
- [ ] Fallback solid saat backdrop-filter tidak support
- [ ] Fallback solid saat prefers-reduced-transparency
- [ ] Forced colors mode menghapus Acrylic
- [ ] Tidak ada frame drops saat scroll

### Performance Testing

**Frame rate monitoring:**
Track frames per second during scrolling and interaction. Count frames rendered per second. Log FPS to console every second. Target: Maintain 60 FPS with Acrylic active.

---

## 📚 Examples

### Complete Modal with Acrylic

**Modal structure:**

**Backdrop:**
- Fixed positioning (covers viewport)
- Background: acrylic scrim token
- Flexbox centering (align-items, justify-content)
- Z-index: 1000

**Dialog:**
- Acrylic surface class
- Max width: 600px or 90vw
- Padding: 24px
- Border radius: 8px
- Shadow: level 28

**Content:**
- Heading (h2): 24px, weight 600, margin bottom 16px
- Description paragraph: secondary text color, margin bottom 24px
- Action buttons: flex row, 8px gap, right-aligned
- Cancel: subtle appearance
- Primary action: primary appearance (danger color if destructive)

---

## 🔗 Resources

- [Microsoft Fluent Design: Acrylic](https://docs.microsoft.com/en-us/windows/apps/design/style/acrylic)
- [CSS backdrop-filter](https://developer.mozilla.org/en-US/docs/Web/CSS/backdrop-filter)
- [SewERP design.md](../../../docs/design.md) - Section 1.1
- [DESIGN-TOKENS.md](./DESIGN-TOKENS.md) - Acrylic tokens

---

## ⚠️ Rules Summary

### DO:
✅ Use Acrylic for navigation chrome (topbar, sidebar, mobile nav)  
✅ Use Acrylic for transient surfaces (dropdown, modal, bottom sheet)  
✅ Include ALL 5 layers (tint, luminosity, blur, noise, border)  
✅ Add proper fallbacks for older browsers  
✅ Respect prefers-reduced-transparency  
✅ Limit to 3 Acrylic layers on screen max  
✅ Test contrast (WCAG AA minimum)  

### DON'T:
❌ Use Acrylic on tables, forms, or cards  
❌ Use Acrylic on dense text content  
❌ Stack Acrylic on Acrylic without scrim  
❌ Animate Acrylic surfaces  
❌ Use on low-end devices without fallback  
❌ Skip any of the 5 layers  
❌ Forget noise texture  

---

*Acrylic Material Guide | SewERP Design System | Last updated: December 2026*