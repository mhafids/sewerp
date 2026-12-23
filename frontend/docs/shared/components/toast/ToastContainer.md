# ToastContainer (`toast/ToastContainer.tsx`)

## Daftar Isi
- [1. Overview](#1-overview) | [2. Rule & Design](#2-rule--design) | [3. API Reference](#3-api-reference) | [4. Implementation & Consumption](#4-implementation--consumption) | [5. Test Scenarios](#5-test-scenarios)

## 1. Overview
Container fixed `z-60` yang merender antrean `ToastItem` secara reaktif dari `useToast()`.

## 2. Rule & Design
- **MUST**: `fixed top-4 right-4 left-4 sm:left-auto sm:w-96 z-60 space-y-2 pointer-events-none`.

## 3. API Reference
| Method (`useToast()`) | Signature | Description |
| :--- | :--- | :--- |
| `success / error / warning / info` | `(message: string, opts?) => string` | Tampilkan toast & kembalikan ID |
| `fromProblemDetails` | `(err: ProblemDetails) => string` | Map RFC 7807 ke toast error |
| `dismiss` | `(id: string) => void` | Tutup toast tertentu |

## 4. Implementation & Consumption
```tsx
import { createSignal, For } from 'solid-js';
import { ToastItem } from './ToastItem';

export interface ToastData { id: string; tone: 'success' | 'error' | 'warning' | 'info'; message: string }
const [toasts, setToasts] = createSignal<ToastData[]>([]);

export const toast = {
  show: (tone: ToastData['tone'], message: string, duration = 4000) => {
    const id = crypto.randomUUID();
    setToasts((prev) => [...prev, { id, tone, message }]);
    if (duration > 0) setTimeout(() => toast.dismiss(id), duration);
    return id;
  },
  success: (m: string) => toast.show('success', m),
  error: (m: string) => toast.show('error', m),
  dismiss: (id: string) => setToasts((prev) => prev.filter((t) => t.id !== id)),
};

export function ToastContainer() {
  return (
    <div class="fixed top-4 right-4 left-4 sm:left-auto sm:w-96 z-60 space-y-2 pointer-events-none">
      <For each={toasts()}>{(t) => <ToastItem toast={t} onDismiss={() => toast.dismiss(t.id)} />}</For>
    </div>
  );
}
```

## 5. Test Scenarios
| Scenario ID | Tipe | Viewport | When | Expected Result (Then) |
| :--- | :--- | :--- | :--- | :--- |
| `TS-TST-CNT-POS-01` | Positive | `360x800` | Panggil `toast.success("Tersimpan")` | Toast tampil di `z-60` dengan lebar penuh `left-4 right-4` tanpa overflow. |
| `TS-TST-CNT-NEG-01` | Negative | `360x800` | Panggil `toast.dismiss('id-tidak-ada')` | Tidak crash; toast lain tetap utuh. |
