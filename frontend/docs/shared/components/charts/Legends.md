# Legends (`charts/Legends.tsx`)

## 1. Overview & File Target
- **Target**: `src/shared/components/charts/Legends.tsx`
- **Fungsi**: Merender daftar legenda interaktif untuk menyaring atau menyorot seri data pada chart.

## 2. Rule & Kontrak
- **MUST**: Setiap item legenda adalah `<button type="button" role="listitem" aria-pressed={...}>`.
- **MUST**: Mendukung `flex-wrap` agar tidak overflow pada viewport `360px`.

## 3. API Reference
| Prop | Type | Default | Description |
| :--- | :--- | :--- | :--- |
| `legends` | `ChartLegendItem[]` | — | Daftar item `{ title, color, shape?, disabled?, action? }` |
| `selectedLegends` | `string[]` | — | Daftar judul legend yang sedang aktif |
| `canSelectMultipleLegends` | `boolean` | `false` | Izinkan memilih lebih dari satu legend |
| `onChange` | `(selected: string[]) => void` | — | Callback saat pilihan berubah |
| `maxVisible` | `number` | — | Batas item sebelum tombol `+N lainnya` tampil |
| `centerLegends` | `boolean` | `false` | Pusatkan baris legend |
