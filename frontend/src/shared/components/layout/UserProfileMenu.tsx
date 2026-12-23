import { Show, createEffect, createMemo, createSignal } from 'solid-js';
import { useNavigate } from '@solidjs/router';
import { LogOut, Settings, User } from 'lucide-solid';
import { cn } from '@/shared/utils/cn';
import { useAuth } from '@/shared/hooks/useAuth';
import { Dropdown, DropdownItem, DropdownMenu, DropdownTrigger } from '@/shared/components/ui/dropdown';

export interface UserProfileMenuUser {
  full_name?: string;
  email?: string;
  roles?: Array<string | { name?: string; slug?: string }>;
  avatar_url?: string | null;
}

export interface UserProfileMenuProps {
  user?: UserProfileMenuUser | null;
  /** 'full' menampilkan avatar + nama + role (desktop), 'avatar' hanya avatar (mobile). */
  variant?: 'full' | 'avatar';
  onProfileClick?: () => void;
  onSettingsClick?: () => void;
  onLogout?: () => void;
}

function getInitials(name?: string): string {
  const parts = (name ?? '')
    .trim()
    .split(/\s+/)
    .filter(Boolean);
  if (parts.length === 0) return '';
  if (parts.length === 1) return parts[0].charAt(0).toUpperCase();
  return `${parts[0].charAt(0)}${parts[1].charAt(0)}`.toUpperCase();
}

export function UserProfileMenu(props: UserProfileMenuProps) {
  const auth = useAuth();
  const [imgError, setImgError] = createSignal(false);

  let navigate: ((to: string) => void) | undefined;
  try {
    navigate = useNavigate();
  } catch {
    navigate = undefined;
  }

  const activeUser = createMemo<UserProfileMenuUser | null>(() =>
    props.user !== undefined ? props.user : auth.user()
  );

  const avatarUrl = () => activeUser()?.avatar_url || undefined;
  const displayName = () => activeUser()?.full_name?.trim() || 'Pengguna';
  const displayRole = () => {
    const role = activeUser()?.roles?.[0];
    if (!role) return 'Guest';
    return typeof role === 'string' ? role : role.name || role.slug || 'Guest';
  };
  const initials = () => getInitials(activeUser()?.full_name);
  const variant = () => props.variant ?? 'full';

  createEffect(() => {
    avatarUrl();
    setImgError(false);
  });

  const handleProfileClick = () => {
    if (props.onProfileClick) {
      props.onProfileClick();
      return;
    }
    if (navigate) {
      navigate('/profile');
      return;
    }
    if (typeof window !== 'undefined') {
      window.location.assign('/profile');
    }
  };

  const handleSettingsClick = () => {
    if (props.onSettingsClick) {
      props.onSettingsClick();
      return;
    }
    if (navigate) {
      navigate('/settings');
      return;
    }
    if (typeof window !== 'undefined') {
      window.location.assign('/settings');
    }
  };

  const handleLogout = () => {
    if (props.onLogout) {
      props.onLogout();
      return;
    }
    void auth.logout();
  };

  return (
    <Dropdown>
      <DropdownTrigger
        aria-label={`Menu Profil Pengguna ${displayName()}`}
        class={cn(
          'flex items-center rounded-xl hover:bg-matcha-50 transition-colors',
          variant() === 'full' ? 'gap-2.5 pl-1.5 pr-2.5 py-1.5' : 'w-11 h-11 justify-center p-0'
        )}
      >
        <span class="w-9 h-9 rounded-full overflow-hidden shrink-0 border border-matcha-200 bg-matcha-100 text-matcha-800 flex items-center justify-center font-semibold text-xs">
          <Show
            when={avatarUrl() && !imgError()}
            fallback={
              <Show when={initials()} fallback={<User class="w-4 h-4" />}>
                <span>{initials()}</span>
              </Show>
            }
          >
            <img
              src={avatarUrl()!}
              alt={displayName()}
              class="w-full h-full object-cover"
              onError={() => setImgError(true)}
            />
          </Show>
        </span>
        <Show when={variant() === 'full'}>
          <span class="text-left leading-tight max-w-[160px]">
            <span class="block text-sm font-semibold text-[#131B14] truncate">
              {displayName()}
            </span>
            <span class="block text-[11px] text-[#5F6F62] truncate uppercase font-mono">
              {displayRole()}
            </span>
          </span>
        </Show>
      </DropdownTrigger>

      <DropdownMenu align="end" portal class="w-56">
        <div class="px-3 py-2 border-b border-matcha-100 mb-1">
          <p class="text-sm font-semibold text-[#131B14] truncate">{displayName()}</p>
          <Show when={activeUser()?.email}>
            <p class="text-xs text-[#5F6F62] truncate">{activeUser()?.email}</p>
          </Show>
        </div>
        <DropdownItem icon={<User class="w-4 h-4" />} onSelect={handleProfileClick}>
          Profil Saya
        </DropdownItem>
        <DropdownItem icon={<Settings class="w-4 h-4" />} onSelect={handleSettingsClick}>
          Pengaturan
        </DropdownItem>
        <DropdownItem
          tone="danger"
          icon={<LogOut class="w-4 h-4" />}
          onSelect={handleLogout}
        >
          Keluar
        </DropdownItem>
      </DropdownMenu>
    </Dropdown>
  );
}
