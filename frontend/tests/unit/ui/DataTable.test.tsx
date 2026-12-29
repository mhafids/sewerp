import { describe, it, expect, vi } from 'vitest';
import { at } from '@/shared/utils/at';
import { render, fireEvent, screen } from '@solidjs/testing-library';
import { DataTable, type ColumnDef } from '@/shared/components/ui/table';

interface RowItem {
  id: string;
  code: string;
  name: string;
  total: number;
}

const ROWS: RowItem[] = [
  { id: '1', code: 'ORD-001', name: 'Konveksi Nusantara', total: 2500000 },
  { id: '2', code: 'ORD-002', name: 'PT Maju Jaya', total: 1200000 },
];

const COLUMNS: ColumnDef<RowItem>[] = [
  { key: 'code', header: 'Kode', sortable: true, cell: (r) => <span>{r.code}</span> },
  { key: 'name', header: 'Pelanggan', sortable: true, cell: (r) => <span>{r.name}</span> },
  { key: 'total', header: 'Total', align: 'right', sortable: true, cell: (r) => <span>{r.total}</span> },
];

describe('DataTable & TableSkeleton', () => {
  it('renders mandatory TableSkeleton when loading=true', () => {
    const { container } = render(() => (
      <DataTable
        data={[]}
        columns={COLUMNS}
        loading={true}
        skeletonRows={4}
        renderMobileCard={(r) => <div>{r.name}</div>}
      />
    ));

    const busy = screen.getByLabelText('Memuat data tabel');
    expect(busy).toHaveAttribute('aria-busy', 'true');
    expect(container.querySelectorAll('tbody tr').length).toBe(4);
    expect(container.querySelectorAll('.sw-shimmer').length).toBeGreaterThan(0);
  });

  it('renders incremental skeleton rows when loadingMore=true', () => {
    const { container } = render(() => (
      <DataTable
        data={ROWS}
        columns={COLUMNS}
        loadingMore={true}
        loadMoreSkeletonRows={2}
        renderMobileCard={(r) => <div>{r.name}</div>}
      />
    ));

    // 2 data rows + 2 skeleton rows in main desktop table tbody
    const tables = container.querySelectorAll('table');
    const mainTbody = tables[tables.length - 1]?.querySelector('tbody');
    expect(mainTbody?.querySelectorAll('tr').length).toBe(4);
  });

  it('supports uncontrolled client-side sorting, selection, expansion, and column toggle', async () => {
    const onSelectionChange = vi.fn();
    render(() => (
      <DataTable
        data={ROWS}
        columns={COLUMNS}
        searchable
        columnToggle
        selectable
        expandable
        onSelectionChange={onSelectionChange}
        renderExpandedRow={(r) => <div>Detail: {r.code}</div>}
        renderMobileCard={(r) => <div>{r.name}</div>}
      />
    ));

    // Select all
    const selectAll = screen.getByLabelText('Pilih semua baris');
    await fireEvent.click(selectAll);
    expect(onSelectionChange).toHaveBeenCalledWith(['1', '2'], ROWS);

    // Expand first row
    const expandBtns = screen.getAllByLabelText('Lihat detail baris');
    await fireEvent.click(at(expandBtns, 0));
    expect(screen.getByText('Detail: ORD-001')).toBeInTheDocument();

    // Sort by Total
    await fireEvent.click(screen.getByText('Total'));
    expect(screen.getByText('Total').closest('th')).toHaveAttribute('aria-sort', 'ascending');
  });

  it('renders error state with retry callback', async () => {
    const onRetry = vi.fn();
    render(() => (
      <DataTable
        data={[]}
        columns={COLUMNS}
        error="Koneksi terputus"
        onRetry={onRetry}
        renderMobileCard={(r) => <div>{r.name}</div>}
      />
    ));

    expect(screen.getByRole('alert')).toHaveTextContent('Koneksi terputus');
    await fireEvent.click(screen.getByRole('button', { name: 'Coba Lagi' }));
    expect(onRetry).toHaveBeenCalledTimes(1);
  });

  it('renders configurable page-size selector (10, 20, 50, 100 default) on the left and shows TableSkeleton while fetching next page', async () => {
    let resolveFetch: (() => void) | undefined;
    const onPageChange = vi.fn(
      () =>
        new Promise<void>((resolve) => {
          resolveFetch = resolve;
        })
    );
    const onPageSizeChange = vi.fn();

    render(() => (
      <DataTable
        data={ROWS}
        columns={COLUMNS}
        pagination={{
          page: 1,
          pageSize: 10,
          totalItems: 45,
          onPageChange,
          onPageSizeChange,
        }}
        renderMobileCard={(r) => <div>{r.name}</div>}
      />
    ));

    // Left-side page-size selector has default 10, 20, 50, 100
    const select = screen.getByLabelText('Jumlah data per halaman') as HTMLSelectElement;
    const optionValues = Array.from(select.options).map((o) => o.value);
    expect(optionValues).toEqual(['10', '20', '50', '100']);

    await fireEvent.change(select, { target: { value: '20' } });
    expect(onPageSizeChange).toHaveBeenCalledWith(20, 1);

    // Clicking "Selanjutnya" triggers async fetch and immediately shows TableSkeleton
    const nextBtn = screen.getByRole('button', { name: 'Selanjutnya' });
    await fireEvent.click(nextBtn);

    expect(onPageChange).toHaveBeenCalledWith(2, 10);
    expect(screen.getByLabelText('Memuat data tabel')).toHaveAttribute('aria-busy', 'true');
    expect(nextBtn).toBeDisabled();

    // Resolve fetch -> skeleton disappears, data renders again
    resolveFetch?.();
    await vi.waitFor(() => {
      expect(screen.queryByLabelText('Memuat data tabel')).not.toBeInTheDocument();
    });
  });

  it('supports custom pageSizeOptions', () => {
    render(() => (
      <DataTable
        data={ROWS}
        columns={COLUMNS}
        pagination={{
          page: 1,
          pageSize: 5,
          pageSizeOptions: [5, 15, 30],
          totalItems: 30,
        }}
        renderMobileCard={(r) => <div>{r.name}</div>}
      />
    ));

    const select = screen.getByLabelText('Jumlah data per halaman') as HTMLSelectElement;
    expect(Array.from(select.options).map((o) => o.value)).toEqual(['5', '15', '30']);
  });
});
