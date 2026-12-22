# DESIGN.md: SewERP — Sistem Operasional Pabrik Konveksi

**Revisi 2.0 — Microsoft Fluent Acrylic (Windows 11)**

**Instruksi untuk agent:** Baca seluruh file ini di awal setiap sesi desain, lalu kerjakan sesuai urutan di bawah. Semua angka di file ini adalah ukuran dalam piksel pada kanvas **1440 px** (Desktop — Owner/Admin Hub) atau **390 px** (Mobile — Factory Floor & QC Portal). Ikuti angka itu persis. Jangan mengecilkan, menggeser, atau menyederhanakan.

Dokumen ini diselaraskan dengan spesifikasi resmi SewERP pada:
- `docs/requirements/001-SRS.md`
- `docs/requirements/006-ui-ux-sitemap-wireframe.md`
- `docs/requirements/012-frontend-implementation-plan-and-testing.md`
- `docs/requirements/013-mobile-ui-ux-specification-and-testing.md`
- `frontend/tailwind.config.cjs` & `frontend/src/index.css`

---

## 0. Prinsip Desain: Fluent Acrylic, Bukan Glassmorphism Generik

Revisi ini mengganti arah visual lama (Soft-Morphism + Glassmorphism) dengan **Microsoft Fluent Design System**: material *Acrylic* berlapis, ikon *Fluent UI System Icons*, radius khas Windows 11, elevasi bertingkat, dan skala tipografi Fluent.

Satu penyesuaian dilakukan secara sadar: **typeface UI memakai Plus Jakarta Sans, bukan Segoe UI Variable.** Struktur, material, radius, dan elevasi tetap Fluent; hanya hurufnya yang menjadi milik brand SewERP. Alasannya ada di bagian 1.5 — konsistensi lintas perangkat, lisensi web, dan identitas produk. Konsekuensinya juga dicatat di sana: nuansa "Windows asli" berkurang, dan metrik huruf perlu disetel ulang.

### 0.1 Hierarki Material (wajib dipatuhi)

| Lapisan | Material | Contoh | Aturan |
|---|---|---|---|
| **Base canvas** | Solid, tanpa blur | Latar halaman, area konten | Tidak transparan. `--color-bg-canvas`. |
| **Content surface** | Solid / semi-solid | Kartu KPI, tabel, form, widget | Wajib solid agar teks dan angka nyaman dibaca. `--color-bg-surface`. |
| **Navigation chrome** | Acrylic | Topbar, sidebar, MobileHeader, MobileBottomNav | Acrylic tipis, border 1 px, tanpa shadow berat. |
| **Transient / elevated** | Acrylic + shadow | Dropdown, popover, command palette, modal, bottom sheet | Acrylic paling tebal, shadow elevasi 16–28, scrim di belakang modal. |

### 0.2 Aturan pemakaian Acrylic

- Acrylic **hanya** untuk navigasi dan permukaan sementara. **Dilarang** menerapkan Acrylic pada tabel data, form input, kartu KPI, kartu order, atau blok teks padat.
- Maksimal **3 lapisan Acrylic** terlihat bersamaan. Jangan menumpuk Acrylic di atas Acrylic tanpa scrim.
- Teks di atas Acrylic wajib memakai warna solid (`--color-text-primary` / `--color-text-secondary`), bukan teks transparan.
- Jika konten di belakang Acrylic ramai atau gelap (foto, tabel, chart), naikkan tint opacity ke **0.85** dan/atau tambahkan scrim `rgba(0, 0, 0, 0.24)`. Nilai default `0.70` dirancang agar blur 60 px terlihat jelas di atas konten dashboard, meniru flyout Windows 11.
- Sediakan fallback solid saat efek blur latar tidak didukung, saat pengguna mengaktifkan preferensi pengurangan transparansi, dan pada mode kontras paksa.

---

**Urutan kerja (kerjakan semuanya tanpa berhenti di tiap langkah, pakai tool `figcraft-app`):**
0. Persiapan:
   - Kalau sudah ada frame `Desktop` atau `Mobile` lama di canvas, hapus dulu keduanya, lalu bangun ulang dari awal sesuai file ini.
   - Cek font **Plus Jakarta Sans**. Font ini wajib tersedia dalam bobot Regular `400`, Medium `500`, dan SemiBold `600`; pasang di sistem operasi agar FigCraft bisa memakainya. Jika tidak tersedia, pakai fallback `Segoe UI` (Windows) atau `system-ui`, lalu `Inter`, dan catat fallback yang dipakai di laporan akhir. **Jangan memasang Segoe UI Variable sebagai font utama** — font itu milik Microsoft, tidak boleh di-embed untuk web, dan hanya ada di Windows.
   - Cek library **Fluent UI System Icons** (`@fluentui/svg-icons`) tersedia. Jangan memakai Lucide, FontAwesome, Material Icons, atau emoji sebagai ikon.
   - Cek koneksi ke FigCraft memakai tool `figcraft-app`. Kalau sudah terhubung, jangan tutup atau buka ulang FigCraft. Kalau belum terhubung, tutup FigCraft kalau sedang terbuka, lalu buka lagi dengan control channel: macOS `open -a FigCraft --args --control 7979`, Windows `Start-Process -FilePath "<path absolut figcraft.exe>" -ArgumentList "--control 7979"`. Cek channel nyala: macOS/Linux `lsof -nP -iTCP:7979 -sTCP:LISTEN`, Windows `netstat -ano | findstr 7979`. Lalu berhenti dan beri tahu pengguna untuk restart sesi dari folder ini.
1. Buat design token di FigCraft sesuai bagian 1. Jangan membangun layar/seksi sebelum token selesai.
2. Buat frame `Desktop` (1440 px) dan `Mobile` (390 px) sesuai bagian 4.
3. Bangun layar Desktop satu per satu: `AppShell` (`Topbar` + `Sidebar`), `Dashboard` (`SCR-DASH-OWNER`), `OrderList` (`SCR-ORD-LIST`), dan `OrderDetail` (`SCR-ORD-DETAIL`). Gunakan posisi `(x, y)`, lebar, tinggi, dan ukuran font persis seperti di bagian 2.
4. Bangun versi Mobile (390 px) sesuai bagian 2 (sub-bagian Mobile): `MobileHeader`, `FloorTaskboard` (`SCR-PROD-MY`), `QCCheck` (`SCR-QC-FORM`), dan `MobileBottomNav`.
5. Beri laporan akhir: apa yang berhasil, apa yang pakai placeholder, dan apa yang tidak sesuai `DESIGN.md`.

**Cara kerja (wajib):**
- Kirim beberapa elemen sekaligus dalam satu tool call (atau `batch`) kalau tool mendukung, tetapi pecah per sub-bagian layar (misalnya `Topbar`, `Sidebar`, baris KPI Cards, Funnel Pipeline, Tabel Pesanan) supaya tiap call selesai kurang dari 60 detik.
- Koneksi ke FigCraft punya batas 60 detik per request dan tidak diulang otomatis. Kalau satu call timeout atau error dengan pesan bahwa operasi "mungkin sudah selesai", cek dulu isi dokumen (`inspect_document`) sebelum mengulang, supaya elemen tidak dobel.
- Jangan membaca ulang node atau mengambil screenshot setelah tiap elemen atau tiap seksi.
- Periksa hasil di canvas hanya di tiga titik: (1) setelah `AppShell` + `Dashboard` Desktop selesai; (2) setelah seluruh `Desktop` selesai; (3) setelah `Mobile` selesai. Di tiap titik, kumpulkan semua yang meleset lalu perbaiki sekaligus.
- Jangan membangun ulang layar/seksi yang sudah benar.

**Aturan wajib:**
- Semua warna, font, ukuran teks, jarak, radius, shadow, dan ikon harus memakai token di bagian 1. Jangan membuat nilai baru di luar token.
- Teks tidak boleh menempel ke tepi, terpotong, atau saling bertumpuk.
- Setiap kotak teks diberi lebar tetap sesuai file ini supaya tidak pecah baris sembarangan.
- Angka finansial (`Rp ...`) dan kode pesanan Base-36 (`#1ZTI8TUUYR`) wajib memakai font monospace dengan perataan tabular agar kolom angka sejajar rapi.
- Di posture Mobile (390 px), semua target sentuh interaktif (tombol aksi, stepper, tab) **wajib memiliki tinggi minimal 48 px** dengan jarak antar tombol minimal **8 px** (standar ergonomi lantai pabrik konveksi).
- Kontras teks terhadap latar minimal memenuhi WCAG AA, dan untuk teks lantai pabrik (Mobile) diupayakan WCAG AAA (>= 7:1).
- Kalau aset foto (mis. thumbnail bukti cacat QC atau mockup desain) belum tersedia di repo, gunakan kotak placeholder `#F0F0F0` dengan border `#D1D1D1` dan label nama aset (mis. `defect_obras.jpg` / `polo-navy-v2.pdf`) lalu catat di laporan akhir.
- **Wajib Loading Skeleton Content:** Setiap layar, halaman list, halaman detail, widget, chart, maupun modal/bottom sheet yang mengambil atau memproses data dari backend **wajib memiliki state Loading Skeleton Content** (shimmer placeholder yang meniru geometri persis konten aslinya). Dilarang menampilkan layar kosong putih atau spinner polos penuh layar.
- Kalau ada tool yang gagal, tampilkan error aslinya. Jangan menebak.
- Kalau `Plus Jakarta Sans` tidak tersedia di FigCraft, pakai `Segoe UI` lalu `Inter` / System UI sebagai fallback dan catat di laporan akhir. Jangan mencampur beberapa font UI dalam satu layar, dan jangan mengganti ukuran teks untuk menutupi perbedaan metrik fallback.

---

## 1. Design Token

### 1.1 Formula Acrylic Surface (Fluent Material)

Acrylic SewERP terdiri dari lima lapisan yang wajib ada. Transparansi polos tanpa *luminosity layer*, *noise*, dan *1 px translucent border* **bukan** Acrylic.

| Komponen | Light Mode | Dark Mode |
|---|---|---|
| **Tint** | `rgba(252, 253, 252, 0.70)` | `rgba(34, 43, 37, 0.74)` |
| **Luminosity layer** | `rgba(255, 255, 255, 0.42)` | `rgba(255, 255, 255, 0.045)` |
| **Backdrop blur** | `60px` | `60px` |
| **Saturation** | `125%` | `125%` |
| **Noise opacity** | `0.035` | `0.045` |
| **Inner border (specular)** | `rgba(255, 255, 255, 0.72)` | `rgba(255, 255, 255, 0.09)` |
| **Outer stroke** | `rgba(0, 0, 0, 0.08)` | `rgba(0, 0, 0, 0.45)` |
| **Scrim di belakang modal** | `rgba(0, 0, 0, 0.24)` | `rgba(0, 0, 0, 0.48)` |

