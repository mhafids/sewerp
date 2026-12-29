import { Show, createMemo } from 'solid-js';
import { Bell } from 'lucide-solid';
import { cn } from '@/shared/utils/cn';

export function formatUnreadBadge(count?: number): string | null {
  if (count === undefined || !Number.isFinite(count)) return null;
  const normalized = Math.floor(count);
  if (normalized <= 0) return null;
  return normalized > 99 ? '99+' : String(normalized);
}

export interface NotificationBellProps {
  onOpen?: (() => void) | undefined;
  open?: boolean | undefined;
  triggerRef?: ((el: HTMLButtonElement) => void) | undefined;
  unreadCount?: number | undefined;
  controls?: string | undefined;
  class?: string | undefined;
}

export function NotificationBell(props: NotificationBellProps) {
  const unreadBadge = createMemo(() => formatUnreadBadge(props.unreadCount));

  return (
    <button
      ref={(el) => props.triggerRef?.(el)}
      type="button"
      aria-label={unreadBadge() ? `Notifikasi (${unreadBadge()} belum dibaca)` : 'Notifikasi'}
      aria-expanded={props.open ?? false}
      aria-controls={props.controls ?? 'notification-drawer'}
      onClick={() => props.onOpen?.()}
      class={cn(
        'relative w-11 h-11 md:w-auto md:h-auto md:p-2 rounded-xl hover:bg-matcha-50 inline-flex items-center justify-center text-[#435246] transition-colors shrink-0',
        props.class
      )}
    >
      <Bell class="w-5 h-5" />
      <Show when={unreadBadge()}>
        {(label) => (
          <span
            data-testid="notif-unread-badge"
            aria-hidden="true"
            class="absolute top-1 right-1 md:top-0 md:right-0 min-w-[18px] h-[18px] px-1 rounded-full bg-sakura-500 text-white text-[10px] font-bold font-mono tabular-nums leading-none inline-flex items-center justify-center ring-2 ring-white shadow-sm pointer-events-none"
          >
            {label()}
          </span>
        )}
      </Show>
    </button>
  );
}
