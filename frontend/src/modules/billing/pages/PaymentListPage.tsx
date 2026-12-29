import { Can } from '@/shared/components/guards/PermissionGuard';
import { createMemo, createSignal, Show } from 'solid-js';
import { useNavigate } from '@solidjs/router';
import { CheckCircle2, Clock, CreditCard, Eye, Plus, RefreshCw, RotateCcw, Wallet } from 'lucide-solid';
import {
  createBillingOrdersQuery,
  createPaymentsQuery,
  createVerifyPaymentMutation,
  type BillingOrderSummary,
  type PaymentMethod,
  type PaymentRecord,
  type PaymentStatus,
} from '@/shared/APIs';
import {
  AdaptiveCard,
  AdaptiveSheetModal,
  AppShell,
  Button,
  DataTable,
  EmptyState,
  Heading,
  ModalBody,
  ModalFooter,
  Select,
  StatusBadge,
  Tab,
  TabList,
  TabPanel,
  Tabs,
  Text,
  toast,
  type ColumnDef,
} from '@/shared/components';
import { useAuth } from '@/shared/hooks/useAuth';
import { useStandardPagination } from '@/shared/hooks/useStandardPagination';
import { FilterChipList, FilterSection, MobileFilterButton, MobileFilterSheet } from '@/shared/components/ui/filter';
import { formatRupiah } from '@/shared/utils/currency';
import { formatDateIndo, formatRelativeDeadline } from '@/shared/utils/date';
import { ProblemDetailsException } from '@/shared/APIs/types';

const METHOD_LABELS: Record<string, string> = {
  manual_transfer: 'Transfer Manual',
  bank_transfer: 'Transfer Bank',
  cash: 'Tunai',
  qris: 'QRIS',
};

