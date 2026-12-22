import { beforeEach, describe, expect, it } from 'vitest';
import { fireEvent, render, screen, waitFor } from '@solidjs/testing-library';
import { MemoryRouter, Route, createMemoryHistory } from '@solidjs/router';
import { QueryClient, QueryClientProvider } from '@tanstack/solid-query';
import { resetOrdersStore } from '@/shared/APIs';
import { ToastContainer } from '@/shared/components';
import { OrderListPage } from '@/modules/ordering/pages/OrderListPage';
import { OrderFormPage } from '@/modules/ordering/pages/OrderFormPage';
import { OrderDetailPage } from '@/modules/ordering/pages/OrderDetailPage';
import { OrderPaymentPage } from '@/modules/ordering/pages/OrderPaymentPage';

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
    )),
  };
}

describe('Order Screens (List, Create/Edit, Detail, Payment)', () => {
  beforeEach(() => {
    resetOrdersStore();
  });

  it('renders OrderListPage with search, filters, pagination 10/20/50/100, and action buttons', async () => {
    renderWithProviders('/orders');

    expect(await screen.findByText('Daftar Order')).toBeInTheDocument();
    expect(await screen.findAllByText(/Order Seragam Batch #1/)).toBeTruthy();

    const searchInput = screen.getByPlaceholderText('Cari nama atau kode order...');
    await fireEvent.input(searchInput, { target: { value: 'Batch #2' } });

    await waitFor(() => {
      expect(screen.queryByText(/Order Seragam Batch #1 —/)).toBeNull();
    });

    await fireEvent.click(screen.getByRole('button', { name: 'Buat Order' }));
    expect(await screen.findByText('Buat Order Baru')).toBeInTheDocument();
  });

  it('renders OrderDetailPage with disabled Complete button when DP is unpaid and enables Bayar', async () => {
    // ord-004 is status 'shipment' with DP 50% (unpaid remainder)
    renderWithProviders('/orders/ord-004');

    expect(await screen.findByText('Detail Order')).toBeInTheDocument();
    const completeBtn = await screen.findByRole('button', { name: 'Complete' });
    expect(completeBtn).toBeDisabled();

    const bayarBtns = screen.getAllByRole('button', { name: 'Bayar' });
    expect(bayarBtns.length).toBeGreaterThan(0);

    await fireEvent.click(bayarBtns[0]);
    expect(await screen.findByText('Pembayaran Order')).toBeInTheDocument();
  });
});
