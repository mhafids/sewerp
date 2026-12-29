import { createSignal, createEffect, Show, onMount, onCleanup, type JSX } from 'solid-js';
import { useNavigate } from '@solidjs/router';
import type { SidebarNavInput } from '@/shared/constants';
import {
  createMarkAllNotificationsReadMutation,
  createMarkNotificationReadMutation,
  createNotificationsQuery,
  createSidebarMenuQuery,
  type NotificationItem,
} from '@/shared/APIs';
import { useAuth } from '@/shared/hooks/useAuth';
import { ShimmerSkeleton } from '@/shared/components/feedback/ShimmerSkeleton';
import { cn } from '@/shared/utils/cn';
import { useSiteSettings } from '@/shared/contexts/SiteSettingsContext';
import { MobileHeader } from './MobileHeader';
import { MobileDrawer } from './MobileDrawer';
import {
  DesktopSidebar,
  SIDEBAR_COLLAPSED_STORAGE_KEY,
  readStoredSidebarCollapsed,
  writeStoredSidebarCollapsed,
} from './DesktopSidebar';
import { DesktopTopBar, type DesktopTopBarUser } from './DesktopTopBar';
import { NotificationDrawer } from './NotificationDrawer';
import { CommandPalette } from './CommandPalette';

export interface AppShellProps {
  children: JSX.Element;
  sidebarConfig?: SidebarNavInput;
  userRoles?: string[];
  sidebarCollapsed?: boolean;
  defaultSidebarCollapsed?: boolean;
  sidebarCollapseMode?: 'rail' | 'hidden';
  onSidebarCollapsedChange?: (collapsed: boolean) => void;
  unreadCount?: number;
  onMarkAllRead?: () => void;
  user?: DesktopTopBarUser | null;
  onLogout?: () => void;
}

