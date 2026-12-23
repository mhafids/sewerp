import { createEffect, createMemo, createSignal, Show } from 'solid-js';
import { useNavigate, useSearchParams } from '@solidjs/router';
import {
  AlertTriangle,
  ArrowLeft,
  CreditCard,
  Trash2,
} from 'lucide-solid';
import {
  createBillingOrderDetailQuery,
  createBillingOrdersQuery,
  createPaymentsQuery,
  createRecordPaymentMutation,
  createUploadPaymentProofMutation,
  type PaymentMethod,
  type PaymentProofPhoto,
  type PaymentScheme,
} from '@/shared/APIs';
import { generateIdempotencyKey } from '@/shared/APIs/client';
import { ProblemDetailsException } from '@/shared/APIs/types';
import {
  AdaptiveCard,
  AppShell,
  Button,
  DatePicker,
  FileCaptureInput,
  Heading,
  RadioGroup,
  RupiahInput,
  SearchableSelect,
  Text,
  TextInput,
  toast,
} from '@/shared/components';
import { formatRupiah } from '@/shared/utils/currency';

export function PaymentCreatePage() {
  const navigate = useNavigate();
  const [searchParams] = useSearchParams<{ order_id?: string }>();

  const [selectedOrderId, setSelectedOrderId] = createSignal(searchParams.order_id ?? '');
  const [scheme, setScheme] = createSignal<PaymentScheme>('pelunasan');
  const [amount, setAmount] = createSignal(0);
  const [method, setMethod] = createSignal<PaymentMethod>('manual_transfer');
  const [paymentDate, setPaymentDate] = createSignal(new Date());
  const [referenceNo, setReferenceNo] = createSignal('');
  const [proofPhotos, setProofPhotos] = createSignal<PaymentProofPhoto[]>([]);
  const [proofError, setProofError] = createSignal('');
  const [idempKey, setIdempKey] = createSignal(generateIdempotencyKey());

  const unpaidOrdersQuery = createBillingOrdersQuery(() => ({
    page: 1,
    per_page: 100,
    payment_status: 'all_unpaid',
  }));

  const selectedOrderDetailQuery = createBillingOrderDetailQuery(() =>
    selectedOrderId() ? selectedOrderId() : undefined
  );

  const recordMutation = createRecordPaymentMutation();
  const uploadMutation = createUploadPaymentProofMutation();

  // Semua payment order ini — dipakai menghitung sisa tagihan dengan rumus
  // yang sama seperti backend (sisa = total − Σ payment non-voided aktif).
  const orderPaymentsQuery = createPaymentsQuery(() =>
    selectedOrderId()
      ? { page: 1, per_page: 100, order_id: selectedOrderId() }
      : undefined
  );

  const activeOrderPayments = createMemo(() => {
    const items = orderPaymentsQuery.data?.data ?? [];
    return items.filter(
      (p) => !p.gateway_status || !['expired', 'cancelled'].includes(p.gateway_status)
    );
  });

  const selectedOrder = createMemo(() => {
    if (selectedOrderDetailQuery.data) return selectedOrderDetailQuery.data;
    return (unpaidOrdersQuery.data?.data ?? []).find((o) => o.id === selectedOrderId()) ?? null;
  });

  const remaining = createMemo(() => {
    const ord = selectedOrder();
    if (!ord) return 0;
    const activeSum = activeOrderPayments().reduce((sum, p) => sum + p.amount, 0);
    return Math.max(0, ord.total_amount - activeSum);
  });

  const dpShortfall = createMemo(() => {
    const ord = selectedOrder();
    if (!ord) return 0;
    return Math.max(0, Math.min(remaining(), ord.dp_target_amount - ord.paid_amount));
  });

  createEffect(() => {
    const ord = selectedOrder();
    if (!ord) return;
    if (scheme() === 'dp' && dpShortfall() > 0) {
      setAmount(dpShortfall());
    } else if (scheme() === 'pelunasan') {
      setAmount(remaining());
    }
  });

  const orderOptions = createMemo(() =>
    (unpaidOrdersQuery.data?.data ?? []).map((o) => ({
      value: o.id,
      label: `#${o.order_number} — ${o.customer_name_snapshot}`,
      sublabel: `Sisa: ${formatRupiah(Math.max(0, o.total_amount - o.paid_amount))}`,
    }))
  );

  const isManualTransfer = () =>
    method() === 'manual_transfer' || method() === 'bank_transfer';

  const handleCaptureProof = async (file: File) => {
    if (proofPhotos().length >= 1) {
      toast.error('Bukti pembayaran maksimal 1 foto.');
      return;
    }
    setProofError('');
    try {
      const uploaded = await uploadMutation.mutateAsync(file);
      setProofPhotos([uploaded]);
    } catch (err) {
      if (err instanceof ProblemDetailsException) toast.fromProblemDetails(err.problem);
      else toast.error('Gagal mengunggah foto bukti pembayaran.');
    }
  };

  const handleSubmit = async (e: Event) => {
    e.preventDefault();
    const ord = selectedOrder();
    if (!ord) {
      toast.error('Silakan pilih pesanan yang akan dibayar terlebih dahulu.');
      return;
    }
    if (amount() <= 0) {
      toast.error('Nominal pembayaran harus lebih besar dari Rp 0.');
      return;
    }
    if (amount() > remaining()) {
      toast.error(`Nominal melebihi sisa tagihan (${formatRupiah(remaining())}).`);
      return;
    }
    if (isManualTransfer() && proofPhotos().length !== 1) {
      setProofError(
        'Bukti transfer wajib diunggah minimal 1 foto (maksimal 1 foto) untuk Manual Transfer.'
      );
      toast.error('Unggah 1 foto bukti transfer terlebih dahulu.');
      return;
    }

    const isoDate = paymentDate().toISOString().split('T')[0];
    const photo = proofPhotos()[0];

    try {
      const created = await recordMutation.mutateAsync({
        input: {
          order_id: ord.id,
          amount: amount(),
          payment_method: method(),
          payment_date: isoDate,
          reference_number: referenceNo().trim() || undefined,
          proof_file_path: photo?.url,
          proof_asset_id: photo?.asset_id,
          proof_photos: proofPhotos(),
        },
        idempotencyKey: idempKey(),
      });
      setIdempKey(generateIdempotencyKey());
      toast.success('Pembayaran berhasil dicatat.');
      navigate(created?.id ? `/payments/${created.id}` : '/payments');
    } catch (err) {
      if (err instanceof ProblemDetailsException) toast.fromProblemDetails(err.problem);
      else toast.error('Gagal mencatat pembayaran.');
    }
  };

  return (
    <AppShell>
      <div class="w-full space-y-5 min-w-0">
        <div class="flex items-center gap-3">
          <Button
            variant="ghost"
            size="sm"
            aria-label="Kembali ke keuangan"
            onClick={() => navigate('/payments')}
            class="px-2.5"
          >
            <ArrowLeft class="w-4 h-4" />
          </Button>
          <div>
            <Heading level={1} class="flex items-center gap-2">
              <CreditCard class="w-6 h-6 text-matcha-600 shrink-0" />
              <span>Bayar Tagihan / Catat Pembayaran</span>
            </Heading>
            <Text variant="caption">
              Catat pembayaran manual (transfer atau tunai). Untuk pembayaran online gunakan
              halaman Pembayaran Order dengan channel Belibayar.
            </Text>
          </div>
        </div>

        <div class="grid grid-cols-1 lg:grid-cols-3 gap-5">
          {/* Form Column */}
          <form onSubmit={(e) => void handleSubmit(e)} class="lg:col-span-2 space-y-5">
            <AdaptiveCard title="1. Pilih Pesanan Belum Lunas">
              <SearchableSelect
                label="Pesanan / Tagihan *"
                value={selectedOrderId()}
                options={orderOptions()}
                placeholder="Pilih pesanan yang akan dibayar..."
                searchPlaceholder="Cari no. order atau nama pelanggan..."
                loading={unpaidOrdersQuery.isPending}
                onChange={(val) => setSelectedOrderId(val)}
              />
            </AdaptiveCard>

            <Show when={selectedOrder()}>
              <AdaptiveCard title="2. Skema & Metode Pembayaran" class="space-y-4">
                <div class="space-y-2">
                  <label class="block text-sm font-medium text-[#435246]">Skema Pembayaran</label>
                  <RadioGroup
                    name="payment_scheme"
                    variant="pill"
                    value={scheme()}
                    onChange={(v) => setScheme(v as PaymentScheme)}
                    options={[
                      ...(dpShortfall() > 0
                        ? [{ value: 'dp', label: `Bayar DP (${formatRupiah(dpShortfall())})` }]
                        : []),
                      { value: 'pelunasan', label: `Lunasi Sisa (${formatRupiah(remaining())})` },
                      { value: 'custom', label: 'Nominal Custom / Cicilan' },
                    ]}
                  />
                </div>

                <RupiahInput
                  label="Nominal Pembayaran *"
                  value={amount()}
                  onValueChange={(val) => {
                    setScheme('custom');
                    setAmount(val);
                  }}
                />

                <div class="space-y-2">
                  <label class="block text-sm font-medium text-[#435246]">Metode Pembayaran *</label>
                  <RadioGroup
                    name="payment_method"
                    variant="pill"
                    value={method()}
                    onChange={(v) => {
                      setMethod(v as PaymentMethod);
                      setProofError('');
                    }}
                    options={[
                      { value: 'manual_transfer', label: 'Manual Transfer (Wajib 1 Foto)' },
                      { value: 'bank_transfer', label: 'Transfer Bank (Wajib 1 Foto)' },
                      { value: 'cash', label: 'Tunai (Cash)' },
                    ]}
                  />
                </div>

                <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
                  <DatePicker
                    label="Tanggal Pembayaran *"
                    value={paymentDate()}
                    onChange={setPaymentDate}
                  />
                  <TextInput
                    label="Nomor Referensi / Catatan"
                    placeholder="Contoh: TRF-BCA-98231"
                    value={referenceNo()}
                    onInput={(e) => setReferenceNo(e.currentTarget.value)}
                  />
                </div>

                <div class="space-y-2">
                  <label class="block text-sm font-medium text-[#435246]">
                    Bukti Pembayaran{' '}
                    {isManualTransfer()
                      ? '* (Wajib: minimal 1 foto, maksimal 1 foto)'
                      : '(Opsional, maksimal 1 foto)'}
                  </label>
                  <Show
                    when={proofPhotos().length === 0}
                    fallback={
                      <div class="p-3 rounded-xl border border-emerald-200 bg-emerald-50/70 flex items-center justify-between gap-3">
                        <div class="flex items-center gap-3 min-w-0">
                          <img
                            src={proofPhotos()[0].url}
                            alt="Preview Bukti"
                            class="w-12 h-12 rounded-lg object-cover border border-emerald-300 shrink-0"
                          />
                          <div class="min-w-0">
                            <div class="text-xs font-semibold text-emerald-900 truncate">
                              {proofPhotos()[0].file_name}
                            </div>
                            <div class="text-[11px] text-emerald-700">1/1 foto terunggah</div>
                          </div>
                        </div>
                        <Button
                          type="button"
                          variant="danger"
                          size="sm"
                          leftIcon={<Trash2 class="w-3.5 h-3.5" />}
                          onClick={() => setProofPhotos([])}
                        >
                          Hapus / Ganti
                        </Button>
                      </div>
                    }
                  >
                    <FileCaptureInput
                      label={
                        uploadMutation.isPending
                          ? 'Mengunggah foto...'
                          : 'Ambil / Unggah Foto Bukti Pembayaran'
                      }
                      onCapture={(file) => void handleCaptureProof(file)}
                    />
                  </Show>
                  <Show when={proofError()}>
                    <p class="text-xs font-medium text-rose-600">{proofError()}</p>
                  </Show>
                </div>

                <div class="flex justify-end gap-2 pt-3 border-t border-matcha-200/70">
                  <Button type="button" variant="outline" onClick={() => navigate('/payments')}>
                    Batal
                  </Button>
                  <Button
                    type="submit"
                    variant="primary"
                    loading={recordMutation.isPending || uploadMutation.isPending}
                  >
                    Simpan Pembayaran
                  </Button>
                </div>
              </AdaptiveCard>
            </Show>
          </form>

          {/* Right Summary Column */}
          <div class="space-y-5">
            <AdaptiveCard title="Ringkasan Saldo Tagihan">
              <Show
                when={selectedOrder()}
                fallback={
                  <Text variant="caption">
                    Pilih pesanan terlebih dahulu untuk melihat rincian tagihan dan sisa kekurangan.
                  </Text>
                }
              >
                {(ord) => (
                  <div class="space-y-2.5 text-sm">
                    <div class="flex justify-between">
                      <span class="text-[#5F6F62]">Pelanggan</span>
                      <strong class="text-right">{ord().customer_name_snapshot}</strong>
                    </div>
                    <div class="flex justify-between">
                      <span class="text-[#5F6F62]">Total Nilai Pesanan</span>
                      <span class="font-mono font-semibold">{formatRupiah(ord().total_amount)}</span>
                    </div>
                    <div class="flex justify-between">
                      <span class="text-[#5F6F62]">Target DP (50%)</span>
                      <span class="font-mono text-amber-700">
                        {formatRupiah(ord().dp_target_amount)}
                      </span>
                    </div>
                    <div class="flex justify-between">
                      <span class="text-[#5F6F62]">Terverifikasi Masuk</span>
                      <span class="font-mono font-semibold text-emerald-700">
                        {formatRupiah(ord().paid_amount)}
                      </span>
                    </div>
                    <Show when={(ord().pending_amount ?? 0) > 0}>
                      <div class="flex justify-between text-xs text-amber-700">
                        <span>Menunggu Verifikasi</span>
                        <span class="font-mono font-semibold">
                          {formatRupiah(ord().pending_amount!)}
                        </span>
                      </div>
                    </Show>
                    <div class="flex justify-between pt-2 border-t border-matcha-200">
                      <span class="font-semibold text-[#131B14]">Sisa Kekurangan</span>
                      <span class="font-mono font-bold text-rose-700">
                        {formatRupiah(remaining())}
                      </span>
                    </div>
                    <div class="flex justify-between text-xs pt-2 border-t border-matcha-200/70">
                      <span class="text-[#5F6F62]">Estimasi Sisa Setelah Bayar</span>
                      <span class="font-mono font-bold text-[#131B14]">
                        {formatRupiah(Math.max(0, remaining() - amount()))}
                      </span>
                    </div>
                  </div>
                )}
              </Show>
            </AdaptiveCard>

            <AdaptiveCard title="Catatan">
              <div class="flex items-start gap-2 text-xs text-[#5F6F62]">
                <AlertTriangle class="w-4 h-4 shrink-0 mt-0.5 text-amber-600" />
                <span>
                  Pembayaran manual berstatus <strong>recorded</strong> sampai diverifikasi. Bukti
                  transfer wajib diunggah untuk metode transfer.
                </span>
              </div>
            </AdaptiveCard>
          </div>
        </div>
      </div>
    </AppShell>
  );
}
