import { createMemo, createSignal, For, Show } from 'solid-js';
import { useNavigate } from '@solidjs/router';
import {
  AlertTriangle,
  ArrowLeft,
  BadgeCheck,
  Banknote,
  CheckCircle2,
  Copy,
  CreditCard,
  ExternalLink,
  Link2,
  QrCode,
  RefreshCw,
  ScanLine,
  Wallet,
  XCircle,
} from 'lucide-solid';
import {
  BILLING_QUERY_KEYS,
  belibayarWithdraw,
  belibayarWithdrawInquiry,
  cancelBelibayarPayment,
  cancelBelibayarPaymentLink,
  createBelibayarPaymentLink,
  createBelibayarStaticQR,
  deactivateBelibayarStaticQR,
  fetchBelibayarPaymentLinks,
  fetchBelibayarStaticQR,
  fetchBelibayarStaticQRDetail,
  fetchBelibayarWithdrawBanks,
  fetchBelibayarWithdrawStatus,
  refreshBelibayarPaymentLink,
  simulateBelibayarPayment,
  simulateBelibayarStaticQR,
  syncBelibayarGateways,
  createBelibayarBalanceQuery,
  createBelibayarChannelsQuery,
  createBelibayarStatusQuery,
  createBelibayarTransactionsQuery,
} from '@/shared/APIs';
import type {
  BelibayarPaymentLink,
  BelibayarStaticQR,
  BelibayarStaticQRDetail,
  BelibayarTransaction,
  PaymentRecord,
  WithdrawBankGroups,
  WithdrawInquiryResult,
  WithdrawResult,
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
  Select,
  ShimmerSkeleton,
  StatusBadge,
  Tab,
  TabList,
  TabPanel,
  Tabs,
  Text,
  TextInput,
  RupiahInput,
  toast,
} from '@/shared/components';
import { formatRupiah } from '@/shared/utils/currency';
import { formatDateTimeIndo } from '@/shared/utils/date';
import { BELIBAYAR_EXPIRY_OPTIONS, BELIBAYAR_LINK_STATUS_LABEL } from '@/shared/APIs/billing/billing.constants';

type TabValue = 'overview' | 'payments' | 'links' | 'static-qr' | 'withdraw' | 'logs';

function errMessage(err: unknown, fallback: string): string {
  if (err instanceof ProblemDetailsException) return err.problem.detail || err.problem.title;
  return fallback;
}

function statusLabel(status: string): string {
  const map: Record<string, string> = {
    pending: 'Menunggu',
    paid: 'Dibayar',
    expired: 'Kedaluwarsa',
    cancelled: 'Dibatalkan',
    approved: 'Disetujui',
    processing: 'Diproses',
    success: 'Berhasil',
    rejected: 'Ditolak',
    active: 'Aktif',
    inactive: 'Nonaktif',
    selected: 'Dipilih',
  };
  return map[status] ?? status;
}

