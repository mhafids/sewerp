# VerticalStackedBarChart (`charts/VerticalStackedBarChart.tsx`)

## 1. Overview & File Target
- **Target**: `src/shared/components/charts/VerticalStackedBarChart.tsx`
- **Fungsi**: Grafik batang bertumpuk dengan dukungan optional `lineData` combo overlay.

## 2. API Reference
| Prop | Type | Default | Description |
| :--- | :--- | :--- | :--- |
| `data` | `VerticalStackedBarDataPoint[]` | — | Array `{ xAxisPoint, chartData, lineData? }` |
| `chartTitle` | `string` | — | Judul grafik |
| `barWidth` | `number` | auto (`<= 36`) | Lebar batang |
| `yMaxValue` | `number` | auto | Batas maksimum sumbu Y |
