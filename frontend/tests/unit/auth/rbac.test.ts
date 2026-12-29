import { beforeEach, describe, expect, it } from 'vitest';
import { at } from '@/shared/utils/at';
import { clearSession, hasAnyPermission, hasPermission, setSessionUser } from '@/modules/auth/stores/session.store';
import { resolveSidebarConfig } from '@/shared/constants/navigation';

function user(overrides: Partial<Parameters<typeof setSessionUser>[0]> = {}) {
  return {
    id: '0193-0000-7000-8000-000000000001',
    email: 'user@example.test',
    full_name: 'User Test',
    avatar_url: '',
    status: 'active' as const,
    is_owner: false,
    roles: [{ id: 'r1', slug: 'staff', name: 'Staff', is_owner: false }],
    permissions: ['menu.orders', 'ordering.order.create'],
    created_at: new Date().toISOString(),
    ...overrides,
  };
}

describe('RBAC session store', () => {
  beforeEach(() => clearSession());

  it('grants a permission only when the code is present', () => {
    setSessionUser(user());
    expect(hasPermission('menu.orders')).toBe(true);
    expect(hasPermission('menu.payments')).toBe(false);
    expect(hasAnyPermission(['menu.payments', 'ordering.order.create'])).toBe(true);
    expect(hasAnyPermission(['menu.payments', 'menu.reports'])).toBe(false);
  });

  it('treats the owner as a wildcard and grants every permission', () => {
    setSessionUser(user({ is_owner: true, roles: [{ id: 'r0', slug: 'owner', name: 'Owner', is_owner: true }] }));
    expect(hasPermission('anything.at.all')).toBe(true);
    expect(hasAnyPermission(['a', 'b'])).toBe(true);
  });

  it('denies everything when there is no session', () => {
    expect(hasPermission('menu.orders')).toBe(false);
    expect(hasAnyPermission(['menu.orders'])).toBe(false);
  });
});

describe('sidebar resolution', () => {
  it('never falls back to a hardcoded menu when the payload is missing', () => {
    const resolved = resolveSidebarConfig(undefined);
    expect(resolved.sections).toEqual([]);
  });

  it('drops malformed payloads instead of showing default menus', () => {
    const resolved = resolveSidebarConfig('{ not-json');
    expect(resolved.sections).toEqual([]);
  });

  it('renders the server-provided sections in order', () => {
    const resolved = resolveSidebarConfig({
      brandTitle: 'SewERP',
      sections: [
        {
          id: 'transactions',
          title: 'Transaksi',
          items: [
            { id: 'orders', label: 'Pesanan', href: '/orders', icon: 'package' },
            { id: 'customers', label: 'Pelanggan', href: '/customers', icon: 'users' },
          ],
        },
      ],
    });
    expect(resolved.sections).toHaveLength(1);
    expect(at(resolved.sections, 0).items.map((i) => i.id)).toEqual(['orders', 'customers']);
  });
});