export function BelibayarPage() {
  const navigate = useNavigate();
  const [tab, setTab] = createSignal<TabValue>('overview');

  const statusQuery = createBelibayarStatusQuery();
  const balanceQuery = createBelibayarBalanceQuery();
  const channelsQuery = createBelibayarChannelsQuery();
  const txQuery = createBelibayarTransactionsQuery(() => ({ page: 1, per_page: 50 }));

  const [busy, setBusy] = createSignal(false);

  const status = createMemo(() => statusQuery.data);
  const configured = createMemo(() => Boolean(status()?.configured));

  const handleSync = async () => {
    setBusy(true);
    try {
      const res = await syncBelibayarGateways();
      toast.success(
        `Sinkronisasi selesai: ${res.created} dibuat, ${res.updated} diperbarui (${res.channels} channel).`
      );
      await statusQuery.refetch();
    } catch (err) {
      toast.error(errMessage(err, 'Gagal menyinkronkan channel Belibayar.'));
    } finally {
      setBusy(false);
    }
  };

  return (
    <AppShell>
      <div class="w-full space-y-5 min-w-0">
        <div class="flex flex-wrap items-center justify-between gap-3">
          <div class="flex items-center gap-3 min-w-0">
            <Button
              variant="ghost"
              size="sm"
              aria-label="Kembali ke payment gateway"
              onClick={() => navigate('/payment-gateways')}
              class="px-2.5"
            >
              <ArrowLeft class="w-4 h-4" />
            </Button>
            <div class="min-w-0">
              <Heading level={1} class="flex items-center gap-2">
                <BadgeCheck class="w-6 h-6 text-matcha-600 shrink-0" />
                <span>Belibayar Direct API</span>
              </Heading>
              <Text variant="caption">
                Operasional pembayaran, payment link, QRIS statis, penarikan saldo, dan log
                transaksi Belibayar.
              </Text>
            </div>
          </div>
          <div class="flex flex-wrap items-center gap-2">
            <Show when={status()}>
              <StatusBadge
                domain="gateway_env"
                status={status()!.live ? 'production' : 'sandbox'}
              />
              <StatusBadge
                domain="payment_gateway"
                status={status()!.configured ? 'active' : 'inactive'}
              />
            </Show>
            <Button
              variant="outline"
              size="sm"
              leftIcon={<RefreshCw class={`w-3.5 h-3.5 ${busy() ? 'animate-spin' : ''}`} />}
              loading={busy()}
              onClick={() => void handleSync()}
            >
              Sinkron Channel
            </Button>
          </div>
        </div>

        <Show
          when={!statusQuery.isPending}
          fallback={<ShimmerSkeleton variant="card" count={2} />}
        >
          <Show
            when={configured()}
            fallback={
              <div class="p-4 rounded-2xl border border-amber-300 bg-amber-50 text-sm text-amber-900 flex items-start gap-3">
                <AlertTriangle class="w-5 h-5 text-amber-600 shrink-0 mt-0.5" />
                <div class="space-y-1">
                  <div class="font-bold">Kredensial Belibayar belum dikonfigurasi</div>
                  <p class="text-xs">
                    Isi <code>BELIBAYAR_API_KEY</code>, <code>BELIBAYAR_SECRET_KEY</code>, dan{' '}
                    <code>BELIBAYAR_WEBHOOK_SECRET</code> pada environment backend. Pastikan juga IP
                    server terdaftar di whitelist dashboard Belibayar.
                  </p>
                </div>
              </div>
            }
          >
            <div class="p-3 rounded-xl bg-slate-50 border border-slate-200 text-xs text-slate-700 flex flex-wrap items-center justify-between gap-2">
              <span>
                Mode <strong>{status()!.environment}</strong> • Base URL{' '}
                <code class="font-mono">{status()!.base_url}</code>
              </span>
              <span>
                Webhook secret:{' '}
                <strong>{status()!.webhook_configured ? 'terkonfigurasi' : 'belum diisi'}</strong>
              </span>
            </div>
          </Show>
        </Show>

        <Tabs value={tab()} onChange={(v) => setTab(v as TabValue)} variant="pill">
          <TabList>
            <Tab value="overview" icon={<BadgeCheck class="w-3.5 h-3.5" />}>
              Ringkasan
            </Tab>
            <Tab value="payments" icon={<CreditCard class="w-3.5 h-3.5" />}>
              Pembayaran
            </Tab>
            <Tab value="links" icon={<Link2 class="w-3.5 h-3.5" />}>
              Payment Link
            </Tab>
            <Tab value="static-qr" icon={<QrCode class="w-3.5 h-3.5" />}>
              QRIS Statis
            </Tab>
            <Tab value="withdraw" icon={<Wallet class="w-3.5 h-3.5" />}>
              Penarikan
            </Tab>
            <Tab value="logs" icon={<ScanLine class="w-3.5 h-3.5" />}>
              Log Transaksi
            </Tab>
          </TabList>

          <TabPanel value="overview">
            <OverviewTab
              status={status()}
              balance={balanceQuery.data}
              balanceLoading={balanceQuery.isPending}
              balanceError={balanceQuery.error}
              onRetryBalance={() => void balanceQuery.refetch()}
              channels={channelsQuery.data}
              channelsLoading={channelsQuery.isPending}
              channelsError={channelsQuery.error}
              onRetryChannels={() => void channelsQuery.refetch()}
              onOpenPayments={() => setTab('payments')}
              onOpenWithdraw={() => setTab('withdraw')}
            />
          </TabPanel>

          <TabPanel value="payments">
            <PaymentsTab
              items={txQuery.data?.data ?? []}
              loading={txQuery.isPending}
              error={txQuery.error}
              onRetry={() => void txQuery.refetch()}
              sandbox={Boolean(status()?.sandbox)}
              onChanged={() => void txQuery.refetch()}
            />
          </TabPanel>

          <TabPanel value="links">
            <LinksTab
              channels={channelsQuery.data ?? []}
              sandbox={Boolean(status()?.sandbox)}
            />
          </TabPanel>

          <TabPanel value="static-qr">
            <StaticQRTab sandbox={Boolean(status()?.sandbox)} />
          </TabPanel>

          <TabPanel value="withdraw">
            <WithdrawTab
              sandbox={Boolean(status()?.sandbox)}
              live={Boolean(status()?.live)}
              balance={balanceQuery.data}
              onRefresh={() => {
                void balanceQuery.refetch();
                void txQuery.refetch();
              }}
            />
          </TabPanel>

          <TabPanel value="logs">
            <LogsTab
              items={txQuery.data?.data ?? []}
              loading={txQuery.isPending}
              error={txQuery.error}
              onRetry={() => void txQuery.refetch()}
            />
          </TabPanel>
        </Tabs>
      </div>
    </AppShell>
  );
}

// ---- Overview ---------------------------------------------------------------

