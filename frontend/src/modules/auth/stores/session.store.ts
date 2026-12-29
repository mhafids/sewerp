import { createStore } from 'solid-js/store';
import { setAccessToken } from '@/shared/APIs/client';
import type { UserProfile } from '../types';

export type { UserProfile, RoleSummary, UserStatus } from '../types';
export type UserRole = 'admin' | 'production_staff' | 'qc_staff';

interface SessionState {
  user: UserProfile | null;
  isAuthenticated: boolean;
  isLoading: boolean;
}

const [session, setSession] = createStore<SessionState>({
  user: null,
  isAuthenticated: false,
  isLoading: true,
});

export function setSessionUser(user: UserProfile | null, token?: string | null) {
  if (token !== undefined) {
    setAccessToken(token);
  }
  setSession({
    user,
    isAuthenticated: !!user,
    isLoading: false,
  });
}

export function setSessionLoading(isLoading: boolean) {
  setSession('isLoading', isLoading);
}

export function clearSession() {
  setAccessToken(null);
  setSession({
    user: null,
    isAuthenticated: false,
    isLoading: false,
  });
}

/** True when the user holds a permission code, or is the owner (wildcard). */
export function hasPermission(code: string): boolean {
  const user = session.user;
  if (!user) return false;
  if (user.is_owner) return true;
  return (user.permissions ?? []).includes(code);
}

export function hasAnyPermission(codes: string[]): boolean {
  return codes.some((code) => hasPermission(code));
}

export function hasRole(slug: string): boolean {
  return session.user?.roles.some((role) => role.slug === slug) ?? false;
}

export { session };
