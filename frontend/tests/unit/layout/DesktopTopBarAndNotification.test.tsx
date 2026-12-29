import { afterEach, beforeEach, describe, it, expect, vi } from 'vitest';
import { createSignal } from 'solid-js';
import { render, fireEvent, screen, waitFor } from '@solidjs/testing-library';
import { MemoryRouter, Route, createMemoryHistory } from '@solidjs/router';
import { QueryClient, QueryClientProvider } from '@tanstack/solid-query';
import { AppShell, DesktopTopBar, NotificationDrawer } from '@/shared/components/layout';
import { SiteSettingsProvider } from '@/shared/contexts/SiteSettingsContext';
import { clearSession, setSessionUser } from '@/modules/auth/stores/session.store';

vi.mock('@/shared/APIs/site-settings/site-settings.api', async (importOriginal) => {
  const actual = await importOriginal<typeof import('@/shared/APIs/site-settings/site-settings.api')>();
  return {
    ...actual,
    fetchPublicSiteSettings: vi.fn(async () => ({
      company_name: 'SewERP',
      logos: {},
    })),
  };
});

// Mock API notifikasi (dulu: in-memory store; sekarang: backend sungguhan).
// Mock di level LEAF (notifications.api.ts) supaya notifications.queries.ts —
// yang meng-import './notifications.api' secara relatif — ikut termock.
// Bentuk data mengikuti NotificationsListPayload dari backend broadcast.
vi.mock('@/shared/APIs/notifications/notifications.api', () => {
  let store = [
    { id: 'n-1', title: 'SPK #1ZTI8TUUYR Siap QC', message: 'Order siap QC.', read: false },
    { id: 'n-2', title: 'Notif 2', message: 'Pesan kedua.', read: false },
    { id: 'n-3', title: 'Notif 3', message: 'Pesan ketiga.', read: false },
  ];
  return {
    fetchNotifications: vi.fn(async () => ({
      items: store.map((n) => ({ ...n })),
      unread_count: store.filter((n) => !n.read).length,
    })),
    markAllNotificationsRead: vi.fn(async () => {
      store = store.map((n) => ({ ...n, read: true }));
      return { updated_count: store.length, unread_count: 0 };
    }),
    markNotificationRead: vi.fn(async (id: string) => {
      store = store.map((n) => (n.id === id ? { ...n, read: true } : n));
      return { unread_count: store.filter((n) => !n.read).length };
    }),
  };
});

function renderWithRouter(ui: () => any, initialPath = '/orders') {
  const history = createMemoryHistory();
  history.set({ value: initialPath });
  return render(() => (
    <SiteSettingsProvider>
      <MemoryRouter history={history}>
        <Route path="*" component={ui} />
      </MemoryRouter>
    </SiteSettingsProvider>
  ));
}

beforeEach(() => {
  setSessionUser(
    {
      id: 'u-1',
      email: 'user@example.test',
      full_name: 'User Test',
      avatar_url: '',
      status: 'active',
      is_owner: true,
      roles: [{ id: 'r1', slug: 'owner', name: 'Owner', is_owner: true }],
      permissions: [],
      created_at: '2026-01-01T00:00:00Z',
    },
    'test-token'
  );
});

afterEach(() => {
  clearSession();
});

