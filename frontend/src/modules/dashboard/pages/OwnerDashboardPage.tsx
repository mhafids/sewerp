import { createMemo, createSignal, For, Show } from 'solid-js';
import { useNavigate } from '@solidjs/router';
import {
  AlertTriangle,
  ArrowUpRight,
  BarChart3,
  Clock,
  CreditCard,
  DollarSign,
  Package,
  RefreshCw,
  TrendingUp,
  Users,
} from 'lucide-solid';
import {
  createDashboardReportQuery,
  createNotificationsQuery,
  type DashboardPeriod,
} from '@/shared/APIs';
import {
  AdaptiveCard,
  AppShell,
  AreaChart,
  Button,
  DonutChart,
  Heading,
  HorizontalBarChart,
  ShimmerSkeleton,
  StatusBadge,
  Tab,
  TabList,
  Tabs,
  Text,
  type DonutChartData,
  type HorizontalBarChartData,
  type LineChartData,
} from '@/shared/components';
import { formatRupiah } from '@/shared/utils/currency';
import { OrderCalendarCard } from '../components/OrderCalendarCard';
import { formatDateIndo, formatDateTimeIndo } from '@/shared/utils/date';

const PERIOD_OPTIONS: { value: DashboardPeriod; label: string }[] = [
  { value: 'daily', label: 'Harian' },
  { value: 'weekly', label: 'Mingguan' },
  { value: 'monthly', label: 'Bulanan' },
  { value: 'yearly', label: 'Tahunan' },
];

const ORDER_STATUS_COLORS: Record<string, string> = {
  draft: '#94A3B8',
  'waiting-payment': '#F59E0B',
  process: '#3B82F6',
  shipment: '#8B5CF6',
  completed: '#10B981',
};

const PAY_STATUS_COLORS: Record<string, string> = {
  unpaid: '#EF4444',
  partial: '#F59E0B',
  paid: '#10B981',
};

const METHOD_COLORS: Record<string, string> = {
  cash: '#10B981',
  manual_transfer: '#3B82F6',
  bank_transfer: '#6366F1',
  qris: '#8B5CF6',
};