function OverviewTab(props: {
  status?: { configured: boolean; environment: string; base_url: string; webhook_configured: boolean };
  balance?: { available: number; pending: number; hold: number; currency: string };
  balanceLoading: boolean;
  balanceError: unknown;
  onRetryBalance: () => void;
  channels?: Array<{ code: string; name: string; method: string; logo_url?: string }>;
  channelsLoading: boolean;
  channelsError: unknown;
  onRetryChannels: () => void;
  onOpenPayments: () => void;
  onOpenWithdraw: () => void;
}) {
  return (
    <div class="space-y-5">
      <div class="grid grid-cols-1 md:grid-cols-3 gap-4">
        <AdaptiveCard title="Saldo Tersedia">
          <Show when={!props.balanceLoading} fallback={<ShimmerSkeleton variant="text" count={2} />}>
            <Show
              when={props.balance}
              fallback={
                <div class="text-xs text-rose-600">
                  Gagal memuat saldo. {errMessage(props.balanceError, '')}
                  <Button variant="ghost" size="sm" onClick={props.onRetryBalance}>
                    Coba lagi
                  </Button>
                </div>
              }
            >
              {(b) => (
                <div class="space-y-2">
                  <div class="text-2xl font-mono font-bold text-emerald-700">
                    {formatRupiah(b().available)}
                  </div>
                  <div class="text-xs text-[#5F6F62]">
                    Pending {formatRupiah(b().pending)} • Hold {formatRupiah(b().hold)}
                  </div>
                  <Button variant="outline" size="sm" onClick={props.onOpenWithdraw}>
                    Tarik Saldo
                  </Button>
                </div>
              )}
            </Show>
          </Show>
        </AdaptiveCard>

        <AdaptiveCard title="Channel Tersedia">
          <Show
            when={!props.channelsLoading}
            fallback={<ShimmerSkeleton variant="text" count={3} />}
          >
            <Show
              when={props.channels && props.channels.length > 0}
              fallback={
                <div class="text-xs text-[#5F6F62]">
                  {props.channelsError
                    ? errMessage(props.channelsError, 'Channel belum tersedia.')
                    : 'Belum ada channel dari API.'}
                  <Button variant="ghost" size="sm" onClick={props.onRetryChannels}>
                    Coba lagi
                  </Button>
                </div>
              }
            >
              <div class="text-2xl font-bold text-[#131B14]">{props.channels!.length}</div>
              <div class="text-xs text-[#5F6F62]">channel pembayaran aktif</div>
            </Show>
          </Show>
        </AdaptiveCard>

        <AdaptiveCard title="Aksi Cepat">
          <div class="flex flex-col gap-2">
            <Button variant="outline" size="sm" onClick={props.onOpenPayments}>
              Lihat Pembayaran
            </Button>
            <Button variant="outline" size="sm" onClick={props.onOpenWithdraw}>
              Penarikan Saldo
            </Button>
          </div>
        </AdaptiveCard>
      </div>

      <AdaptiveCard title="Daftar Channel Pembayaran">
        <Show
          when={props.channels && props.channels.length > 0}
          fallback={<Text variant="caption">Channel belum dimuat.</Text>}
        >
          <div class="grid grid-cols-2 sm:grid-cols-3 lg:grid-cols-4 gap-2">
            <For each={props.channels}>
              {(ch) => (
                <div class="p-3 rounded-xl border border-matcha-200 bg-white">
                  <div class="font-semibold text-sm text-[#131B14]">{ch.name || ch.code}</div>
                  <div class="text-xs text-[#5F6F62] uppercase">{ch.code}</div>
                  <div class="text-[11px] text-[#5F6F62]">{ch.method}</div>
                </div>
              )}
            </For>
          </div>
        </Show>
      </AdaptiveCard>
    </div>
  );
}

// ---- Payments ---------------------------------------------------------------

function PaymentsTab(props: {
  items: BelibayarTransaction[];
  loading: boolean;
  error: unknown;
  onRetry: () => void;
  sandbox: boolean;
  onChanged: () => void;
}) {
  const [busyId, setBusyId] = createSignal<string | null>(null);
  const payments = createMemo(() =>
    props.items.filter((t) => t.kind === 'payment' || t.kind === 'payment_link')
  );

  const run = async (id: string, fn: () => Promise<unknown>, success: string, fallback: string) => {
    setBusyId(id);
    try {
      await fn();
      toast.success(success);
      props.onChanged();
    } catch (err) {
      toast.error(errMessage(err, fallback));
    } finally {
      setBusyId(null);
    }
  };

  return (
    <AdaptiveCard
      title="Pembayaran Belibayar"
      header={
        <div class="flex items-center justify-between w-full">
          <span class="font-semibold text-sm text-[#131B14]">Pembayaran Terbaru</span>
          <Button variant="ghost" size="sm" onClick={props.onRetry}>
            Muat Ulang
          </Button>
        </div>
      }
    >
      <Show when={!props.loading} fallback={<ShimmerSkeleton variant="text" count={4} />}>
        <Show
          when={payments().length > 0}
          fallback={
            <EmptyState
              icon={<CreditCard class="w-6 h-6" />}
              title="Belum Ada Pembayaran"
              description="Pembayaran Belibayar dibuat dari halaman Pembayaran Order."
            />
          }
        >
          <div class="space-y-2">
            <For each={payments()}>
              {(t) => (
                <div class="p-3 rounded-xl border border-matcha-200 bg-white flex flex-wrap items-center justify-between gap-3">
                  <div class="min-w-0">
                    <div class="flex items-center gap-2 flex-wrap">
                      <span class="font-mono font-bold text-sm">{formatRupiah(t.amount)}</span>
                      <span class="text-xs text-[#5F6F62]">
                        {t.payment_method} / {t.payment_channel}
                      </span>
                      <span class="text-[11px] px-2 py-0.5 rounded-full bg-slate-100 text-slate-700">
                        {statusLabel(t.status)}
                      </span>
                    </div>
                    <div class="text-[11px] text-[#5F6F62] font-mono truncate">
                      {t.reference} • {formatDateTimeIndo(t.created_at)}
                    </div>
                  </div>
                  <div class="flex items-center gap-2">
                    <Show when={props.sandbox && t.status === 'pending'}>
                      <Button
                        size="sm"
                        variant="outline"
                        loading={busyId() === t.id}
                        onClick={() =>
                          void run(
                            t.id,
                            () => simulateBelibayarPayment(t.id, 'success'),
                            'Simulasi pembayaran sukses dikirim.',
                            'Gagal simulasi pembayaran.'
                          )
                        }
                      >
                        Simulasi Sukses
                      </Button>
                    </Show>
                    <Show when={t.status === 'pending'}>
                      <Button
                        size="sm"
                        variant="danger"
                        loading={busyId() === t.id}
                        onClick={() =>
                          void run(
                            t.id,
                            () => cancelBelibayarPayment(t.id, 'Dibatalkan dari halaman Belibayar'),
                            'Pembayaran dibatalkan.',
                            'Gagal membatalkan pembayaran.'
                          )
                        }
                      >
                        Batalkan
                      </Button>
                    </Show>
                  </div>
                </div>
              )}
            </For>
          </div>
        </Show>
      </Show>
    </AdaptiveCard>
  );
}

