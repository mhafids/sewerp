# HorizontalBarChart (`charts/HorizontalBarChart.tsx`)

## 1. Overview & File Target
- **Target**: `src/shared/components/charts/HorizontalBarChart.tsx`
- **Fungsi**: Menyediakan `HorizontalBarChart` (progress bar proporsional) dan `HorizontalBarChartWithAxis` (bar horizontal dengan sumbu X numerik).

## 2. API Reference
### `HorizontalBarChart`
| Prop | Type | Default | Description |
| :--- | :--- | :--- | :--- |
| `data` | `HorizontalBarChartData[]` | — | Array `{ chartTitle?, chartData: [{ legend, horizontalBarChartdata: { x, y? }, color? }] }` |
| `barHeight` | `number` | `12` | Tinggi bar (px) |
| `chartDataTextVariant` | `'part-to-whole' \| 'percentage' \| 'absolute'` | `'part-to-whole'` | Format teks di kanan bar |

### `HorizontalBarChartWithAxis`
| Prop | Type | Default | Description |
| :--- | :--- | :--- | :--- |
| `data` | `HorizontalBarWithAxisDataPoint[]` | — | Array `{ x, y, legend?, color? }` |
| `chartTitle` | `string` | — | Judul grafik |
| `barHeight` | `number` | `20` | Tinggi bar (px) |
