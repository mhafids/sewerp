import { Can } from '@/shared/components/guards/PermissionGuard';
import { createMemo, createSignal, For, Show } from 'solid-js';
import { Download, FileSpreadsheet, Filter, RefreshCw, RotateCcw } from 'lucide-solid';
import {
  createReportPreviewQuery,
  downloadReportXlsx,
  type ReportFilterParams,
  type ReportType,
} from '@/shared/APIs';
import {
  AdaptiveCard,
  AppShell,
  Button,
  DataTable,
  Heading,
  Select,
  Tab,
  TabList,
  Tabs,
  Text,
  toast,
  type ColumnDef,
} from '@/shared/components';
import { useStandardPagination } from '@/shared/hooks/useStandardPagination';
import { formatRupiah } from '@/shared/utils/currency';

const REPORT_TYPES: { value: ReportType; label: string }[] = [
  { value: 'finance', label: 'Keuangan & Laba' },
  { value: 'orders', label: 'Pesanan' },
  { value: 'payments', label: 'Pembayaran' },
  { value: 'customers', label: 'Pelanggan' },
  { value: 'shipments', label: 'Pengiriman' },
];

export function ReportingPage() {
  const [reportType, setReportType] = createSignal<ReportType>('finance');
  const [dateFrom, setDateFrom] = createSignal('');
  const [dateTo, setDateTo] = createSignal('');
  const [statusFilter, setStatusFilter] = createSignal('all');
  const [paymentStatusFilter, setPaymentStatusFilter] = createSignal('all');
  const [methodFilter, setMethodFilter] = createSignal('all');
  const [search, setSearch] = createSignal('');
  const [marginPercent, setMarginPercent] = createSignal(30);
  const [downloading, setDownloading] = createSignal(false);

  const pagination = useStandardPagination({ storageKey: 'sewerp:reporting:page-size' });

  const filterParams = createMemo<ReportFilterParams>(() => ({
    type: reportType(),
    date_from: dateFrom() || undefined,
    date_to: dateTo() || undefined,
    status: statusFilter(),
    payment_status: paymentStatusFilter(),
    method: methodFilter(),
    search: search().trim() || undefined,
    margin_percent: marginPercent(),
    page: pagination.page(),
    per_page: pagination.perPage(),
  }));

  const previewQuery = createReportPreviewQuery(filterParams);

  const applyPreset = (preset: 'today' | 'week' | 'month' | 'year' | 'all') => {
    const now = new Date();
    const to = now.toISOString().slice(0, 10);
    if (preset === 'all') {
      setDateFrom('');
      setDateTo('');
    } else if (preset === 'today') {
      setDateFrom(to);
      setDateTo(to);
    } else if (preset === 'week') {
      const d = new Date(now);
      d.setDate(d.getDate() - 7);
      setDateFrom(d.toISOString().slice(0, 10));
      setDateTo(to);
    } else if (preset === 'month') {
      const from = new Date(now.getFullYear(), now.getMonth(), 1).toISOString().slice(0, 10);
      setDateFrom(from);
      setDateTo(to);
    } else if (preset === 'year') {
      setDateFrom(`${now.getFullYear()}-01-01`);
      setDateTo(to);
    }
    pagination.resetPage();
  };

  const resetFilters = () => {
    setDateFrom('');
    setDateTo('');
    setStatusFilter('all');
    setPaymentStatusFilter('all');
    setMethodFilter('all');
    setSearch('');
    pagination.resetPage();
  };

  const handleDownloadXlsx = async () => {
    setDownloading(true);
    try {
      await downloadReportXlsx(filterParams());
      toast.success('File laporan .xlsx berhasil diunduh.');
    } catch (err) {
      toast.error(err instanceof Error ? err.message : 'Gagal mengunduh file .xlsx.');
    } finally {
      setDownloading(false);
    }
  };

  const tableColumns = createMemo<ColumnDef<Record<string, unknown>>[]>(() => {
    const cols = previewQuery.data?.columns ?? [];
    return cols.map((col) => ({
      key: col.key,
      header: col.header,
      numeric: col.format === 'currency' || col.format === 'number',
      cell: (row: Record<string, unknown>) => {
        const val = row[col.key];
        if (col.format === 'currency') {
          return (
            <span class="font-mono font-semibold tabular-nums text-[#131B14]">
              {formatRupiah(Number(val ?? 0))}
            </span>
          );
        }
        if (col.format === 'number') {
          return <span class="font-mono tabular-nums">{Number(val ?? 0)}</span>;
        }
        return <span class="text-sm text-[#131B14]">{String(val ?? '-')}</span>;
      },
    }));
  });

  const summaryEntries = createMemo(() => {
    const s = previewQuery.data?.summary ?? {};
    return Object.entries(s).map(([key, val]) => ({
      key,
      label: key.replace(/_/g, ' ').toUpperCase(),
      value:
        typeof val === 'number' &&
        (key.includes('omset') ||
          key.includes('paid') ||
          key.includes('fee') ||
          key.includes('profit') ||
          key.includes('amount') ||
          key.includes('net') ||
          key.includes('cost') ||
          key.includes('receivables') ||
          key.includes('spend'))
          ? formatRupiah(val)
          : String(val),
    }));
  });

  return (
    <AppShell>
      <div class="w-full space-y-5 min-w-0">
        {/* Header */}
        <div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-3">
          <div class="min-w-0">
            <Heading level={1} class="flex items-center gap-2">
              <FileSpreadsheet class="w-6 h-6 text-matcha-600 shrink-0" />
              <span>Reporting &amp; Export XLSX</span>
            </Heading>
            <Text variant="caption" class="mt-0.5">
              Buat laporan lengkap keuangan, pesanan, pembayaran, pelanggan, dan pengiriman dengan filter lalu unduh format .xlsx.
            </Text>
          </div>
          <Can permission="reporting.export">
            <Button
              variant="primary"
              size="md"
              leftIcon={<Download class="w-4 h-4" />}
              disabled={downloading()}
              onClick={() => void handleDownloadXlsx()}
            >
              {downloading() ? 'Menyiapkan XLSX...' : 'Download XLSX'}
            </Button>
          </Can>
        </div>

        {/* Report Type Selector */}
        <Tabs
          value={reportType()}
          onChange={(v) => {
            setReportType(v as ReportType);
            setStatusFilter('all');
            setPaymentStatusFilter('all');
            setMethodFilter('all');
            pagination.resetPage();
          }}
          variant="pill"
        >
          <TabList>
            <For each={REPORT_TYPES}>
              {(rt) => <Tab value={rt.value}>{rt.label}</Tab>}
            </For>
          </TabList>
        </Tabs>

        {/* Filter Card */}
        <AdaptiveCard>
          <div class="space-y-3">
            <div class="flex flex-wrap items-center justify-between gap-2">
              <div class="flex items-center gap-1.5 text-xs font-semibold text-[#5F6F62]">
                <Filter class="w-3.5 h-3.5" />
                <span>Filter Laporan</span>
              </div>
              <div class="flex flex-wrap items-center gap-1.5">
                <Button variant="ghost" size="sm" onClick={() => applyPreset('today')}>
                  Hari Ini
                </Button>
                <Button variant="ghost" size="sm" onClick={() => applyPreset('week')}>
                  7 Hari
                </Button>
                <Button variant="ghost" size="sm" onClick={() => applyPreset('month')}>
                  Bulan Ini
                </Button>
                <Button variant="ghost" size="sm" onClick={() => applyPreset('year')}>
                  Tahun Ini
                </Button>
                <Button variant="ghost" size="sm" onClick={() => applyPreset('all')}>
                  Semua
                </Button>
              </div>
            </div>

            <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-5 gap-3">
              <div>
                <label class="block text-xs text-[#5F6F62] mb-1">Dari Tanggal</label>
                <input
                  type="date"
                  value={dateFrom()}
                  onInput={(e) => {
                    setDateFrom(e.currentTarget.value);
                    pagination.resetPage();
                  }}
                  class="w-full h-9 px-2.5 text-xs rounded-xl border border-[#DCE5DD] bg-white text-[#131B14]"
                />
              </div>

              <div>
                <label class="block text-xs text-[#5F6F62] mb-1">Sampai Tanggal</label>
                <input
                  type="date"
                  value={dateTo()}
                  onInput={(e) => {
                    setDateTo(e.currentTarget.value);
                    pagination.resetPage();
                  }}
                  class="w-full h-9 px-2.5 text-xs rounded-xl border border-[#DCE5DD] bg-white text-[#131B14]"
                />
              </div>

              <Show when={reportType() === 'orders' || reportType() === 'finance'}>
                <div>
                  <label class="block text-xs text-[#5F6F62] mb-1">Status Pembayaran</label>
                  <Select
                    value={paymentStatusFilter()}
                    onChange={(e) => {
                      setPaymentStatusFilter(e.currentTarget.value);
                      pagination.resetPage();
                    }}
                    options={[
                      { value: 'all', label: 'Semua' },
                      { value: 'paid', label: 'Lunas (Paid)' },
                      { value: 'partial', label: 'Sebagian (DP)' },
                      { value: 'unpaid', label: 'Belum Bayar' },
                    ]}
                  />
                </div>
              </Show>

              <Show when={reportType() === 'orders'}>
                <div>
                  <label class="block text-xs text-[#5F6F62] mb-1">Status Order</label>
                  <Select
                    value={statusFilter()}
                    onChange={(e) => {
                      setStatusFilter(e.currentTarget.value);
                      pagination.resetPage();
                    }}
                    options={[
                      { value: 'all', label: 'Semua' },
                      { value: 'draft', label: 'Draft' },
                      { value: 'waiting-payment', label: 'Menunggu Bayar' },
                      { value: 'process', label: 'Proses' },
                      { value: 'shipment', label: 'Pengiriman' },
                      { value: 'completed', label: 'Selesai' },
                    ]}
                  />
                </div>
              </Show>

              <Show when={reportType() === 'payments'}>
                <div>
                  <label class="block text-xs text-[#5F6F62] mb-1">Metode</label>
                  <Select
                    value={methodFilter()}
                    onChange={(e) => {
                      setMethodFilter(e.currentTarget.value);
                      pagination.resetPage();
                    }}
                    options={[
                      { value: 'all', label: 'Semua Metode' },
                      { value: 'cash', label: 'Tunai (Cash)' },
                      { value: 'manual_transfer', label: 'Manual Transfer' },
                      { value: 'bank_transfer', label: 'Transfer Bank' },
                      { value: 'qris', label: 'QRIS' },
                    ]}
                  />
                </div>
                <div>
                  <label class="block text-xs text-[#5F6F62] mb-1">Status Verifikasi</label>
                  <Select
                    value={statusFilter()}
                    onChange={(e) => {
                      setStatusFilter(e.currentTarget.value);
                      pagination.resetPage();
                    }}
                    options={[
                      { value: 'all', label: 'Semua' },
                      { value: 'verified', label: 'Terverifikasi' },
                      { value: 'recorded', label: 'Pending' },
                      { value: 'voided', label: 'Dibatalkan' },
                    ]}
                  />
                </div>
              </Show>

              <Show when={reportType() === 'finance'}>
                <div>
                  <label class="block text-xs text-[#5F6F62] mb-1">Estimasi Margin (%)</label>
                  <input
                    type="number"
                    min={5}
                    max={80}
                    value={marginPercent()}
                    onInput={(e) => {
                      const v = Number(e.currentTarget.value);
                      if (v >= 5 && v <= 80) setMarginPercent(v);
                    }}
                    class="w-full h-9 px-2.5 text-xs font-mono rounded-xl border border-[#DCE5DD] bg-white text-[#131B14]"
                  />
                </div>
              </Show>

              <Show when={reportType() === 'shipments'}>
                <div>
                  <label class="block text-xs text-[#5F6F62] mb-1">Status Pengiriman</label>
                  <Select
                    value={statusFilter()}
                    onChange={(e) => {
                      setStatusFilter(e.currentTarget.value);
                      pagination.resetPage();
                    }}
                    options={[
                      { value: 'all', label: 'Semua' },
                      { value: 'pending_pickup', label: 'Pending Pickup' },
                      { value: 'in_transit', label: 'In Transit' },
                      { value: 'out_for_delivery', label: 'Out for Delivery' },
                      { value: 'delivered', label: 'Delivered' },
                    ]}
                  />
                </div>
              </Show>

              <div class="flex items-end gap-2">
                <Button
                  variant="outline"
                  size="sm"
                  leftIcon={<RotateCcw class="w-3.5 h-3.5" />}
                  onClick={resetFilters}
                >
                  Reset
                </Button>
                <Button
                  variant="ghost"
                  size="sm"
                  leftIcon={
                    <RefreshCw
                      class={`w-3.5 h-3.5 ${previewQuery.isFetching ? 'animate-spin' : ''}`}
                    />
                  }
                  onClick={() => void previewQuery.refetch()}
                >
                  Muat
                </Button>
              </div>
            </div>
          </div>
        </AdaptiveCard>

        {/* Summary Strip */}
        <Show when={summaryEntries().length > 0}>
          <div class="grid grid-cols-2 sm:grid-cols-4 lg:grid-cols-6 gap-3">
            <For each={summaryEntries()}>
              {(item) => (
                <AdaptiveCard>
                  <div class="text-[11px] font-semibold text-[#5F6F62] truncate">{item.label}</div>
                  <div class="text-base font-bold font-mono text-[#131B14] mt-1 truncate">
                    {item.value}
                  </div>
                </AdaptiveCard>
              )}
            </For>
          </div>
        </Show>

        {/* Preview DataTable */}
        <DataTable<Record<string, unknown>>
          data={previewQuery.data?.rows ?? []}
          columns={tableColumns()}
          loading={previewQuery.isPending && !previewQuery.isError}
          error={previewQuery.error}
          onRetry={() => void previewQuery.refetch()}
          searchable
          searchValue={search()}
          onSearchChange={(q) => {
            setSearch(q);
            pagination.resetPage();
          }}
          searchPlaceholder="Cari data laporan..."
          pagination={pagination.tableProps(previewQuery.data?.meta)}
          emptyTitle="Tidak ada data laporan"
          emptyDescription="Ubah filter tanggal atau kata kunci untuk melihat data laporan."
        />
      </div>
    </AppShell>
  );
}
