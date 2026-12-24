import { createEffect, createMemo, createSignal, For, onCleanup, Show } from 'solid-js';
import { useNavigate, useParams } from '@solidjs/router';
import { useQueryClient } from '@tanstack/solid-query';
import QRCode from 'qrcode';
import {
  AlertTriangle,
  ArrowLeft,
  Banknote,
  CheckCircle2,
  Copy,
  CreditCard,
  Download,
  ExternalLink,
  Landmark,
  QrCode,
  RefreshCw,
  Wallet,
  XCircle,
} from 'lucide-solid';
import {
  BILLING_QUERY_KEYS,
  calculateCustomerTotal,
  cancelBelibayarPayment,
  checkOrderBelibayarPaymentStatus,
  createOrderBelibayarPayment,
  createOrderDetailQuery,
  createOrderPaymentGatewaysQuery,
  createManualTransferAccountsQuery,
  createPayOrderMutation,
  formatGatewayFeeLabel,
  ORDERS_QUERY_KEYS,
  type OrderPaymentGatewayOption,
  type OrderPaymentScheme,
  type PaymentRecord,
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
  NumberStepper,
  RadioGroup,
  RupiahInput,
  ShimmerSkeleton,
  StatusBadge,
  Text,
  TextInput,
  toast,
} from '@/shared/components';
import { formatRupiah } from '@/shared/utils/currency';

function isBelibayar(gw: OrderPaymentGatewayOption): boolean {
  return gw.provider.toLowerCase() === 'belibayar';
}

function groupLabel(gw: OrderPaymentGatewayOption): string {
  return isBelibayar(gw) ? 'Belibayar' : gw.provider;
}

