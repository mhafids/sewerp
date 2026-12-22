# Foundations: Global Rules, Customizability & Test Harness

## Daftar Isi
- [1. Utilitas `cn()` & Pola Customizability SolidJS](#1-utilitas-cn--pola-customizability-solidjs)
- [2. Token Desain Fluent UI 2 Acrylic (Matcha & Sakura)](#2-token-desain-fluent-ui-2-acrylic-matcha--sakura)
- [3. Aturan SolidJS & Performa Budget Android](#3-aturan-solidjs--performa-budget-android)
- [4. RFC 7807 `ProblemDetails` & 4-State UI Lifecycle](#4-rfc-7807-problemdetails--4-state-ui-lifecycle)
- [5. Shared UX & Layout Test Helpers (Vitest & Playwright)](#5-shared-ux--layout-test-helpers-vitest--playwright)

---

## 1. Utilitas `cn()` & Pola Customizability SolidJS

Setiap komponen shared di SewERP **wajib** mendukung customizability penuh tanpa mengorbankan reaktivitas SolidJS:

### 1.1 `src/shared/utils/cn.ts`
```ts
import { clsx, type ClassValue } from 'clsx';
import { twMerge } from 'tailwind-merge';

export function cn(...inputs: ClassValue[]) {
  return twMerge(clsx(inputs));
}
```

### 1.2 Pola Standar `mergeProps` + `splitProps` + `classNames`
- **NEVER** destructure `props` (`const { variant } = props` memutus tracking reaktif SolidJS).
- Gunakan `mergeProps` untuk nilai default.
- Gunakan `splitProps` untuk memisahkan prop komponen dari atribut HTML native (`...rest`).
- Sediakan `class?: string` (untuk root) dan `classNames?: Partial<Record<SlotName, string>>` (untuk sub-elemen internal).

```tsx
import { mergeProps, splitProps, type JSX } from 'solid-js';
import { cn } from '@/shared/utils/cn';

export interface BaseCustomizableProps<Slots extends string = 'root'> {
  class?: string;
  classNames?: Partial<Record<Slots, string>>;
  unstyled?: boolean;
}
```

---

## 2. Token Desain Fluent UI 2 Acrylic (Matcha & Sakura)

Mengacu pada [design.md](../../../design.md):
- **Matcha** (`matcha-600: #3F6F34`, `matcha-700: #2F5726`, `matcha-100: #EAF3E6`): Primary CTA, Active Navigation, Brand.
- **Sakura** (`sakura-500: #D9537C`, `sakura-700: #9B2249`, `sakura-100: #FCE4EC`): Secondary Accent, Rework/Priority highlight.
- **Ink**: Primary `#131B14`, Secondary `#435246`, Muted `#5F6F62` (kontras >= 5.1:1 AA+).
- **5-Tier Acrylic**:
  - Tier 0 `.acrylic-canvas`: Root background `#F6F8F5` + radial Matcha/Sakura mist.
  - Tier 1 `.acrylic-card`: `rgba(255,255,255,0.90)` + border + inner specular (NO `backdrop-blur`).
  - Tier 2 `.acrylic-chrome`: `blur(16px)` untuk Header, BottomNav, Sidebar, FloatingActionBar.
  - Tier 3 `.acrylic-overlay`: `blur(24px)` untuk Modal, Drawer, DropdownMenu, CommandPalette, Toast.
  - Tier 4 `.acrylic-tint-matcha` / `.acrylic-tint-sakura`: Banner & callout.

---

## 3. Aturan SolidJS & Performa Budget Android

- **MUST** pakai `class="..."`, `<Show>`, `<For>`, `onInput`.
- **NEVER** pakai `backdrop-blur-*` di dalam list berulang (`> 10` item).
- **MUST** pakai `min-w-0` pada flex/grid child yang berisi teks atau angka panjang.
- **MUST** set `text-base` (`16px`) minimum pada `<input>` dan `<select>` mobile untuk mencegah auto-zoom iOS Safari.

---

## 4. RFC 7807 `ProblemDetails` & 4-State UI Lifecycle

```ts
export interface ProblemDetails {
  type?: string;
  title: string;
  status: number;
  detail?: string;
  code?: string;
  invalid_params?: Array<{ name: string; reason: string }>;
}
```
Setiap halaman/widget data wajib menangani:
1. **Loading**: `<ShimmerSkeleton />` (`CLS = 0`).
2. **Empty**: `<EmptyState />`.
3. **Loaded**: Data cards (mobile) / `<table>` (desktop).
4. **Error**: Inline retry card / Toast + mapping `invalid_params` ke prop `error` pada input terkait.

---

## 5. Shared UX & Layout Test Helpers (Vitest & Playwright)

### 5.1 Playwright Layout Assertions
```ts
import { expect, type Page, type Locator } from '@playwright/test';

export async function assertNoHorizontalOverflow(page: Page) {
  const isOverflowing = await page.evaluate(() => {
    return document.documentElement.scrollWidth > document.documentElement.clientWidth;
  });
  expect(isOverflowing).toBe(false);
}

export async function assertMinTouchTarget(locator: Locator, minPx = 48) {
  const box = await locator.boundingBox();
  expect(box).not.toBeNull();
  expect(box!.height).toBeGreaterThanOrEqual(minPx);
}
```
