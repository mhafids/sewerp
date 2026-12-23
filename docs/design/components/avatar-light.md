# Avatar Component - Light Mode
> User profile image display with fallback options

## 🎯 Purpose & Usage

**What it is:** Avatar is a circular or square image component that represents a user, displaying their profile photo with fallback options (initials, icon) when no image is available. In SewERP, avatars identify users, inspectors, and customers.

**When to use:**
- User identification: logged-in user display, inspector profiles, customer accounts
- Action attribution: QC inspector who performed check, production worker who completed task
- Comment threads: user avatars next to comments and notes
- User lists: team member directories, customer lists

**When NOT to use:**
- **Product images** → Use regular image component with appropriate aspect ratio
- **Company logos** → Use logo component with brand guidelines
- **Large profile displays** → Use larger image component, avatars are small (24-64px typically)

**ERP Context:**
- **Topbar (Desktop):** Current user avatar in top-right corner (32px)
- **QC Report:** Inspector avatar next to inspection results (40px)
- **Order Comments:** User avatars in comment thread (32px)
- **User Management:** Avatar in user list table (40px)

---

## 🎨 Visual Properties

### Appearance Variants

#### Image (Primary)
- **Visual:** Circular photo, 1px border, centered and cropped to fit
- **Purpose:** Shows actual user photo when available
- **Tokens:** `--avatar-border` (#E5E5E5), image object-fit: cover
- **Priority:** Highest personalization

#### Initials (Fallback)
- **Visual:** Colored background, 1-2 letter initials, centered text
- **Purpose:** Fallback when no photo, shows user initials
- **Tokens:** Background color based on user ID hash, white text
- **Priority:** Personal but not photo-based

#### Icon (System Fallback)
- **Visual:** Generic person icon, neutral background
- **Purpose:** Fallback when no photo and no name
- **Tokens:** `--color-text-tertiary` (#6B6B6B) icon, `--color-bg-subtle` (#F9F9F9) background
- **Priority:** Generic placeholder

### Size Options

#### Extra Small (24px)
- **Diameter:** 24px
- **Font:** 10px / 14px for initials
- **Icon:** 12px Person icon
- **Border:** 1px
- **Use case:** Inline mentions, dense lists, small badges

#### Small (32px)
- **Diameter:** 32px
- **Font:** 12px / 16px for initials
- **Icon:** 16px Person icon
- **Border:** 1px
- **Use case:** Comments, activity feeds, topbar

#### Medium (40px) - Default
- **Diameter:** 40px
- **Font:** 14px / 20px for initials
- **Icon:** 20px Person icon
- **Border:** 1px
- **Use case:** User profiles, QC reports, standard lists

#### Large (56px)
- **Diameter:** 56px
- **Font:** 20px / 28px for initials
- **Icon:** 24px Person icon
- **Border:** 2px
- **Use case:** Profile pages, user settings, prominent display

#### Extra Large (80px)
- **Diameter:** 80px
- **Font:** 28px / 36px for initials
- **Icon:** 32px Person icon
- **Border:** 2px
- **Use case:** Profile headers, account settings main display

### Color Tokens

| Element | Light Token | Dark Token | Description |
|---------|-------------|------------|-------------|
| Border | `--avatar-border` (#E5E5E5) | `--avatar-border` (rgba(255,255,255,0.14)) | Subtle outline |
| Image background | #F9F9F9 | #2E372F | Background while loading |
| Initials text | #FFFFFF | #FFFFFF | White text on colored bg |
| Initials bg (hashed) | Various from palette | Various from palette | Based on user ID |
| Icon fallback | `--color-text-tertiary` (#6B6B6B) | `--color-text-tertiary` (#A0A0A0) | Person icon |
| Icon background | `--color-bg-subtle` (#F9F9F9) | `--color-bg-subtle` (#2E372F) | Neutral fill |
| Presence online | `--feedback-success` (#16a34a) | `--feedback-success` (#6BCB94) | Green dot |
| Presence away | `--feedback-warning` (#f59e0b) | `--feedback-warning` (#F2C94C) | Amber dot |
| Presence offline | `--color-stroke-default` (#D1D1D1) | `--color-stroke-default` (rgba(255,255,255,0.14)) | Gray dot |

---

## 🔄 States & Behaviors

### Default (Loaded)
- **Visual:** Photo displayed, 1px border, circular mask
- **Trigger:** Image successfully loaded
- **Duration:** Static
- **Tokens:** `--avatar-border`, image in grayscale or full color

### Loading
- **Visual:** Gray shimmer background, no image yet
- **Trigger:** Image URL set but not loaded
- **Duration:** Until image loads or errors
- **Tokens:** Shimmer animation on `--color-bg-subtle`

### Error / No Image (Initials)
- **Visual:** Colored background, white initials text centered
- **Trigger:** Image fails to load or no image URL provided
- **Duration:** Static
- **Tokens:** Background color from hash of user ID, white text
- **Logic:** Generate background color deterministically from user ID (consistent colors per user)

### No Name (Icon Fallback)
- **Visual:** Generic person icon, neutral gray background
- **Trigger:** No image and no name for initials
- **Duration:** Static
- **Tokens:** `--color-text-tertiary` icon, `--color-bg-subtle` background

### With Presence Indicator
- **Visual:** Small colored dot at bottom-right corner
- **Trigger:** Presence status enabled (online/away/offline)
- **Duration:** Static, updates with presence changes
- **Tokens:** Green (online), amber (away), gray (offline)
- **Size:** 8px dot for small avatars, 10px for medium+, 2px white border

### Hover (If Interactive)
- **Visual:** Subtle overlay, cursor pointer
- **Trigger:** Pointer enters avatar (only if clickable)
- **Duration:** 150ms transition
- **Tokens:** rgba(0,0,0,0.1) overlay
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
- Small avatars: 1px border
- Large avatars: 2px border
- Radius: 50% (fully circular) or 4px (rounded square)

**Initials:**
- 1 letter for single name
- 2 letters for first + last name ("John Doe" → "JD")
- Uppercase, centered, SemiBold font

**Presence Dot:**
- Size: 8-10px diameter
- Position: Bottom-right corner, overlapping avatar by 2px
- Border: 2px white border for separation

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
  - White #FFFFFF on generated colors: Ensure colors are dark enough
- Icon on background: Must meet 3:1 (UI component)
  - Gray #6B6B6B on light gray #F9F9F9: Meets 3:1 minimum

**Screen Reader:**
- **Role:** `role="img"` with descriptive label
- **Label:** `aria-label="John Doe, profile picture"` or `alt="John Doe"`
- **Decorative:** If purely decorative, use `aria-hidden="true"` or empty alt
- **Announcement:** "John Doe, profile picture" or "John Doe, online"

**Keyboard Navigation:**
- If clickable: Focusable with Tab, 2px focus ring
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
3. **Consistent sizing:** Use established sizes (24, 32, 40, 56, 80px), not arbitrary sizes

### Best Practices

**Do:**
- Use circular avatars for people (standard pattern)
- Provide initials fallback with generated color
- Use consistent sizes across similar contexts
- Include presence indicator when showing online status
- Handle loading and error states gracefully
- Use Person20Regular icon for generic fallback

**Don't:**
- Use avatars for non-person entities (products, companies)
- Make avatars square unless specific design reason
- Use low-contrast initials colors
- Forget alt text or aria-label
- Use avatars smaller than 24px (too small)
- Use avatars larger than 80px without purpose

### Decision Matrix

| Scenario | Size | Shape | Fallback |
|----------|------|-------|----------|
| Topbar current user | 32px | Circular | Initials |
| Comment author | 32px | Circular | Initials |
| QC inspector | 40px | Circular | Initials |
| User list table | 40px | Circular | Initials |
| Profile header | 80px | Circular | Initials |
| Team directory | 56px | Circular | Initials |
| Inline mention | 24px | Circular | Initials |

---

## 📱 Platform-Specific Adaptations

### Mobile (≤768px)
- **Sizes:** Use medium (40px) or large (56px) for touch-friendly
- **Presence:** 10px dot minimum for visibility
- **Touch target:** If clickable, minimum 44px tap area
- **Loading:** Show initials immediately, load image in background

### Desktop (>768px)
- **Sizes:** Small (32px) to large (56px) range
- **Hover:** Subtle overlay if interactive
- **Presence:** 8-10px dot size
- **High DPI:** Load 2x resolution images for retina displays

### Dark Mode
- Border uses light translucent color
- Icon uses light gray color
- Background for icon fallback uses dark surface
- Initials backgrounds remain vibrant colors
- Presence dots use light variants

---

## 🏭 ERP-Specific Guidelines

### Topbar Current User (Desktop)
- **Size:** 32px circular
- **Placement:** Top-right corner of topbar
- **Fallback:** User initials with generated color
- **Interactive:** Clickable, opens user menu
- **Presence:** Optional online indicator

### QC Inspector Avatar (Report)
- **Size:** 40px circular
- **Placement:** Next to inspector name and timestamp
- **Fallback:** Inspector initials
- **Interactive:** Non-interactive display
- **Notes:** Shows who performed inspection

### Comment Thread (Order Notes)
- **Size:** 32px circular
- **Placement:** Left of each comment
- **Fallback:** User initials
- **Interactive:** Optional click to view profile
- **Notes:** Consistent size for all comments

---

## 🔗 Related Components

**Often paired with:**
- **Text:** Username next to avatar
- **Badge:** Status or role badge near avatar
- **Dropdown:** User menu triggered by avatar click

**Component alternatives:**
- **Icon:** Use for non-person entities
- **Image:** Use for larger displays or non-profile images
- **Logo:** Use for companies/brands

---

## 📊 Implementation Checklist

- [ ] Avatar sizes are 24px, 32px, 40px, 56px, or 80px
- [ ] Border radius is 50% (circular) or 4px (rounded square)
- [ ] Border width is 1px (small) or 2px (large)
- [ ] Image uses object-fit: cover and object-position: center
- [ ] Initials fallback shows 1-2 letters, uppercase, centered
- [ ] Initials background color generated deterministically from user ID
- [ ] Icon fallback uses Person icon (20px for 40px avatar)
- [ ] Loading state shows shimmer on background
- [ ] Error state shows initials, not broken image
- [ ] Alt text or aria-label provided for all avatars
- [ ] Presence indicator is 8-10px with 2px white border
- [ ] Presence colors: green (online), amber (away), gray (offline)
- [ ] Hover state if interactive (subtle overlay, cursor pointer)
- [ ] Focus ring if interactive (2px accent, 2px offset)
- [ ] Dark mode uses light border and light icon colors

---

*Theme: Matcha Primary 🍵 Light Mode | Framework-Agnostic Specification | Aligned with docs/design.md*
