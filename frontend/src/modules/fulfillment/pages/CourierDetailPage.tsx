import { createEffect, createMemo, createSignal, For, Show } from 'solid-js';
import { useNavigate, useParams } from '@solidjs/router';
import { ArrowLeft, Boxes, Image as ImageIcon, MapPin, Package, Pencil, Plus, Truck } from 'lucide-solid';
import {
  createCourierDetailQuery,
  createCourierServiceMutation,
  createCourierShipmentsQuery,
  createUpdateCourierServiceMutation,
  createUpdateCourierServiceStatusMutation,
  createUpdateCourierStatusMutation,
  createBiteshipSettingsQuery,
  createBiteshipStatusQuery,
  createSyncBiteshipCouriersMutation,
  createUpdateBiteshipSettingsMutation,
  createUpdateCourierServiceBiteshipStatusMutation,
  type BiteshipOriginSettings,
  type CourierService,
  type CourierServiceType,
  type CourierShipment,
  type CourierStatus,
} from '@/shared/APIs';
import { ShipmentDetailModal } from '../components/ShipmentDetailModal';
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
  Select,
  ShimmerSkeleton,
  StatusBadge,
  Text,
  Textarea,
  TextInput,
  toast,
  type ColumnDef,
} from '@/shared/components';
import { formatDateTimeIndo } from '@/shared/utils/date';

function courierInitials(name: string): string {
  const parts = name.replace(/[&.]/g, ' ').trim().split(/\s+/);
  if (parts.length >= 2) {
    return (parts[0][0] + parts[1][0]).toUpperCase();
  }
  return name.slice(0, 2).toUpperCase();
}

