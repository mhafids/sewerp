import { describe, it, expect, vi } from 'vitest';
import { render, fireEvent, screen } from '@solidjs/testing-library';
import { MemoryRouter, Route, createMemoryHistory } from '@solidjs/router';
import { MobileHeader } from '@/shared/components/layout';
import { SiteSettingsProvider } from '@/shared/contexts/SiteSettingsContext';

vi.mock('@/shared/APIs/site-settings/site-settings.api', async (importOriginal) => {
  const actual = await importOriginal<typeof import('@/shared/APIs/site-settings/site-settings.api')>();
  return {
    ...actual,
    fetchPublicSiteSettings: vi.fn(async () => ({ company_name: 'SewERP', logos: {} })),
  };
});

function renderWithRouter(ui: () => any) {
  const history = createMemoryHistory();
  history.set({ value: '/' });
  return render(() => (
    <SiteSettingsProvider>
      <MemoryRouter history={history}>
        <Route path="*" component={ui} />
      </MemoryRouter>
    </SiteSettingsProvider>
  ));
}

describe('MobileHeader', () => {
  it('menampilkan notifikasi dan profil, bukan scan QR atau status online', () => {
    renderWithRouter(() => (
      <MobileHeader
        onOpenMenu={() => {}}
        user={{ full_name: 'Siti Rahma', email: 'siti@sewerp.id', roles: ['owner'] }}
      />
    ));

    expect(screen.queryByRole('button', { name: 'Scan Barcode' })).not.toBeInTheDocument();
    expect(screen.queryByText(/online/i)).not.toBeInTheDocument();
    expect(screen.queryByText(/offline/i)).not.toBeInTheDocument();

    expect(screen.getByRole('button', { name: 'Notifikasi' })).toBeInTheDocument();
    expect(screen.getByRole('button', { name: /Menu Profil Pengguna Siti Rahma/i })).toBeInTheDocument();
  });

  it('menampilkan badge unread dan memanggil onOpenNotif saat lonceng diklik', () => {
    const onOpenNotif = vi.fn();
    renderWithRouter(() => (
      <MobileHeader
        onOpenMenu={() => {}}
        unreadCount={3}
        onOpenNotif={onOpenNotif}
        user={{ full_name: 'Siti Rahma' }}
      />
    ));

    expect(screen.getByTestId('notif-unread-badge')).toHaveTextContent('3');
    fireEvent.click(screen.getByRole('button', { name: 'Notifikasi (3 belum dibaca)' }));
    expect(onOpenNotif).toHaveBeenCalledTimes(1);
  });

  it('membuka dropdown profil dengan aksi Profil Saya, Pengaturan, dan Keluar', async () => {
    const onLogout = vi.fn();
    renderWithRouter(() => (
      <MobileHeader
        onOpenMenu={() => {}}
        user={{ full_name: 'Siti Rahma', email: 'siti@sewerp.id', roles: ['owner'] }}
        onLogout={onLogout}
      />
    ));

    fireEvent.click(screen.getByRole('button', { name: /Menu Profil Pengguna Siti Rahma/i }));
    expect(await screen.findByText('Profil Saya')).toBeInTheDocument();
    expect(screen.getByText('Pengaturan')).toBeInTheDocument();
    fireEvent.click(screen.getByText('Keluar'));
    expect(onLogout).toHaveBeenCalledTimes(1);
  });
});