// ---- Payment Links ----------------------------------------------------------

function LinksTab(props: {
  channels: Array<{ code: string; name: string }>;
  sandbox: boolean;
}) {
  const [links, setLinks] = createSignal<BelibayarPaymentLink[]>([]);
  const [loading, setLoading] = createSignal(false);
  const [busyId, setBusyId] = createSignal<string | null>(null);
  const [createOpen, setCreateOpen] = createSignal(false);
  const [amount, setAmount] = createSignal(50000);
  const [description, setDescription] = createSignal('');
  const [expiry, setExpiry] = createSignal(1440);
  const [channelsAllowed, setChannelsAllowed] = createSignal<string[]>([]);

  const load = async () => {
    setLoading(true);
    try {
      const res = await fetchBelibayarPaymentLinks({ page: 1, per_page: 50 });
      setLinks(res.data);
    } catch (err) {
      toast.error(errMessage(err, 'Gagal memuat payment link.'));
    } finally {
      setLoading(false);
    }
  };

  void load();

  const toggleChannel = (code: string) => {
    setChannelsAllowed((prev) =>
      prev.includes(code) ? prev.filter((c) => c !== code) : [...prev, code]
    );
  };

  const handleCreate = async () => {
    if (amount() < 5000) {
      toast.error('Nominal minimal Rp 5.000.');
      return;
    }
    try {
      await createBelibayarPaymentLink({
        amount: amount(),
        description: description().trim() || undefined,
        expiry_minutes: expiry(),
        channels_allowed: channelsAllowed().length > 0 ? channelsAllowed() : undefined,
      });
      toast.success('Payment link berhasil dibuat.');
      setCreateOpen(false);
      setDescription('');
      setChannelsAllowed([]);
      await load();
    } catch (err) {
      toast.error(errMessage(err, 'Gagal membuat payment link.'));
    }
  };

  const handleRefresh = async (link: BelibayarPaymentLink) => {
    setBusyId(link.id);
    try {
      await refreshBelibayarPaymentLink(link.id);
      await load();
    } catch (err) {
      toast.error(errMessage(err, 'Gagal memuat status payment link.'));
    } finally {
      setBusyId(null);
    }
  };

  const handleCancel = async (link: BelibayarPaymentLink) => {
    setBusyId(link.id);
    try {
      await cancelBelibayarPaymentLink(link.id, 'Dibatalkan dari halaman Belibayar');
      toast.success('Payment link dibatalkan.');
      await load();
    } catch (err) {
      toast.error(errMessage(err, 'Gagal membatalkan payment link.'));
    } finally {
      setBusyId(null);
    }
  };

  const copy = async (text: string) => {
    try {
      await navigator.clipboard.writeText(text);
      toast.success('Link disalin.');
    } catch {
      toast.error('Gagal menyalin link.');
    }
  };

  return (
    <div class="space-y-4">
      <div class="flex justify-end">
        <Button variant="primary" onClick={() => setCreateOpen(true)}>
          Buat Payment Link
        </Button>
      </div>

      <AdaptiveCard title="Daftar Payment Link">
        <Show when={!loading()} fallback={<ShimmerSkeleton variant="text" count={4} />}>
          <Show
            when={links().length > 0}
            fallback={
              <EmptyState
                icon={<Link2 class="w-6 h-6" />}
                title="Belum Ada Payment Link"
                description="Buat payment link untuk mengirim tagihan via Belibayar."
              />
            }
          >
            <div class="space-y-2">
              <For each={links()}>
                {(link) => (
                  <div class="p-3 rounded-xl border border-matcha-200 bg-white space-y-2">
                    <div class="flex flex-wrap items-center justify-between gap-2">
                      <div class="min-w-0">
                        <div class="flex items-center gap-2 flex-wrap">
                          <span class="font-mono font-bold text-sm">{formatRupiah(link.amount)}</span>
                          <span class="text-[11px] px-2 py-0.5 rounded-full bg-slate-100 text-slate-700">
                            {BELIBAYAR_LINK_STATUS_LABEL[link.status] ?? link.status}
                          </span>
                        </div>
                        <div class="text-[11px] text-[#5F6F62] font-mono break-all">
                          {link.reference} • {link.payment_link_url}
                        </div>
                      </div>
                      <div class="flex flex-wrap items-center gap-2">
                        <Button
                          size="sm"
                          variant="outline"
                          leftIcon={<Copy class="w-3.5 h-3.5" />}
                          onClick={() => void copy(link.payment_link_url)}
                        >
                          Salin
                        </Button>
                        <a href={link.payment_link_url} target="_blank" rel="noopener noreferrer">
                          <Button size="sm" variant="outline" leftIcon={<ExternalLink class="w-3.5 h-3.5" />}>
                            Buka
                          </Button>
                        </a>
                        <Button
                          size="sm"
                          variant="ghost"
                          loading={busyId() === link.id}
                          leftIcon={<RefreshCw class="w-3.5 h-3.5" />}
                          onClick={() => void handleRefresh(link)}
                        >
                          Cek Status
                        </Button>
                        <Show when={link.status === 'active' || link.status === 'selected'}>
                          <Button
                            size="sm"
                            variant="danger"
                            loading={busyId() === link.id}
                            onClick={() => void handleCancel(link)}
                          >
                            Batalkan
                          </Button>
                        </Show>
                      </div>
                    </div>
                    <Show when={(link.customer_fee ?? 0) > 0}>
                      <div class="text-[11px] text-amber-700">
                        Biaya diteruskan ke customer: {formatRupiah(link.customer_fee)}
                      </div>
                    </Show>
                  </div>
                )}
              </For>
            </div>
          </Show>
        </Show>
      </AdaptiveCard>

      <AdaptiveSheetModal
        isOpen={createOpen()}
        onClose={() => setCreateOpen(false)}
        title="Buat Payment Link"
        size="md"
      >
        <ModalBody class="p-0 space-y-4">
          <RupiahInput label="Nominal *" value={amount()} onValueChange={setAmount} />
          <TextInput
            label="Deskripsi"
            value={description()}
            onInput={(e) => setDescription(e.currentTarget.value)}
            placeholder="Contoh: Pembayaran pesanan #INV-001"
          />
          <div>
            <label class="block text-sm font-medium text-[#435246] mb-1">Masa Berlaku</label>
            <Select
              value={String(expiry())}
              onChange={(e) => setExpiry(Number(e.currentTarget.value))}
              options={BELIBAYAR_EXPIRY_OPTIONS.map((o) => ({
                value: String(o.value),
                label: o.label,
              }))}
            />
          </div>
          <div>
            <div class="text-sm font-medium text-[#435246] mb-1">
              Channel Diizinkan (kosong = semua)
            </div>
            <div class="flex flex-wrap gap-2">
              <For each={props.channels}>
                {(ch) => (
                  <button
                    type="button"
                    onClick={() => toggleChannel(ch.code)}
                    class={`px-2.5 py-1 rounded-full text-xs border ${
                      channelsAllowed().includes(ch.code)
                        ? 'bg-matcha-600 text-white border-matcha-600'
                        : 'bg-white text-[#435246] border-matcha-200'
                    }`}
                  >
                    {ch.name || ch.code}
                  </button>
                )}
              </For>
            </div>
            <Show when={channelsAllowed().length === 1}>
              <div class="mt-2 text-[11px] text-amber-700">
                Link single-channel: biaya channel akan diteruskan ke customer.
              </div>
            </Show>
          </div>
        </ModalBody>
        <ModalFooter class="px-0 pb-0 pt-3 mt-4">
          <Button variant="ghost" onClick={() => setCreateOpen(false)}>
            Batal
          </Button>
          <Button variant="primary" onClick={() => void handleCreate()}>
            Buat Link
          </Button>
        </ModalFooter>
      </AdaptiveSheetModal>
    </div>
  );
}