**Resep Acrylic (dijelaskan dalam kata):**

Acrylic dibentuk dari lima lapisan yang harus ada bersamaan. Lapisan pertama adalah tint, yaitu warna dasar permukaan dengan opasitas 70% di Light Mode dan 74% di Dark Mode (tint Dark memakai dasar matcha `#222B25`, bukan abu netral, agar selaras dengan permukaan kartu). Lapisan kedua adalah luminosity, yaitu selubung putih transparan 42% di Light Mode dan 4,5% di Dark Mode untuk mengangkat kontras tanpa menghilangkan warna di belakangnya. Lapisan ketiga adalah blur 60 px dengan saturasi 125%, sehingga isi di belakang permukaan melebur kuat menyerupai kedalaman flyout Windows 11 namun tidak menjadi kabur total. Lapisan keempat adalah noise halus 3,5% di Light Mode dan 4,5% di Dark Mode dengan blend mode overlay, berukuran sekitar 120 px, untuk menghilangkan kesan plastik dan meniru tekstur kaca Microsoft. Lapisan kelima adalah border: garis dalam 1 px putih transparan 72% di Light Mode atau 9% di Dark Mode, ditambah garis luar 1 px hitam transparan 8% di Light Mode atau 45% di Dark Mode.

Shadow mengikuti level elevasi: shadow-2 untuk permukaan chrome, shadow-16 untuk dropdown dan popover, shadow-28 untuk dialog dan bottom sheet. Teks dan ikon selalu berada di atas lapisan noise, tidak pernah di bawahnya.

**Perilaku fallback:** jika backdrop blur tidak didukung, jika pengguna mengaktifkan pengurangan transparansi, atau jika mode kontras paksa aktif, Acrylic harus berubah menjadi permukaan solid memakai warna surface. Noise dan blur dimatikan, tetapi border dan hierarki elevasi tetap dipertahankan.

**Catatan teknis:** CSS tidak dapat melakukan luminosity blend langsung terhadap isi di belakang elemen. Aproksimasi Fluent Web yang dipakai adalah lapisan putih transparan ditambah saturasi, blur, noise, dan border. Kombinasi ini tetap menghasilkan kedalaman Acrylic, bukan glassmorphism polos.

**Cara membuat di FigCraft:**
1. Buat frame/rectangle permukaan, isi dengan `--acrylic-tint`.
2. Aktifkan **Background Blur** `60` (atau Layer Blur jika background blur tidak tersedia) dan naikkan saturasi jika tersedia.
3. Tambahkan lapisan noise di atas fill: rectangle selebar frame, image fill dari tekstur noise, opacity `3.5%` (Light) / `4.5%` (Dark), blend mode `Overlay`.
4. Tambahkan **Stroke Inside** `1 px` `--acrylic-inner-border`; jika perlu, stroke luar `1 px` `--acrylic-outer-stroke`.
5. Tambahkan shadow sesuai level elevasi (Tabel 1.9). Untuk dropdown/modal, tambahkan scrim di belakangnya.
6. Letakkan semua layer teks/ikon **di atas** lapisan noise, bukan di bawahnya.

**Aturan elevasi Acrylic:**
- `Topbar`, `Sidebar`, `MobileHeader`, `MobileBottomNav`: Acrylic + `--shadow-2`, blur 60 px.
- `NotificationDropdown`, `ProfileDropdown`, `CommandPalette`, tooltip: Acrylic + `--shadow-16`.
- `Modal` / `Dialog`: Acrylic + `--shadow-28` + scrim.
- `BottomSheet`: Acrylic + `--shadow-28`, radius atas `12`.
- Kartu KPI, tabel, form: **solid**, shadow-2, border 1 px. Tidak memakai material Acrylic.

### 1.2 Warna Neutral (Fluent Neutral Ramp)

#### Light Mode
- **Canvas aplikasi (`--color-bg-canvas`):** `#F3F3F3`
- **Permukaan/kartu (`--color-bg-surface`):** `#FFFFFF`
- **Permukaan halus (`--color-bg-subtle`):** `#F9F9F9`
- **Permukaan tekan/hover (`--color-bg-hover`):** `rgba(0, 0, 0, 0.037)`
- **Permukaan pressed (`--color-bg-pressed`):** `rgba(0, 0, 0, 0.07)`
- **Stroke halus (`--color-stroke-subtle`):** `#E5E5E5`
- **Stroke default (`--color-stroke-default`):** `#D1D1D1`
- **Stroke kuat (`--color-stroke-strong`):** `#BDBDBD`
- **Teks utama (`--color-text-primary`):** `#1A1A1A`
- **Teks sekunder (`--color-text-secondary`):** `#5C5C5C`
- **Teks tersier (`--color-text-tertiary`):** `#6B6B6B` (dinaikkan dari `#757575` agar lolos AA di atas canvas)
- **Teks disabled (`--color-text-disabled`):** `#BDBDBD`

#### Dark Mode
Netral Dark memakai ramp **matcha** — hijau pudar desaturasi rendah selaras dengan accent `#6BCB94`, bukan abu netral.
- **Canvas aplikasi (`--color-bg-canvas`):** `#1B221D`
- **Permukaan/kartu (`--color-bg-surface`):** `#2A332C`
- **Permukaan halus (`--color-bg-subtle`):** `#2E372F`
- **Permukaan hover (`--color-bg-hover`):** `rgba(255, 255, 255, 0.06)`
- **Permukaan pressed (`--color-bg-pressed`):** `rgba(255, 255, 255, 0.10)`
- **Stroke halus (`--color-stroke-subtle`):** `#3C463E`
- **Stroke default (`--color-stroke-default`):** `#5C5C5C`
- **Stroke kuat (`--color-stroke-strong`):** `#757575`
- **Teks utama (`--color-text-primary`):** `#FFFFFF`
- **Teks sekunder (`--color-text-secondary`):** `#C7C7C7`
- **Teks tersier (`--color-text-tertiary`):** `#A0A0A0`
- **Teks disabled (`--color-text-disabled`):** `#6E6E6E`

### 1.3 Warna Aksen & Domain

**Accent produk tetap Matcha** agar identitas SewERP tidak hilang. Acrylic adalah *material system*, bukan keharusan biru Microsoft. Jika ingin tampilan Windows murni, ganti hanya token `--color-accent-*` ke `#0078D4`; komponen tidak perlu diubah.

| Peran | Light | Dark | Pemakaian |
|---|---|---|---|
| **Accent base** | `#3F7D58` | `#6BCB94` | CTA utama, tab aktif, focus ring |
| **Accent hover** | `#356B4B` | `#7DD9A5` | Hover CTA |
| **Accent pressed** | `#2B583D` | `#8FE0B0` | Pressed CTA |
| **Accent tint** | `rgba(63, 125, 88, 0.12)` | `rgba(107, 203, 148, 0.16)` | Selected nav, chip aktif |
| **On accent** | `#FFFFFF` | `#0B120F` | Teks/ikon di atas accent |
| **Accent text** | `#356B4B` | `#8FE0B0` | Link teks, ikon aktif |

**Warna domain (disesuaikan agar lolos kontras teks):**

| Domain | Light (teks/ikon) | Dark (teks/ikon) | Fill dekoratif |
|---|---|---|---|
| IAM / Auth | `#5C5C5C` | `#C7C7C7` | `#F0F0F0` / `#2E372F` |
| CRM / Customers | `#0F6CBD` | `#6CB8F6` | `#EAF4FD` / `#102A3D` |
| Ordering | `#3F7D58` | `#6BCB94` | `#E8F5EC` / `#152920` |
| Production | `#9A5B00` | `#F2C94C` | `#FFF4CE` / `#2D2410` |
| QC | `#B8325C` | `#F48FB1` | `#FCE8EF` / `#2D1722` |
| Billing | `#3F7D58` | `#6BCB94` | `#E8F5EC` / `#152920` |
| Fulfillment | `#0F6E6A` | `#5FD3C8` | `#E6F7F5` / `#102A28` |

**Warna umpan balik operasional:**
- **Success:** `#0F7B3F` (Light) / `#6BCB94` (Dark)
- **Warning:** `#9A5B00` (Light) / `#F2C94C` (Dark)
- **Danger / Blocker:** `#C42B1C` (Light) / `#FF99A4` (Dark)
- **Info:** `#0F6CBD` (Light) / `#6CB8F6` (Dark)

### 1.4 Token Status Badge

Badge memakai gaya **Fluent Badge**: tinggi `24` (Desktop) / `28` (Mobile), padding horizontal `8`, radius `4`, border `1 px`, font `12` SemiBold, letter-spacing `+0.04em`, teks uppercase. Ikon status memakai Fluent UI System Icons ukuran `12`/`16`, bukan emoji.

| Status | Light: bg / text / border | Dark: bg / text / border | Ikon status |
|---|---|---|---|
| `draft` | `#F5F5F5` / `#5C5C5C` / `#D1D1D1` | `rgba(255,255,255,0.06)` / `#C7C7C7` / `rgba(255,255,255,0.14)` | `Circle12Regular` |
| `confirmed` / `awaiting_dp` | `#FFF4CE` / `#6B4A00` / `#F2C94C` | `rgba(242,201,76,0.14)` / `#F2C94C` / `rgba(242,201,76,0.35)` | `CircleHalfFill12Regular` |
| `in_production` | `#E8F5EC` / `#245C3C` / `#A7D3B8` | `rgba(107,203,148,0.14)` / `#8FE0B0` / `rgba(107,203,148,0.38)` | `Circle12Filled` |
| `qc_in_progress` | `#FCE8EF` / `#8A2447` / `#F0A9C0` | `rgba(244,143,177,0.14)` / `#F9B4CB` / `rgba(244,143,177,0.38)` | `Circle12Filled` |
| `ready_to_ship` | `#E6F7F5` / `#0B5A56` / `#8FD9D3` | `rgba(95,211,200,0.14)` / `#5FD3C8` / `rgba(95,211,200,0.35)` | `CircleHalfFill12Regular` |
| `shipped` | `#EAF4FD` / `#0B4F7A` / `#9CCBEF` | `rgba(108,184,246,0.14)` / `#9CCBEF` / `rgba(108,184,246,0.35)` | `Airplane12Filled` |
| `delivered` | `#E8F7EE` / `#0B5B33` / `#9ADBB4` | `rgba(107,203,148,0.14)` / `#8FE0B0` / `rgba(107,203,148,0.35)` | `CheckmarkCircle12Filled` |
| `cancelled` | `#F0F0F0` / `#616161` / `#C7C7C7` | `rgba(255,255,255,0.06)` / `#A0A0A0` / `rgba(255,255,255,0.12)` | `DismissCircle12Filled` |
| `blocked` / `rework` | `#FDECEA` / `#8E1B12` / `#F1A7A0` | `rgba(255,153,164,0.14)` / `#FF99A4` / `rgba(255,153,164,0.38)` | `Warning12Filled` |