describe('DesktopTopBar', () => {
  it('removes the search trigger and renders notification bell + user profile with circular avatar', async () => {
    renderWithRouter(() => (
      <DesktopTopBar
        user={{
          full_name: 'Siti Rahma',
          email: 'siti@sewerp.id',
          roles: ['owner'],
          avatar_url: 'https://example.com/avatar.jpg',
        }}
      />
    ));

    expect(screen.queryByText(/Cari cepat/i)).not.toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Notifikasi' })).toBeInTheDocument();
    expect(screen.getByText('Siti Rahma')).toBeInTheDocument();
    expect(screen.getByText('owner')).toBeInTheDocument();

    const img = screen.getByAltText('Siti Rahma') as HTMLImageElement;
    expect(img).toBeInTheDocument();
    expect(img.src).toContain('https://example.com/avatar.jpg');
    expect(img.parentElement?.className).toContain('rounded-full');
  });

  it('falls back to initials when avatar_url is missing or fails to load, and opens user dropdown menu', async () => {
    const onLogout = vi.fn();
    renderWithRouter(() => (
      <DesktopTopBar
        user={{
          full_name: 'Budi Santoso',
          email: 'budi@sewerp.id',
          roles: ['admin'],
        }}
        onLogout={onLogout}
      />
    ));

    expect(screen.getByText('BS')).toBeInTheDocument();

    const profileTrigger = screen.getByRole('button', { name: /Budi Santoso/i });
    await fireEvent.click(profileTrigger);

    expect(screen.getByRole('menuitem', { name: 'Profil Saya' })).toBeInTheDocument();
    expect(screen.getByRole('menuitem', { name: 'Pengaturan' })).toBeInTheDocument();
    const logoutBtn = screen.getByRole('menuitem', { name: 'Keluar' });
    await fireEvent.click(logoutBtn);
    expect(onLogout).toHaveBeenCalledTimes(1);
  });

  it('hides unread badge when unreadCount is undefined, 0, negative, or NaN', () => {
    for (const count of [undefined, 0, -3, Number.NaN]) {
      const { unmount } = renderWithRouter(() => (
        <DesktopTopBar user={{ full_name: 'Siti Rahma', roles: ['owner'] }} unreadCount={count} />
      ));
      expect(screen.getByRole('button', { name: 'Notifikasi' })).toBeInTheDocument();
      expect(screen.queryByTestId('notif-unread-badge')).not.toBeInTheDocument();
      unmount();
    }
  });

  it('renders Sakura 500 unread badge for positive counts and caps at 99+', () => {
    const { unmount } = renderWithRouter(() => (
      <DesktopTopBar user={{ full_name: 'Siti Rahma', roles: ['owner'] }} unreadCount={5} />
    ));
    const badge5 = screen.getByTestId('notif-unread-badge');
    expect(badge5).toHaveTextContent('5');
    expect(badge5.className).toContain('bg-sakura-500');
    expect(screen.getByRole('button', { name: 'Notifikasi (5 belum dibaca)' })).toBeInTheDocument();
    unmount();

    const { unmount: unmountDecimal } = renderWithRouter(() => (
      <DesktopTopBar user={{ full_name: 'Siti Rahma', roles: ['owner'] }} unreadCount={3.9} />
    ));
    expect(screen.getByTestId('notif-unread-badge')).toHaveTextContent('3');
    unmountDecimal();

    const { unmount: unmount99 } = renderWithRouter(() => (
      <DesktopTopBar user={{ full_name: 'Siti Rahma', roles: ['owner'] }} unreadCount={99} />
    ));
    expect(screen.getByTestId('notif-unread-badge')).toHaveTextContent('99');
    unmount99();

    renderWithRouter(() => <DesktopTopBar user={{ full_name: 'Siti Rahma', roles: ['owner'] }} unreadCount={120} />);
    expect(screen.getByTestId('notif-unread-badge')).toHaveTextContent('99+');
    expect(screen.getByRole('button', { name: 'Notifikasi (99+ belum dibaca)' })).toBeInTheDocument();
  });
});

