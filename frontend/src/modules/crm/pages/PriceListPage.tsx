import { Can } from '@/shared/components/guards/PermissionGuard';
import { createMemo, createSignal, Show } from 'solid-js';
import { useNavigate } from '@solidjs/router';
import { Archive, ArchiveRestore, Edit3, Plus, RefreshCw, RotateCcw, Tags, Trash2 } from 'lucide-solid';
import {
  createArchivePriceListMutation,
  createAvailablePriceListCustomersQuery,
  createDeletePriceListMutation,
  createPriceListsQuery,
  type PriceList,
  type PriceListStatus,
} from '@/shared/APIs';
import { ProblemDetailsException } from '@/shared/APIs/types';
import { useStandardPagination } from '@/shared/hooks/useStandardPagination';
import { FilterChipList, FilterSection, MobileFilterButton, MobileFilterSheet } from '@/shared/components/ui/filter';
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
  SearchableMultiSelect,
  Select,
  StatusBadge,
  Text,
  toast,
  type ColumnDef,
} from '@/shared/components';
import { formatRupiah } from '@/shared/utils/currency';

export function PriceListPage() {
  const navigate = useNavigate();

  const pagination = useStandardPagination({ storageKey: 'sewerp:price-lists:page-size' });
  const { page, setPage, perPage } = pagination;
  const [sortBy, setSortBy] = createSignal<'created_at' | 'name' | 'customer_name' | 'status'>('created_at');
  const [sortDir, setSortDir] = createSignal<'asc' | 'desc'>('desc');
  const [search, setSearch] = createSignal('');
  const [selectedCustomerIds, setSelectedCustomerIds] = createSignal<string[]>([]);
  const [statusFilter, setStatusFilter] = createSignal<PriceListStatus | 'all'>('all');
  const [upchargeFilter, setUpchargeFilter] = createSignal<'all' | 'yes' | 'no'>('all');
  const [hiddenColumns, setHiddenColumns] = createSignal<string[]>([]);
  const [filterOpen, setFilterOpen] = createSignal(false);

  const [archiveTarget, setArchiveTarget] = createSignal<PriceList | null>(null);
  const [deleteTarget, setDeleteTarget] = createSignal<PriceList | null>(null);

  const queryParams = createMemo(() => ({
    page: page(),
    per_page: perPage(),
    search: search() || undefined,
    customer_ids: selectedCustomerIds().length > 0 ? selectedCustomerIds() : undefined,
    status: statusFilter(),
    has_upcharge: upchargeFilter(),
    sort_by: sortBy(),
    sort_dir: sortDir(),
  }));

  const priceListsQuery = createPriceListsQuery(queryParams);
  const availableCustomersQuery = createAvailablePriceListCustomersQuery();
  const archiveMutation = createArchivePriceListMutation();
  const deleteMutation = createDeletePriceListMutation();

  const customerFilterOptions = createMemo(() =>
    (availableCustomersQuery.data ?? []).map((c) => ({
      value: c.id,
      label: c.name,
    }))
  );

  const isFieldVisible = (key: string) => !hiddenColumns().includes(key);

  const hasActiveFilters = () =>
    Boolean(
      search().trim() || selectedCustomerIds().length > 0 || statusFilter() !== 'all' || upchargeFilter() !== 'all'
    );

  const filterCount = () =>
    (selectedCustomerIds().length > 0 ? 1 : 0) +
    (statusFilter() !== 'all' ? 1 : 0) +
    (upchargeFilter() !== 'all' ? 1 : 0);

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
      chips.push({
        label: `Status: ${statusFilter() === 'active' ? 'Aktif' : 'Diarsipkan'}`,
        onRemove: () => {
          setStatusFilter('all');
          setPage(1);
        },
      });
    }
    if (upchargeFilter() !== 'all') {
      chips.push({
        label: upchargeFilter() === 'yes' ? 'Ada Biaya Tambahan' : 'Tanpa Biaya Tambahan',
        onRemove: () => {
          setUpchargeFilter('all');
          setPage(1);
        },
      });
    }
    return chips;
  };

  const resetFilters = () => {
    setSearch('');
    setSelectedCustomerIds([]);
    setStatusFilter('all');
    setUpchargeFilter('all');
    setPage(1);
  };

  const handleConfirmArchive = async () => {
    const target = archiveTarget();
    if (!target) return;
    const willArchive = target.status !== 'archived';
    try {
      await archiveMutation.mutateAsync({ id: target.id, archived: willArchive });
      toast.success(
        willArchive
          ? `Daftar harga "${target.name}" berhasil diarsipkan.`
          : `Daftar harga "${target.name}" berhasil dipulihkan.`
      );
      setArchiveTarget(null);
    } catch (err) {
      if (err instanceof ProblemDetailsException) {
        toast.fromProblemDetails(err.problem);
      } else {
        toast.error('Gagal memperbarui status arsip daftar harga.');
      }
    }
  };

  const handleConfirmDelete = async () => {
    const target = deleteTarget();
    if (!target) return;
    try {
      await deleteMutation.mutateAsync(target.id);
      toast.success(`Daftar harga "${target.name}" berhasil dihapus.`);
      setDeleteTarget(null);
    } catch (err) {
      if (err instanceof ProblemDetailsException) {
        toast.fromProblemDetails(err.problem);
      } else {
        toast.error('Gagal menghapus daftar harga.');
      }
    }
  };

  const getPriceRangeText = (pl: PriceList) => {
    if (pl.items.length === 0) return '-';
    const prices = pl.items.flatMap((it) => (it.tiers ?? []).map((tier) => tier.unit_price));
    if (prices.length === 0) return '-';
    const min = Math.min(...prices);
    const max = Math.max(...prices);
    return min === max ? formatRupiah(min) : `${formatRupiah(min)} – ${formatRupiah(max)}`;
  };

  const columns: ColumnDef<PriceList>[] = [
    {
      key: 'name',
      header: 'Nama Daftar Harga',
      sortable: true,
      cell: (row) => (
        <div class="min-w-0">
          <div class="font-semibold text-[#131B14] truncate">{row.name}</div>
          <Show when={row.description}>
            <div class="text-xs text-[#5F6F62] truncate max-w-[240px]">{row.description}</div>
          </Show>
        </div>
      ),
    },
    {
      key: 'customer_name',
      header: 'Pelanggan',
      sortable: true,
      cell: (row) => (
        <div class="min-w-0">
          <div class="text-sm font-medium text-[#131B14] truncate">{row.customer_name}</div>
        </div>
      ),
    },
    {
      key: 'itemCount',
      header: 'Jml Produk',
      align: 'center',
      numeric: true,
      accessorFn: (row) => row.items.length,
      cell: (row) => (
        <span class="inline-flex items-center px-2.5 h-6 rounded-full text-xs font-mono font-semibold tabular-nums bg-matcha-50 text-matcha-800 ring-1 ring-matcha-200">
          {row.items.length} item
        </span>
      ),
    },
    {
      key: 'priceRange',
      header: 'Rentang Harga',
      numeric: true,
      cell: (row) => (
        <span class="text-sm font-mono tabular-nums font-medium text-[#131B14]">{getPriceRangeText(row)}</span>
      ),
    },
    {
      key: 'status',
      header: 'Status',
      sortable: true,
      cell: (row) => <StatusBadge domain="price_list" status={row.status} />,
    },
    {
      key: 'actions',
      header: 'Aksi',
      align: 'right',
      cell: (row) => {
        const isArchived = row.status === 'archived';
        return (
          <div class="inline-flex items-center justify-end gap-1.5" onClick={(e) => e.stopPropagation()}>
            <Can permission="crm.pricelist.update">
              <Button
                variant="outline"
                size="sm"
                aria-label={`Edit ${row.name}`}
                leftIcon={<Edit3 class="w-3.5 h-3.5" />}
                onClick={(e) => {
                  e.stopPropagation();
                  navigate(`/price-lists/${row.id}/edit`);
                }}
              >
                Edit
              </Button>
            </Can>
            <Can permission="crm.pricelist.update">
              <Button
                variant="ghost"
                size="sm"
                aria-label={isArchived ? `Pulihkan ${row.name}` : `Arsipkan ${row.name}`}
                leftIcon={isArchived ? <ArchiveRestore class="w-3.5 h-3.5" /> : <Archive class="w-3.5 h-3.5" />}
                onClick={(e) => {
                  e.stopPropagation();
                  setArchiveTarget(row);
                }}
              >
                {isArchived ? 'Pulihkan' : 'Archive'}
              </Button>
            </Can>
            <Can permission="crm.pricelist.delete">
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
                Delete
              </Button>
            </Can>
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
              <Tags class="w-6 h-6 text-matcha-600 shrink-0" />
              <span>Daftar Harga</span>
            </Heading>
            <Text variant="caption" class="mt-0.5">
              Kelola daftar harga per pelanggan, item produk, mockup desain, serta biaya per size & per item.
            </Text>
          </div>
          <Can permission="crm.pricelist.create">
            <Button
              variant="primary"
              size="md"
              leftIcon={<Plus class="w-4 h-4" />}
              onClick={() => navigate('/price-lists/new')}
            >
              Buat Daftar Harga
            </Button>
          </Can>
        </div>

        {/* DataTable */}
        <DataTable
          data={priceListsQuery.data?.data ?? []}
          columns={columns}
          loading={priceListsQuery.isPending}
          error={priceListsQuery.error}
          onRetry={() => void priceListsQuery.refetch()}
          searchable
          searchValue={search()}
          onSearchChange={(q) => {
            setSearch(q);
            setPage(1);
          }}
          searchPlaceholder="Cari nama daftar harga..."
          sortBy={sortBy()}
          sortDir={sortDir()}
          onSort={(key) => {
            const allowed = ['name', 'customer_name', 'status', 'created_at'] as const;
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
          pagination={pagination.tableProps(priceListsQuery.data?.meta)}
          onRowClick={(row) => navigate(`/price-lists/${row.id}`)}
          ariaLabel="Daftar Harga"
          mobileToolbar={
            <div class="space-y-2">
              <MobileFilterButton count={filterCount()} onClick={() => setFilterOpen(true)} />
              <FilterChipList
                chips={filterChips()}
                onClearAll={() => {
                  setSelectedCustomerIds([]);
                  setStatusFilter('all');
                  setUpchargeFilter('all');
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
                searchPlaceholder="Cari pelanggan tersedia..."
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
                  setStatusFilter(e.currentTarget.value as PriceListStatus | 'all');
                  setPage(1);
                }}
                options={[
                  { value: 'all', label: 'Semua Status' },
                  { value: 'active', label: 'Aktif' },
                  { value: 'archived', label: 'Diarsipkan' },
                ]}
                class="w-36"
              />
              <Select
                aria-label="Filter Biaya Tambahan"
                value={upchargeFilter()}
                onChange={(e) => {
                  setUpchargeFilter(e.currentTarget.value as 'all' | 'yes' | 'no');
                  setPage(1);
                }}
                options={[
                  { value: 'all', label: 'Semua Biaya Tambahan' },
                  { value: 'yes', label: 'Ada Biaya Tambahan' },
                  { value: 'no', label: 'Tanpa Biaya Tambahan' },
                ]}
                class="w-44"
              />
              <Show when={filterCount() > 0}>
                <Button
                  variant="ghost"
                  size="sm"
                  leftIcon={<RotateCcw class="w-3.5 h-3.5" />}
                  onClick={() => {
                    setSelectedCustomerIds([]);
                    setStatusFilter('all');
                    setUpchargeFilter('all');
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
              icon={<Tags class="w-6 h-6" />}
              title="Tidak Ada Daftar Harga"
              description={
                hasActiveFilters()
                  ? 'Tidak ada daftar harga yang sesuai dengan pencarian atau filter Anda.'
                  : 'Belum ada daftar harga. Buat daftar harga pertama Anda.'
              }
              actionLabel={hasActiveFilters() ? 'Reset Filter' : 'Buat Daftar Harga'}
              onAction={hasActiveFilters() ? resetFilters : () => navigate('/price-lists/new')}
            />
          }
          renderMobileCard={(row) => {
            const isArchived = row.status === 'archived';
            return (
              <AdaptiveCard
                interactive
                onClick={() => navigate(`/price-lists/${row.id}`)}
                header={
                  <div class="flex items-start justify-between gap-2 min-w-0">
                    <div class="min-w-0">
                      <Show when={isFieldVisible('name')}>
                        <div class="font-semibold text-[#131B14] text-sm truncate">{row.name}</div>
                      </Show>
                    </div>
                    <Show when={isFieldVisible('status')}>
                      <StatusBadge domain="price_list" status={row.status} />
                    </Show>
                  </div>
                }
                footer={
                  <Show when={isFieldVisible('actions')}>
                    <div class="flex flex-wrap items-center justify-end gap-1.5" onClick={(e) => e.stopPropagation()}>
                      <Can permission="crm.pricelist.update">
                        <Button
                          variant="outline"
                          size="sm"
                          iconOnlyOnMobile
                          aria-label={`Edit ${row.name}`}
                          leftIcon={<Edit3 class="w-3.5 h-3.5" />}
                          onClick={(e) => {
                            e.stopPropagation();
                            navigate(`/price-lists/${row.id}/edit`);
                          }}
                        >
                          Edit
                        </Button>
                      </Can>
                      <Can permission="crm.pricelist.update">
                        <Button
                          variant="ghost"
                          size="sm"
                          iconOnlyOnMobile
                          aria-label={isArchived ? `Pulihkan ${row.name}` : `Arsipkan ${row.name}`}
                          leftIcon={
                            isArchived ? <ArchiveRestore class="w-3.5 h-3.5" /> : <Archive class="w-3.5 h-3.5" />
                          }
                          onClick={(e) => {
                            e.stopPropagation();
                            setArchiveTarget(row);
                          }}
                        >
                          {isArchived ? 'Pulihkan' : 'Archive'}
                        </Button>
                      </Can>
                      <Can permission="crm.pricelist.delete">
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
                          Delete
                        </Button>
                      </Can>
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
                      <span class="text-[#5F6F62] tabular-nums">{row.items.length} item</span>
                    </Show>
                    <Show when={isFieldVisible('priceRange')}>
                      <span class="font-mono font-semibold text-[#131B14] tabular-nums">{getPriceRangeText(row)}</span>
                    </Show>
                  </div>
                </div>
              </AdaptiveCard>
            );
          }}
        />
      </div>

      {/* Modal Konfirmasi Archive */}
      <AdaptiveSheetModal
        isOpen={Boolean(archiveTarget())}
        onClose={() => setArchiveTarget(null)}
        title={archiveTarget()?.status === 'archived' ? 'Pulihkan Daftar Harga' : 'Arsipkan Daftar Harga'}
        size="sm"
      >
        <ModalBody class="p-0">
          <Text variant="body">
            {archiveTarget()?.status === 'archived'
              ? `Aktifkan kembali daftar harga "${archiveTarget()?.name}"?`
              : `Arsipkan daftar harga "${archiveTarget()?.name}"? Data tetap tersimpan dan dapat dipulihkan kapan saja.`}
          </Text>
        </ModalBody>
        <ModalFooter class="px-0 pb-0 pt-3 mt-4">
          <Button variant="ghost" onClick={() => setArchiveTarget(null)} disabled={archiveMutation.isPending}>
            Batal
          </Button>
          <Button variant="primary" loading={archiveMutation.isPending} onClick={() => void handleConfirmArchive()}>
            {archiveTarget()?.status === 'archived' ? 'Pulihkan' : 'Ya, Arsipkan'}
          </Button>
        </ModalFooter>
      </AdaptiveSheetModal>

      {/* Modal Peringatan Delete */}
      <AdaptiveSheetModal
        isOpen={Boolean(deleteTarget())}
        onClose={() => setDeleteTarget(null)}
        title="Hapus Daftar Harga"
        size="sm"
      >
        <ModalBody class="p-0">
          <Text variant="body">
            Peringatan: Apakah Anda yakin ingin menghapus daftar harga{' '}
            <strong class="text-[#131B14]">{deleteTarget()?.name}</strong>? Tindakan ini tidak dapat dibatalkan.
          </Text>
        </ModalBody>
        <ModalFooter class="px-0 pb-0 pt-3 mt-4">
          <Button variant="ghost" onClick={() => setDeleteTarget(null)} disabled={deleteMutation.isPending}>
            Batal
          </Button>
          <Button variant="danger" loading={deleteMutation.isPending} onClick={() => void handleConfirmDelete()}>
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
          setUpchargeFilter('all');
          setPage(1);
        }}
      >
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
        <FilterSection title="Status">
          <Select
            aria-label="Filter Status"
            value={statusFilter()}
            onChange={(e) => {
              setStatusFilter(e.currentTarget.value as PriceListStatus | 'all');
              setPage(1);
            }}
            options={[
              { value: 'all', label: 'Semua Status' },
              { value: 'active', label: 'Aktif' },
              { value: 'archived', label: 'Diarsipkan' },
            ]}
          />
        </FilterSection>
        <FilterSection title="Biaya Tambahan">
          <Select
            aria-label="Filter Biaya Tambahan"
            value={upchargeFilter()}
            onChange={(e) => {
              setUpchargeFilter(e.currentTarget.value as 'all' | 'yes' | 'no');
              setPage(1);
            }}
            options={[
              { value: 'all', label: 'Semua Biaya Tambahan' },
              { value: 'yes', label: 'Ada Biaya Tambahan' },
              { value: 'no', label: 'Tanpa Biaya Tambahan' },
            ]}
          />
        </FilterSection>
      </MobileFilterSheet>
    </AppShell>
  );
}
