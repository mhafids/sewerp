import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { render, fireEvent, screen } from '@solidjs/testing-library';
import { MemoryRouter, Route, createMemoryHistory } from '@solidjs/router';
import { DesktopSidebar, AppShell, SIDEBAR_COLLAPSED_STORAGE_KEY } from '@/shared/components/layout';
import { SiteSettingsProvider } from '@/shared/contexts/SiteSettingsContext';
import { DEFAULT_SIDEBAR_CONFIG } from '@/shared/constants';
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

describe('DesktopSidebar & AppShell fixed collapsible rail', () => {
  beforeEach(() => {
    window.localStorage.clear();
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

  it('renders fixed left expanded sidebar by default with active menu highlight', () => {
    renderWithRouter(() => <DesktopSidebar config={DEFAULT_SIDEBAR_CONFIG} />);

    const aside = screen.getByLabelText('Navigasi Utama Desktop');
    expect(aside).toHaveClass('fixed', 'inset-y-0', 'left-0', 'w-60');
    expect(aside).toHaveAttribute('data-collapsed', 'false');

    const toggleBtn = screen.getByRole('button', { name: 'Sembunyikan Sidebar' });
    expect(toggleBtn).toHaveAttribute('aria-expanded', 'true');
    expect(screen.getByText('SewERP')).toBeInTheDocument();
    expect(screen.getByText('Pesanan')).toBeInTheDocument();

    const activeLink = screen.getByRole('link', { name: 'Pesanan' });
    expect(activeLink.className).toContain('bg-matcha-100');
  });

  it('collapses to 72px icon rail on burger click, hides labels, keeps icons & active menu, and persists', async () => {
    renderWithRouter(() => <DesktopSidebar config={DEFAULT_SIDEBAR_CONFIG} />);

    const toggleBtn = screen.getByRole('button', { name: 'Sembunyikan Sidebar' });
    await fireEvent.click(toggleBtn);

    const aside = screen.getByLabelText('Navigasi Utama Desktop');
    expect(aside).toHaveClass('w-[72px]');
    expect(aside).toHaveAttribute('data-collapsed', 'true');
    expect(window.localStorage.getItem(SIDEBAR_COLLAPSED_STORAGE_KEY)).toBe('true');

    expect(screen.getByText('SewERP').closest('[aria-hidden="true"]')).not.toBeNull();
    expect(screen.getByText('Pesanan').closest('[aria-hidden="true"]')).not.toBeNull();

    const activeLink = screen.getByRole('link', { name: 'Pesanan' });
    expect(activeLink).toHaveAttribute('title', 'Pesanan');
    expect(activeLink.className).toContain('bg-matcha-100');

    const expandBtn = screen.getByRole('button', { name: 'Tampilkan Sidebar' });
    expect(expandBtn).toHaveAttribute('aria-expanded', 'false');

    await fireEvent.click(expandBtn);
    expect(aside).toHaveClass('w-60');
    expect(window.localStorage.getItem(SIDEBAR_COLLAPSED_STORAGE_KEY)).toBe('false');
    expect(screen.getByText('Pesanan')).toBeInTheDocument();
  });

  it('hydrates collapsed state from localStorage on mount', () => {
    window.localStorage.setItem(SIDEBAR_COLLAPSED_STORAGE_KEY, 'true');
    renderWithRouter(() => <DesktopSidebar config={DEFAULT_SIDEBAR_CONFIG} />);

    const aside = screen.getByLabelText('Navigasi Utama Desktop');
    expect(aside).toHaveClass('w-[72px]');
    expect(aside).toHaveAttribute('data-collapsed', 'true');
  });

  it('supports collapseMode="hidden" with smooth slide-out and AppShell topbar trigger', async () => {
    const { container } = renderWithRouter(() => (
      <AppShell sidebarConfig={DEFAULT_SIDEBAR_CONFIG} sidebarCollapseMode="hidden">
        <div>Konten Utama</div>
      </AppShell>
    ));

    const aside = screen.getByLabelText('Navigasi Utama Desktop');
    expect(aside).toHaveAttribute('data-collapse-mode', 'hidden');
    expect(aside).toHaveClass('w-60', 'translate-x-0');

    const toggleBtn = screen.getByRole('button', { name: 'Sembunyikan Sidebar' });
    await fireEvent.click(toggleBtn);

    expect(aside).toHaveClass('-translate-x-full', 'opacity-0');
    expect(aside).toHaveAttribute('aria-hidden', 'true');
    expect(container.querySelector('.md\\:pl-0')).not.toBeNull();

    const showBtn = screen.getByRole('button', { name: 'Tampilkan Sidebar' });
    await fireEvent.click(showBtn);
    expect(aside).toHaveClass('translate-x-0', 'opacity-100');
  });

  it('synchronizes AppShell main content padding when sidebar is toggled', async () => {
    const { container } = renderWithRouter(() => (
      <AppShell sidebarConfig={DEFAULT_SIDEBAR_CONFIG}>
        <div>Konten Utama</div>
      </AppShell>
    ));

    const contentCol = container.querySelector('.md\\:pl-60');
    expect(contentCol).not.toBeNull();

    const toggleBtn = screen.getByRole('button', { name: 'Sembunyikan Sidebar' });
    await fireEvent.click(toggleBtn);

    expect(container.querySelector('.md\\:pl-\\[72px\\]')).not.toBeNull();
    expect(container.querySelector('.md\\:pl-60')).toBeNull();
  });
});
