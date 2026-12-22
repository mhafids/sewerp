import { createSignal, Show } from 'solid-js';
import { useNavigate, useParams } from '@solidjs/router';
import { AlertTriangle, ArrowLeft, BadgeCheck, CheckCircle2, CreditCard, Pencil } from 'lucide-solid';
import {
  calculateGatewayFee,
  createPaymentGatewayDetailQuery,
  createUpdatePaymentGatewayFeeMutation,
  createUpdatePaymentGatewayStatusMutation,
  formatGatewayFeeLabel,
  type PaymentGatewayFeeBearer,
  type PaymentGatewayFeeType,
  type PaymentGatewayStatus,
} from '@/shared/APIs';
import {
  AdaptiveCard,
  AdaptiveSheetModal,
  AppShell,
  Button,
  EmptyState,
  Heading,
  ModalBody,
  ModalFooter,
  RupiahInput,
  Select,
  ShimmerSkeleton,
  StatusBadge,
  Text,
  TextInput,
  toast,
} from '@/shared/components';
import { formatRupiah } from '@/shared/utils/currency';
import { formatDateTimeIndo } from '@/shared/utils/date';

export function PaymentGatewayDetailPage() {
  const params = useParams<{ id: string }>();
  const navigate = useNavigate();

  const detailQuery = createPaymentGatewayDetailQuery(() => params.id);
  const statusMutation = createUpdatePaymentGatewayStatusMutation();
  const feeMutation = createUpdatePaymentGatewayFeeMutation();
  const [pendingToggle, setPendingToggle] = createSignal(false);

  const [feeOpen, setFeeOpen] = createSignal(false);
  const [feeType, setFeeType] = createSignal<PaymentGatewayFeeType>('none');
  const [feeFlat, setFeeFlat] = createSignal(0);
  const [feePercent, setFeePercent] = createSignal(0);
  const [feeBearer, setFeeBearer] = createSignal<PaymentGatewayFeeBearer>('customer');

  const openFeeModal = () => {
    const gw = detailQuery.data;
    if (!gw) return;
    setFeeType(gw.fee_type);
    setFeeFlat(gw.fee_flat ?? 0);
    setFeePercent(gw.fee_percent ?? 0);
    setFeeBearer(gw.fee_bearer ?? 'customer');
    setFeeOpen(true);
  };

  const handleSaveFee = async () => {
    try {
      await feeMutation.mutateAsync({
        id: params.id,
        input: {
          fee_type: feeType(),
          fee_flat: feeType() === 'flat' || feeType() === 'mixed' ? feeFlat() : undefined,
          fee_percent:
            feeType() === 'percentage' || feeType() === 'mixed' ? feePercent() : undefined,
          fee_bearer: feeBearer(),
        },
      });
      toast.success('Biaya gateway berhasil diperbarui.');
      setFeeOpen(false);
    } catch {
      toast.error('Gagal memperbarui biaya gateway.');
    }
  };

  const handleToggleStatus = async (currentStatus: PaymentGatewayStatus, name: string) => {
    const nextStatus: PaymentGatewayStatus = currentStatus === 'active' ? 'inactive' : 'active';
    setPendingToggle(true);
    try {
      await statusMutation.mutateAsync({ id: params.id, input: { status: nextStatus } });
      toast.success(
        nextStatus === 'active'
          ? `Payment gateway "${name}" diaktifkan.`
          : `Payment gateway "${name}" dinonaktifkan.`
      );
    } catch {
      toast.error('Gagal memperbarui status payment gateway.');
    } finally {
      setPendingToggle(false);
    }
  };

  return (
    <AppShell>
      <div class="w-full space-y-5 min-w-0">
        <div class="flex flex-wrap items-center justify-between gap-3">
          <Button
            variant="outline"
            size="sm"
            iconOnlyOnMobile
            aria-label="Kembali ke daftar payment gateway"
            leftIcon={<ArrowLeft class="w-4 h-4" />}
            onClick={() => navigate('/payment-gateways')}
          >
            Kembali
          </Button>

          <Show when={detailQuery.data}>
            {(gw) => (
              <div class="flex flex-wrap items-center gap-2">
                <Button
                  variant="outline"
                  size="md"
                  leftIcon={<BadgeCheck class="w-4 h-4" />}
                  onClick={() => navigate('/payment-gateways/belibayar')}
                >
                  Kelola Belibayar
                </Button>
                <Button
                  variant="outline"
                  size="md"
                  leftIcon={<Pencil class="w-4 h-4" />}
                  onClick={openFeeModal}
                >
                  Atur Fee
                </Button>
                <Button
                  variant={gw().status === 'active' ? 'outline' : 'primary'}
                  size="md"
                  loading={pendingToggle()}
                  onClick={() => void handleToggleStatus(gw().status, gw().name)}
                >
                  {gw().status === 'active' ? 'Nonaktifkan Gateway' : 'Aktifkan Gateway'}
                </Button>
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
                icon={<CreditCard class="w-6 h-6" />}
                title="Payment Gateway Tidak Ditemukan"
                description="Data payment gateway tidak tersedia atau telah dihapus."
                actionLabel="Kembali ke Daftar"
                onAction={() => navigate('/payment-gateways')}
              />
            }
          >
            {(gw) => {
              const isProdReady = () => gw().is_prod_ready && gw().environment === 'production';
              const sim = () => calculateGatewayFee(50000, gw());

              return (
                <div class="space-y-5">
                  {/* Identity */}
                  <div class="flex items-center gap-4 min-w-0">
                    <div class="w-14 h-14 rounded-2xl bg-matcha-100 text-matcha-700 font-bold text-lg flex items-center justify-center shrink-0 ring-1 ring-matcha-200">
                      <Show when={gw().logo_url} fallback={gw().name.slice(0, 2).toUpperCase()}>
                        <img
                          src={gw().logo_url}
                          alt={`Logo ${gw().name}`}
                          class="w-full h-full object-contain rounded-2xl p-1.5 bg-white"
                        />
                      </Show>
                    </div>
                    <div class="min-w-0">
                      <Heading level={1} class="flex items-center gap-2 flex-wrap">
                        <span>{gw().name}</span>
                        <StatusBadge domain="gateway_channel" status={gw().channel_type} />
                        <StatusBadge
                          domain="gateway_env"
                          status={isProdReady() ? 'production' : 'sandbox'}
                        />
                        <StatusBadge domain="payment_gateway" status={gw().status} />
                      </Heading>
                      <Text variant="caption" class="mt-0.5">
                        Provider: {gw().provider} &bull; Diperbarui {formatDateTimeIndo(gw().updated_at)}
                      </Text>
                    </div>
                  </div>

                  {/* Sandbox vs Production Notice */}
                  <Show
                    when={isProdReady()}
                    fallback={
                      <div class="p-4 rounded-2xl border border-amber-300 bg-amber-50/90 flex items-start gap-3 text-sm text-amber-900">
                        <AlertTriangle class="w-5 h-5 text-amber-600 shrink-0 mt-0.5" />
                        <div>
                          <div class="font-bold">Mode Sandbox Aktif</div>
                          <p class="text-xs mt-0.5 text-amber-800">
                            Kredensial Belibayar saat ini mengarah ke lingkungan sandbox (API key
                            berawalan <code>byr_test_</code>). Ganti kredensial produksi dan daftarkan
                            IP server di whitelist sebelum go-live.
                          </p>
                        </div>
                      </div>
                    }
                  >
                    <div class="p-4 rounded-2xl border border-emerald-300 bg-emerald-50/90 flex items-start gap-3 text-sm text-emerald-900">
                      <CheckCircle2 class="w-5 h-5 text-emerald-600 shrink-0 mt-0.5" />
                      <div>
                        <div class="font-bold">Production Ready</div>
                        <p class="text-xs mt-0.5 text-emerald-800">
                          Gateway telah terkonfigurasi menggunakan API Production.
                        </p>
                      </div>
                    </div>
                  </Show>

                  {/* Info & Fee Grid */}
                  <div class="grid grid-cols-1 lg:grid-cols-2 gap-5">
                    <AdaptiveCard title="Informasi Payment Gateway">
                      <div class="grid grid-cols-2 gap-4 text-sm">
                        <div>
                          <Text variant="caption">Nama Gateway</Text>
                          <div class="mt-1 font-semibold text-[#131B14]">{gw().name}</div>
                        </div>
                        <div>
                          <Text variant="caption">Provider</Text>
                          <div class="mt-1 font-semibold text-[#131B14]">{gw().provider}</div>
                        </div>
                        <div>
                          <Text variant="caption">Tipe Kanal</Text>
                          <div class="mt-1">
                            <StatusBadge domain="gateway_channel" status={gw().channel_type} />
                          </div>
                        </div>
                        <div>
                          <Text variant="caption">Settlement SLA</Text>
                          <div class="mt-1 font-medium text-[#131B14]">
                            {gw().settlement_sla || '-'}
                          </div>
                        </div>
                        <div>
                          <Text variant="caption">Status Aktif</Text>
                          <div class="mt-1 flex items-center gap-2">
                            <StatusBadge domain="payment_gateway" status={gw().status} />
                          </div>
                        </div>
                        <div>
                          <Text variant="caption">Terakhir Diperbarui</Text>
                          <div class="mt-1 text-xs text-[#435246]">
                            {formatDateTimeIndo(gw().updated_at)}
                          </div>
                        </div>
                      </div>
                      <Show when={gw().description}>
                        <div class="mt-4 pt-3 border-t border-matcha-200/70">
                          <Text variant="caption">Deskripsi</Text>
                          <p class="mt-1 text-sm text-[#435246]">{gw().description}</p>
                        </div>
                      </Show>
                    </AdaptiveCard>

                    <AdaptiveCard title="Rincian Biaya Transaksi (Fee)">
                      <Show
                        when={gw().fee_type !== 'none' && ((gw().fee_flat ?? 0) > 0 || (gw().fee_percent ?? 0) > 0)}
                        fallback={
                          <div class="p-4 rounded-xl bg-emerald-50 border border-emerald-200 text-sm text-emerald-900 font-medium">
                            Tanpa Biaya Admin (Gratis / Rp 0)
                          </div>
                        }
                      >
                        <div class="space-y-4 text-sm">
                          <div class="grid grid-cols-2 gap-4">
                            <div>
                              <Text variant="caption">Struktur Biaya</Text>
                              <div class="mt-1 font-mono font-bold text-[#131B14]">
                                {formatGatewayFeeLabel(gw())}
                              </div>
                            </div>
                            <div>
                              <Text variant="caption">Penanggung Biaya</Text>
                              <div class="mt-1 font-semibold text-[#131B14]">
                                {gw().fee_bearer === 'customer' ? 'Pelanggan' : 'Toko (Merchant)'}
                              </div>
                            </div>
                            <Show when={gw().min_amount !== undefined}>
                              <div>
                                <Text variant="caption">Minimum Transaksi</Text>
                                <div class="mt-1 font-mono text-[#131B14]">
                                  {formatRupiah(gw().min_amount!)}
                                </div>
                              </div>
                            </Show>
                            <Show when={gw().max_amount !== undefined}>
                              <div>
                                <Text variant="caption">Maksimum Transaksi</Text>
                                <div class="mt-1 font-mono text-[#131B14]">
                                  {formatRupiah(gw().max_amount!)}
                                </div>
                              </div>
                            </Show>
                          </div>

                          <div class="p-3.5 rounded-xl bg-matcha-50/70 border border-matcha-200 text-xs space-y-1">
                            <div class="font-semibold text-[#131B14]">
                              Simulasi Transaksi Rp 50.000:
                            </div>
                            <div class="flex justify-between font-mono">
                              <span>Biaya Gateway (Fee):</span>
                              <span class="text-amber-700 font-bold">{formatRupiah(sim().fee)}</span>
                            </div>
                            <div class="flex justify-between font-mono">
                              <span>Dana Bersih Diterima (Net):</span>
                              <span class="text-emerald-700 font-bold">
                                {formatRupiah(sim().netAmount)}
                              </span>
                            </div>
                          </div>
                        </div>
                      </Show>
                    </AdaptiveCard>
                  </div>
                </div>
              );
            }}
          </Show>
        </Show>
      </div>

      <AdaptiveSheetModal
        isOpen={feeOpen()}
        onClose={() => setFeeOpen(false)}
        title="Atur Biaya Gateway"
        size="sm"
      >
        <ModalBody class="p-0 space-y-4">
          <Select
            label="Tipe Biaya"
            value={feeType()}
            onChange={(e) => setFeeType(e.currentTarget.value as PaymentGatewayFeeType)}
            options={[
              { value: 'none', label: 'Gratis / Tanpa Fee' },
              { value: 'flat', label: 'Biaya Flat' },
              { value: 'percentage', label: 'Persentase (%)' },
              { value: 'mixed', label: 'Campuran (% + Flat)' },
            ]}
          />
          <Show when={feeType() === 'flat' || feeType() === 'mixed'}>
            <RupiahInput label="Nominal Flat (Rp)" value={feeFlat()} onValueChange={setFeeFlat} />
          </Show>
          <Show when={feeType() === 'percentage' || feeType() === 'mixed'}>
            <TextInput
              label="Persentase (%)"
              type="number"
              value={String(feePercent())}
              onInput={(e) => setFeePercent(Number(e.currentTarget.value) || 0)}
            />
          </Show>
          <Select
            label="Penanggung Biaya"
            value={feeBearer()}
            onChange={(e) => setFeeBearer(e.currentTarget.value as PaymentGatewayFeeBearer)}
            options={[
              { value: 'customer', label: 'Customer (ditambahkan ke total bayar)' },
              { value: 'merchant', label: 'Merchant (toko)' },
            ]}
          />
          <div class="p-3 rounded-xl bg-slate-50 border border-slate-200 text-[11px] text-slate-700">
            Biaya disimpan sebagai snapshot per transaksi. Biaya aktual dari provider dicatat
            terpisah pada ledger Belibayar.
          </div>
        </ModalBody>
        <ModalFooter class="px-0 pb-0 pt-3 mt-4">
          <Button variant="ghost" onClick={() => setFeeOpen(false)}>
            Batal
          </Button>
          <Button variant="primary" loading={feeMutation.isPending} onClick={() => void handleSaveFee()}>
            Simpan Fee
          </Button>
        </ModalFooter>
      </AdaptiveSheetModal>
    </AppShell>
  );
}
