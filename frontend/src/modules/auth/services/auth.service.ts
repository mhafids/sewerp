import { apiClient } from '@/shared/APIs/client';
import { API_ENDPOINTS } from '@/shared/APIs/endpoints';
import { clearSession, setSessionLoading, setSessionUser } from '../stores/session.store';
import type { AuthPayload, UserProfile } from '../types';

interface MePayload {
  user: UserProfile;
}

let bootstrapPromise: Promise<UserProfile | null> | null = null;

async function restoreSession(): Promise<UserProfile | null> {
  setSessionLoading(true);
  try {
    const res = await apiClient<AuthPayload>(API_ENDPOINTS.REFRESH, {
      method: 'POST',
      requiresAuth: false,
      credentials: 'include',
    });
    const user = res.data.user;
    setSessionUser(user, res.data.tokens.access_token);
    return user;
  } catch {
    clearSession();
    return null;
  }
}

/**
 * Auth flow for Google SSO:
 *   1. startGoogle() redirects the browser to the backend OAuth start.
 *   2. The backend callback sets an HttpOnly refresh cookie and redirects back.
 *   3. bootstrap()/refresh() exchange that cookie for an access token + profile.
 *
 * bootstrap() is idempotent per page load so the app shell, login page, and
 * callback page never race each other into rotating the refresh token twice.
 */
export const authService = {
  startGoogle(returnTo = '/'): void {
    const url = `${API_ENDPOINTS.GOOGLE_START}?return_to=${encodeURIComponent(returnTo)}`;
    window.location.assign(url);
  },

  bootstrap(): Promise<UserProfile | null> {
    if (!bootstrapPromise) {
      bootstrapPromise = restoreSession();
    }
    return bootstrapPromise;
  },

  refresh(): Promise<UserProfile | null> {
    bootstrapPromise = restoreSession();
    return bootstrapPromise;
  },

  async me(): Promise<UserProfile | null> {
    try {
      const res = await apiClient<MePayload>(API_ENDPOINTS.ME, { method: 'GET' });
      setSessionUser(res.data.user);
      return res.data.user;
    } catch {
      return null;
    }
  },

  async logout(): Promise<void> {
    try {
      await apiClient<Record<string, never>>(API_ENDPOINTS.LOGOUT, {
        method: 'POST',
        requiresAuth: false,
        credentials: 'include',
      });
    } catch {
      // Clearing the local session must not depend on backend availability.
    } finally {
      bootstrapPromise = null;
      clearSession();
    }
  },

  async devLogin(email: string): Promise<UserProfile> {
    const res = await apiClient<AuthPayload>(API_ENDPOINTS.DEV_LOGIN, {
      method: 'POST',
      requiresAuth: false,
      credentials: 'include',
      body: JSON.stringify({ email }),
    });
    const user = res.data.user;
    setSessionUser(user, res.data.tokens.access_token);
    bootstrapPromise = Promise.resolve(user);
    return user;
  },

  async createUser(input: {
    username: string;
    password: string;
    full_name: string;
    email: string;
    phone?: string | undefined;
    role_ids: string[];
  }): Promise<UserProfile> {
    const res = await apiClient<UserProfile>(API_ENDPOINTS.USERS, {
      method: 'POST',
      body: JSON.stringify(input),
    });
    return res.data;
  },
};