export function OrderPaymentPage() {
  const params = useParams<{ id: string }>();
  const navigate = useNavigate();
  const queryClient = useQueryClient();

  const orderQuery = createOrderDetailQuery(() => params.id);
  const gatewaysQuery = createOrderPaymentGatewaysQuery();
  const manualAccountsQuery = createManualTransferAccountsQuery();
  const payMutation = createPayOrderMutation();

  const [scheme, setScheme] = createSignal<OrderPaymentScheme>('cash');
  const [dpPercent, setDpPercent] = createSignal(50);
  const [selectedGatewayId, setSelectedGatewayId] = createSignal('');
  const [selectedAccountId, setSelectedAccountId] = createSignal('');
  const [referenceNo, setReferenceNo] = createSignal('');
  const [idempKey, setIdempKey] = createSignal(generateIdempotencyKey());

  const [manualModalOpen, setManualModalOpen] = createSignal(false);
  const [cashModalOpen, setCashModalOpen] = createSignal(false);
  const [gatewayModalOpen, setGatewayModalOpen] = createSignal(false);
  const [gatewayPayment, setGatewayPayment] = createSignal<PaymentRecord | null>(null);
  const [gatewayLoading, setGatewayLoading] = createSignal(false);
  const [cancelModalOpen, setCancelModalOpen] = createSignal(false);
  const [cancelReason, setCancelReason] = createSignal('');
  let qrCanvasRef: HTMLCanvasElement | undefined;

  const gateways = createMemo(() => gatewaysQuery.data ?? []);
  const selectedGateway = createMemo<OrderPaymentGatewayOption | undefined>(() =>
    gateways().find((g) => g.id === selectedGatewayId())
  );

  const selectedGatewayAccounts = createMemo(() =>
    (manualAccountsQuery.data ?? []).filter((acc) => acc.gateway_id === selectedGatewayId())
  );
  const selectedBankAccount = createMemo(
    () =>
      selectedGatewayAccounts().find((acc) => acc.id === selectedAccountId()) ??
      selectedGatewayAccounts().find((acc) => acc.is_primary) ??
      selectedGatewayAccounts()[0]
  );
  createEffect(() => {
    if (!manualModalOpen()) return;
    const accounts = selectedGatewayAccounts();
    if (accounts.length === 0) {
      setSelectedAccountId('');
      return;
    }
    setSelectedAccountId((accounts.find((acc) => acc.is_primary) ?? accounts[0]).id);
  });

  const groupedGateways = createMemo(() => {
    const groups = new Map<string, OrderPaymentGatewayOption[]>();
    for (const gw of gateways()) {
      const key = groupLabel(gw);
      const list = groups.get(key) ?? [];
      list.push(gw);
      groups.set(key, list);
    }
    return Array.from(groups.entries()).map(([label, items]) => ({ label, items }));
  });

  const activePendingGateway = createMemo(() => {
    const ord = orderQuery.data;
    if (!ord) return null;
    const pending = ord.payment_logs.filter(
      (l) => l.status === 'pending' && l.gateway_status === 'pending'
    );
    if (pending.length === 0) return null;
    return pending[pending.length - 1];
  });

  const isPendingExpired = createMemo(() => {
    const p = activePendingGateway();
    if (!p?.expires_at) return false;
    return new Date(p.expires_at).getTime() <= Date.now();
  });

  createEffect(() => {
    const list = gateways();
    if (list.length > 0 && !selectedGatewayId()) {
      setSelectedGatewayId(list[0].id);
    }
  });

  createEffect(() => {
    const payment = gatewayPayment();
    const code = payment?.qr_content?.trim() || payment?.payment_code?.trim();
    if (gatewayModalOpen() && code && qrCanvasRef) {
      void QRCode.toCanvas(qrCanvasRef, code, {
        width: 220,
        margin: 2,
        errorCorrectionLevel: 'M',
        color: { dark: '#131b14', light: '#ffffff' },
      });
    }
  });

  createEffect(() => {
    const open = gatewayModalOpen();
    const payment = gatewayPayment();
    if (!open || !payment || payment.gateway_status !== 'pending') return;
    const timer = setInterval(() => {
      void handleCheckGatewayStatus(true);
    }, 5000);
    onCleanup(() => clearInterval(timer));
  });

  const isRemainingSettlement = createMemo(() => {
    const ord = orderQuery.data;
    return Boolean(ord && ord.paid_amount > 0 && ord.status !== 'waiting-payment');
  });

  const remainingBalance = createMemo(() => {
    const ord = orderQuery.data;
    if (!ord) return 0;
    const activeSum = ord.payment_logs
      .filter((l) => !l.gateway_status || !['expired', 'cancelled', 'failed'].includes(l.gateway_status))
      .reduce((sum, l) => sum + l.amount, 0);
    return Math.max(0, ord.grand_total - activeSum);
  });

  const payAmount = createMemo(() => {
    const ord = orderQuery.data;
    if (!ord) return 0;
    if (scheme() === 'dp') {
      const pct = Math.min(99, Math.max(1, dpPercent()));
      return Math.min(remainingBalance(), Math.round((ord.grand_total * pct) / 100));
    }
    return remainingBalance();
  });

  const maxInstallmentPct = createMemo(() => {
    const ord = orderQuery.data;
    if (!ord || ord.grand_total <= 0) return 99;
    return Math.min(99, Math.floor((remainingBalance() / ord.grand_total) * 100));
  });

  const setDpFromNominal = (nominal: number) => {
    const ord = orderQuery.data;
    if (!ord || ord.grand_total <= 0) return;
    const pct = Math.min(
      maxInstallmentPct(),
      Math.max(1, Math.round((nominal / ord.grand_total) * 100))
    );
    setDpPercent(pct);
  };

  const customerTotal = createMemo(() => {
    const gw = selectedGateway();
    if (!gw) return { fee: 0, total: payAmount() };
    return calculateCustomerTotal(payAmount(), gw);
  });

  const openGatewayPayment = async (amount: number) => {
    const ord = orderQuery.data;
    const gw = selectedGateway();
    if (!ord || !gw) {
      toast.error('Pilih pembayaran online terlebih dahulu.');
      return;
    }
    setGatewayLoading(true);
    try {
      const payment = await createOrderBelibayarPayment(ord.id, gw, amount);
      setGatewayPayment(payment);
      setGatewayModalOpen(true);
      await queryClient.invalidateQueries({ queryKey: ORDERS_QUERY_KEYS.all });
    } catch (err) {
      if (err instanceof ProblemDetailsException) toast.fromProblemDetails(err.problem);
      else toast.error('Gagal membuat instruksi pembayaran Belibayar.');
    } finally {
      setGatewayLoading(false);
    }
  };

  const handleOpenGatewayPopup = async () => {
    const ord = orderQuery.data;
    const gw = selectedGateway();
    if (!ord || !gw) {
      toast.error('Pilih pembayaran online terlebih dahulu.');
      return;
    }
    if (payAmount() <= 0) {
      toast.error('Tagihan sudah lunas.');
      return;
    }

    if (isBelibayar(gw)) {
      await openGatewayPayment(payAmount());
      return;
    }
    if (gw.channel_type === 'bank_transfer') {
      setManualModalOpen(true);
      return;
    }
    if (gw.channel_type === 'cash') {
      setCashModalOpen(true);
    }
  };

  const handleConfirmPayment = async () => {
    const ord = orderQuery.data;
    const gw = selectedGateway();
    if (!ord || !gw) return;

    try {
      await payMutation.mutateAsync({
        id: ord.id,
        input: {
          scheme: scheme(),
          dp_percent:
            scheme() === 'dp' ? Math.min(maxInstallmentPct(), dpPercent()) : undefined,
          payment_gateway_id: gw.id,
          reference_no: referenceNo().trim() || undefined,
        },
        idempotencyKey: idempKey(),
      });
      setIdempKey(generateIdempotencyKey());
      setManualModalOpen(false);
      setCashModalOpen(false);
      toast.success('Pembayaran berhasil dicatat!');
      navigate(`/orders/${ord.id}`);
    } catch (err) {
      if (err instanceof ProblemDetailsException) toast.fromProblemDetails(err.problem);
      else toast.error('Gagal mencatat pembayaran.');
    }
  };

  const handleContinuePendingPayment = async () => {
    const ord = orderQuery.data;
    const pending = activePendingGateway();
    if (!ord || !pending) return;
    const gw =
      gateways().find((g) => g.name === pending.payment_gateway_name) ??
      gateways().find((g) => g.id === selectedGatewayId()) ??
      gateways().find(isBelibayar);
    if (gw) setSelectedGatewayId(gw.id);
    await openGatewayPayment(pending.amount);
  };

  const handleCancelPendingPayment = async () => {
    const pending = activePendingGateway();
    if (!pending) return;
    const reason = cancelReason().trim();
    if (reason.length < 5) {
      toast.error('Alasan pembatalan minimal 5 karakter.');
      return;
    }
    try {
      await cancelBelibayarPayment(pending.id, reason);
      setCancelModalOpen(false);
      setCancelReason('');
      await queryClient.invalidateQueries({ queryKey: ORDERS_QUERY_KEYS.all });
      await queryClient.invalidateQueries({ queryKey: BILLING_QUERY_KEYS.all });
      toast.success('Pembayaran pending dibatalkan. Silakan buat pembayaran baru.');
    } catch (err) {
      if (err instanceof ProblemDetailsException) toast.fromProblemDetails(err.problem);
      else toast.error('Gagal membatalkan pembayaran pending.');
    }
  };

  const triggerPngDownload = (dataUrl: string, filename: string) => {
    const a = document.createElement('a');
    a.href = dataUrl;
    a.download = filename;
    document.body.appendChild(a);
    a.click();
    document.body.removeChild(a);
    toast.success('Gambar QR berhasil diunduh.');
  };

  const handleDownloadQris = () => {
    const payment = gatewayPayment();
    if (!orderQuery.data || !payment || !qrCanvasRef) return;
    triggerPngDownload(
      qrCanvasRef.toDataURL('image/png'),
      `QRIS-${orderQuery.data.code}.png`
    );
  };

  const handleCheckGatewayStatus = async (silent = false) => {
    const payment = gatewayPayment();
    const ord = orderQuery.data;
    if (!payment || !ord) return;
    if (!silent) setGatewayLoading(true);
    try {
      const updated = await checkOrderBelibayarPaymentStatus(payment.id);
      setGatewayPayment(updated);
      if (updated.gateway_status === 'paid') {
        await queryClient.invalidateQueries({ queryKey: ORDERS_QUERY_KEYS.all });
        await queryClient.invalidateQueries({ queryKey: BILLING_QUERY_KEYS.all });
        setGatewayModalOpen(false);
        toast.success('Pembayaran berhasil dikonfirmasi!');
        navigate(`/orders/${ord.id}`);
      }
    } catch (err) {
      if (!silent) {
        if (err instanceof ProblemDetailsException) toast.fromProblemDetails(err.problem);
        else toast.error('Gagal memeriksa status pembayaran.');
      }
    } finally {
      if (!silent) setGatewayLoading(false);
    }
  };

  const instructionTitle = createMemo(() => {
    const payment = gatewayPayment();
    if (!payment) return 'Instruksi Pembayaran';
    if (payment.qr_content || payment.qr_url) return 'Scan QRIS untuk Membayar';
    if (payment.payment_code) return 'Kode Pembayaran';
    return 'Selesaikan Pembayaran';
  });

  return (
    <AppShell>
      <div class="w-full space-y-5 min-w-0">
        <div class="flex items-center gap-3">
          <Button
            variant="ghost"
            size="sm"
            aria-label="Kembali ke detail pesanan"
            onClick={() => navigate(`/orders/${params.id}`)}
            class="px-2.5"
          >
            <ArrowLeft class="w-4 h-4" />
          </Button>
          <div>
            <Heading level={1} class="flex items-center gap-2">
              <CreditCard class="w-6 h-6 text-matcha-600 shrink-0" />
              <span>Pembayaran Pesanan</span>
            </Heading>
            <Text variant="caption">
              Pilih metode pembayaran dan channel gateway. Biaya gateway ditampilkan sebelum
              konfirmasi.
            </Text>
          </div>
        </div>

        <Show
          when={!orderQuery.isPending}
          fallback={<ShimmerSkeleton variant="card" count={2} />}
        >
          <Show
            when={orderQuery.data}
            fallback={
              <EmptyState
                title="Pesanan Tidak Ditemukan"
                description="Order tidak tersedia."
                actionLabel="Kembali ke Daftar Pesanan"
                onAction={() => navigate('/orders')}
              />
            }
          >
            {(ord) => (
              <div class="grid grid-cols-1 xl:grid-cols-12 gap-5 items-start">
                <div class="xl:col-span-8 space-y-5">
                  <Show
                    when={!activePendingGateway()}
                    fallback={
                      <AdaptiveCard
                        header={
                          <div class="flex items-center justify-between w-full">
                            <Heading level={2}>Pembayaran Menunggu</Heading>
                            <MonoCode code={ord().code} />
                          </div>
                        }
                      >
                        <div class="space-y-4">
                          <div class="p-4 rounded-xl bg-amber-50 border border-amber-200 text-sm text-amber-900 space-y-2">
                            <div class="flex items-start gap-2 font-bold">
                              <AlertTriangle class="w-4 h-4 shrink-0 mt-0.5" />
                              <span>
                                Ada pembayaran{' '}
                                {activePendingGateway()?.payment_gateway_name || 'gateway'} yang
                                masih pending sebesar{' '}
                                <strong class="font-mono">
                                  {formatRupiah(activePendingGateway()?.amount ?? 0)}
                                </strong>
                                .
                              </span>
                            </div>
                            <div class="text-xs text-amber-800">
                              Pembayaran baru tidak dapat dibuat selama pembayaran pending ini
                              belum selesai. Pilih: <strong>lanjutkan pembayaran</strong> atau{' '}
                              <strong>batalkan</strong> terlebih dahulu.
                              <Show when={isPendingExpired()}>
                                {' '}
                                Instruksi ini sudah kedaluwarsa — melanjutkan akan membuat instruksi
                                baru secara otomatis.
                              </Show>
                            </div>
                          </div>
                          <div class="flex flex-wrap justify-end gap-2">
                            <Button
                              type="button"
                              variant="outline"
                              leftIcon={<XCircle class="w-4 h-4" />}
                              onClick={() => setCancelModalOpen(true)}
                            >
                              Batalkan Pembayaran
                            </Button>
                            <Button
                              type="button"
                              variant="primary"
                              leftIcon={<CreditCard class="w-4 h-4" />}
                              loading={gatewayLoading()}
                              onClick={() => void handleContinuePendingPayment()}
                            >
                              Lanjutkan Pembayaran
                            </Button>
                          </div>
                        </div>
                      </AdaptiveCard>
                    }
                  >
                    <AdaptiveCard
                      header={
                        <div class="flex items-center justify-between w-full">
                          <Heading level={2}>1. Metode Pembayaran</Heading>
                          <MonoCode code={ord().code} />
                        </div>
                      }
                    >
                      <div class="space-y-4">
                        <RadioGroup
                          name="order_payment_scheme"
                          variant="pill"
                          value={scheme()}
                          onChange={(val) => setScheme(val as OrderPaymentScheme)}
                          options={
                            isRemainingSettlement()
                              ? [
                                  { value: 'cash', label: 'Lunasi Sisa (100%)' },
                                  { value: 'dp', label: 'Cicil Sebagian (DP %)' },
                                ]
                              : [
                                  { value: 'cash', label: 'CASH (Lunas 100%)' },
                                  { value: 'dp', label: 'DP (Down Payment %)' },
                                ]
                          }
                        />

                        <Show when={scheme() === 'cash' && isRemainingSettlement()}>
                          <div class="p-3 rounded-xl bg-emerald-50 border border-emerald-200 text-xs text-emerald-800">
                            Mode <strong>Pelunasan</strong> — membayar seluruh sisa tagihan sebesar{' '}
                            <strong class="font-mono">{formatRupiah(remainingBalance())}</strong>.
                          </div>
                        </Show>

                        <Show when={scheme() === 'dp'}>
                          <div class="p-4 rounded-xl border border-matcha-200 bg-matcha-50/30 space-y-3">
                            <div class="text-xs font-semibold text-[#435246]">
                              {isRemainingSettlement()
                                ? 'Pilih Persentase Cicilan (%)'
                                : 'Pilih Persentase DP (%)'}
                            </div>
                            <div class="flex flex-wrap items-center gap-2">
                              {[30, 50, 70].map((pct) => (
                                <Button
                                  type="button"
                                  size="sm"
                                  variant={dpPercent() === pct ? 'primary' : 'outline'}
                                  onClick={() => setDpPercent(Math.min(maxInstallmentPct(), pct))}
                                >
                                  {pct}%
                                </Button>
                              ))}
                              <div class="w-36">
                                <NumberStepper
                                  value={dpPercent()}
                                  min={1}
                                  max={maxInstallmentPct()}
                                  onChange={setDpPercent}
                                />
                              </div>
                            </div>

                            <div class="space-y-1.5">
                              <div class="text-xs font-semibold text-[#435246]">
                                Nominal Bayar (Rp)
                              </div>
                              <RupiahInput
                                aria-label="Nominal Bayar DP"
                                value={payAmount()}
                                onValueChange={setDpFromNominal}
                              />
                              <div class="text-xs text-[#5F6F62]">
                                Setara <strong>{dpPercent()}%</strong> dari Grand Total — dibulatkan
                                mengikuti persentase, maksimal sisa tagihan.
                              </div>
                            </div>
                          </div>
                        </Show>
                      </div>
                    </AdaptiveCard>

                    <AdaptiveCard header={<Heading level={2}>2. Pilih Pembayaran Online</Heading>}>
                      <div class="space-y-5">
                        <For each={groupedGateways()}>
                          {(group) => (
                            <div class="space-y-2">
                              <div class="text-xs font-bold uppercase tracking-wide text-[#5F6F62]">
                                {group.label}
                              </div>
                              <div class="grid grid-cols-1 md:grid-cols-2 gap-3">
                                <For each={group.items}>
                                  {(gw) => {
                                    const isSelected = () => selectedGatewayId() === gw.id;
                                    const charged = () =>
                                      gw.fee_bearer === 'customer' ? customerTotal().fee : 0;
                                    return (
                                      <button
                                        type="button"
                                        onClick={() => setSelectedGatewayId(gw.id)}
                                        class={`text-left p-4 rounded-xl border transition space-y-1.5 ${
                                          isSelected()
                                            ? 'border-matcha-600 bg-matcha-50/70 ring-1 ring-matcha-500'
                                            : 'border-matcha-200 bg-white hover:bg-matcha-50/30'
                                        }`}
                                      >
                                        <div class="flex items-center justify-between gap-2">
                                          <span class="font-bold text-sm text-[#131B14]">
                                            {gw.name}
                                          </span>
                                          <StatusBadge
                                            domain="gateway_channel"
                                            status={gw.channel_type}
                                          />
                                        </div>
                                        <div class="text-xs text-[#5F6F62]">{gw.provider}</div>
                                        <div class="text-xs font-mono text-matcha-800">
                                          Fee: {formatGatewayFeeLabel(gw)}
                                          {charged() > 0
                                            ? ` (+${formatRupiah(charged())})`
                                            : ' (ditanggung merchant)'}
                                        </div>
                                      </button>
                                    );
                                  }}
                                </For>
                              </div>
                            </div>
                          )}
                        </For>
                      </div>

                      <div class="mt-5 flex justify-end">
                        <Button
                          type="button"
                          variant="primary"
                          size="md"
                          loading={gatewayLoading()}
                          leftIcon={<CreditCard class="w-4 h-4" />}
                          onClick={() => void handleOpenGatewayPopup()}
                        >
                          Lanjutkan Pembayaran ({formatRupiah(customerTotal().total)})
                        </Button>
                      </div>
                    </AdaptiveCard>
                  </Show>
                </div>

                <div class="xl:col-span-4">
                  <AdaptiveCard header={<Heading level={2}>Summary Total Harga</Heading>}>
                    <div class="space-y-2.5 text-sm">
                      <div class="flex justify-between text-[#5F6F62]">
                        <span>Order</span>
                        <strong class="text-[#131B14] text-right">{ord().name}</strong>
                      </div>
                      <div class="flex justify-between text-[#5F6F62]">
                        <span>Subtotal Produk</span>
                        <span class="font-mono">{formatRupiah(ord().subtotal_items)}</span>
                      </div>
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
                      <div class="flex justify-between text-emerald-700">
                        <span>Sudah Dibayar</span>
                        <span class="font-mono">{formatRupiah(ord().paid_amount)}</span>
                      </div>
                      <div class="flex justify-between pt-2 border-t border-matcha-200 font-bold text-matcha-800 text-base">
                        <span>Nominal Bayar Sekarang</span>
                        <span class="font-mono">{formatRupiah(payAmount())}</span>
                      </div>
                      <Show when={customerTotal().fee > 0}>
                        <div class="flex justify-between text-xs text-amber-700">
                          <span>Biaya Pembayaran (Ditanggung Pelanggan)</span>
                          <span class="font-mono">+{formatRupiah(customerTotal().fee)}</span>
                        </div>
                        <div class="flex justify-between text-xs font-semibold text-matcha-900">
                          <span>Total Dibayar Customer</span>
                          <span class="font-mono">{formatRupiah(customerTotal().total)}</span>
                        </div>
                      </Show>
                      <div class="flex justify-between text-xs text-rose-700 font-semibold">
                        <span>Sisa Setelah Bayar</span>
                        <span class="font-mono">
                          {formatRupiah(Math.max(0, remainingBalance() - payAmount()))}
                        </span>
                      </div>
                    </div>
                  </AdaptiveCard>
                </div>
              </div>
            )}
          </Show>
        </Show>
      </div>

      <AdaptiveSheetModal
        isOpen={manualModalOpen()}
        onClose={() => setManualModalOpen(false)}
        title="Pembayaran Transfer Manual"
        size="md"
      >
        <ModalBody class="p-0 space-y-4">
          <div class="p-3 rounded-xl bg-amber-50 border border-amber-200 flex items-start gap-2 text-xs text-amber-800">
            <AlertTriangle class="w-4 h-4 shrink-0 mt-0.5" />
            <span>
              <strong>Peringatan:</strong> Harap cek kembali nama bank, nomor rekening, dan atas
              nama penerima sebelum melakukan transfer.
            </span>
          </div>

          <Show
            when={selectedGatewayAccounts().length > 0}
            fallback={
              <div class="p-4 rounded-xl border border-amber-200 bg-amber-50 text-xs text-amber-800">
                Rekening transfer manual untuk kurir ini belum diatur. Minta admin menambahkan rekening di Payment Gateway.
              </div>
            }
          >
            <div class="space-y-2">
              <For each={selectedGatewayAccounts()}>
                {(acc) => (
                  <button
                    type="button"
                    onClick={() => setSelectedAccountId(acc.id)}
                    class={`w-full text-left p-3 rounded-xl border space-y-1 transition ${
                      selectedBankAccount()?.id === acc.id
                        ? 'border-matcha-600 bg-matcha-50/60 ring-1 ring-matcha-500'
                        : 'border-matcha-200 bg-white'
                    }`}
                  >
                    <div class="flex items-center justify-between gap-2">
                      <span class="flex items-center gap-2 font-bold text-sm text-[#131B14]">
                        <Landmark class="w-4 h-4 text-matcha-600" />
                        {acc.bank_name}
                      </span>
                      <Show when={acc.is_primary}>
                        <span class="text-[10px] font-semibold text-matcha-700 bg-matcha-100 rounded-full px-2 py-0.5">
                          Utama
                        </span>
                      </Show>
                    </div>
                    <div class="font-mono font-bold text-matcha-900">{acc.account_number}</div>
                    <div class="text-xs text-[#435246]">
                      Atas Nama: <strong>{acc.account_holder}</strong>
                    </div>
                    <div class="text-[11px] text-[#5F6F62]">
                      Nominal Transfer: {formatRupiah(payAmount())}
                    </div>
                  </button>
                )}
              </For>
              <Show when={selectedBankAccount()}>
                {(acc) => (
                  <Button
                    type="button"
                    variant="outline"
                    size="sm"
                    leftIcon={<Copy class="w-3.5 h-3.5" />}
                    onClick={() => {
                      void navigator.clipboard.writeText(acc().account_number);
                      toast.success('Nomor rekening disalin.');
                    }}
                  >
                    Salin Nomor Rekening
                  </Button>
                )}
              </Show>
            </div>
          </Show>

          <TextInput
            label="Nomor Referensi / Catatan Transfer (Opsional)"
            placeholder="Contoh: TRF-BCA-12345"
            value={referenceNo()}
            onInput={(e) => setReferenceNo(e.currentTarget.value)}
          />
        </ModalBody>
        <ModalFooter class="px-0 pb-0 pt-3 mt-4">
          <Button
            variant="ghost"
            leftIcon={<XCircle class="w-4 h-4" />}
            onClick={() => setManualModalOpen(false)}
          >
            Batal
          </Button>
          <Button
            variant="primary"
            leftIcon={<CheckCircle2 class="w-4 h-4" />}
            loading={payMutation.isPending}
            disabled={selectedGatewayAccounts().length === 0}
            onClick={() => void handleConfirmPayment()}
          >
            Sudah Bayar
          </Button>
        </ModalFooter>
      </AdaptiveSheetModal>

      <AdaptiveSheetModal
        isOpen={gatewayModalOpen()}
        onClose={() => setGatewayModalOpen(false)}
        title={instructionTitle()}
        size="md"
      >
        <ModalBody class="p-0 space-y-4">
          <div class="flex flex-col items-center gap-3 p-4 rounded-xl border border-matcha-200 bg-white">
            <div class="flex items-center gap-2 text-sm font-bold text-[#131B14]">
              {gatewayPayment()?.qr_content || gatewayPayment()?.qr_url ? (
                <QrCode class="w-4 h-4 text-matcha-600" />
              ) : (
                <Wallet class="w-4 h-4 text-matcha-600" />
              )}
              <span>{instructionTitle()}</span>
            </div>

            <Show when={gatewayPayment()?.qr_content || gatewayPayment()?.qr_url}>
              <Show
                when={gatewayPayment()?.qr_content}
                fallback={
                  <Show when={gatewayPayment()?.qr_url}>
                    <img
                      src={gatewayPayment()!.qr_url}
                      alt="QRIS"
                      class="w-56 h-56 object-contain border border-slate-200 rounded-lg p-2"
                    />
                  </Show>
                }
              >
                <canvas
                  ref={qrCanvasRef}
                  class="border border-slate-200 rounded-lg p-2 bg-white"
                />
              </Show>
            </Show>

            <Show when={!gatewayPayment()?.qr_content && gatewayPayment()?.payment_code}>
              <div class="w-full p-3 rounded-xl bg-matcha-50 border border-matcha-200 text-center">
                <div class="text-xs text-[#5F6F62] uppercase tracking-wide">
                  {gatewayPayment()?.payment_code_type === 'retail_code'
                    ? 'Kode Bayar Gerai'
                    : 'Nomor Rekening Virtual'}
                </div>
                <MonoCode code={gatewayPayment()!.payment_code!} />
                <Button
                  type="button"
                  size="sm"
                  variant="outline"
                  leftIcon={<Copy class="w-3.5 h-3.5" />}
                  onClick={() => {
                    void navigator.clipboard.writeText(gatewayPayment()!.payment_code!);
                    toast.success('Kode pembayaran disalin.');
                  }}
                >
                  Salin
                </Button>
              </div>
            </Show>

            <div class="text-center">
              <div class="font-mono font-bold text-lg text-matcha-800">
                {formatRupiah(gatewayPayment()?.gross_amount ?? payAmount())}
              </div>
              <Show when={(gatewayPayment()?.gateway_fee ?? 0) > 0}>
                <div class="text-xs text-[#5F6F62]">
                  Termasuk biaya gateway {formatRupiah(gatewayPayment()!.gateway_fee!)}
                </div>
              </Show>
              <div class="text-xs text-[#5F6F62]">
                Status:{' '}
                <strong>{gatewayPayment()?.gateway_status ?? 'pending'}</strong>
              </div>
            </div>
          </div>

          <div class="p-3 rounded-xl bg-slate-50 border border-slate-200 text-xs text-slate-700">
            Pembayaran diverifikasi otomatis lewat webhook Belibayar. Jika status belum berubah,
            gunakan tombol <strong>Cek Pembayaran</strong>. Jangan menutup halaman sebelum
            pembayaran selesai.
          </div>
        </ModalBody>
        <ModalFooter class="px-0 pb-0 pt-3 mt-4">
          <Show when={gatewayPayment()?.payment_link_url}>
            <a
              href={gatewayPayment()!.payment_link_url}
              target="_blank"
              rel="noopener noreferrer"
            >
              <Button variant="outline" leftIcon={<ExternalLink class="w-4 h-4" />}>
                Buka Halaman Bayar
              </Button>
            </a>
          </Show>
          <Show when={gatewayPayment()?.qr_content}>
            <Button
              variant="outline"
              leftIcon={<Download class="w-4 h-4" />}
              onClick={handleDownloadQris}
            >
              Download QRIS
            </Button>
          </Show>
          <Button
            variant="primary"
            leftIcon={<RefreshCw class="w-4 h-4" />}
            loading={gatewayLoading()}
            onClick={() => void handleCheckGatewayStatus()}
          >
            Cek Pembayaran
          </Button>
        </ModalFooter>
      </AdaptiveSheetModal>

      <AdaptiveSheetModal
        isOpen={cashModalOpen()}
        onClose={() => setCashModalOpen(false)}
        title="Pembayaran Cash di Tempat"
        size="sm"
      >
        <ModalBody class="p-0 space-y-3">
          <div class="p-3 rounded-xl bg-amber-50 border border-amber-200 flex items-start gap-2 text-xs text-amber-800">
            <Banknote class="w-4 h-4 shrink-0 mt-0.5" />
            <span>
              <strong>Peringatan:</strong> Pastikan uang tunai sebesar{' '}
              <strong class="font-mono">{formatRupiah(payAmount())}</strong> sudah diterima secara
              langsung di tempat sebelum konfirmasi.
            </span>
          </div>
        </ModalBody>
        <ModalFooter class="px-0 pb-0 pt-3 mt-4">
          <Button
            variant="ghost"
            leftIcon={<XCircle class="w-4 h-4" />}
            onClick={() => setCashModalOpen(false)}
          >
            Batal
          </Button>
          <Button
            variant="primary"
            leftIcon={<CheckCircle2 class="w-4 h-4" />}
            loading={payMutation.isPending}
            onClick={() => void handleConfirmPayment()}
          >
            Sudah Bayar
          </Button>
        </ModalFooter>
      </AdaptiveSheetModal>

      <AdaptiveSheetModal
        isOpen={cancelModalOpen()}
        onClose={() => setCancelModalOpen(false)}
        title="Batalkan Pembayaran Menunggu"
        size="sm"
      >
        <ModalBody class="p-0 space-y-3">
          <div class="p-3 rounded-xl bg-amber-50 border border-amber-200 flex items-start gap-2 text-xs text-amber-800">
            <AlertTriangle class="w-4 h-4 shrink-0 mt-0.5" />
            <span>
              Pembayaran pending sebesar{' '}
              <strong class="font-mono">{formatRupiah(activePendingGateway()?.amount ?? 0)}</strong>{' '}
              akan dibatalkan. Setelah dibatalkan, Anda dapat membuat pembayaran baru.
            </span>
          </div>
          <TextInput
            label="Alasan Pembatalan (min. 5 karakter)"
            placeholder="Contoh: Instruksi kedaluwarsa, dibuat ulang"
            value={cancelReason()}
            onInput={(e) => setCancelReason(e.currentTarget.value)}
          />
        </ModalBody>
        <ModalFooter class="px-0 pb-0 pt-3 mt-4">
          <Button
            variant="ghost"
            leftIcon={<XCircle class="w-4 h-4" />}
            onClick={() => setCancelModalOpen(false)}
          >
            Kembali
          </Button>
          <Button
            variant="primary"
            leftIcon={<CheckCircle2 class="w-4 h-4" />}
            onClick={() => void handleCancelPendingPayment()}
          >
            Ya, Batalkan
          </Button>
        </ModalFooter>
      </AdaptiveSheetModal>
    </AppShell>
  );
}
