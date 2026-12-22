# RoleGuard (`guards/RoleGuard.tsx`)

## Daftar Isi
- [1. Overview](#1-overview) | [2. Rule & Design](#2-rule--design) | [3. API Reference](#3-api-reference) | [4. Implementation & Consumption](#4-implementation--consumption) | [5. Test Scenarios](#5-test-scenarios)

## 1. Overview
Guard berbasis multi-role union (`allowedRoles: Role[]`) dengan `fallback` slot atau redirect ke `/403`.

## 2. Rule & Design
- **MUST**: Evaluasi union role (`userRoles.some(r => allowedRoles.includes(r))`).

## 3. API Reference
| Prop | Type | Default | Description |
| :--- | :--- | :--- | :--- |
| `allowedRoles` | `string[]` | — | Daftar role yang diizinkan |
| `userRoles` | `string[]` | — | Role milik user aktif |
| `fallback` | `JSX.Element` | `<Navigate href="/403" />` | Fallback UI |

## 4. Implementation & Consumption
```tsx
import { Show, type JSX } from 'solid-js';
import { Navigate } from '@solidjs/router';

export function RoleGuard(props: { allowedRoles: string[]; userRoles: string[]; fallback?: JSX.Element; children: JSX.Element }) {
  const allowed = () => props.userRoles.some((r) => props.allowedRoles.includes(r));
  return <Show when={allowed()} fallback={props.fallback ?? <Navigate href="/403" />}>{props.children}</Show>;
}
```

## 5. Test Scenarios
| Scenario ID | Tipe | Viewport | When | Expected Result (Then) |
| :--- | :--- | :--- | :--- | :--- |
| `TS-GRD-ROL-POS-01` | Positive | `1280x800` | `owner` akses `/users` | Halaman `Manajemen Staf` tampil. |
| `TS-GRD-ROL-NEG-01` | Negative | `360x800` | `production_staff` akses `/users` | Redirect ke `/403` (`"Akses Ditolak (403)"`). |
