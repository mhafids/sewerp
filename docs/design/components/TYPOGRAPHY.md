# Typography Guide
## Plus Jakarta Sans for SewERP Design System

---

## 📋 Overview

SewERP Design System menggunakan **Plus Jakarta Sans** sebagai typeface utama untuk UI dan display, menggantikan Segoe UI Variable dari Microsoft. Keputusan ini dibuat dengan pertimbangan matang untuk konsistensi lintas platform, lisensi web, dan identitas brand Indonesia.

---

## 🎯 Why Plus Jakarta Sans?

### 1. Cross-Platform Consistency
**Problem:** Segoe UI hanya tersedia di Windows.

**Reality:**
- Portal lantai pabrik: Tablet Android
- Owner: Mac atau Windows laptop  
- Staff: Mix Windows/Linux/Mac
- Result: Desain hanya sesuai di Windows

**Solution:** Plus Jakarta Sans di-self-host → tampilan identik di semua platform.

---

### 2. Web License
**Problem:** Segoe UI Variable adalah font proprietary Microsoft.

**Legal:**
- ❌ Tidak boleh di-embed sebagai webfont
- ❌ Tidak boleh didistribusikan
- ❌ Hanya bisa andalkan OS (unreliable)

**Solution:** Plus Jakarta Sans berlisensi **SIL Open Font License** → bebas self-host.

---

### 3. Brand Identity
**Context:** Plus Jakarta Sans dirancang oleh Tokotype untuk identitas kota Jakarta.

**Benefit:**
- Memperkuat karakter SewERP sebagai produk Indonesia
- Lebih distinctive dibanding font sistem generik
- Professional tapi approachable

---

## 📊 Comparison: Plus Jakarta Sans vs Segoe UI

| Aspect | Plus Jakarta Sans | Segoe UI |
|--------|------------------|----------|
| **X-height** | Larger (more legible at small sizes) | Standard |
| **Width** | Slightly wider | Standard |
| **Weight** | 200-800 available | 300-700 (Variable: 300-700) |
| **License** | SIL OFL (free, embeddable) | Microsoft proprietary |
| **Availability** | Self-host everywhere | Windows only |
| **Character** | Warm, rounded, friendly | Neutral, technical |

---

## 🔤 Font Stack

### UI Text & Display
**Primary font:** Plus Jakarta Sans (self-hosted)

**Fallback chain:**
1. **Plus Jakarta Sans** (self-hosted) - Primary
2. **Segoe UI** (Windows fallback)
3. **system-ui** (generic system font)
4. **-apple-system** (San Francisco on macOS/iOS)
5. **Inter** (popular open-source alternative)
6. **sans-serif** (generic)

### Monospace (Numbers, Code)
**Primary font:** Cascadia Mono

**Fallback chain:**
1. **Cascadia Mono** - Primary
2. **Cascadia Code** - Alternative
3. **Consolas** - Windows fallback
4. **ui-monospace** - System monospace
5. **SFMono-Regular** - macOS monospace
6. **monospace** - Generic

**Usage:**
- Nominal Rupiah: `Rp 142.500.000`
- Order IDs: `#1ZTI8TUUYR`
- Quantities: `60 Pcs`
- Percentages: `58%`
- Timestamps: `10:45:23`

---

## ⚖️ Font Weights

### Available Weights

| Weight | Name | Usage |
|--------|------|-------|
| **400** | Regular | Body text, descriptions, labels |
| **500** | Medium | Captions (Plus Jakarta Sans specific) |
| **600** | SemiBold | Headings, buttons, strong emphasis |
| **700** | Bold | Brand wordmark, hero numbers only |

### Why Weight 500 (Medium)?

**Problem:** Plus Jakarta Sans memiliki goresan lebih tipis dari Segoe pada ukuran 12px.

**Solution:** Caption, metadata tabel, dan label kecil di Mobile menggunakan **weight 500** (bukan 400) agar tetap terbaca di bawah lampu pabrik.

**Comparison:**
- Segoe UI at 12px with weight 400: Readable
- Plus Jakarta Sans at 12px with weight 400: Too light
- Plus Jakarta Sans at 12px with weight 500: Better readability

---

## 📐 Type Scale (Fluent)

### Complete Scale

| Token | Size | Line | Weight | Usage |
|-------|------|------|--------|-------|
| **Caption 1** | 12px | 16px | 500 | Metadata, placeholder |
| **Caption 1 Strong** | 12px | 16px | 600 | Badge, KPI label uppercase |
| **Body 1** | 14px | 20px | 400 | Table, description, form label |
| **Body 1 Strong** | 14px | 20px | 600 | Button, sidebar menu, customer name |
| **Body 2** | 16px | 22px | 400 | Body text, notes, Mobile text |
| **Subtitle 2** | 16px | 22px | 600 | Card title, widget header |
| **Subtitle 1** | 20px | 28px | 600 | Brand "SewERP", OrderDetail title |
| **Title 3** | 24px | 32px | 600 | Page title Desktop, KPI value |
| **Title 2** | 28px | 36px | 600 | Hero KPI (optional) |
| **Display** | 32px | 40px | 600 | QC counter, Mobile stepper |

