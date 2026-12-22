# Chart Components (`charts/`)

Port SolidJS dari `@fluentui/react-charting` (Core Suite) dengan arsitektur **Zero-Dependency Pure SVG**, tema **Acrylic Matcha-Sakura**, dan dukungan **4-State UI** (`loading`, `empty`, `loaded`, `error`).

## Daftar Isi
- [Legends](./Legends.md) — Legenda interaktif dengan toggle filter, hover highlight, dan overflow button
- [ChartHoverCard](./ChartHoverCard.md) — Callout `.acrylic-overlay` (`z-40`) dengan auto-clamping posisi
- [LineChart](./LineChart.md) — Grafik garis multi-seri dengan crosshair & point markers
- [AreaChart](./AreaChart.md) — Grafik area (`layered` / `stacked`) dengan gradasi Matcha-Sakura
- [VerticalBarChart](./VerticalBarChart.md) — Grafik batang vertikal diskrit
- [GroupedVerticalBarChart](./GroupedVerticalBarChart.md) — Grafik batang vertikal berkelompok
- [VerticalStackedBarChart](./VerticalStackedBarChart.md) — Grafik batang bertumpuk + optional combo line overlay
- [HorizontalBarChart](./HorizontalBarChart.md) — `HorizontalBarChart` (proporsional) & `HorizontalBarChartWithAxis`
- [DonutChart](./DonutChart.md) — Grafik donat dengan `valueInsideDonut` & sinkronisasi legend
- [GaugeChart](./GaugeChart.md) — Gauge busur setengah lingkaran dengan segmen ambang batas
- [Sparkline](./Sparkline.md) — Mini trend line / mini bar inline tanpa sumbu untuk KPI card & tabel

## Global Chart Rules
1. **Zero Horizontal Overflow**: Semua chart Cartesian & Donut menggunakan `useChartContainer` (`ResizeObserver`) dan `viewBox` SVG agar tidak melebarkan viewport `360px`.
2. **Safe Numeric**: Nilai `NaN` / `Infinity` di-guard via `safeNumber()` sehingga atribut `d` pada `<path>` SVG tidak pernah mengandung `NaN`.
3. **Tabular Numbers**: Angka sumbu, callout, dan nilai tengah menggunakan `font-mono tabular-nums` dengan locale default `id-ID`.
4. **4-State UI**: Setiap chart mendukung `loading` (`ShimmerSkeleton`), `error` (`Coba Lagi`), dan `empty` (`EmptyState`).
