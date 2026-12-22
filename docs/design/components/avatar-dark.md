# Avatar Component - Dark Mode
> User profile image display with fallback options

## 🎯 Purpose & Usage

**What it is:** Avatar is a circular or square image component that represents a user in dark mode, displaying their profile photo with high-contrast fallback options (initials, icon) when no image is available. In SewERP, avatars identify users, inspectors, and customers during night shift operations.

**When to use:**
- User identification: logged-in user display, inspector profiles, customer accounts in dark interface
- Action attribution: QC inspector who performed night check, production worker who completed evening task
- Comment threads: user avatars next to comments and notes in dark mode
- User lists: team member directories, customer lists with dark backgrounds

**When NOT to use:**
- **Product images** → Use regular image component
- **Company logos** → Use logo component
- **Large profile displays** → Use larger image component

**ERP Context:**
- **Night Shift Topbar:** Current user avatar in top-right corner on dark background (32px)
- **Evening QC Report:** Inspector avatar next to inspection results (40px)
- **Order Comments Dark Mode:** User avatars in comment thread (32px)
- **User Management Night Mode:** Avatar in user list table (40px)

---

## 🎨 Visual Properties

### Appearance Variants

#### Image (Primary)
- **Visual:** Circular photo, 1px light border, centered and cropped, high contrast on dark
- **Purpose:** Shows actual user photo when available
- **Tokens:** `--avatar-border` (rgba(255,255,255,0.14)), image object-fit: cover
- **Priority:** Highest personalization

#### Initials (Fallback)
- **Visual:** Colored background, 1-2 letter initials, centered white text, visible on dark
- **Purpose:** Fallback when no photo, shows user initials
- **Tokens:** Background color based on user ID hash, white text
- **Priority:** Personal but not photo-based

