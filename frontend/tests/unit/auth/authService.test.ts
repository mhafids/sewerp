import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { authService } from '@/modules/auth/services/auth.service';
import { clearSession, session, setSessionUser } from '@/modules/auth/stores/session.store';
import { getAccessToken, setAccessToken } from '@/shared/APIs/client';
import { API_ENDPOINTS } from '@/shared/APIs/endpoints';
import type { UserProfile } from '@/modules/auth/types';

function makeUser(overrides: Partial<UserProfile> = {}): UserProfile {
  return {
    id: 'user-1',
    email: 'user@example.test',
    full_name: 'User Test',
    avatar_url: '',
    status: 'active',
    is_owner: false,
    roles: [{ id: 'r1', slug: 'staff', name: 'Staff', is_owner: false }],
    permissions: ['menu.orders'],
    created_at: new Date().toISOString(),
    ...overrides,
  };
}

function json(body: unknown, status = 200) {
  return new Response(JSON.stringify(body), {
    status,
    headers: { 'Content-Type': 'application/json' },
  });
}

describe('authService', () => {
  beforeEach(async () => {
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue(new Response(null, { status: 204 })));
    clearSession();
    setAccessToken(null);
    await authService.logout();
    clearSession();
    setAccessToken(null);
    vi.restoreAllMocks();
    vi.stubGlobal('fetch', vi.fn());
  });

  afterEach(() => {
    vi.restoreAllMocks();
    vi.unstubAllGlobals();
  });

  it('bootstrap restores user/token once even when called concurrently', async () => {
    const user = makeUser();
    const fetchMock = vi.fn().mockResolvedValue(json({ data: { user, tokens: { access_token: 'access-1' } } }));
    vi.stubGlobal('fetch', fetchMock);

    const [a, b] = await Promise.all([authService.bootstrap(), authService.bootstrap()]);
    expect(a).toEqual(user);
    expect(b).toEqual(user);
    expect(fetchMock).toHaveBeenCalledTimes(1);
    expect(fetchMock).toHaveBeenCalledWith(
      API_ENDPOINTS.REFRESH,
      expect.objectContaining({ method: 'POST', credentials: 'include' })
    );
    expect(getAccessToken()).toBe('access-1');
    expect(session.isAuthenticated).toBe(true);
    expect(session.user?.email).toBe(user.email);
  });

  it('bootstrap clears session and returns null on refresh failure', async () => {
    vi.stubGlobal('fetch', vi.fn().mockRejectedValue(new TypeError('network down')));
    await expect(authService.bootstrap()).resolves.toBeNull();
    expect(session.isAuthenticated).toBe(false);
    expect(session.user).toBeNull();
    expect(session.isLoading).toBe(false);
    expect(getAccessToken()).toBeNull();
  });

  it('refresh always performs a new restore and updates session', async () => {
    const user = makeUser({ id: 'user-2' });
    const fetchMock = vi
      .fn()
      .mockImplementation(async () => json({ data: { user, tokens: { access_token: 'access-2' } } }));
    vi.stubGlobal('fetch', fetchMock);
    await expect(authService.refresh()).resolves.toEqual(user);
    await expect(authService.refresh()).resolves.toEqual(user);
    expect(fetchMock).toHaveBeenCalledTimes(2);
    expect(getAccessToken()).toBe('access-2');
  });

  it('me returns user on success and null on failure', async () => {
    const user = makeUser({ email: 'me@example.test' });
    vi.stubGlobal('fetch', vi.fn().mockResolvedValueOnce(json({ data: { user } })));
    await expect(authService.me()).resolves.toEqual(user);
    expect(session.user?.email).toBe('me@example.test');

    const previousUser = session.user;
    vi.stubGlobal('fetch', vi.fn().mockResolvedValueOnce(json({ title: 'Unauthorized' }, 401)));
    await expect(authService.me()).resolves.toBeNull();
    expect(session.user).toEqual(previousUser);
  });

  it('logout clears session and token even when API call fails', async () => {
    setSessionUser(makeUser(), 'token-x');
    vi.stubGlobal('fetch', vi.fn().mockRejectedValue(new TypeError('network')));
    await expect(authService.logout()).resolves.toBeUndefined();
    expect(session.user).toBeNull();
    expect(session.isAuthenticated).toBe(false);
    expect(getAccessToken()).toBeNull();
  });

  it('devLogin posts email, stores session, and returns user', async () => {
    const user = makeUser({ email: 'dev@example.test' });
    const fetchMock = vi.fn().mockResolvedValue(json({ data: { user, tokens: { access_token: 'dev-token' } } }));
    vi.stubGlobal('fetch', fetchMock);
    await expect(authService.devLogin('dev@example.test')).resolves.toEqual(user);
    const [url, init] = fetchMock.mock.calls[0];
    expect(url).toBe(API_ENDPOINTS.DEV_LOGIN);
    expect(init.method).toBe('POST');
    expect(init.body).toBe(JSON.stringify({ email: 'dev@example.test' }));
    expect(getAccessToken()).toBe('dev-token');
    expect(session.isAuthenticated).toBe(true);
  });

  it('startGoogle redirects to OAuth start with encoded return path', () => {
    const assign = vi.fn();
    vi.stubGlobal('location', { ...window.location, assign });
    authService.startGoogle('/orders?x=1');
    expect(assign).toHaveBeenCalledWith(`${API_ENDPOINTS.GOOGLE_START}?return_to=%2Forders%3Fx%3D1`);
  });
});
