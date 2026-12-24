import { createSignal, For, Show } from 'solid-js';
import { useNavigate, useParams } from '@solidjs/router';
import { AlertTriangle, ArrowLeft, BadgeCheck, CheckCircle2, CreditCard, Pencil, Plus, Trash2 } from 'lucide-solid';
import {
  calculateGatewayFee,
  createPaymentGatewayDetailQuery,
  createGatewayAccountsQuery,
  createCreateGatewayAccountMutation,
  createUpdateGatewayAccountMutation,
  createDeleteGatewayAccountMutation,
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
  const accountsQuery = createGatewayAccountsQuery(() => params.id);
  const createAccountMutation = createCreateGatewayAccountMutation(() => params.id);
  const updateAccountMutation = createUpdateGatewayAccountMutation(() => params.id);
  const deleteAccountMutation = createDeleteGatewayAccountMutation(() => params.id);
  const statusMutation = createUpdatePaymentGatewayStatusMutation();
  const feeMutation = createUpdatePaymentGatewayFeeMutation();
  const [pendingToggle, setPendingToggle] = createSignal(false);

  const [editingAccountId, setEditingAccountId] = createSignal('');
  const [accountNumber, setAccountNumber] = createSignal('');
  const [accountHolder, setAccountHolder] = createSignal('');
  const [accountPrimary, setAccountPrimary] = createSignal(false);
  const [accountActive, setAccountActive] = createSignal(true);
  const [savingAccount, setSavingAccount] = createSignal(false);

  const resetAccountForm = () => {
    setEditingAccountId('');
    setAccountNumber('');
    setAccountHolder('');
    setAccountPrimary(false);
    setAccountActive(true);
  };

  const saveAccount = async () => {
    if (!accountNumber().trim() || !accountHolder().trim()) {
      toast.error('Nomor rekening dan atas nama wajib diisi.');
      return;
    }
    setSavingAccount(true);
    try {
      const input = {
        account_number: accountNumber().trim(),
        account_holder: accountHolder().trim(),
        is_primary: accountPrimary(),
        is_active: accountActive(),
      };
      if (editingAccountId()) {
        await updateAccountMutation.mutateAsync({ accountId: editingAccountId(), input });
        toast.success('Rekening berhasil diperbarui.');
      } else {
        await createAccountMutation.mutateAsync(input);
        toast.success('Rekening berhasil ditambahkan.');
      }
      resetAccountForm();
    } catch (err: any) {
      toast.error(err?.problem?.detail || 'Gagal menyimpan rekening.');
    } finally {
      setSavingAccount(false);
    }
  };

  const editAccount = (acc: {
    id: string;
    account_number: string;
    account_holder: string;
    is_primary: boolean;
    is_active: boolean;
  }) => {
    setEditingAccountId(acc.id);
    setAccountNumber(acc.account_number);
    setAccountHolder(acc.account_holder);
    setAccountPrimary(acc.is_primary);
    setAccountActive(acc.is_active);
  };

  const toggleAccountPrimary = async (acc: {
    id: string;
    account_number: string;
    account_holder: string;
    is_active: boolean;
  }) => {
    if (!acc.is_active) {
      toast.error('Aktifkan rekening dulu sebelum dijadikan utama.');
      return;
    }
    try {
      await updateAccountMutation.mutateAsync({
        accountId: acc.id,
        input: {
          account_number: acc.account_number,
          account_holder: acc.account_holder,
          is_primary: true,
          is_active: acc.is_active,
        },
      });
      toast.success('Rekening utama diperbarui.');
    } catch (err: any) {
      toast.error(err?.problem?.detail || 'Gagal mengubah rekening utama.');
    }
  };

  const toggleAccountActive = async (acc: {
    id: string;
    account_number: string;
    account_holder: string;
    is_primary: boolean;
    is_active: boolean;
  }) => {
    try {
      await updateAccountMutation.mutateAsync({
        accountId: acc.id,
        input: {
          account_number: acc.account_number,
          account_holder: acc.account_holder,
          is_primary: acc.is_primary,
          is_active: !acc.is_active,
        },
      });
      toast.success(acc.is_active ? 'Rekening dinonaktifkan.' : 'Rekening diaktifkan.');
    } catch (err: any) {
      toast.error(err?.problem?.detail || 'Gagal mengubah status rekening.');
    }
  };

  const removeAccount = async (id: string) => {
    if (!window.confirm('Hapus rekening ini?')) return;
    try {
      await deleteAccountMutation.mutateAsync(id);
      if (editingAccountId() === id) resetAccountForm();
      toast.success('Rekening dihapus.');
    } catch (err: any) {
      toast.error(err?.problem?.detail || 'Gagal menghapus rekening.');
    }
  };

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
      toast.success('Biaya pembayaran berhasil diperbarui.');
      setFeeOpen(false);
    } catch {
      toast.error('Gagal memperbarui biaya layanan.');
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
      toast.error('Gagal memperbarui status pembayaran online.');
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
            aria-label="Kembali ke daftar pembayaran online"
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
                  Atur Biaya
                </Button>
                <Button
                  variant={gw().status === 'active' ? 'outline' : 'primary'}
                  size="md"
                  loading={pendingToggle()}
                  onClick={() => void handleToggleStatus(gw().status, gw().name)}
                >
                  {gw().status === 'active' ? 'Nonaktifkan Layanan' : 'Aktifkan Layanan'}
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
                title="Pembayaran Online Tidak Ditemukan"
                description="Data layanan tidak tersedia atau sudah dihapus."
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
                        Penyedia: {gw().provider} &bull; Diperbarui {formatDateTimeIndo(gw().updated_at)}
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
                          <div class="font-bold">Mode Uji Aktif</div>
                          <p class="text-xs mt-0.5 text-amber-800">
                            Saat ini masih memakai mode uji (kunci
                            berawalan <code>byr_test_</code>). Isi kunci akses aktif dan minta penyedia mendaftarkan
                            IP server sebelum dipakai.
                          </p>
                        </div>
                      </div>
                    }
                  >
                    <div class="p-4 rounded-2xl border border-emerald-300 bg-emerald-50/90 flex items-start gap-3 text-sm text-emerald-900">
                      <CheckCircle2 class="w-5 h-5 text-emerald-600 shrink-0 mt-0.5" />
                      <div>
                        <div class="font-bold">Siap Dipakai</div>
                        <p class="text-xs mt-0.5 text-emerald-800">
                          Sudah siap dipakai untuk pembayaran.
                        </p>
                      </div>
                    </div>
                  </Show>

                  {/* Info & Fee Grid */}
                  <div class="grid grid-cols-1 lg:grid-cols-2 gap-5">
                    <AdaptiveCard title="Informasi Layanan Pembayaran">
                      <div class="grid grid-cols-2 gap-4 text-sm">
                        <div>
                          <Text variant="caption">Nama Layanan</Text>
                          <div class="mt-1 font-semibold text-[#131B14]">{gw().name}</div>
                        </div>
                        <div>
                          <Text variant="caption">Penyedia</Text>
                          <div class="mt-1 font-semibold text-[#131B14]">{gw().provider}</div>
                        </div>
                        <div>
                          <Text variant="caption">Metode</Text>
                          <div class="mt-1">
                            <StatusBadge domain="gateway_channel" status={gw().channel_type} />
                          </div>
                        </div>
                        <div>
                          <Text variant="caption">Lama Pencairan</Text>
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

                    <AdaptiveCard title="Rincian Biaya Transaksi">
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
                              <Text variant="caption">Yang Menanggung Biaya</Text>
                              <div class="mt-1 font-semibold text-[#131B14]">
                                {gw().fee_bearer === 'customer' ? 'Pelanggan' : 'Toko'}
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
                              <span>Biaya Pembayaran:</span>
                              <span class="text-amber-700 font-bold">{formatRupiah(sim().fee)}</span>
                            </div>
                            <div class="flex justify-between font-mono">
                              <span>Dana Diterima (Bersih):</span>
                              <span class="text-emerald-700 font-bold">
                                {formatRupiah(sim().netAmount)}
                              </span>
                            </div>
                          </div>
                        </div>
                      </Show>
                    </AdaptiveCard>
                  </div>

                  <Show
                    when={
                      gw().provider.toLowerCase() === 'manual transfer' &&
                      gw().channel_type === 'bank_transfer'
                    }
                  >
                    <AdaptiveCard title="Rekening Pembayaran">
                      <div class="space-y-4">
                        <p class="text-xs text-[#5F6F62]">
                          Bisa banyak rekening, tetapi hanya satu yang menjadi rekening utama di seluruh transfer manual.
                        </p>
                        <Show
                          when={(accountsQuery.data ?? []).length > 0}
                          fallback={<p class="text-sm text-[#5F6F62]">Belum ada rekening.</p>}
                        >
                          <div class="space-y-2">
                            <For each={accountsQuery.data ?? []}>
                              {(acc) => (
                                <div class="rounded-xl border border-matcha-200 p-3 space-y-2">
                                  <div class="flex flex-wrap items-start justify-between gap-2">
                                    <div>
                                      <div class="flex items-center gap-2">
                                        <span class="font-mono font-bold text-[#131B14]">{acc.account_number}</span>
                                        <Show when={acc.is_primary}>
                                          <span class="text-[10px] font-semibold text-matcha-700 bg-matcha-100 rounded-full px-2 py-0.5">
                                            Utama
                                          </span>
                                        </Show>
                                        <Show when={!acc.is_active}>
                                          <span class="text-[10px] font-semibold text-slate-500 bg-slate-100 rounded-full px-2 py-0.5">
                                            Nonaktif
                                          </span>
                                        </Show>
                                      </div>
                                      <div class="text-xs text-[#435246] mt-0.5">a.n. {acc.account_holder}</div>
                                    </div>
                                    <div class="flex flex-wrap gap-1.5">
                                      <Show when={!acc.is_primary}>
                                        <Button size="sm" variant="outline" onClick={() => void toggleAccountPrimary(acc)}>
                                          Jadikan Utama
                                        </Button>
                                      </Show>
                                      <Button size="sm" variant="ghost" onClick={() => editAccount(acc)}>
                                        Ubah
                                      </Button>
                                      <Button size="sm" variant="ghost" onClick={() => void toggleAccountActive(acc)}>
                                        {acc.is_active ? 'Nonaktifkan' : 'Aktifkan'}
                                      </Button>
                                      <Button
                                        size="sm"
                                        variant="ghost"
                                        class="text-rose-600"
                                        onClick={() => void removeAccount(acc.id)}
                                      >
                                        <Trash2 class="w-4 h-4" />
                                      </Button>
                                    </div>
                                  </div>
                                </div>
                              )}
                            </For>
                          </div>
                        </Show>

                        <div class="rounded-xl border border-slate-200 p-3 space-y-3">
                          <div class="text-sm font-semibold text-[#131B14]">
                            {editingAccountId() ? 'Ubah Rekening' : 'Tambah Rekening'}
                          </div>
                          <div class="grid grid-cols-1 md:grid-cols-2 gap-3">
                            <TextInput
                              label="Nomor Rekening"
                              value={accountNumber()}
                              onInput={(e) => setAccountNumber(e.currentTarget.value)}
                              placeholder="123-456-7890"
                            />
                            <TextInput
                              label="Atas Nama"
                              value={accountHolder()}
                              onInput={(e) => setAccountHolder(e.currentTarget.value)}
                              placeholder="Nama pemilik rekening"
                            />
                          </div>
                          <div class="flex flex-wrap items-center gap-4 text-sm">
                            <label class="inline-flex items-center gap-2">
                              <input
                                type="checkbox"
                                checked={accountActive()}
                                onChange={(e) => setAccountActive(e.currentTarget.checked)}
                              />
                              Aktif
                            </label>
                            <label class="inline-flex items-center gap-2">
                              <input
                                type="checkbox"
                                checked={accountPrimary()}
                                disabled={!accountActive()}
                                onChange={(e) => setAccountPrimary(e.currentTarget.checked)}
                              />
                              Rekening Utama
                            </label>
                          </div>
                          <div class="flex flex-wrap justify-end gap-2">
                            <Show when={editingAccountId()}>
                              <Button size="sm" variant="ghost" onClick={resetAccountForm}>Batal</Button>
                            </Show>
                            <Button
                              size="sm"
                              variant="primary"
                              loading={savingAccount()}
                              leftIcon={<Plus class="w-3.5 h-3.5" />}
                              onClick={() => void saveAccount()}
                            >
                              {editingAccountId() ? 'Simpan Perubahan' : 'Tambah Rekening'}
                            </Button>
                          </div>
                        </div>
                      </div>
                    </AdaptiveCard>
                  </Show>
                </div>
              );
            }}
          </Show>
        </Show>
      </div>

      <AdaptiveSheetModal
        isOpen={feeOpen()}
        onClose={() => setFeeOpen(false)}
        title="Atur Biaya Layanan"
        size="sm"
      >
        <ModalBody class="p-0 space-y-4">
          <Select
            label="Tipe Biaya"
            value={feeType()}
            onChange={(e) => setFeeType(e.currentTarget.value as PaymentGatewayFeeType)}
            options={[
              { value: 'none', label: 'Gratis' },
              { value: 'flat', label: 'Biaya Tetap' },
              { value: 'percentage', label: 'Persentase (%)' },
              { value: 'mixed', label: 'Campuran (% + Tetap)' },
            ]}
          />
          <Show when={feeType() === 'flat' || feeType() === 'mixed'}>
            <RupiahInput label="Nominal Tetap (Rp)" value={feeFlat()} onValueChange={setFeeFlat} />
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
            label="Yang Menanggung Biaya"
            value={feeBearer()}
            onChange={(e) => setFeeBearer(e.currentTarget.value as PaymentGatewayFeeBearer)}
            options={[
              { value: 'customer', label: 'Pelanggan (ditambahkan ke total)' },
              { value: 'merchant', label: 'Toko' },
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
            Simpan Biaya
          </Button>
        </ModalFooter>
      </AdaptiveSheetModal>
    </AppShell>
  );
}
