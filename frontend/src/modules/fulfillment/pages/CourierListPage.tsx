import { Can } from '@/shared/components/guards/PermissionGuard';
import { createEffect, createMemo, createSignal, For, Show } from "solid-js";
import { useNavigate } from "@solidjs/router";
import { RefreshCw, Package, Power, PowerOff, RotateCcw, Truck } from "lucide-solid";
import {
  createCouriersQuery,
  createCourierOngoingCountsQuery,
  createUpdateCourierStatusMutation,
  createBiteshipSettingsQuery,
  createBiteshipStatusQuery,
  createSyncBiteshipCouriersMutation,
  createUpdateBiteshipSettingsMutation,
  type BiteshipOriginSettings,
  type Courier,
  type CourierServiceType,
  type CourierStatus,
} from "@/shared/APIs";
import { AdaptiveCard, AdaptiveSheetModal, AppShell, Button, DataTable, EmptyState, Heading, ModalBody, ModalFooter, Select, StatusBadge, Text, TextInput, toast, type ColumnDef } from "@/shared/components";
import { formatDateTimeIndo } from "@/shared/utils/date";
import { useStandardPagination } from "@/shared/hooks/useStandardPagination";
import { FilterChipList, FilterSection, MobileFilterButton, MobileFilterSheet } from "@/shared/components/ui/filter";

function courierInitials(name: string): string {
  const parts = name.replace(/[&.]/g, " ").trim().split(/\s+/);
  if (parts.length >= 2) {
    return (parts[0][0] + parts[1][0]).toUpperCase();
  }
  return name.slice(0, 2).toUpperCase();
}

function CourierLogo(props: { courier: Courier; size?: "sm" | "lg" }) {
  const sizeCls = () => (props.size === "lg" ? "w-12 h-12 text-base" : "w-9 h-9 text-xs");
  return (
    <div class={`rounded-xl bg-matcha-100 text-matcha-700 font-bold flex items-center justify-center shrink-0 ring-1 ring-matcha-200 ${sizeCls()}`} aria-hidden="true">
      <Show when={props.courier.logo_url} fallback={courierInitials(props.courier.name)}>
        <img src={props.courier.logo_url} alt={`Logo ${props.courier.name}`} class="w-full h-full object-contain rounded-xl p-1 bg-white" loading="lazy" />
      </Show>
    </div>
  );
}