export function AppShell(props: AppShellProps) {
  const auth = useAuth();
  const site = useSiteSettings();
  const [drawerOpen, setDrawerOpen] = createSignal(false);
  const [notifOpen, setNotifOpen] = createSignal(false);
  const [cmdOpen, setCmdOpen] = createSignal(false);
  let desktopNotifTriggerEl: HTMLButtonElement | undefined;
  let mobileNotifTriggerEl: HTMLButtonElement | undefined;
  const notificationsQuery = createNotificationsQuery();
  const markAllReadMutation = createMarkAllNotificationsReadMutation();
  const markReadMutation = createMarkNotificationReadMutation();
  const navigate = useNavigate();
  const sidebarMenuQuery = createSidebarMenuQuery(
    undefined,
    () => auth.isAuthenticated() && auth.status() === 'active'
  );

  const isActive = () => auth.isAuthenticated() && auth.status() === 'active';

  createEffect(() => {
    if (auth.isLoading()) return;
    if (!auth.isAuthenticated()) {
      void navigate('/login', { replace: true });
      return;
    }
    if (auth.status() === 'pending') {
      void navigate('/pending', { replace: true });
      return;
    }
    if (auth.status() === 'rejected' || auth.status() === 'suspended') {
      void navigate('/403', { replace: true });
    }
  });

  const effectiveSidebarConfig = () => props.sidebarConfig ?? sidebarMenuQuery.data;
  const effectiveUnreadCount = () =>
    props.unreadCount !== undefined ? props.unreadCount : (notificationsQuery.data?.unread_count ?? 0);
  const effectiveNotifications = () => notificationsQuery.data?.items;

  const handleMarkAllRead = () => {
    if (props.onMarkAllRead) {
      props.onMarkAllRead();
      return;
    }
    markAllReadMutation.mutate();
  };

  // Klik item notifikasi: tandai dibaca + ikuti deep-link (mis. /orders/{id}).
  const handleNotificationItemClick = (item: NotificationItem) => {
    if (!item.read) markReadMutation.mutate(item.id);
    if (item.href) {
      setNotifOpen(false);
      void navigate(item.href);
    }
  };
  const [internalSidebarCollapsed, setInternalSidebarCollapsed] = createSignal(
    readStoredSidebarCollapsed(SIDEBAR_COLLAPSED_STORAGE_KEY, props.defaultSidebarCollapsed ?? false)
  );

  const isSidebarCollapsed = () =>
    props.sidebarCollapsed !== undefined ? props.sidebarCollapsed : internalSidebarCollapsed();
  const sidebarCollapseMode = () => props.sidebarCollapseMode ?? 'rail';

  const handleToggleSidebar = (next: boolean) => {
    if (props.sidebarCollapsed === undefined) {
      setInternalSidebarCollapsed(next);
      writeStoredSidebarCollapsed(next, SIDEBAR_COLLAPSED_STORAGE_KEY);
    }
    props.onSidebarCollapsedChange?.(next);
  };

  onMount(() => {
    const onKeyDown = (e: KeyboardEvent) => {
      if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 'k') {
        e.preventDefault();
        setCmdOpen((v) => !v);
      }
    };
    document.addEventListener('keydown', onKeyDown);
    onCleanup(() => document.removeEventListener('keydown', onKeyDown));
  });

  return (
    <Show when={isActive()} fallback={<AppShellLoading />}>
      <div class="min-h-screen overflow-x-hidden acrylic-canvas flex flex-col md:flex-row">
        <DesktopSidebar
          config={effectiveSidebarConfig()}
          brandTitle={site.companyName()}
          userRoles={props.userRoles}
          collapsed={isSidebarCollapsed()}
          collapseMode={sidebarCollapseMode()}
          onToggleCollapse={handleToggleSidebar}
        />
        <div
          class={cn(
            'flex-1 flex flex-col min-w-0 pt-14 md:pt-16 transition-[padding] duration-300 ease-[cubic-bezier(0.22,1,0.36,1)] motion-reduce:transition-none print:pl-0 print:pt-0',
            sidebarCollapseMode() === 'hidden'
              ? isSidebarCollapsed()
                ? 'md:pl-0'
                : 'md:pl-60'
              : isSidebarCollapsed()
                ? 'md:pl-[72px]'
                : 'md:pl-60'
          )}
        >
          <MobileHeader
            onOpenMenu={() => setDrawerOpen(true)}
            onOpenNotif={() => setNotifOpen((v) => !v)}
            notifOpen={notifOpen()}
            notifTriggerRef={(el) => (mobileNotifTriggerEl = el)}
            unreadCount={effectiveUnreadCount()}
            user={props.user}
            onLogout={props.onLogout}
          />
          <DesktopTopBar
            notifOpen={notifOpen()}
            notifTriggerRef={(el) => (desktopNotifTriggerEl = el)}
            onOpenNotif={() => setNotifOpen((v) => !v)}
            unreadCount={effectiveUnreadCount()}
            user={props.user}
            onLogout={props.onLogout}
            showSidebarTrigger={sidebarCollapseMode() === 'hidden' && isSidebarCollapsed()}
            onShowSidebar={() => handleToggleSidebar(false)}
            class={
              sidebarCollapseMode() === 'hidden'
                ? isSidebarCollapsed()
                  ? 'md:left-0'
                  : 'md:left-60'
                : isSidebarCollapsed()
                  ? 'md:left-[72px]'
                  : 'md:left-60'
            }
          />
          <main class="flex-1 p-4 md:p-6 min-w-0">{props.children}</main>
        </div>
        <MobileDrawer
          isOpen={drawerOpen()}
          onClose={() => setDrawerOpen(false)}
          config={effectiveSidebarConfig()}
          brandTitle={site.companyName()}
          userRoles={props.userRoles}
        />
        <NotificationDrawer
          isOpen={notifOpen()}
          onClose={() => setNotifOpen(false)}
          onMarkAllRead={handleMarkAllRead}
          onItemClick={handleNotificationItemClick}
          notifications={effectiveNotifications()}
          isLoading={notificationsQuery.isPending}
          ignoreOutsideRef={() =>
            typeof window !== 'undefined' &&
            typeof window.matchMedia === 'function' &&
            window.matchMedia('(min-width: 768px)').matches
              ? desktopNotifTriggerEl
              : mobileNotifTriggerEl
          }
        />
        <CommandPalette isOpen={cmdOpen()} onClose={() => setCmdOpen(false)} />
      </div>
    </Show>
  );
}

function AppShellLoading() {
  return (
    <div class="min-h-screen acrylic-canvas flex items-center justify-center p-6">
      <div class="w-full max-w-md space-y-3">
        <ShimmerSkeleton class="h-6 w-1/3" />
        <ShimmerSkeleton class="h-24 w-full" />
        <ShimmerSkeleton class="h-24 w-full" />
      </div>
    </div>
  );
}
