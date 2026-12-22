import { Can } from '@/shared/components/guards/PermissionGuard';
import { createMemo, createSignal, Show } from 'solid-js';
import { useNavigate } from '@solidjs/router';
import { Archive, ArchiveRestore, Edit3, Layers, Plus, RefreshCw, RotateCcw, Trash2 } from 'lucide-solid';
import {
  createArchiveSurchargeMutation,
  createDeleteSurchargeMutation,
  createSurchargesQuery,
  type Surcharge,
  type SurchargeScope,
  type SurchargeStatus,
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
import { formatRupiah } from '@/shared/utils/currency';
import { useStandardPagination } from '@/shared/hooks/useStandardPagination';

export function SurchargeListPage() {
  const navigate = useNavigate();

  const pagination = useStandardPagination({ storageKey: 'sewerp:surcharges:page-size' });
  const { page, setPage, perPage } = pagination;
  const [sortBy, setSortBy] = createSignal<'created_at' | 'name' | 'scope' | 'amount' | 'status'>('created_at');
  const [sortDir, setSortDir] = createSignal<'asc' | 'desc'>('desc');
  const [search, setSearch] = createSignal('');
  const [scopeFilter, setScopeFilter] = createSignal<SurchargeScope | 'all'>('all');
  const [statusFilter, setStatusFilter] = createSignal<SurchargeStatus | 'all'>('all');
  const [hiddenColumns, setHiddenColumns] = createSignal<string[]>([]);
  const [deleteTarget, setDeleteTarget] = createSignal<Surcharge | null>(null);

  const queryParams = createMemo(() => ({
    page: page(),
    per_page: perPage(),
    search: search() || undefined,
    scope: scopeFilter(),
    status: statusFilter(),
    sort_by: sortBy(),
    sort_dir: sortDir(),
  }));

  const surchargesQuery = createSurchargesQuery(queryParams);
  const archiveMutation = createArchiveSurchargeMutation();
  const deleteMutation = createDeleteSurchargeMutation();

  const handleToggleArchive = async (s: Surcharge) => {
    const willArchive = s.status !== 'archived';
    try {
      await archiveMutation.mutateAsync({ id: s.id, archived: willArchive });
      toast.success(
        willArchive
          ? `Biaya tambahan "${s.name}" diarsipkan.`
          : `Biaya tambahan "${s.name}" dipulihkan.`
      );
    } catch {
      toast.error('Gagal memperbarui status arsip.');
    }
  };

  const handleConfirmDelete = async () => {
    const target = deleteTarget();
    if (!target) return;
    try {
      await deleteMutation.mutateAsync(target.id);
      toast.success(`Biaya tambahan "${target.name}" berhasil dihapus.`);
      setDeleteTarget(null);
    } catch {
      toast.error('Gagal menghapus biaya tambahan.');
    }
  };

  const hasActiveFilters = () =>
    Boolean(search().trim() || scopeFilter() !== 'all' || statusFilter() !== 'all');

  const columns: ColumnDef<Surcharge>[] = [
    {
      key: 'name',
      header: 'Nama Biaya Tambahan',
      cell: (row) => (
        <div class="min-w-0">
          <div class="font-semibold text-[#131B14] truncate">{row.name}</div>
          <Show when={row.description}>
            <div class="text-xs text-[#5F6F62] truncate max-w-[260px]">{row.description}</div>
          </Show>
        </div>
      ),
    },
    {
      key: 'scope',
      header: 'Scope',
      cell: (row) => <StatusBadge domain="surcharge_scope" status={row.scope} />,
    },
    {
      key: 'amount',
      header: 'Nominal',
      numeric: true,
      cell: (row) => (
        <span class="font-mono font-semibold tabular-nums text-[#131B14]">
          {formatRupiah(row.amount)}
        </span>
      ),
    },
    {
      key: 'status',
      header: 'Status',
      cell: (row) => <StatusBadge domain="surcharge" status={row.status} />,
    },
    {
      key: 'actions',
      header: 'Aksi',
      align: 'right',
      cell: (row) => {
        const isArchived = row.status === 'archived';
        return (
          <div
            class="inline-flex items-center justify-end gap-1.5"
            onClick={(e) => e.stopPropagation()}
          >
            <Can permission="crm.surcharge.update">
            <Button
              variant="outline"
              size="sm"
              leftIcon={<Edit3 class="w-3.5 h-3.5" />}
              onClick={(e) => {
                e.stopPropagation();
                navigate(`/surcharges/${row.id}/edit`);
              }}
            >
              Edit
            </Button>
            </Can>
            <Button
              variant="ghost"
              size="sm"
              leftIcon={
                isArchived ? (
                  <ArchiveRestore class="w-3.5 h-3.5" />
                ) : (
                  <Archive class="w-3.5 h-3.5" />
                )
              }
              onClick={(e) => {
                e.stopPropagation();
                void handleToggleArchive(row);
              }}
            >
              {isArchived ? 'Pulihkan' : 'Archive'}
            </Button>
            <Can permission="crm.surcharge.delete">
            <Button
              variant="danger"
              size="sm"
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
        <div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-3">
          <div class="min-w-0">
            <Heading level={1} class="flex items-center gap-2">
              <Layers class="w-6 h-6 text-matcha-600 shrink-0" />
              <span>Biaya tambahan</span>
            </Heading>
            <Text variant="caption" class="mt-0.5">
              Master global biaya tambahan untuk scope per_size, per_order, dan per_item.
            </Text>
          </div>
          <Can permission="crm.surcharge.create">
            <Button
              variant="primary"
              size="md"
              leftIcon={<Plus class="w-4 h-4" />}
              onClick={() => navigate('/surcharges/new')}
            >
              Tambah Biaya Tambahan
            </Button>
          </Can>
        </div>

        <DataTable
          data={surchargesQuery.data?.data ?? []}
          columns={columns}
          loading={surchargesQuery.isPending}
          error={surchargesQuery.error}
          onRetry={() => void surchargesQuery.refetch()}
          searchable
          searchValue={search()}
          onSearchChange={(q) => {
            setSearch(q);
            setPage(1);
          }}
          searchPlaceholder="Cari nama biaya tambahan..."
          sortBy={sortBy()}
          sortDir={sortDir()}
          onSort={(key) => {
            const allowed = ['name', 'scope', 'amount', 'status', 'created_at'] as const;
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
          onRowClick={(row) => navigate(`/surcharges/${row.id}`)}
          pagination={pagination.tableProps(surchargesQuery.data?.meta)}
          toolbar={
            <div class="flex flex-wrap items-center gap-2">
              <Button
                variant="ghost"
                size="sm"
                leftIcon={<RefreshCw class={`w-3.5 h-3.5 ${surchargesQuery.isFetching ? 'animate-spin' : ''}`} />}
                disabled={surchargesQuery.isFetching}
                onClick={() => void surchargesQuery.refetch()}
              >
                Muat Ulang
              </Button>
              <Select
                aria-label="Filter Scope"
                value={scopeFilter()}
                onChange={(e) => {
                  setScopeFilter(e.currentTarget.value as SurchargeScope | 'all');
                  setPage(1);
                }}
                options={[
                  { value: 'all', label: 'Semua Scope' },
                  { value: 'per_size', label: 'Per Size' },
                  { value: 'per_order', label: 'Per Order' },
                  { value: 'per_item', label: 'Per Item' },
                ]}
                class="w-36"
              />
              <Select
                aria-label="Filter Status"
                value={statusFilter()}
                onChange={(e) => {
                  setStatusFilter(e.currentTarget.value as SurchargeStatus | 'all');
                  setPage(1);
                }}
                options={[
                  { value: 'all', label: 'Semua Status' },
                  { value: 'active', label: 'Aktif' },
                  { value: 'archived', label: 'Diarsipkan' },
                ]}
                class="w-36"
              />
              <Show when={hasActiveFilters()}>
                <Button
                  variant="ghost"
                  size="sm"
                  leftIcon={<RotateCcw class="w-3.5 h-3.5" />}
                  onClick={() => {
                    setSearch('');
                    setScopeFilter('all');
                    setStatusFilter('all');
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
              icon={<Layers class="w-6 h-6" />}
              title="Belum Ada Biaya Tambahan"
              description="Tambahkan master biaya tambahan global untuk digunakan di daftar harga dan pesanan."
              actionLabel="Tambah Biaya Tambahan"
              onAction={() => navigate('/surcharges/new')}
            />
          }
          renderMobileCard={(row) => (
            <AdaptiveCard
              interactive
              onClick={() => navigate(`/surcharges/${row.id}`)}
              header={
                <div class="flex items-start justify-between gap-2">
                  <div>
                    <div class="font-semibold text-sm text-[#131B14]">{row.name}</div>
                  </div>
                  <StatusBadge domain="surcharge" status={row.status} />
                </div>
              }
              footer={
                <div
                  class="flex items-center justify-end gap-1.5"
                  onClick={(e) => e.stopPropagation()}
                >
                  <Can permission="crm.surcharge.update">
                  <Button
                    variant="outline"
                    size="sm"
                    iconOnlyOnMobile
                    aria-label={`Edit ${row.name}`}
                    leftIcon={<Edit3 class="w-3.5 h-3.5" />}
                    onClick={(e) => {
                      e.stopPropagation();
                      navigate(`/surcharges/${row.id}/edit`);
                    }}
                  >
                    Edit
                  </Button>
                  </Can>
                  <Can permission="crm.surcharge.delete">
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
              }
            >
              <div class="flex items-center justify-between text-xs">
                <StatusBadge domain="surcharge_scope" status={row.scope} />
                <span class="font-mono font-semibold text-[#131B14]">
                  {formatRupiah(row.amount)}
                </span>
              </div>
            </AdaptiveCard>
          )}
        />
      </div>

      {/* Delete Confirmation */}
      <AdaptiveSheetModal
        isOpen={Boolean(deleteTarget())}
        onClose={() => setDeleteTarget(null)}
        title="Hapus Biaya Tambahan"
        size="sm"
      >
        <ModalBody class="p-0">
          <Text variant="body">
            Apakah Anda yakin ingin menghapus biaya tambahan{' '}
            <strong class="text-[#131B14]">{deleteTarget()?.name}</strong>?
          </Text>
        </ModalBody>
        <ModalFooter class="px-0 pb-0 pt-3 mt-4">
          <Button variant="ghost" onClick={() => setDeleteTarget(null)}>
            Batal
          </Button>
          <Button
            variant="danger"
            loading={deleteMutation.isPending}
            onClick={() => void handleConfirmDelete()}
          >
            Hapus Permanen
          </Button>
        </ModalFooter>
      </AdaptiveSheetModal>
    </AppShell>
  );
}
