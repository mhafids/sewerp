import { beforeEach, describe, expect, it } from 'vitest';
import { render, screen, waitFor } from '@solidjs/testing-library';
import { MemoryRouter, Route, createMemoryHistory } from '@solidjs/router';
import { PermissionGuard, Can } from '@/shared/components/guards/PermissionGuard';
import { ProtectedRoute } from '@/shared/components/guards/ProtectedRoute';
import { RoleGuard } from '@/shared/components/guards/RoleGuard';
import { clearSession, hasRole, setSessionLoading, setSessionUser } from '@/modules/auth/stores/session.store';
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

describe('PermissionGuard / Can security behavior', () => {
  beforeEach(() => clearSession());

  it('fails closed when unauthenticated (does not render protected children)', () => {
    render(() => (
      <PermissionGuard permission="menu.orders" fallback={<div>Denied</div>}>
        <div>Secret area</div>
      </PermissionGuard>
    ));

    expect(screen.queryByText('Secret area')).toBeNull();
    expect(screen.getByText('Denied')).toBeInTheDocument();
  });

  it('waits while session bootstrap is loading', () => {
    setSessionLoading(true);
    render(() => (
      <PermissionGuard permission="menu.orders" fallback={<div>Denied</div>}>
        <div>Secret area</div>
      </PermissionGuard>
    ));
    expect(screen.queryByText('Secret area')).toBeNull();
    expect(screen.queryByText('Denied')).toBeNull();
  });

  it('renders children when authenticated with permission, or as owner wildcard', () => {
    setSessionUser(makeUser());
    const { unmount } = render(() => (
      <PermissionGuard permission="menu.orders" fallback={<div>Denied</div>}>
        <div>Allowed member</div>
      </PermissionGuard>
    ));
    expect(screen.getByText('Allowed member')).toBeInTheDocument();
    unmount();

    setSessionUser(makeUser({ is_owner: true, permissions: [] }));
    render(() => (
      <PermissionGuard permission="billing.verify" fallback={<div>Denied owner</div>}>
        <div>Allowed owner</div>
      </PermissionGuard>
    ));
    expect(screen.getByText('Allowed owner')).toBeInTheDocument();
  });

  it('denies authenticated users missing the permission and supports anyOf', () => {
    setSessionUser(makeUser());
    const { unmount } = render(() => (
      <PermissionGuard permission="billing.verify" fallback={<div>Denied missing</div>}>
        <div>Payment secret</div>
      </PermissionGuard>
    ));
    expect(screen.getByText('Denied missing')).toBeInTheDocument();
    unmount();

    render(() => (
      <PermissionGuard anyOf={['billing.verify', 'menu.orders']} fallback={<div>Denied anyOf</div>}>
        <div>Any-of allowed</div>
      </PermissionGuard>
    ));
    expect(screen.getByText('Any-of allowed')).toBeInTheDocument();
  });

  it('Can renders inline actions only for authenticated permitted users', () => {
    const { unmount } = render(() => (
      <Can permission="menu.orders">
        <button>Approve</button>
      </Can>
    ));
    expect(screen.queryByRole('button', { name: 'Approve' })).toBeNull();
    unmount();

    setSessionUser(makeUser({ permissions: [] }));
    render(() => (
      <Can permission="menu.orders" fallback={<span>No access</span>}>
        <button>Approve</button>
      </Can>
    ));
    expect(screen.queryByRole('button', { name: 'Approve' })).toBeNull();
    expect(screen.getByText('No access')).toBeInTheDocument();
  });
});

describe('ProtectedRoute / RoleGuard', () => {
  it('redirects unauthenticated users to /login', async () => {
    const history = createMemoryHistory();
    history.set({ value: '/private' });
    render(() => (
      <MemoryRouter history={history}>
        <Route path="/login" component={() => <div>Login page</div>} />
        <Route
          path="/private"
          component={() => (
            <ProtectedRoute isAuthenticated={() => false}>
              <div>Private page</div>
            </ProtectedRoute>
          )}
        />
      </MemoryRouter>
    ));
    await waitFor(() => expect(screen.getByText('Login page')).toBeInTheDocument());
    expect(screen.queryByText('Private page')).toBeNull();
  });

  it('renders protected children when authenticated', () => {
    render(() => (
      <ProtectedRoute isAuthenticated={() => true}>
        <div>Private page</div>
      </ProtectedRoute>
    ));
    expect(screen.getByText('Private page')).toBeInTheDocument();
  });

  it('RoleGuard denies when any role is missing and allows matching roles', () => {
    const { unmount } = render(() => (
      <RoleGuard allowedRoles={['owner']} userRoles={['staff']} fallback={<div>Forbidden</div>}>
        <div>Owner page</div>
      </RoleGuard>
    ));
    expect(screen.getByText('Forbidden')).toBeInTheDocument();
    unmount();

    render(() => (
      <RoleGuard allowedRoles={['owner', 'admin']} userRoles={['admin']} fallback={<div>Forbidden</div>}>
        <div>Admin page</div>
      </RoleGuard>
    ));
    expect(screen.getByText('Admin page')).toBeInTheDocument();
  });

  it('session hasRole returns false when unauthenticated and matches role slugs', () => {
    clearSession();
    expect(hasRole('staff')).toBe(false);
    setSessionUser(makeUser());
    expect(hasRole('staff')).toBe(true);
    expect(hasRole('owner')).toBe(false);
    clearSession();
  });
});