### Visual Hierarchy

**Caption 1 (12px/16px/500):**
- Smallest readable size
- Metadata labels
- Table timestamps
- Form field hints
- Badge labels

**Body 1 (14px/20px/400):**
- Default text size
- Table cells
- Form descriptions
- Sidebar labels
- Desktop UI text

**Body 1 Strong (14px/20px/600):**
- Button labels
- Active menu items
- Customer names
- Emphasized text

**Body 2 (16px/22px/400):**
- Mobile body text
- Input field text
- Longer paragraphs
- Notes and descriptions

**Subtitle 2 (16px/22px/600):**
- Card headers
- Section titles
- Widget labels
- Mobile page titles

**Subtitle 1 (20px/28px/600):**
- Brand "SewERP" wordmark
- Order detail titles
- Desktop section headers

**Title 3 (24px/32px/600):**
- Desktop page titles
- KPI values (non-monospace)
- Hero sections

**Display (32px/40px/600):**
- Large counters
- QC inspection numbers
- Mobile steppers
- Dashboard hero numbers

---

## 📏 Letter Spacing

### Tracking Values

**Display, Title 2, Title 3:**
- Letter spacing: `-0.01em`
- Tighter spacing for large text
- Improves visual density

**Subtitle 1, Subtitle 2:**
- Letter spacing: `0`
- No adjustment needed
- Natural spacing optimal

**Body 1, Body 2:**
- Letter spacing: `0`
- Default spacing
- Maximum readability

**Caption uppercase (badges, labels):**
- Letter spacing: `0.04em`
- Wider spacing for uppercase
- Improves legibility

**Monospace numbers:**
- Letter spacing: `-0.01em`
- Tighter for better alignment
- Maintains column readability

### Why Different from Fluent?

**Fluent (Segoe UI):**
- Display: `-0.02em`
- Title: `-0.01em`  
- Subtitle: `-0.005em`

**SewERP (Plus Jakarta Sans):**
- Display: `-0.01em` (less tight)
- Title: `-0.01em`
- Subtitle: `0` (no tracking)

**Reason:** Plus Jakarta Sans sudah naturally lebih rapat. Tracking negatif berlebihan membuat huruf terlalu cramped.

---

## 🔧 Metric Adjustments

### Known Differences

#### 1. Sidebar Labels (240px width)
**Issue:** Plus Jakarta Sans lebih lebar → label risiko terpotong lebih cepat.

**Visual comparison:**
- ❌ "Pengiriman (Logistik)" → Terpotong
- ✅ "Pengiriman" → Muat

**Rule:** Pendekkan teks label, jangan kecilkan font.

---

#### 2. Table Columns
**Issue:** Nama pelanggan/qty membungkus lebih cepat.

**Solution approach:**
- Use text truncation with ellipsis
- Apply `white-space: nowrap`
- Add `overflow: hidden`
- Apply `text-overflow: ellipsis`
- Show full text in tooltip on hover

**Rule:** Lebar kolom tetap dari design.md. Teks panjang → ellipsis + tooltip.

---

#### 3. Line Height
**Status:** Rasio `14/20` dan `16/22` **tetap aman** untuk Plus Jakarta Sans.

**Rule:** Jangan naikkan line-height demi "comfort" karena tinggi baris tabel dikunci 48px.

---

#### 4. Tabular Numbers
**Critical:** Plus Jakarta Sans mungkin TIDAK mendukung `font-feature-settings: 'tnum'`.

**Verification approach:**
- Test if tabular numbers feature works
- Compare digit widths (1 vs 8)
- Check alignment in columns

**Fallback strategy:**
If tabular numbers (`tnum`) not supported, use monospace font family (Cascadia Mono) for all financial numbers, quantities, and order IDs.

**Rule:** Semua nominal Rupiah, qty, progress, dan nomor order **WAJIB** memakai monospace jika `tnum` tidak tersedia.

---

## 📦 Font Loading

### Self-Hosted (Recommended)

**Preload strategy:**
- Preload critical fonts in HTML head
- Use Regular (400) and SemiBold (600) only
- WOFF2 format for best compression
- Add `crossorigin` attribute

**Font face declarations:**
- Separate declaration per weight
- WOFF2 format only (best browser support)
- `font-display: swap` for instant text rendering
- Load Regular (400), Medium (500), SemiBold (600)

### Why Self-Host?