// ---- Static QRIS ------------------------------------------------------------

function StaticQRTab(props: { sandbox: boolean }) {
  const [items, setItems] = createSignal<BelibayarStaticQR[]>([]);
  const [loading, setLoading] = createSignal(false);
  const [createOpen, setCreateOpen] = createSignal(false);
  const [label, setLabel] = createSignal('');
  const [detail, setDetail] = createSignal<BelibayarStaticQRDetail | null>(null);
  const [detailOpen, setDetailOpen] = createSignal(false);
  const [busyId, setBusyId] = createSignal<string | null>(null);
  const [simAmount, setSimAmount] = createSignal(10000);

  const load = async () => {
    setLoading(true);
    try {
      const res = await fetchBelibayarStaticQR({ page: 1, per_page: 50 });
      setItems(res.data);
    } catch (err) {
      toast.error(errMessage(err, 'Gagal memuat QRIS statis.'));
    } finally {
      setLoading(false);
    }
  };

  void load();

  const handleCreate = async () => {
    if (!label().trim()) {
      toast.error('Label wajib diisi.');
      return;
    }
    try {
      await createBelibayarStaticQR({ label: label().trim() });
      toast.success('QRIS statis berhasil dibuat.');
      setCreateOpen(false);
      setLabel('');
      await load();
    } catch (err) {
      toast.error(errMessage(err, 'Gagal membuat QRIS statis.'));
    }
  };

  const openDetail = async (qr: BelibayarStaticQR) => {
    setBusyId(qr.id);
    try {
      const d = await fetchBelibayarStaticQRDetail(qr.id);
      setDetail(d);
      setDetailOpen(true);
    } catch (err) {
      toast.error(errMessage(err, 'Gagal memuat detail QRIS.'));
    } finally {
      setBusyId(null);
    }
  };

  const handleDeactivate = async (qr: BelibayarStaticQR) => {
    setBusyId(qr.id);
    try {
      await deactivateBelibayarStaticQR(qr.id);
      toast.success('QRIS statis dinonaktifkan.');
      await load();
    } catch (err) {
      toast.error(errMessage(err, 'Gagal menonaktifkan QRIS.'));
    } finally {
      setBusyId(null);
    }
  };

  const handleSimulate = async (qr: BelibayarStaticQR) => {
    setBusyId(qr.id);
    try {
      await simulateBelibayarStaticQR(qr.id, simAmount());
      toast.success('Simulasi pembayaran QRIS dikirim.');
      if (detailOpen()) {
        setDetail(await fetchBelibayarStaticQRDetail(qr.id));
      }
    } catch (err) {
      toast.error(errMessage(err, 'Gagal simulasi QRIS.'));
    } finally {
      setBusyId(null);
    }
  };

  return (
    <div class="space-y-4">
      <div class="flex justify-end">
        <Button variant="primary" onClick={() => setCreateOpen(true)}>
          Buat QRIS Statis
        </Button>
      </div>

      <AdaptiveCard title="Daftar QRIS Statis">
        <Show when={!loading()} fallback={<ShimmerSkeleton variant="text" count={4} />}>
          <Show
            when={items().length > 0}
            fallback={
              <EmptyState
                icon={<QrCode class="w-6 h-6" />}
                title="Belum Ada QRIS Statis"
                description="Buat QRIS statis untuk pembayaran langsung di toko."
              />
            }
          >
            <div class="space-y-2">
              <For each={items()}>
                {(qr) => (
                  <div class="p-3 rounded-xl border border-matcha-200 bg-white flex flex-wrap items-center justify-between gap-2">
                    <div class="min-w-0">
                      <div class="font-semibold text-sm">{qr.label || qr.reference}</div>
                      <div class="text-[11px] text-[#5F6F62] font-mono break-all">
                        {qr.reference} • {qr.status}
                      </div>
                    </div>
                    <div class="flex flex-wrap items-center gap-2">
                      <Button
                        size="sm"
                        variant="outline"
                        loading={busyId() === qr.id}
                        onClick={() => void openDetail(qr)}
                      >
                        Detail
                      </Button>
                      <Show when={qr.status !== 'inactive'}>
                        <Button
                          size="sm"
                          variant="danger"
                          loading={busyId() === qr.id}
                          onClick={() => void handleDeactivate(qr)}
                        >
                          Nonaktifkan
                        </Button>
                      </Show>
                    </div>
                  </div>
                )}
              </For>
            </div>
          </Show>
        </Show>
      </AdaptiveCard>

      <AdaptiveSheetModal
        isOpen={createOpen()}
        onClose={() => setCreateOpen(false)}
        title="Buat QRIS Statis"
        size="sm"
      >
        <ModalBody class="p-0 space-y-3">
          <TextInput
            label="Label *"
            value={label()}
            onInput={(e) => setLabel(e.currentTarget.value)}
            placeholder="Contoh: QRIS Toko Utama"
          />
        </ModalBody>
        <ModalFooter class="px-0 pb-0 pt-3 mt-4">
          <Button variant="ghost" onClick={() => setCreateOpen(false)}>
            Batal
          </Button>
          <Button variant="primary" onClick={() => void handleCreate()}>
            Buat
          </Button>
        </ModalFooter>
      </AdaptiveSheetModal>

      <AdaptiveSheetModal
        isOpen={detailOpen()}
        onClose={() => setDetailOpen(false)}
        title="Detail QRIS Statis"
        size="md"
      >
        <ModalBody class="p-0 space-y-4">
          <Show when={detail()}>
            {(d) => (
              <div class="space-y-3 text-sm">
                <div class="grid grid-cols-2 gap-3">
                  <div>
                    <Text variant="caption">Label</Text>
                    <div class="font-semibold">{d().label || '-'}</div>
                  </div>
                  <div>
                    <Text variant="caption">Status</Text>
                    <div class="font-semibold">{statusLabel(d().status)}</div>
                  </div>
                  <div class="col-span-2">
                    <Text variant="caption">Reference</Text>
                    <MonoCode code={d().reference} />
                  </div>
                </div>
                <Show when={d().qr_content}>
                  <div class="p-3 rounded-xl bg-white border border-matcha-200 flex justify-center">
                    <QrPreview value={d().qr_content} />
                  </div>
                </Show>
                <Show when={props.sandbox}>
                  <div class="p-3 rounded-xl bg-amber-50 border border-amber-200 space-y-2">
                    <div class="text-xs font-semibold text-amber-800">Simulasi Pembayaran (Sandbox)</div>
                    <RupiahInput value={simAmount()} onValueChange={setSimAmount} />
                    <Button size="sm" variant="outline" onClick={() => void handleSimulate(d())}>
                      Kirim Simulasi
                    </Button>
                  </div>
                </Show>
                <div>
                  <Text variant="caption">Pembayaran Masuk</Text>
                  <Show
                    when={(d().payments ?? []).length > 0}
                    fallback={<div class="text-xs text-[#5F6F62]">Belum ada pembayaran.</div>}
                  >
                    <div class="space-y-1 mt-1">
                      <For each={d().payments}>
                        {(p) => (
                          <div class="flex items-center justify-between text-xs p-2 rounded-lg bg-slate-50">
                            <span class="font-mono">{formatRupiah(p.amount)}</span>
                            <span>{p.status}</span>
                          </div>
                        )}
                      </For>
                    </div>
                  </Show>
                </div>
              </div>
            )}
          </Show>
        </ModalBody>
        <ModalFooter class="px-0 pb-0 pt-3 mt-4">
          <Button variant="outline" onClick={() => setDetailOpen(false)}>
            Tutup
          </Button>
        </ModalFooter>
      </AdaptiveSheetModal>
    </div>
  );
}

