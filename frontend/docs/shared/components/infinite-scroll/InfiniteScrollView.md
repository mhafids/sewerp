# InfiniteScrollView (`infinite-scroll/InfiniteScrollView.tsx`)

## 1. Overview
Komponen daftar gulir tak terbatas (`InfiniteScrollView<T>`) berbasis `IntersectionObserver` dengan dukungan layout `list` dan `grid`, mode window scroll maupun container scroll (`maxHeight`), serta **Skeleton Content wajib** untuk initial loading maupun incremental loading (`loadingMore`).

## 2. Rule & Kontrak
- **MUST**: Menampilkan `InfiniteScrollSkeleton` saat `loading` (initial) dan saat `loadingMore` (di bawah item terakhir).
- **MUST**: Mencegah duplicate trigger `onLoadMore` saat sedang loading, error, atau `hasMore={false}`.
- **MUST**: Menjaga item yang sudah dimuat tetap terlihat jika terjadi error pada `loadingMore` dan menyediakan tombol retry (`onRetry`).

## 3. Key Props
| Prop | Type | Default | Description |
| :--- | :--- | :--- | :--- |
| `items` | `T[]` | — | Array item yang sudah dimuat |
| `renderItem` | `(item: T, index: number) => JSX.Element` | — | Renderer item |
| `hasMore` | `boolean` | — | Masih ada halaman berikutnya |
| `onLoadMore` | `() => void \| Promise<void>` | — | Callback muat batch berikutnya |
| `loading` | `boolean` | `false` | Tampilkan initial skeleton |
| `loadingMore` | `boolean` | `false` | Tampilkan bottom skeleton |
| `skeletonCount` | `number` | `6` | Jumlah skeleton initial load |
| `loadMoreSkeletonCount` | `number` | `3` | Jumlah skeleton load more |
| `skeletonVariant` | `'card' \| 'list-item' \| 'compact'` | `'card'` | Preset bentuk skeleton |
| `layout` | `'list' \| 'grid'` | `'list'` | Mode tata letak |
| `maxHeight` | `string` | — | Jika diset, scroll di dalam container |
| `showManualTrigger` | `boolean` | `false` | Tampilkan tombol `"Muat Lebih Banyak"` |