### 1.5 Tipografi (Plus Jakarta Sans)

**Keputusan typeface.** Typeface UI SewERP adalah **Plus Jakarta Sans**, bukan Segoe UI Variable. Tiga alasan yang mendasarinya:

1. **Konsistensi lintas perangkat.** Segoe hanya ada di Windows. Portal lantai pabrik diakses dari tablet Android, owner memakai Mac atau laptop Windows, dan sebagian staf memakai Linux. Dengan Segoe, tampilan hanya sesuai desain di satu sistem operasi. Plus Jakarta Sans di-self-host sehingga tampil identik di semua perangkat.
2. **Lisensi.** Segoe UI dan Segoe UI Variable adalah font berlisensi Windows dan tidak boleh di-embed atau didistribusikan sebagai webfont. Satu-satunya cara memakainya adalah bergantung pada OS, yang berarti tampilan tidak bisa dikunci. Plus Jakarta Sans berlisensi SIL Open Font License sehingga bebas di-self-host.
3. **Identitas brand.** Plus Jakarta Sans dirancang Tokotype untuk identitas kota Jakarta. Untuk produk Indonesia dengan aksen Matcha, ini memperkuat karakter SewERP dibandingkan font bawaan sistem operasi yang terlihat generik.

**Yang hilang dan harus diakui.** Fluent sangat tipografis: Acrylic ditambah Segoe menghasilkan kesan Windows 11. Dengan Plus Jakarta Sans, hasilnya adalah **struktur dan material Fluent dengan typeface brand** — bukan replika Windows. Karena itu dokumen ini tidak lagi boleh menyebut tipografinya "Windows otentik". Yang tetap otentik adalah material Acrylic, skala ukuran, radius, elevasi, dan sistem ikonnya.

**Font stack:**
- **UI Text:** `"Plus Jakarta Sans", "Segoe UI", system-ui, -apple-system, "Inter", sans-serif`
- **Display / Heading:** `"Plus Jakarta Sans", "Segoe UI", system-ui, -apple-system, "Inter", sans-serif`
- **Monospace:** `"Cascadia Mono", "Cascadia Code", Consolas, ui-monospace, "SFMono-Regular", monospace`

Plus Jakarta Sans tidak punya keluarga Display terpisah seperti Segoe UI Variable Display, jadi UI dan judul memakai keluarga yang sama dan dibedakan lewat ukuran serta bobot. Segoe UI diletakkan setelahnya sebagai fallback untuk pengguna Windows bila webfont gagal dimuat; `system-ui` menangani sisanya.

**Bobot yang dipakai:** `400` Regular, `500` Medium, `600` SemiBold, dan `700` Bold hanya untuk wordmark brand serta angka hero. Bobot `500` ditambahkan khusus karena Plus Jakarta Sans punya goresan lebih tipis daripada Segoe pada ukuran 12 px; caption, metadata tabel, dan label kecil di Mobile memakai `500` agar tetap terbaca di bawah lampu pabrik. Bobot `800` dan `200` tidak dipakai.

**Metrik dan penyetelan.** Plus Jakarta Sans punya x-height lebih besar serta bentuk huruf lebih lebar dan bulat dibanding Segoe. Pada ukuran 14 px ia terlihat lebih besar dan lebih lapang. Konsekuensi yang wajib ditangani:

- **Sidebar 240 px.** Label menu 14 px SemiBold berisiko terpotong lebih cepat. Jika sebuah label tidak muat, **pendekkan teks labelnya**, jangan mengecilkan ukuran font. Contoh: "Pengiriman (Logistik)" menjadi "Pengiriman".
- **Tabel Desktop.** Kolom nama pelanggan dan qty akan lebih cepat membungkus. Lebar kolom tetap mengikuti bagian 2; teks panjang dipotong dengan elipsis dan tooltip, bukan dibiarkan turun ke baris kedua karena tinggi baris dikunci 48 px.
- **Line-height.** Rasio `14/20` dan `16/22` tetap aman untuk Plus Jakarta Sans. Jangan menaikkan line-height demi kenyamanan karena tinggi baris tabel dan item sidebar sudah ditetapkan.
- **Tracking.** Karena hurufnya sudah cukup rapat secara alami, negatif tracking Fluent dikurangi: Display dan Title memakai `-0.01em`, Subtitle `0`, Body `0`. Jika judul 24–32 px terlihat terlalu rapat, setel ke `0`; jangan pernah memakai nilai positif untuk judul.
- **Angka.** Jangan mengasumsikan angka Plus Jakarta Sans bersifat tabular. Dukungan fitur `tnum` pada file yang di-self-host **wajib diverifikasi sebelum dipakai untuk kolom angka**. Jika tidak tersedia atau tidak konsisten, seluruh nominal, qty, progres, dan nomor order tetap memakai monospace.

**Skala tipografi:**

| Token Fluent | Size / Line-height | Weight | Pemakaian di SewERP |
|---|---|---|---|
| **Caption 1** | `12 / 16` | 500 | metadata tanggal, keterangan kecil, placeholder |
| **Caption 1 Strong** | `12 / 16` | 600 | label KPI uppercase, badge, label tab BottomNav |
| **Body 1** | `14 / 20` | 400 | isi tabel, deskripsi, breadcrumb, label form |
| **Body 1 Strong** | `14 / 20` | 600 | tombol Desktop, menu sidebar aktif, nama pelanggan |
| **Body 2** | `16 / 22` | 400 | isi body utama, catatan, teks Mobile |
| **Subtitle 2** | `16 / 22` | 600 | judul kartu, judul widget |
| **Subtitle 1** | `20 / 28` | 600 | brand `SewERP`, judul OrderDetail, judul halaman Mobile |
| **Title 3** | `24 / 32` | 600 | judul halaman Desktop, nilai KPI utama |
| **Title 2** | `28 / 36` | 600 | angka KPI hero (opsional, jika ruang cukup) |
| **Display** | `32 / 40` | 600 | angka stepper QC / counter besar Mobile |

Caption 1 dinaikkan dari `400` ke `500`; ini satu-satunya penyimpangan bobot dari token Fluent, dan alasannya adalah x-height serta ketebalan goresan Plus Jakarta Sans pada ukuran 12 px.

**Letter-spacing:**
- Display, Title 2, Title 3: `-0.01em`
- Subtitle 1, Subtitle 2: `0`
- Body 1, Body 2: `0`
- Caption uppercase: `+0.04em`
- Monospace: `-0.01em`

**Aturan angka:** semua nominal Rupiah, qty, progres, dan nomor order memakai `--font-mono` dengan perataan tabular agar kolom sejajar. Ini tidak berubah dan justru menjadi jaring pengaman bila Plus Jakarta Sans ternyata tidak mendukung angka tabular.

**Pemuatan font di produksi.** Font di-self-host dari server aplikasi, bukan dari CDN eksternal, karena koneksi di lantai pabrik tidak selalu stabil dan permintaan ke pihak ketiga memperlambat render pertama. Yang dimuat hanya tiga bobot: `400`, `500`, dan `600`, dalam format woff2 dengan subset Latin. Bobot `700` hanya dimuat bila wordmark atau angka hero benar-benar memakainya. Gunakan `font-display: swap`, dan preload hanya dua berkas paling kritis yaitu `400` dan `600`. Opsi variable font boleh dipakai untuk menggabungkan beberapa bobot dalam satu berkas, dengan syarat dukungan angka tabular tetap diverifikasi pada build variable tersebut.

**Perilaku fallback.** Jika webfont gagal dimuat, pengguna Windows melihat Segoe UI, pengguna lain melihat system UI. Ini degradasi yang dapat diterima: ukuran teks sudah ditetapkan dalam piksel, sehingga tata letak tidak boleh berubah bentuk. Jangan mengompensasi perbedaan metrik fallback dengan mengubah ukuran font atau lebar kolom.

**Verifikasi wajib sebelum rilis:**
1. Dukungan `tnum` pada berkas woff2 yang benar-benar dikirim ke browser.
2. Tidak ada label sidebar yang terpotong pada lebar 240 px.
3. Tidak ada kolom tabel yang membungkus ke baris kedua pada lebar 1440 px.
4. Teks Mobile 16/22 tetap nyaman pada lebar 390 px dan target sentuh 48 px tidak terganggu.
5. Caption 12 px dengan bobot 500 tetap memenuhi kontras AA, karena goresan tipis menurunkan keterbacaan yang dirasakan meskipun rasio kontrasnya sama.
6. Perbedaan rendering antara kanvas FigCraft dan browser dicatat di laporan akhir.

### 1.6 Ikonografi (Fluent UI System Icons)

- **Library wajib:** `@fluentui/svg-icons` (Fluent UI System Icons). **Dilarang** memakai Lucide, FontAwesome, Material Icons, Heroicons, atau emoji sebagai ikon UI.
- **Gaya:** `Regular` untuk kondisi default; `Filled` hanya untuk kondisi aktif/terpilih (nav aktif, tab aktif, toggle on, status terpilih).
- **Ukuran grid:** `12` (ikon status di badge), `16` (tombol kecil, input, badge), `20` (menu sidebar, topbar, tab BottomNav), `24` (header Mobile, tombol aksi utama, empty state).
- **Warna:** ikon mewarisi `currentColor`. Jangan memberi stroke manual; ikon Fluent sudah berupa path terisi.
- **Aksesibilitas:** ikon dekoratif memakai `aria-hidden="true"`; ikon tombol harus punya `aria-label`.

**Tabel pemetaan ikon lama ke Fluent UI System Icons:**

