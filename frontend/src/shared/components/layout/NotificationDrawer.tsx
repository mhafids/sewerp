import { For, Show, createEffect, onCleanup } from 'solid-js';
import type { NotificationItem } from '@/shared/APIs/notifications';

export interface NotificationDrawerProps {
  isOpen: boolean;
  onClose: () => void;
  onMarkAllRead?: (() => void) | undefined;
  onItemClick?: ((item: NotificationItem) => void) | undefined;
  ignoreOutsideRef?: () => HTMLElement | undefined;
  notifications?: NotificationItem[] | undefined;
  isLoading?: boolean | undefined;
}

export function NotificationDrawer(props: NotificationDrawerProps) {
  let panelRef: HTMLDivElement | undefined;

  createEffect(() => {
    if (!props.isOpen) return;

    const handleDocClick = (e: MouseEvent) => {
      const target = e.target as Node | null;
      if (!target) return;
      if (panelRef?.contains(target)) return;
      if (props.ignoreOutsideRef?.()?.contains(target)) return;
      props.onClose();
    };

    const handleKeyDown = (e: KeyboardEvent) => {
      if (e.key === 'Escape') {
        props.onClose();
      }
    };

    document.addEventListener('click', handleDocClick);
    document.addEventListener('keydown', handleKeyDown);
    onCleanup(() => {
      document.removeEventListener('click', handleDocClick);
      document.removeEventListener('keydown', handleKeyDown);
    });
  });

  return (
    <Show when={props.isOpen}>
      <div
        id="notification-drawer"
        ref={panelRef}
        role="region"
        aria-label="Notifikasi"
        class="fixed right-3 md:right-4 top-14 md:top-16 z-40 w-80 max-w-[calc(100vw-1.5rem)] acrylic-overlay rounded-2xl p-4 shadow-acrylic-lg"
      >
        <div class="flex items-center justify-between gap-2 mb-3">
          <h3 class="text-sm font-bold text-[#131B14]">Notifikasi</h3>
          <button
            type="button"
            onClick={() => props.onMarkAllRead?.()}
            class="text-xs text-matcha-700 font-semibold hover:underline"
          >
            Tandai semua dibaca
          </button>
        </div>
        <Show
          when={props.notifications && props.notifications.length > 0}
          fallback={<p class="text-xs text-[#5F6F62]">Belum ada notifikasi baru.</p>}
        >
          <ul class="space-y-2 max-h-80 overflow-y-auto pr-0.5">
            <For each={props.notifications}>
              {(item) => (
                <li
                  class={`rounded-xl p-2.5 border transition-colors ${
                    item.read
                      ? 'bg-white/60 border-matcha-100/80 text-[#5F6F62]'
                      : 'bg-sakura-50/70 border-sakura-200/70 text-[#131B14]'
                  } ${props.onItemClick ? 'cursor-pointer hover:bg-matcha-50/40' : ''}`}
                  onClick={() => props.onItemClick?.(item)}
                  role={props.onItemClick ? 'button' : undefined}
                  tabindex={props.onItemClick ? 0 : undefined}
                  onKeyDown={(e) => {
                    if (props.onItemClick && (e.key === 'Enter' || e.key === ' ')) {
                      e.preventDefault();
                      props.onItemClick(item);
                    }
                  }}
                >
                  <div class="flex items-start justify-between gap-2">
                    <div class="min-w-0">
                      <Show when={item.category}>
                        <div class="text-[10px] font-semibold uppercase tracking-wide text-[#5F6F62] mb-0.5">
                          {{
                            payment: 'Pembayaran',
                            deadline: 'Deadline',
                            order: 'Pesanan',
                            shipment: 'Pengiriman',
                            system: 'Sistem',
                          }[item.category ?? 'system'] ?? 'Info'}
                        </div>
                      </Show>
                      <p class="text-xs font-semibold leading-snug">{item.title}</p>
                    </div>
                    <Show when={!item.read}>
                      <span aria-label="Belum dibaca" class="mt-1 w-2 h-2 rounded-full bg-sakura-500 shrink-0" />
                    </Show>
                  </div>
                  <p class="text-[11px] text-[#5F6F62] mt-0.5 leading-relaxed">{item.message}</p>
                  <p class="text-[10px] text-[#5F6F62] mt-1">
                    {new Date(item.created_at).toLocaleString('id-ID', {
                      day: 'numeric',
                      month: 'short',
                      hour: '2-digit',
                      minute: '2-digit',
                    })}
                  </p>
                </li>
              )}
            </For>
          </ul>
        </Show>
      </div>
    </Show>
  );
}
