import { createMemo, createSignal, Show } from 'solid-js';
import {
  createAllShipmentsQuery,
  createSearchActiveCouriersQuery,
  type CourierServiceType,
  type CourierShipment,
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
  type ColumnDef,
} from '@/shared/components';
import { formatRupiah } from '@/shared/utils/currency';
import { formatDateIndo } from '@/shared/utils/date';
import { Image as ImageIcon, Printer, RefreshCw, RotateCcw, Truck } from 'lucide-solid';
import { ShipmentDetailModal } from '../components/ShipmentDetailModal';
import { useStandardPagination } from '@/shared/hooks/useStandardPagination';
import { FilterChipList, FilterSection, MobileFilterButton, MobileFilterSheet } from '@/shared/components/ui/filter';

export function ShipmentListPage() {
  const pagination = useStandardPagination({ storageKey: 'sewerp:shipments:page-size' });
  const { page, setPage, perPage } = pagination;
  const [search, setSearch] = createSignal('');
  const [dateFrom, setDateFrom] = createSignal('');
  const [dateTo, setDateTo] = createSignal('');
  const [courierFilter, setCourierFilter] = createSignal<string>('all');
  const [serviceTypeFilter, setServiceTypeFilter] = createSignal<CourierServiceType | 'all'>('all');
  const [ongoingOnly, setOngoingOnly] = createSignal(false);
  const [hiddenColumns, setHiddenColumns] = createSignal<string[]>([]);
  const [filterOpen, setFilterOpen] = createSignal(false);
  const [selectedShipment, setSelectedShipment] = createSignal<CourierShipment | null>(null);

  const hasActiveFilters = () =>
    Boolean(
      search().trim() ||
      dateFrom() ||
      dateTo() ||
      courierFilter() !== 'all' ||
      serviceTypeFilter() !== 'all' ||
      ongoingOnly()
    );

  const filterCount = () =>
    (dateFrom() ? 1 : 0) +
    (dateTo() ? 1 : 0) +
    (courierFilter() !== 'all' ? 1 : 0) +
    (serviceTypeFilter() !== 'all' ? 1 : 0) +
    (ongoingOnly() ? 1 : 0);
  const filterChips = () => {
    const chips: { label: string; onRemove: () => void }[] = [];
    if (dateFrom() || dateTo()) {
      chips.push({
        label: `${dateFrom() || '...'} s/d ${dateTo() || '...'}`,
        onRemove: () => {
          setDateFrom('');
          setDateTo('');
          setPage(1);
        },
      });
    }
    if (courierFilter() !== 'all') {
      chips.push({
        label: `Kurir: ${activeCouriersQuery.data?.find((c) => c.id === courierFilter())?.name ?? 'Dipilih'}`,
        onRemove: () => {
          setCourierFilter('all');
          setPage(1);
        },
      });
    }
    if (serviceTypeFilter() !== 'all') {
      chips.push({
        label: `Layanan: ${serviceTypeFilter()}`,
        onRemove: () => {
          setServiceTypeFilter('all');
          setPage(1);
        },
      });
    }
    if (ongoingOnly()) {
      chips.push({
        label: 'Sedang Dikirim',
        onRemove: () => {
          setOngoingOnly(false);
          setPage(1);
        },
      });
    }
    return chips;
  };
  const resetFilters = () => {
    setSearch('');
    setDateFrom('');
    setDateTo('');
    setCourierFilter('all');
    setServiceTypeFilter('all');
    setOngoingOnly(false);
    setPage(1);
  };

  const handleDateFromChange = (val: string) => {
    setDateFrom(val);
    if (val && dateTo() && val > dateTo()) {
      setDateTo(val);
    }
    setPage(1);
  };

  const handleDateToChange = (val: string) => {
    setDateTo(val);
    if (val && dateFrom() && val < dateFrom()) {
      setDateFrom(val);
    }
    setPage(1);
  };

  const queryParams = createMemo(() => ({
    page: page(),
    per_page: perPage(),
    search: search().trim() || undefined,
    date_from: dateFrom() || undefined,
    date_to: dateTo() || undefined,
    courier_id: courierFilter() !== 'all' ? courierFilter() : undefined,
    service_type: serviceTypeFilter(),
    ongoing_only: ongoingOnly(),
  }));

  const shipmentsQuery = createAllShipmentsQuery(queryParams);
  const activeCouriersQuery = createSearchActiveCouriersQuery();

  const columns: ColumnDef<CourierShipment>[] = [
    {
      key: 'order_number',
      header: 'Pesanan & Tanggal',
      sortable: false,
      cell: (s) => (
        <div>
          <a
            href={`/orders/${s.order_id ?? s.order_number}`}
            onClick={(e) => e.stopPropagation()}
            class="font-mono font-bold text-matcha-800 hover:underline"
          >
            #{s.order_number}
          </a>
          <div class="text-xs text-slate-500">{formatDateIndo(s.shipped_at)}</div>
        </div>
      ),
    },
    {
      key: 'recipient_name',
      header: 'Penerima & Tujuan',
      sortable: false,
      cell: (s) => (
        <div>
          <div class="font-semibold text-slate-900">{s.recipient_name}</div>
          <div class="text-xs text-slate-500 truncate max-w-xs">{s.destination}</div>
        </div>
      ),
    },
    {
      key: 'tracking_number',
      header: 'Kurir, Layanan & Resi',
      sortable: false,
      cell: (s) => (
        <div>
          <div class="font-semibold text-slate-800">
            {s.courier_name || s.delivery_method}
            {s.service_name ? ` — ${s.service_name}` : ''}
          </div>
          <div class="text-xs text-indigo-600 font-mono font-bold">{s.tracking_number || '-'}</div>
          <div class="mt-0.5 inline-flex items-center gap-1 text-[11px] text-slate-500">
            <ImageIcon class="w-3 h-3 text-matcha-600" />
            <span>{s.receipt_photos?.length ?? 0}/5 foto resi</span>
          </div>
        </div>
      ),
    },
    {
      key: 'packages',
      header: 'Koli / Ongkir',
      sortable: false,
      cell: (s) => (
        <div>
          <div class="text-xs font-semibold text-slate-800">{s.packages?.length || 1} koli</div>
          <div class="text-xs font-mono text-slate-500">{formatRupiah(s.shipping_cost || 0)}</div>
        </div>
      ),
    },
    {
      key: 'current_status',
      header: 'Status',
      sortable: false,
      cell: (s) => <StatusBadge domain="shipment" status={s.current_status} />,
    },
    {
      key: 'actions',
      header: 'Surat Jalan',
      align: 'right',
      cell: (s) => (
        <div class="inline-flex items-center justify-end whitespace-nowrap" onClick={(e) => e.stopPropagation()}>
          <a
            href={`/shipments/${s.id}/print/delivery-note`}
            target="_blank"
            class="inline-flex items-center gap-1 whitespace-nowrap px-3 py-1.5 text-xs font-semibold text-indigo-600 hover:text-indigo-800 hover:bg-indigo-50 rounded-lg transition"
          >
            Cetak Surat Jalan &rarr;
          </a>
        </div>
      ),
    },
  ];

  return (
    <AppShell>
      <div class="w-full space-y-5 min-w-0">
        <div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-3">
          <div class="min-w-0">
            <Heading level={1} class="flex items-center gap-2">
              <Truck class="w-6 h-6 text-matcha-600 shrink-0" />
              <span>Pengiriman</span>
            </Heading>
            <Text variant="caption" class="mt-0.5">
              Riwayat konsinyasi pengiriman barang jadi, layanan kurir, dan rincian koli/paket
            </Text>
          </div>
        </div>

        <DataTable
          data={shipmentsQuery.data?.data ?? []}
          columns={columns}
          loading={shipmentsQuery.isPending}
          error={shipmentsQuery.error}
          onRetry={() => void shipmentsQuery.refetch()}
          searchable
          searchValue={search()}
          onSearchChange={(q) => {
            setSearch(q);
            setPage(1);
          }}
          searchPlaceholder="Cari nama penerima, no. pesanan, atau no. resi..."
          columnToggle
          hiddenColumns={hiddenColumns()}
          onHiddenColumnsChange={setHiddenColumns}
          onRowClick={(s) => setSelectedShipment(s)}
          pagination={pagination.tableProps(shipmentsQuery.data?.meta)}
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
              <label class="inline-flex items-center gap-1.5 text-xs font-medium text-slate-600">
                <span>Dari</span>
                <input
                  type="date"
                  aria-label="Dari Tanggal"
                  value={dateFrom()}
                  max={dateTo() || undefined}
                  onInput={(e) => handleDateFromChange(e.currentTarget.value)}
                  class="h-10 px-2.5 rounded-xl border border-matcha-200 bg-white/90 text-xs text-slate-800 focus:outline-none focus:ring-2 focus:ring-matcha-500"
                />
              </label>
              <label class="inline-flex items-center gap-1.5 text-xs font-medium text-slate-600">
                <span>Sampai</span>
                <input
                  type="date"
                  aria-label="Sampai Tanggal"
                  value={dateTo()}
                  min={dateFrom() || undefined}
                  onInput={(e) => handleDateToChange(e.currentTarget.value)}
                  class="h-10 px-2.5 rounded-xl border border-matcha-200 bg-white/90 text-xs text-slate-800 focus:outline-none focus:ring-2 focus:ring-matcha-500"
                />
              </label>
              <Select
                aria-label="Filter Kurir"
                value={courierFilter()}
                onChange={(e) => {
                  setCourierFilter(e.currentTarget.value);
                  setPage(1);
                }}
                options={[
                  { value: 'all', label: 'Semua Kurir' },
                  ...(activeCouriersQuery.data ?? []).map((c) => ({
                    value: c.id,
                    label: c.name,
                  })),
                ]}
                class="w-36"
              />
              <Select
                aria-label="Filter Layanan"
                value={serviceTypeFilter()}
                onChange={(e) => {
                  setServiceTypeFilter(e.currentTarget.value as CourierServiceType | 'all');
                  setPage(1);
                }}
                options={[
                  { value: 'all', label: 'Semua Layanan' },
                  { value: 'regular', label: 'Reguler' },
                  { value: 'economy', label: 'Ekonomis' },
                  { value: 'next_day', label: 'Besok' },
                  { value: 'same_day', label: 'Hari yang Sama' },
                  { value: 'cargo', label: 'Kargo' },
                  { value: 'instant', label: 'Instan' },
                  { value: 'rail', label: 'Kereta' },
                ]}
                class="w-36"
              />
              <Select
                aria-label="Filter Status"
                value={ongoingOnly() ? 'ongoing' : 'all'}
                onChange={(e) => {
                  setOngoingOnly(e.currentTarget.value === 'ongoing');
                  setPage(1);
                }}
                options={[
                  { value: 'all', label: 'Semua Status' },
                  { value: 'ongoing', label: 'Sedang Dikirim' },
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
              icon={<Truck class="w-6 h-6" />}
              title={hasActiveFilters() ? 'Tidak Ada Pengiriman' : 'Belum Ada Pengiriman'}
              description={
                hasActiveFilters() ? 'Ubah kata kunci, tanggal, atau filter layanan.' : 'Belum ada pengiriman dibuat.'
              }
            />
          }
          renderMobileCard={(s) => (
            <AdaptiveCard
              interactive
              onClick={() => setSelectedShipment(s)}
              class="mobile-shipment-card bg-white"
              header={
                <div class="flex items-start justify-between gap-2 w-full">
                  <div>
                    <span class="font-bold text-slate-900 text-sm">{s.recipient_name}</span>
                    <div class="text-xs text-slate-400 mt-0.5">
                      #{s.order_number} &bull; {formatDateIndo(s.shipped_at)}
                    </div>
                  </div>
                  <StatusBadge domain="shipment" status={s.current_status} />
                </div>
              }
            >
              <div class="text-xs text-slate-600">
                <span class="text-slate-400 block">Tujuan:</span>
                <span class="line-clamp-2">{s.destination}</span>
              </div>
              <div class="grid grid-cols-2 gap-2 text-xs pt-2">
                <div>
                  <span class="text-slate-400 block">Ekspedisi &amp; Layanan:</span>
                  <span class="font-bold text-slate-800">
                    {s.courier_name || s.delivery_method}
                    {s.service_name ? ` — ${s.service_name}` : ''}
                  </span>
                </div>
                <div>
                  <span class="text-slate-400 block">Resi / Koli:</span>
                  <span class="font-mono font-bold text-indigo-600">
                    {s.tracking_number || '-'} ({s.packages?.length || 1} koli)
                  </span>
                  <div class="text-[11px] text-slate-500 mt-0.5">{s.receipt_photos?.length ?? 0}/5 foto resi</div>
                </div>
              </div>
              <div class="mt-3 pt-2 border-t border-slate-100" onClick={(e) => e.stopPropagation()}>
                <a
                  href={`/shipments/${s.id}/print/delivery-note`}
                  target="_blank"
                  class="w-full h-10 bg-teal-50 hover:bg-teal-100 text-teal-800 border border-teal-200 rounded-xl text-xs font-bold flex items-center justify-center gap-1.5 active:scale-95 transition whitespace-nowrap"
                >
                  <Printer class="w-4 h-4 text-teal-600" />
                  <span>Cetak Surat Jalan (3 Rangkap)</span>
                </a>
              </div>
            </AdaptiveCard>
          )}
        />
      </div>

      <ShipmentDetailModal
        shipment={selectedShipment()}
        onClose={() => setSelectedShipment(null)}
        onUpdated={(updated) => {
          setSelectedShipment(updated);
          void shipmentsQuery.refetch();
        }}
      />

      <MobileFilterSheet
        isOpen={filterOpen()}
        onClose={() => setFilterOpen(false)}
        activeCount={filterCount()}
        onReset={() => {
          resetFilters();
          setSearch('');
        }}
      >
        <FilterSection title="Tanggal Kirim">
          <div class="grid grid-cols-2 gap-2">
            <label class="text-xs font-medium text-[#5F6F62]">
              Dari
              <input
                type="date"
                value={dateFrom()}
                max={dateTo() || undefined}
                onInput={(e) => handleDateFromChange(e.currentTarget.value)}
                class="mt-1 w-full h-10 px-2.5 rounded-xl border border-slate-200 bg-white text-sm"
              />
            </label>
            <label class="text-xs font-medium text-[#5F6F62]">
              Sampai
              <input
                type="date"
                value={dateTo()}
                min={dateFrom() || undefined}
                onInput={(e) => handleDateToChange(e.currentTarget.value)}
                class="mt-1 w-full h-10 px-2.5 rounded-xl border border-slate-200 bg-white text-sm"
              />
            </label>
          </div>
        </FilterSection>
        <FilterSection title="Kurir">
          <Select
            aria-label="Filter Kurir"
            value={courierFilter()}
            onChange={(e) => {
              setCourierFilter(e.currentTarget.value);
              setPage(1);
            }}
            options={[
              { value: 'all', label: 'Semua Kurir' },
              ...(activeCouriersQuery.data ?? []).map((c) => ({ value: c.id, label: c.name })),
            ]}
          />
        </FilterSection>
        <FilterSection title="Layanan">
          <Select
            aria-label="Filter Layanan"
            value={serviceTypeFilter()}
            onChange={(e) => {
              setServiceTypeFilter(e.currentTarget.value as CourierServiceType | 'all');
              setPage(1);
            }}
            options={[
              { value: 'all', label: 'Semua Layanan' },
              { value: 'regular', label: 'Reguler' },
              { value: 'economy', label: 'Ekonomis' },
              { value: 'next_day', label: 'Besok' },
              { value: 'same_day', label: 'Hari yang Sama' },
              { value: 'cargo', label: 'Kargo' },
              { value: 'instant', label: 'Instan' },
              { value: 'rail', label: 'Kereta' },
            ]}
          />
        </FilterSection>
        <FilterSection title="Status">
          <Select
            aria-label="Filter Status"
            value={ongoingOnly() ? 'ongoing' : 'all'}
            onChange={(e) => {
              setOngoingOnly(e.currentTarget.value === 'ongoing');
              setPage(1);
            }}
            options={[
              { value: 'all', label: 'Semua Status' },
              { value: 'ongoing', label: 'Sedang Dikirim' },
            ]}
          />
        </FilterSection>
      </MobileFilterSheet>
    </AppShell>
  );
}
