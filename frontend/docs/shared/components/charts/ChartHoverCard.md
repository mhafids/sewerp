# ChartHoverCard (`charts/ChartHoverCard.tsx`)

## 1. Overview & File Target
- **Target**: `src/shared/components/charts/ChartHoverCard.tsx`
- **Fungsi**: Tooltip / callout melayang berbahan `.acrylic-overlay` (`z-40`) saat pengguna mengarahkan kursor ke titik data atau batang chart.

## 2. Rule & Kontrak
- **MUST**: Posisi horizontal (`left`) di-clamp terhadap `containerWidth` agar tidak terpotong di layar `360px`.
- **MUST**: Gunakan `pointer-events-none` agar tidak menghalangi interaksi mouse pada elemen SVG di bawahnya.

## 3. API Reference
| Prop | Type | Default | Description |
| :--- | :--- | :--- | :--- |
| `visible` | `boolean` | — | Status tampil callout |
| `x` | `number` | — | Posisi X target (px) |
| `y` | `number` | — | Posisi Y target (px) |
| `containerWidth` | `number` | — | Lebar container untuk clamping |
| `data` | `ChartCalloutData \| null` | — | `{ xLabel?, items: [{ legend, value, color? }] }` |
| `renderCustom` | `(data: ChartCalloutData) => JSX.Element` | — | Custom callout renderer |