| Konteks | Ikon lama (Lucide) | Fluent Regular | Fluent Filled (aktif) | Ukuran |
|---|---|---|---|---|
| Dashboard | `LayoutDashboard` | `Home24Regular` | `Home24Filled` | 20 |
| Pelanggan / CRM | `Users` | `People24Regular` | `People24Filled` | 20 |
| Pesanan | `ShoppingBag` | `ShoppingBag24Regular` | `ShoppingBag24Filled` | 20 |
| Produksi | `Factory` | `Board24Regular` | `Board24Filled` | 20 |
| QC / Inspeksi | `ShieldCheck` | `ShieldCheckmark24Regular` | `ShieldCheckmark24Filled` | 20 |
| Pembayaran | `CreditCard` | `Payment24Regular` | `Payment24Filled` | 20 |
| Pengiriman | `Truck` | `VehicleTruck24Regular` | `VehicleTruck24Filled` | 20 |
| Pengguna & Peran | `UserCog` | `PersonSettings20Regular` | `PersonSettings20Filled` | 20 |
| Pencarian | `Search` | `Search24Regular` | - | 16 / 20 |
| Tema terang | `Sun` | `WeatherSunny24Regular` | `WeatherSunny24Filled` | 20 |
| Tema gelap | `Moon` | `WeatherMoon24Regular` | `WeatherMoon24Filled` | 20 |
| Notifikasi | `Bell` | `Alert24Regular` | `Alert24Filled` | 20 |
| Chevron dropdown | `ChevronDown` | `ChevronDown24Regular` | - | 16 |
| Tambah | `Plus` | `Add24Regular` | `Add24Filled` | 16 / 20 |
| Cetak | `Printer` | `Print24Regular` | `Print24Filled` | 16 / 20 |
| WhatsApp / chat | `MessageSquare` | `Chat24Regular` | `Chat24Filled` | 16 / 20 |
| Kamera / scan | `Camera` | `Camera24Regular` | `Camera24Filled` | 20 / 24 |
| Peringatan | `AlertTriangle` | `Warning24Regular` | `Warning24Filled` | 16 / 24 |
| Sukses | `CheckCircle2` | `CheckmarkCircle24Regular` | `CheckmarkCircle24Filled` | 16 / 20 |
| Gagal / batal | `XCircle` | `DismissCircle24Regular` | `DismissCircle24Filled` | 16 / 20 |
| Menu | `Menu` | `Navigation24Regular` | `Navigation24Filled` | 20 |
| Daftar tugas | `ClipboardList` | `ClipboardTaskListLtr24Regular` | `ClipboardTaskListLtr24Filled` | 20 / 24 |
| Riwayat | `History` | `History24Regular` | `History24Filled` | 20 |
| Filter | `Filter` | `Filter24Regular` | `Filter24Filled` | 16 |
| Urutkan | `ArrowUpDown` | `ArrowSort24Regular` | - | 16 |
| Panah kanan | `ArrowRight` | `ArrowRight24Regular` | - | 16 |
| Unduh | `Download` | `ArrowDownload24Regular` | - | 16 |
| Unggah | `UploadCloud` | `ArrowUpload24Regular` | - | 16 |
| PDF | `FileText` | `DocumentPdf24Regular` | - | 16 |
| Invoice | `Receipt` | `Receipt24Regular` | `Receipt24Filled` | 16 / 20 |
| Uang | `DollarSign` | `Money24Regular` | `Money24Filled` | 16 / 20 |
| Validasi QC | `ClipboardCheck` | `ClipboardCheckmark24Regular` | `ClipboardCheckmark24Filled` | 20 |
| Kirim | `Send` | `Send24Regular` | `Send24Filled` | 16 / 20 |
| Urgent | `AlertOctagon` | `AlertUrgent24Regular` | `AlertUrgent24Filled` | 16 / 24 |
| Kotak / stok | `Package` | `Box24Regular` | `Box24Filled` | 16 / 20 |
| Edit | `Pencil` | `Edit24Regular` | `Edit24Filled` | 16 |
| Hapus | `Trash2` | `Delete24Regular` | `Delete24Filled` | 16 |
| Lihat | `Eye` | `Eye24Regular` | `Eye24Filled` | 16 |
| Salin | `Copy` | `Copy24Regular` | `Copy24Filled` | 16 |
| Tutup | `X` | `Dismiss24Regular` | - | 16 / 20 |
| Centang | `Check` | `Checkmark24Regular` | - | 16 |
| Jam | `Clock` | `Clock24Regular` | - | 16 |
| Kalender | `Calendar` | `CalendarLtr24Regular` | `CalendarLtr24Filled` | 16 |
| Gedung | `Building2` | `Building24Regular` | `Building24Filled` | 16 |
| Telepon | `Phone` | `Phone24Regular` | `Phone24Filled` | 16 |
| Email | `Mail` | `Mail24Regular` | `Mail24Filled` | 16 |
| Dokumen | `File` | `Document24Regular` | `Document24Filled` | 16 |
| Folder | `Folder` | `Folder24Regular` | `Folder24Filled` | 16 |
| Refresh | `RefreshCw` | `ArrowSync24Regular` | - | 16 |
| Info | `Info` | `Info24Regular` | `Info24Filled` | 16 |
| Error | `AlertCircle` | `ErrorCircle24Regular` | `ErrorCircle24Filled` | 16 |
| Chart | `BarChart3` | `ChartMultiple24Regular` | - | 20 |
| Scan barcode | `ScanLine` | `QrCode24Regular` | - | 20 / 24 |

### 1.7 Jarak (Spacing)

Kelipatan 4 px: `4`, `8`, `12`, `16`, `24`, `32`, `48`.
- Padding dalam kartu Desktop: `24` (atau `16` untuk kartu padat).
- Jarak antar kartu grid: `16` atau `24`.
- Padding konten Desktop: `32`.
- Padding konten Mobile: `16`.
- Jarak minimum antar tombol sentuh di Mobile: `8`.
- Tinggi target sentuh Mobile: `>= 48`.

### 1.8 Radius (Windows 11)

| Elemen | Radius |
|---|---|
| Tombol, input, tab, icon button, badge | `4` |
| Kartu, panel, tabel, widget, dropdown, dialog | `8` |
| Bottom sheet (sudut atas) | `12` |
| Avatar, pill, progress bar | `999` |
| Thumbnail foto | `8` |

Jangan memakai radius `16`/`24` untuk kartu. Radius besar hanya untuk elemen bulat (avatar/pill) atau sudut atas bottom sheet.

### 1.9 Elevasi & Shadow (Fluent)

| Level | Token | Nilai | Pemakaian |
|---|---|---|---|
| 0 | `--shadow-0` | `none` | Canvas, tabel datar |
| 2 | `--shadow-2` | `0 1px 2px rgba(0,0,0,0.14), 0 0 2px rgba(0,0,0,0.12)` | Kartu, topbar, sidebar |
| 4 | `--shadow-4` | `0 2px 4px rgba(0,0,0,0.14), 0 0 2px rgba(0,0,0,0.12)` | Kartu hover, input focus |
| 8 | `--shadow-8` | `0 4px 8px rgba(0,0,0,0.14), 0 0 2px rgba(0,0,0,0.12)` | Tooltip, chip mengambang |
| 16 | `--shadow-16` | `0 8px 16px rgba(0,0,0,0.14), 0 0 2px rgba(0,0,0,0.12)` | Dropdown, popover, notifikasi |
| 28 | `--shadow-28` | `0 14px 28px rgba(0,0,0,0.24), 0 0 8px rgba(0,0,0,0.20)` | Dialog, modal, bottom sheet |
| 64 | `--shadow-64` | `0 32px 64px rgba(0,0,0,0.24), 0 0 8px rgba(0,0,0,0.20)` | Command palette full-screen |

**Dark mode:** naikkan opasitas shadow (gunakan `rgba(0,0,0,0.40)` dan `rgba(0,0,0,0.55)`) dan andalkan border 1 px untuk memisahkan lapisan. Jangan memakai shadow berwarna (colored glow).

### 1.10 Interaksi, Fokus & Motion

**State permukaan:**

| State | Light | Dark |
|---|---|---|
| Default | transparan | transparan |
| Hover | `rgba(0, 0, 0, 0.037)` | `rgba(255, 255, 255, 0.06)` |
| Pressed | `rgba(0, 0, 0, 0.07)` | `rgba(255, 255, 255, 0.10)` |
| Selected | `rgba(63, 125, 88, 0.12)` | `rgba(107, 203, 148, 0.16)` |
| Disabled bg | `#F0F0F0` | `#2E372F` |
| Disabled text | `#BDBDBD` | `#6E6E6E` |

**Focus indicator (wajib terlihat):**
- Default: garis fokus accent setebal 2 px dengan jarak 2 px dari tepi elemen.
- Di atas accent fill: dua lapis garis, yaitu 2 px warna permukaan lalu 2 px warna teks utama, agar tetap terlihat di atas tombol berwarna.
- Jangan menghapus indikator fokus tanpa pengganti. Fokus hanya boleh muncul saat elemen diakses lewat keyboard.

**Motion:**
- Durasi: hover `150ms`, pressed `100ms`, flyout/dropdown `200ms`, dialog/bottom sheet `250ms`.
- Easing: `cubic-bezier(0.33, 0, 0.67, 1)` (Fluent standard).
- Tidak ada bounce, tidak ada scale lebih dari `1.02`.
- Saat pengguna mengaktifkan preferensi pengurangan animasi, matikan transisi non-esensial.

**Selected nav:** latar accent tint + indikator vertikal `3 x 16` radius `999` di sisi kiri + ikon Filled + teks SemiBold. Bukan garis bawah, bukan shadow berwarna.

### 1.11 Aksesibilitas (WCAG)

- Teks normal minimal `4.5:1`; teks besar (>= 24 px atau >= 18.66 px bold) minimal `3:1`.
- Mobile lantai pabrik: target `7:1` untuk teks kritis (angka QC, tombol aksi, status).
- Jangan menaruh teks abu-abu tipis di atas Acrylic. Gunakan `--color-text-secondary` minimal.
- Pasangan kontras acuan:
  - `#1A1A1A` di `#FFFFFF` = `17.4:1`
  - `#5C5C5C` di `#FFFFFF` = `6.7:1`
  - `#FFFFFF` di `#3F7D58` = `4.9:1`
  - `#1A1A1A` di `#F3F3F3` = `15.7:1`
  - `#FFFFFF` di `#C42B1C` = `5.7:1`
  - `#0B5A56` di `#E6F7F5` = `7.3:1`
- Status tidak boleh dibedakan hanya lewat warna; sertakan ikon Fluent + label teks.
- Target sentuh Mobile minimal `48 x 48`, jarak `8`.
- `forced-colors`: gunakan `Canvas`, `CanvasText`, `Highlight`; matikan noise dan backdrop blur.

### 1.12 Loading Skeleton Content

Semua layar dan widget yang memuat data backend (`Dashboard`, `OrderList`, `OrderDetail`, `FloorTaskboard`, `QCCheck`, `NotificationDropdown`, `MobileNotificationSheet`) wajib menampilkan skeleton yang meniru geometri aslinya. Shell navigasi (Topbar, Sidebar, MobileHeader, MobileBottomNav) tetap tampil stabil.

- **Light:** base `#EDEDED`, highlight shimmer `#F7F7F7`, sekunder `#E0E0E0`.
- **Dark:** base `#2E372F`, highlight shimmer `#404B42`, sekunder `#354037`.
- **Radius:** teks `4`, tombol/input `4`, kartu `8`, avatar/badge/progress `999`.
- **Animasi:** shimmer `1.2s` linear infinite; matikan saat `prefers-reduced-motion`.
- **CLS:** tinggi skeleton harus sama dengan konten akhir; tombol Mobile tetap `>= 48`.

