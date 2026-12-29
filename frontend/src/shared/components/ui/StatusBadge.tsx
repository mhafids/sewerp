import { mergeProps, splitProps, Show, type JSX } from 'solid-js';
import { cn } from '@/shared/utils/cn';

const STATUS_MAP: Record<string, { label: string; cls: string; dot: string }> = {
  // Order
  'order:draft': { label: 'Draf', cls: 'bg-slate-100 text-slate-700 ring-1 ring-slate-300', dot: 'bg-slate-500' },
  'order:confirmed': {
    label: 'Menunggu DP',
    cls: 'bg-amber-50 text-amber-800 ring-1 ring-amber-300',
    dot: 'bg-amber-500',
  },
  'order:in_production': {
    label: 'Dalam Produksi',
    cls: 'bg-matcha-100 text-matcha-800 ring-1 ring-matcha-300',
    dot: 'bg-matcha-600',
  },
  'order:on_hold': { label: 'Tertahan', cls: 'bg-rose-50 text-rose-800 ring-1 ring-rose-300', dot: 'bg-rose-500' },
  'order:qc_in_progress': {
    label: 'Cek Kualitas',
    cls: 'bg-violet-50 text-violet-800 ring-1 ring-violet-300',
    dot: 'bg-violet-500',
  },
  'order:ready_to_ship': {
    label: 'Siap Kirim',
    cls: 'bg-teal-50 text-teal-800 ring-1 ring-teal-300',
    dot: 'bg-teal-500',
  },
  'order:shipped': { label: 'Dikirim', cls: 'bg-sky-50 text-sky-800 ring-1 ring-sky-300', dot: 'bg-sky-500' },
  'order:delivered': {
    label: 'Selesai',
    cls: 'bg-emerald-50 text-emerald-800 ring-1 ring-emerald-300',
    dot: 'bg-emerald-500',
  },
  'order:cancelled': {
    label: 'Dibatalkan',
    cls: 'bg-slate-200 text-slate-600 ring-1 ring-slate-300',
    dot: 'bg-slate-500',
  },
  // Order Workflow (English)
  'order:waiting-payment': {
    label: 'Menunggu Pembayaran',
    cls: 'bg-amber-50 text-amber-800 ring-1 ring-amber-300',
    dot: 'bg-amber-500',
  },
  'order:process': {
    label: 'Diproses',
    cls: 'bg-matcha-100 text-matcha-800 ring-1 ring-matcha-300',
    dot: 'bg-matcha-600',
  },
  'order:shipment': { label: 'Pengiriman', cls: 'bg-sky-50 text-sky-800 ring-1 ring-sky-300', dot: 'bg-sky-500' },
  'order:completed': {
    label: 'Selesai',
    cls: 'bg-emerald-50 text-emerald-800 ring-1 ring-emerald-300',
    dot: 'bg-emerald-500',
  },
  'order:archived': {
    label: 'Diarsipkan',
    cls: 'bg-slate-200 text-slate-700 ring-1 ring-slate-300',
    dot: 'bg-slate-500',
  },
  // Order Payment & QC (English)
  'order_payment:unpaid': {
    label: 'Belum Bayar',
    cls: 'bg-rose-50 text-rose-800 ring-1 ring-rose-300',
    dot: 'bg-rose-500',
  },
  'order_payment:dp': {
    label: 'DP Sebagian',
    cls: 'bg-amber-50 text-amber-800 ring-1 ring-amber-300',
    dot: 'bg-amber-500',
  },
  'order_payment:pending': {
    label: 'Menunggu',
    cls: 'bg-amber-50 text-amber-800 ring-1 ring-amber-300',
    dot: 'bg-amber-500',
  },
  'order_payment:paid': {
    label: 'Lunas',
    cls: 'bg-emerald-50 text-emerald-800 ring-1 ring-emerald-300',
    dot: 'bg-emerald-500',
  },
  'order_payment:failed': {
    label: 'Gagal',
    cls: 'bg-slate-200 text-slate-700 ring-1 ring-slate-300',
    dot: 'bg-slate-500',
  },
  'order_qc:pending': {
    label: 'Menunggu Cek',
    cls: 'bg-amber-50 text-amber-800 ring-1 ring-amber-300',
    dot: 'bg-amber-500',
  },
  'order_qc:ready': {
    label: 'Lolos Cek',
    cls: 'bg-emerald-50 text-emerald-800 ring-1 ring-emerald-300',
    dot: 'bg-emerald-500',
  },
  // Payment
  'payment:unpaid': { label: 'Belum Bayar', cls: 'bg-rose-50 text-rose-800 ring-1 ring-rose-300', dot: 'bg-rose-500' },
  'payment:partial': {
    label: 'DP Sebagian',
    cls: 'bg-amber-50 text-amber-800 ring-1 ring-amber-300',
    dot: 'bg-amber-500',
  },
  'payment:paid': {
    label: 'Lunas 100%',
    cls: 'bg-emerald-50 text-emerald-800 ring-1 ring-emerald-300',
    dot: 'bg-emerald-500',
  },
  'payment:refunded': {
    label: 'Dana Dikembalikan',
    cls: 'bg-sakura-100 text-sakura-700 ring-1 ring-sakura-300',
    dot: 'bg-sakura-500',
  },
  // Payment Record
  'payment_record:recorded': {
    label: 'Tercatat',
    cls: 'bg-amber-50 text-amber-800 ring-1 ring-amber-300',
    dot: 'bg-amber-500',
  },
  'payment_record:verified': {
    label: 'Terverifikasi',
    cls: 'bg-emerald-50 text-emerald-800 ring-1 ring-emerald-300',
    dot: 'bg-emerald-500',
  },
  'payment_record:voided': {
    label: 'Dibatalkan',
    cls: 'bg-slate-200 text-slate-600 ring-1 ring-slate-300',
    dot: 'bg-slate-500',
  },
  // Production
  'production:queued': {
    label: 'Antre',
    cls: 'bg-slate-100 text-slate-700 ring-1 ring-slate-300',
    dot: 'bg-slate-500',
  },
  'production:in_progress': {
    label: 'Dikerjakan',
    cls: 'bg-matcha-100 text-matcha-800 ring-1 ring-matcha-300',
    dot: 'bg-matcha-600',
  },
  'production:blocked': { label: 'Kendala', cls: 'bg-rose-50 text-rose-800 ring-1 ring-rose-300', dot: 'bg-rose-500' },
  'production:completed': {
    label: 'Selesai',
    cls: 'bg-emerald-50 text-emerald-800 ring-1 ring-emerald-300',
    dot: 'bg-emerald-500',
  },
  // QC
  'qc:in_inspection': {
    label: 'Diperiksa',
    cls: 'bg-violet-50 text-violet-800 ring-1 ring-violet-300',
    dot: 'bg-violet-500',
  },
  'qc:passed': {
    label: 'Lolos Cek',
    cls: 'bg-emerald-50 text-emerald-800 ring-1 ring-emerald-300',
    dot: 'bg-emerald-500',
  },
  'qc:rework': {
    label: 'Jahit Ulang',
    cls: 'bg-sakura-100 text-sakura-700 ring-1 ring-sakura-300',
    dot: 'bg-sakura-500',
  },
  'qc:scrap': { label: 'Buang', cls: 'bg-rose-100 text-rose-800 ring-1 ring-rose-300', dot: 'bg-rose-600' },
  // Design
  'design:draft': { label: 'Ditinjau', cls: 'bg-slate-100 text-slate-700 ring-1 ring-slate-300', dot: 'bg-slate-500' },
  'design:revision_requested': {
    label: 'Revisi',
    cls: 'bg-amber-50 text-amber-800 ring-1 ring-amber-300',
    dot: 'bg-amber-500',
  },
  'design:approved': {
    label: 'Disetujui',
    cls: 'bg-emerald-50 text-emerald-800 ring-1 ring-emerald-300',
    dot: 'bg-emerald-500',
  },
  'design:rejected': { label: 'Ditolak', cls: 'bg-rose-50 text-rose-800 ring-1 ring-rose-300', dot: 'bg-rose-500' },
  // Priority
  'priority:urgent': { label: 'Mendesak', cls: 'bg-rose-100 text-rose-800 ring-1 ring-rose-300', dot: 'bg-rose-600' },
  'priority:high': {
    label: 'Tinggi',
    cls: 'bg-sakura-100 text-sakura-700 ring-1 ring-sakura-300',
    dot: 'bg-sakura-500',
  },
  'priority:normal': { label: 'Normal', cls: 'bg-slate-100 text-slate-700 ring-1 ring-slate-300', dot: 'bg-slate-500' },
  'priority:low': { label: 'Rendah', cls: 'bg-slate-50 text-slate-600 ring-1 ring-slate-200', dot: 'bg-slate-400' },
  // Customer
  'customer:active': {
    label: 'Aktif',
    cls: 'bg-matcha-100 text-matcha-800 ring-1 ring-matcha-300',
    dot: 'bg-matcha-600',
  },
  'customer:archived': {
    label: 'Diarsipkan',
    cls: 'bg-slate-200 text-slate-700 ring-1 ring-slate-300',
    dot: 'bg-slate-500',
  },
  'customer:blacklisted': {
    label: 'Daftar Hitam',
    cls: 'bg-rose-100 text-rose-800 ring-1 ring-rose-300',
    dot: 'bg-rose-600',
  },
  // Price List
  'price_list:active': {
    label: 'Aktif',
    cls: 'bg-matcha-100 text-matcha-800 ring-1 ring-matcha-300',
    dot: 'bg-matcha-600',
  },
  'price_list:archived': {
    label: 'Diarsipkan',
    cls: 'bg-slate-200 text-slate-700 ring-1 ring-slate-300',
    dot: 'bg-slate-500',
  },
  // Surcharge
  'surcharge:active': {
    label: 'Aktif',
    cls: 'bg-matcha-100 text-matcha-800 ring-1 ring-matcha-300',
    dot: 'bg-matcha-600',
  },
  'surcharge:archived': {
    label: 'Diarsipkan',
    cls: 'bg-slate-200 text-slate-700 ring-1 ring-slate-300',
    dot: 'bg-slate-500',
  },
  // Surcharge Scope
  'surcharge_scope:per_size': {
    label: 'Per Ukuran',
    cls: 'bg-violet-50 text-violet-800 ring-1 ring-violet-300',
    dot: 'bg-violet-500',
  },
  'surcharge_scope:per_order': {
    label: 'Per Pesanan',
    cls: 'bg-sky-50 text-sky-800 ring-1 ring-sky-300',
    dot: 'bg-sky-500',
  },
  'surcharge_scope:per_item': {
    label: 'Per Produk',
    cls: 'bg-amber-50 text-amber-800 ring-1 ring-amber-300',
    dot: 'bg-amber-500',
  },
  // Courier
  'courier:active': {
    label: 'Aktif',
    cls: 'bg-matcha-100 text-matcha-800 ring-1 ring-matcha-300',
    dot: 'bg-matcha-600',
  },
  'courier:inactive': {
    label: 'Nonaktif',
    cls: 'bg-slate-200 text-slate-700 ring-1 ring-slate-300',
    dot: 'bg-slate-500',
  },
  // Courier Type / Service Type
  'courier_type:regular': { label: 'Reguler', cls: 'bg-sky-50 text-sky-800 ring-1 ring-sky-300', dot: 'bg-sky-500' },
  'courier_type:economy': {
    label: 'Ekonomis',
    cls: 'bg-slate-100 text-slate-700 ring-1 ring-slate-300',
    dot: 'bg-slate-500',
  },
  'courier_type:next_day': { label: 'Besok', cls: 'bg-rose-50 text-rose-800 ring-1 ring-rose-300', dot: 'bg-rose-500' },
  'courier_type:same_day': {
    label: 'Hari yang Sama',
    cls: 'bg-amber-50 text-amber-800 ring-1 ring-amber-300',
    dot: 'bg-amber-500',
  },
  'courier_type:cargo': {
    label: 'Kargo',
    cls: 'bg-violet-50 text-violet-800 ring-1 ring-violet-300',
    dot: 'bg-violet-500',
  },
  'courier_type:instant': {
    label: 'Instan',
    cls: 'bg-amber-50 text-amber-800 ring-1 ring-amber-300',
    dot: 'bg-amber-500',
  },
  'courier_type:rail': { label: 'Kereta', cls: 'bg-teal-50 text-teal-800 ring-1 ring-teal-300', dot: 'bg-teal-500' },
  'courier_type:aggregator': {
    label: 'Agregator',
    cls: 'bg-indigo-50 text-indigo-800 ring-1 ring-indigo-300',
    dot: 'bg-indigo-500',
  },
  // Shipment (status pengiriman sederhana)
  'shipment:processing': {
    label: 'Diproses',
    cls: 'bg-amber-50 text-amber-800 ring-1 ring-amber-300',
    dot: 'bg-amber-500',
  },
  'shipment:shipped': { label: 'Dikirim', cls: 'bg-sky-50 text-sky-800 ring-1 ring-sky-300', dot: 'bg-sky-500' },
  'shipment:delivered': {
    label: 'Selesai',
    cls: 'bg-emerald-50 text-emerald-800 ring-1 ring-emerald-300',
    dot: 'bg-emerald-500',
  },
  // Network
  'network:online': {
    label: 'Online',
    cls: 'bg-emerald-50 text-emerald-800 ring-1 ring-emerald-300',
    dot: 'bg-emerald-500',
  },
  'network:offline': { label: 'Offline', cls: 'bg-amber-50 text-amber-800 ring-1 ring-amber-300', dot: 'bg-amber-500' },
  // Payment Gateway
  'payment_gateway:active': {
    label: 'Aktif',
    cls: 'bg-matcha-100 text-matcha-800 ring-1 ring-matcha-300',
    dot: 'bg-matcha-600',
  },
  'payment_gateway:inactive': {
    label: 'Nonaktif',
    cls: 'bg-slate-200 text-slate-700 ring-1 ring-slate-300',
    dot: 'bg-slate-500',
  },
  // Payment Gateway Channel
  'gateway_channel:virtual_account': {
    label: 'Rekening Virtual',
    cls: 'bg-sky-50 text-sky-800 ring-1 ring-sky-300',
    dot: 'bg-sky-500',
  },
  'gateway_channel:ewallet': {
    label: 'Dompet Digital',
    cls: 'bg-violet-50 text-violet-800 ring-1 ring-violet-300',
    dot: 'bg-violet-500',
  },
  'gateway_channel:qris': {
    label: 'QRIS',
    cls: 'bg-emerald-50 text-emerald-800 ring-1 ring-emerald-300',
    dot: 'bg-emerald-500',
  },
  'gateway_channel:bank_transfer': {
    label: 'Transfer Bank',
    cls: 'bg-indigo-50 text-indigo-800 ring-1 ring-indigo-300',
    dot: 'bg-indigo-500',
  },
  'gateway_channel:retail_outlet': {
    label: 'Gerai Ritel',
    cls: 'bg-amber-50 text-amber-800 ring-1 ring-amber-300',
    dot: 'bg-amber-500',
  },
  'gateway_channel:credit_card': {
    label: 'Kartu Kredit',
    cls: 'bg-rose-50 text-rose-800 ring-1 ring-rose-300',
    dot: 'bg-rose-500',
  },
  'gateway_channel:cash': { label: 'Tunai', cls: 'bg-teal-50 text-teal-800 ring-1 ring-teal-300', dot: 'bg-teal-500' },
  // Payment Gateway Environment
  'gateway_env:sandbox': {
    label: 'Mode Uji',
    cls: 'bg-amber-50 text-amber-800 ring-1 ring-amber-300',
    dot: 'bg-amber-500',
  },
  'gateway_env:production': {
    label: 'Siap Dipakai',
    cls: 'bg-emerald-50 text-emerald-800 ring-1 ring-emerald-300',
    dot: 'bg-emerald-500',
  },
  // QRIS Status
  'gateway_status:pending': {
    label: 'Menunggu Bayar',
    cls: 'bg-amber-50 text-amber-800 ring-1 ring-amber-300',
    dot: 'bg-amber-500',
  },
  'gateway_status:paid': {
    label: 'Lunas',
    cls: 'bg-emerald-50 text-emerald-800 ring-1 ring-emerald-300',
    dot: 'bg-emerald-500',
  },
  'gateway_status:expired': {
    label: 'Kedaluwarsa',
    cls: 'bg-slate-200 text-slate-700 ring-1 ring-slate-300',
    dot: 'bg-slate-500',
  },
  'gateway_status:cancelled': {
    label: 'Dibatalkan',
    cls: 'bg-rose-50 text-rose-800 ring-1 ring-rose-300',
    dot: 'bg-rose-500',
  },
};

