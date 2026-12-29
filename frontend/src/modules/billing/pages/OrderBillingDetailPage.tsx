import { createMemo, For, Show } from 'solid-js';
import { useNavigate, useParams } from '@solidjs/router';
import { ArrowLeft, CreditCard, ExternalLink, Printer, Receipt, RefreshCw, Wallet } from 'lucide-solid';
import { createOrderDetailQuery, createPaymentsQuery, type PaymentRecord } from '@/shared/APIs';
import {
  AdaptiveCard,
  AppShell,
  Button,
  DataTable,
  EmptyState,
  Heading,
  ShimmerSkeleton,
  StatusBadge,
  Text,
  type ColumnDef,
} from '@/shared/components';
import { formatRupiah } from '@/shared/utils/currency';
import { formatDateIndo, formatDateTimeIndo } from '@/shared/utils/date';

const METHOD_LABELS: Record<string, string> = {
  manual_transfer: 'Transfer Manual',
  bank_transfer: 'Transfer Bank',
  cash: 'Tunai',
  qris: 'QRIS',
};

export function OrderBillingDetailPage() {
  const params = useParams<{ id: string }>();
  const navigate = useNavigate();

  const orderQuery = createOrderDetailQuery(() => params.id);
  const paymentsQuery = createPaymentsQuery(() => (params.id ? { order_id: params.id, per_page: 50 } : undefined));

  const remaining = createMemo(() => {
    const o = orderQuery.data;
    if (!o) return 0;
    return Math.max(0, o.grand_total - o.paid_amount);
  });

  const paymentStatus = createMemo<'paid' | 'partial' | 'unpaid'>(() => {
    const o = orderQuery.data;
    if (!o) return 'unpaid';
    if (o.paid_amount >= o.grand_total && o.grand_total > 0) return 'paid';
    if (o.paid_amount > 0) return 'partial';
    return 'unpaid';
  });

  const isPaid = createMemo(() => paymentStatus() === 'paid' || remaining() <= 0);

  const logColumns: ColumnDef<PaymentRecord>[] = [
    {
      key: 'payment_date',
      header: 'Tanggal & Waktu',
      cell: (row) => (
        <div>
          <div class="text-sm font-medium text-[#131B14]">{formatDateIndo(row.payment_date)}</div>
          <div class="text-xs text-[#5F6F62]">{formatDateTimeIndo(row.created_at)}</div>
        </div>
      ),
    },
    {
      key: 'payment_method',
      header: 'Metode / Channel',
      cell: (row) => (
        <div>
          <div class="text-sm font-semibold text-[#131B14]">
            {METHOD_LABELS[row.payment_method] ?? row.payment_method}
          </div>
          <Show when={row.gateway_name}>
            <div class="text-xs text-[#5F6F62]">{row.gateway_name}</div>
          </Show>
        </div>
      ),
    },
    {
      key: 'amount',
      header: 'Nominal',
      numeric: true,
      cell: (row) => (
        <div class="text-right font-mono tabular-nums">
          <div class="font-bold text-emerald-700">{formatRupiah(row.amount)}</div>
          <Show when={(row.gateway_fee ?? 0) > 0}>
            <div class="text-xs text-[#5F6F62]">Fee: {formatRupiah(row.gateway_fee!)}</div>
          </Show>
        </div>
      ),
    },
    {
      key: 'status',
      header: 'Status',
      cell: (row) => <StatusBadge domain="payment_record" status={row.status} />,
    },
    {
      key: 'actions',
      header: 'Detail Transaksi',
      align: 'right',
      cell: (row) => (
        <div class="inline-flex justify-end" onClick={(e) => e.stopPropagation()}>
          <Button variant="outline" size="sm" onClick={() => navigate(`/payments/${row.id}`)}>
            Detail Log
          </Button>
        </div>
      ),
    },
  ];

  return (
    <AppShell>
      <div class="w-full space-y-5 min-w-0">
        <div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-3">
          <div class="flex items-center gap-3 min-w-0">
            <Button
              variant="ghost"
              size="sm"
              iconOnlyOnMobile
              aria-label="Kembali ke daftar pembayaran"
              leftIcon={<ArrowLeft class="w-4 h-4" />}
              onClick={() => navigate('/payments')}
            >
              Kembali
            </Button>
            <div class="min-w-0">
              <Heading level={1} class="flex items-center gap-2 truncate">
                <Wallet class="w-6 h-6 text-matcha-600 shrink-0" />
                <span>Tagihan Order #{orderQuery.data?.code || params.id.slice(0, 8)}</span>
              </Heading>
              <Text variant="caption" class="mt-0.5 truncate">
                {orderQuery.data?.customer_name || 'Memuat data pelanggan...'}
              </Text>
            </div>
          </div>

          <Show when={orderQuery.data}>
            {(order) => (
              <div class="flex flex-wrap items-center gap-2">
                <Button
                  variant="outline"
                  size="sm"
                  iconOnlyOnMobile
                  aria-label={`Lihat order ${order().code || order().id}`}
                  leftIcon={<ExternalLink class="w-3.5 h-3.5" />}
                  onClick={() => navigate(`/orders/${order().id}`)}
                >
                  Lihat Pesanan
                </Button>
                <Button
                  variant="outline"
                  size="sm"
                  iconOnlyOnMobile
                  aria-label={`Cetak invoice ${order().code || order().id}`}
                  leftIcon={<Printer class="w-3.5 h-3.5" />}
                  onClick={() => window.open(`/orders/${order().id}/print/invoice`, '_blank')}
                >
                  Invoice
                </Button>
                <Show when={!isPaid()}>
                  <Button
                    variant="primary"
                    size="sm"
                    leftIcon={<CreditCard class="w-3.5 h-3.5" />}
                    onClick={() => navigate(`/orders/${order().id}/payment`)}
                  >
                    {order().paid_amount === 0 ? 'Bayar Sekarang' : 'Lunasi Sisa'}
                  </Button>
                </Show>
              </div>
            )}
          </Show>
        </div>

        <Show
          when={!orderQuery.isPending}
          fallback={
            <div class="grid grid-cols-1 sm:grid-cols-4 gap-4">
              <For each={[1, 2, 3, 4]}>{() => <ShimmerSkeleton class="h-24 rounded-2xl" />}</For>
            </div>
          }
        >
          <Show
            when={orderQuery.data}
            fallback={
              <EmptyState
                title="Pesanan Tidak Ditemukan"
                description="Data tagihan pesanan tidak tersedia atau sudah dihapus."
                actionLabel="Kembali ke Keuangan"
                onAction={() => navigate('/payments')}
              />
            }
          >
            {(order) => (
              <>
                <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
                  <AdaptiveCard>
                    <Text variant="caption">Total Tagihan</Text>
                    <div class="text-xl font-bold font-mono text-[#131B14] mt-1">
                      {formatRupiah(order().grand_total)}
                    </div>
                    <div class="mt-2 flex items-center gap-2">
                      <StatusBadge domain="order" status={order().status} />
                    </div>
                  </AdaptiveCard>

                  <AdaptiveCard>
                    <Text variant="caption">Sudah Dibayar</Text>
                    <div class="text-xl font-bold font-mono text-emerald-700 mt-1">
                      {formatRupiah(order().paid_amount)}
                    </div>
                    <div class="mt-2">
                      <StatusBadge domain="payment" status={paymentStatus()} />
                    </div>
                  </AdaptiveCard>

                  <AdaptiveCard>
                    <Text variant="caption">Sisa Kekurangan</Text>
                    <div
                      class={`text-xl font-bold font-mono mt-1 ${
                        remaining() > 0 ? 'text-rose-700' : 'text-emerald-700'
                      }`}
                    >
                      {formatRupiah(remaining())}
                    </div>
                    <Text variant="caption" class="mt-2 block">
                      {remaining() > 0 ? 'Menunggu pelunasan' : 'Sudah lunas'}
                    </Text>
                  </AdaptiveCard>

                  <AdaptiveCard>
                    <Text variant="caption">Tanggal Pesanan</Text>
                    <div class="text-lg font-bold text-[#131B14] mt-1">{formatDateIndo(order().created_at)}</div>
                    <Text variant="caption" class="mt-2 block">
                      {paymentsQuery.data?.data?.length ?? order().payment_logs?.length ?? 0} log pembayaran
                    </Text>
                  </AdaptiveCard>
                </div>

                <div class="space-y-3">
                  <div class="flex items-center justify-between">
                    <Heading level={2} class="flex items-center gap-2">
                      <Receipt class="w-5 h-5 text-matcha-600" />
                      <span>Riwayat Pembayaran Pesanan</span>
                    </Heading>
                  </div>

                  <DataTable<PaymentRecord>
                    data={paymentsQuery.data?.data ?? []}
                    columns={logColumns}
                    loading={paymentsQuery.isPending}
                    error={paymentsQuery.error}
                    onRetry={() => void paymentsQuery.refetch()}
                    onRowClick={(row) => navigate(`/payments/${row.id}`)}
                    renderMobileCard={(row) => (
                      <div class="rounded-xl border border-slate-200 bg-white p-4 space-y-1">
                        <div class="flex items-start justify-between gap-3">
                          <span class="text-sm font-semibold text-[#131B14]">
                            {METHOD_LABELS[row.payment_method] ?? row.payment_method}
                          </span>
                          <span class="font-mono text-sm font-bold text-emerald-700">{formatRupiah(row.amount)}</span>
                        </div>
                        <div class="text-xs text-[#5F6F62]">
                          {formatDateIndo(row.payment_date)} · {formatDateTimeIndo(row.created_at)}
                        </div>
                      </div>
                    )}
                    emptyTitle="Belum ada log pembayaran"
                    emptyDescription="Belum ada transaksi pembayaran yang tercatat untuk pesanan ini."
                  />
                </div>
              </>
            )}
          </Show>
        </Show>
      </div>
    </AppShell>
  );
}