---

## 2. Tata Letak, Konten, dan Warna per Seksi

### A. DESKTOP (Lebar 1440 px — Owner & Admin Hub)

Kanvas Desktop menampilkan **Application Shell (`SCR-SHELL-DESKTOP`)** bersama tiga tampilan inti yang disusun berurutan secara vertikal di dalam area konten utama (atau sebagai frame layar berurutan agar seluruh spesifikasi Desktop terlihat lengkap). Koordinat dihitung dari sudut kiri atas masing-masing seksi/layar.

#### 1. `AppShell` (`Topbar` + `Sidebar` — `SCR-SHELL-DESKTOP`)

- **Acuan:** `006-ui-ux-sitemap-wireframe.md` bagian 5.1 & proporsi shell pada `docs/designs/Screenshot 2026-12-02 at 00-54-25 CRM Admindek Dashboard Template.png` (diadaptasi ke Fluent Acrylic terang, bukan sidebar gelap pekat).
- **Topbar (Header Global):**
  - Posisi: `x = 0`, `y = 0`, lebar `1440`, tinggi `48`, material **Acrylic** (`rgba(252,253,252,0.70)` + blur 60 px), border bawah `1 px` `rgba(0,0,0,0.08)`, shadow `--shadow-2`.
  - **Brand Logo (kiri):** area lebar `240` (sejajar sidebar), padding kiri `24`. Kotak logo `32 x 32` radius `8` latar `#3F7D58` dengan teks `S` putih Bold (`16`), diikuti teks `"SewERP"` (`Subtitle 1` `20/28`, SemiBold, `#1A1A1A`) di `x = 68`.
  - **Tanpa kotak pencarian.** Global search / Command Palette sengaja tidak ditempatkan di Topbar; Topbar hanya memuat brand, toggle tema, ikon notifikasi, dan profil. Pencarian global diakses via shortcut keyboard (mis. `Ctrl+K`) jika fitur tersebut diaktifkan, bukan sebagai input permanen di header.
  - **Aksi Kanan:** berakhir di `x = 1416` (padding kanan `24`).
    - Tombol Theme Toggle: kotak `32 x 32`, radius `4`, ikon `WeatherSunny24Regular` / `WeatherMoon24Regular` `20`, warna `#5C5C5C` (Light) / `#C7C7C7` (Dark). Hover `rgba(0,0,0,0.037)`.
    - Tombol Notifikasi: kotak `32 x 32`, radius `4`, ikon `Alert24Regular` `20` `#5C5C5C`, badge angka `"3"` (`Caption 1 Strong` `12`, putih, lingkaran `16` `#C42B1C`) di kanan atas. Memicu **`NotificationDropdown`** (`x = 888, y = 52`, lebar `320`, tinggi `276`, Acrylic + `--shadow-16`, radius `8`) berisi header `"Notifikasi (3 Baru)"` + `"Tandai dibaca"`, 3 item notifikasi dengan ikon status Fluent (Matcha/Sakura/Amber), dan footer `"Lihat Semua Notifikasi"` + `ArrowRight24Regular`.
    - Profil User (`x = 1216`, lebar `200`, tinggi `32`): Avatar lingkaran `28 x 28` latar `#E8F5EC` teks `"BS"` (`Caption 1 Strong`, `#356B4B`), teks `"Budi Santoso (Admin)"` (`Body 1 Strong` `14/20`, `#1A1A1A`), ikon `ChevronDown24Regular` `16` `#5C5C5C`. Memicu **`ProfileDropdown`** (`x = 1216, y = 52`, lebar `200`, tinggi `216`, Acrylic + `--shadow-16`, radius `8`) berisi info peran `"Owner - Workshop Pusat"`, menu `"Profil Saya"`, `"Pengaturan Workshop"`, `"Ganti Peran / Shift"`, dan `"Keluar"` dengan ikon Fluent masing-masing.
- **Sidebar Navigasi (kiri):**
  - Posisi: `x = 0`, `y = 48`, lebar `240`, tinggi penuh mengikuti tinggi Desktop, material **Acrylic**, border kanan `1 px` `rgba(0,0,0,0.08)`, padding `12`.
  - Daftar menu vertikal (tiap item lebar `216`, tinggi `36`, radius `4`, jarak antar item `4`, teks `Body 1 Strong` `14/20`, ikon `20`):
    1. `Dashboard` (aktif: latar `rgba(63,125,88,0.12)`, teks `#356B4B`, ikon `Home24Filled`, indikator kiri `3 x 16` radius `999` `#3F7D58`)
    2. `Pelanggan (CRM)` (teks `#5C5C5C`, ikon `People24Regular`)
    3. `Pesanan (Orders)` (teks `#5C5C5C`, ikon `ShoppingBag24Regular`)
    4. `Produksi (SPK)` (teks `#5C5C5C`, ikon `Board24Regular`)
    5. `Inspeksi (QC)` (teks `#5C5C5C`, ikon `ShieldCheckmark24Regular`)
    6. `Pembayaran` (teks `#5C5C5C`, ikon `Payment24Regular`)
    7. `Pengiriman` (teks `#5C5C5C`, ikon `VehicleTruck24Regular`)
    8. Garis pemisah `1 px` `#E5E5E5` dengan margin vertikal `8`
    9. `Pengguna & Peran` (teks `#5C5C5C`, ikon `PersonSettings20Regular`, khusus Owner)
- **Area Konten Utama:** mulai `x = 240`, `y = 48`, lebar `1200`, latar `#F3F3F3` (Light) / `#1B221D` (Dark), padding `32` (lebar isi efektif `1136`, dari `x = 272` sampai `x = 1408`).

#### 2. `Dashboard` (`SCR-DASH-OWNER` — Executive Command Center)

- **Acuan:** `006-ui-ux-sitemap-wireframe.md` bagian 5.3, `docs/designs/Screenshot 2026-12-02 at 00-54-25 CRM Admindek Dashboard Template.png` (daftar aktivitas dengan status dot & tombol aksi cepat), dan `docs/designs/Screenshot 2026-12-02 at 00-55-54 Invoice Admindek Dashboard Template.png` (strip 4 KPI ringkas & quick action tiles).
- **Ukuran seksi konten:** lebar `1200`, tinggi `844`, latar `#F3F3F3` (Light) / `#1B221D` (Dark).
- **Header Seksi (`y = 32`):**
  - Kiri (`x = 32`): Judul `"Ringkasan Bisnis"` (`Title 3` `24/32`, SemiBold, `#1A1A1A`) dan subjudul `"Periode: November 2026"` (`Body 1` `14/20`, Regular, `#5C5C5C`).
  - Kanan (berakhir `x = 1168`): Dropdown filter `"30 Hari Terakhir"` lebar `184`, tinggi `32`, latar `#FFFFFF`, border `1 px` `#D1D1D1`, radius `4`, ikon `ChevronDown24Regular` `16`.
- **Baris 4 KPI Cards (`y = 104`, tinggi `132`, jarak antar kartu `16`, lebar tiap kartu `272`):**
  - Posisi x tiap kartu: `32`, `320`, `608`, `896`. Semua kartu **solid** `#FFFFFF` (Light) / `#2A332C` (Dark), border `1 px` `#E5E5E5` / `#3C463E`, radius `8`, padding `20`, shadow `--shadow-2`. **Tidak memakai Acrylic.**
  - **Kartu 1 (Omset):** label `"OMSET BULAN INI"` (`Caption 1 Strong` `12/16`, `#5C5C5C`), nilai `"Rp 142.500.000"` (`Title 3` `24/32`, SemiBold Monospace, `#1A1A1A`), badge `"+14% vs bln lalu"` (`Caption 1` `12`, `#0F7B3F`, latar `#E8F7EE`, radius `4`).
  - **Kartu 2 (Order Aktif):** label `"ORDER AKTIF"` (`Caption 1 Strong` `12`, `#5C5C5C`), nilai `"18 Pesanan"` (`Title 3` `24`, SemiBold, `#1A1A1A`), keterangan `"8 Jahit, 4 Sablon, 6 Lainnya"` (`Caption 1` `12`, `#6B6B6B`).
  - **Kartu 3 (Bottleneck):** label `"BOTTLENECK WORKSHOP"` (`Caption 1 Strong` `12`, `#5C5C5C`), nilai `"3 SPK Tertahan"` (`Title 3` `24`, SemiBold, `#C42B1C`), link aksi `"Cek Bottleneck"` + `ArrowRight24Regular` (`Caption 1 Strong` `12`, `#C42B1C`).
  - **Kartu 4 (Piutang):** label `"PIUTANG BELUM LUNAS"` (`Caption 1 Strong` `12`, `#5C5C5C`), nilai `"Rp 38.200.000"` (`Title 3` `24`, SemiBold Monospace, `#1A1A1A`), link aksi `"Lihat Piutang"` + `ArrowRight24Regular` (`Caption 1 Strong` `12`, `#356B4B`).
- **Funnel Pipeline Produksi (`x = 32`, `y = 260`, lebar `1136`, tinggi `104`, solid `#FFFFFF` / `#2A332C`, border `1 px` `#E5E5E5` / `#3C463E`, radius `8`, padding `20`):**
  - Judul: `"PERJALANAN PRODUKSI (FUNNEL PIPELINE)"` (`Caption 1 Strong` `12`, `#5C5C5C`, uppercase).
  - 5 tahap horizontal berurutan dengan ikon `ArrowRight24Regular` `16` di antaranya (tinggi kotak `44`, radius `4`, latar `#F9F9F9` / `#2E372F`, border `#E5E5E5` / `#3C463E`, indikator kiri `3 px`):
    - `Draft: 3` (abu-abu `#5C5C5C`) - `Menunggu DP: 4` (amber `#9A5B00`) - `Produksi: 8` (matcha `#3F7D58`) - `QC: 3` (sakura `#B8325C`) - `Siap Kirim: 2` (teal `#0F6E6A`).
