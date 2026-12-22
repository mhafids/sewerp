import { Can } from '@/shared/components/guards/PermissionGuard';
import { createEffect, createSignal, For, Show } from 'solid-js';
import { useNavigate, useParams } from '@solidjs/router';
import {
  ArrowLeft,
  CheckCircle2,
  CreditCard,
  ExternalLink,
  Printer,
  ShieldAlert,
  Wallet,
  XCircle,
} from 'lucide-solid';
import {
  createBillingOrderDetailQuery,
  createPaymentDetailQuery,
  createPaymentsQuery,
  createVerifyPaymentMutation,
  createVoidPaymentMutation,
  resolvePaymentProofAccessUrl,
} from '@/shared/APIs';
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
  ShimmerSkeleton,
  StatusBadge,
  Text,
  Textarea,
  toast,
} from '@/shared/components';
import { useAuth } from '@/shared/hooks/useAuth';
import { formatRupiah } from '@/shared/utils/currency';
import { formatDateIndo, formatDateTimeIndo } from '@/shared/utils/date';
import { maskSensitiveValue } from '@/shared/utils/crypto';

const METHOD_LABELS: Record<string, string> = {
  manual_transfer: 'Manual Transfer',
  bank_transfer: 'Transfer Bank',
  cash: 'Tunai (Cash)',
  qris: 'QRIS',
};