export type StatusDomain =
  | 'order'
  | 'payment'
  | 'payment_record'
  | 'production'
  | 'qc'
  | 'design'
  | 'priority'
  | 'customer'
  | 'shipment'
  | 'network'
  | 'payment_gateway'
  | 'gateway_channel'
  | 'gateway_env'
  | 'gateway_status';

export interface StatusBadgeProps extends JSX.HTMLAttributes<HTMLSpanElement> {
  domain?: StatusDomain | string;
  status: string;
  size?: 'sm' | 'floor';
  dot?: boolean;
  label?: string;
  tone?: string;
  classNames?: { root?: string; dot?: string; label?: string };
}

export function StatusBadge(rawProps: StatusBadgeProps) {
  const props = mergeProps({ domain: 'order', size: 'sm' as const, dot: true }, rawProps);
  const [local, rest] = splitProps(props, ['domain', 'status', 'size', 'dot', 'label', 'tone', 'class', 'classNames']);

  const meta = () =>
    STATUS_MAP[`${local.domain}:${local.status}`] ?? {
      label: local.status,
      cls: 'bg-slate-100 text-slate-700 ring-1 ring-slate-300',
      dot: 'bg-slate-400',
    };

  return (
    <span
      {...rest}
      class={cn(
        'inline-flex items-center gap-1.5 rounded-full text-xs font-semibold whitespace-nowrap',
        local.size === 'floor' ? 'h-7 px-3' : 'h-6 px-2.5',
        local.tone ?? meta().cls,
        local.class,
        local.classNames?.root
      )}
    >
      <Show when={local.dot}>
        <span class={cn('w-1.5 h-1.5 rounded-full shrink-0', meta().dot, local.classNames?.dot)} />
      </Show>
      <span class={local.classNames?.label}>{local.label ?? meta().label}</span>
    </span>
  );
}