- **Baris Bawah 2 Kolom (`y = 388`, tinggi `200`, jarak `24`):**
  - **Kiri - Pesanan Mendesak (`x = 32`, lebar `664`):** solid `#FFFFFF` / `#2A332C`, border `1 px` `#E5E5E5` / `#3C463E`, radius `8`, padding `20`. Judul `"PESANAN MENDESAK (DEADLINE < 3 HARI)"` (`Caption 1 Strong` `12`, `#1A1A1A`).
    - Baris 1: `"#1ZTI8TUUYR - CV Maju Garment - Sisa 2 Hari"` + progress bar `#3F7D58` 75% (`Jahit`).
    - Baris 2: `"#1ZTI8ABCDE - PT Sinar Abadi - Sisa 1 Hari"` + badge `"MENDESAK"` (`#C42B1C`, latar `#FDECEA`, ikon `Warning12Filled`) + progress bar `#9A5B00` 50% (`Sablon`).
  - **Kanan - Aktivitas Terbaru (`x = 720`, lebar `448`):** solid `#FFFFFF` / `#2A332C`, border `1 px` `#E5E5E5` / `#3C463E`, radius `8`, padding `20`. Judul `"AKTIVITAS TERBARU & AUDIT"` (`Caption 1 Strong` `12`, `#1A1A1A`).
    - 3 log ringkas (`Caption 1` `12` / `Body 1` `14`): `"10:45 Joko menyelesaikan Jahit SPK #1ZTI8TUUYR (60 Pcs)"`, `"09:30 Pembayaran DP dicatat: Rp 5.000.000"`, `"08:15 QC Lolos: Kaos Olahraga"`.
- **Tren Omset & Output Produksi (`Chart.js`, `x = 32`, `y = 612`, lebar `1136`, tinggi `208`, solid `#FFFFFF` / `#2A332C`, border `1 px` `#E5E5E5` / `#3C463E`, radius `8`, padding `20`):**
  - Header kiri: `"TREN OMSET & OUTPUT PRODUKSI (7 HARI TERAKHIR)"` (`Caption 1 Strong` `12`, `#1A1A1A`).
  - Header kanan: Legenda inline `Circle12Filled Omset (Rp)` (`#3F7D58` / `#6BCB94`) dan `Square12Filled Output Jahit (Pcs)` (`#0F6E6A` / `#5FD3C8`).
  - Canvas Chart.js (mixed bar + line/area): sumbu X `Sen`-`Min`, sumbu Y kiri `Rp 0`-`Rp 30 Jt` (tabular monospace), gridlines halus `#E5E5E5` / `#3C463E`, area gradient lembut di bawah garis tren omset. Chart berada di atas permukaan solid, bukan Acrylic.

#### 3. `OrderList` (`SCR-ORD-LIST` — Katalog Manajemen Pesanan)

- **Acuan:** `006-ui-ux-sitemap-wireframe.md` bagian 5.4 & `docs/designs/Screenshot 2026-12-02 at 00-55-09 List Invoice Admindek Dashboard Template.png` (tab filter dengan badge jumlah, toolbar cari, dan baris tabel ber-avatar + pil status).
- **Ukuran seksi konten:** lebar `1200`, tinggi `460`, latar `#F3F3F3` / `#1B221D`.
- **Header & CTA (`y = 24`):**
  - Kiri (`x = 32`): `"Manajemen Pesanan"` (`Title 3` `24/32`, SemiBold, `#1A1A1A`).
  - Kanan (berakhir `x = 1168`): Tombol `"+ Buat Pesanan Baru"`, lebar `184`, tinggi `32`, radius `4`, latar `#3F7D58`, teks `#FFFFFF` (`Body 1 Strong` `14/20`), ikon `Add24Regular` `16`. Hover `#356B4B`, pressed `#2B583D`.
- **Tab Filter Cepat (`x = 32`, `y = 80`, tinggi `32`):**
  - Tab horizontal dengan jarak `8`: `Semua (24)` (aktif: latar `rgba(63,125,88,0.12)`, teks `#356B4B`, border `1 px` `#3F7D58`, radius `4`), `Menunggu DP (4)`, `Dalam Produksi (12)`, `QC (3)`, `Siap Kirim (5)` (default: teks `#5C5C5C`, border transparan).
- **Toolbar Pencarian & Sort (`x = 32`, `y = 128`, tinggi `32`):**
  - Input cari `"Cari no order / pelanggan..."` lebar `400`, tinggi `32`, latar `#FFFFFF`, border `#D1D1D1`, radius `4`, ikon `Search24Regular` `16`.
  - Dropdown `"Filter Deadline"` lebar `180` dan `"Urutkan: Terdekat"` lebar `180`, tinggi `32`, radius `4`, border `#D1D1D1`.
- **Tabel Data Pesanan (`x = 32`, `y = 176`, lebar `1136`, solid `#FFFFFF` / `#2A332C`, border `1 px` `#E5E5E5` / `#3C463E`, radius `8`, shadow `--shadow-2`):**
  - Header tabel (tinggi `40`, latar `#F9F9F9` / `#2E372F`, teks `Caption 1 Strong` `12` `#5C5C5C` uppercase): `No. Order`, `Pelanggan`, `Qty`, `Deadline`, `Status`, `Bayar`, `Aksi`.
  - 3 Baris contoh (tinggi tiap baris `48`, border bawah `#E5E5E5` / `#3C463E`):
    1. `#1ZTI8TUUYR` (monospace SemiBold) | `CV Maju Garment` | `60 Pcs` | `25 Nov 2026` | Badge `PRODUKSI` (matcha) | Badge `DP 50%` (amber) | Tombol `Detail` tinggi `28`, radius `4`.
    2. `#1ZTI8ABC12` (monospace SemiBold) | `SMA Negeri 1` | `120 Pcs` | `28 Nov 2026` | Badge `MENUNGGU DP` (amber) | Badge `BELUM BAYAR` (slate) | Tombol `Detail`.
    3. `#1ZTI8XYZ89` (monospace SemiBold) | `Komunitas Gowes` | `35 Pcs` | `20 Nov 2026` | Badge `SIAP KIRIM` (teal) | Badge `LUNAS` (emerald) | Tombol `Kirim`.

#### 4. `OrderDetail` (`SCR-ORD-DETAIL` — Pusat Kendali Pesanan)

- **Acuan:** `006-ui-ux-sitemap-wireframe.md` bagian 5.6, `docs/designs/Screenshot 2026-12-02 at 00-55-45 Detail Invoice Admindek Dashboard Template.png` (toolbar ikon aksi atas & ringkasan tagihan), serta `docs/designs/Screenshot 2026-12-02 at 00-55-29 Create Invoice Admindek Dashboard Template.png` (pola kartu ringkasan item & catatan).
- **Ukuran seksi konten:** lebar `1200`, tinggi `620`, latar `#F3F3F3` / `#1B221D`.
- **Header Order (`x = 32`, `y = 24`, lebar `1136`):**
  - Kiri: Breadcrumb `"Dashboard > Orders > #1ZTI8TUUYR"` (`Caption 1` `12`, `#6B6B6B`), Judul `"Order #1ZTI8TUUYR - CV Maju Garment"` (`Subtitle 1` `20/28`, SemiBold, `#1A1A1A`), metadata `"Dibuat: 18 Nov 2026 - Deadline: 25 Nov 2026 (7 Hari Lagi)"` (`Body 1` `14`, `#5C5C5C`).
  - Kanan: Tombol sekunder tinggi `32`, radius `4`, border `#D1D1D1`, latar `#FFFFFF`: `Cetak SPK`, `Cetak Invoice`, `Salin WA` dengan ikon Fluent `16`.
- **Status Gate Stepper (`x = 32`, `y = 112`, lebar `1136`, tinggi `64`, solid `#FFFFFF` / `#2A332C`, border `#E5E5E5` / `#3C463E`, radius `8`):**
  - 5 langkah horizontal: `[CheckmarkCircle12Filled 1. Konfirmasi]` - `[CheckmarkCircle12Filled 2. Desain ACC]` - `[CheckmarkCircle12Filled 3. DP 50%]` - `[Circle12Filled 4. Produksi]` - `[Circle12Regular 5. Kirim]`. Langkah lulus `#0F7B3F`, langkah aktif `#3F7D58`, langkah terkunci `#BDBDBD`. Jangan memakai emoji centang.
- **Grid 4 Widget Modular (`y = 196`, 2 kolom x 2 baris, jarak `24`, lebar kolom kiri `664`, lebar kolom kanan `448`):**
  1. **`OrderItemsWidget` (`x = 32`, `y = 196`, tinggi `192`):** Item 1 `Kaos Polo Bordir Lacoste (60 Pcs)`, spek `Lacoste CVC 24s - Navy - Bordir Komp`, matriks ukuran `S:10, M:25, L:20, XL:5`, desain `polo-navy-v2.pdf` + ikon `DocumentPdf24Regular` + status `[CheckmarkCircle12Filled ACC Konsumen]`, tombol `Cetak Lembar SPK Pabrik` tinggi `32`.
  2. **`OrderBillingWidget` (`x = 720`, `y = 196`, tinggi `192`):** Total Order `Rp 5.100.000`, Terbayar `Rp 2.550.000`, Sisa Tagihan `Rp 2.550.000` (semua monospace rata kanan), Status `[DP LUNAS (50%)]`, tombol primer matcha `#3F7D58` `"+ Catat Pelunasan"` tinggi `32`, radius `4`.
  3. **`OrderProductionWidget` (`x = 32`, `y = 412`, tinggi `184`):** `SPK #1ZTI8TUUYR-1 (Kaos Polo)`, Tahap Saat Ini `[JAHIT (SEWING)]`, Operator `Joko Supriyanto`, Progress bar `#3F7D58` `35/60 Pcs (58%)`, Kendala `Tidak ada kendala aktif`.
  4. **`OrderFulfillmentWidget` (`x = 720`, `y = 412`, tinggi `184`):** Status Kirim `[BELUM SIAP]`, Syarat Kirim: `[CheckmarkCircle12Filled] QC Lolos 100% (58 Pass)` dan `[DismissCircle12Filled] Pelunasan Tagihan (50%)` (merah `#C42B1C`), catatan `"Lunasi pembayaran untuk membuka cetak Surat Jalan."`.

---

### B. MOBILE (Lebar 390 px — Factory Floor & QC Portal)

Acuan: `006-ui-ux-sitemap-wireframe.md` bagian 6 & `013-mobile-ui-ux-specification-and-testing.md`.
Padding kiri-kanan konten `16` px (lebar isi efektif `358` px, mulai `x = 16` sampai `x = 374`). Seluruh tombol aksi wajib memiliki tinggi minimal **`48` px** dengan jarak antar tombol minimal **`8` px**.

#### 1. `MobileHeader` (Sticky Top)

- **Posisi:** `x = 0`, `y = 0`, lebar `390`, tinggi `56`, material **Acrylic** (`rgba(252,253,252,0.70)` + blur 60 px), border bawah `1 px` `rgba(0,0,0,0.08)`, padding kiri-kanan `16`.
- **Isi (sejajar vertikal di tengah):**
  - Kiri: Tombol Hamburger (`40 x 40`, radius `4`, ikon `Navigation24Regular` `20`), teks `"SewERP"` (`Subtitle 1` `20/28`, SemiBold, `#1A1A1A`), badge peran `"PROD"` (`Caption 1 Strong` `12`, latar `#FFF4CE`, teks `#6B4A00`, border `#F2C94C`, radius `4`).
  - Kanan: Tombol Scan Kamera (`40 x 40`, radius `4`, ikon `Camera24Regular` `20` `#3F7D58`) dan Avatar `"J"` (`36 x 36`, lingkaran `#E8F5EC`, teks `#356B4B` SemiBold).