#### Icon (System Fallback)
- **Visual:** Generic person icon in light gray, dark neutral background
- **Purpose:** Fallback when no photo and no name
- **Tokens:** `--color-text-tertiary` (#A0A0A0) light icon, `--color-bg-subtle` (#2E372F) dark background
- **Priority:** Generic placeholder

### Size Options

#### Extra Small (24px)
- **Diameter:** 24px
- **Font:** 10px / 14px for initials
- **Icon:** 12px Person icon (light)
- **Border:** 1px light
- **Use case:** Inline mentions, dense lists

#### Small (32px)
- **Diameter:** 32px
- **Font:** 12px / 16px for initials
- **Icon:** 16px Person icon (light)
- **Border:** 1px light
- **Use case:** Comments, activity feeds, topbar

#### Medium (40px) - Default
- **Diameter:** 40px
- **Font:** 14px / 20px for initials
- **Icon:** 20px Person icon (light)
- **Border:** 1px light
- **Use case:** User profiles, QC reports, standard lists

#### Large (56px)
- **Diameter:** 56px
- **Font:** 20px / 28px for initials
- **Icon:** 24px Person icon (light)
- **Border:** 2px light
- **Use case:** Profile pages, user settings

#### Extra Large (80px)
- **Diameter:** 80px
- **Font:** 28px / 36px for initials
- **Icon:** 32px Person icon (light)
- **Border:** 2px light
- **Use case:** Profile headers, account settings

### Color Tokens

| Element | Light Token | Dark Token | Description |
|---------|-------------|------------|-------------|
| Border | `--avatar-border` (#E5E5E5) | `--avatar-border` (rgba(255,255,255,0.14)) | Light outline on dark |
| Image background | #F9F9F9 | #2E372F | Dark background while loading |
| Initials text | #FFFFFF | #FFFFFF | White text on colored bg |
| Initials bg (hashed) | Various from palette | Various darker variants | Based on user ID, darker for dark mode |
| Icon fallback | `--color-text-tertiary` (#6B6B6B) | `--color-text-tertiary` (#A0A0A0) | Light person icon |
| Icon background | `--color-bg-subtle` (#F9F9F9) | `--color-bg-subtle` (#2E372F) | Dark neutral fill |
| Presence online | `--feedback-success` (#16a34a) | `--feedback-success` (#6BCB94) | Light green dot |
| Presence away | `--feedback-warning` (#f59e0b) | `--feedback-warning` (#F2C94C) | Light amber dot |
| Presence offline | `--color-stroke-default` (#D1D1D1) | `--color-stroke-default` (rgba(255,255,255,0.14)) | Light gray dot |

---

## 🔄 States & Behaviors

### Default (Loaded)
- **Visual:** Photo displayed, 1px light border, circular mask, contrast on dark background
- **Trigger:** Image successfully loaded
- **Duration:** Static
- **Tokens:** `--avatar-border` (light), image in grayscale or full color

### Loading
- **Visual:** Dark shimmer background, no image yet
- **Trigger:** Image URL set but not loaded
- **Duration:** Until image loads or errors
- **Tokens:** Shimmer animation on dark `--color-bg-subtle`

### Error / No Image (Initials)
- **Visual:** Darker colored background, white initials text centered, high contrast
- **Trigger:** Image fails to load or no image URL provided
- **Duration:** Static
- **Tokens:** Darker background color from hash of user ID, white text
- **Logic:** Generate background color deterministically (darker variants for dark mode)

### No Name (Icon Fallback)
- **Visual:** Generic light person icon, dark neutral background
- **Trigger:** No image and no name for initials
- **Duration:** Static
- **Tokens:** Light `--color-text-tertiary` icon (#A0A0A0), dark `--color-bg-subtle` background (#2E372F)

### With Presence Indicator
- **Visual:** Small colored light dot at bottom-right corner
- **Trigger:** Presence status enabled (online/away/offline)
- **Duration:** Static, updates with presence changes
- **Tokens:** Light green (online), light amber (away), light gray (offline)
- **Size:** 8px dot for small avatars, 10px for medium+, 2px dark border

### Hover (If Interactive)
- **Visual:** Subtle light overlay, cursor pointer
- **Trigger:** Pointer enters avatar (only if clickable)
- **Duration:** 150ms transition
- **Tokens:** rgba(255,255,255,0.1) light overlay on dark
- **Note:** Most avatars are non-interactive display

---

## 📐 Layout & Spacing

**Avatar Sizes:**
- Extra Small: 24px diameter
- Small: 32px diameter
- Medium: 40px diameter (default)
- Large: 56px diameter
- Extra Large: 80px diameter

**Border:**
- Small avatars: 1px light border
- Large avatars: 2px light border
- Radius: 50% (fully circular) or 4px (rounded square)

**Initials:**
- 1 letter for single name
- 2 letters for first + last name ("John Doe" → "JD")
- Uppercase, centered, SemiBold font, white color

**Presence Dot:**
- Size: 8-10px diameter
- Position: Bottom-right corner, overlapping avatar by 2px
- Border: 2px dark border for separation from dark background

**External Spacing:**
- Inline with text: 8px gap to adjacent text
- In lists: 12px gap between avatar and text
- Multiple avatars (stack): Overlap by 8px with border

**Shape Variants:**
- Circular (default): border-radius: 50%
- Rounded square: border-radius: 4px

---

## ♿ Accessibility Requirements

**Contrast Ratios:**
- Initials text on background: Must meet 4.5:1
  - White #FFFFFF on generated darker colors: Ensure colors are dark enough
- Icon on background: Must meet 3:1 (UI component)
  - Light gray #A0A0A0 on dark gray #2E372F: Meets 3:1 minimum
- Border on dark canvas: Light border rgba(255,255,255,0.14) visible

**Screen Reader:**
- **Role:** `role="img"` with descriptive label
- **Label:** `aria-label="John Doe, profile picture"` or `alt="John Doe"`
- **Decorative:** If purely decorative, use `aria-hidden="true"` or empty alt
- **Announcement:** "John Doe, profile picture" or "John Doe, online"

**Keyboard Navigation:**
- If clickable: Focusable with Tab, 2px light focus ring
- If decorative: Not in tab order

**Image Loading:**
- Provide alt text for all images
- Show initials fallback immediately (don't wait for broken image)
- Handle slow/failed loads gracefully

---

## 🎯 Usage Rules

### Mandatory Requirements
1. **Fallback required:** Always provide initials or icon fallback for missing images
2. **Alt text required:** All avatars need descriptive alt text or aria-label
3. **Consistent sizing:** Use established sizes (24, 32, 40, 56, 80px)
4. **High contrast:** Use light borders and icons on dark backgrounds

### Best Practices

**Do:**
- Use circular avatars for people (standard pattern)
- Provide initials fallback with darker generated color for dark mode
- Use light borders (rgba(255,255,255,0.14)) for visibility
- Include light presence indicator when showing online status
- Handle loading and error states gracefully
- Use light Person icon for generic fallback

**Don't:**
- Use dark borders on dark backgrounds (invisible)
- Use low-contrast initials colors in dark mode
- Forget alt text or aria-label
- Use avatars smaller than 24px (too small)
- Use dark icons on dark backgrounds

### Decision Matrix

| Scenario | Size | Shape | Fallback | Notes |
|----------|------|-------|----------|-------|
| Night shift topbar | 32px | Circular | Light initials | High contrast |
| Evening comment | 32px | Circular | Light initials | Visible on dark |
| Night QC inspector | 40px | Circular | Light initials | Standard size |
| User list dark | 40px | Circular | Light initials | Consistent |
| Profile header | 80px | Circular | Light initials | Large display |

---

## 📱 Platform-Specific Adaptations

### Mobile (≤768px)
- **Sizes:** Use medium (40px) or large (56px)
- **Presence:** 10px light dot minimum for visibility
- **Touch target:** If clickable, minimum 44px tap area
- **Loading:** Show initials immediately

### Desktop (>768px)
- **Sizes:** Small (32px) to large (56px) range
- **Hover:** Subtle light overlay if interactive
- **Presence:** 8-10px light dot size
- **High DPI:** Load 2x resolution images

### Dark Mode Specific
- Border uses light translucent color (rgba(255,255,255,0.14))
- Icon uses light gray color (#A0A0A0)
- Background for icon fallback uses dark surface (#2E372F)
- Initials backgrounds use darker variants of vibrant colors
- Presence dots use light variants (light green, light amber)
- Hover overlay uses light color (rgba(255,255,255,0.1))
- Focus ring uses light accent color

---

## 🏭 ERP-Specific Guidelines

### Night Shift Topbar (Desktop)
- **Size:** 32px circular
- **Placement:** Top-right corner on dark topbar
- **Fallback:** User initials with darker generated color, light border
- **Interactive:** Clickable, opens user menu
- **Presence:** Optional light online indicator

### Evening QC Inspector Avatar (Report)
- **Size:** 40px circular
- **Placement:** Next to inspector name and timestamp
- **Fallback:** Inspector initials, light border
- **Interactive:** Non-interactive display
- **Notes:** High contrast for night shift visibility

### Comment Thread Dark Mode (Order Notes)
- **Size:** 32px circular
- **Placement:** Left of each comment on dark background
- **Fallback:** User initials, light border
- **Interactive:** Optional click to view profile
- **Notes:** Consistent size, high contrast

---

## 🔗 Related Components

**Often paired with:**
- **Text:** Username next to avatar (light text)
- **Badge:** Status or role badge near avatar
- **Dropdown:** User menu triggered by avatar click

**Component alternatives:**
- **Icon:** Use for non-person entities
- **Image:** Use for larger displays
- **Logo:** Use for companies/brands

---

## 📊 Implementation Checklist

- [ ] Avatar sizes are 24px, 32px, 40px, 56px, or 80px
- [ ] Border radius is 50% (circular) or 4px (rounded square)
- [ ] Border width is 1px (small) or 2px (large), light color
- [ ] Border uses light translucent rgba(255,255,255,0.14) in dark mode
- [ ] Image uses object-fit: cover and object-position: center
- [ ] Initials fallback shows 1-2 letters, uppercase, centered, white
- [ ] Initials background uses darker color variants for dark mode
- [ ] Icon fallback uses light Person icon (#A0A0A0)
- [ ] Icon background uses dark surface (#2E372F)
- [ ] Loading state shows shimmer on dark background
- [ ] Error state shows initials, not broken image
- [ ] Alt text or aria-label provided for all avatars
- [ ] Presence indicator is 8-10px light colored with 2px dark border
- [ ] Presence colors: light green, light amber, light gray
- [ ] Hover state if interactive (light overlay, cursor pointer)
- [ ] Focus ring if interactive (2px light accent, 2px offset)
- [ ] High contrast verified for night shift use

---

*Theme: Matcha Primary 🍵 Dark Mode | Framework-Agnostic Specification | Aligned with docs/design.md*
*High contrast light borders and icons for night shift operations*
