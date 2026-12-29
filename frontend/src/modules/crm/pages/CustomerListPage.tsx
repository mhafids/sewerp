import { Can } from '@/shared/components/guards/PermissionGuard';
import { createMemo, createSignal, Show } from 'solid-js';
import { useNavigate } from '@solidjs/router';
import {
  Archive,
  ArchiveRestore,
  Edit3,
  Mail,
  MapPin,
  Phone,
  Plus,
  RefreshCw,
  RotateCcw,
  Trash2,
  Users,
} from 'lucide-solid';
import {
  createArchiveCustomerMutation,
  createCustomersQuery,
  createDeleteCustomerMutation,
  type Customer,
  type CustomerAddressFilter,
  type CustomerCategory,
  type CustomerStatus,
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
  Text,
  toast,
  type ColumnDef,
} from '@/shared/components';
import { ProblemDetailsException } from '@/shared/APIs/types';
import { useStandardPagination } from '@/shared/hooks/useStandardPagination';
import { FilterChipList, FilterSection, MobileFilterButton, MobileFilterSheet } from '@/shared/components/ui/filter';

const CATEGORY_LABELS: Record<CustomerCategory, string> = {
  b2b: 'B2B',
  community: 'Komunitas',
  retail: 'Ritel',
};

function getDefaultAddress(customer: Customer) {
  return customer.addresses.find((a) => a.is_default) ?? customer.addresses[0];
}

