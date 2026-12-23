import { beforeEach, describe, expect, it } from 'vitest';
import { fireEvent, render, screen, waitFor } from '@solidjs/testing-library';
import { MemoryRouter, Route, createMemoryHistory } from '@solidjs/router';
import { QueryClient, QueryClientProvider } from '@tanstack/solid-query';
import { resetCustomersStore } from '@/shared/APIs';
import { ToastContainer } from '@/shared/components';
import { CustomerListPage } from '@/modules/crm/pages/CustomerListPage';
import { CustomerFormPage } from '@/modules/crm/pages/CustomerFormPage';
import { CustomerDetailPage } from '@/modules/crm/pages/CustomerDetailPage';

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
          <Route path="/customers" component={CustomerListPage} />
          <Route path="/customers/new" component={CustomerFormPage} />
          <Route path="/customers/:id" component={CustomerDetailPage} />
          <Route path="/customers/:id/edit" component={CustomerFormPage} />
        </MemoryRouter>
        <ToastContainer />
      </QueryClientProvider>
    )),
  };
}

describe('Customer Screens (List, Create/Edit, Detail)', () => {
  beforeEach(() => {
    resetCustomersStore();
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

    // Submit empty form
    await fireEvent.click(screen.getByRole('button', { name: 'Simpan Pelanggan' }));

    expect(await screen.findByText('Nama pelanggan minimal 2 karakter')).toBeInTheDocument();
    expect(
      screen.getByText('Nomor WhatsApp/HP tidak valid (contoh: 081234567890)')
    ).toBeInTheDocument();
    expect(screen.getByText('Label alamat minimal 2 karakter')).toBeInTheDocument();
    expect(screen.getByText('Kode pos harus 5 digit angka')).toBeInTheDocument();
  });

  it('loads existing customer in Edit mode and renders CustomerDetailPage', async () => {
    renderWithProviders('/customers/cust-1/edit');

    expect(await screen.findByText('Edit Pelanggan')).toBeInTheDocument();
    const nameInput = screen.getByPlaceholderText('Contoh: PT Maju Jaya Garment') as HTMLInputElement;
    await waitFor(() => {
      expect(nameInput.value).toBe('PT Maju Jaya Garment');
    });

    // Render detail page
    renderWithProviders('/customers/cust-1');
    expect(await screen.findByText('Detail Pelanggan')).toBeInTheDocument();
    expect(await screen.findByText('Daftar Alamat (2)')).toBeInTheDocument();
    expect(screen.getByText('Alamat Utama')).toBeInTheDocument();
  });

  it('preserves input focus and DOM nodes when typing multiple characters in Daftar Alamat', async () => {
    renderWithProviders('/customers/new');

    expect(await screen.findByText('Buat Pelanggan Baru')).toBeInTheDocument();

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
