import { createSignal, For } from 'solid-js';
import { ToastItem } from './ToastItem';
import type { ProblemDetails } from '@/shared/APIs/types';

export interface ToastData {
  id: string;
  tone: 'success' | 'error' | 'warning' | 'info';
  message: string;
  actionLabel?: string | undefined;
  onAction?: (() => void) | undefined;
}

export interface ToastOptions {
  duration?: number | undefined;
  actionLabel?: string | undefined;
  onAction?: (() => void) | undefined;
}

const [toasts, setToasts] = createSignal<ToastData[]>([]);

let fallbackCounter = 0;
function nextId(): string {
  if (typeof crypto !== 'undefined' && typeof crypto.randomUUID === 'function') {
    return crypto.randomUUID();
  }
  fallbackCounter += 1;
  return `toast-${fallbackCounter}`;
}

export const toast = {
  show: (tone: ToastData['tone'], message: string, opts: ToastOptions = {}) => {
    const id = nextId();
    const duration = opts.duration ?? 4000;
    setToasts((prev) => [...prev, { id, tone, message, actionLabel: opts.actionLabel, onAction: opts.onAction }]);
    if (duration > 0) {
      setTimeout(() => toast.dismiss(id), duration);
    }
    return id;
  },
  success: (m: string, opts?: ToastOptions) => toast.show('success', m, opts),
  error: (m: string, opts?: ToastOptions) => toast.show('error', m, opts),
  warning: (m: string, opts?: ToastOptions) => toast.show('warning', m, opts),
  info: (m: string, opts?: ToastOptions) => toast.show('info', m, opts),
  fromProblemDetails: (err: ProblemDetails) => {
    const firstParam = err.invalid_params?.[0];
    const msg =
      err.detail ??
      (firstParam ? `${firstParam.name}: ${firstParam.reason}` : err.title || 'Terjadi kesalahan pada server.');
    return toast.error(msg);
  },
  dismiss: (id: string) => setToasts((prev) => prev.filter((t) => t.id !== id)),
  clear: () => setToasts([]),
};

export function useToast() {
  return toast;
}

export function ToastContainer() {
  return (
    <div
      data-testid="toast-container"
      class="fixed top-4 right-4 left-4 sm:left-auto sm:w-96 z-60 space-y-2 pointer-events-none"
    >
      <For each={toasts()}>{(t) => <ToastItem toast={t} onDismiss={() => toast.dismiss(t.id)} />}</For>
    </div>
  );
}
