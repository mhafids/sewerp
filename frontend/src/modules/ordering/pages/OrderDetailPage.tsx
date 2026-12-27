import { Can } from '@/shared/components/guards/PermissionGuard';
import { createMemo, createSignal, For, Show } from 'solid-js';
import { useNavigate, useParams } from '@solidjs/router';
import {
  AlertTriangle,
  Archive,
  ArchiveRestore,
  ArrowLeft,
  ArrowRightCircle,
  CheckCircle2,
  ClipboardCheck,
  Clock,
  CreditCard,
  Edit3,
  Eye,
  FileText,
  Image as ImageIcon,
  Layers,
  Package,
  Pause,
  Play,
  Printer,
  RefreshCw,
  RotateCcw,
  Tag,
  Trash2,
  Truck,
  Upload,
  Users,
  X,
  XCircle,
} from 'lucide-solid';
import {
  createArchiveOrderMutation,
  createCompleteOrderMutation,
  createDeleteOrderMutation,
  createOrderCouriersQuery,
  createOrderDetailQuery,
  createOrderQcMutation,
  createOrderSurchargeLookupQuery,
  createPauseOrderMutation,
  createProcessOrderMutation,
  createResumeOrderMutation,
  createShipOrderMutation,
  createBiteshipOrderMutation,
  orderShipSchema,
  uploadOrderReceiptPhoto,
  type OrderWorkflowStatus,
  type ShipmentReceiptPhoto,
  type Surcharge,
} from '@/shared/APIs';
import { generateIdempotencyKey } from '@/shared/APIs/client';
import { ProblemDetailsException } from '@/shared/APIs/types';
import {
  AdaptiveCard,
  AdaptiveSheetModal,
  AppShell,
  Button,
  EmptyState,
  Heading,
  ModalBody,
  ModalFooter,
  MonoCode,
  Select,
  ShimmerSkeleton,
  StatusBadge,
  Text,
  TextInput,
  toast,
  type MockupPreviewTarget,
  MockupPreviewModal,
} from '@/shared/components';
import { formatRupiah } from '@/shared/utils/currency';
import { formatDateIndo, formatDateTimeIndo } from '@/shared/utils/date';

const WORKFLOW_STEPS: Array<{ key: OrderWorkflowStatus; label: string }> = [
  { key: 'draft', label: 'Draf' },
  { key: 'waiting-payment', label: 'Menunggu Pembayaran' },
  { key: 'process', label: 'Diproses' },
  { key: 'shipment', label: 'Pengiriman' },
  { key: 'completed', label: 'Selesai' },
];

