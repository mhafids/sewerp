import { Can } from '@/shared/components/guards/PermissionGuard';
import { createMemo, createSignal, Show } from 'solid-js';
import { useNavigate } from '@solidjs/router';
import {
  Archive,
  ArchiveRestore,
  ArrowRightCircle,
  Edit3,
  Package,
  Plus,
  RefreshCw,
  RotateCcw,
  Trash2,
} from 'lucide-solid';
import {
  createArchiveOrderMutation,
  createAvailableOrderCustomersQuery,
  createDeleteOrderMutation,
  createOrdersQuery,
  createProcessOrderMutation,
  type OrderRecord,
  type OrderWorkflowStatus,
} from '@/shared/APIs';
import { generateIdempotencyKey } from '@/shared/APIs/client';
import { ProblemDetailsException } from '@/shared/APIs/types';
import { useStandardPagination } from '@/shared/hooks/useStandardPagination';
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
  MonoCode,
  SearchableMultiSelect,
  Select,
  StatusBadge,
  Text,
  toast,
  type ColumnDef,
} from '@/shared/components';
import { formatRupiah } from '@/shared/utils/currency';
import { formatDateIndo } from '@/shared/utils/date';
import { FilterChipList, FilterSection, MobileFilterButton, MobileFilterSheet } from '@/shared/components/ui/filter';

