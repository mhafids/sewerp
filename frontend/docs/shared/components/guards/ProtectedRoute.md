# ProtectedRoute (`guards/ProtectedRoute.tsx`)

## Daftar Isi
- [1. Overview](#1-overview) | [2. Rule & Design](#2-rule--design) | [3. API Reference](#3-api-reference) | [4. Implementation & Consumption](#4-implementation--consumption) | [5. Test Scenarios](#5-test-scenarios)

## 1. Overview
Membungkus rute privat dan mengarahkan user yang belum terautentikasi ke `/login`.

## 2. Rule & Design
- **MUST**: Cek `isAuthenticated()` dari `session.store.ts`.

## 3. API Reference
| Prop | Type | Default | Description |
| :--- | :--- | :--- | :--- |
| `redirectTo` | `string` | `'/login'` | Tujuan redirect |
| `children` | `JSX.Element` | — | Konten terproteksi |

## 4. Implementation & Consumption
```tsx
import { Show, type JSX } from 'solid-js';
import { Navigate } from '@solidjs/router';

export function ProtectedRoute(props: { isAuthenticated: () => boolean; redirectTo?: string; children: JSX.Element }) {
  return <Show when={props.isAuthenticated()} fallback={<Navigate href={props.redirectTo ?? '/login'} />}>{props.children}</Show>;
}
```

## 5. Test Scenarios
| Scenario ID | Tipe | Viewport | When | Expected Result (Then) |
| :--- | :--- | :--- | :--- | :--- |
| `TS-GRD-PRT-POS-01` | Positive | `1280x800` | User sudah login | Konten anak terender normal. |
| `TS-GRD-PRT-NEG-01` | Negative | `360x800` | User belum login akses `/orders` | Redirect ke `/login`. |