function QrPreview(props: { value: string }) {
  // Render QR content as text fallback; the print QrCodeSvg component is used
  // elsewhere and expects a value, so keep this lightweight.
  return (
    <div class="text-center space-y-2">
      <div class="text-xs text-[#5F6F62]">Konten QR</div>
      <div class="font-mono text-[11px] break-all bg-slate-50 p-2 rounded-lg max-h-32 overflow-auto">
        {props.value}
      </div>
    </div>
  );
}

// ---- Withdraw ---------------------------------------------------------------

function WithdrawTab(props: {
  sandbox: boolean;
  live: boolean;
  balance?: { available: number };
  onRefresh: () => void;
}) {
  let banksPromise: Promise<WithdrawBankGroups> | null = null;
  const [banks, setBanks] = createSignal<WithdrawBankGroups>({ banks: [], ewallets: [] });
  const [destination, setDestination] = createSignal<'bank' | 'ewallet'>('bank');
  const [bankCode, setBankCode] = createSignal('');
  const [accountNo, setAccountNo] = createSignal('');
  const [amount, setAmount] = createSignal(0);
  const [inquiry, setInquiry] = createSignal<WithdrawInquiryResult | null>(null);
  const [withdrawResult, setWithdrawResult] = createSignal<WithdrawResult | null>(null);
  const [busy, setBusy] = createSignal(false);

  void (async () => {
    try {
      banksPromise ??= fetchBelibayarWithdrawBanks();
      const res = await banksPromise;
      setBanks(res);
    } catch (err) {
      toast.error(errMessage(err, 'Gagal memuat daftar bank.'));
    }
  })();

  const bankOptions = createMemo(() =>
    (destination() === 'bank' ? banks().banks : banks().ewallets).map((b) => ({
      value: b.code,
      label: `${b.name} (${b.code})`,
    }))
  );

  const handleInquiry = async () => {
    if (!bankCode()) {
      toast.error('Pilih bank/e-wallet tujuan.');
      return;
    }
    if (!accountNo().trim()) {
      toast.error('Nomor rekening wajib diisi.');
      return;
    }
    if (amount() <= 0) {
      toast.error('Nominal penarikan wajib diisi.');
      return;
    }
    setBusy(true);
    try {
      const res = await belibayarWithdrawInquiry({
        destination_type: destination(),
        bank_code: bankCode(),
        account_no: accountNo().trim(),
        amount: amount(),
      });
      setInquiry(res);
      toast.success(`Rekening valid: ${res.account_name}`);
    } catch (err) {
      toast.error(errMessage(err, 'Gagal melakukan inquiry penarikan.'));
    } finally {
      setBusy(false);
    }
  };

  const handleWithdraw = async () => {
    const inq = inquiry();
    if (!inq) return;
    setBusy(true);
    try {
      const res = await belibayarWithdraw({
        amount: inq.amount,
        inquiry_id: inq.inquiry_id,
        account_name: inq.account_name,
        remark: 'Penarikan dari SewERP',
      });
      setWithdrawResult(res);
      toast.success('Permintaan penarikan berhasil dikirim.');
      props.onRefresh();
    } catch (err) {
      toast.error(errMessage(err, 'Gagal mengirim penarikan.'));
    } finally {
      setBusy(false);
    }
  };

  const handleCheckStatus = async () => {
    const res = withdrawResult();
    if (!res) return;
    setBusy(true);
    try {
      setWithdrawResult(await fetchBelibayarWithdrawStatus(res.reference));
    } catch (err) {
      toast.error(errMessage(err, 'Gagal memeriksa status penarikan.'));
    } finally {
      setBusy(false);
    }
  };

  if (props.sandbox) {
    return (
      <AdaptiveCard title="Penarikan Saldo">
        <div class="p-4 rounded-xl bg-amber-50 border border-amber-200 text-sm text-amber-900 flex items-start gap-2">
          <AlertTriangle class="w-5 h-5 shrink-0 mt-0.5" />
          <span>
            Penarikan hanya tersedia pada mode <strong>live</strong>. Lingkungan sandbox tidak
            mendukung inquiry maupun penarikan dana.
          </span>
        </div>
      </AdaptiveCard>
    );
  }

  return (
    <div class="grid grid-cols-1 lg:grid-cols-2 gap-5">
      <AdaptiveCard title="Saldo & Inquiry Rekening">
        <div class="space-y-4">
          <div class="p-3 rounded-xl bg-emerald-50 border border-emerald-200">
            <Text variant="caption">Saldo Tersedia</Text>
            <div class="text-xl font-mono font-bold text-emerald-700">
              {formatRupiah(props.balance?.available ?? 0)}
            </div>
          </div>
          <Select
            label="Jenis Tujuan"
            value={destination()}
            onChange={(e) => {
              setDestination(e.currentTarget.value as 'bank' | 'ewallet');
              setBankCode('');
              setInquiry(null);
            }}
            options={[
              { value: 'bank', label: 'Bank' },
              { value: 'ewallet', label: 'E-Wallet' },
            ]}
          />
          <Select
            label="Bank / E-Wallet Tujuan"
            value={bankCode()}
            onChange={(e) => {
              setBankCode(e.currentTarget.value);
              setInquiry(null);
            }}
            options={bankOptions()}
          />
          <TextInput
            label="Nomor Rekening / Akun"
            value={accountNo()}
            onInput={(e) => {
              setAccountNo(e.currentTarget.value);
              setInquiry(null);
            }}
          />
          <RupiahInput label="Nominal Penarikan" value={amount()} onValueChange={setAmount} />
          <Button variant="primary" loading={busy()} onClick={() => void handleInquiry()}>
            Cek Rekening (Inquiry)
          </Button>
          <Show when={inquiry()}>
            {(inq) => (
              <div class="p-3 rounded-xl bg-slate-50 border border-slate-200 text-xs space-y-1">
                <div>
                  Nama Penerima: <strong>{inq().account_name}</strong>
                </div>
                <div>Nominal: {formatRupiah(inq().amount)}</div>
                <div>
                  Inquiry ID: <span class="font-mono">{inq().inquiry_id}</span>
                </div>
                <div class="text-[11px] text-[#5F6F62]">
                  Inquiry berlaku 24 jam dan hanya dapat dipakai sekali.
                </div>
              </div>
            )}
          </Show>
        </div>
      </AdaptiveCard>

      <AdaptiveCard title="Kirim Penarikan">
        <Show
          when={inquiry()}
          fallback={
            <Text variant="caption">
              Lakukan inquiry rekening terlebih dahulu sebelum mengirim penarikan.
            </Text>
          }
        >
          <div class="space-y-4">
            <Button variant="primary" loading={busy()} onClick={() => void handleWithdraw()}>
              Kirim Penarikan
            </Button>
            <Show when={withdrawResult()}>
              {(res) => (
                <div class="p-3 rounded-xl bg-white border border-matcha-200 text-xs space-y-1">
                  <div class="flex items-center justify-between">
                    <span>Status</span>
                    <strong>{statusLabel(res().status)}</strong>
                  </div>
                  <div class="flex items-center justify-between">
                    <span>Nominal</span>
                    <span class="font-mono">{formatRupiah(res().amount)}</span>
                  </div>
                  <div class="flex items-center justify-between">
                    <span>Net Diterima</span>
                    <span class="font-mono">{formatRupiah(res().net_received)}</span>
                  </div>
                  <div class="flex items-center justify-between">
                    <span>Reference</span>
                    <span class="font-mono">{res().reference}</span>
                  </div>
                  <Button size="sm" variant="outline" loading={busy()} onClick={() => void handleCheckStatus()}>
                    Cek Status
                  </Button>
                </div>
              )}
            </Show>
          </div>
        </Show>
      </AdaptiveCard>
    </div>
  );
}

