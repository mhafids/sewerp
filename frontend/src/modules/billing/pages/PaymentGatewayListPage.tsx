import { Can } from '@/shared/components/guards/PermissionGuard';
import { createMemo, createSignal, Show } from 'solid-js';
import { useNavigate } from '@solidjs/router';
import { CreditCard, Power, PowerOff, RefreshCw, RotateCcw, BadgeCheck } from 'lucide-solid';
import {
  createPaymentGatewaysQuery,
  createUpdatePaymentGatewayStatusMutation,
  formatGatewayFeeLabel,
  type PaymentGateway,
  type PaymentGatewayChannel,
  type PaymentGatewayEnvironment,
  type PaymentGatewayFeeType,
  type PaymentGatewayStatus,
} from '@/shared/APIs';
import {
  AdaptiveCard,
  AppShell,
  Button,
  DataTable,
  EmptyState,
  Heading,
  Select,
  StatusBadge,
  Text,
  toast,
  type ColumnDef,
} from '@/shared/components';
import { useStandardPagination } from '@/shared/hooks/useStandardPagination';
import { FilterChipList, FilterSection, MobileFilterButton, MobileFilterSheet } from '@/shared/components/ui/filter';
import { formatDateTimeIndo } from '@/shared/utils/date';

function gatewayInitials(name: string): string {
  const parts = name.trim().split(/\s+/).filter(Boolean);
  const first = parts[0] ?? '';
  const second = parts[1] ?? '';
  if (first && second) return `${first.charAt(0)}${second.charAt(0)}`.toUpperCase();
  return name.slice(0, 2).toUpperCase();
}