export function OwnerDashboardPage() {
  const navigate = useNavigate();
  const [period, setPeriod] = createSignal<DashboardPeriod>('monthly');
  const [marginPercent, setMarginPercent] = createSignal(30);
  const [anchorDate, setAnchorDate] = createSignal(new Date().toISOString().slice(0, 10));

  const queryParams = createMemo(() => ({
    period: period(),
    date: anchorDate(),
    margin_percent: marginPercent(),
  }));

  const dashboardQuery = createDashboardReportQuery(queryParams);
  const notificationsQuery = createNotificationsQuery();
  const data = () => dashboardQuery.data;

  const trendChartData = createMemo<LineChartData>(() => {
    const pts = data()?.time_series ?? [];
    return {
      chartTitle: 'Tren Omset, Uang Masuk & Estimasi Keuntungan',
      lineChartData: [
        {
          legend: 'Omset',
          color: '#15803D',
          data: pts.map((p) => ({
            x: p.label,
            y: p.omset,
            yAxisCalloutData: formatRupiah(p.omset),
          })),
        },
        {
          legend: 'Uang Masuk',
          color: '#0284C7',
          data: pts.map((p) => ({
            x: p.label,
            y: p.paid,
            yAxisCalloutData: formatRupiah(p.paid),
          })),
        },
        {
          legend: 'Estimasi Laba',
          color: '#D97706',
          data: pts.map((p) => ({
            x: p.label,
            y: Math.max(0, p.estimated_profit),
            yAxisCalloutData: formatRupiah(p.estimated_profit),
          })),
        },
      ],
    };
  });

  const orderStatusDonut = createMemo<DonutChartData>(() => ({
    chartTitle: 'Distribusi Status Pesanan',
    chartData: (data()?.order_status_counts ?? []).map((s) => ({
      legend: `${s.label} (${s.count})`,
      data: s.count,
      color: ORDER_STATUS_COLORS[s.status] ?? '#64748B',
      yAxisCalloutData: `${s.count} pesanan (${formatRupiah(s.amount)})`,
    })),
  }));

  const paymentStatusDonut = createMemo<DonutChartData>(() => ({
    chartTitle: 'Status Pembayaran Pesanan',
    chartData: (data()?.payment_status_counts ?? []).map((s) => ({
      legend: `${s.label} (${s.count})`,
      data: s.count,
      color: PAY_STATUS_COLORS[s.status] ?? '#64748B',
      yAxisCalloutData: `${s.count} pesanan (${formatRupiah(s.amount)})`,
    })),
  }));

  const methodBarData = createMemo<HorizontalBarChartData[]>(() => {
    const list = data()?.payment_method_breakdown ?? [];
    if (list.length === 0) return [];
    return [
      {
        chartTitle: 'Metode Pembayaran Terverifikasi',
        chartData: list.map((m) => ({
          legend: `${m.label} (${m.count}x)`,
          horizontalBarChartdata: { x: m.amount },
          color: METHOD_COLORS[m.method] ?? '#15803D',
          yAxisCalloutData: `${formatRupiah(m.amount)} (Fee ${formatRupiah(m.fee)})`,
        })),
      },
    ];
  });

  return (
    <AppShell>
      <div class="w-full space-y-6 min-w-0">
        {/* Header & Period Controls */}
        <div class="flex flex-col lg:flex-row lg:items-center lg:justify-between gap-4">
          <div class="min-w-0">
            <Heading level={1} class="flex items-center gap-2">
              <BarChart3 class="w-6 h-6 text-matcha-600 shrink-0" />
              <span>Dashboard Eksekutif SewERP</span>
            </Heading>
            <Text variant="caption" class="mt-0.5">
              {data()?.period_label || 'Ringkasan laporan harian, mingguan, bulanan, & tahunan'}
            </Text>
          </div>

          <div class="flex flex-wrap items-center gap-2">
            <Tabs
              value={period()}
              onChange={(v) => setPeriod(v as DashboardPeriod)}
              variant="pill"
            >
              <TabList>
                <For each={PERIOD_OPTIONS}>
                  {(opt) => <Tab value={opt.value}>{opt.label}</Tab>}
                </For>
              </TabList>
            </Tabs>

            <input
              type="date"
              aria-label="Tanggal acuan"
              value={anchorDate()}
              onInput={(e) => setAnchorDate(e.currentTarget.value)}
              class="h-9 px-2.5 text-xs rounded-xl border border-[#DCE5DD] bg-white text-[#131B14]"
            />

            <label class="inline-flex items-center gap-1.5 text-xs bg-white border border-[#DCE5DD] rounded-xl px-2.5 h-9">
              <span class="text-[#5F6F62]">Margin:</span>
              <input
                type="number"
                min={5}
                max={80}
                value={marginPercent()}
                onInput={(e) => {
                  const v = Number(e.currentTarget.value);
                  if (v >= 5 && v <= 80) setMarginPercent(v);
                }}
                class="w-11 font-mono font-bold text-right text-[#131B14] focus:outline-none"
              />
              <span class="text-[#5F6F62]">%</span>
            </label>

            <Button
              variant="ghost"
              size="sm"
              leftIcon={
                <RefreshCw class={`w-3.5 h-3.5 ${dashboardQuery.isFetching ? 'animate-spin' : ''}`} />
              }
              onClick={() => void dashboardQuery.refetch()}
            >
              Refresh
            </Button>
          </div>
        </div>

        {/* KPI Cards */}
        <Show
          when={!dashboardQuery.isPending}
          fallback={
            <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
              <For each={[1, 2, 3, 4]}>{() => <ShimmerSkeleton class="h-28 rounded-2xl" />}</For>
            </div>
          }
        >
          <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
            <AdaptiveCard>
              <div class="flex justify-between items-center text-[#5F6F62]">
                <span class="text-xs font-semibold uppercase tracking-wider">Omset Periode</span>
                <div class="p-2 bg-emerald-50 text-emerald-700 rounded-lg">
                  <DollarSign class="w-4 h-4" />
                </div>
              </div>
              <div class="text-2xl font-bold font-mono text-[#131B14] mt-2">
                {formatRupiah(data()?.kpis.total_omset ?? 0)}
              </div>
              <div class="text-xs font-semibold text-emerald-700 flex items-center gap-1 mt-1">
                <ArrowUpRight class="w-3.5 h-3.5" />
                <span>
                  {(data()?.kpis.omset_growth_pct ?? 0) >= 0 ? '+' : ''}
                  {data()?.kpis.omset_growth_pct ?? 0}% vs periode lalu
                </span>
              </div>
            </AdaptiveCard>

            <AdaptiveCard>
              <div class="flex justify-between items-center text-[#5F6F62]">
                <span class="text-xs font-semibold uppercase tracking-wider">
                  Estimasi Keuntungan ({marginPercent()}%)
                </span>
                <div class="p-2 bg-amber-50 text-amber-700 rounded-lg">
                  <TrendingUp class="w-4 h-4" />
                </div>
              </div>
              <div class="text-2xl font-bold font-mono text-amber-700 mt-2">
                {formatRupiah(data()?.kpis.estimated_profit ?? 0)}
              </div>
              <div class="text-xs text-[#5F6F62] mt-1">
                Setelah fee gateway {formatRupiah(data()?.kpis.total_gateway_fee ?? 0)}
              </div>
            </AdaptiveCard>

            <AdaptiveCard>
              <div class="flex justify-between items-center text-[#5F6F62]">
                <span class="text-xs font-semibold uppercase tracking-wider">Uang Masuk (Nett)</span>
                <div class="p-2 bg-sky-50 text-sky-700 rounded-lg">
                  <CreditCard class="w-4 h-4" />
                </div>
              </div>
              <div class="text-2xl font-bold font-mono text-sky-700 mt-2">
                {formatRupiah(data()?.kpis.total_paid ?? 0)}
              </div>
              <div class="text-xs text-rose-700 font-medium mt-1">
                Piutang aktif: {formatRupiah(data()?.kpis.total_receivables ?? 0)}
              </div>
            </AdaptiveCard>

            <AdaptiveCard>
              <div class="flex justify-between items-center text-[#5F6F62]">
                <span class="text-xs font-semibold uppercase tracking-wider">Pesanan Periode</span>
                <div class="p-2 bg-indigo-50 text-indigo-700 rounded-lg">
                  <Package class="w-4 h-4" />
                </div>
              </div>
              <div class="text-2xl font-bold font-mono text-[#131B14] mt-2">
                {data()?.kpis.total_orders ?? 0} Pesanan
              </div>
              <div class="text-xs text-[#5F6F62] mt-1">
                {data()?.kpis.active_orders ?? 0} aktif &bull; {data()?.kpis.completed_orders ?? 0} selesai &bull;{' '}
                <span class="text-rose-600 font-semibold">{data()?.kpis.overdue_orders ?? 0} telat</span>
              </div>
            </AdaptiveCard>
          </div>
        </Show>

        {/* All Order Statuses Strip */}
        <AdaptiveCard>
          <div class="flex items-center justify-between mb-3">
            <Heading level={2}>Jumlah Pesanan Semua Status</Heading>
            <Button variant="ghost" size="sm" onClick={() => navigate('/orders')}>
              Lihat Semua Pesanan
            </Button>
          </div>
          <div class="grid grid-cols-2 sm:grid-cols-5 gap-3">
            <For each={data()?.order_status_counts ?? []}>
              {(st) => (
                <div
                  onClick={() => navigate('/orders')}
                  class="p-3.5 rounded-xl border border-[#DCE5DD] bg-white/70 hover:bg-matcha-50/40 cursor-pointer transition-colors"
                >
                  <div class="text-xs font-semibold text-[#5F6F62] uppercase">{st.label}</div>
                  <div class="text-2xl font-black font-mono text-[#131B14] mt-1">{st.count}</div>
                  <div class="text-xs font-mono text-[#5F6F62] mt-0.5 truncate">
                    {formatRupiah(st.amount)}
                  </div>
                </div>
              )}
            </For>
          </div>
        </AdaptiveCard>

        {/* Kalender Kerja */}
        <OrderCalendarCard />

        {/* Main Trend Chart */}
        <AdaptiveCard>
          <Heading level={2} class="mb-3">
            Grafik Omset, Uang Masuk &amp; Estimasi Keuntungan
          </Heading>
          <AreaChart
            data={trendChartData()}
            loading={dashboardQuery.isPending}
            height={180}
            yAxisTickFormat={(v) =>
              v >= 1_000_000 ? `${(v / 1_000_000).toFixed(1)}jt` : v >= 1000 ? `${(v / 1000).toFixed(0)}rb` : `${v}`
            }
            emptyTitle="Belum ada transaksi di periode ini"
            emptyDescription="Data grafik akan muncul otomatis saat pesanan atau pembayaran masuk."
          />
        </AdaptiveCard>

        {/* Status Donuts & Payment Methods */}
        <div class="grid grid-cols-1 lg:grid-cols-3 gap-6">
          <AdaptiveCard>
            <Heading level={3} class="mb-3">
              Chart Status Pesanan
            </Heading>
            <DonutChart
              data={orderStatusDonut()}
              loading={dashboardQuery.isPending}
              valueInsideDonut={data()?.kpis.total_orders ?? 0}
              centerText="Total Order"
              emptyTitle="Belum ada pesanan"
            />
          </AdaptiveCard>

          <AdaptiveCard>
            <Heading level={3} class="mb-3">
              Chart Status Pembayaran
            </Heading>
            <DonutChart
              data={paymentStatusDonut()}
              loading={dashboardQuery.isPending}
              valueInsideDonut={data()?.kpis.total_orders ?? 0}
              centerText="Tagihan"
              emptyTitle="Belum ada data bayar"
            />
          </AdaptiveCard>

          <AdaptiveCard>
            <Heading level={3} class="mb-3">
              Metode Pembayaran Masuk
            </Heading>
            <HorizontalBarChart
              data={methodBarData()}
              loading={dashboardQuery.isPending}
              emptyTitle="Belum ada pembayaran"
              emptyDescription="Pembayaran terverifikasi akan tampil di sini."
            />
          </AdaptiveCard>
        </div>

        {/* Bottom Grid: Urgent Orders, Top Customers, Recent Activity */}
        <div class="grid grid-cols-1 lg:grid-cols-3 gap-6">
          <AdaptiveCard>
            <div class="flex items-center justify-between mb-3">
              <Heading level={3} class="flex items-center gap-2">
                <Clock class="w-4 h-4 text-rose-600" />
                <span>Deadline Mendesak</span>
              </Heading>
              <span class="text-xs font-semibold text-rose-700 bg-rose-50 px-2 py-0.5 rounded-full">
                {data()?.urgent_orders?.length ?? 0} Order
              </span>
            </div>
            <Show
              when={(data()?.urgent_orders?.length ?? 0) > 0}
              fallback={<Text variant="caption">Tidak ada pesanan yang mendekati deadline.</Text>}
            >
              <div class="space-y-2.5">
                <For each={data()?.urgent_orders ?? []}>
                  {(ord) => (
                    <div
                      onClick={() => navigate(`/orders/${ord.id}`)}
                      class="p-3 rounded-xl border border-rose-200/70 bg-rose-50/40 hover:bg-rose-50 cursor-pointer space-y-1"
                    >
                      <div class="flex items-center justify-between gap-2">
                        <span class="font-semibold text-sm text-[#131B14] truncate">
                          #{ord.order_number} &bull; {ord.customer_name}
                        </span>
                        <StatusBadge domain="payment" status={ord.payment_status} />
                      </div>
                      <div class="flex items-center justify-between text-xs">
                        <span class={ord.days_left < 0 ? 'text-rose-700 font-bold' : 'text-amber-700 font-semibold'}>
                          {ord.days_left < 0
                            ? `Terlambat ${Math.abs(ord.days_left)} hari`
                            : ord.days_left === 0
                              ? 'Jatuh tempo hari ini'
                              : `Sisa ${ord.days_left} hari (${formatDateIndo(ord.deadline)})`}
                        </span>
                        <span class="font-mono font-semibold text-[#131B14]">
                          {formatRupiah(ord.remaining)}
                        </span>
                      </div>
                    </div>
                  )}
                </For>
              </div>
            </Show>
          </AdaptiveCard>

          <AdaptiveCard>
            <Heading level={3} class="flex items-center gap-2 mb-3">
              <Users class="w-4 h-4 text-matcha-600" />
              <span>Top Pelanggan Periode Ini</span>
            </Heading>
            <Show
              when={(data()?.top_customers?.length ?? 0) > 0}
              fallback={<Text variant="caption">Belum ada data pelanggan di periode ini.</Text>}
            >
              <div class="space-y-2.5">
                <For each={data()?.top_customers ?? []}>
                  {(cust) => (
                    <div class="flex items-center justify-between p-2.5 rounded-xl border border-[#DCE5DD] bg-white/70">
                      <div class="min-w-0">
                        <div class="font-semibold text-sm text-[#131B14] truncate">{cust.customer_name}</div>
                        <div class="text-xs text-[#5F6F62]">{cust.order_count} pesanan</div>
                      </div>
                      <div class="text-right font-mono">
                        <div class="text-sm font-bold text-emerald-700">{formatRupiah(cust.total_omset)}</div>
                        <div class="text-[11px] text-[#5F6F62]">Bayar: {formatRupiah(cust.total_paid)}</div>
                      </div>
                    </div>
                  )}
                </For>
              </div>
            </Show>
          </AdaptiveCard>

          <AdaptiveCard>
            <Heading level={3} class="flex items-center gap-2 mb-3">
              <AlertTriangle class="w-4 h-4 text-amber-600" />
              <span>Aktivitas Terbaru &amp; Notifikasi</span>
            </Heading>
            <Show
              when={(notificationsQuery.data?.items?.length ?? 0) > 0 || (data()?.recent_activities?.length ?? 0) > 0}
              fallback={<Text variant="caption">Belum ada aktivitas atau notifikasi terbaru.</Text>}
            >
              <div class="space-y-2.5">
                <For each={(notificationsQuery.data?.items ?? []).slice(0, 4)}>
                  {(notif) => (
                    <div
                      onClick={() => notif.href && navigate(notif.href)}
                      class={`flex items-start justify-between gap-2 pb-2 border-b border-[#EDF2EE] last:border-0 ${notif.href ? 'cursor-pointer' : ''}`}
                    >
                      <div class="min-w-0">
                        <div class="text-xs font-semibold text-[#131B14] truncate flex items-center gap-1.5">
                          <Show when={!notif.read}>
                            <span class="w-1.5 h-1.5 rounded-full bg-matcha-600 shrink-0" />
                          </Show>
                          <span class="truncate">{notif.title}</span>
                        </div>
                        <div class="text-[11px] text-[#5F6F62] truncate">{notif.message}</div>
                      </div>
                      <span class="text-[11px] text-[#5F6F62] whitespace-nowrap">
                        {formatDateTimeIndo(notif.created_at)}
                      </span>
                    </div>
                  )}
                </For>
                <For each={(data()?.recent_activities ?? []).slice(0, 4)}>
                  {(act) => (
                    <div
                      onClick={() => navigate(`/orders/${act.order_id}`)}
                      class="flex items-start justify-between gap-2 pb-2 border-b border-[#EDF2EE] last:border-0 cursor-pointer"
                    >
                      <div class="min-w-0">
                        <div class="text-xs font-semibold text-[#131B14] truncate">
                          #{act.order_number} &bull; {act.action_label}
                        </div>
                        <div class="text-[11px] text-[#5F6F62]">
                          {act.actor_name} &rarr; {act.to_status}
                        </div>
                      </div>
                      <span class="text-[11px] text-[#5F6F62] whitespace-nowrap">
                        {formatDateTimeIndo(act.created_at)}
                      </span>
                    </div>
                  )}
                </For>
              </div>
            </Show>
          </AdaptiveCard>
        </div>
      </div>
    </AppShell>
  );
}
