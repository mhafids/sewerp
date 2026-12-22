import { session, hasAnyPermission, hasPermission, hasRole } from '@/modules/auth/stores/session.store';
import { authService } from '@/modules/auth/services/auth.service';

/**
 * Single source of truth for authentication and authorization in the UI.
 * Permission checks mirror the backend: an owner holds every permission.
 */
export function useAuth() {
  const user = () => session.user;

  return {
    session,
    user,
    isAuthenticated: () => session.isAuthenticated,
    isLoading: () => session.isLoading,
    status: () => session.user?.status ?? null,
    isOwner: () => session.user?.is_owner ?? false,

    hasPermission,
    hasAnyPermission,
    hasRole,

    startGoogle: authService.startGoogle,
    bootstrap: authService.bootstrap,
    refresh: authService.refresh,
    me: authService.me,
    logout: authService.logout,
    devLogin: authService.devLogin,
  };
}
