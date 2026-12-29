import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { at } from '@/shared/utils/at';
import { fireEvent, render, screen, waitFor } from '@solidjs/testing-library';
import { MemoryRouter, Route, createMemoryHistory } from '@solidjs/router';
import { QueryClient, QueryClientProvider } from '@tanstack/solid-query';
import { INITIAL_PRICE_LISTS, INITIAL_SURCHARGES, resetPriceListsStore, resetSurchargesStore } from '@/shared/APIs';
import { installPriceListAndSurchargeFetchMock } from './mockPriceListFetch';
import { ToastContainer } from '@/shared/components';
import { SiteSettingsProvider } from '@/shared/contexts/SiteSettingsContext';
import { clearSession, setSessionUser } from '@/modules/auth/stores/session.store';
import { PriceListPage } from '@/modules/crm/pages/PriceListPage';
import { PriceListFormPage } from '@/modules/crm/pages/PriceListFormPage';
import { PriceListDetailPage } from '@/modules/crm/pages/PriceListDetailPage';
import { SurchargeListPage } from '@/modules/crm/pages/SurchargeListPage';
import { SurchargeFormPage } from '@/modules/crm/pages/SurchargeFormPage';
import { SurchargeDetailPage } from '@/modules/crm/pages/SurchargeDetailPage';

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
            <Route path="/price-lists" component={PriceListPage} />
            <Route path="/price-lists/new" component={PriceListFormPage} />
            <Route path="/price-lists/:id" component={PriceListDetailPage} />
            <Route path="/price-lists/:id/edit" component={PriceListFormPage} />
            <Route path="/surcharges" component={SurchargeListPage} />
            <Route path="/surcharges/new" component={SurchargeFormPage} />
            <Route path="/surcharges/:id" component={SurchargeDetailPage} />
            <Route path="/surcharges/:id/edit" component={SurchargeFormPage} />
          </MemoryRouter>
          <ToastContainer />
        </QueryClientProvider>
      </SiteSettingsProvider>
    )),
  };
}

describe('Price List & Surcharges Screens', () => {
  let restoreFetch: (() => void) | undefined;

  beforeEach(() => {
    resetPriceListsStore();
    resetSurchargesStore();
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

  it('renders PriceListPage without Mockup column/filter or Master Biaya Tambahan button', async () => {
    renderWithProviders('/price-lists');

    expect(await screen.findAllByText('Daftar Harga Seragam Q4 2026')).toBeTruthy();
    expect(screen.queryByRole('button', { name: 'Master Biaya Tambahan' })).toBeNull();
    expect(screen.queryByLabelText('Filter Mockup')).toBeNull();

    const searchInput = screen.getByPlaceholderText('Cari nama daftar harga...');
    await fireEvent.input(searchInput, { target: { value: 'Jersey Lari' } });

    await waitFor(() => {
      expect(screen.queryByText('Daftar Harga Seragam Q4 2026')).toBeNull();
      expect(screen.getAllByText('Harga Jersey Lari Nusantara 2026').length).toBeGreaterThan(0);
    });

    await fireEvent.click(screen.getByRole('button', { name: 'Buat Daftar Harga' }));
    expect(await screen.findByText('Buat Daftar Harga Baru')).toBeInTheDocument();
  });

  it('validates PriceListFormPage with Zod strict and formats Rupiah input', async () => {
    renderWithProviders('/price-lists/new');

    expect(await screen.findByText('Buat Daftar Harga Baru')).toBeInTheDocument();
    expect(screen.getByText('Data Utama')).toBeInTheDocument();
    expect(screen.getByText('Desain (gambar / PDF)')).toBeInTheDocument();
    expect(screen.getByText('Biaya tambahan')).toBeInTheDocument();
    expect(screen.getByText('Biaya per Ukuran')).toBeInTheDocument();
    expect(screen.getByText('Biaya per Produk')).toBeInTheDocument();

    // Add a per-item surcharge from the "Biaya per Item" group
    const addPerItemButton = screen.getByRole('button', {
      name: 'Tambah Biaya per Produk item 1',
    });
    await waitFor(() => expect(addPerItemButton).not.toBeDisabled());
    await fireEvent.click(addPerItemButton);
    expect(await screen.findByText('Lengan Panjang')).toBeInTheDocument();

    // Submit empty form
    await fireEvent.click(screen.getByRole('button', { name: 'Simpan Daftar Harga' }));
    expect(await screen.findByText('Pelanggan wajib dipilih')).toBeInTheDocument();
    expect(screen.getByText('Nama daftar harga minimal 2 karakter')).toBeInTheDocument();
    expect(screen.getByText('Nama item minimal 2 karakter')).toBeInTheDocument();

    // Rupiah formatting test
    const numericInputs = document.querySelectorAll('input[inputmode="numeric"]');
    expect(numericInputs.length).toBeGreaterThan(0);
    const priceInput = numericInputs[numericInputs.length - 1] as HTMLInputElement;
    await fireEvent.input(priceInput, { target: { value: '150000' } });
    expect(priceInput.value).toBe('150.000');
  });

  it('renders PriceListDetailPage with Edit, Archive, Delete actions and >10 items infinite scroll', async () => {
    renderWithProviders(`/price-lists/${at(INITIAL_PRICE_LISTS, 0).id}`);

    expect(await screen.findByText('Detail Daftar Harga')).toBeInTheDocument();
    expect(await screen.findByText('Daftar Item (14)')).toBeInTheDocument();
    expect(screen.getByRole('button', { name: /^Edit / })).toBeInTheDocument();
    expect(screen.getByRole('button', { name: /^Arsipkan / })).toBeInTheDocument();
    expect(screen.getByRole('button', { name: /^Hapus / })).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Muat Produk Lainnya' })).toBeInTheDocument();
    expect((await screen.findAllByText('Per Item')).length).toBeGreaterThan(0);
    expect((await screen.findAllByText('Total potensial')).length).toBeGreaterThan(0);
  });

  it('renders SurchargeListPage, SurchargeFormPage, and SurchargeDetailPage as full views', async () => {
    renderWithProviders('/surcharges');

    expect(await screen.findByRole('heading', { name: 'Biaya tambahan' })).toBeInTheDocument();
    expect((await screen.findAllByText('Ukuran XXL')).length).toBeGreaterThan(0);

    await fireEvent.click(screen.getByRole('button', { name: 'Tambah Biaya Tambahan' }));
    expect(await screen.findByText('Tambah Biaya tambahan')).toBeInTheDocument();

    renderWithProviders(`/surcharges/${at(INITIAL_SURCHARGES, 0).id}`);
    expect(await screen.findByText('Detail Biaya tambahan')).toBeInTheDocument();
    expect(await screen.findByText('Ukuran XXL')).toBeInTheDocument();
  });
});