1. **Offline capability** - Lantai pabrik tidak selalu online
2. **Performance** - Tidak ada DNS lookup ke CDN external
3. **Privacy** - Tidak leak data ke third party
4. **Reliability** - Tidak bergantung pada CDN uptime
5. **Control** - Subset font sesuai kebutuhan (Latin only)

---

## ⚡ Performance Optimization

### Font Subsetting

**Process:**
1. Install fonttools package via pip
2. Use pyftsubset command-line tool
3. Subset to Latin characters only (U+0020-007E, U+00A0-00FF)
4. Output as WOFF2 format

**Result:** ~40% size reduction (200KB → 120KB)

### Variable Font Option

**Consideration:** Plus Jakarta Sans tersedia sebagai variable font.

**Pro:**
- Satu file untuk multiple weights (400, 500, 600)
- Smaller total download (3 files × 120KB vs 1 file × 180KB)

**Con:**
- Dukungan `tnum` harus diverifikasi per file
- Tidak semua browser optimal dengan variable fonts

**Decision:** Use static fonts (400, 500, 600) untuk compatibility maksimal.

---

## ✅ Pre-Release Verification

### Checklist Wajib

- [ ] **Tabular Numbers:** Verifikasi `tnum` pada woff2 yang dikirim ke browser
- [ ] **Sidebar Labels:** Tidak ada label terpotong pada lebar 240px
- [ ] **Table Columns:** Tidak ada kolom yang wrap ke baris kedua pada 1440px
- [ ] **Mobile Text:** 16px/22px tetap nyaman pada lebar 390px
- [ ] **Touch Targets:** 48px minimum tidak terganggu oleh font metrics
- [ ] **Caption Contrast:** 12px weight 500 tetap lolos WCAG AA
- [ ] **Fallback Behavior:** Tata letak tidak berubah bentuk saat fallback dipakai

---

## 📊 Usage Guidelines

### Desktop Interface

**Page Title (h1):**
- Size: 24px
- Line height: 32px
- Weight: 600 (SemiBold)
- Letter spacing: -0.01em

**Section Title (h2):**
- Size: 20px
- Line height: 28px
- Weight: 600 (SemiBold)
- Letter spacing: 0

**Body Text (p):**
- Size: 14px
- Line height: 20px
- Weight: 400 (Regular)
- Letter spacing: 0

**Button:**
- Size: 14px
- Line height: 20px
- Weight: 600 (SemiBold)

**Table Cell (td):**
- Size: 14px
- Line height: 20px
- Weight: 400 (Regular)

**Caption (small):**
- Size: 12px
- Line height: 16px
- Weight: 500 (Medium - important!)

### Mobile Interface (Factory Floor)

**Page Title (h1):**
- Size: 20px
- Line height: 28px
- Weight: 600 (SemiBold)

**Body Text (p):**
- Size: 16px
- Line height: 22px
- Weight: 400 (Regular)

**Button:**
- Size: 16px
- Line height: 22px
- Weight: 600 (SemiBold)
- Text transform: uppercase
- Letter spacing: 0.04em

**KPI Value:**
- Size: 32px
- Line height: 40px
- Weight: 600 (SemiBold)
- Font family: Cascadia Mono (tabular numbers)

---

## 🔗 Resources

- [Plus Jakarta Sans on Google Fonts](https://fonts.google.com/specimen/Plus+Jakarta+Sans)
- [Tokotype (Designer)](https://tokotype.com/)
- [GitHub Repository](https://github.com/tokotype/PlusJakartaSans)
- [SIL Open Font License](https://scripts.sil.org/OFL)
- [Web Font Loading Best Practices](https://web.dev/font-best-practices/)

---

## 📝 Summary

### Key Points

✅ **Plus Jakarta Sans** adalah typeface utama (bukan Segoe UI)  
✅ **Self-host** untuk reliability & performance  
✅ **Weight 500** untuk Caption (khusus Plus Jakarta Sans)  
✅ **Monospace** untuk semua angka finansial & order IDs  
✅ **Verify `tnum`** sebelum production  
✅ **Fallback chain** ke Segoe UI → system-ui → Inter  
✅ **Subset to Latin** untuk smaller file size  
✅ **Preload** critical fonts (400, 600)  
✅ **font-display: swap** untuk better UX  

### Trade-offs Acknowledged

⚠️ **Lost:** "Windows otentik" feel  
✅ **Gained:** Cross-platform consistency, legal safety, brand identity  

⚠️ **Challenge:** Wider metrics → teks lebih panjang  
✅ **Solution:** Pendekkan label, ellipsis + tooltip  

⚠️ **Risk:** `tnum` might not work  
✅ **Fallback:** Monospace for all numbers  

---

*Typography Guide | Plus Jakarta Sans | Last updated: December 2026*