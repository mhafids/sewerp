import type { NotificationItem } from './notifications.types';

export const INITIAL_NOTIFICATIONS: readonly NotificationItem[] = [
  {
    id: 'notif-1',
    title: 'SPK #1ZTI8TUUYR Siap QC',
    message: 'Batch Kaos Combed 30s (60 pcs) menunggu inspeksi mutu.',
    created_at: '2026-12-05T11:30:00+07:00',
    read: false,
    tone: 'warning',
    href: '/qc',
  },
  {
    id: 'notif-2',
    title: 'Pembayaran DP Terverifikasi',
    message: 'PT Maju Jaya telah melunasi DP 50% untuk Order #1ZTI8TVG16.',
    created_at: '2026-12-05T10:15:00+07:00',
    read: false,
    tone: 'success',
    href: '/payments',
  },
  {
    id: 'notif-3',
    title: 'Desain Perlu Revisi',
    message: 'Pelanggan meminta penyesuaian ukuran sablon pada Order #1ZTI8TX99A.',
    created_at: '2026-12-05T09:05:00+07:00',
    read: false,
    tone: 'danger',
    href: '/orders',
  },
  {
    id: 'notif-4',
    title: 'Pengiriman Selesai',
    message: 'Resi pengiriman #SHP-0042 telah diterima pelanggan.',
    created_at: '2026-12-04T16:40:00+07:00',
    read: true,
    tone: 'info',
    href: '/shipments',
  },
];
