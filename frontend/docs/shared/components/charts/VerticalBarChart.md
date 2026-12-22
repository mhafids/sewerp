# VerticalBarChart (`charts/VerticalBarChart.tsx`)

## 1. Overview & File Target
- **Target**: `src/shared/components/charts/VerticalBarChart.tsx`
- **Fungsi**: Grafik batang vertikal untuk perbandingan kategori diskrit.

## 2. API Reference
| Prop | Type | Default | Description |
| :--- | :--- | :--- | :--- |
| `data` | `VerticalBarDataPoint[]` | — | Array `{ x, y, legend?, color?, onClick? }` |
| `chartTitle` | `string` | — | Judul grafik |
| `barWidth` | `number` | auto (`<= 40`) | Lebar batang (px) |
| `showBarLabels` | `boolean` | `false` | Tampilkan angka di atas batang |
| `yMaxValue` | `number` | auto | Batas maksimum sumbu Y |