export function CourierListPage() {
  const navigate = useNavigate();

  const pagination = useStandardPagination({ storageKey: "sewerp:couriers:page-size" });
  const { page, setPage, perPage } = pagination;
  const [sortBy, setSortBy] = createSignal<"name" | "type" | "status" | "updated_at">("updated_at");
  const [sortDir, setSortDir] = createSignal<"asc" | "desc">("desc");
  const [search, setSearch] = createSignal("");
  const [typeFilter, setTypeFilter] = createSignal<CourierServiceType | "all">("all");
  const [statusFilter, setStatusFilter] = createSignal<CourierStatus | "all">("all");
  const [hiddenColumns, setHiddenColumns] = createSignal<string[]>([]);
  const [filterOpen, setFilterOpen] = createSignal(false);
  const [pendingStatusId, setPendingStatusId] = createSignal<string | null>(null);
  const [isRefreshing, setIsRefreshing] = createSignal(false);
  const [biteshipModalOpen, setBiteshipModalOpen] = createSignal(false);
  const biteshipStatusQuery = createBiteshipStatusQuery();
  const biteshipSettingsQuery = createBiteshipSettingsQuery();
  const syncBiteshipMutation = createSyncBiteshipCouriersMutation();
  const updateBiteshipSettingsMutation = createUpdateBiteshipSettingsMutation();
  const [originName, setOriginName] = createSignal('');
  const [originPhone, setOriginPhone] = createSignal('');
  const [originEmail, setOriginEmail] = createSignal('');
  const [originAddress, setOriginAddress] = createSignal('');
  const [originNote, setOriginNote] = createSignal('');
  const [originPostal, setOriginPostal] = createSignal('');
  const [savingOrigin, setSavingOrigin] = createSignal(false);
  createEffect(() => {
    const s = biteshipSettingsQuery.data;
    if (!s) return;
    setOriginName(s.origin_contact_name ?? '');
    setOriginPhone(s.origin_contact_phone ?? '');
    setOriginEmail(s.origin_contact_email ?? '');
    setOriginAddress(s.origin_address ?? '');
    setOriginNote(s.origin_note ?? '');
    setOriginPostal(s.origin_postal_code ? String(s.origin_postal_code) : '');
  });
  const saveBiteshipOrigin = async () => {
    if (!originName().trim() || !originPhone().trim() || !originAddress().trim() || Number(originPostal()) < 10000) {
      toast.error('Lengkapi nama, telepon, alamat, dan kode pos asal.');
      return;
    }
    setSavingOrigin(true);
    try {
      const input: BiteshipOriginSettings = {
        origin_contact_name: originName().trim(),
        origin_contact_phone: originPhone().trim(),
        origin_contact_email: originEmail().trim() || undefined,
        origin_address: originAddress().trim(),
        origin_note: originNote().trim() || undefined,
        origin_postal_code: Number(originPostal()),
      };
      await updateBiteshipSettingsMutation.mutateAsync(input);
      toast.success('Alamat asal Biteship disimpan.');
    } catch (err: any) {
      toast.error(err?.problem?.detail || 'Gagal menyimpan alamat asal Biteship.');
    } finally {
      setSavingOrigin(false);
    }
  };
  const handleSyncBiteship = async () => {
    try {
      const res = await syncBiteshipMutation.mutateAsync();
      toast.success(`Sinkron ${res.synced} layanan dari ${(res as any).couriers ?? 0} kurir Biteship.`);
      await refreshLists();
    } catch (err: any) {
      toast.error(err?.problem?.detail || 'Gagal sinkron layanan Biteship.');
    }
  };

  const refreshLists = async () => {
    setIsRefreshing(true);
    try {
      await Promise.all([couriersQuery.refetch(), ongoingCountsQuery.refetch()]);
    } finally {
      setIsRefreshing(false);
    }
  };

  const queryParams = createMemo(() => ({
    page: page(),
    per_page: perPage(),
    search: search() || undefined,
    type: typeFilter(),
    status: statusFilter(),
    sort_by: sortBy(),
    sort_dir: sortDir(),
  }));

  const couriersQuery = createCouriersQuery(queryParams);
  const ongoingCountsQuery = createCourierOngoingCountsQuery();
  const statusMutation = createUpdateCourierStatusMutation();

  const ongoingCountOf = (courierId: string) => ongoingCountsQuery.data?.[courierId] ?? 0;

  const handleToggleStatus = async (courier: Courier) => {
    // Cegah klik ganda: satu toggle berjalan pada satu waktu.
    if (pendingStatusId() !== null) return;
    const nextStatus: CourierStatus = courier.status === "active" ? "inactive" : "active";
    setPendingStatusId(courier.id);
    try {
      await statusMutation.mutateAsync({
        id: courier.id,
        input: { status: nextStatus },
      });
      // Refresh deterministik: badge status, updated_at, dan jumlah pengiriman berjalan.
      await refreshLists();
      toast.success(nextStatus === "active" ? `Kurir "${courier.name}" diaktifkan.` : `Kurir "${courier.name}" dinonaktifkan.`);
    } catch {
      toast.error("Gagal memperbarui status kurir.");
    } finally {
      setPendingStatusId(null);
    }
  };

  const hasActiveFilters = () => Boolean(search().trim() || typeFilter() !== "all" || statusFilter() !== "all");
  const resetFilters = () => { setSearch(""); setTypeFilter("all"); setStatusFilter("all"); setPage(1); };
  const filterCount = () => (typeFilter() !== "all" ? 1 : 0) + (statusFilter() !== "all" ? 1 : 0);
  const filterChips = () => {
    const chips: { label: string; onRemove: () => void }[] = [];
    if (typeFilter() !== "all") chips.push({ label: `Layanan: ${typeFilter()}`, onRemove: () => { setTypeFilter("all"); setPage(1); } });
    if (statusFilter() !== "all") chips.push({ label: `Status: ${statusFilter() === "active" ? "Aktif" : "Nonaktif"}`, onRemove: () => { setStatusFilter("all"); setPage(1); } });
    return chips;
  };

  const columns: ColumnDef<Courier>[] = [
    {
      key: "logo",
      header: "Logo",
      sortable: false,
      width: "70px",
      skeletonShape: "avatar-text",
      cell: (row) => <CourierLogo courier={row} />,
    },
    {
      key: "name",
      header: "Nama Kurir",
      sortable: true,
      cell: (row) => (
        <div class="min-w-0">
          <div class="font-semibold text-[#131B14] truncate">{row.name}</div>
          <Show when={row.provider === "biteship"}>
            <div class="text-[11px] font-medium text-indigo-700">Provider: Biteship</div>
          </Show>
        </div>
      ),
    },
    {
      key: "type",
      header: "Paket Layanan",
      sortable: true,
      width: "280px",
      cell: (row) => {
        const types = () => {
          const svcs = row.services ?? [];
          if (svcs.length === 0) return [row.type];
          return Array.from(new Set(svcs.map((s) => s.service_type)));
        };
        return (
          <div class="flex flex-wrap items-center gap-2 py-0.5">
            <For each={types()}>
              {(t) => <StatusBadge domain="courier_type" status={t} />}
            </For>
          </div>
        );
      },
    },
    {
      key: "ongoing_shipments",
      header: "Pengiriman Berjalan",
      sortable: false,
      width: "180px",
      cell: (row) => {
        const count = ongoingCountOf(row.id);
        return (
          <span
            class={
              count > 0
                ? "inline-flex items-center gap-1.5 rounded-full bg-matcha-50 ring-1 ring-matcha-200 px-2.5 py-0.5 text-xs font-semibold text-matcha-800 whitespace-nowrap"
                : "inline-flex items-center gap-1.5 rounded-full bg-slate-100 ring-1 ring-slate-200 px-2.5 py-0.5 text-xs font-semibold text-slate-500 whitespace-nowrap"
            }
          >
            <Package class="w-3.5 h-3.5 shrink-0" />
            {count} orderan
          </span>
        );
      },
    },
    {
      key: "status",
      header: "Status",
      sortable: true,
      width: "120px",
      cell: (row) => <StatusBadge domain="courier" status={row.status} />,
    },
    {
      key: "updated_at",
      header: "Terakhir Diperbarui",
      sortable: true,
      width: "190px",
      cell: (row) => <span class="text-sm text-[#5F6F62] whitespace-nowrap">{formatDateTimeIndo(row.updated_at)}</span>,
    },
    {
      key: "actions",
      header: "Aksi",
      align: "right",
      width: "130px",
      cell: (row) => {
        const isActive = row.status === "active";
        return (
          <div class="inline-flex items-center justify-end" onClick={(e) => e.stopPropagation()}>
            <Can permission="fulfillment.courier.update">
            <Button
              variant={isActive ? "outline" : "primary"}
              size="sm"
              loading={pendingStatusId() === row.id}
              onClick={(e) => {
                e.stopPropagation();
                void handleToggleStatus(row);
              }}
            >
              {isActive ? "Nonaktifkan" : "Aktifkan"}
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
        {/* Page Header */}
        <div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-3">
          <div class="min-w-0">
            <Heading level={1} class="flex items-center gap-2">
              <Truck class="w-6 h-6 text-matcha-600 shrink-0" />
              <span>Kelola Kurir</span>
            </Heading>
            <Text variant="caption" class="mt-0.5">
              Kelola layanan kurir yang tersedia untuk pengiriman pesanan.
            </Text>
          </div>
          <Button variant="outline" onClick={() => setBiteshipModalOpen(true)}>
            Pengaturan Biteship
          </Button>
        </div>

        <DataTable
          data={couriersQuery.data?.data ?? []}
          columns={columns}
          loading={couriersQuery.isPending}
          error={couriersQuery.error}
          onRetry={() => void couriersQuery.refetch()}
          searchable
          searchValue={search()}
          onSearchChange={(q) => {
            setSearch(q);
            setPage(1);
          }}
          searchPlaceholder="Cari nama kurir..."
          sortBy={sortBy()}
          sortDir={sortDir()}
          onSort={(key) => {
            const allowed = ["name", "type", "status", "updated_at"] as const;
            const nextKey = (allowed as readonly string[]).includes(key) ? (key as (typeof allowed)[number]) : "updated_at";
            if (sortBy() === nextKey) {
              setSortDir((d) => (d === "asc" ? "desc" : "asc"));
            } else {
              setSortBy(nextKey);
              setSortDir("asc");
            }
            setPage(1);
          }}
          columnToggle
          hiddenColumns={hiddenColumns()}
          onHiddenColumnsChange={setHiddenColumns}
          onRowClick={(row) => navigate(`/couriers/${row.id}`)}
          pagination={pagination.tableProps(couriersQuery.data?.meta)}
          mobileToolbar={
            <div class="space-y-2">
              <MobileFilterButton count={filterCount()} onClick={() => setFilterOpen(true)} />
              <FilterChipList chips={filterChips()} onClearAll={() => { resetFilters(); }} />
            </div>
          }
          toolbar={
            <div class="hidden md:flex flex-wrap items-center gap-2">
              <Select
                aria-label="Filter Tipe Layanan Kurir"
                value={typeFilter()}
                onChange={(e) => {
                  setTypeFilter(e.currentTarget.value as CourierServiceType | "all");
                  setPage(1);
                }}
                options={[
                  { value: "all", label: "Semua Layanan" },
                  { value: "regular", label: "Reguler" },
                  { value: "economy", label: "Ekonomis" },
                  { value: "next_day", label: "Besok" },
                  { value: "same_day", label: "Hari yang Sama" },
                  { value: "cargo", label: "Kargo" },
                  { value: "instant", label: "Instan" },
                  { value: "rail", label: "Kereta" },
                ]}
                class="w-40"
              />
              <Select
                aria-label="Filter Status"
                value={statusFilter()}
                onChange={(e) => {
                  setStatusFilter(e.currentTarget.value as CourierStatus | "all");
                  setPage(1);
                }}
                options={[
                  { value: "all", label: "Semua Status" },
                  { value: "active", label: "Aktif" },
                  { value: "inactive", label: "Nonaktif" },
                ]}
                class="w-36"
              />
              <Show when={hasActiveFilters()}>
                <Button
                  variant="ghost"
                  size="sm"
                  leftIcon={<RotateCcw class="w-3.5 h-3.5" />}
                  onClick={() => {
                    setSearch("");
                    setTypeFilter("all");
                    setStatusFilter("all");
                    setPage(1);
                  }}
                >
                  Reset
                </Button>
              </Show>
            </div>
          }
          empty={<EmptyState icon={<Truck class="w-6 h-6" />} title="Tidak Ada Kurir Ditemukan" description="Coba ubah kata kunci pencarian atau filter tipe dan status kurir." />}
          renderMobileCard={(row) => (
            <AdaptiveCard
              interactive
              onClick={() => navigate(`/couriers/${row.id}`)}
              header={
                <div class="flex items-center gap-3 min-w-0">
                  <CourierLogo courier={row} />
                  <div class="min-w-0">
                    <div class="font-semibold text-sm text-[#131B14] truncate">{row.name}</div>
                    <StatusBadge domain="courier_type" status={row.type} class="mt-0.5" />
                  </div>
                </div>
              }
            >
              <div class="flex items-center justify-between text-xs">
                <span
                  class={
                    ongoingCountOf(row.id) > 0
                      ? "inline-flex items-center gap-1.5 rounded-full bg-matcha-50 ring-1 ring-matcha-200 px-2.5 py-0.5 font-semibold text-matcha-800"
                      : "inline-flex items-center gap-1.5 rounded-full bg-slate-100 ring-1 ring-slate-200 px-2.5 py-0.5 font-semibold text-slate-500"
                  }
                >
                  <Package class="w-3.5 h-3.5" />
                  {ongoingCountOf(row.id)} orderan berjalan
                </span>
                <StatusBadge domain="courier" status={row.status} />
              </div>
              <div class="mt-2 text-xs text-[#5F6F62]">Diperbarui {formatDateTimeIndo(row.updated_at)}</div>
              <div class="mt-3 flex items-center justify-end" onClick={(e) => e.stopPropagation()}>
                <Can permission="fulfillment.courier.update">
                <Button
                  variant={row.status === "active" ? "outline" : "primary"}
                  size="sm"
                  iconOnlyOnMobile
                  aria-label={
                    row.status === "active"
                      ? `Nonaktifkan kurir ${row.name}`
                      : `Aktifkan kurir ${row.name}`
                  }
                  leftIcon={
                    row.status === "active" ? (
                      <PowerOff class="w-3.5 h-3.5" />
                    ) : (
                      <Power class="w-3.5 h-3.5" />
                    )
                  }
                  loading={pendingStatusId() === row.id}
                  onClick={() => void handleToggleStatus(row)}
                >
                  {row.status === "active" ? "Nonaktifkan" : "Aktifkan"}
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
        onReset={() => { setSearch(""); setTypeFilter("all"); setStatusFilter("all"); setPage(1); }}
      >
        <FilterSection title="Layanan">
          <Select
            aria-label="Filter Tipe Layanan Kurir"
            value={typeFilter()}
            onChange={(e) => { setTypeFilter(e.currentTarget.value as CourierServiceType | "all"); setPage(1); }}
            options={[
              { value: "all", label: "Semua Layanan" },
              { value: "regular", label: "Reguler" },
              { value: "economy", label: "Ekonomis" },
              { value: "next_day", label: "Besok" },
              { value: "same_day", label: "Hari yang Sama" },
              { value: "cargo", label: "Kargo" },
              { value: "instant", label: "Instan" },
              { value: "rail", label: "Kereta" },
            ]}
          />
        </FilterSection>
        <FilterSection title="Status">
          <Select
            aria-label="Filter Status"
            value={statusFilter()}
            onChange={(e) => { setStatusFilter(e.currentTarget.value as CourierStatus | "all"); setPage(1); }}
            options={[
              { value: "all", label: "Semua Status" },
              { value: "active", label: "Aktif" },
              { value: "inactive", label: "Nonaktif" },
            ]}
          />
        </FilterSection>
      </MobileFilterSheet>
      <AdaptiveSheetModal
        isOpen={biteshipModalOpen()}
        onClose={() => setBiteshipModalOpen(false)}
        title="Provider Biteship"
        size="md"
      >
        <ModalBody class="p-0 space-y-4">
          <div class="rounded-xl border border-matcha-200 bg-matcha-50/40 p-3 text-sm">
            Status:{' '}
            <Show
              when={biteshipStatusQuery.data?.configured}
              fallback={<strong class="text-rose-600">Belum dikonfigurasi. Isi BITESHIP_API_KEY di env.</strong>}
            >
              <strong class="text-matcha-800">
                Terhubung ({biteshipStatusQuery.data?.mode === 'test' ? 'Sandbox' : 'Live'})
              </strong>
            </Show>
          </div>
          <p class="text-xs text-[#5F6F62]">
            Sinkron layanan akan menambahkan kurir yang tersedia di Biteship sebagai master kurir. Tandai layanan aktif di Biteship hanya untuk kurir yang sudah terpasang di dashboard Biteship.
          </p>
          <Button
            variant="outline"
            loading={syncBiteshipMutation.isPending}
            onClick={() => void handleSyncBiteship()}
          >
            Sinkron Kurir & Layanan Biteship
          </Button>
          <div class="rounded-xl border border-matcha-200/70 p-3 space-y-3">
            <div class="text-sm font-semibold text-[#131B14]">Alamat Asal Pengiriman</div>
            <div class="grid grid-cols-1 md:grid-cols-2 gap-3">
              <TextInput label="Nama Kontak Asal *" value={originName()} onInput={(e) => setOriginName(e.currentTarget.value)} />
              <TextInput label="Telepon Kontak Asal *" value={originPhone()} onInput={(e) => setOriginPhone(e.currentTarget.value)} />
              <TextInput label="Email Kontak Asal" value={originEmail()} onInput={(e) => setOriginEmail(e.currentTarget.value)} />
              <TextInput label="Kode Pos Asal *" value={originPostal()} onInput={(e) => setOriginPostal(e.currentTarget.value.replace(/[^0-9]/g, ''))} />
              <div class="md:col-span-2">
                <TextInput label="Alamat Asal *" value={originAddress()} onInput={(e) => setOriginAddress(e.currentTarget.value)} />
              </div>
              <div class="md:col-span-2">
                <TextInput label="Catatan Pickup" value={originNote()} onInput={(e) => setOriginNote(e.currentTarget.value)} />
              </div>
            </div>
          </div>
        </ModalBody>
        <ModalFooter class="px-0 pb-0 pt-3 mt-4">
          <Button variant="ghost" onClick={() => setBiteshipModalOpen(false)}>Tutup</Button>
          <Button variant="primary" loading={savingOrigin()} onClick={() => void saveBiteshipOrigin()}>
            Simpan Alamat Asal
          </Button>
        </ModalFooter>
      </AdaptiveSheetModal>
    </AppShell>
  );
}
