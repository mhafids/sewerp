# LineChart (`charts/LineChart.tsx`)

## 1. Overview & File Target
- **Target**: `src/shared/components/charts/LineChart.tsx`
- **Fungsi**: Grafik garis multi-seri (adaptasi `@fluentui/react-charting` `LineChart`) untuk tren omset, output produksi, atau metrik waktu.

## 2. API Reference
| Prop | Type | Default | Description |
| :--- | :--- | :--- | :--- |
| `data` | `LineChartData` | — | `{ chartTitle?, lineChartData: LineChartSeries[] }` |
| `height` | `number` | `260` | Tinggi SVG |
| `yMinValue` / `yMaxValue` | `number` | auto | Batas eksplisit sumbu Y |
| `smooth` | `boolean` | `false` | Kurva halus Catmull-Rom |
| `showPoints` | `boolean` | `true` | Tampilkan titik marker |
| `hideLegend` | `boolean` | `false` | Sembunyikan komponen `Legends` |
| `onRenderCalloutPerDataPoint` | `CalloutRenderer` | — | Custom tooltip renderer |

## 3. Test Scenarios
| Scenario ID | Tipe | Viewport | When | Expected Result (Then) |
| :--- | :--- | :--- | :--- | :--- |
| `TS-CHT-LIN-POS-01` | Positive | `1280x800` | Render 2 seri & klik legend | Seri yang tidak dipilih tersembunyi, sumbu Y menyesuaikan skala. |
| `TS-CHT-LIN-NEG-01` | Negative | `360x800` | `data.lineChartData = []` | `EmptyState` tampil, `scrollWidth <= clientWidth`. |