export function CustomerListPage() {
  const navigate = useNavigate();

  const pagination = useStandardPagination({ storageKey: 'sewerp:customers:page-size' });
  const { page, setPage, perPage } = pagination;
  const [sortBy, setSortBy] = createSignal<'created_at' | 'name' | 'category' | 'status'>('created_at');
  const [sortDir, setSortDir] = createSignal<'asc' | 'desc'>('desc');
  const [search, setSearch] = createSignal('');
  const [statusFilter, setStatusFilter] = createSignal<CustomerStatus | 'all'>('all');
  const [categoryFilter, setCategoryFilter] = createSignal<CustomerCategory | 'all'>('all');
  const [addressFilter, setAddressFilter] = createSignal<CustomerAddressFilter>('all');
  const [hiddenColumns, setHiddenColumns] = createSignal<string[]>([]);
  const [filterOpen, setFilterOpen] = createSignal(false);

  const [deleteTarget, setDeleteTarget] = createSignal<Customer | null>(null);
  const [archiveTarget, setArchiveTarget] = createSignal<Customer | null>(null);

  const queryParams = createMemo(() => ({
    page: page(),
    per_page: perPage(),
    search: search() || undefined,
    status: statusFilter(),
    category: categoryFilter(),
    address_type: addressFilter(),
    sort_by: sortBy(),
    sort_dir: sortDir(),
  }));

  const customersQuery = createCustomersQuery(queryParams);
  const archiveMutation = createArchiveCustomerMutation();
  const deleteMutation = createDeleteCustomerMutation();

  const isFieldVisible = (key: string) => !hiddenColumns().includes(key);

  const hasActiveFilters = () =>
    Boolean(search().trim() || statusFilter() !== 'all' || categoryFilter() !== 'all' || addressFilter() !== 'all');

  const resetFilters = () => {
    setSearch('');
    setStatusFilter('all');
    setCategoryFilter('all');
    setAddressFilter('all');
    setPage(1);
  };

  const filterCount = () =>
    (statusFilter() !== 'all' ? 1 : 0) + (categoryFilter() !== 'all' ? 1 : 0) + (addressFilter() !== 'all' ? 1 : 0);

  const filterChips = () => {
    const chips: { label: string; onRemove: () => void }[] = [];
    if (statusFilter() !== 'all') {
      const label =
        { active: 'Aktif', archived: 'Diarsipkan', blacklisted: 'Daftar Hitam' }[statusFilter() as string] ??
        statusFilter();
      chips.push({
        label: `Status: ${label}`,
        onRemove: () => {
          setStatusFilter('all');
          setPage(1);
        },
      });
    }
    if (categoryFilter() !== 'all') {
      const label =
        { b2b: 'B2B', community: 'Komunitas', retail: 'Ritel' }[categoryFilter() as string] ?? categoryFilter();
      chips.push({
        label: `Kategori: ${label}`,
        onRemove: () => {
          setCategoryFilter('all');
          setPage(1);
        },
      });
    }
    if (addressFilter() !== 'all') {
      chips.push({
        label: addressFilter() === 'multi' ? 'Multi Alamat' : 'Alamat Tunggal',
        onRemove: () => {
          setAddressFilter('all');
          setPage(1);
        },
      });
    }
    return chips;
  };

  const handleConfirmArchive = async () => {
    const target = archiveTarget();
    if (!target) return;
    const willArchive = target.status !== 'archived';
    try {
      await archiveMutation.mutateAsync({ id: target.id, archived: willArchive });
      toast.success(
        willArchive
          ? `Pelanggan "${target.name}" berhasil diarsipkan.`
          : `Pelanggan "${target.name}" berhasil dipulihkan.`
      );
      setArchiveTarget(null);
    } catch (err) {
      if (err instanceof ProblemDetailsException) {
        toast.fromProblemDetails(err.problem);
      } else {
        toast.error('Gagal memperbarui status arsip pelanggan.');
      }
    }
  };

  const handleConfirmDelete = async () => {
    const target = deleteTarget();
    if (!target) return;
    try {
      await deleteMutation.mutateAsync(target.id);
      toast.success(`Pelanggan "${target.name}" berhasil dihapus.`);
      setDeleteTarget(null);
    } catch (err) {
      if (err instanceof ProblemDetailsException) {
        toast.fromProblemDetails(err.problem);
      } else {
        toast.error('Gagal menghapus pelanggan.');
      }
    }
  };

  const columns: ColumnDef<Customer>[] = [
    {
      key: 'name',
      header: 'Pelanggan',
      sortable: true,
      cell: (row) => (
        <div class="min-w-0">
          <div class="font-semibold text-[#131B14] truncate">{row.name}</div>
          <Show when={row.notes}>
            <div class="text-xs text-[#5F6F62] truncate max-w-[220px]">{row.notes}</div>
          </Show>
        </div>
      ),
    },
    {
      key: 'phone',
      header: 'Telepon / WA',
      sortable: true,
      cell: (row) => (
        <div class="flex items-center gap-1.5 text-sm text-[#131B14] font-mono tabular-nums">
          <Phone class="w-3.5 h-3.5 text-[#5F6F62] shrink-0" />
          <span>{row.phone}</span>
        </div>
      ),
    },
    {
      key: 'email',
      header: 'Email',
      sortable: true,
      cell: (row) => <span class="text-sm text-[#435246] truncate block max-w-[200px]">{row.email || '-'}</span>,
    },
    {
      key: 'category',
      header: 'Kategori',
      sortable: true,
      cell: (row) => (
        <span class="inline-flex items-center px-2.5 h-6 rounded-full text-xs font-semibold bg-matcha-50 text-matcha-800 ring-1 ring-matcha-200">
          {CATEGORY_LABELS[row.category]}
        </span>
      ),
    },
    {
      key: 'defaultAddress',
      header: 'Alamat Utama',
      accessorFn: (row) => {
        const def = getDefaultAddress(row);
        return def ? `${def.city}, ${def.province}` : '-';
      },
      cell: (row) => {
        const def = getDefaultAddress(row);
        return (
          <Show when={def} fallback={<span class="text-[#5F6F62]">-</span>}>
            {(addr) => (
              <div class="min-w-0 max-w-[240px]">
                <div class="text-xs font-semibold text-[#131B14] truncate">
                  {addr().label} • {addr().city}
                </div>
                <div class="text-xs text-[#5F6F62] truncate">{addr().street}</div>
              </div>
            )}
          </Show>
        );
      },
    },
    {
      key: 'addressCount',
      header: 'Jml Alamat',
      align: 'center',
      numeric: true,
      accessorFn: (row) => row.addresses.length,
      cell: (row) => (
        <span class="inline-flex items-center gap-1 text-xs font-mono tabular-nums font-semibold text-[#435246]">
          <MapPin class="w-3.5 h-3.5 text-matcha-600" />
          {row.addresses.length}
        </span>
      ),
    },
    {
      key: 'status',
      header: 'Status',
      sortable: true,
      cell: (row) => <StatusBadge domain="customer" status={row.status} />,
    },
    {
      key: 'actions',
      header: 'Aksi',
      align: 'right',
      cell: (row) => {
        const isArchived = row.status === 'archived';
        return (
          <div class="inline-flex items-center justify-end gap-1.5" onClick={(e) => e.stopPropagation()}>
            <Can permission="crm.customer.update">
              <Button
                variant="outline"
                size="sm"
                aria-label={`Edit ${row.name}`}
                leftIcon={<Edit3 class="w-3.5 h-3.5" />}
                onClick={(e) => {
                  e.stopPropagation();
                  navigate(`/customers/${row.id}/edit`);
                }}
              >
                Edit
              </Button>
            </Can>
            <Can permission="crm.customer.update">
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
            <Can permission="crm.customer.delete">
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
      <div class="space-y-5 min-w-0">
        {/* Header */}
        <div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-3">
          <div class="min-w-0">
            <Heading level={1} class="flex items-center gap-2">
              <Users class="w-6 h-6 text-matcha-600 shrink-0" />
              <span>Pelanggan</span>
            </Heading>
            <Text variant="caption" class="mt-0.5">
              Kelola data pelanggan, multi-alamat pengiriman, dan status kemitraan.
            </Text>
          </div>
          <Can permission="crm.customer.create">
            <Button
              variant="primary"
              size="md"
              leftIcon={<Plus class="w-4 h-4" />}
              onClick={() => navigate('/customers/new')}
            >
              Buat Pelanggan
            </Button>
          </Can>
        </div>

        {/* 1000-row cap notice */}
        <Show when={customersQuery.data?.meta?.truncated}>
          <div class="acrylic-tint-matcha rounded-2xl px-4 py-2.5 text-xs text-matcha-900">
            Menampilkan maksimal 1.000 data teratas. Gunakan pencarian atau filter untuk mempersempit hasil.
          </div>
        </Show>

        {/* DataTable (Desktop Table + Mobile AdaptiveCard + Search + Column Toggle) */}
        <DataTable
          data={customersQuery.data?.data ?? []}
          columns={columns}
          loading={customersQuery.isPending}
          error={customersQuery.error}
          onRetry={() => void customersQuery.refetch()}
          searchable
          searchValue={search()}
          onSearchChange={(q) => {
            setSearch(q);
            setPage(1);
          }}
          searchPlaceholder="Cari nama pelanggan..."
          sortBy={sortBy()}
          sortDir={sortDir()}
          onSort={(key) => {
            const allowed = ['name', 'category', 'status', 'created_at'] as const;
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
          pagination={pagination.tableProps(customersQuery.data?.meta)}
          onRowClick={(row) => navigate(`/customers/${row.id}`)}
          ariaLabel="Daftar Pelanggan"
          mobileToolbar={
            <div class="space-y-2">
              <MobileFilterButton count={filterCount()} onClick={() => setFilterOpen(true)} />
              <FilterChipList
                chips={filterChips()}
                onClearAll={() => {
                  setStatusFilter('all');
                  setCategoryFilter('all');
                  setAddressFilter('all');
                  setPage(1);
                }}
              />
            </div>
          }
          toolbar={
            <div class="hidden md:flex flex-wrap items-center gap-2">
              <Select
                aria-label="Filter Status"
                value={statusFilter()}
                onChange={(e) => {
                  setStatusFilter(e.currentTarget.value as CustomerStatus | 'all');
                  setPage(1);
                }}
                options={[
                  { value: 'all', label: 'Semua Status' },
                  { value: 'active', label: 'Aktif' },
                  { value: 'archived', label: 'Diarsipkan' },
                  { value: 'blacklisted', label: 'Daftar Hitam' },
                ]}
                class="w-36"
              />
              <Select
                aria-label="Filter Kategori"
                value={categoryFilter()}
                onChange={(e) => {
                  setCategoryFilter(e.currentTarget.value as CustomerCategory | 'all');
                  setPage(1);
                }}
                options={[
                  { value: 'all', label: 'Semua Kategori' },
                  { value: 'b2b', label: 'B2B' },
                  { value: 'community', label: 'Komunitas' },
                  { value: 'retail', label: 'Ritel' },
                ]}
                class="w-40"
              />
              <Select
                aria-label="Filter Alamat"
                value={addressFilter()}
                onChange={(e) => {
                  setAddressFilter(e.currentTarget.value as CustomerAddressFilter);
                  setPage(1);
                }}
                options={[
                  { value: 'all', label: 'Semua Alamat' },
                  { value: 'multi', label: 'Multi Alamat (>1)' },
                  { value: 'single', label: 'Alamat Tunggal' },
                ]}
                class="w-40"
              />
              <Show when={filterCount() > 0}>
                <Button
                  variant="ghost"
                  size="sm"
                  leftIcon={<RotateCcw class="w-3.5 h-3.5" />}
                  onClick={() => {
                    setStatusFilter('all');
                    setCategoryFilter('all');
                    setAddressFilter('all');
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
              icon={<Users class="w-6 h-6" />}
              title="Tidak Ada Pelanggan"
              description={
                hasActiveFilters()
                  ? 'Tidak ada data pelanggan yang sesuai dengan pencarian atau filter Anda.'
                  : 'Belum ada data pelanggan. Tambahkan pelanggan pertama Anda.'
              }
              actionLabel={hasActiveFilters() ? 'Reset Filter' : 'Buat Pelanggan'}
              onAction={hasActiveFilters() ? resetFilters : () => navigate('/customers/new')}
            />
          }
          renderMobileCard={(row) => {
            const defAddr = getDefaultAddress(row);
            const isArchived = row.status === 'archived';
            return (
              <AdaptiveCard
                interactive
                onClick={() => navigate(`/customers/${row.id}`)}
                header={
                  <div class="flex items-start justify-between gap-2 min-w-0">
                    <div class="min-w-0">
                      <Show when={isFieldVisible('name')}>
                        <div class="font-semibold text-[#131B14] text-sm truncate">{row.name}</div>
                      </Show>
                    </div>
                    <Show when={isFieldVisible('status')}>
                      <StatusBadge domain="customer" status={row.status} />
                    </Show>
                  </div>
                }
                footer={
                  <Show when={isFieldVisible('actions')}>
                    <div class="flex flex-wrap items-center justify-end gap-1.5" onClick={(e) => e.stopPropagation()}>
                      <Can permission="crm.customer.update">
                        <Button
                          variant="outline"
                          size="sm"
                          iconOnlyOnMobile
                          aria-label={`Edit ${row.name}`}
                          leftIcon={<Edit3 class="w-3.5 h-3.5" />}
                          onClick={(e) => {
                            e.stopPropagation();
                            navigate(`/customers/${row.id}/edit`);
                          }}
                        >
                          Edit
                        </Button>
                      </Can>
                      <Can permission="crm.customer.update">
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
                      <Can permission="crm.customer.delete">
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
                  <Show when={isFieldVisible('phone')}>
                    <div class="flex items-center gap-1.5 font-mono tabular-nums">
                      <Phone class="w-3.5 h-3.5 text-[#5F6F62] shrink-0" />
                      <span>{row.phone}</span>
                    </div>
                  </Show>
                  <Show when={isFieldVisible('email') && row.email}>
                    <div class="flex items-center gap-1.5 truncate">
                      <Mail class="w-3.5 h-3.5 text-[#5F6F62] shrink-0" />
                      <span class="truncate">{row.email}</span>
                    </div>
                  </Show>
                  <Show when={isFieldVisible('defaultAddress') ? defAddr : undefined}>
                    {(addr) => (
                      <div class="flex items-start gap-1.5">
                        <MapPin class="w-3.5 h-3.5 text-matcha-600 shrink-0 mt-0.5" />
                        <span class="line-clamp-2">
                          {addr().label}: {addr().street}, {addr().city}
                        </span>
                      </div>
                    )}
                  </Show>
                  <div class="flex items-center gap-2 pt-1">
                    <Show when={isFieldVisible('category')}>
                      <span class="px-2 py-0.5 rounded-full bg-matcha-50 text-matcha-800 font-semibold">
                        {CATEGORY_LABELS[row.category]}
                      </span>
                    </Show>
                    <Show when={isFieldVisible('addressCount')}>
                      <span class="text-[#5F6F62] tabular-nums">{row.addresses.length} alamat</span>
                    </Show>
                  </div>
                </div>
              </AdaptiveCard>
            );
          }}
        />
      </div>

      {/* Modal Konfirmasi Archive / Restore */}
      <AdaptiveSheetModal
        isOpen={Boolean(archiveTarget())}
        onClose={() => setArchiveTarget(null)}
        title={archiveTarget()?.status === 'archived' ? 'Pulihkan Pelanggan' : 'Arsipkan Pelanggan'}
        size="sm"
      >
        <ModalBody class="p-0">
          <Text variant="body">
            {archiveTarget()?.status === 'archived'
              ? `Aktifkan kembali pelanggan "${archiveTarget()?.name}"?`
              : `Arsipkan pelanggan "${archiveTarget()?.name}"? Data tetap tersimpan dan dapat dipulihkan kapan saja.`}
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

      {/* Modal Konfirmasi Delete */}
      <AdaptiveSheetModal
        isOpen={Boolean(deleteTarget())}
        onClose={() => setDeleteTarget(null)}
        title="Hapus Pelanggan"
        size="sm"
      >
        <ModalBody class="p-0">
          <Text variant="body">
            Apakah Anda yakin ingin menghapus pelanggan <strong class="text-[#131B14]">{deleteTarget()?.name}</strong>?
            Tindakan ini tidak dapat dibatalkan.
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
          setStatusFilter('all');
          setCategoryFilter('all');
          setAddressFilter('all');
          setPage(1);
        }}
      >
        <FilterSection title="Status">
          <Select
            aria-label="Filter Status"
            value={statusFilter()}
            onChange={(e) => {
              setStatusFilter(e.currentTarget.value as CustomerStatus | 'all');
              setPage(1);
            }}
            options={[
              { value: 'all', label: 'Semua Status' },
              { value: 'active', label: 'Aktif' },
              { value: 'archived', label: 'Diarsipkan' },
              { value: 'blacklisted', label: 'Daftar Hitam' },
            ]}
          />
        </FilterSection>
        <FilterSection title="Kategori">
          <Select
            aria-label="Filter Kategori"
            value={categoryFilter()}
            onChange={(e) => {
              setCategoryFilter(e.currentTarget.value as CustomerCategory | 'all');
              setPage(1);
            }}
            options={[
              { value: 'all', label: 'Semua Kategori' },
              { value: 'b2b', label: 'B2B' },
              { value: 'community', label: 'Komunitas' },
              { value: 'retail', label: 'Ritel' },
            ]}
          />
        </FilterSection>
        <FilterSection title="Alamat">
          <Select
            aria-label="Filter Alamat"
            value={addressFilter()}
            onChange={(e) => {
              setAddressFilter(e.currentTarget.value as CustomerAddressFilter);
              setPage(1);
            }}
            options={[
              { value: 'all', label: 'Semua Alamat' },
              { value: 'multi', label: 'Multi Alamat (>1)' },
              { value: 'single', label: 'Alamat Tunggal' },
            ]}
          />
        </FilterSection>
      </MobileFilterSheet>
    </AppShell>
  );
}