#### 2. `FloorTaskboard` (`SCR-PROD-MY` — Tugas Operator Lantai Pabrik)

- **Posisi:** mulai `y = 56`, latar `#F3F3F3` / `#1B221D`, padding `16`.
- **Banner Scan Barcode SPK (`x = 16`, `y = 72`, lebar `358`, tinggi `52`):**
  - Tombol besar latar `#E8F5EC`, border `1 px` `#3F7D58`, radius `8`, ikon `QrCode24Regular` `20` + teks `"Scan Barcode SPK Lembar Kerja Fisik"` (`Body 1 Strong` `14`, `#356B4B`).
- **Judul Seksi (`x = 16`, `y = 140`):** `"TUGAS AKTIF HARI INI"` (`Caption 1 Strong` `12`, `#5C5C5C`, uppercase).
- **Kartu SPK Aktif (`x = 16`, `y = 164`, lebar `358`, tinggi `380`, solid `#FFFFFF` / `#2A332C`, border `1 px` `#E5E5E5` / `#3C463E`, radius `8`, padding `16`, shadow `--shadow-2`):**
  - Nomor SPK: `"SPK #1ZTI8TUUYR - Item 1"` (`Subtitle 2` `16`, SemiBold Monospace, `#1A1A1A`).
  - Nama Produk: `"Kaos Polo Bordir Lacoste Navy"` (`Subtitle 1` `20/28`, SemiBold, `#1A1A1A`).
  - Target: `"Target: 60 Pcs (S:10, M:25, L:20, XL:5)"` (`Body 1` `14`, Regular, `#5C5C5C`).
  - Tahapan & Progres (`y = 264`):
    - Badge tahapan `"JAHIT (SEWING)"` (latar `#FFF4CE`, teks `#6B4A00`, border `#F2C94C`, radius `4`).
    - Teks progres `"35 / 60 Selesai (58%)"` (`Body 2` `16`, SemiBold Monospace, `#1A1A1A`).
    - Progress bar tinggi `12`, radius `999`, latar `#E5E5E5`, isi `#3F7D58` lebar `58%`.
  - **3 Tombol Aksi Ibu Jari (lebar penuh `326`, tinggi masing-masing `48`, jarak antar tombol `8`, radius `8`):**
    1. `"+ CATAT PROGRES CEPAT"` - latar `#3F7D58`, teks `#FFFFFF` (`Body 2` `16`, SemiBold), ikon `Add24Regular` `20`.
    2. `"LAPOR KENDALA MESIN/BAHAN"` - latar `#FDECEA`, border `1 px` `#F1A7A0`, teks `#8E1B12` (`Body 1 Strong` `14`, SemiBold), ikon `Warning24Regular` `20`.
    3. `"SELESAIKAN SEMUA & KIRIM KE QC"` - latar `#E8F7EE`, border `1 px` `#9ADBB4`, teks `#0B5B33` (`Body 1 Strong` `14`, SemiBold), ikon `CheckmarkCircle24Regular` `20`.
- **Antrean Berikutnya (`x = 16`, `y = 560`):**
  - Judul `"ANTREAN BERIKUTNYA (2 SPK Menunggu)"` (`Caption 1 Strong` `12`, `#5C5C5C`).
  - Kartu ringkas tinggi `76`, solid `#FFFFFF` / `#2A332C`, border `#E5E5E5` / `#3C463E`, radius `8`: `"SPK #1ZTI8ABCDE - Kemeja Drill (40 Pcs)"` + `"Siap Jahit setelah potong selesai"`.

#### 3. `QCCheck` (`SCR-QC-FORM` — Inspeksi Mutu Sentuh)

- **Posisi:** ditempatkan di bawah `FloorTaskboard` pada kanvas Mobile (mulai `y = 676`, tinggi `560`, latar `#F3F3F3` / `#1B221D`, padding `16`) sebagai layar kedua Mobile.
- **Header Kartu Inspeksi (`x = 16`, `y = 692`, lebar `358`, solid `#FFFFFF` / `#2A332C`, border `#E5E5E5` / `#3C463E`, radius `8`, padding `16`):**
  - Badge `"INSPEKSI KUALITAS (QC)"` (sakura `#B8325C`, latar `#FCE8EF`, border `#F0A9C0`, ikon `ShieldCheckmark24Regular` `16`), SPK `"#1ZTI8TUUYR - Kaos Polo Bordir"`, Total Batch `"60 Pcs"` (SemiBold Monospace).
  - **2 Kotak Counter Berdampingan (`y = 776`, masing-masing lebar `159`, tinggi `88`, jarak `8`, radius `8`):**
    - Kiri (Lolos): latar `#E8F7EE`, border `#9ADBB4`, label `"Jumlah Lolos (Pass)"` (`Caption 1 Strong` `12`, `#0B5B33`), angka `"58 Pcs"` (`Display` `32/40`, SemiBold Monospace, `#0F7B3F`).
    - Kanan (Cacat): latar `#FDECEA`, border `#F1A7A0`, label `"Jumlah Cacat"` (`Caption 1 Strong` `12`, `#8E1B12`), angka `"2 Pcs"` (`Display` `32/40`, SemiBold Monospace, `#C42B1C`).
  - **Rincian Cacat & Foto Bukti (`y = 880`):**
    - Kategori `"Jahitan / Obras"`, Tingkat `"Perlu Rework"`, Catatan `"Obras bagian ketiak lepas 2 pcs"`.
    - Thumbnail placeholder foto cacat `96 x 96` radius `8` latar `#F0F0F0` border `#D1D1D1` label `"defect_obras.jpg"`, di samping tombol `"+ Tambah Foto"` tinggi `48`, radius `8`, ikon `Camera24Regular` `20`.
  - **Tombol Validasi Final (`y = 1136`, lebar `326`, tinggi `52`, radius `8`, latar `#3F7D58`, teks `#FFFFFF` `Body 2` `16` SemiBold):**
    - `"SIMPAN & VALIDASI HASIL QC"` dengan ikon `CheckmarkCircle24Regular` `20`.

#### 4. `MobileBottomNav` (Sticky Bottom + Safe Area)

- **Posisi:** menempel di dasar frame Mobile (`y = 1236`, tinggi `64`, lebar `390`, material **Acrylic**, border atas `1 px` `rgba(0,0,0,0.08)`).
- **4 Tab Sejajar (lebar tiap tab `97.5`, tinggi `64`, ikon `20` + label `Caption 1 Strong` `12`):**
  1. `Tugas` (aktif: ikon `ClipboardTaskListLtr24Filled`, teks `#356B4B`, SemiBold, indikator atas `3 x 16` radius `999` `#3F7D58`)
  2. `Antrean` (`#5C5C5C`, ikon `ClipboardTaskListLtr24Regular`)
  3. `QC` (`#5C5C5C`, ikon `ShieldCheckmark24Regular`)
  4. `Riwayat` (`#5C5C5C`, ikon `History24Regular`)

---

## 3. Referensi & Aset

### Referensi Visual (`docs/designs/`)

Ambil **tata letak, hierarki informasi, dan proporsi grid** dari screenshot di folder `docs/designs/`, lalu **modernisasi dengan Fluent Acrylic Windows 11** serta warna/font/ikon pada bagian 1 (jangan menyalin teks dummy Inggris, brand Admindek, atau sidebar gelap pekatnya):
- `docs/designs/Screenshot 2026-12-02 at 00-54-25 CRM Admindek Dashboard Template.png`: Acuan shell aplikasi (topbar dengan shortcut `Ctrl+K`, ikon notifikasi, breadcrumb) dan daftar aktivitas/antrean ber-avatar + status dot.
- `docs/designs/Screenshot 2026-12-02 at 00-55-54 Invoice Admindek Dashboard Template.png`: Acuan strip KPI 4 kolom, panel ringkasan tren, dan panel notifikasi/aktivitas.
- `docs/designs/Screenshot 2026-12-02 at 00-55-09 List Invoice Admindek Dashboard Template.png`: Acuan `OrderList` (tab filter dengan pill counter `Semua (24)`, toolbar pencarian, dan tabel data bersih).
- `docs/designs/Screenshot 2026-12-02 at 00-55-29 Create Invoice Admindek Dashboard Template.png`: Acuan `SCR-ORD-FORM` (baris metadata 4 kolom, kartu pelanggan, tabel item + tombol tinted `+ Tambah Item`, ringkasan biaya kanan).
- `docs/designs/Screenshot 2026-12-02 at 00-55-21 Edit Invoice Admindek Dashboard Template.png`: Acuan mode edit pesanan & matriks item.
- `docs/designs/Screenshot 2026-12-02 at 00-55-45 Detail Invoice Admindek Dashboard Template.png`: Acuan `OrderDetail` & `SCR-INV-PRINT` (baris ikon aksi cetak/unduh/WA di atas, ringkasan tagihan rapi).

### Referensi Spesifikasi Internal
- `docs/requirements/006-ui-ux-sitemap-wireframe.md`: Wireframe `SCR-SHELL-DESKTOP`, `SCR-DASH-OWNER`, `SCR-ORD-LIST`, `SCR-ORD-DETAIL`, `SCR-PROD-MY`, dan `SCR-QC-FORM`.
- `docs/requirements/013-mobile-ui-ux-specification-and-testing.md`: Spesifikasi ergonomi sentuh (`>= 48 px`), `MobileHeader`, `MobileBottomNav`, dan `AdaptiveSheetModal`.
- `frontend/src/index.css` & `frontend/tailwind.config.cjs`: Token warna semantik dan domain (`--color-ordering`, `--color-production`, `--color-qc`, `--color-billing`, `--color-fulfillment`).

**Mood keseluruhan:** tenang, presisi, dan produktif khas **Windows 11 Fluent**. Navigasi berlapis *Acrylic* dengan *noise* halus dan *1 px translucent border*; konten padat tetap solid agar nyaman dibaca seharian; aksen **Matcha** (`#3F7D58` / `#6BCB94`) mempertahankan identitas SewERP; tipografi **Plus Jakarta Sans** memberi karakter brand yang konsisten di semua perangkat; ikon **Fluent UI System Icons**; radius `4`/`8`; elevasi Fluent `shadow-2` sampai `shadow-28`.

---

## 4. Struktur Frame

