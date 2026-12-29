import { Show } from 'solid-js';
import { X } from 'lucide-solid';
import { cn } from '@/shared/utils/cn';
import type { ToastData } from './ToastContainer';

const ACCENT = {
  success: 'border-l-4 border-l-emerald-500',
  error: 'border-l-4 border-l-rose-500',
  warning: 'border-l-4 border-l-amber-500',
  info: 'border-l-4 border-l-sky-500',
} as const;

export function ToastItem(props: { toast: ToastData; onDismiss: () => void }) {
  return (
    <div
      role="status"
      class={cn(
        'pointer-events-auto acrylic-overlay rounded-xl p-3.5 shadow-acrylic-lg flex items-start justify-between gap-2',
        ACCENT[props.toast.tone]
      )}
    >
      <div class="min-w-0 flex-1 space-y-1">
        <p class="text-sm font-medium text-[#131B14] break-words">{props.toast.message}</p>
        <Show when={props.toast.actionLabel && props.toast.onAction}>
          <button
            type="button"
            onClick={() => {
              props.toast.onAction?.();
              props.onDismiss();
            }}
            class="text-xs font-semibold text-matcha-700 hover:underline"
          >
            {props.toast.actionLabel}
          </button>
        </Show>
      </div>
      <button
        type="button"
        aria-label="Tutup notifikasi"
        onClick={() => props.onDismiss()}
        class="p-1 rounded-lg text-[#5F6F62] hover:bg-matcha-50 shrink-0 inline-flex items-center justify-center"
      >
        <X class="w-4 h-4" />
      </button>
    </div>
  );
}
