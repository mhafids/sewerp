import { Show } from 'solid-js';
import { Menu } from 'lucide-solid';
import { useSiteSettings } from '@/shared/contexts/SiteSettingsContext';
import { NotificationBell } from './NotificationBell';
import { UserProfileMenu, type UserProfileMenuUser } from './UserProfileMenu';

export interface MobileHeaderProps {
  onOpenMenu: () => void;
  onOpenNotif?: (() => void) | undefined;
  notifOpen?: boolean | undefined;
  notifTriggerRef?: ((el: HTMLButtonElement) => void) | undefined;
  unreadCount?: number | undefined;
  user?: UserProfileMenuUser | null | undefined;
  onProfileClick?: (() => void) | undefined;
  onSettingsClick?: (() => void) | undefined;
  onLogout?: (() => void) | undefined;
}

export function MobileHeader(props: MobileHeaderProps) {
  const site = useSiteSettings();
  return (
    <header class="md:hidden fixed top-0 left-0 right-0 z-30 h-14 px-4 acrylic-chrome border-b border-matcha-100 flex items-center justify-between gap-2 print:hidden">
      <div class="flex items-center gap-2 min-w-0">
        <button
          type="button"
          aria-label="Buka Menu Navigasi"
          onClick={() => props.onOpenMenu()}
          class="w-11 h-11 -ml-1 rounded-xl hover:bg-matcha-50 inline-flex items-center justify-center shrink-0"
        >
          <Menu class="w-5 h-5" />
        </button>
        <Show when={site.squareLogoUrl()}>
          {(url) => <img src={url()} alt={site.companyName()} class="w-8 h-8 object-contain shrink-0" />}
        </Show>
        <span class="font-bold text-matcha-900 truncate">{site.companyName()}</span>
      </div>
      <div class="flex items-center gap-1 shrink-0">
        <NotificationBell
          onOpen={props.onOpenNotif}
          open={props.notifOpen}
          triggerRef={props.notifTriggerRef}
          unreadCount={props.unreadCount}
        />
        <UserProfileMenu
          user={props.user}
          variant="avatar"
          onProfileClick={props.onProfileClick}
          onSettingsClick={props.onSettingsClick}
          onLogout={props.onLogout}
        />
      </div>
    </header>
  );
}
