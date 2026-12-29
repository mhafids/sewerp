import { Show } from 'solid-js';
import { Menu } from 'lucide-solid';
import { cn } from '@/shared/utils/cn';
import { NotificationBell } from './NotificationBell';
import { UserProfileMenu, type UserProfileMenuUser } from './UserProfileMenu';

export type DesktopTopBarUser = UserProfileMenuUser;

export interface DesktopTopBarProps {
  onOpenNotif?: (() => void) | undefined;
  notifOpen?: boolean | undefined;
  notifTriggerRef?: ((el: HTMLButtonElement) => void) | undefined;
  unreadCount?: number | undefined;
  user?: DesktopTopBarUser | null | undefined;
  onProfileClick?: (() => void) | undefined;
  onSettingsClick?: (() => void) | undefined;
  onLogout?: (() => void) | undefined;
  showSidebarTrigger?: boolean | undefined;
  onShowSidebar?: (() => void) | undefined;
  class?: string | undefined;
}

export function DesktopTopBar(props: DesktopTopBarProps) {
  return (
    <header
      class={cn(
        'hidden md:flex fixed top-0 left-0 right-0 z-30 h-16 px-6 acrylic-chrome border-b border-matcha-100 items-center justify-between transition-[left] duration-300 ease-[cubic-bezier(0.22,1,0.36,1)] motion-reduce:transition-none print:hidden',
        props.class
      )}
    >
      <div class="flex items-center">
        <Show when={props.showSidebarTrigger}>
          <button
            type="button"
            aria-label="Tampilkan Sidebar"
            onClick={() => props.onShowSidebar?.()}
            class="w-9 h-9 rounded-xl flex items-center justify-center text-[#435246] hover:bg-matcha-50 transition-colors"
          >
            <Menu class="w-5 h-5" />
          </button>
        </Show>
      </div>
      <div class="flex items-center gap-3">
        <NotificationBell
          onOpen={props.onOpenNotif}
          open={props.notifOpen}
          triggerRef={props.notifTriggerRef}
          unreadCount={props.unreadCount}
        />
        <UserProfileMenu
          user={props.user}
          variant="full"
          onProfileClick={props.onProfileClick}
          onSettingsClick={props.onSettingsClick}
          onLogout={props.onLogout}
        />
      </div>
    </header>
  );
}