export function OrderListPage() {
  const navigate = useNavigate();

  const pagination = useStandardPagination({ storageKey: 'sewerp:orders:page-size' });
  const { page, setPage, perPage } = pagination;
  const [sortBy, setSortBy] = createSignal<'created_at' | 'name' | 'customer_name' | 'grand_total' | 'status'>(
    'created_at'
  );
  const [sortDir, setSortDir] = createSignal<'asc' | 'desc'>('desc');
  const [search, setSearch] = createSignal('');
  const [selectedCustomerIds, setSelectedCustomerIds] = createSignal<string[]>([]);
  const [statusFilter, setStatusFilter] = createSignal<OrderWorkflowStatus | 'all'>('all');
  const [archivedFilter, setArchivedFilter] = createSignal<'active' | 'archived' | 'all'>('active');
  const [priceListFilter, setPriceListFilter] = createSignal<'all' | 'yes' | 'no'>('all');
  const [hiddenColumns, setHiddenColumns] = createSignal<string[]>([]);
  const [filterOpen, setFilterOpen] = createSignal(false);

  const [archiveTarget, setArchiveTarget] = createSignal<OrderRecord | null>(null);
  const [deleteTarget, setDeleteTarget] = createSignal<OrderRecord | null>(null);
  const [processTarget, setProcessTarget] = createSignal<OrderRecord | null>(null);

  const queryParams = createMemo(() => ({
    page: page(),
    per_page: perPage(),
    search: search() || undefined,
    customer_ids: selectedCustomerIds().length > 0 ? selectedCustomerIds() : undefined,
    status: statusFilter(),
    archived: archivedFilter(),
    has_price_list: priceListFilter(),
    sort_by: sortBy(),
    sort_dir: sortDir(),
  }));

  const ordersQuery = createOrdersQuery(queryParams);
  const availableCustomersQuery = createAvailableOrderCustomersQuery();
  const archiveMutation = createArchiveOrderMutation();
  const deleteMutation = createDeleteOrderMutation();
  const processMutation = createProcessOrderMutation();

  const customerFilterOptions = createMemo(() =>
    (availableCustomersQuery.data ?? []).map((c) => ({
      value: c.id,
      label: c.name,
    }))
  );

  const isFieldVisible = (key: string) => !hiddenColumns().includes(key);

  const hasActiveFilters = () =>
    Boolean(
      search().trim() ||
      selectedCustomerIds().length > 0 ||
      statusFilter() !== 'all' ||
      archivedFilter() !== 'active' ||
      priceListFilter() !== 'all'
    );

  const resetFilters = () => {
    setSearch('');
    setSelectedCustomerIds([]);
    setStatusFilter('all');
    setArchivedFilter('active');
    setPriceListFilter('all');
    setPage(1);
  };

  const filterCount = () =>
    (selectedCustomerIds().length > 0 ? 1 : 0) +
    (statusFilter() !== 'all' ? 1 : 0) +
    (archivedFilter() !== 'active' ? 1 : 0) +
    (priceListFilter() !== 'all' ? 1 : 0);

  const filterChips = () => {
    const chips: { label: string; onRemove: () => void }[] = [];
    if (selectedCustomerIds().length > 0) {
      chips.push({
        label: `Pelanggan (${selectedCustomerIds().length})`,
        onRemove: () => {
          setSelectedCustomerIds([]);
          setPage(1);
        },
      });
    }
    if (statusFilter() !== 'all') {
      const label =
        {
          draft: 'Draf',
          'waiting-payment': 'Menunggu Pembayaran',
          process: 'Diproses',
          shipment: 'Pengiriman',
          completed: 'Selesai',
        }[statusFilter() as string] ?? statusFilter();
      chips.push({
        label: `Status: ${label}`,
        onRemove: () => {
          setStatusFilter('all');
          setPage(1);
        },
      });
    }
    if (archivedFilter() !== 'active') {
      chips.push({
        label: archivedFilter() === 'archived' ? 'Diarsipkan' : 'Semua Data',
        onRemove: () => {
          setArchivedFilter('active');
          setPage(1);
        },
      });
    }
    if (priceListFilter() !== 'all') {
      chips.push({
        label: priceListFilter() === 'yes' ? 'Pakai Daftar Harga' : 'Tanpa Daftar Harga',
        onRemove: () => {
          setPriceListFilter('all');
          setPage(1);
        },
      });
    }
    return chips;
  };

  const handleConfirmArchive = async () => {
    const target = archiveTarget();
    if (!target) return;
    const willArchive = !target.is_archived;
    try {
      await archiveMutation.mutateAsync({ id: target.id, archived: willArchive });
      toast.success(
        willArchive ? `Pesanan "${target.name}" berhasil diarsipkan.` : `Pesanan "${target.name}" berhasil dipulihkan.`
      );
      setArchiveTarget(null);
    } catch (err) {
      if (err instanceof ProblemDetailsException) toast.fromProblemDetails(err.problem);
      else toast.error('Gagal memperbarui status arsip pesanan.');
    }
  };

  const handleConfirmDelete = async () => {
    const target = deleteTarget();
    if (!target) return;
    try {
      await deleteMutation.mutateAsync(target.id);
      toast.success(`Pesanan "${target.name}" berhasil dihapus.`);
      setDeleteTarget(null);
    } catch (err) {
      if (err instanceof ProblemDetailsException) toast.fromProblemDetails(err.problem);
      else toast.error('Gagal menghapus pesanan.');
    }
  };

  const handleConfirmProcess = async () => {
    const target = processTarget();
    if (!target) return;
    try {
      const updated = await processMutation.mutateAsync({
        id: target.id,
        idempotencyKey: generateIdempotencyKey(),
      });
      toast.success(`Order "${updated.name}" diproses ke tahap Waiting Payment.`);
      setProcessTarget(null);
      navigate(`/orders/${updated.id}/payment`);
    } catch (err) {
      if (err instanceof ProblemDetailsException) toast.fromProblemDetails(err.problem);
      else toast.error('Gagal memproses pesanan.');
    }
  };

  const columns: ColumnDef<OrderRecord>[] = [
    {
      key: 'code',
      header: 'Kode',
      cell: (row) => <MonoCode code={row.code} />,
    },
    {
      key: 'name',
      header: 'Nama Order',
      sortable: true,
      cell: (row) => (
        <div class="min-w-0">
          <div class="font-semibold text-[#131B14] truncate max-w-[240px]">{row.name}</div>
          <Show when={row.price_list_name}>
            <div class="text-xs text-[#5F6F62] truncate max-w-[240px]">PL: {row.price_list_name}</div>
          </Show>
        </div>
      ),
    },
    {
      key: 'customer_name',
      header: 'Customer',
      sortable: true,
      cell: (row) => (
        <div class="min-w-0">
          <div class="text-sm font-medium text-[#131B14] truncate">{row.customer_name}</div>
          <div class="text-xs text-[#5F6F62] font-mono">{row.customer_code}</div>
        </div>
      ),
    },
    {
      key: 'itemCount',
      header: 'Item / Qty',
      align: 'center',
      numeric: true,
      accessorFn: (row) => (row.items ?? []).reduce((s, it) => s + it.total_qty, 0),
      cell: (row) => {
        const items = row.items ?? [];
        const totalQty = items.reduce((s, it) => s + it.total_qty, 0);
        return (
          <span class="inline-flex items-center px-2.5 h-6 rounded-full text-xs font-mono font-semibold tabular-nums bg-matcha-50 text-matcha-800 ring-1 ring-matcha-200">
            {items.length} item • {totalQty} pcs
          </span>
        );
      },
    },
    {
      key: 'grand_total',
      header: 'Total Harga',
      sortable: true,
      numeric: true,
      cell: (row) => (
        <span class="text-sm font-mono tabular-nums font-semibold text-[#131B14]">{formatRupiah(row.grand_total)}</span>
      ),
    },
    {
      key: 'deadline',
      header: 'Deadline',
      cell: (row) => <span class="text-xs font-medium text-[#131B14]">{formatDateIndo(row.deadline)}</span>,
    },
    {
      key: 'status',
      header: 'Status',
      sortable: true,
      cell: (row) => {
        const payStatus = row.paid_amount <= 0 ? 'unpaid' : row.paid_amount >= row.grand_total ? 'paid' : 'dp';
        return (
          <div class="flex flex-wrap items-center gap-1.5">
            <StatusBadge domain="order" status={row.status} />
            <Show when={row.status !== 'draft'}>
              <StatusBadge domain="order_payment" status={payStatus} />
            </Show>
            <Show when={row.is_archived}>
              <StatusBadge domain="order" status="archived" />
            </Show>
          </div>
        );
      },
    },
    {
      key: 'actions',
      header: 'Aksi',
      align: 'right',
      cell: (row) => {
        const isDraft = row.status === 'draft';
        return (
          <div class="inline-flex items-center justify-end gap-1.5" onClick={(e) => e.stopPropagation()}>
            <Show when={isDraft}>
              <Can permission="ordering.order.process">
                <Button
                  variant="primary"
                  size="sm"
                  aria-label={`Process ${row.name}`}
                  leftIcon={<ArrowRightCircle class="w-3.5 h-3.5" />}
                  onClick={(e) => {
                    e.stopPropagation();
                    setProcessTarget(row);
                  }}
                >
                  Process
                </Button>
              </Can>
              <Can permission="ordering.order.update">
                <Button
                  variant="outline"
                  size="sm"
                  aria-label={`Edit ${row.name}`}
                  leftIcon={<Edit3 class="w-3.5 h-3.5" />}
                  onClick={(e) => {
                    e.stopPropagation();
                    navigate(`/orders/${row.id}/edit`);
                  }}
                >
                  Edit
                </Button>
              </Can>
            </Show>
            <Can permission="ordering.order.archive">
              <Button
                variant="ghost"
                size="sm"
                aria-label={row.is_archived ? `Pulihkan ${row.name}` : `Arsipkan ${row.name}`}
                leftIcon={row.is_archived ? <ArchiveRestore class="w-3.5 h-3.5" /> : <Archive class="w-3.5 h-3.5" />}
                onClick={(e) => {
                  e.stopPropagation();
                  setArchiveTarget(row);
                }}
              >
                {row.is_archived ? 'Pulihkan' : 'Archive'}
              </Button>
            </Can>
            <Show when={isDraft}>
              <Can permission="ordering.order.delete">
                <Button
                  variant="danger"
                  size="sm"
                  aria-label={`Hapus ${row.name}`}
                  leftIcon={<Trash2 class="w-3.5 h-3.5" />}
                  onClick={(e) => {
                    e.stopPropagation();
                    setDeleteTarget(row);
                  }}
                >
                  Hapus
                </Button>
              </Can>
            </Show>
          </div>
        );
      },
    },
  ];

  return (
    <AppShell>
      <div class="w-full space-y-5 min-w-0">
        {/* Header */}
        <div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-3">
          <div class="min-w-0">
            <Heading level={1} class="flex items-center gap-2">
              <Package class="w-6 h-6 text-matcha-600 shrink-0" />
              <span>Daftar Pesanan</span>
            </Heading>
            <Text variant="caption" class="mt-0.5">
              Kelola pesanan dari draf sampai selesai.
            </Text>
          </div>
          <Can permission="ordering.order.create">
            <Button
              variant="primary"
              size="md"
              leftIcon={<Plus class="w-4 h-4" />}
              onClick={() => navigate('/orders/new')}
            >
              Buat Pesanan
            </Button>
          </Can>
        </div>

        {/* DataTable */}
        <DataTable
          data={ordersQuery.data?.data ?? []}
          columns={columns}
          loading={ordersQuery.isPending}
          error={ordersQuery.error}
          onRetry={() => void ordersQuery.refetch()}
          searchable
          searchValue={search()}
          onSearchChange={(q) => {
            setSearch(q);
            setPage(1);
          }}
          searchPlaceholder="Cari nama atau kode pesanan..."
          sortBy={sortBy()}
          sortDir={sortDir()}
          onSort={(key) => {
            const allowed = ['name', 'customer_name', 'grand_total', 'status', 'created_at'] as const;
            const nextKey = (allowed as readonly string[]).includes(key)
              ? (key as (typeof allowed)[number])
              : 'created_at';
            if (sortBy() === nextKey) {
              setSortDir((d) => (d === 'asc' ? 'desc' : 'asc'));
            } else {
              setSortBy(nextKey);
              setSortDir('asc');
            }
            setPage(1);
          }}
          columnToggle
          hiddenColumns={hiddenColumns()}
          onHiddenColumnsChange={setHiddenColumns}
          pagination={pagination.tableProps(ordersQuery.data?.meta)}
          onRowClick={(row) => navigate(`/orders/${row.id}`)}
          ariaLabel="Daftar Pesanan"
          mobileToolbar={
            <div class="space-y-2">
              <div class="flex items-center gap-2">
                <MobileFilterButton count={filterCount()} onClick={() => setFilterOpen(true)} />
              </div>
              <FilterChipList
                chips={filterChips()}
                onClearAll={() => {
                  setSelectedCustomerIds([]);
                  setStatusFilter('all');
                  setArchivedFilter('active');
                  setPriceListFilter('all');
                  setPage(1);
                }}
              />
            </div>
          }
          toolbar={
            <div class="hidden md:flex flex-wrap items-center gap-2">
              <SearchableMultiSelect
                ariaLabel="Filter Pelanggan"
                placeholder="Semua Pelanggan"
                searchPlaceholder="Cari pelanggan..."
                values={selectedCustomerIds()}
                options={customerFilterOptions()}
                onChange={(vals) => {
                  setSelectedCustomerIds(vals);
                  setPage(1);
                }}
                class="w-48"
              />
              <Select
                aria-label="Filter Status"
                value={statusFilter()}
                onChange={(e) => {
                  setStatusFilter(e.currentTarget.value as OrderWorkflowStatus | 'all');
                  setPage(1);
                }}
                options={[
                  { value: 'all', label: 'Semua Status' },
                  { value: 'draft', label: 'Draf' },
                  { value: 'waiting-payment', label: 'Menunggu Pembayaran' },
                  { value: 'process', label: 'Diproses' },
                  { value: 'shipment', label: 'Pengiriman' },
                  { value: 'completed', label: 'Selesai' },
                ]}
                class="w-40"
              />
              <Select
                aria-label="Filter Arsip"
                value={archivedFilter()}
                onChange={(e) => {
                  setArchivedFilter(e.currentTarget.value as 'active' | 'archived' | 'all');
                  setPage(1);
                }}
                options={[
                  { value: 'active', label: 'Aktif' },
                  { value: 'archived', label: 'Diarsipkan' },
                  { value: 'all', label: 'Semua' },
                ]}
                class="w-32"
              />
              <Select
                aria-label="Filter Daftar Harga"
                value={priceListFilter()}
                onChange={(e) => {
                  setPriceListFilter(e.currentTarget.value as 'all' | 'yes' | 'no');
                  setPage(1);
                }}
                options={[
                  { value: 'all', label: 'Semua Tipe' },
                  { value: 'yes', label: 'Pakai Daftar Harga' },
                  { value: 'no', label: 'Tanpa Daftar Harga' },
                ]}
                class="w-40"
              />
              <Show when={filterCount() > 0}>
                <Button
                  variant="ghost"
                  size="sm"
                  leftIcon={<RotateCcw class="w-3.5 h-3.5" />}
                  onClick={() => {
                    setSelectedCustomerIds([]);
                    setStatusFilter('all');
                    setArchivedFilter('active');
                    setPriceListFilter('all');
                    setPage(1);
                  }}
                >
                  Reset
                </Button>
              </Show>
            </div>
          }
          empty={
            <EmptyState
              icon={<Package class="w-6 h-6" />}
              title="Tidak Ada Pesanan"
              description={
                hasActiveFilters()
                  ? 'Tidak ada pesanan yang sesuai dengan pencarian atau filter Anda.'
                  : 'Belum ada pesanan. Buat pesanan pertama Anda.'
              }
              actionLabel={hasActiveFilters() ? 'Reset Filter' : 'Buat Pesanan'}
              onAction={hasActiveFilters() ? resetFilters : () => navigate('/orders/new')}
            />
          }
          renderMobileCard={(row) => {
            const isDraft = row.status === 'draft';
            const items = row.items ?? [];
            const totalQty = items.reduce((s, it) => s + it.total_qty, 0);
            return (
              <AdaptiveCard
                interactive
                onClick={() => navigate(`/orders/${row.id}`)}
                header={
                  <div class="flex items-start justify-between gap-2 min-w-0">
                    <div class="min-w-0 space-y-1">
                      <Show when={isFieldVisible('code')}>
                        <MonoCode code={row.code} class="text-xs" />
                      </Show>
                      <Show when={isFieldVisible('name')}>
                        <div class="font-semibold text-[#131B14] text-sm truncate">{row.name}</div>
                      </Show>
                    </div>
                    <Show when={isFieldVisible('status')}>
                      <div class="flex flex-col items-end gap-1 shrink-0">
                        <StatusBadge domain="order" status={row.status} />
                        <Show when={row.status !== 'draft'}>
                          <StatusBadge
                            domain="order_payment"
                            status={
                              row.paid_amount <= 0 ? 'unpaid' : row.paid_amount >= row.grand_total ? 'paid' : 'dp'
                            }
                          />
                        </Show>
                        <Show when={row.is_archived}>
                          <StatusBadge domain="order" status="archived" />
                        </Show>
                      </div>
                    </Show>
                  </div>
                }
                footer={
                  <Show when={isFieldVisible('actions')}>
                    <div class="flex flex-wrap items-center justify-end gap-1.5" onClick={(e) => e.stopPropagation()}>
                      <Show when={isDraft}>
                        <Can permission="ordering.order.process">
                          <Button
                            variant="primary"
                            size="sm"
                            class="flex-1 min-w-[120px]"
                            leftIcon={<ArrowRightCircle class="w-3.5 h-3.5" />}
                            onClick={(e) => {
                              e.stopPropagation();
                              setProcessTarget(row);
                            }}
                          >
                            Process
                          </Button>
                        </Can>
                        <Can permission="ordering.order.update">
                          <Button
                            variant="outline"
                            size="sm"
                            iconOnlyOnMobile
                            aria-label={`Edit ${row.name}`}
                            leftIcon={<Edit3 class="w-3.5 h-3.5" />}
                            onClick={(e) => {
                              e.stopPropagation();
                              navigate(`/orders/${row.id}/edit`);
                            }}
                          >
                            Edit
                          </Button>
                        </Can>
                      </Show>
                      <Can permission="ordering.order.archive">
                        <Button
                          variant="ghost"
                          size="sm"
                          iconOnlyOnMobile
                          aria-label={row.is_archived ? `Pulihkan ${row.name}` : `Arsipkan ${row.name}`}
                          leftIcon={
                            row.is_archived ? <ArchiveRestore class="w-3.5 h-3.5" /> : <Archive class="w-3.5 h-3.5" />
                          }
                          onClick={(e) => {
                            e.stopPropagation();
                            setArchiveTarget(row);
                          }}
                        >
                          {row.is_archived ? 'Pulihkan' : 'Archive'}
                        </Button>
                      </Can>
                      <Show when={isDraft}>
                        <Can permission="ordering.order.delete">
                          <Button
                            variant="danger"
                            size="sm"
                            iconOnlyOnMobile
                            aria-label={`Hapus ${row.name}`}
                            leftIcon={<Trash2 class="w-3.5 h-3.5" />}
                            onClick={(e) => {
                              e.stopPropagation();
                              setDeleteTarget(row);
                            }}
                          >
                            Hapus
                          </Button>
                        </Can>
                      </Show>
                    </div>
                  </Show>
                }
              >
                <div class="space-y-1.5 text-xs text-[#435246]">
                  <Show when={isFieldVisible('customer_name')}>
                    <div class="font-medium text-[#131B14] truncate">
                      {row.customer_name} <span class="text-[#5F6F62] font-mono">({row.customer_code})</span>
                    </div>
                  </Show>
                  <div class="flex items-center justify-between gap-2">
                    <Show when={isFieldVisible('itemCount')}>
                      <span class="text-[#5F6F62] tabular-nums">
                        {items.length} item • {totalQty} pcs
                      </span>
                    </Show>
                    <Show when={isFieldVisible('grand_total')}>
                      <span class="font-mono font-semibold text-[#131B14] tabular-nums">
                        {formatRupiah(row.grand_total)}
                      </span>
                    </Show>
                  </div>
                  <Show when={isFieldVisible('deadline')}>
                    <div class="text-[11px] text-[#5F6F62]">
                      Deadline: <span class="font-medium text-[#131B14]">{formatDateIndo(row.deadline)}</span>
                    </div>
                  </Show>
                </div>
              </AdaptiveCard>
            );
          }}
        />
      </div>

      {/* Modal Peringatan Process ke Payment */}
      <AdaptiveSheetModal
        isOpen={Boolean(processTarget())}
        onClose={() => setProcessTarget(null)}
        title="Proses Pesanan ke Pembayaran"
        size="sm"
      >
        <ModalBody class="p-0">
          <Text variant="body">
            Peringatan: Apakah Anda yakin ingin memproses order{' '}
            <strong class="text-[#131B14]">{processTarget()?.name}</strong> ke tahap{' '}
            <strong>Menunggu Pembayaran</strong>? Setelah diproses, data order tidak dapat diedit lagi.
          </Text>
        </ModalBody>
        <ModalFooter class="px-0 pb-0 pt-3 mt-4">
          <Button
            variant="ghost"
            leftIcon={<RotateCcw class="w-4 h-4" />}
            onClick={() => setProcessTarget(null)}
            disabled={processMutation.isPending}
          >
            Batal
          </Button>
          <Button
            variant="primary"
            leftIcon={<ArrowRightCircle class="w-4 h-4" />}
            loading={processMutation.isPending}
            onClick={() => void handleConfirmProcess()}
          >
            Ya, Proses ke Pembayaran
          </Button>
        </ModalFooter>
      </AdaptiveSheetModal>

      {/* Modal Konfirmasi Archive */}
      <AdaptiveSheetModal
        isOpen={Boolean(archiveTarget())}
        onClose={() => setArchiveTarget(null)}
        title={archiveTarget()?.is_archived ? 'Pulihkan Order' : 'Arsipkan Order'}
        size="sm"
      >
        <ModalBody class="p-0">
          <Text variant="body">
            {archiveTarget()?.is_archived
              ? `Aktifkan kembali order "${archiveTarget()?.name}" dari arsip?`
              : `Arsipkan order "${archiveTarget()?.name}"? Data tetap tersimpan dan dapat dipulihkan kapan saja.`}
          </Text>
        </ModalBody>
        <ModalFooter class="px-0 pb-0 pt-3 mt-4">
          <Button
            variant="ghost"
            leftIcon={<RotateCcw class="w-4 h-4" />}
            onClick={() => setArchiveTarget(null)}
            disabled={archiveMutation.isPending}
          >
            Batal
          </Button>
          <Button
            variant="primary"
            leftIcon={archiveTarget()?.is_archived ? <ArchiveRestore class="w-4 h-4" /> : <Archive class="w-4 h-4" />}
            loading={archiveMutation.isPending}
            onClick={() => void handleConfirmArchive()}
          >
            {archiveTarget()?.is_archived ? 'Ya, Pulihkan' : 'Ya, Arsipkan'}
          </Button>
        </ModalFooter>
      </AdaptiveSheetModal>

      {/* Modal Peringatan Delete */}
      <AdaptiveSheetModal
        isOpen={Boolean(deleteTarget())}
        onClose={() => setDeleteTarget(null)}
        title="Hapus Pesanan"
        size="sm"
      >
        <ModalBody class="p-0">
          <Text variant="body">
            Peringatan: Apakah Anda yakin ingin menghapus order{' '}
            <strong class="text-[#131B14]">{deleteTarget()?.name}</strong>? Tindakan ini tidak dapat dibatalkan.
          </Text>
        </ModalBody>
        <ModalFooter class="px-0 pb-0 pt-3 mt-4">
          <Button
            variant="ghost"
            leftIcon={<RotateCcw class="w-4 h-4" />}
            onClick={() => setDeleteTarget(null)}
            disabled={deleteMutation.isPending}
          >
            Batal
          </Button>
          <Button
            variant="danger"
            leftIcon={<Trash2 class="w-4 h-4" />}
            loading={deleteMutation.isPending}
            onClick={() => void handleConfirmDelete()}
          >
            Hapus Permanen
          </Button>
        </ModalFooter>
      </AdaptiveSheetModal>

      <MobileFilterSheet
        isOpen={filterOpen()}
        onClose={() => setFilterOpen(false)}
        activeCount={filterCount()}
        onReset={() => {
          setSelectedCustomerIds([]);
          setStatusFilter('all');
          setArchivedFilter('active');
          setPriceListFilter('all');
          setPage(1);
        }}
      >
        <FilterSection title="Status Pesanan">
          <Select
            aria-label="Filter Status"
            value={statusFilter()}
            onChange={(e) => {
              setStatusFilter(e.currentTarget.value as OrderWorkflowStatus | 'all');
              setPage(1);
            }}
            options={[
              { value: 'all', label: 'Semua Status' },
              { value: 'draft', label: 'Draf' },
              { value: 'waiting-payment', label: 'Menunggu Pembayaran' },
              { value: 'process', label: 'Diproses' },
              { value: 'shipment', label: 'Pengiriman' },
              { value: 'completed', label: 'Selesai' },
            ]}
          />
        </FilterSection>
        <FilterSection title="Pelanggan">
          <SearchableMultiSelect
            ariaLabel="Filter Pelanggan"
            placeholder="Semua Pelanggan"
            searchPlaceholder="Cari pelanggan..."
            values={selectedCustomerIds()}
            options={customerFilterOptions()}
            onChange={(vals) => {
              setSelectedCustomerIds(vals);
              setPage(1);
            }}
            class="w-full"
          />
        </FilterSection>
        <FilterSection title="Arsip">
          <Select
            aria-label="Filter Arsip"
            value={archivedFilter()}
            onChange={(e) => {
              setArchivedFilter(e.currentTarget.value as 'active' | 'archived' | 'all');
              setPage(1);
            }}
            options={[
              { value: 'active', label: 'Aktif' },
              { value: 'archived', label: 'Diarsipkan' },
              { value: 'all', label: 'Semua' },
            ]}
          />
        </FilterSection>
        <FilterSection title="Tipe Harga">
          <Select
            aria-label="Filter Daftar Harga"
            value={priceListFilter()}
            onChange={(e) => {
              setPriceListFilter(e.currentTarget.value as 'all' | 'yes' | 'no');
              setPage(1);
            }}
            options={[
              { value: 'all', label: 'Semua Tipe' },
              { value: 'yes', label: 'Pakai Daftar Harga' },
              { value: 'no', label: 'Tanpa Daftar Harga' },
            ]}
          />
        </FilterSection>
      </MobileFilterSheet>
    </AppShell>
  );
}
