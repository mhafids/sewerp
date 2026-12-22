# GaugeChart (`charts/GaugeChart.tsx`)

## 1. Overview & File Target
- **Target**: `src/shared/components/charts/GaugeChart.tsx`
- **Fungsi**: Indikator busur setengah lingkaran untuk kapasitas, target, atau skor QC.

## 2. API Reference
| Prop | Type | Default | Description |
| :--- | :--- | :--- | :--- |
| `chartValue` | `number` | — | Nilai saat ini (di-clamp ke `[min, max]`) |
| `min` / `max` | `number` | `0` / `100` | Batas skala |
| `segments` | `GaugeSegment[]` | — | Segmen zona warna `{ legend, size, color? }` |
| `chartTitle` | `string` | — | Judul gauge |
| `sublabel` | `string` | — | Satuan di samping angka (mis. `%`) |
| `hideMinMax` | `boolean` | `false` | Sembunyikan label min/max |
