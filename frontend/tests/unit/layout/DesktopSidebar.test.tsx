import { describe, it, expect, beforeEach } from 'vitest';
import { render, fireEvent, screen } from '@solidjs/testing-library';
import { MemoryRouter, Route, createMemoryHistory } from '@solidjs/router';
import {
  DesktopSidebar,
  AppShell,
  SIDEBAR_COLLAPSED_STORAGE_KEY,
} from '@/shared/components/layout';

function renderWithRouter(ui: () => any, initialPath = '/orders') {
  const history = createMemoryHistory();
  history.set({ value: initialPath });
  return render(() => (
    <MemoryRouter history={history}>
      <Route path="*" component={ui} />
    </MemoryRouter>
  ));
}

describe('DesktopSidebar & AppShell fixed collapsible rail', () => {
  beforeEach(() => {
    window.localStorage.clear();
  });

  it('renders fixed left expanded sidebar by default with active menu highlight', () => {
    renderWithRouter(() => <DesktopSidebar />);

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
    renderWithRouter(() => <DesktopSidebar />);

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
    renderWithRouter(() => <DesktopSidebar />);

    const aside = screen.getByLabelText('Navigasi Utama Desktop');
    expect(aside).toHaveClass('w-[72px]');
    expect(aside).toHaveAttribute('data-collapsed', 'true');
  });

  it('supports collapseMode="hidden" with smooth slide-out and AppShell topbar trigger', async () => {
    const { container } = renderWithRouter(() => (
      <AppShell sidebarCollapseMode="hidden">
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
      <AppShell>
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
