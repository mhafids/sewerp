# Sparkline (`charts/Sparkline.tsx`)

## 1. Overview & File Target
- **Target**: `src/shared/components/charts/Sparkline.tsx`
- **Fungsi**: Mini grafik tren bebas sumbu untuk disematkan pada kartu KPI atau sel `DataTable`.

## 2. API Reference
| Prop | Type | Default | Description |
| :--- | :--- | :--- | :--- |
| `data` | `Array<number \| SparklineDataPoint>` | — | Deret nilai numerik |
| `plotType` | `'line' \| 'bar'` | `'line'` | Varian garis atau mini-bar |
| `color` | `string` | `'#3F6F34'` | Warna garis/bar |
| `width` / `height` | `number` | `96` / `28` | Dimensi SVG (px) |
| `opaque` | `boolean` | `true` | Area fill transparan di bawah garis |
| `valueText` | `string` | — | Teks angka di samping sparkline |
