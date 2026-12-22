# GroupedVerticalBarChart (`charts/GroupedVerticalBarChart.tsx`)

## 1. Overview & File Target
- **Target**: `src/shared/components/charts/GroupedVerticalBarChart.tsx`
- **Fungsi**: Membandingkan beberapa seri secara berdampingan per kategori sumbu X.

## 2. API Reference
| Prop | Type | Default | Description |
| :--- | :--- | :--- | :--- |
| `data` | `GroupedVerticalBarDataPoint[]` | — | Array `{ name, series: [{ key, data, legend, color? }] }` |
| `chartTitle` | `string` | — | Judul grafik |
| `barWidth` | `number` | auto (`<= 24`) | Lebar tiap batang dalam grup |
| `yMaxValue` | `number` | auto | Batas maksimum sumbu Y |