// ---- Logs -------------------------------------------------------------------

function LogsTab(props: {
  items: BelibayarTransaction[];
  loading: boolean;
  error: unknown;
  onRetry: () => void;
}) {
  return (
    <AdaptiveCard
      title="Log Transaksi"
      header={
        <div class="flex items-center justify-between w-full">
          <span class="font-semibold text-sm text-[#131B14]">Seluruh Transaksi Belibayar</span>
          <Button variant="ghost" size="sm" onClick={props.onRetry}>
            Muat Ulang
          </Button>
        </div>
      }
    >
      <Show when={!props.loading} fallback={<ShimmerSkeleton variant="text" count={6} />}>
        <Show
          when={props.items.length > 0}
          fallback={
            <EmptyState
              icon={<ScanLine class="w-6 h-6" />}
              title="Belum Ada Log"
              description="Log transaksi akan muncul setelah ada aktivitas Belibayar."
            />
          }
        >
          <div class="overflow-x-auto">
            <table class="w-full text-xs">
              <thead class="text-left text-[#5F6F62] border-b border-matcha-200">
                <tr>
                  <th class="py-2 pr-3">Waktu</th>
                  <th class="py-2 pr-3">Jenis</th>
                  <th class="py-2 pr-3">Referensi</th>
                  <th class="py-2 pr-3">Channel</th>
                  <th class="py-2 pr-3 text-right">Nominal</th>
                  <th class="py-2 pr-3 text-right">Fee</th>
                  <th class="py-2">Status</th>
                </tr>
              </thead>
              <tbody>
                <For each={props.items}>
                  {(t) => (
                    <tr class="border-b border-matcha-100">
                      <td class="py-2 pr-3 whitespace-nowrap">{formatDateTimeIndo(t.created_at)}</td>
                      <td class="py-2 pr-3">{t.kind}</td>
                      <td class="py-2 pr-3 font-mono break-all">{t.reference}</td>
                      <td class="py-2 pr-3">{t.payment_channel || t.payment_method || '-'}</td>
                      <td class="py-2 pr-3 text-right font-mono">{formatRupiah(t.amount)}</td>
                      <td class="py-2 pr-3 text-right font-mono">{formatRupiah(t.provider_fee ?? 0)}</td>
                      <td class="py-2">{statusLabel(t.status)}</td>
                    </tr>
                  )}
                </For>
              </tbody>
            </table>
          </div>
        </Show>
      </Show>
    </AdaptiveCard>
  );
}
