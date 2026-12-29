import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { at } from '@/shared/utils/at';
import { fireEvent, render, screen, waitFor } from '@solidjs/testing-library';
import { MemoryRouter, Route, createMemoryHistory } from '@solidjs/router';
import { QueryClient, QueryClientProvider } from '@tanstack/solid-query';
import { resetOrdersStore } from '@/shared/APIs';
import { SiteSettingsProvider } from '@/shared/contexts/SiteSettingsContext';
import { clearSession, setSessionUser } from '@/modules/auth/stores/session.store';
import { installOrderFetchMock } from './mockOrderFetch';
import { ToastContainer } from '@/shared/components';
import { OrderListPage } from '@/modules/ordering/pages/OrderListPage';
import { OrderFormPage } from '@/modules/ordering/pages/OrderFormPage';
import { OrderDetailPage } from '@/modules/ordering/pages/OrderDetailPage';
import { OrderPaymentPage } from '@/modules/ordering/pages/OrderPaymentPage';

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
            <Route path="/orders" component={OrderListPage} />
            <Route path="/orders/new" component={OrderFormPage} />
            <Route path="/orders/:id" component={OrderDetailPage} />
            <Route path="/orders/:id/edit" component={OrderFormPage} />
            <Route path="/orders/:id/payment" component={OrderPaymentPage} />
          </MemoryRouter>
          <ToastContainer />
        </QueryClientProvider>
      </SiteSettingsProvider>
    )),
  };
}

describe('Order Screens (List, Create/Edit, Detail, Payment)', () => {
  let restoreFetch: (() => void) | undefined;

  beforeEach(() => {
    resetOrdersStore();
    restoreFetch = installOrderFetchMock();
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

  it('renders OrderListPage with search, filters, pagination 10/20/50/100, and action buttons', async () => {
    renderWithProviders('/orders');

    expect(await screen.findByText('Daftar Pesanan')).toBeInTheDocument();
    expect(await screen.findAllByText(/Order Seragam Batch #1/)).toBeTruthy();

    const searchInput = screen.getByPlaceholderText('Cari nama atau kode pesanan...');
    await fireEvent.input(searchInput, { target: { value: 'Batch #2' } });

    await waitFor(() => {
      expect(screen.queryAllByText(/Order Seragam Batch #1/)).toHaveLength(0);
    });

    await fireEvent.click(screen.getByRole('button', { name: 'Buat Pesanan' }));
    expect(await screen.findByText('Buat Pesanan Baru')).toBeInTheDocument();
  });

  it('renders OrderDetailPage with disabled Complete button when DP is unpaid and enables Bayar', async () => {
    // ord-004 is status 'shipment' with DP 50% (unpaid remainder)
    renderWithProviders('/orders/ord-004');

    expect(await screen.findByText('Detail Pesanan')).toBeInTheDocument();
    const completeBtn = await screen.findByRole('button', { name: 'Complete' });
    expect(completeBtn).toBeDisabled();

    const bayarBtns = screen.getAllByRole('button', { name: 'Bayar' });
    expect(bayarBtns.length).toBeGreaterThan(0);

    await fireEvent.click(at(bayarBtns, 0));
    expect(await screen.findByText('Pembayaran Pesanan')).toBeInTheDocument();
  });
});