export function CourierDetailPage() {
  const navigate = useNavigate();
  const params = useParams();

  const courierId = () => params.id;
  const courierQuery = createCourierDetailQuery(courierId);
  const shipmentsQuery = createCourierShipmentsQuery(courierId);
  const statusMutation = createUpdateCourierStatusMutation();
  const createServiceMutation = createCourierServiceMutation();
  const updateServiceMutation = createUpdateCourierServiceMutation();
  const toggleServiceStatusMutation = createUpdateCourierServiceStatusMutation();
  const biteshipStatusQuery = createBiteshipStatusQuery();
  const biteshipSettingsQuery = createBiteshipSettingsQuery();
  const syncBiteshipMutation = createSyncBiteshipCouriersMutation();
  const updateBiteshipSettingsMutation = createUpdateBiteshipSettingsMutation();
  const updateBiteshipServiceStatusMutation = createUpdateCourierServiceBiteshipStatusMutation();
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
  const setBiteshipServiceStatus = async (srv: CourierService, status: 'active' | 'inactive') => {
    setPendingServiceId(srv.id);
    try {
      await updateBiteshipServiceStatusMutation.mutateAsync({ courierId: courierId(), serviceId: srv.id, status });
      await courierQuery.refetch();
      toast.success(status === 'active' ? 'Kurir ditandai aktif di Biteship.' : 'Kurir ditandai belum aktif di Biteship.');
    } catch (err: any) {
      toast.error(err?.problem?.detail || 'Gagal mengubah status Biteship.');
    } finally {
      setPendingServiceId(null);
    }
  };

  const [pendingStatus, setPendingStatus] = createSignal(false);
  const [pendingServiceId, setPendingServiceId] = createSignal<string | null>(null);
  const [serviceFilter, setServiceFilter] = createSignal<string>('all');
  const [selectedShipment, setSelectedShipment] = createSignal<CourierShipment | null>(null);

  // Service modal state
  const [isServiceModalOpen, setIsServiceModalOpen] = createSignal(false);
  const [editingService, setEditingService] = createSignal<CourierService | null>(null);
  const [svcCode, setSvcCode] = createSignal('');
  const [svcName, setSvcName] = createSignal('');
  const [svcType, setSvcType] = createSignal<CourierServiceType>('regular');
  const [svcSlaLabel, setSvcSlaLabel] = createSignal('');
  const [svcDescription, setSvcDescription] = createSignal('');
  const [svcSaving, setSvcSaving] = createSignal(false);

  const openCreateService = () => {
    setEditingService(null);
    setSvcCode('');
    setSvcName('');
    setSvcType('regular');
    setSvcSlaLabel('');
    setSvcDescription('');
    setIsServiceModalOpen(true);
  };

  const openEditService = (srv: CourierService) => {
    setEditingService(srv);
    setSvcCode(srv.code);
    setSvcName(srv.name);
    setSvcType(srv.service_type);
    setSvcSlaLabel(srv.sla_label ?? '');
    setSvcDescription(srv.description ?? '');
    setIsServiceModalOpen(true);
  };

  const handleSaveService = async (e: Event) => {
    e.preventDefault();
    setSvcSaving(true);
    try {
      const target = editingService();
      if (target) {
        await updateServiceMutation.mutateAsync({
          courierId: courierId(),
          serviceId: target.id,
          input: {
            code: svcCode(),
            name: svcName(),
            service_type: svcType(),
            sla_label: svcSlaLabel() || undefined,
            status: target.status,
            description: svcDescription() || undefined,
          },
        });
        toast.success(`Layanan "${svcName()}" diperbarui.`);
      } else {
        await createServiceMutation.mutateAsync({
          courierId: courierId(),
          input: {
            code: svcCode(),
            name: svcName(),
            service_type: svcType(),
            sla_label: svcSlaLabel() || undefined,
            status: 'active',
            description: svcDescription() || undefined,
          },
        });
        toast.success(`Layanan "${svcName()}" ditambahkan.`);
      }
      setIsServiceModalOpen(false);
    } catch (err: any) {
      toast.error(err?.problem?.detail ?? 'Gagal menyimpan layanan kurir.');
    } finally {
      setSvcSaving(false);
    }
  };

  const handleToggleServiceStatus = async (srv: CourierService) => {
    if (pendingServiceId()) return;
    const nextStatus: CourierStatus = srv.status === 'active' ? 'inactive' : 'active';
    setPendingServiceId(srv.id);
    try {
      await toggleServiceStatusMutation.mutateAsync({
        courierId: courierId(),
        serviceId: srv.id,
        status: nextStatus,
      });
      toast.success(
        nextStatus === 'active'
          ? `Layanan "${srv.name}" diaktifkan.`
          : `Layanan "${srv.name}" dinonaktifkan.`
      );
    } catch {
      toast.error('Gagal memperbarui status layanan.');
    } finally {
      setPendingServiceId(null);
    }
  };

  const filteredShipments = createMemo(() => {
    const list = shipmentsQuery.data?.data ?? [];
    const sf = serviceFilter();
    if (sf === 'all') return list;
    return list.filter((s) => s.service_id === sf || s.service_code === sf);
  });

  const handleToggleStatus = async (courierStatus: CourierStatus, name: string) => {
    const nextStatus: CourierStatus = courierStatus === 'active' ? 'inactive' : 'active';
    setPendingStatus(true);
    try {
      await statusMutation.mutateAsync({ id: courierId(), input: { status: nextStatus } });
      toast.success(
        nextStatus === 'active'
          ? `Kurir "${name}" diaktifkan.`
          : `Kurir "${name}" dinonaktifkan.`
      );
    } catch {
      toast.error('Gagal memperbarui status kurir.');
    } finally {
      setPendingStatus(false);
    }
  };

  const shipmentColumns: ColumnDef<CourierShipment>[] = [
    {
      key: 'order_number',
      header: 'No. Pesanan',
      width: '160px',
      cell: (row) => <MonoCode code={row.order_number} />,
    },
    {
      key: 'recipient_name',
      header: 'Penerima',
      cell: (row) => <div class="font-medium text-[#131B14] truncate">{row.recipient_name}</div>,
    },
    {
      key: 'destination',
      header: 'Tujuan',
      width: '170px',
      cell: (row) => (
        <span class="inline-flex items-center gap-1.5 text-sm text-[#5F6F62]">
          <MapPin class="w-3.5 h-3.5 shrink-0 text-matcha-600" />
          {row.destination}
        </span>
      ),
    },
    {
      key: 'tracking_number',
      header: 'No. Resi & Bukti',
      width: '190px',
      cell: (row) => (
        <div>
          <MonoCode code={row.tracking_number || '-'} prefix="" />
          <div class="mt-0.5 inline-flex items-center gap-1 text-[11px] text-[#5F6F62]">
            <ImageIcon class="w-3 h-3 text-matcha-600" />
            <span>{row.receipt_photos?.length ?? 0}/5 foto resi</span>
          </div>
        </div>
      ),
    },
    {
      key: 'service',
      header: 'Layanan',
      width: '180px',
      cell: (row) => (
        <Show
          when={row.service_name || row.service_code}
          fallback={<span class="text-xs text-[#5F6F62]">—</span>}
        >
          <div class="flex flex-col gap-1">
            <span class="text-xs font-semibold text-[#131B14] truncate">
              {row.service_name || row.service_code}
            </span>
            <Show when={row.service_type}>
              <StatusBadge domain="courier_type" status={row.service_type!} />
            </Show>
          </div>
        </Show>
      ),
    },
    {
      key: 'packages',
      header: 'Koli / Paket',
      width: '140px',
      cell: (row) => {
        const pkgs = row.packages ?? [];
        const totalKg = (pkgs.reduce((acc, p) => acc + (p.weight_grams || 0), 0) / 1000).toFixed(1);
        return (
          <span class="inline-flex items-center gap-1.5 text-xs font-medium text-[#435246]">
            <Boxes class="w-3.5 h-3.5 text-matcha-600 shrink-0" />
            {pkgs.length || 1} koli{pkgs.length > 0 ? ` (${totalKg} kg)` : ''}
          </span>
        );
      },
    },
    {
      key: 'current_status',
      header: 'Status Terakhir',
      width: '180px',
      cell: (row) => <StatusBadge domain="shipment" status={row.current_status} />,
    },
    {
      key: 'current_status_at',
      header: 'Waktu Status',
      width: '190px',
      cell: (row) => (
        <span class="text-sm text-[#5F6F62] whitespace-nowrap">
          {formatDateTimeIndo(row.current_status_at)}
        </span>
      ),
    },
  ];

  return (
    <AppShell>
      <div class="w-full space-y-5 min-w-0">
        {/* Header */}
        <div class="flex flex-col sm:flex-row sm:items-center gap-3">
          <Button
            variant="outline"
            size="sm"
            leftIcon={<ArrowLeft class="w-4 h-4" />}
            onClick={() => navigate('/couriers')}
          >
            Kembali
          </Button>
        </div>

        <Show
          when={courierQuery.data}
          fallback={
            <Show
              when={courierQuery.isPending}
              fallback={
                <Show
                  when={courierQuery.error}
                  fallback={
                    <EmptyState
                      icon={<Truck class="w-6 h-6" />}
                      title="Kurir Tidak Ditemukan"
                      description="Kurir yang Anda cari tidak tersedia atau sudah dihapus."
                      actionLabel="Kembali ke Daftar Kurir"
                      onAction={() => navigate('/couriers')}
                    />
                  }
                >
                  <EmptyState
                    icon={<Truck class="w-6 h-6" />}
                    title="Gagal Memuat Data"
                    description="Terjadi kesalahan saat memuat data kurir."
                    actionLabel="Coba Lagi"
                    onAction={() => void courierQuery.refetch()}
                  />
                </Show>
              }
            >
              <div class="space-y-3">
                <ShimmerSkeleton variant="card" height="120px" />
                <ShimmerSkeleton variant="table-row" count={4} />
              </div>
            </Show>
          }
        >
          {(courier) => (
            <>
              {/* Courier identity */}
              <div class="flex items-center gap-4 min-w-0">
                <div class="w-14 h-14 rounded-2xl bg-matcha-100 text-matcha-700 font-bold text-lg flex items-center justify-center shrink-0 ring-1 ring-matcha-200">
                  <Show
                    when={courier().logo_url}
                    fallback={courierInitials(courier().name)}
                  >
                    <img
                      src={courier().logo_url}
                      alt={`Logo ${courier().name}`}
                      class="w-full h-full object-contain rounded-2xl p-1.5 bg-white"
                    />
                  </Show>
                </div>
                <div class="min-w-0">
                  <Heading level={1} class="flex items-center gap-2 flex-wrap">
                    <span>{courier().name}</span>
                    <StatusBadge domain="courier_type" status={courier().type} />
                    <StatusBadge domain="courier" status={courier().status} />
                  </Heading>
                  <Text variant="caption" class="mt-0.5">
                    Detail kurir &amp; pengiriman yang sedang berjalan.
                  </Text>
                </div>
              </div>

              {/* Courier info card */}
              <AdaptiveCard>
                <div class="grid grid-cols-2 md:grid-cols-3 gap-4">
                  <div>
                    <Text variant="caption">Nama Kurir</Text>
                    <div class="mt-1 text-sm font-semibold text-[#131B14]">{courier().name}</div>
                  </div>
                  <div>
                    <Text variant="caption">Terakhir Diperbarui</Text>
                    <div class="mt-1 text-sm font-medium text-[#131B14]">
                      {formatDateTimeIndo(courier().updated_at)}
                    </div>
                  </div>
                  <div>
                    <Text variant="caption">Status Aktif</Text>
                    <div class="mt-1 flex items-center gap-2">
                      <StatusBadge domain="courier" status={courier().status} />
                      <Button
                        variant={courier().status === 'active' ? 'outline' : 'primary'}
                        size="sm"
                        loading={pendingStatus()}
                        onClick={() =>
                          void handleToggleStatus(courier().status, courier().name)
                        }
                      >
                        {courier().status === 'active' ? 'Nonaktifkan' : 'Aktifkan'}
                      </Button>
                    </div>
                  </div>
                </div>
              </AdaptiveCard>

              <Show when={courier().code === 'BITESHIP'}>
                <AdaptiveCard title="Integrasi Biteship">
                  <div class="space-y-4">
                    <div class="flex flex-wrap items-center justify-between gap-2">
                      <div class="text-sm text-[#435246]">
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
                      <div class="flex flex-wrap gap-2">
                        <Button
                          size="sm"
                          variant="outline"
                          loading={syncBiteshipMutation.isPending}
                          onClick={() => {
                            void syncBiteshipMutation.mutateAsync().then(async (res) => {
                              toast.success(`Sinkron ${res.synced} layanan Biteship.`);
                              await courierQuery.refetch();
                            }).catch((err: any) => toast.error(err?.problem?.detail || 'Gagal sinkron layanan Biteship.'));
                          }}
                        >
                          Sinkron Layanan
                        </Button>
                      </div>
                    </div>
                    <p class="text-xs text-[#5F6F62]">
                      Layanan baru hasil sinkron berstatus belum terverifikasi. Tandai aktif di Biteship hanya untuk kurir yang sudah terpasang di dashboard Biteship.
                    </p>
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
                      <div class="flex justify-end">
                        <Button size="sm" loading={savingOrigin()} onClick={() => void saveBiteshipOrigin()}>
                          Simpan Alamat Asal
                        </Button>
                      </div>
                    </div>
                  </div>
                </AdaptiveCard>
              </Show>

              {/* Courier services */}
              <div class="flex items-center justify-between gap-2 flex-wrap">
                <div class="flex items-center gap-2">
                  <Truck class="w-5 h-5 text-matcha-600 shrink-0" />
                  <Heading level={2}>Paket Layanan Kurir</Heading>
                  <span class="text-xs text-[#5F6F62]">
                    ({courier().services?.length ?? 0} layanan)
                  </span>
                </div>
                <Button size="sm" leftIcon={<Plus class="w-4 h-4" />} onClick={openCreateService}>
                  Tambah Layanan
                </Button>
              </div>

              <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-3">
                <For
                  each={courier().services ?? []}
                  fallback={
                    <AdaptiveCard class="md:col-span-2 lg:col-span-3">
                      <Text variant="caption">Belum ada paket layanan terdaftar untuk kurir ini.</Text>
                    </AdaptiveCard>
                  }
                >
                  {(srv) => (
                    <AdaptiveCard
                      header={
                        <div class="flex items-center justify-between gap-2 w-full">
                          <div class="min-w-0">
                            <div class="font-semibold text-sm text-[#131B14] truncate">{srv.name}</div>
                            <div class="text-xs font-mono text-[#5F6F62]">{srv.code}</div>
                          </div>
                          <StatusBadge domain="courier_type" status={srv.service_type} />
                        </div>
                      }
                    >
                      <div class="text-xs text-[#5F6F62] space-y-1">
                        <Show when={srv.sla_label}>
                          <div>Perkiraan: <span class="font-medium text-[#131B14]">{srv.sla_label}</span></div>
                        </Show>
                        <Show when={srv.description}>
                          <p class="line-clamp-2">{srv.description}</p>
                        </Show>
                      </div>
                      <Show when={srv.integration_provider === 'biteship'}>
                        <div class="mt-2 rounded-lg border border-slate-200 bg-slate-50 p-2 space-y-1.5 text-xs">
                          <div class="flex items-center justify-between gap-2">
                            <span class="text-[#5F6F62]">Status Biteship</span>
                            <span class={`font-semibold ${srv.external_status === 'active' ? 'text-emerald-700' : srv.external_status === 'inactive' ? 'text-rose-600' : 'text-amber-700'}`}>
                              {srv.external_status === 'active' ? 'Aktif' : srv.external_status === 'inactive' ? 'Belum aktif' : 'Belum dicek'}
                            </span>
                          </div>
                          <div class="flex flex-wrap gap-1.5">
                            <Button
                              size="sm"
                              variant={srv.external_status === 'active' ? 'primary' : 'outline'}
                              disabled={pendingServiceId() === srv.id}
                              onClick={() => void setBiteshipServiceStatus(srv, 'active')}
                            >
                              Tandai Aktif di Biteship
                            </Button>
                            <Button
                              size="sm"
                              variant="ghost"
                              disabled={pendingServiceId() === srv.id}
                              onClick={() => void setBiteshipServiceStatus(srv, 'inactive')}
                            >
                              Belum Aktif
                            </Button>
                          </div>
                        </div>
                      </Show>
                      <div class="mt-3 pt-2 border-t border-slate-100 flex items-center justify-between gap-2">
                        <StatusBadge domain="courier" status={srv.status} />
                        <div class="flex items-center gap-1.5">
                          <Button
                            variant="ghost"
                            size="sm"
                            leftIcon={<Pencil class="w-3.5 h-3.5" />}
                            onClick={() => openEditService(srv)}
                          >
                            Edit
                          </Button>
                          <Button
                            variant={srv.status === 'active' ? 'outline' : 'primary'}
                            size="sm"
                            loading={pendingServiceId() === srv.id}
                            onClick={() => void handleToggleServiceStatus(srv)}
                          >
                            {srv.status === 'active' ? 'Nonaktifkan' : 'Aktifkan'}
                          </Button>
                        </div>
                      </div>
                    </AdaptiveCard>
                  )}
                </For>
              </div>

              {/* Ongoing shipments */}
              <div class="flex items-center justify-between gap-3 flex-wrap">
                <div class="flex items-center gap-2">
                  <Package class="w-5 h-5 text-matcha-600 shrink-0" />
                  <Heading level={2}>Pengiriman Berjalan</Heading>
                  <span class="text-xs text-[#5F6F62]">
                    ({filteredShipments().length} pengiriman)
                  </span>
                </div>
                <Show when={(courier().services?.length ?? 0) > 0}>
                  <Select
                    aria-label="Filter Layanan Pengiriman"
                    value={serviceFilter()}
                    onChange={(e) => setServiceFilter(e.currentTarget.value)}
                    options={[
                      { value: 'all', label: 'Semua Layanan' },
                      ...(courier().services ?? []).map((s) => ({ value: s.id, label: s.name })),
                    ]}
                    class="w-48"
                  />
                </Show>
              </div>

              <DataTable
                data={filteredShipments()}
                columns={shipmentColumns}
                loading={shipmentsQuery.isPending}
                error={shipmentsQuery.error}
                onRetry={() => void shipmentsQuery.refetch()}
                onRowClick={(row) => setSelectedShipment(row)}
                empty={
                  <EmptyState
                    icon={<Package class="w-6 h-6" />}
                    title="Tidak Ada Pengiriman Berjalan"
                    description="Semua pesanan dengan kurir ini sudah terkirim, atau belum ada pesanan yang memakai kurir ini."
                  />
                }
                pagination={false}
                renderMobileCard={(row) => (
                  <AdaptiveCard
                    interactive
                    onClick={() => setSelectedShipment(row)}
                    header={
                      <div class="min-w-0">
                        <MonoCode code={row.order_number} class="text-sm" />
                        <div class="text-xs text-[#5F6F62] mt-1 truncate">{row.recipient_name}</div>
                      </div>
                    }
                    actions={
                      <StatusBadge domain="shipment" status={row.current_status} />
                    }
                  >
                    <div class="flex items-center justify-between text-xs">
                      <span class="inline-flex items-center gap-1 text-[#5F6F62]">
                        <MapPin class="w-3.5 h-3.5" />
                        {row.destination}
                      </span>
                      <MonoCode code={row.tracking_number || '-'} prefix="" class="text-xs" />
                    </div>
                    <div class="mt-2 text-xs text-[#5F6F62]">
                      Status terakhir: {formatDateTimeIndo(row.current_status_at)}
                    </div>
                  </AdaptiveCard>
                )}
              />
            </>
          )}
        </Show>
      </div>

      <ShipmentDetailModal
        shipment={selectedShipment()}
        onClose={() => setSelectedShipment(null)}
        onUpdated={(updated) => {
          setSelectedShipment(updated);
          void shipmentsQuery.refetch();
        }}
      />

      {/* Add / Edit Courier Service Modal */}
      <AdaptiveSheetModal
        isOpen={isServiceModalOpen()}
        onClose={() => setIsServiceModalOpen(false)}
        title={editingService() ? 'Edit Paket Layanan' : 'Tambah Paket Layanan'}
        size="sm"
      >
        <form onSubmit={handleSaveService} class="space-y-3">
          <div class="grid grid-cols-2 gap-3">
            <TextInput
              label="Kode Layanan *"
              placeholder="REG / YES / JTR"
              value={svcCode()}
              onInput={(e) => setSvcCode(e.currentTarget.value.toUpperCase())}
              required
            />
            <Select
              label="Kategori Layanan *"
              value={svcType()}
              onChange={(e) => setSvcType(e.currentTarget.value as CourierServiceType)}
              options={[
                { value: 'regular', label: 'Reguler' },
                { value: 'economy', label: 'Ekonomis' },
                { value: 'next_day', label: 'Besok' },
                { value: 'same_day', label: 'Hari yang Sama' },
                { value: 'cargo', label: 'Kargo' },
                { value: 'instant', label: 'Instan' },
                { value: 'rail', label: 'Kereta' },
              ]}
            />
          </div>
          <TextInput
            label="Nama Layanan *"
            placeholder="JNE Trucking (Kargo)"
            value={svcName()}
            onInput={(e) => setSvcName(e.currentTarget.value)}
            required
          />
          <TextInput
            label="Lama Pengiriman"
            placeholder="2-3 hari / Besok sampai"
            value={svcSlaLabel()}
            onInput={(e) => setSvcSlaLabel(e.currentTarget.value)}
          />
          <Textarea
            label="Deskripsi"
            placeholder="Catatan singkat layanan..."
            value={svcDescription()}
            onInput={(e) => setSvcDescription(e.currentTarget.value)}
          />
          <ModalFooter class="px-0 pb-0 pt-2">
            <Button variant="ghost" type="button" onClick={() => setIsServiceModalOpen(false)}>
              Batal
            </Button>
            <Button type="submit" loading={svcSaving()}>
              Simpan
            </Button>
          </ModalFooter>
        </form>
      </AdaptiveSheetModal>
    </AppShell>
  );
}
