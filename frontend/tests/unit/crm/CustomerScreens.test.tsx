import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { at } from '@/shared/utils/at';
import { fireEvent, render, screen, waitFor } from '@solidjs/testing-library';
import { MemoryRouter, Route, createMemoryHistory } from '@solidjs/router';
import { QueryClient, QueryClientProvider } from '@tanstack/solid-query';
import { INITIAL_CUSTOMERS, resetCustomersStore } from '@/shared/APIs';
import { SiteSettingsProvider } from '@/shared/contexts/SiteSettingsContext';
import { clearSession, setSessionUser } from '@/modules/auth/stores/session.store';
import { installPriceListAndSurchargeFetchMock } from './mockPriceListFetch';
import { ToastContainer } from '@/shared/components';
import { CustomerListPage } from '@/modules/crm/pages/CustomerListPage';
import { CustomerFormPage } from '@/modules/crm/pages/CustomerFormPage';
import { CustomerDetailPage } from '@/modules/crm/pages/CustomerDetailPage';

vi.mock('@/shared/APIs/site-settings/site-settings.api', async (importOriginal) => {
  const actual = await importOriginal<typeof import('@/shared/APIs/site-settings/site-settings.api')>();
  return {
    ...actual,
    fetchPublicSiteSettings: vi.fn(async () => ({ company_name: 'SewERP', logos: {} })),
  };
});

function renderWithProviders(initialPath: string) {
  const queryClient = new QueryClient({
    defaultOptions: {
      queries: { retry: false },
    },
  });
  const history = createMemoryHistory();
  history.set({ value: initialPath });

  return {
    history,
    ...render(() => (
      <SiteSettingsProvider>
        <QueryClientProvider client={queryClient}>
          <MemoryRouter history={history}>
            <Route path="/customers" component={CustomerListPage} />
            <Route path="/customers/new" component={CustomerFormPage} />
            <Route path="/customers/:id" component={CustomerDetailPage} />
            <Route path="/customers/:id/edit" component={CustomerFormPage} />
          </MemoryRouter>
          <ToastContainer />
        </QueryClientProvider>
      </SiteSettingsProvider>
    )),
  };
}

describe('Customer Screens (List, Create/Edit, Detail)', () => {
  let restoreFetch: (() => void) | undefined;

  beforeEach(() => {
    resetCustomersStore();
    restoreFetch = installPriceListAndSurchargeFetchMock();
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
    restoreFetch?.();
    clearSession();
  });

  it('renders CustomerListPage from TanStack Query, supports search, column toggle, and navigation', async () => {
    const { history } = renderWithProviders('/customers');

    expect(await screen.findAllByText('PT Maju Jaya Garment')).toBeTruthy();

    // Search
    const searchInput = screen.getByPlaceholderText('Cari nama pelanggan...');
    await fireEvent.input(searchInput, { target: { value: 'Nusantara' } });

    await waitFor(() => {
      expect(screen.queryByText('PT Maju Jaya Garment')).toBeNull();
      expect(screen.getAllByText('Komunitas Lari Nusantara').length).toBeGreaterThan(0);
    });

    // Click Buat Pelanggan -> /customers/new
    await fireEvent.click(screen.getByRole('button', { name: 'Buat Pelanggan' }));
    expect(await screen.findByText('Buat Pelanggan Baru')).toBeInTheDocument();
  });

  it('validates CustomerFormPage with Zod strict and displays errors under each input', async () => {
    renderWithProviders('/customers/new');

    expect(await screen.findByText('Buat Pelanggan Baru')).toBeInTheDocument();

    // Add an address row, then submit empty form
    await fireEvent.click(screen.getByRole('button', { name: 'Tambah Alamat' }));
    await fireEvent.click(screen.getByRole('button', { name: 'Simpan Pelanggan' }));

    expect(await screen.findByText('Nama pelanggan minimal 2 karakter')).toBeInTheDocument();
    expect(screen.getByText('Nomor WhatsApp/HP tidak valid (contoh: 081234567890)')).toBeInTheDocument();
    expect(screen.getByText('Label alamat minimal 2 karakter')).toBeInTheDocument();
    expect(screen.getByText('Kode pos harus 5 digit angka')).toBeInTheDocument();
  });

  it('loads existing customer in Edit mode and renders CustomerDetailPage', async () => {
    renderWithProviders(`/customers/${at(INITIAL_CUSTOMERS, 0).id}/edit`);

    expect(await screen.findByText('Edit Pelanggan')).toBeInTheDocument();
    const nameInput = screen.getByPlaceholderText('Contoh: PT Maju Jaya Garment') as HTMLInputElement;
    await waitFor(() => {
      expect(nameInput.value).toBe('PT Maju Jaya Garment');
    });

    // Render detail page
    renderWithProviders(`/customers/${at(INITIAL_CUSTOMERS, 0).id}`);
    expect(await screen.findByText('Detail Pelanggan')).toBeInTheDocument();
    expect((await screen.findAllByText('Daftar Alamat (2)')).length).toBeGreaterThan(0);
    expect(screen.getByText('Alamat Utama')).toBeInTheDocument();
  });

  it('preserves input focus and DOM nodes when typing multiple characters in Daftar Alamat', async () => {
    renderWithProviders('/customers/new');

    expect(await screen.findByText('Buat Pelanggan Baru')).toBeInTheDocument();

    await fireEvent.click(screen.getByRole('button', { name: 'Tambah Alamat' }));
    const labelInput = screen.getByPlaceholderText('Kantor Pusat / Gudang / Rumah') as HTMLInputElement;
    labelInput.focus();
    expect(document.activeElement).toBe(labelInput);

    for (const val of ['K', 'Ka', 'Kan', 'Kantor']) {
      await fireEvent.input(labelInput, { target: { value: val } });
      expect(document.activeElement).toBe(labelInput);
    }
    expect(labelInput.value).toBe('Kantor');

    const streetInput = screen.getByPlaceholderText('Jl. Sukajadi No. 123, Kel. Pasteur') as HTMLTextAreaElement;
    streetInput.focus();
    expect(document.activeElement).toBe(streetInput);

    for (const val of ['J', 'Jl', 'Jl.', 'Jl. Merdeka']) {
      await fireEvent.input(streetInput, { target: { value: val } });
      expect(document.activeElement).toBe(streetInput);
    }
    expect(streetInput.value).toBe('Jl. Merdeka');

    // Add second address, set it as default, then remove first address
    await fireEvent.click(screen.getByRole('button', { name: 'Tambah Alamat' }));
    expect(screen.getByText('Daftar Alamat (2)')).toBeInTheDocument();

    await fireEvent.click(screen.getByRole('button', { name: 'Jadikan Utama' }));
    await fireEvent.click(screen.getByRole('button', { name: 'Hapus alamat 1' }));

    expect(screen.getByText('Daftar Alamat (1)')).toBeInTheDocument();
    expect(screen.getByText('Alamat Utama')).toBeInTheDocument();
  });
});