export function PaymentDetailPage() {
  const params = useParams<{ id: string }>();
  const navigate = useNavigate();
  const { isOwner } = useAuth();

  const detailQuery = createPaymentDetailQuery(() => params.id);
  const orderQuery = createBillingOrderDetailQuery(() => detailQuery.data?.order_id);
  const siblingPaymentsQuery = createPaymentsQuery(() =>
    detailQuery.data?.order_id ? { order_id: detailQuery.data.order_id, per_page: 20 } : undefined
  );

  const verifyMutation = createVerifyPaymentMutation();
  const voidMutation = createVoidPaymentMutation();

  const [verifyOpen, setVerifyOpen] = createSignal(false);
  const [voidOpen, setVoidOpen] = createSignal(false);
  const [voidReason, setVoidReason] = createSignal('');
  const [voidError, setVoidError] = createSignal('');
  const [proofUrl, setProofUrl] = createSignal<string | null>(null);

  createEffect(() => {
    const p = detailQuery.data;
    if (!p) return;
    if (p.proof_asset_id) {
      void resolvePaymentProofAccessUrl(p.proof_asset_id).then(setProofUrl);
    } else if (p.proof_file_path) {
      setProofUrl(p.proof_file_path);
    }
  });

  const handleConfirmVerify = async () => {
    const p = detailQuery.data;
    if (!p) return;
    try {
      await verifyMutation.mutateAsync(p.id);
      toast.success('Pembayaran berhasil diverifikasi.');
      setVerifyOpen(false);
    } catch (err) {
      if (err instanceof ProblemDetailsException) toast.fromProblemDetails(err.problem);
      else toast.error('Gagal memverifikasi pembayaran.');
    }
  };

  const handleConfirmVoid = async () => {
    const p = detailQuery.data;
    if (!p) return;
    const reason = voidReason().trim();
    if (reason.length < 5) {
      setVoidError('Alasan pembatalan minimal 5 karakter.');
      return;
    }
    setVoidError('');
    try {
      await voidMutation.mutateAsync({ paymentId: p.id, input: { reason } });
      toast.success('Pembayaran berhasil dibatalkan (Void).');
      setVoidOpen(false);
      setVoidReason('');
    } catch (err) {
      if (err instanceof ProblemDetailsException) toast.fromProblemDetails(err.problem);
      else toast.error('Gagal membatalkan pembayaran.');
    }
  };

  const orderRemaining = () => {
    const o = orderQuery.data;
    if (!o) return 0;
    return Math.max(0, o.total_amount - o.paid_amount);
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
              aria-label="Kembali ke keuangan"
              onClick={() => navigate('/payments')}
              class="px-2.5"
            >
              <ArrowLeft class="w-4 h-4" />
            </Button>
            <div class="min-w-0">
              <Heading level={1} class="flex items-center gap-2">
                <Wallet class="w-6 h-6 text-matcha-600 shrink-0" />
                <span class="truncate">Detail Transaksi Pembayaran</span>
              </Heading>
              <Text variant="caption">Rincian mutasi pembayaran, bukti transfer, dan saldo pesanan</Text>
            </div>
          </div>

          <Show when={detailQuery.data}>
            {(p) => (
              <div class="flex flex-wrap items-center gap-2">
                <Button
                  variant="outline"
                  size="md"
                  iconOnlyOnMobile
                  aria-label="Lihat order terkait"
                  leftIcon={<ExternalLink class="w-4 h-4" />}
                  onClick={() => navigate(`/orders/${p().order_id}`)}
                >
                  Lihat Order
                </Button>
                <a href={`/orders/${p().order_id}/print/invoice`} target="_blank" aria-label="Cetak kwitansi">
                  <Button
                    variant="outline"
                    size="md"
                    iconOnlyOnMobile
                    aria-label="Cetak kwitansi"
                    leftIcon={<Printer class="w-4 h-4" />}
                  >
                    Cetak Kwitansi
                  </Button>
                </a>
                <Show when={orderRemaining() > 0}>
                  <Button
                    variant="primary"
                    size="md"
                    leftIcon={<CreditCard class="w-4 h-4" />}
                    onClick={() => navigate(`/payments/pay?order_id=${p().order_id}`)}
                  >
                    Bayar Kekurangan
                  </Button>
                </Show>
                <Show when={isOwner() && p().status === 'recorded'}>
                  <Button
                    variant="primary"
                    size="md"
                    leftIcon={<CheckCircle2 class="w-4 h-4" />}
                    onClick={() => setVerifyOpen(true)}
                  >
                    Verifikasi
                  </Button>
                </Show>
                <Show when={isOwner() && p().status !== 'voided'}>
                  <Button
                    variant="danger"
                    size="md"
                    iconOnlyOnMobile
                    aria-label="Batalkan pembayaran (void)"
                    leftIcon={<XCircle class="w-4 h-4" />}
                    onClick={() => setVoidOpen(true)}
                  >
                    Batalkan (Void)
                  </Button>
                </Show>
              </div>
            )}
          </Show>
        </div>

        <Show
          when={!detailQuery.isPending}
          fallback={<ShimmerSkeleton variant="card" count={2} />}
        >
          <Show
            when={detailQuery.data}
            fallback={
              <EmptyState
                icon={<Wallet class="w-6 h-6" />}
                title="Transaksi Tidak Ditemukan"
                description="Data transaksi pembayaran tidak tersedia atau telah dihapus."
                actionLabel="Kembali ke Keuangan"
                onAction={() => navigate('/payments')}
              />
            }
          >
            {(p) => (
              <div class="grid grid-cols-1 lg:grid-cols-3 gap-5">
                <div class="lg:col-span-2 space-y-5">
                  <AdaptiveCard
                    header={
                      <div class="flex flex-wrap items-center justify-between gap-2 w-full">
                        <div class="flex items-center gap-2">
                          <MonoCode code={p().id.slice(0, 12)} />
                          <StatusBadge domain="payment_record" status={p().status} />
                          <Show when={p().gateway_status}>
                            <StatusBadge domain="gateway_status" status={p().gateway_status!} />
                          </Show>
                        </div>
                        <span class="text-xs text-[#5F6F62]">
                          Dicatat {formatDateTimeIndo(p().created_at)}
                        </span>
                      </div>
                    }
                  >
                    <div class="grid grid-cols-2 sm:grid-cols-3 gap-4">
                      <div>
                        <Text variant="caption">Nominal Pembayaran</Text>
                        <div class="mt-1 text-xl font-mono font-bold text-emerald-700">
                          {formatRupiah(p().amount)}
                        </div>
                      </div>
                      <div>
                        <Text variant="caption">Metode Bayar</Text>
                        <div class="mt-1 text-sm font-semibold text-[#131B14]">
                          {METHOD_LABELS[p().payment_method] ?? p().payment_method}
                        </div>
                      </div>
                      <div>
                        <Text variant="caption">Tanggal Bayar</Text>
                        <div class="mt-1 text-sm font-medium text-[#131B14]">
                          {formatDateIndo(p().payment_date)}
                        </div>
                      </div>
                      <div>
                        <Text variant="caption">Nomor Referensi</Text>
                        <div class="mt-1 text-sm font-mono text-[#435246]">
                          {p().reference_number ? maskSensitiveValue(p().reference_number, 6) : '-'}
                        </div>
                      </div>
                      <Show when={(p().gateway_fee ?? 0) > 0}>
                        <div>
                          <Text variant="caption">Biaya Gateway (Fee)</Text>
                          <div class="mt-1 text-sm font-mono text-amber-700">
                            {formatRupiah(p().gateway_fee!)}
                          </div>
                        </div>
                        <div>
                          <Text variant="caption">Dana Bersih (Net)</Text>
                          <div class="mt-1 text-sm font-mono font-bold text-[#131B14]">
                            {formatRupiah(p().net_amount ?? p().amount - p().gateway_fee!)}
                          </div>
                        </div>
                      </Show>
                    </div>

                    <Show when={p().void_reason}>
                      <div class="mt-4 p-3 rounded-xl bg-rose-50 border border-rose-200 text-xs text-rose-800">
                        <strong>Alasan Pembatalan (Void):</strong> {p().void_reason}
                      </div>
                    </Show>
                  </AdaptiveCard>

                  {/* Bukti Pembayaran */}
                  <AdaptiveCard title="Bukti Pembayaran">
                    <Show
                      when={proofUrl()}
                      fallback={
                        <Text variant="caption">
                          Tidak ada foto bukti pembayaran terlampir untuk transaksi ini.
                        </Text>
                      }
                    >
                      {(url) => (
                        <div class="space-y-2">
                          <img
                            src={url()}
                            alt="Bukti Pembayaran"
                            class="max-h-80 rounded-xl border border-matcha-200 object-contain bg-slate-50"
                          />
                        </div>
                      )}
                    </Show>
                  </AdaptiveCard>

                </div>

                {/* Right Column: Order Summary & Sibling Payments */}
                <div class="space-y-5">
                  <AdaptiveCard title="Ringkasan Tagihan Pesanan">
                    <Show
                      when={orderQuery.data}
                      fallback={<ShimmerSkeleton variant="text" count={4} />}
                    >
                      {(ord) => (
                        <div class="space-y-2.5 text-sm">
                          <div class="flex justify-between">
                            <span class="text-[#5F6F62]">No. Order</span>
                            <strong class="font-mono">#{ord().order_number}</strong>
                          </div>
                          <div class="flex justify-between">
                            <span class="text-[#5F6F62]">Pelanggan</span>
                            <strong class="text-right">{ord().customer_name_snapshot}</strong>
                          </div>
                          <div class="flex justify-between">
                            <span class="text-[#5F6F62]">Total Tagihan</span>
                            <span class="font-mono font-semibold">{formatRupiah(ord().total_amount)}</span>
                          </div>
                          <div class="flex justify-between">
                            <span class="text-[#5F6F62]">Sudah Dibayar</span>
                            <span class="font-mono font-semibold text-emerald-700">
                              {formatRupiah(ord().paid_amount)}
                            </span>
                          </div>
                          <div class="flex justify-between pt-2 border-t border-matcha-200">
                            <span class="font-semibold text-[#131B14]">Sisa Kekurangan</span>
                            <span class="font-mono font-bold text-rose-700">
                              {formatRupiah(orderRemaining())}
                            </span>
                          </div>
                        </div>
                      )}
                    </Show>
                  </AdaptiveCard>

                  <AdaptiveCard title="Riwayat Pembayaran Order Ini">
                    <div class="space-y-2">
                      <For
                        each={siblingPaymentsQuery.data?.data ?? []}
                        fallback={<Text variant="caption">Tidak ada transaksi lain.</Text>}
                      >
                        {(sp) => (
                          <button
                            type="button"
                            onClick={() => navigate(`/payments/${sp.id}`)}
                            class="w-full text-left p-2.5 rounded-xl border border-matcha-200/70 hover:bg-matcha-50/50 transition flex items-center justify-between gap-2"
                          >
                            <div>
                              <div class="font-mono font-semibold text-xs text-[#131B14]">
                                {formatRupiah(sp.amount)}
                              </div>
                              <div class="text-[11px] text-[#5F6F62]">
                                {formatDateIndo(sp.payment_date)}
                              </div>
                            </div>
                            <StatusBadge domain="payment_record" status={sp.status} />
                          </button>
                        )}
                      </For>
                    </div>
                  </AdaptiveCard>
                </div>
              </div>
            )}
          </Show>
        </Show>
      </div>

      {/* Verify Modal */}
      <AdaptiveSheetModal
        isOpen={verifyOpen()}
        onClose={() => setVerifyOpen(false)}
        title="Verifikasi Pembayaran"
        size="sm"
      >
        <ModalBody>
          <Text variant="body">
            Pastikan mutasi dana sebesar{' '}
            <strong class="font-mono">{formatRupiah(detailQuery.data?.amount ?? 0)}</strong> sudah
            diterima sebelum memverifikasi.
          </Text>
        </ModalBody>
        <ModalFooter>
          <Button variant="outline" onClick={() => setVerifyOpen(false)}>
            Batal
          </Button>
          <Can permission="billing.payment.verify">
          <Button
            variant="primary"
            loading={verifyMutation.isPending}
            onClick={() => void handleConfirmVerify()}
          >
            Ya, Verifikasi
          </Button>
          </Can>
        </ModalFooter>
      </AdaptiveSheetModal>

      {/* Void Modal */}
      <AdaptiveSheetModal
        isOpen={voidOpen()}
        onClose={() => setVoidOpen(false)}
        title="Batalkan Pembayaran (Void)"
        size="sm"
      >
        <ModalBody class="space-y-3">
          <div class="flex items-start gap-2 p-3 rounded-xl bg-rose-50 text-rose-800 text-xs">
            <ShieldAlert class="w-4 h-4 shrink-0 mt-0.5" />
            <span>Tindakan ini akan membatalkan pencatatan transaksi dan menyesuaikan saldo order.</span>
          </div>
          <Textarea
            label="Alasan Pembatalan *"
            placeholder="Contoh: Mutasi tidak ditemukan / salah nominal..."
            value={voidReason()}
            error={voidError()}
            onInput={(e) => {
              setVoidReason(e.currentTarget.value);
              if (voidError()) setVoidError('');
            }}
          />
        </ModalBody>
        <ModalFooter>
          <Button variant="outline" onClick={() => setVoidOpen(false)}>
            Tutup
          </Button>
          <Can permission="billing.payment.void">
          <Button
            variant="danger"
            loading={voidMutation.isPending}
            onClick={() => void handleConfirmVoid()}
          >
            Batalkan Transaksi
          </Button>
          </Can>
        </ModalFooter>
      </AdaptiveSheetModal>
    </AppShell>
  );
}