export function PaymentGatewayListPage() {
  const navigate = useNavigate();
  const pagination = useStandardPagination({ storageKey: 'sewerp:payment-gateways:page-size' });

  const [search, setSearch] = createSignal('');
  const [channelFilter, setChannelFilter] = createSignal<PaymentGatewayChannel | 'all'>('all');
  const [feeTypeFilter, setFeeTypeFilter] = createSignal<PaymentGatewayFeeType | 'all'>('all');
  const [envFilter, setEnvFilter] = createSignal<PaymentGatewayEnvironment | 'all'>('all');
  const [statusFilter, setStatusFilter] = createSignal<PaymentGatewayStatus | 'all'>('all');
  const [sortBy, setSortBy] = createSignal<'name' | 'channel_type' | 'status' | 'updated_at'>('name');
  const [sortDir, setSortDir] = createSignal<'asc' | 'desc'>('asc');
  const [hiddenColumns, setHiddenColumns] = createSignal<string[]>([]);
  const [filterOpen, setFilterOpen] = createSignal(false);
  const [pendingStatusId, setPendingStatusId] = createSignal<string | null>(null);

  const queryParams = createMemo(() => ({
    page: pagination.page(),
    per_page: pagination.perPage(),
    search: search().trim() || undefined,
    channel_type: channelFilter(),
    fee_type: feeTypeFilter(),
    environment: envFilter(),
    status: statusFilter(),
    sort_by: sortBy(),
    sort_dir: sortDir(),
  }));

  const gatewaysQuery = createPaymentGatewaysQuery(queryParams);
  const statusMutation = createUpdatePaymentGatewayStatusMutation();

  const hasActiveFilters = () =>
    Boolean(
      search().trim() ||
      channelFilter() !== 'all' ||
      feeTypeFilter() !== 'all' ||
      envFilter() !== 'all' ||
      statusFilter() !== 'all'
    );

  const filterCount = () =>
    (channelFilter() !== 'all' ? 1 : 0) +
    (feeTypeFilter() !== 'all' ? 1 : 0) +
    (envFilter() !== 'all' ? 1 : 0) +
    (statusFilter() !== 'all' ? 1 : 0);
  const filterChips = () => {
    const chips: { label: string; onRemove: () => void }[] = [];
    if (channelFilter() !== 'all')
      chips.push({
        label: `Metode: ${channelFilter()}`,
        onRemove: () => {
          setChannelFilter('all');
          pagination.resetPage();
        },
      });
    if (feeTypeFilter() !== 'all')
      chips.push({
        label: `Biaya: ${feeTypeFilter()}`,
        onRemove: () => {
          setFeeTypeFilter('all');
          pagination.resetPage();
        },
      });
    if (envFilter() !== 'all')
      chips.push({
        label: envFilter() === 'sandbox' ? 'Mode Uji' : 'Siap Dipakai',
        onRemove: () => {
          setEnvFilter('all');
          pagination.resetPage();
        },
      });
    if (statusFilter() !== 'all')
      chips.push({
        label: `Status: ${statusFilter() === 'active' ? 'Aktif' : 'Nonaktif'}`,
        onRemove: () => {
          setStatusFilter('all');
          pagination.resetPage();
        },
      });
    return chips;
  };
  const resetFilters = () => {
    setSearch('');
    setChannelFilter('all');
    setFeeTypeFilter('all');
    setEnvFilter('all');
    setStatusFilter('all');
    pagination.resetPage();
  };

  const handleToggleStatus = async (gw: PaymentGateway) => {
    if (pendingStatusId() !== null) return;
    const nextStatus: PaymentGatewayStatus = gw.status === 'active' ? 'inactive' : 'active';
    setPendingStatusId(gw.id);
    try {
      await statusMutation.mutateAsync({ id: gw.id, input: { status: nextStatus } });
      toast.success(
        nextStatus === 'active'
          ? `Payment gateway "${gw.name}" diaktifkan.`
          : `Payment gateway "${gw.name}" dinonaktifkan.`
      );
    } catch {
      toast.error('Gagal memperbarui status pembayaran online.');
    } finally {
      setPendingStatusId(null);
    }
  };

  const columns: ColumnDef<PaymentGateway>[] = [
    {
      key: 'name',
      header: 'Pembayaran Online',
      sortable: true,
      cell: (row) => (
        <div class="flex items-center gap-3 min-w-0">
          <div class="w-9 h-9 rounded-xl bg-matcha-100 text-matcha-700 font-bold text-xs flex items-center justify-center shrink-0 ring-1 ring-matcha-200">
            <Show when={row.logo_url} fallback={gatewayInitials(row.name)}>
              <img
                src={row.logo_url}
                alt={`Logo ${row.name}`}
                class="w-full h-full object-contain rounded-xl p-1 bg-white"
                loading="lazy"
              />
            </Show>
          </div>
          <div class="min-w-0">
            <div class="font-semibold text-[#131B14] truncate">{row.name}</div>
            <div class="text-xs text-[#5F6F62] truncate">
              {row.provider}
              {row.settlement_sla ? ` • ${row.settlement_sla}` : ''}
            </div>
          </div>
        </div>
      ),
    },
    {
      key: 'channel_type',
      header: 'Metode',
      sortable: true,
      cell: (row) => <StatusBadge domain="gateway_channel" status={row.channel_type} />,
    },
    {
      key: 'fee',
      header: 'Biaya (Fee)',
      cell: (row) => <span class="text-xs font-mono font-semibold text-[#131B14]">{formatGatewayFeeLabel(row)}</span>,
    },
    {
      key: 'environment',
      header: 'Mode API',
      cell: (row) => (
        <StatusBadge
          domain="gateway_env"
          status={row.is_prod_ready && row.environment === 'production' ? 'production' : 'sandbox'}
        />
      ),
    },
    {
      key: 'status',
      header: 'Status',
      sortable: true,
      cell: (row) => <StatusBadge domain="payment_gateway" status={row.status} />,
    },
    {
      key: 'updated_at',
      header: 'Terakhir Diperbarui',
      sortable: true,
      cell: (row) => <span class="text-sm text-[#5F6F62] whitespace-nowrap">{formatDateTimeIndo(row.updated_at)}</span>,
    },
    {
      key: 'actions',
      header: 'Aksi',
      align: 'right',
      cell: (row) => {
        const isActive = row.status === 'active';
        return (
          <div class="inline-flex items-center justify-end" onClick={(e) => e.stopPropagation()}>
            <Can permission="billing.gateway.status">
              <Button
                variant={isActive ? 'outline' : 'primary'}
                size="sm"
                loading={pendingStatusId() === row.id}
                onClick={(e) => {
                  e.stopPropagation();
                  void handleToggleStatus(row);
                }}
              >
                {isActive ? 'Nonaktifkan' : 'Aktifkan'}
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
        <div class="flex flex-wrap items-start justify-between gap-3">
          <div>
            <Heading level={1} class="flex items-center gap-2">
              <CreditCard class="w-6 h-6 text-matcha-600 shrink-0" />
              <span>Pembayaran Online</span>
            </Heading>
            <Text variant="caption" class="mt-0.5">
              Kelola kanal payment gateway, biaya transaksi, kesiapan API Sandbox/Production, dan status aktif.
            </Text>
          </div>
          <Button
            variant="outline"
            leftIcon={<BadgeCheck class="w-4 h-4" />}
            onClick={() => navigate('/payment-gateways/belibayar')}
          >
            Kelola Belibayar
          </Button>
        </div>

        <DataTable
          data={gatewaysQuery.data?.data ?? []}
          columns={columns}
          loading={gatewaysQuery.isPending}
          error={gatewaysQuery.error}
          onRetry={() => void gatewaysQuery.refetch()}
          searchable
          searchValue={search()}
          onSearchChange={(q) => {
            setSearch(q);
            pagination.resetPage();
          }}
          searchPlaceholder="Cari nama pembayaran online..."
          sortBy={sortBy()}
          sortDir={sortDir()}
          onSort={(key) => {
            const allowed = ['name', 'channel_type', 'status', 'updated_at'] as const;
            const nextKey = (allowed as readonly string[]).includes(key) ? (key as (typeof allowed)[number]) : 'name';
            if (sortBy() === nextKey) {
              setSortDir((d) => (d === 'asc' ? 'desc' : 'asc'));
            } else {
              setSortBy(nextKey);
              setSortDir('asc');
            }
            pagination.resetPage();
          }}
          columnToggle
          hiddenColumns={hiddenColumns()}
          onHiddenColumnsChange={setHiddenColumns}
          onRowClick={(row) => navigate(`/payment-gateways/${row.id}`)}
          pagination={pagination.tableProps(gatewaysQuery.data?.meta)}
          mobileToolbar={
            <div class="space-y-2">
              <MobileFilterButton count={filterCount()} onClick={() => setFilterOpen(true)} />
              <FilterChipList
                chips={filterChips()}
                onClearAll={() => {
                  resetFilters();
                }}
              />
            </div>
          }
          toolbar={
            <div class="hidden md:flex flex-wrap items-center gap-2">
              <Select
                aria-label="Filter Metode"
                value={channelFilter()}
                onChange={(e) => {
                  setChannelFilter(e.currentTarget.value as PaymentGatewayChannel | 'all');
                  pagination.resetPage();
                }}
                options={[
                  { value: 'all', label: 'Semua Kanal' },
                  { value: 'qris', label: 'QRIS' },
                  { value: 'virtual_account', label: 'Rekening Virtual' },
                  { value: 'ewallet', label: 'Dompet Digital' },
                  { value: 'bank_transfer', label: 'Transfer Bank' },
                  { value: 'retail_outlet', label: 'Gerai Ritel' },
                  { value: 'credit_card', label: 'Kartu Kredit' },
                  { value: 'cash', label: 'Tunai' },
                ]}
                class="w-40"
              />
              <Select
                aria-label="Filter Tipe Biaya"
                value={feeTypeFilter()}
                onChange={(e) => {
                  setFeeTypeFilter(e.currentTarget.value as PaymentGatewayFeeType | 'all');
                  pagination.resetPage();
                }}
                options={[
                  { value: 'all', label: 'Semua Biaya' },
                  { value: 'none', label: 'Gratis / Tanpa Fee' },
                  { value: 'flat', label: 'Biaya Tetap' },
                  { value: 'percentage', label: 'Persentase (%)' },
                  { value: 'mixed', label: 'Campuran (% + Tetap)' },
                ]}
                class="w-44"
              />
              <Select
                aria-label="Filter Mode API"
                value={envFilter()}
                onChange={(e) => {
                  setEnvFilter(e.currentTarget.value as PaymentGatewayEnvironment | 'all');
                  pagination.resetPage();
                }}
                options={[
                  { value: 'all', label: 'Semua Mode API' },
                  { value: 'sandbox', label: 'Mode Uji' },
                  { value: 'production', label: 'Siap Dipakai' },
                ]}
                class="w-36"
              />
              <Select
                aria-label="Filter Status"
                value={statusFilter()}
                onChange={(e) => {
                  setStatusFilter(e.currentTarget.value as PaymentGatewayStatus | 'all');
                  pagination.resetPage();
                }}
                options={[
                  { value: 'all', label: 'Semua Status' },
                  { value: 'active', label: 'Aktif' },
                  { value: 'inactive', label: 'Nonaktif' },
                ]}
                class="w-36"
              />
              <Show when={hasActiveFilters()}>
                <Button variant="ghost" size="sm" leftIcon={<RotateCcw class="w-3.5 h-3.5" />} onClick={resetFilters}>
                  Reset
                </Button>
              </Show>
            </div>
          }
          empty={
            <EmptyState
              icon={<CreditCard class="w-6 h-6" />}
              title="Tidak Ada Layanan Pembayaran"
              description="Ubah kata kunci atau filter untuk menemukan layanan lain."
            />
          }
          renderMobileCard={(row) => (
            <AdaptiveCard
              interactive
              onClick={() => navigate(`/payment-gateways/${row.id}`)}
              header={
                <div class="flex items-start justify-between gap-2 w-full">
                  <div class="min-w-0">
                    <div class="font-semibold text-sm text-[#131B14] truncate">{row.name}</div>
                    <div class="text-xs text-[#5F6F62] truncate">{row.provider}</div>
                  </div>
                  <StatusBadge domain="payment_gateway" status={row.status} />
                </div>
              }
            >
              <div class="flex flex-wrap items-center gap-2 text-xs">
                <StatusBadge domain="gateway_channel" status={row.channel_type} />
                <StatusBadge
                  domain="gateway_env"
                  status={row.is_prod_ready && row.environment === 'production' ? 'production' : 'sandbox'}
                />
                <span class="font-mono font-semibold text-[#131B14]">Fee: {formatGatewayFeeLabel(row)}</span>
              </div>
              <div class="mt-3 flex items-center justify-end" onClick={(e) => e.stopPropagation()}>
                <Can permission="billing.gateway.status">
                  <Button
                    variant={row.status === 'active' ? 'outline' : 'primary'}
                    size="sm"
                    iconOnlyOnMobile
                    aria-label={
                      row.status === 'active' ? `Nonaktifkan gateway ${row.name}` : `Aktifkan gateway ${row.name}`
                    }
                    leftIcon={
                      row.status === 'active' ? <PowerOff class="w-3.5 h-3.5" /> : <Power class="w-3.5 h-3.5" />
                    }
                    loading={pendingStatusId() === row.id}
                    onClick={() => void handleToggleStatus(row)}
                  >
                    {row.status === 'active' ? 'Nonaktifkan' : 'Aktifkan'}
                  </Button>
                </Can>
              </div>
            </AdaptiveCard>
          )}
        />
      </div>

      <MobileFilterSheet
        isOpen={filterOpen()}
        onClose={() => setFilterOpen(false)}
        activeCount={filterCount()}
        onReset={() => resetFilters()}
      >
        <FilterSection title="Metode">
          <Select
            aria-label="Filter Metode"
            value={channelFilter()}
            onChange={(e) => {
              setChannelFilter(e.currentTarget.value as PaymentGatewayChannel | 'all');
              pagination.resetPage();
            }}
            options={[
              { value: 'all', label: 'Semua Metode' },
              { value: 'qris', label: 'QRIS' },
              { value: 'virtual_account', label: 'Rekening Virtual' },
              { value: 'ewallet', label: 'Dompet Digital' },
              { value: 'bank_transfer', label: 'Transfer Bank' },
              { value: 'retail_outlet', label: 'Gerai Ritel' },
              { value: 'credit_card', label: 'Kartu Kredit' },
              { value: 'cash', label: 'Tunai' },
            ]}
          />
        </FilterSection>
        <FilterSection title="Biaya">
          <Select
            aria-label="Filter Tipe Biaya"
            value={feeTypeFilter()}
            onChange={(e) => {
              setFeeTypeFilter(e.currentTarget.value as PaymentGatewayFeeType | 'all');
              pagination.resetPage();
            }}
            options={[
              { value: 'all', label: 'Semua Biaya' },
              { value: 'none', label: 'Gratis' },
              { value: 'flat', label: 'Biaya Tetap' },
              { value: 'percentage', label: 'Persentase (%)' },
              { value: 'mixed', label: 'Campuran (% + Tetap)' },
            ]}
          />
        </FilterSection>
        <FilterSection title="Mode">
          <Select
            aria-label="Filter Mode"
            value={envFilter()}
            onChange={(e) => {
              setEnvFilter(e.currentTarget.value as PaymentGatewayEnvironment | 'all');
              pagination.resetPage();
            }}
            options={[
              { value: 'all', label: 'Semua Mode' },
              { value: 'sandbox', label: 'Mode Uji' },
              { value: 'production', label: 'Siap Dipakai' },
            ]}
          />
        </FilterSection>
        <FilterSection title="Status">
          <Select
            aria-label="Filter Status"
            value={statusFilter()}
            onChange={(e) => {
              setStatusFilter(e.currentTarget.value as PaymentGatewayStatus | 'all');
              pagination.resetPage();
            }}
            options={[
              { value: 'all', label: 'Semua Status' },
              { value: 'active', label: 'Aktif' },
              { value: 'inactive', label: 'Nonaktif' },
            ]}
          />
        </FilterSection>
      </MobileFilterSheet>
    </AppShell>
  );
}