describe('NotificationDrawer & AppShell integration', () => {
  beforeEach(() => {
    // API notifikasi di-mock di atas; retry query dimatikan oleh testClient.
  });
  it('renders without close icon and auto-closes on outside click or Escape key', async () => {
    const onClose = vi.fn();
    render(() => (
      <div>
        <div data-testid="outside-area">Outside</div>
        <NotificationDrawer isOpen={true} onClose={onClose} />
      </div>
    ));

    const region = screen.getByRole('region', { name: 'Notifikasi' });
    expect(region).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: /Tutup notifikasi/i })).not.toBeInTheDocument();

    // Clicking inside the card should NOT close
    await fireEvent.click(screen.getByText('Belum ada notifikasi baru.'));
    expect(onClose).not.toHaveBeenCalled();

    // Clicking outside should close
    await fireEvent.click(screen.getByTestId('outside-area'));
    expect(onClose).toHaveBeenCalledTimes(1);

    // Pressing Escape should close
    await fireEvent.keyDown(document, { key: 'Escape' });
    expect(onClose).toHaveBeenCalledTimes(2);
  });

  it('toggles NotificationDrawer cleanly from DesktopTopBar bell and closes when clicking main content', async () => {
    renderWithRouter(() => (
      <AppShell
        user={{
          full_name: 'Ani Wijaya',
          roles: ['qc_staff'],
        }}
      >
        <div data-testid="main-content">Konten Utama</div>
      </AppShell>
    ));

    const bellBtn = screen.getAllByRole('button', { name: 'Notifikasi' }).at(-1)!;
    expect(screen.queryByRole('region', { name: 'Notifikasi' })).not.toBeInTheDocument();

    // Open
    await fireEvent.click(bellBtn);
    expect(screen.getByRole('region', { name: 'Notifikasi' })).toBeInTheDocument();

    // Toggle close by clicking bell again
    await fireEvent.click(bellBtn);
    expect(screen.queryByRole('region', { name: 'Notifikasi' })).not.toBeInTheDocument();

    // Open again, then click outside (main content)
    await fireEvent.click(bellBtn);
    expect(screen.getByRole('region', { name: 'Notifikasi' })).toBeInTheDocument();

    await fireEvent.click(screen.getByTestId('main-content'));
    expect(screen.queryByRole('region', { name: 'Notifikasi' })).not.toBeInTheDocument();
  });

  it('forwards unreadCount and onMarkAllRead from AppShell and hides badge when marked read', async () => {
    renderWithRouter(() => {
      const [unread, setUnread] = createSignal(4);
      return (
        <AppShell
          user={{ full_name: 'Ani Wijaya', roles: ['qc_staff'] }}
          unreadCount={unread()}
          onMarkAllRead={() => setUnread(0)}
        >
          <div>Konten</div>
        </AppShell>
      );
    });

    expect(screen.getAllByTestId('notif-unread-badge')[0]).toHaveTextContent('4');

    const bellBtn = screen.getAllByRole('button', { name: 'Notifikasi (4 belum dibaca)' }).at(-1)!;
    await fireEvent.click(bellBtn);
    await fireEvent.click(screen.getByRole('button', { name: 'Tandai semua dibaca' }));

    expect(screen.queryAllByTestId('notif-unread-badge')).toHaveLength(0);
    expect(screen.getAllByRole('button', { name: 'Notifikasi' }).length).toBeGreaterThan(0);
  });

  it('loads notifications via @tanstack/solid-query in AppShell and clears unread badge on mark all read', async () => {
    const testClient = new QueryClient({
      defaultOptions: { queries: { retry: false } },
    });

    renderWithRouter(() => (
      <QueryClientProvider client={testClient}>
        <AppShell user={{ full_name: 'Ani Wijaya', roles: ['qc_staff'] }}>
          <div>Konten</div>
        </AppShell>
      </QueryClientProvider>
    ));

    await waitFor(() => {
      expect(screen.getAllByTestId('notif-unread-badge')[0]).toHaveTextContent('3');
    });

    const bellBtn = screen.getAllByRole('button', { name: 'Notifikasi (3 belum dibaca)' }).at(-1)!;
    await fireEvent.click(bellBtn);
    expect(screen.getByText('SPK #1ZTI8TUUYR Siap QC')).toBeInTheDocument();

    await fireEvent.click(screen.getByRole('button', { name: 'Tandai semua dibaca' }));

    await waitFor(() => {
      expect(screen.queryAllByTestId('notif-unread-badge')).toHaveLength(0);
    });
    expect(screen.getAllByRole('button', { name: 'Notifikasi' }).length).toBeGreaterThan(0);
  });
});