export function OrderDetailPage() {
  const params = useParams<{ id: string }>();
  const navigate = useNavigate();

  const detailQuery = createOrderDetailQuery(() => params.id);
  const couriersQuery = createOrderCouriersQuery();
  const perOrderSurcharges = createOrderSurchargeLookupQuery(() => 'per_order');
  const perItemSurcharges = createOrderSurchargeLookupQuery(() => 'per_item');
  const perSizeSurcharges = createOrderSurchargeLookupQuery(() => 'per_size');

  const archiveMutation = createArchiveOrderMutation();
  const deleteMutation = createDeleteOrderMutation();
  const pauseMutation = createPauseOrderMutation();
  const resumeMutation = createResumeOrderMutation();
  const processMutation = createProcessOrderMutation();
  const qcMutation = createOrderQcMutation();
  const shipMutation = createShipOrderMutation();
  const biteshipOrderMutation = createBiteshipOrderMutation();
  const completeMutation = createCompleteOrderMutation();

  const [previewMockup, setPreviewMockup] = createSignal<MockupPreviewTarget | null>(null);
  const [confirmDeleteOpen, setConfirmDeleteOpen] = createSignal(false);
  const [confirmProcessOpen, setConfirmProcessOpen] = createSignal(false);
  const [confirmArchiveOpen, setConfirmArchiveOpen] = createSignal(false);
  const [qcModalOpen, setQcModalOpen] = createSignal(false);
  const [shipModalOpen, setShipModalOpen] = createSignal(false);
  const [completeModalOpen, setCompleteModalOpen] = createSignal(false);
  const [pauseModalOpen, setPauseModalOpen] = createSignal(false);
  const [pauseReason, setPauseReason] = createSignal('');

  // Ship popup state
  const [courierId, setCourierId] = createSignal('');
  const [serviceId, setServiceId] = createSignal('');
  const [weightGrams, setWeightGrams] = createSignal(1000);
  const [lengthCm, setLengthCm] = createSignal(40);
  const [widthCm, setWidthCm] = createSignal(30);
  const [heightCm, setHeightCm] = createSignal(20);
  const [trackingNumber, setTrackingNumber] = createSignal('');
  const [receiptPhotos, setReceiptPhotos] = createSignal<ShipmentReceiptPhoto[]>([]);
  const [uploadingReceipt, setUploadingReceipt] = createSignal(false);
  const [creatingBiteshipOrder, setCreatingBiteshipOrder] = createSignal(false);

  const openShipModal = () => {
    const ord = detailQuery.data;
    const plan = ord?.shipping_plan;
    if (plan) {
      if (plan.courier_id) setCourierId(plan.courier_id);
      if (plan.service_id) setServiceId(plan.service_id);
      if (plan.weight_grams) setWeightGrams(plan.weight_grams);
      if (plan.length_cm) setLengthCm(plan.length_cm);
      if (plan.width_cm) setWidthCm(plan.width_cm);
      if (plan.height_cm) setHeightCm(plan.height_cm);
    }
    setShipModalOpen(true);
  };

  const handleCreateBiteshipOrder = async () => {
    const ord = detailQuery.data;
    const plan = ord?.shipping_plan;
    if (!ord || !plan?.biteship_quote_id || !plan.external_courier_code || !plan.external_service_code) {
      toast.error('Pilih kurir dari cek ongkir di draft dulu.');
      return;
    }
    setCreatingBiteshipOrder(true);
    try {
      const res = await biteshipOrderMutation.mutateAsync({
        quote_id: plan.biteship_quote_id,
        order_id: ord.id,
        courier_code: plan.external_courier_code,
        service_code: plan.external_service_code,
        destination_contact_name: plan.recipient_name || ord.customer_name,
        destination_contact_phone: plan.recipient_phone || '0000000000',
        destination_address: [plan.address_street, plan.address_city, plan.address_province, plan.address_postal_code].filter(Boolean).join(', ') || 'Alamat customer',
        destination_postal_code: Number(plan.address_postal_code || 0),
        destination_area_id: plan.destination_area_id,
        destination_latitude: plan.destination_latitude ? Number(plan.destination_latitude) : undefined,
        destination_longitude: plan.destination_longitude ? Number(plan.destination_longitude) : undefined,
        delivery_type: 'now',
      });
      setTrackingNumber(res.waybill_id);
      setCourierId(plan.courier_id || courierId());
      setServiceId(plan.service_id || serviceId());
      toast.success(`Order Biteship dibuat. Resi: ${res.waybill_id || res.tracking_id}`);
    } catch (err: any) {
      toast.error(err?.problem?.detail || 'Gagal membuat order Biteship.');
    } finally {
      setCreatingBiteshipOrder(false);
    }
  };

  const surchargeMap = createMemo(() => {
    const map = new Map<string, Surcharge>();
    for (const s of [
      ...(perOrderSurcharges.data ?? []),
      ...(perItemSurcharges.data ?? []),
      ...(perSizeSurcharges.data ?? []),
    ]) {
      map.set(s.id, s);
    }
    return map;
  });

  // Apakah order punya surcharge yang sudah termasuk di subtotal item
  // (per size dihitung x qty, per item flat sekali).
  const hasItemSurcharges = createMemo(() => {
    const ord = detailQuery.data;
    if (!ord) return false;
    return ord.items.some(
      (item) =>
        item.per_item_surcharge_ids.length > 0 ||
        item.sizes.some((sz) => sz.per_size_surcharge_ids.length > 0)
    );
  });

  const activeCouriers = createMemo(() => couriersQuery.data ?? []);
  const selectedCourierServices = createMemo(() => {
    const c = activeCouriers().find((item) => item.id === courierId());
    return (c?.services ?? []).filter((s) => s.status === 'active');
  });

  const isPaidFull = createMemo(() => {
    const ord = detailQuery.data;
    return Boolean(ord && ord.paid_amount >= ord.grand_total);
  });

  const remainingAmount = createMemo(() => {
    const ord = detailQuery.data;
    if (!ord) return 0;
    return Math.max(0, ord.grand_total - ord.paid_amount);
  });

  const paymentBadgeStatus = createMemo(() => {
    const ord = detailQuery.data;
    if (!ord || ord.paid_amount <= 0) return 'unpaid';
    if (ord.paid_amount < ord.grand_total) return 'dp';
    return 'paid';
  });

  const handlePauseOrder = async () => {
    const ord = detailQuery.data;
    if (!ord) return;
    const reason = pauseReason().trim();
    if (reason.length < 5) {
      toast.error('Alasan jeda minimal 5 karakter.');
      return;
    }
    try {
      await pauseMutation.mutateAsync({ id: ord.id, reason });
      setPauseModalOpen(false);
      setPauseReason('');
      toast.success('Order berhasil dijeda. Perkiraan selesai akan diperpanjang saat dilanjutkan.');
    } catch (err) {
      if (err instanceof ProblemDetailsException) toast.fromProblemDetails(err.problem);
      else toast.error('Gagal menjeda order.');
    }
  };

  const handleResumeOrder = async () => {
    const ord = detailQuery.data;
    if (!ord) return;
    try {
      await resumeMutation.mutateAsync(ord.id);
      toast.success('Order dilanjutkan. Sisa hari kerja dihitung dari tanggal lanjut.');
    } catch (err) {
      if (err instanceof ProblemDetailsException) toast.fromProblemDetails(err.problem);
      else toast.error('Gagal melanjutkan order.');
    }
  };

  const handleConfirmProcess = async () => {
    const ord = detailQuery.data;
    if (!ord) return;
    try {
      await processMutation.mutateAsync({
        id: ord.id,
        idempotencyKey: generateIdempotencyKey(),
      });
      setConfirmProcessOpen(false);
      toast.success('Order diproses ke tahap Menunggu Pembayaran.');
      navigate(`/orders/${ord.id}/payment`);
    } catch (err) {
      if (err instanceof ProblemDetailsException) toast.fromProblemDetails(err.problem);
      else toast.error('Gagal memproses order.');
    }
  };

  const handleToggleArchive = async () => {
    const ord = detailQuery.data;
    if (!ord) return;
    const willArchive = !ord.is_archived;
    try {
      await archiveMutation.mutateAsync({ id: ord.id, archived: willArchive });
      setConfirmArchiveOpen(false);
      toast.success(
        willArchive ? 'Order berhasil diarsipkan.' : 'Order berhasil dipulihkan.'
      );
    } catch (err) {
      if (err instanceof ProblemDetailsException) toast.fromProblemDetails(err.problem);
      else toast.error('Gagal memperbarui status arsip.');
    }
  };

  const handleConfirmDelete = async () => {
    const ord = detailQuery.data;
    if (!ord) return;
    try {
      await deleteMutation.mutateAsync(ord.id);
      setConfirmDeleteOpen(false);
      toast.success(`Order "${ord.name}" berhasil dihapus.`);
      navigate('/orders');
    } catch (err) {
      if (err instanceof ProblemDetailsException) toast.fromProblemDetails(err.problem);
      else toast.error('Gagal menghapus order.');
    }
  };

  const handleQcDecision = async (qcReady: boolean) => {
    const ord = detailQuery.data;
    if (!ord) return;
    try {
      await qcMutation.mutateAsync({
        id: ord.id,
        input: { qc_ready: qcReady },
      });
      setQcModalOpen(false);
      if (qcReady) {
        toast.success('Lolos Cek — Barang siap dikirim. Tombol Kirim kini aktif.');
      } else {
        toast.warning('Cek kualitas dicatat: Barang belum siap dikirim.');
      }
    } catch (err) {
      if (err instanceof ProblemDetailsException) toast.fromProblemDetails(err.problem);
      else toast.error('Gagal menyimpan status cek kualitas.');
    }
  };

  const handleUploadReceiptFiles = async (fileList: FileList | null) => {
    if (!fileList || fileList.length === 0) return;
    const remainingSlots = 5 - receiptPhotos().length;
    if (remainingSlots <= 0) {
      toast.error('Maksimal 5 foto bukti resi / paket.');
      return;
    }
    setUploadingReceipt(true);
    try {
      const added: ShipmentReceiptPhoto[] = [];
      for (const file of Array.from(fileList).slice(0, remainingSlots)) {
        try {
          const uploaded = await uploadOrderReceiptPhoto(file);
          added.push(uploaded);
        } catch (err) {
          toast.error(err instanceof Error ? err.message : `Gagal memproses ${file.name}.`);
        }
      }
      if (added.length > 0) {
        setReceiptPhotos((prev) => [...prev, ...added]);
        toast.success(`${added.length} foto bukti resi ditambahkan.`);
      }
    } finally {
      setUploadingReceipt(false);
    }
  };

  const handleSubmitShipment = async (e: Event) => {
    e.preventDefault();
    const ord = detailQuery.data;
    if (!ord) return;

    const payload = {
      courier_id: courierId(),
      service_id: serviceId() || undefined,
      weight_grams: weightGrams(),
      length_cm: lengthCm(),
      width_cm: widthCm(),
      height_cm: heightCm(),
      tracking_number: trackingNumber(),
      receipt_photos: receiptPhotos(),
    };

    const parsed = orderShipSchema.safeParse(payload);
    if (!parsed.success) {
      toast.error(parsed.error.issues[0]?.message ?? 'Data pengiriman belum valid.');
      return;
    }

    try {
      await shipMutation.mutateAsync({
        id: ord.id,
        input: parsed.data,
        idempotencyKey: generateIdempotencyKey(),
      });
      setShipModalOpen(false);
      toast.success('Pengiriman berhasil dicatat. Status order berubah menjadi Pengiriman.');
    } catch (err) {
      if (err instanceof ProblemDetailsException) toast.fromProblemDetails(err.problem);
      else toast.error('Gagal mengirim pesanan.');
    }
  };

  const handleConfirmComplete = async () => {
    const ord = detailQuery.data;
    if (!ord) return;
    try {
      await completeMutation.mutateAsync({
        id: ord.id,
        idempotencyKey: generateIdempotencyKey(),
      });
      setCompleteModalOpen(false);
      toast.success('Order selesai (Selesai).');
    } catch (err) {
      if (err instanceof ProblemDetailsException) toast.fromProblemDetails(err.problem);
      else toast.error('Gagal menyelesaikan order.');
    }
  };

  return (
    <AppShell>
      <div class="w-full space-y-5 min-w-0">
        {/* Top Bar */}
        <div class="flex flex-wrap items-center justify-between gap-3">
          <div class="flex items-center gap-3 min-w-0">
            <Button
              variant="ghost"
              size="sm"
              aria-label="Kembali ke daftar pesanan"
              onClick={() => navigate('/orders')}
              class="px-2.5"
            >
              <ArrowLeft class="w-4 h-4" />
            </Button>
            <div class="min-w-0">
              <Heading level={1} class="flex items-center gap-2">
                <Package class="w-6 h-6 text-matcha-600 shrink-0" />
                <span class="truncate">Detail Pesanan</span>
              </Heading>
              <Text variant="caption">Rincian produk, pembayaran, pengiriman, dan riwayat status.</Text>
            </div>
          </div>

          <Show when={detailQuery.data}>
            {(ord) => (
              <div class="flex flex-wrap items-center gap-2">
                {/* Nota — tersedia di semua status */}
                <Button
                  variant="outline"
                  size="md"
                  leftIcon={<Printer class="w-4 h-4" />}
                  onClick={() => window.open(`/orders/${ord().id}/print/nota`, '_blank')}
                >
                  Nota
                </Button>
                <Button
                  variant="outline"
                  size="md"
                  leftIcon={<FileText class="w-4 h-4" />}
                  onClick={() => window.open(`/orders/${ord().id}/print/spk`, '_blank')}
                >
                  SPK
                </Button>

                {/* Edit — hanya draft */}
                <Show when={ord().status === 'draft'}>
                  <Can permission="ordering.order.update">
                  <Button
                    variant="outline"
                    size="sm"
                    iconOnlyOnMobile
                    aria-label={`Edit order ${ord().code}`}
                    leftIcon={<Edit3 class="w-4 h-4" />}
                    onClick={() => navigate(`/orders/${ord().id}/edit`)}
                  >
                    Edit
                  </Button>
                  </Can>
                  <Can permission="ordering.order.process">
                  <Button
                    variant="primary"
                    size="sm"
                    leftIcon={<ArrowRightCircle class="w-4 h-4" />}
                    onClick={() => setConfirmProcessOpen(true)}
                  >
                    Process
                  </Button>
                  </Can>
                </Show>

                {/* Tombol Bayar — muncul di semua status non-draft jika belum lunas */}
                <Show when={ord().status !== 'draft' && !isPaidFull()}>
                  <Can permission="ordering.order.pay">
                  <Button
                    variant="primary"
                    size="sm"
                    leftIcon={<CreditCard class="w-4 h-4" />}
                    onClick={() => navigate(`/orders/${ord().id}/payment`)}
                  >
                    Bayar
                  </Button>
                  </Can>
                </Show>

                {/* Tombol khusus status process */}
                <Show when={ord().status === 'process'}>
                  <Show
                    when={!ord().paused_at}
                    fallback={
                      <Can permission="ordering.order.update">
                        <Button
                          variant="success"
                          size="sm"
                          leftIcon={<Play class="w-4 h-4" />}
                          loading={resumeMutation.isPending}
                          onClick={() => void handleResumeOrder()}
                        >
                          Lanjutkan
                        </Button>
                      </Can>
                    }
                  >
                    <Can permission="ordering.order.update">
                      <Button
                        variant="secondary"
                        size="sm"
                        leftIcon={<Pause class="w-4 h-4" />}
                        onClick={() => setPauseModalOpen(true)}
                      >
                        Jeda
                      </Button>
                    </Can>
                  </Show>
                  <Button
                    variant="outline"
                    size="sm"
                    leftIcon={<Tag class="w-4 h-4" />}
                    onClick={() => window.open(`/orders/${ord().id}/print/label`, '_blank')}
                  >
                    Print Label Kurir
                  </Button>
                  <Button
                    variant="outline"
                    size="sm"
                    leftIcon={<FileText class="w-4 h-4" />}
                    onClick={() => window.open(`/orders/${ord().id}/print/delivery-note`, '_blank')}
                  >
                    Delivery Note
                  </Button>
                  <Show when={!ord().qc_ready}>
                    <Can permission="ordering.order.qc">
                    <Button
                      variant="secondary"
                      size="sm"
                      leftIcon={<ClipboardCheck class="w-4 h-4" />}
                      onClick={() => setQcModalOpen(true)}
                    >
                      Sudah Diproses
                    </Button>
                    </Can>
                  </Show>
                  <Can permission="ordering.order.ship">
                  <Button
                    variant="primary"
                    size="sm"
                    disabled={!ord().qc_ready}
                    leftIcon={<Truck class="w-4 h-4" />}
                    onClick={() => openShipModal()}
                  >
                    Kirim
                  </Button>
                  </Can>
                </Show>

                {/* Tombol Complete — status shipment (disabled jika belum lunas) */}
                <Show when={ord().status === 'shipment'}>
                  <Can permission="ordering.order.complete">
                  <Button
                    variant="success"
                    size="sm"
                    disabled={!isPaidFull()}
                    leftIcon={<CheckCircle2 class="w-4 h-4" />}
                    onClick={() => setCompleteModalOpen(true)}
                  >
                    Complete
                  </Button>
                  </Can>
                </Show>

                <Button
                  variant="ghost"
                  size="md"
                  iconOnlyOnMobile
                  aria-label={
                    ord().is_archived
                      ? `Pulihkan order ${ord().code}`
                      : `Arsipkan order ${ord().code}`
                  }
                  leftIcon={
                    ord().is_archived ? (
                      <ArchiveRestore class="w-4 h-4" />
                    ) : (
                      <Archive class="w-4 h-4" />
                    )
                  }
                  onClick={() => setConfirmArchiveOpen(true)}
                >
                  {ord().is_archived ? 'Pulihkan' : 'Archive'}
                </Button>
                <Show when={ord().status === 'draft'}>
                  <Can permission="ordering.order.delete">
                  <Button
                    variant="danger"
                    size="md"
                    iconOnlyOnMobile
                    aria-label={`Hapus order ${ord().code}`}
                    leftIcon={<Trash2 class="w-4 h-4" />}
                    onClick={() => setConfirmDeleteOpen(true)}
                  >
                    Delete
                  </Button>
                  </Can>
                </Show>
              </div>
            )}
          </Show>
        </div>

        <Show
          when={!detailQuery.isPending}
          fallback={<ShimmerSkeleton variant="card" count={3} />}
        >
          <Show
            when={detailQuery.data}
            fallback={
              <EmptyState
                icon={<Package class="w-6 h-6" />}
                title="Pesanan Tidak Ditemukan"
                description="Data order tidak tersedia atau telah dihapus."
                actionLabel="Kembali ke Daftar"
                onAction={() => navigate('/orders')}
              />
            }
          >
            {(ord) => {
              const normalizedStatus = () => {
                const st = ord().status as string;
                if (st === 'confirmed') {
                  return ord().paid_amount > 0 ? 'process' : 'waiting-payment';
                }
                return st;
              };
              const currentStepIdx = () =>
                WORKFLOW_STEPS.findIndex((s) => s.key === normalizedStatus());

              return (
                <div class="space-y-5">
                  {/* Peringatan jika shipment belum lunas */}
                  <Show when={ord().status === 'shipment' && !isPaidFull()}>
                    <div class="acrylic-tint-sakura rounded-2xl p-4 flex flex-wrap items-center justify-between gap-3">
                      <div class="flex items-center gap-2 text-sm text-sakura-800 font-medium">
                        <AlertTriangle class="w-4 h-4 shrink-0" />
                        <span>
                          Pembayaran DP belum lunas (sisa{' '}
                          <strong class="font-mono">{formatRupiah(remainingAmount())}</strong>).
                          Tombol <strong>Complete</strong> dinonaktifkan hingga tagihan lunas 100%.
                        </span>
                      </div>
                      <Can permission="ordering.order.pay">
                      <Button
                        variant="primary"
                        size="sm"
                        leftIcon={<CreditCard class="w-4 h-4" />}
                        onClick={() => navigate(`/orders/${ord().id}/payment`)}
                      >
                        Bayar
                      </Button>
                      </Can>
                    </div>
                  </Show>

                  {/* Workflow Stepper */}
                  <AdaptiveCard>
                    <div class="grid grid-cols-2 sm:grid-cols-5 gap-2">
                      <For each={WORKFLOW_STEPS}>
                        {(step, sIdx) => {
                          const isDone = () => sIdx() < currentStepIdx();
                          const isCurrent = () => sIdx() === currentStepIdx();
                          return (
                            <div
                              class={`p-3 rounded-xl border text-xs font-semibold text-center transition ${
                                isCurrent()
                                  ? 'bg-matcha-100 border-matcha-400 text-matcha-900'
                                  : isDone()
                                  ? 'bg-emerald-50 border-emerald-200 text-emerald-800'
                                  : 'bg-slate-50 border-slate-200 text-slate-400'
                              }`}
                            >
                              {isDone() ? '✓ ' : isCurrent() ? '● ' : ''}
                              {sIdx() + 1}. {step.label}
                            </div>
                          );
                        }}
                      </For>
                    </div>
                  </AdaptiveCard>

                  <div class="grid grid-cols-1 xl:grid-cols-12 gap-5 items-start">
                    {/* Left Column: Main Info & Cost Summary */}
                    <div class="xl:col-span-4 space-y-4">
                      <AdaptiveCard
                        header={
                          <div class="flex flex-wrap items-center justify-between gap-2 w-full">
                            <MonoCode code={ord().code} />
                            <div class="flex items-center gap-1.5">
                              <StatusBadge domain="order" status={ord().status} />
                              <Show when={ord().is_archived}>
                                <StatusBadge domain="order" status="archived" />
                              </Show>
                            </div>
                          </div>
                        }
                      >
                        <div class="space-y-4">
                          <div class="p-3 rounded-xl bg-matcha-50/70 border border-matcha-200 space-y-1">
                            <div class="flex items-center gap-1.5 text-xs text-[#5F6F62]">
                              <Users class="w-3.5 h-3.5 text-matcha-600" />
                              <span>Pelanggan</span>
                            </div>
                            <div class="font-semibold text-sm text-[#131B14]">
                              {ord().customer_name}
                            </div>
                            <MonoCode code={ord().customer_code} class="text-xs" />
                          </div>

                          <Show when={ord().price_list_name}>
                            <div class="text-xs text-[#435246]">
                              Price List:{' '}
                              <strong class="text-[#131B14]">{ord().price_list_name}</strong>
                            </div>
                          </Show>

                          <Show when={ord().status === 'process'}>
                            <div class="flex items-center justify-between text-xs pt-1">
                              <span class="text-[#5F6F62]">Status QC</span>
                              <StatusBadge
                                domain="order_qc"
                                status={ord().qc_ready ? 'ready' : 'pending'}
                              />
                            </div>
                          </Show>

                          <Show when={ord().description}>
                            <div class="pt-2 border-t border-matcha-100">
                              <Text variant="muted">Deskripsi</Text>
                              <Text variant="body" class="mt-0.5 text-[#435246]">
                                {ord().description}
                              </Text>
                            </div>
                          </Show>
                        </div>
                      </AdaptiveCard>

                      <AdaptiveCard
                        header={
                          <div class="flex items-center justify-between w-full">
                            <Heading level={2}>Jadwal &amp; Deadline</Heading>
                            <Show when={ord().paused_at}>
                              <StatusBadge domain="order" status="paused" />
                            </Show>
                          </div>
                        }
                      >
                        <div class="space-y-2 text-sm">
                          <div class="flex justify-between text-[#5F6F62]">
                            <span>Deadline</span>
                            <span class="font-semibold text-[#131B14]">
                              {formatDateIndo(ord().deadline)}
                            </span>
                          </div>
                          <div class="flex justify-between text-[#5F6F62]">
                            <span>Mulai</span>
                            <span class="font-mono">
                              {ord().start_date ? formatDateIndo(ord().start_date) : '-'}
                            </span>
                          </div>
                          <div class="flex justify-between text-[#5F6F62]">
                            <span>Target Selesai</span>
                            <span class="font-mono">
                              {ord().estimated_end_date
                                ? formatDateIndo(ord().estimated_end_date)
                                : formatDateIndo(ord().deadline)}
                            </span>
                          </div>
                          <div class="flex justify-between text-[#5F6F62]">
                            <span>Pengambilan</span>
                            <span class="font-medium text-[#131B14]">
                              {ord().shipping_plan?.customer_address_id
                                ? ord().shipping_plan?.address_label || 'Kirim ke Alamat'
                                : 'Datang Langsung'}
                            </span>
                          </div>
                          <Show when={ord().paused_at}>
                            <div class="rounded-lg bg-amber-50 border border-amber-200 p-2 text-xs text-amber-800">
                              Order sedang dijeda sejak {formatDateTimeIndo(ord().paused_at!)}.
                            </div>
                          </Show>
                          <Show when={(ord().pauses ?? []).length > 0}>
                            <div class="pt-2 border-t border-matcha-100 space-y-1.5">
                              <div class="text-xs font-semibold text-[#435246]">Riwayat Jeda</div>
                              <For each={ord().pauses ?? []}>
                                {(p) => (
                                  <div class="rounded-lg border border-matcha-200 p-2 text-xs space-y-0.5">
                                    <div class="flex justify-between gap-2">
                                      <span class="text-[#5F6F62]">
                                        {formatDateTimeIndo(p.paused_at)}
                                      </span>
                                      <span class="font-semibold">
                                        {p.resumed_at ? 'Dilanjutkan' : 'Sedang Jeda'}
                                      </span>
                                    </div>
                                    <div class="text-[#435246]">{p.reason}</div>
                                  </div>
                                )}
                              </For>
                            </div>
                          </Show>
                        </div>
                      </AdaptiveCard>

                      <AdaptiveCard
                        header={
                          <div class="flex items-center justify-between w-full">
                            <Heading level={2}>Ringkasan Biaya</Heading>
                            <StatusBadge domain="order_payment" status={paymentBadgeStatus()} />
                          </div>
                        }
                      >
                        <div class="space-y-2 text-sm">
                          <div class="flex justify-between text-[#5F6F62]">
                            <span>Subtotal Produk</span>
                            <span class="font-mono">{formatRupiah(ord().subtotal_items)}</span>
                          </div>
                          <Show when={hasItemSurcharges()}>
                            <p class="text-xs text-[#5F6F62] -mt-1">
                              Termasuk surcharge per size (dikalikan qty) &amp; per item (flat sekali).
                            </p>
                          </Show>
                          <div class="flex justify-between text-[#5F6F62]">
                            <span>Biaya Tambahan per Pesanan</span>
                            <span class="font-mono">
                              +{formatRupiah(ord().total_per_order_surcharges)}
                            </span>
                          </div>
                          <div class="flex justify-between text-[#5F6F62]">
                            <span>Ongkos Kirim</span>
                            <span class="font-mono">+{formatRupiah(ord().shipping_fee)}</span>
                          </div>
                          <div class="flex justify-between pt-2 border-t border-matcha-200 font-bold text-[#131B14]">
                            <span>Total</span>
                            <span class="font-mono">{formatRupiah(ord().grand_total)}</span>
                          </div>
                          <div class="flex justify-between text-emerald-700 font-semibold">
                            <span>Sudah Dibayar</span>
                            <span class="font-mono">{formatRupiah(ord().paid_amount)}</span>
                          </div>
                          <div class="flex justify-between text-rose-700 font-bold">
                            <span>Sisa Tagihan</span>
                            <span class="font-mono">{formatRupiah(remainingAmount())}</span>
                          </div>
                        </div>
                      </AdaptiveCard>
                    </div>

                    {/* Right Column: Items, Shipment, Payment Log, Status Log */}
                    <div class="xl:col-span-8 space-y-5">
                      {/* Items */}
                      <AdaptiveCard
                        header={<Heading level={2}>Rincian Item ({ord().items.length})</Heading>}
                      >
                        <div class="space-y-4">
                          <For each={ord().items}>
                            {(item, idx) => (
                              <div
                                class={
                                  idx() > 0
                                    ? 'pt-4 border-t border-dashed border-matcha-200 space-y-3'
                                    : 'space-y-3'
                                }
                              >
                                <div class="flex flex-wrap items-start justify-between gap-2">
                                  <div>
                                    <div class="flex items-center gap-2">
                                      <Show when={item.sku}>
                                        <MonoCode code={item.sku!} class="text-xs" />
                                      </Show>
                                      <span class="font-semibold text-base text-[#131B14]">
                                        {item.product_name}
                                      </span>
                                    </div>
                                    <Text variant="caption" class="mt-0.5">
                                      {item.description}
                                    </Text>
                                  </div>
                                  <div class="text-right">
                                    <div class="font-mono font-bold text-matcha-800">
                                      {formatRupiah(item.subtotal)}
                                    </div>
                                    <div class="text-xs text-[#5F6F62]">
                                      {item.total_qty} pcs
                                    </div>
                                  </div>
                                </div>

                                <div class="rounded-lg border border-matcha-200 bg-matcha-50/30 p-2.5 space-y-1.5 text-xs">
                                  <For each={item.sizes}>
                                    {(sz) => (
                                      <div class="flex flex-wrap items-center justify-between gap-2">
                                        <div class="flex items-center gap-2">
                                          <span class="px-2 py-0.5 rounded bg-white border border-matcha-200 font-mono font-bold">
                                            {sz.size}
                                          </span>
                                          <span>
                                            {sz.qty} pcs × {formatRupiah(sz.unit_price)}
                                          </span>
                                          <Show when={sz.per_size_surcharge_ids.length > 0}>
                                            <span class="text-[#5F6F62]">
                                              (+
                                              {sz.per_size_surcharge_ids
                                                .map((sid) => {
                                                  const s = surchargeMap().get(sid);
                                                  return `${s?.name ?? sid} +${formatRupiah(s?.amount ?? 0)}/pcs`;
                                                })
                                                .join(', ')}
                                              )
                                            </span>
                                          </Show>
                                        </div>
                                        <span class="font-mono font-semibold">
                                          {formatRupiah(sz.subtotal)}
                                        </span>
                                      </div>
                                    )}
                                  </For>
                                </div>

                                <Show when={item.per_item_surcharge_ids.length > 0}>
                                  <div class="flex items-center gap-1.5 text-xs text-[#435246]">
                                    <Layers class="w-3.5 h-3.5 text-matcha-600" />
                                    <span>
                                      Per Item:{' '}
                                      {item.per_item_surcharge_ids
                                        .map((sid) => {
                                          const s = surchargeMap().get(sid);
                                          return `${s?.name ?? sid} (+${formatRupiah(s?.amount ?? 0)} flat)`;
                                        })
                                        .join(', ')}
                                    </span>
                                  </div>
                                </Show>

                                <Show when={item.mockups.length > 0}>
                                  <div class="flex flex-wrap gap-2">
                                    <For each={item.mockups}>
                                      {(m) => (
                                        <Button
                                          type="button"
                                          variant="outline"
                                          size="sm"
                                          leftIcon={
                                            m.mime_type === 'application/pdf' ? (
                                              <FileText class="w-3.5 h-3.5 text-sakura-600" />
                                            ) : (
                                              <ImageIcon class="w-3.5 h-3.5 text-matcha-600" />
                                            )
                                          }
                                          rightIcon={<Eye class="w-3.5 h-3.5" />}
                                          onClick={() => setPreviewMockup(m)}
                                        >
                                          {m.file_name}
                                        </Button>
                                      )}
                                    </For>
                                  </div>
                                </Show>
                              </div>
                            )}
                          </For>
                        </div>
                      </AdaptiveCard>

                      {/* Shipment Info */}
                      <Show when={ord().shipment}>
                        {(ship) => (
                          <AdaptiveCard header={<Heading level={2}>Informasi Pengiriman</Heading>}>
                            <div class="grid grid-cols-1 sm:grid-cols-2 gap-3 text-sm">
                              <div>
                                <Text variant="muted">Kurir / Layanan</Text>
                                <div class="font-semibold">
                                  {ship().courier_name}
                                  {ship().service_name ? ` — ${ship().service_name}` : ''}
                                </div>
                              </div>
                              <div>
                                <Text variant="muted">Nomor AWB / Resi</Text>
                                <MonoCode code={ship().tracking_number} />
                              </div>
                              <div>
                                <Text variant="muted">Berat & Dimensi</Text>
                                <div class="font-mono text-xs">
                                  {ship().weight_grams} g ({(ship().weight_grams / 1000).toFixed(2)} kg) •{' '}
                                  {ship().dimensions_cm}
                                </div>
                              </div>
                              <div>
                                <Text variant="muted">Tanggal Kirim</Text>
                                <div class="text-xs">{formatDateTimeIndo(ship().shipped_at)}</div>
                              </div>
                            </div>
                            <Show when={ship().receipt_photos.length > 0}>
                              <div class="mt-3 pt-3 border-t border-matcha-100 flex flex-wrap gap-2">
                                <For each={ship().receipt_photos}>
                                  {(photo) => (
                                    <Button
                                      type="button"
                                      variant="outline"
                                      size="sm"
                                      leftIcon={<ImageIcon class="w-3.5 h-3.5" />}
                                      rightIcon={<Eye class="w-3.5 h-3.5" />}
                                      onClick={() =>
                                        setPreviewMockup({
                                          file_name: photo.file_name,
                                          mime_type: 'image/webp',
                                          url: photo.url,
                                        })
                                      }
                                    >
                                      {photo.file_name}
                                    </Button>
                                  )}
                                </For>
                              </div>
                            </Show>
                          </AdaptiveCard>
                        )}
                      </Show>

                      {/* Log Status Pembayaran Lengkap (tampil jika status bukan draft) */}
                      <Show when={ord().status !== 'draft'}>
                        <AdaptiveCard
                          header={
                            <Heading level={2}>
                              Log Status Pembayaran Lengkap ({ord().payment_logs.length})
                            </Heading>
                          }
                        >
                          <Show
                            when={ord().payment_logs.length > 0}
                            fallback={
                              <Text variant="caption">Belum ada transaksi pembayaran tercatat.</Text>
                            }
                          >
                            <div class="space-y-2.5">
                              <For each={ord().payment_logs}>
                                {(log) => (
                                  <div class="p-3 rounded-xl border border-matcha-200 bg-matcha-50/30 flex flex-wrap items-center justify-between gap-2 text-xs">
                                    <div class="space-y-0.5">
                                      <div class="font-semibold text-[#131B14]">
                                        {log.scheme === 'dp'
                                          ? log.dp_percent
                                            ? `DP (${log.dp_percent}%)`
                                            : 'DP'
                                          : 'CASH / Pelunasan'}{' '}
                                        • {log.payment_gateway_name}
                                      </div>
                                      <div class="text-[#5F6F62]">
                                        {formatDateTimeIndo(log.paid_at)}
                                        {log.reference_no ? ` • Ref: ${log.reference_no}` : ''}
                                      </div>
                                    </div>
                                    <div class="text-right">
                                      <div class="font-mono font-bold text-emerald-700">
                                        {formatRupiah(log.amount)}
                                      </div>
                                      <StatusBadge domain="order_payment" status={log.status} />
                                    </div>
                                  </div>
                                )}
                              </For>
                            </div>
                          </Show>
                        </AdaptiveCard>
                      </Show>

                      {/* Log Status Order Lengkap */}
                      <AdaptiveCard
                        header={
                          <Heading level={2}>
                            Log Status Order Lengkap ({ord().status_logs.length})
                          </Heading>
                        }
                      >
                        <div class="space-y-2.5">
                          <For each={ord().status_logs}>
                            {(log) => (
                              <div class="p-3 rounded-xl border border-slate-200 bg-white/80 flex flex-wrap items-start justify-between gap-2 text-xs">
                                <div class="space-y-0.5">
                                  <div class="font-semibold text-[#131B14]">
                                    {log.action_label}
                                  </div>
                                  <Show when={log.note}>
                                    <div class="text-[#435246]">{log.note}</div>
                                  </Show>
                                  <div class="text-[#5F6F62]">
                                    Oleh: {log.actor_name} • {formatDateTimeIndo(log.created_at)}
                                  </div>
                                </div>
                                <StatusBadge domain="order" status={log.to_status} />
                              </div>
                            )}
                          </For>
                        </div>
                      </AdaptiveCard>
                    </div>
                  </div>
                </div>
              );
            }}
          </Show>
        </Show>
      </div>

      {/* Popup Peringatan Process */}
      <AdaptiveSheetModal
        isOpen={confirmProcessOpen()}
        onClose={() => setConfirmProcessOpen(false)}
        title="Proses Pesanan ke Pembayaran"
        size="sm"
      >
        <ModalBody class="p-0">
          <Text variant="body">
            Peringatan: Order <strong>{detailQuery.data?.name}</strong> akan diproses ke tahap{' '}
            <strong>Menunggu Pembayaran</strong> dan tidak dapat diedit kembali. Lanjutkan?
          </Text>
        </ModalBody>
        <ModalFooter class="px-0 pb-0 pt-3 mt-4">
          <Button
            variant="ghost"
            leftIcon={<RotateCcw class="w-4 h-4" />}
            onClick={() => setConfirmProcessOpen(false)}
          >
            Batal
          </Button>
          <Button
            variant="primary"
            leftIcon={<ArrowRightCircle class="w-4 h-4" />}
            loading={processMutation.isPending}
            onClick={() => void handleConfirmProcess()}
          >
            Ya, Proses & Bayar
          </Button>
        </ModalFooter>
      </AdaptiveSheetModal>

      {/* Popup QC (Sudah Diproses) */}
      <AdaptiveSheetModal
        isOpen={qcModalOpen()}
        onClose={() => setQcModalOpen(false)}
        title="Konfirmasi Pemeriksaan Kualitas"
        size="sm"
      >
        <ModalBody class="p-0">
          <Text variant="body">
            Apakah seluruh barang pada order <strong>{detailQuery.data?.name}</strong> sudah
            selesai diproduksi, lolos QC, dan siap untuk dikirim?
          </Text>
        </ModalBody>
        <ModalFooter class="px-0 pb-0 pt-3 mt-4">
          <Button
            variant="outline"
            leftIcon={<Clock class="w-4 h-4" />}
            loading={qcMutation.isPending}
            onClick={() => void handleQcDecision(false)}
          >
            Belum Siap
          </Button>
          <Button
            variant="primary"
            leftIcon={<CheckCircle2 class="w-4 h-4" />}
            loading={qcMutation.isPending}
            onClick={() => void handleQcDecision(true)}
          >
            Ya, Barang Siap (Lolos QC)
          </Button>
        </ModalFooter>
      </AdaptiveSheetModal>

      {/* Popup Kirim (Shipment Dispatch) */}
      <AdaptiveSheetModal
        isOpen={shipModalOpen()}
        onClose={() => setShipModalOpen(false)}
        title="Kirim Pesanan (Input Kurir & Resi)"
        size="lg"
      >
        <form onSubmit={(e) => void handleSubmitShipment(e)} class="space-y-4">
          <Show when={detailQuery.data?.shipping_plan?.biteship_quote_id}>
            <div class="rounded-xl border border-matcha-200 bg-matcha-50/40 p-3 flex flex-wrap items-center justify-between gap-2">
              <div class="text-xs text-[#435246]">
                Kurir sudah dipilih di draft: <strong>{detailQuery.data?.shipping_plan?.courier_name} — {detailQuery.data?.shipping_plan?.service_name}</strong>
              </div>
              <Button
                type="button"
                variant="outline"
                size="sm"
                loading={creatingBiteshipOrder()}
                onClick={() => void handleCreateBiteshipOrder()}
              >
                Buat Order Biteship
              </Button>
            </div>
          </Show>
          <div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
            <Select
              label="Kurir (Master Shipping Method) *"
              value={courierId()}
              onChange={(e) => {
                const nextId = e.currentTarget.value;
                setCourierId(nextId);
                const firstSrv =
                  activeCouriers().find((c) => c.id === nextId)?.services?.[0]?.id ?? '';
                setServiceId(firstSrv);
              }}
              options={[
                { value: '', label: '-- Pilih Kurir --' },
                ...activeCouriers().map((c) => ({
                  value: c.id,
                  label: `${c.name} (${c.code})`,
                })),
              ]}
            />
            <Select
              label="Layanan Kurir"
              value={serviceId()}
              disabled={!courierId() || selectedCourierServices().length === 0}
              onChange={(e) => setServiceId(e.currentTarget.value)}
              options={[
                { value: '', label: '-- Pilih Layanan --' },
                ...selectedCourierServices().map((s) => ({
                  value: s.id,
                  label: `${s.name}${s.sla_label ? ` (${s.sla_label})` : ''}`,
                })),
              ]}
            />
          </div>

          <div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
            <TextInput
              label={`Berat (gram) — ${(weightGrams() / 1000).toFixed(2)} kg *`}
              type="number"
              min="1"
              value={weightGrams()}
              onInput={(e) => setWeightGrams(parseInt(e.currentTarget.value, 10) || 0)}
            />
            <TextInput
              label="Nomor AWB / Resi *"
              placeholder="Contoh: JNE261200001"
              value={trackingNumber()}
              onInput={(e) => setTrackingNumber(e.currentTarget.value)}
            />
          </div>

          <div class="grid grid-cols-3 gap-3">
            <TextInput
              label="Panjang (cm) *"
              type="number"
              min="1"
              value={lengthCm()}
              onInput={(e) => setLengthCm(parseInt(e.currentTarget.value, 10) || 0)}
            />
            <TextInput
              label="Lebar (cm) *"
              type="number"
              min="1"
              value={widthCm()}
              onInput={(e) => setWidthCm(parseInt(e.currentTarget.value, 10) || 0)}
            />
            <TextInput
              label="Tinggi (cm) *"
              type="number"
              min="1"
              value={heightCm()}
              onInput={(e) => setHeightCm(parseInt(e.currentTarget.value, 10) || 0)}
            />
          </div>

          <div class="space-y-2">
            <div class="flex items-center justify-between text-xs">
              <span class="font-medium text-[#435246]">
                Bukti Foto Resi / Paket * (Min 1, Maks 5)
              </span>
              <span class="font-mono text-[#5F6F62]">{receiptPhotos().length} / 5</span>
            </div>
            <label class="inline-flex items-center gap-1.5 px-3 h-9 rounded-lg border border-matcha-200 bg-white text-xs font-semibold text-matcha-800 hover:bg-matcha-50 cursor-pointer">
              <Upload class="w-3.5 h-3.5" />
              <span>{uploadingReceipt() ? 'Mengunggah...' : 'Upload Foto Resi'}</span>
              <input
                type="file"
                accept="image/*"
                multiple
                disabled={receiptPhotos().length >= 5 || uploadingReceipt()}
                class="hidden"
                onChange={(e) => {
                  void handleUploadReceiptFiles(e.currentTarget.files);
                  e.currentTarget.value = '';
                }}
              />
            </label>
            <Show when={receiptPhotos().length > 0}>
              <div class="grid grid-cols-2 sm:grid-cols-5 gap-2">
                <For each={receiptPhotos()}>
                  {(photo, pIdx) => (
                    <div class="relative rounded-lg border border-matcha-200 overflow-hidden bg-white">
                      <img
                        src={photo.url}
                        alt={photo.file_name}
                        class="w-full h-20 object-cover cursor-pointer"
                        onClick={() =>
                          setPreviewMockup({
                            file_name: photo.file_name,
                            mime_type: 'image/webp',
                            url: photo.url,
                          })
                        }
                      />
                      <button
                        type="button"
                        aria-label="Hapus foto resi"
                        onClick={() =>
                          setReceiptPhotos((prev) => prev.filter((_, i) => i !== pIdx()))
                        }
                        class="absolute top-1 right-1 w-5 h-5 rounded-full bg-rose-600 text-white flex items-center justify-center"
                      >
                        <X class="w-3 h-3" />
                      </button>
                    </div>
                  )}
                </For>
              </div>
            </Show>
          </div>

          <ModalFooter class="px-0 pb-0 pt-3">
            <Button
              type="button"
              variant="ghost"
              leftIcon={<XCircle class="w-4 h-4" />}
              onClick={() => setShipModalOpen(false)}
            >
              Batal
            </Button>
            <Button
              type="submit"
              variant="primary"
              loading={shipMutation.isPending}
              leftIcon={<Truck class="w-4 h-4" />}
            >
              Konfirmasi & Kirim
            </Button>
          </ModalFooter>
        </form>
      </AdaptiveSheetModal>

      {/* Popup Pause */}
      <AdaptiveSheetModal
        isOpen={pauseModalOpen()}
        onClose={() => setPauseModalOpen(false)}
        title="Jeda Pesanan"
        size="sm"
      >
        <div class="space-y-3">
          <Text variant="body">
            Order akan dijeda. Sisa hari kerja dilanjutkan dari tanggal order dilanjutkan.
          </Text>
          <TextInput
            label="Alasan Jeda *"
            placeholder="Contoh: menunggu konfirmasi bahan dari customer"
            value={pauseReason()}
            onInput={(e) => setPauseReason(e.currentTarget.value)}
          />
          <Text variant="caption" class="text-[#5F6F62]">
            Alasan tidak ditampilkan di riwayat perubahan.
          </Text>
        </div>
        <ModalFooter class="px-0 pb-0 pt-3 mt-4">
          <Button
            variant="ghost"
            leftIcon={<RotateCcw class="w-4 h-4" />}
            onClick={() => setPauseModalOpen(false)}
          >
            Batal
          </Button>
          <Button
            variant="primary"
            leftIcon={<Pause class="w-4 h-4" />}
            loading={pauseMutation.isPending}
            onClick={() => void handlePauseOrder()}
          >
            Jeda Order
          </Button>
        </ModalFooter>
      </AdaptiveSheetModal>

      {/* Popup Complete */}
      <AdaptiveSheetModal
        isOpen={completeModalOpen()}
        onClose={() => setCompleteModalOpen(false)}
        title="Selesaikan Pesanan"
        size="sm"
      >
        <ModalBody class="p-0">
          <Text variant="body">
            Tandai order <strong>{detailQuery.data?.name}</strong> sebagai{' '}
            <strong>Selesai</strong>?
          </Text>
        </ModalBody>
        <ModalFooter class="px-0 pb-0 pt-3 mt-4">
          <Button
            variant="ghost"
            leftIcon={<RotateCcw class="w-4 h-4" />}
            onClick={() => setCompleteModalOpen(false)}
          >
            Batal
          </Button>
          <Button
            variant="success"
            leftIcon={<CheckCircle2 class="w-4 h-4" />}
            loading={completeMutation.isPending}
            onClick={() => void handleConfirmComplete()}
          >
            Ya, Complete Order
          </Button>
        </ModalFooter>
      </AdaptiveSheetModal>

      {/* Popup Archive */}
      <AdaptiveSheetModal
        isOpen={confirmArchiveOpen()}
        onClose={() => setConfirmArchiveOpen(false)}
        title={detailQuery.data?.is_archived ? 'Pulihkan Pesanan' : 'Arsipkan Pesanan'}
        size="sm"
      >
        <ModalBody class="p-0">
          <Text variant="body">
            {detailQuery.data?.is_archived
              ? `Pulihkan order "${detailQuery.data?.name}" dari arsip?`
              : `Arsipkan order "${detailQuery.data?.name}"?`}
          </Text>
        </ModalBody>
        <ModalFooter class="px-0 pb-0 pt-3 mt-4">
          <Button
            variant="ghost"
            leftIcon={<RotateCcw class="w-4 h-4" />}
            onClick={() => setConfirmArchiveOpen(false)}
          >
            Batal
          </Button>
          <Button
            variant="primary"
            leftIcon={
              detailQuery.data?.is_archived ? (
                <ArchiveRestore class="w-4 h-4" />
              ) : (
                <Archive class="w-4 h-4" />
              )
            }
            loading={archiveMutation.isPending}
            onClick={() => void handleToggleArchive()}
          >
            {detailQuery.data?.is_archived ? 'Ya, Pulihkan' : 'Ya, Arsipkan'}
          </Button>
        </ModalFooter>
      </AdaptiveSheetModal>

      {/* Popup Delete */}
      <AdaptiveSheetModal
        isOpen={confirmDeleteOpen()}
        onClose={() => setConfirmDeleteOpen(false)}
        title="Hapus Pesanan"
        size="sm"
      >
        <ModalBody class="p-0">
          <Text variant="body">
            Peringatan: Apakah Anda yakin ingin menghapus order{' '}
            <strong>{detailQuery.data?.name}</strong>? Tindakan ini tidak dapat dibatalkan.
          </Text>
        </ModalBody>
        <ModalFooter class="px-0 pb-0 pt-3 mt-4">
          <Button
            variant="ghost"
            leftIcon={<RotateCcw class="w-4 h-4" />}
            onClick={() => setConfirmDeleteOpen(false)}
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

      <MockupPreviewModal
        mockup={previewMockup()}
        onClose={() => setPreviewMockup(null)}
      />
    </AppShell>
  );
}
