# DonutChart (`charts/DonutChart.tsx`)

## 1. Overview & File Target
- **Target**: `src/shared/components/charts/DonutChart.tsx`
- **Fungsi**: Grafik donat SVG untuk komposisi part-to-whole dengan nilai total/kustom di tengah lingkaran.

## 2. API Reference
| Prop | Type | Default | Description |
| :--- | :--- | :--- | :--- |
| `data` | `DonutChartData` | — | `{ chartTitle?, chartData: [{ legend, data, color? }] }` |
| `size` | `number` | `200` | Diameter SVG (px) |
| `innerRadius` | `number` | `56` | Radius lubang tengah |
| `valueInsideDonut` | `string \| number` | total | Nilai yang ditampilkan di tengah |
| `centerText` | `string` | — | Teks fallback di tengah |
| `hideLegend` | `boolean` | `false` | Sembunyikan `Legends` |