Setiap frame mendukung dua mode tema (**Light** default siang hari dan **Dark** untuk kerja malam/pencahayaan redup; dapat dibuat varian `Desktop (Dark)` dan `Mobile (Dark)` menggunakan token Dark Mode pada bagian 1):
- **Desktop:** lebar `1440`, tinggi `1972`, layout vertikal, latar `#F3F3F3` (Light) / `#1B221D` (Dark).
  - `AppShell` (`Topbar` tinggi `48` di `y = 0`, `Sidebar` lebar `240` di `x = 0, y = 48` memanjang sampai bawah)
  - Di dalam area konten (`x = 240`, lebar `1200`, mulai `y = 48`):
    - `Dashboard` (`SCR-DASH-OWNER`): tinggi `844` (`y = 48` sampai `892`)
    - `OrderList` (`SCR-ORD-LIST`): tinggi `460` (`y = 892` sampai `1352`)
    - `OrderDetail` (`SCR-ORD-DETAIL`): tinggi `620` (`y = 1352` sampai `1972`)
- **Mobile:** lebar `390`, tinggi `1300`, layout vertikal, latar `#F3F3F3` (Light) / `#1B221D` (Dark).
  - `MobileHeader`: tinggi `56` (`y = 0` sampai `56`)
  - `FloorTaskboard` (`SCR-PROD-MY`): tinggi `620` (`y = 56` sampai `676`)
  - `QCCheck` (`SCR-QC-FORM`): tinggi `560` (`y = 676` sampai `1236`)
  - `MobileBottomNav`: tinggi `64` (`y = 1236` sampai `1300`)

Aturan penamaan layer/frame di FigCraft: `Desktop`, `Mobile`, `AppShell`, `Topbar`, `Sidebar`, `Dashboard`, `OrderList`, `OrderDetail`, `MobileHeader`, `FloorTaskboard`, `QCCheck`, `MobileBottomNav`.

---

## 5. Panduan Penerapan (Non-Kode)

Bagian ini menjelaskan cara menerapkan desain ke aplikasi tanpa menuliskan kode. Semua nilai tetap mengacu pada token di bagian 1. File yang menjadi acuan utama adalah stylesheet global dan konfigurasi Tailwind di frontend, tetapi isi teknisnya tidak diulang di sini.

### 5.1 Fondasi

Pertama, pindahkan seluruh token warna, tipografi, radius, shadow, dan material Acrylic ke stylesheet global. Nama token harus konsisten: canvas, surface, subtle, stroke, text, accent, domain, status, acrylic, dan elevation. Setelah itu, daftarkan token yang sama di konfigurasi Tailwind agar komponen tidak perlu menulis nilai warna atau radius langsung.

Aktifkan dark mode berbasis kelas, bukan hanya mengandalkan preferensi sistem. Pasang **Plus Jakarta Sans** sebagai font UI dan judul dalam bobot 400, 500, dan 600, lalu Cascadia Mono untuk angka serta kode pesanan. Simpan berkas font di server aplikasi sendiri, bukan CDN eksternal, dan sediakan fallback Segoe UI, system UI, serta Inter untuk perangkat yang gagal memuat webfont. Detail keputusan dan penyetelan metriknya ada di bagian 1.5.

Tambahkan satu kelas material Acrylic yang dipakai ulang. Kelas ini bertanggung jawab atas tint, luminosity, blur, saturasi, noise, border dalam, border luar, dan shadow dasar. Jangan membuat variasi Acrylic baru di tiap komponen.

### 5.2 Aturan Komponen

Tombol desktop memakai tinggi 32 px, radius 4 px, teks 14 px SemiBold, dan focus ring 2 px. Tombol mobile memakai tinggi minimal 48 px, radius 8 px, dan jarak antar tombol minimal 8 px. Tombol primer memakai accent Matcha dengan teks putih di Light Mode dan teks gelap di Dark Mode.

Input memakai tinggi 32 px, radius 4 px, latar solid, border 1 px, dan focus ring yang sama. Placeholder memakai warna teks tersier. Input tidak boleh memakai Acrylic.

Kartu, tabel, dan panel memakai permukaan solid, border 1 px, radius 8 px, dan shadow-2. Header tabel memakai permukaan subtle. Baris tabel desktop setinggi 48 px. Tabel tidak boleh memakai Acrylic.

Badge status memakai gaya Fluent Badge: tinggi 24 px di desktop dan 28 px di mobile, radius 4 px, border 1 px, teks 12 px SemiBold, dan ikon status Fluent. Status tidak boleh dibedakan hanya lewat warna; selalu ada ikon dan label.

Modal dan bottom sheet memakai Acrylic, shadow-28, scrim di belakangnya, dan radius 8 px untuk dialog atau 12 px untuk sudut atas bottom sheet. Dropdown dan popover memakai Acrylic dengan shadow-16. Topbar, sidebar, mobile header, dan mobile bottom nav memakai Acrylic dengan shadow-2.

Semua elemen interaktif wajib memiliki state hover, pressed, selected, disabled, dan focus-visible. Hover memakai lapisan hitam 3,7% di Light Mode atau putih 6% di Dark Mode. Pressed memakai 7% atau 10%. Selected memakai accent tint. Focus memakai outline accent 2 px dengan offset 2 px.

### 5.3 Migrasi Ikon

Pasang paket Fluent UI System Icons, lalu buat satu komponen pembungkus ikon yang menerima SVG, ukuran 12, 16, 20, atau 24, serta label aksesibilitas. Komponen ini harus mewarisi warna teks induk dan tidak menambahkan stroke manual.

Ganti seluruh impor Lucide di 32 file yang ada. Gunakan varian Regular untuk kondisi biasa dan Filled hanya untuk nav, tab, atau toggle yang aktif. Beberapa ikon tidak punya padanan persis: ikon pabrik dipetakan ke Board, ikon pengguna dan peran memakai PersonSettings ukuran 20, dan ikon gambar tetap memakai ikon gambar Fluent. Setelah migrasi selesai, hapus dependensi Lucide agar tidak tercampur.

### 5.4 Sapuan Halaman

Kerjakan penggantian warna hardcoded per modul, bukan sekaligus. Urutan yang disarankan: auth dan CRM, lalu ordering, production dan QC, billing dan fulfillment, terakhir dashboard dan command palette. Di setiap modul, ganti warna slate, indigo, amber, purple, dan emerald dengan token semantik yang sesuai. Samakan juga radius, shadow, badge status, progress bar, chart, dan state interaksi.

Jangan mengubah alur kerja, urutan langkah, label bisnis, atau struktur data. Perubahan hanya pada presentasi visual dan ergonomi.

### 5.5 Validasi

Setelah setiap modul selesai, jalankan typecheck, build, unit test, dan e2e test yang relevan. Periksa tampilan di Light dan Dark Mode, pada lebar desktop 1440 px dan mobile 390 px. Pastikan target sentuh mobile minimal 48 px dan jarak antar tombol minimal 8 px.

Uji fallback pengurangan transparansi, pengurangan animasi, dan mode kontras paksa. Periksa kontras teks terhadap Acrylic, terutama teks sekunder dan tersier. Pastikan tabel, form, dan kartu data tetap memakai latar solid.

Khusus tipografi, periksa empat hal. Pertama, angka tabular: pastikan kolom Rupiah, qty, dan nomor order tidak bergeser lebarnya saat nilainya berubah; jika bergeser, pindahkan angka ke monospace. Kedua, pemotongan teks: periksa label sidebar 240 px dan judul kolom tabel 1440 px, karena Plus Jakarta Sans lebih lebar daripada Segoe. Ketiga, pemuatan font: matikan jaringan atau blokir berkas font, lalu pastikan tata letak tidak berubah bentuk saat fallback dipakai. Keempat, keterbacaan caption 12 px di bawah pencahayaan terang, karena goresan Plus Jakarta Sans lebih tipis daripada Segoe pada ukuran tersebut.

### 5.6 Checklist Migrasi

- Ganti seluruh ikon Lucide dengan Fluent UI System Icons dan hapus dependensi Lucide.
- Pasang Plus Jakarta Sans bobot 400, 500, dan 600 sebagai font UI serta judul, self-host di server sendiri, dan hapus ketergantungan pada Segoe UI sebagai font utama.
- Verifikasi dukungan angka tabular pada berkas font yang dikirim, atau alihkan seluruh angka ke monospace.
- Terapkan token warna, tipografi, radius, shadow, dan Acrylic di stylesheet global serta konfigurasi Tailwind.
- Aktifkan dark mode berbasis kelas dan sediakan tombol tema jika diinginkan.
- Pasang Acrylic hanya pada topbar, sidebar, mobile header, mobile bottom nav, dropdown, modal, dan bottom sheet.
- Pertahankan tabel, form, kartu KPI, dan kartu order tetap solid.
- Ganti radius 10, 16, dan 24 menjadi 4, 8, dan 12 sesuai konteks.
- Ganti shadow lama dengan shadow-2, shadow-4, shadow-8, shadow-16, atau shadow-28.
- Ganti emoji centang, silang, peringatan, dan panah dengan ikon Fluent.
- Tambahkan focus ring 2 px pada semua elemen interaktif.
- Uji kontras WCAG AA dan AAA untuk Mobile setelah tint Acrylic diterapkan.
- Uji fallback pengurangan transparansi, pengurangan animasi, dan mode kontras paksa.

---

## 6. Larangan (Stop Conditions)

- **Dilarang** membuat glassmorphism generik: transparansi polos tanpa luminosity layer, noise, dan 1 px translucent border bukan Acrylic.
- **Dilarang** memakai Acrylic pada tabel data, form, kartu KPI, atau blok teks padat.
- **Dilarang** mencampur ikon Fluent dengan Lucide, FontAwesome, Material Icons, Heroicons, atau emoji.
- **Dilarang** memakai radius `16`/`24` untuk kartu, tombol, atau input.
- **Dilarang** memakai shadow berwarna, glow berlebihan, atau gradient dekoratif di belakang teks.
- **Dilarang** mengorbankan keterbacaan: teks normal minimal `4.5:1`, teks Mobile kritis minimal `7:1`.
- **Dilarang** memakai Segoe UI Variable sebagai font utama, meng-embed font proprietary Microsoft, atau memuat font dari CDN eksternal.
- **Dilarang** mencampur Plus Jakarta Sans dengan typeface UI lain dalam satu layar, atau mengecilkan ukuran font untuk memaksa teks muat di kolom.
- **Dilarang** menyebut desain ini sebagai replika Windows 11 yang otentik; yang otentik adalah material, radius, elevasi, dan ikonnya, bukan hurufnya.
- **Dilarang** mengubah alur kerja utama (order, produksi, QC, pembayaran, pengiriman) kecuali untuk menyelaraskan tata letak dengan ergonomi Windows 11.