export function PaymentListPage() {
  const navigate = useNavigate();
  const { isOwner } = useAuth();
  const [activeTab, setActiveTab] = createSignal<'transactions' | 'unpaid'>('transactions');

  // Tab 1: Transactions state
  const txPagination = useStandardPagination({ storageKey: 'sewerp:payments:tx:page-size' });
  const [txSearch, setTxSearch] = createSignal('');
  const [txStatusFilter, setTxStatusFilter] = createSignal<PaymentStatus | 'all'>('all');
  const [txMethodFilter, setTxMethodFilter] = createSignal<PaymentMethod | 'all'>('all');
  const [txDateFrom, setTxDateFrom] = createSignal('');
  const [txDateTo, setTxDateTo] = createSignal('');
  const [txHiddenColumns, setTxHiddenColumns] = createSignal<string[]>([]);
  const [verifyTarget, setVerifyTarget] = createSignal<PaymentRecord | null>(null);
  const [filterOpen, setFilterOpen] = createSignal(false);

  // Tab 2: Unpaid / Pending Orders state
  const orderPagination = useStandardPagination({ storageKey: 'sewerp:payments:orders:page-size' });
  const [orderSearch, setOrderSearch] = createSignal('');
  const [orderPayStatusFilter, setOrderPayStatusFilter] = createSignal<
    'all' | 'all_unpaid' | 'unpaid' | 'partial' | 'paid'
  >('all');
  const [orderStatusFilter, setOrderStatusFilter] = createSignal<string>('all');
  const [orderHiddenColumns, setOrderHiddenColumns] = createSignal<string[]>([]);

  const txParams = createMemo(() => ({
    page: txPagination.page(),
    per_page: txPagination.perPage(),
    search: txSearch().trim() || undefined,
    status: txStatusFilter(),
    method: txMethodFilter(),
    date_from: txDateFrom() || undefined,
    date_to: txDateTo() || undefined,
  }));

  const orderParams = createMemo(() => ({
    page: orderPagination.page(),
    per_page: orderPagination.perPage(),
    search: orderSearch().trim() || undefined,
    payment_status: orderPayStatusFilter(),
    order_status: orderStatusFilter(),
  }));

  const paymentsQuery = createPaymentsQuery(txParams);
  const unpaidOrdersQuery = createBillingOrdersQuery(orderParams);
  const verifyMutation = createVerifyPaymentMutation();

  const hasTxFilters = () =>
    Boolean(
      txSearch().trim() || txStatusFilter() !== 'all' || txMethodFilter() !== 'all' || txDateFrom() || txDateTo()
    );

  const resetTxFilters = () => {
    setTxSearch('');
    setTxStatusFilter('all');
    setTxMethodFilter('all');
    setTxDateFrom('');
    setTxDateTo('');
    txPagination.resetPage();
  };

  const hasOrderFilters = () =>
    Boolean(orderSearch().trim() || orderPayStatusFilter() !== 'all' || orderStatusFilter() !== 'all');

  const resetOrderFilters = () => {
    setOrderSearch('');
    setOrderPayStatusFilter('all');
    setOrderStatusFilter('all');
    orderPagination.resetPage();
  };

  const filterCount = () =>
    activeTab() === 'transactions'
      ? (txStatusFilter() !== 'all' ? 1 : 0) +
        (txMethodFilter() !== 'all' ? 1 : 0) +
        (txDateFrom() ? 1 : 0) +
        (txDateTo() ? 1 : 0)
      : (orderPayStatusFilter() !== 'all' ? 1 : 0) + (orderStatusFilter() !== 'all' ? 1 : 0);

  const filterChips = () => {
    const chips: { label: string; onRemove: () => void }[] = [];
    if (activeTab() === 'transactions') {
      if (txStatusFilter() !== 'all')
        chips.push({
          label: `Status: ${txStatusFilter()}`,
          onRemove: () => {
            setTxStatusFilter('all');
            txPagination.resetPage();
          },
        });
      if (txMethodFilter() !== 'all')
        chips.push({
          label: `Metode: ${txMethodFilter()}`,
          onRemove: () => {
            setTxMethodFilter('all');
            txPagination.resetPage();
          },
        });
      if (txDateFrom() || txDateTo())
        chips.push({
          label: `${txDateFrom() || '...'} s/d ${txDateTo() || '...'}`,
          onRemove: () => {
            setTxDateFrom('');
            setTxDateTo('');
            txPagination.resetPage();
          },
        });
    } else {
      if (orderPayStatusFilter() !== 'all')
        chips.push({
          label: `Status Bayar: ${orderPayStatusFilter()}`,
          onRemove: () => {
            setOrderPayStatusFilter('all');
            orderPagination.resetPage();
          },
        });
      if (orderStatusFilter() !== 'all')
        chips.push({
          label: `Status Pesanan: ${orderStatusFilter()}`,
          onRemove: () => {
            setOrderStatusFilter('all');
            orderPagination.resetPage();
          },
        });
    }
    return chips;
  };

  const handleConfirmVerify = async () => {
    const target = verifyTarget();
    if (!target) return;
    try {
      await verifyMutation.mutateAsync(target.id);
      toast.success('Pembayaran berhasil diverifikasi.');
      setVerifyTarget(null);
    } catch (err) {
      if (err instanceof ProblemDetailsException) {
        toast.fromProblemDetails(err.problem);
      } else {
        toast.error('Gagal memverifikasi pembayaran.');
      }
    }
  };

  const txColumns: ColumnDef<PaymentRecord>[] = [
    {
      key: 'payment_date',
      header: 'Tanggal',
      width: '130px',
      cell: (row) => <span class="text-sm text-[#435246] whitespace-nowrap">{formatDateIndo(row.payment_date)}</span>,
    },
    {
      key: 'customer_name',
      header: 'Pelanggan & Pesanan',
      cell: (row) => (
        <div class="min-w-0">
          <div class="font-semibold text-[#131B14] truncate">{row.customer_name || 'Pelanggan'}</div>
          <div class="text-xs text-[#5F6F62] truncate">
            <a
              href={`/orders/${row.order_id}`}
              onClick={(e) => {
                e.preventDefault();
                e.stopPropagation();
                navigate(`/orders/${row.order_id}`);
              }}
              class="text-matcha-700 hover:underline font-medium"
            >
              Pesanan #{row.order_number || row.order_id.slice(0, 8)}
            </a>
          </div>
        </div>
      ),
    },
    {
      key: 'amount',
      header: 'Nominal',
      numeric: true,
      cell: (row) => (
        <div class="text-right">
          <div class="font-mono font-bold tabular-nums text-emerald-700">{formatRupiah(row.amount)}</div>
          <Show when={(row.gateway_fee ?? 0) > 0}>
            <div class="text-[11px] text-[#5F6F62] font-mono">Fee {formatRupiah(row.gateway_fee!)}</div>
          </Show>
        </div>
      ),
    },
    {
      key: 'payment_method',
      header: 'Metode',
      cell: (row) => (
        <span class="text-xs font-semibold text-[#131B14]">
          {METHOD_LABELS[row.payment_method] ?? row.payment_method}
        </span>
      ),
    },
    {
      key: 'status',
      header: 'Status',
      cell: (row) => <StatusBadge domain="payment_record" status={row.status} />,
    },
    {
      key: 'actions',
      header: 'Aksi',
      align: 'right',
      cell: (row) => (
        <div class="inline-flex items-center justify-end gap-1.5" onClick={(e) => e.stopPropagation()}>
          <Button variant="outline" size="sm" onClick={() => navigate(`/payments/${row.id}`)}>
            Detail
          </Button>
          <Button variant="ghost" size="sm" onClick={() => window.open(`/orders/${row.order_id}/print/nota`, '_blank')}>
            Nota
          </Button>
          <Show when={isOwner() && row.status === 'recorded'}>
            <Can permission="billing.payment.verify">
              <Button
                variant="primary"
                size="sm"
                leftIcon={<CheckCircle2 class="w-3.5 h-3.5" />}
                onClick={() => setVerifyTarget(row)}
              >
                Verifikasi
              </Button>
            </Can>
          </Show>
        </div>
      ),
    },
  ];

  const orderColumns: ColumnDef<BillingOrderSummary>[] = [
    {
      key: 'customer_name_snapshot',
      header: 'Pelanggan & Pesanan',
      cell: (row) => (
        <div class="min-w-0">
          <div class="font-semibold text-[#131B14] truncate">{row.customer_name_snapshot}</div>
          <div class="text-xs text-[#5F6F62]">Pesanan #{row.order_number}</div>
        </div>
      ),
    },
    {
      key: 'deadline',
      header: 'Jatuh Tempo',
      cell: (row) => {
        const info = formatRelativeDeadline(row.deadline);
        return (
          <div>
            <div class="text-sm text-[#131B14]">{formatDateIndo(row.deadline)}</div>
            <div
              class={`text-xs font-medium inline-flex items-center gap-1 ${
                info.isOverdue ? 'text-rose-600' : info.isUrgent ? 'text-amber-600' : 'text-[#5F6F62]'
              }`}
            >
              <Clock class="w-3 h-3" />
              {info.label}
            </div>
          </div>
        );
      },
    },
    {
      key: 'total_amount',
      header: 'Total & Terbayar',
      numeric: true,
      cell: (row) => (
        <div class="text-right font-mono tabular-nums">
          <div class="text-sm font-semibold text-[#131B14]">{formatRupiah(row.total_amount)}</div>
          <div class="text-xs text-emerald-700">Masuk: {formatRupiah(row.paid_amount)}</div>
        </div>
      ),
    },
    {
      key: 'remaining',
      header: 'Sisa Kekurangan',
      numeric: true,
      cell: (row) => {
        const remaining = Math.max(0, row.total_amount - row.paid_amount);
        return <span class="font-mono font-bold tabular-nums text-rose-700">{formatRupiah(remaining)}</span>;
      },
    },
    {
      key: 'payment_status',
      header: 'Status Bayar',
      cell: (row) => <StatusBadge domain="payment" status={row.payment_status} />,
    },
    {
      key: 'actions',
      header: 'Aksi',
      align: 'right',
      cell: (row) => (
        <div class="inline-flex items-center justify-end gap-1.5" onClick={(e) => e.stopPropagation()}>
          <Button variant="outline" size="sm" onClick={() => navigate(`/payments/orders/${row.id}`)}>
            Detail
          </Button>
          <Show when={row.payment_status !== 'paid'}>
            <Button
              variant="primary"
              size="sm"
              leftIcon={<CreditCard class="w-3.5 h-3.5" />}
              onClick={() => navigate(`/orders/${row.id}/payment`)}
            >
              {row.paid_amount === 0 ? 'Bayar' : 'Lunasi'}
            </Button>
          </Show>
        </div>
      ),
    },
  ];

  return (
    <AppShell>
      <div class="w-full space-y-5 min-w-0">
        {/* Header */}
        <div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-3">
          <div class="min-w-0">
            <Heading level={1} class="flex items-center gap-2">
              <Wallet class="w-6 h-6 text-matcha-600 shrink-0" />
              <span>Keuangan &amp; Pembayaran</span>
            </Heading>
            <Text variant="caption" class="mt-0.5">
              Pantau riwayat transaksi masuk, verifikasi mutasi, dan lunasi tagihan pesanan yang belum lunas.
            </Text>
          </div>
          <Can permission="billing.payment.create">
            <Button
              variant="primary"
              size="md"
              leftIcon={<Plus class="w-4 h-4" />}
              onClick={() => navigate('/payments/pay')}
            >
              Bayar Tagihan
            </Button>
          </Can>
        </div>

        <Tabs value={activeTab()} onChange={(v) => setActiveTab(v as 'transactions' | 'unpaid')} variant="pill">
          <TabList>
            <Tab value="transactions">Riwayat Transaksi</Tab>
            <Tab value="unpaid">Tagihan &amp; Pesanan</Tab>
          </TabList>

          <TabPanel value="transactions">
            <DataTable
              data={paymentsQuery.data?.data ?? []}
              columns={txColumns}
              loading={paymentsQuery.isPending}
              error={paymentsQuery.error}
              onRetry={() => void paymentsQuery.refetch()}
              searchable
              searchValue={txSearch()}
              onSearchChange={(q) => {
                setTxSearch(q);
                txPagination.resetPage();
              }}
              searchPlaceholder="Cari nama pelanggan atau no. pesanan..."
              columnToggle
              hiddenColumns={txHiddenColumns()}
              onHiddenColumnsChange={setTxHiddenColumns}
              onRowClick={(row) => navigate(`/payments/${row.id}`)}
              pagination={txPagination.tableProps(paymentsQuery.data?.meta)}
              mobileToolbar={
                <div class="space-y-2">
                  <MobileFilterButton count={filterCount()} onClick={() => setFilterOpen(true)} />
                  <FilterChipList
                    chips={filterChips()}
                    onClearAll={() => {
                      resetTxFilters();
                    }}
                  />
                </div>
              }
              toolbar={
                <div class="hidden md:flex flex-wrap items-center gap-2">
                  <Select
                    aria-label="Filter Status Verifikasi"
                    value={txStatusFilter()}
                    onChange={(e) => {
                      setTxStatusFilter(e.currentTarget.value as PaymentStatus | 'all');
                      txPagination.resetPage();
                    }}
                    options={[
                      { value: 'all', label: 'Semua Status' },
                      { value: 'recorded', label: 'Menunggu (Tercatat)' },
                      { value: 'verified', label: 'Terverifikasi' },
                      { value: 'voided', label: 'Dibatalkan' },
                    ]}
                    class="w-40"
                  />
                  <Select
                    aria-label="Filter Metode Pembayaran"
                    value={txMethodFilter()}
                    onChange={(e) => {
                      setTxMethodFilter(e.currentTarget.value as PaymentMethod | 'all');
                      txPagination.resetPage();
                    }}
                    options={[
                      { value: 'all', label: 'Semua Metode' },
                      { value: 'manual_transfer', label: 'Transfer Manual' },
                      { value: 'cash', label: 'Tunai' },
                      { value: 'qris', label: 'QRIS' },
                    ]}
                    class="w-40"
                  />
                  <input
                    type="date"
                    aria-label="Dari Tanggal"
                    value={txDateFrom()}
                    max={txDateTo() || undefined}
                    onInput={(e) => {
                      setTxDateFrom(e.currentTarget.value);
                      txPagination.resetPage();
                    }}
                    class="h-10 px-2.5 rounded-xl border border-matcha-200 bg-white/90 text-xs text-slate-800"
                  />
                  <input
                    type="date"
                    aria-label="Sampai Tanggal"
                    value={txDateTo()}
                    min={txDateFrom() || undefined}
                    onInput={(e) => {
                      setTxDateTo(e.currentTarget.value);
                      txPagination.resetPage();
                    }}
                    class="h-10 px-2.5 rounded-xl border border-matcha-200 bg-white/90 text-xs text-slate-800"
                  />
                  <Show when={hasTxFilters()}>
                    <Button
                      variant="ghost"
                      size="sm"
                      leftIcon={<RotateCcw class="w-3.5 h-3.5" />}
                      onClick={resetTxFilters}
                    >
                      Reset
                    </Button>
                  </Show>
                </div>
              }
              empty={
                <EmptyState
                  icon={<Wallet class="w-6 h-6" />}
                  title="Belum Ada Transaksi Pembayaran"
                  description="Belum ada transaksi pembayaran yang sesuai dengan filter ini."
                  actionLabel="Bayar Tagihan"
                  onAction={() => navigate('/payments/pay')}
                />
              }
              renderMobileCard={(row) => (
                <AdaptiveCard
                  interactive
                  onClick={() => navigate(`/payments/${row.id}`)}
                  header={
                    <div class="flex items-start justify-between gap-2 w-full">
                      <div class="min-w-0">
                        <div class="font-semibold text-sm text-[#131B14] truncate">
                          {row.customer_name || 'Pelanggan'}
                        </div>
                        <div class="text-xs text-[#5F6F62]">
                          Pesanan #{row.order_number || row.order_id.slice(0, 8)} &bull;{' '}
                          {formatDateIndo(row.payment_date)}
                        </div>
                      </div>
                      <StatusBadge domain="payment_record" status={row.status} />
                    </div>
                  }
                >
                  <div class="flex items-center justify-between">
                    <span class="text-xs text-[#5F6F62]">
                      {METHOD_LABELS[row.payment_method] ?? row.payment_method}
                    </span>
                    <span class="font-mono font-bold text-emerald-700">{formatRupiah(row.amount)}</span>
                  </div>
                  <Show when={isOwner() && row.status === 'recorded'}>
                    <div class="mt-3 flex justify-end" onClick={(e) => e.stopPropagation()}>
                      <Can permission="billing.payment.verify">
                        <Button
                          variant="primary"
                          size="sm"
                          leftIcon={<CheckCircle2 class="w-3.5 h-3.5" />}
                          onClick={() => setVerifyTarget(row)}
                        >
                          Verifikasi
                        </Button>
                      </Can>
                    </div>
                  </Show>
                </AdaptiveCard>
              )}
            />
          </TabPanel>

          <TabPanel value="unpaid">
            <DataTable
              data={unpaidOrdersQuery.data?.data ?? []}
              columns={orderColumns}
              loading={unpaidOrdersQuery.isPending}
              error={unpaidOrdersQuery.error}
              onRetry={() => void unpaidOrdersQuery.refetch()}
              searchable
              searchValue={orderSearch()}
              onSearchChange={(q) => {
                setOrderSearch(q);
                orderPagination.resetPage();
              }}
              searchPlaceholder="Cari nama pelanggan atau no. pesanan..."
              columnToggle
              hiddenColumns={orderHiddenColumns()}
              onHiddenColumnsChange={setOrderHiddenColumns}
              onRowClick={(row) => navigate(`/payments/orders/${row.id}`)}
              pagination={orderPagination.tableProps(unpaidOrdersQuery.data?.meta)}
              mobileToolbar={
                <div class="space-y-2">
                  <MobileFilterButton count={filterCount()} onClick={() => setFilterOpen(true)} />
                  <FilterChipList
                    chips={filterChips()}
                    onClearAll={() => {
                      resetOrderFilters();
                    }}
                  />
                </div>
              }
              toolbar={
                <div class="hidden md:flex flex-wrap items-center gap-2">
                  <Select
                    aria-label="Filter Status Pembayaran"
                    value={orderPayStatusFilter()}
                    onChange={(e) => {
                      setOrderPayStatusFilter(
                        e.currentTarget.value as 'all' | 'all_unpaid' | 'unpaid' | 'partial' | 'paid'
                      );
                      orderPagination.resetPage();
                    }}
                    options={[
                      { value: 'all', label: 'Semua Status Bayar' },
                      { value: 'all_unpaid', label: 'Belum Lunas & Sebagian' },
                      { value: 'unpaid', label: 'Belum Bayar' },
                      { value: 'partial', label: 'Kurang Bayar / DP Sebagian' },
                      { value: 'paid', label: 'Lunas' },
                    ]}
                    class="w-52"
                  />
                  <Select
                    aria-label="Filter Status Pesanan"
                    value={orderStatusFilter()}
                    onChange={(e) => {
                      setOrderStatusFilter(e.currentTarget.value);
                      orderPagination.resetPage();
                    }}
                    options={[
                      { value: 'all', label: 'Semua Status Pesanan' },
                      { value: 'waiting-payment', label: 'Menunggu Pembayaran' },
                      { value: 'process', label: 'Diproses' },
                      { value: 'shipment', label: 'Pengiriman' },
                      { value: 'completed', label: 'Selesai' },
                      { value: 'confirmed', label: 'Menunggu DP' },
                    ]}
                    class="w-44"
                  />
                  <Show when={hasOrderFilters()}>
                    <Button
                      variant="ghost"
                      size="sm"
                      leftIcon={<RotateCcw class="w-3.5 h-3.5" />}
                      onClick={resetOrderFilters}
                    >
                      Reset
                    </Button>
                  </Show>
                </div>
              }
              empty={
                <EmptyState
                  icon={<CheckCircle2 class="w-6 h-6" />}
                  title="Semua Tagihan Sudah Lunas"
                  description="Tidak ada pesanan yang memiliki sisa tagihan atau menunggu DP."
                />
              }
              renderMobileCard={(row) => {
                const remaining = Math.max(0, row.total_amount - row.paid_amount);
                return (
                  <AdaptiveCard
                    interactive
                    onClick={() => navigate(`/payments/orders/${row.id}`)}
                    header={
                      <div class="flex items-start justify-between gap-2 w-full">
                        <div class="min-w-0">
                          <div class="font-semibold text-sm text-[#131B14] truncate">{row.customer_name_snapshot}</div>
                          <div class="text-xs text-[#5F6F62]">Pesanan #{row.order_number}</div>
                        </div>
                        <StatusBadge domain="payment" status={row.payment_status} />
                      </div>
                    }
                  >
                    <div class="grid grid-cols-2 gap-2 text-xs">
                      <div>
                        <span class="text-[#5F6F62] block">Total Tagihan</span>
                        <span class="font-mono font-semibold text-[#131B14]">{formatRupiah(row.total_amount)}</span>
                      </div>
                      <div>
                        <span class="text-[#5F6F62] block">Sisa Kekurangan</span>
                        <span class="font-mono font-bold text-rose-700">{formatRupiah(remaining)}</span>
                      </div>
                    </div>
                    <div class="mt-3 flex justify-end gap-1.5" onClick={(e) => e.stopPropagation()}>
                      <Button
                        variant="outline"
                        size="sm"
                        iconOnlyOnMobile
                        aria-label={`Lihat detail pembayaran ${row.customer_name_snapshot}`}
                        leftIcon={<Eye class="w-3.5 h-3.5" />}
                        onClick={() => navigate(`/payments/orders/${row.id}`)}
                      >
                        Detail
                      </Button>
                      <Show when={row.payment_status !== 'paid'}>
                        <Button
                          variant="primary"
                          size="sm"
                          class="flex-1 min-w-[96px]"
                          leftIcon={<CreditCard class="w-3.5 h-3.5" />}
                          onClick={() => navigate(`/orders/${row.id}/payment`)}
                        >
                          {row.paid_amount === 0 ? 'Bayar' : 'Lunasi'}
                        </Button>
                      </Show>
                    </div>
                  </AdaptiveCard>
                );
              }}
            />
          </TabPanel>
        </Tabs>
      </div>

      <MobileFilterSheet
        isOpen={filterOpen()}
        onClose={() => setFilterOpen(false)}
        activeCount={filterCount()}
        onReset={() => {
          if (activeTab() === 'transactions') resetTxFilters();
          else resetOrderFilters();
        }}
      >
        <Show when={activeTab() === 'transactions'}>
          <FilterSection title="Status Verifikasi">
            <Select
              aria-label="Filter Status Verifikasi"
              value={txStatusFilter()}
              onChange={(e) => {
                setTxStatusFilter(e.currentTarget.value as PaymentStatus | 'all');
                txPagination.resetPage();
              }}
              options={[
                { value: 'all', label: 'Semua Status' },
                { value: 'recorded', label: 'Menunggu (Tercatat)' },
                { value: 'verified', label: 'Terverifikasi' },
                { value: 'voided', label: 'Dibatalkan' },
              ]}
            />
          </FilterSection>
          <FilterSection title="Metode Pembayaran">
            <Select
              aria-label="Filter Metode Pembayaran"
              value={txMethodFilter()}
              onChange={(e) => {
                setTxMethodFilter(e.currentTarget.value as PaymentMethod | 'all');
                txPagination.resetPage();
              }}
              options={[
                { value: 'all', label: 'Semua Metode' },
                { value: 'manual_transfer', label: 'Transfer Manual' },
                { value: 'cash', label: 'Tunai' },
                { value: 'qris', label: 'QRIS' },
              ]}
            />
          </FilterSection>
          <FilterSection title="Tanggal">
            <div class="grid grid-cols-2 gap-2">
              <input
                type="date"
                value={txDateFrom()}
                max={txDateTo() || undefined}
                onInput={(e) => {
                  setTxDateFrom(e.currentTarget.value);
                  txPagination.resetPage();
                }}
                class="h-10 px-2.5 rounded-xl border border-slate-200 bg-white text-sm"
              />
              <input
                type="date"
                value={txDateTo()}
                min={txDateFrom() || undefined}
                onInput={(e) => {
                  setTxDateTo(e.currentTarget.value);
                  txPagination.resetPage();
                }}
                class="h-10 px-2.5 rounded-xl border border-slate-200 bg-white text-sm"
              />
            </div>
          </FilterSection>
        </Show>
        <Show when={activeTab() !== 'transactions'}>
          <FilterSection title="Status Bayar">
            <Select
              aria-label="Filter Status Pembayaran"
              value={orderPayStatusFilter()}
              onChange={(e) => {
                setOrderPayStatusFilter(e.currentTarget.value as 'all' | 'all_unpaid' | 'unpaid' | 'partial' | 'paid');
                orderPagination.resetPage();
              }}
              options={[
                { value: 'all', label: 'Semua Status Bayar' },
                { value: 'all_unpaid', label: 'Belum Lunas & Sebagian' },
                { value: 'unpaid', label: 'Belum Bayar' },
                { value: 'partial', label: 'Kurang Bayar / DP Sebagian' },
                { value: 'paid', label: 'Lunas' },
              ]}
            />
          </FilterSection>
          <FilterSection title="Status Pesanan">
            <Select
              aria-label="Filter Status Pesanan"
              value={orderStatusFilter()}
              onChange={(e) => {
                setOrderStatusFilter(e.currentTarget.value);
                orderPagination.resetPage();
              }}
              options={[
                { value: 'all', label: 'Semua Status Pesanan' },
                { value: 'waiting-payment', label: 'Menunggu Pembayaran' },
                { value: 'process', label: 'Diproses' },
                { value: 'shipment', label: 'Pengiriman' },
                { value: 'completed', label: 'Selesai' },
                { value: 'confirmed', label: 'Menunggu DP' },
              ]}
            />
          </FilterSection>
        </Show>
      </MobileFilterSheet>

      {/* Confirm Verify Modal */}
      <AdaptiveSheetModal
        isOpen={Boolean(verifyTarget())}
        onClose={() => setVerifyTarget(null)}
        title="Verifikasi Pembayaran"
        size="sm"
      >
        <ModalBody>
          <Text variant="body">
            Verifikasi mutasi pembayaran sebesar{' '}
            <strong class="font-mono">{formatRupiah(verifyTarget()?.amount ?? 0)}</strong> untuk Order{' '}
            <strong>#{verifyTarget()?.order_number || verifyTarget()?.order_id}</strong>?
          </Text>
        </ModalBody>
        <ModalFooter>
          <Button variant="outline" onClick={() => setVerifyTarget(null)}>
            Batal
          </Button>
          <Button variant="primary" loading={verifyMutation.isPending} onClick={() => void handleConfirmVerify()}>
            Ya, Verifikasi
          </Button>
        </ModalFooter>
      </AdaptiveSheetModal>
    </AppShell>
  );
}
