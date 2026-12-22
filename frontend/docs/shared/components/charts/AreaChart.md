# AreaChart (`charts/AreaChart.tsx`)

## 1. Overview & File Target
- **Target**: `src/shared/components/charts/AreaChart.tsx`
- **Fungsi**: Grafik area multi-seri dengan mode `layered` atau `stacked` dan gradasi warna Matcha-Sakura.

## 2. API Reference
| Prop | Type | Default | Description |
| :--- | :--- | :--- | :--- |
| `data` | `LineChartData` | — | `{ chartTitle?, lineChartData: LineChartSeries[] }` |
| `mode` | `'layered' \| 'stacked'` | `'layered'` | Mode area bertumpuk atau berlapis |
| `smooth` | `boolean` | `true` | Kurva halus |
| `yMinValue` / `yMaxValue` | `number` | auto | Batas sumbu Y |
| `hideLegend` | `boolean` | `false` | Sembunyikan `Legends` |
