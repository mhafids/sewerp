import type { Courier, CourierShipment } from './couriers.types';
import { generateOrderCode } from '@/shared/utils/orderCode';

/**
 * Data seed / reference untuk mock store di couriers.api.ts.
 * Ketika backend Go `/api/v1/fulfillment/couriers` tersedia,
 * file ini tetap dipakai sebagai fallback referensi & test fixture.
 */
export const INITIAL_COURIERS: readonly Courier[] = [
  {
    id: '019b0000-0000-7000-8000-000000000001',
    code: 'JNE',
    name: 'JNE',
    type: 'regular',
    status: 'active',
    services: [
      {
        id: '019e0000-0000-7000-8000-000000000001',
        courier_id: '019b0000-0000-7000-8000-000000000001',
        code: 'REG',
        name: 'JNE Reguler',
        service_type: 'regular',
        sla_label: '2-3 hari',
        status: 'active',
      },
      {
        id: '019e0000-0000-7000-8000-000000000002',
        courier_id: '019b0000-0000-7000-8000-000000000001',
        code: 'OKE',
        name: 'JNE OKE (Ekonomis)',
        service_type: 'economy',
        sla_label: '3-5 hari',
        status: 'active',
      },
      {
        id: '019e0000-0000-7000-8000-000000000003',
        courier_id: '019b0000-0000-7000-8000-000000000001',
        code: 'YES',
        name: 'JNE YES (Besok)',
        service_type: 'next_day',
        sla_label: 'Besok sampai',
        status: 'active',
      },
      {
        id: '019e0000-0000-7000-8000-000000000004',
        courier_id: '019b0000-0000-7000-8000-000000000001',
        code: 'JTR',
        name: 'JNE Trucking (Kargo)',
        service_type: 'cargo',
        sla_label: '4-7 hari',
        status: 'active',
      },
    ],
    updated_at: '2026-11-20T09:00:00+07:00',
  },
  {
    id: '019b0000-0000-7000-8000-000000000002',
    code: 'JNT',
    name: 'J&T Express',
    type: 'regular',
    status: 'active',
    updated_at: '2026-11-20T09:05:00+07:00',
  },
  {
    id: '019b0000-0000-7000-8000-000000000003',
    code: 'SCP',
    name: 'SiCepat',
    type: 'cargo',
    status: 'active',
    updated_at: '2026-11-20T09:10:00+07:00',
  },
  {
    id: '019b0000-0000-7000-8000-000000000004',
    code: 'ANA',
    name: 'AnterAja',
    type: 'regular',
    status: 'active',
    updated_at: '2026-11-20T09:15:00+07:00',
  },
  {
    id: '019b0000-0000-7000-8000-000000000005',
    code: 'NIN',
    name: 'Ninja Express',
    type: 'regular',
    status: 'inactive',
    updated_at: '2026-11-18T14:30:00+07:00',
  },
  {
    id: '019b0000-0000-7000-8000-000000000006',
    code: 'KLG',
    name: 'KALOG',
    type: 'rail',
    status: 'active',
    updated_at: '2026-11-20T09:20:00+07:00',
  },
  {
    id: '019b0000-0000-7000-8000-000000000007',
    code: 'GRB',
    name: 'Grab Express',
    type: 'instant',
    status: 'active',
    updated_at: '2026-11-19T08:00:00+07:00',
  },
  {
    id: '019b0000-0000-7000-8000-000000000008',
    code: 'GOS',
    name: 'GoSend',
    type: 'instant',
    status: 'inactive',
    updated_at: '2026-11-15T11:00:00+07:00',
  },
];

/**
 * Orderan yang terikat ke kurir — mencakup yang masih dikirim (ongoing)
 * dan yang sudah terkirim (untuk riwayat log tracking).
 */
export const INITIAL_COURIER_SHIPMENTS: readonly CourierShipment[] = [
  {
    id: '019c0000-0000-7000-8000-000000000001',
    courier_id: '019b0000-0000-7000-8000-000000000001', // JNE
    order_number: generateOrderCode('2026-12-03T16:00:00+07:00', 1, 84210),
    recipient_name: 'Toko Kaos Kita — Bandung',
    destination: 'Bandung',
    tracking_number: 'JNE2606123456',
    receipt_photos: [
      {
        file_name: 'resi-JNE2606123456.webp',
        mime_type: 'image/webp',
        url: '/api/v1/supporting/assets/seed-JNE2606123456/view',
        size_bytes: 24576,
      },
    ],
    current_status: 'shipped',
    current_status_at: '2026-12-05T10:15:00+07:00',
    shipped_at: '2026-12-03T16:00:00+07:00',
  },
  {
    id: '019c0000-0000-7000-8000-000000000002',
    courier_id: '019b0000-0000-7000-8000-000000000001', // JNE
    order_number: generateOrderCode('2026-12-02T13:30:00+07:00', 2, 37541),
    recipient_name: 'CV Maju Apparel — Surabaya',
    destination: 'Surabaya',
    tracking_number: 'JNE2606123999',
    receipt_photos: [
      {
        file_name: 'resi-JNE2606123999.webp',
        mime_type: 'image/webp',
        url: '/api/v1/supporting/assets/seed-JNE2606123999/view',
        size_bytes: 24576,
      },
    ],
    current_status: 'shipped',
    current_status_at: '2026-12-06T08:40:00+07:00',
    shipped_at: '2026-12-02T13:30:00+07:00',
  },
  {
    id: '019c0000-0000-7000-8000-000000000003',
    courier_id: '019b0000-0000-7000-8000-000000000001', // JNE
    order_number: generateOrderCode('2026-12-06T07:00:00+07:00', 4, 90127),
    recipient_name: 'Ibu Sari — Yogyakarta',
    destination: 'Yogyakarta',
    tracking_number: 'JNE2606130001',
    receipt_photos: [
      {
        file_name: 'resi-JNE2606130001.webp',
        mime_type: 'image/webp',
        url: '/api/v1/supporting/assets/seed-JNE2606130001/view',
        size_bytes: 24576,
      },
    ],
    current_status: 'processing',
    current_status_at: '2026-12-06T07:00:00+07:00',
    shipped_at: '2026-12-06T07:00:00+07:00',
  },
  {
    id: '019c0000-0000-7000-8000-000000000004',
    courier_id: '019b0000-0000-7000-8000-000000000003', // SiCepat
    order_number: generateOrderCode('2026-12-01T09:00:00+07:00', 6, 22948),
    recipient_name: 'Gudang Retail Nusantara — Medan',
    destination: 'Medan',
    tracking_number: 'SCP88123400551',
    receipt_photos: [
      {
        file_name: 'resi-SCP88123400551.webp',
        mime_type: 'image/webp',
        url: '/api/v1/supporting/assets/seed-SCP88123400551/view',
        size_bytes: 24576,
      },
    ],
    current_status: 'shipped',
    current_status_at: '2026-12-05T21:10:00+07:00',
    shipped_at: '2026-12-01T09:00:00+07:00',
  },
  {
    id: '019c0000-0000-7000-8000-000000000005',
    courier_id: '019b0000-0000-7000-8000-000000000006', // KALOG
    order_number: generateOrderCode('2026-12-04T17:20:00+07:00', 8, 56307),
    recipient_name: 'PT Logistik Kereta Sejahtera — Semarang',
    destination: 'Semarang',
    tracking_number: 'KLG2026120007',
    receipt_photos: [
      {
        file_name: 'resi-KLG2026120007.webp',
        mime_type: 'image/webp',
        url: '/api/v1/supporting/assets/seed-KLG2026120007/view',
        size_bytes: 24576,
      },
    ],
    current_status: 'shipped',
    current_status_at: '2026-12-06T05:45:00+07:00',
    shipped_at: '2026-12-04T17:20:00+07:00',
  },
  {
    id: '019c0000-0000-7000-8000-000000000006',
    courier_id: '019b0000-0000-7000-8000-000000000007', // Grab Express
    order_number: generateOrderCode('2026-12-05T11:30:00+07:00', 9, 68453),
    recipient_name: 'Butik Larissa — Jakarta Selatan',
    destination: 'Jakarta Selatan',
    tracking_number: 'GRB-INST-90211',
    current_status: 'delivered',
    current_status_at: '2026-12-05T15:05:00+07:00',
    shipped_at: '2026-12-05T11:30:00+07:00',
  },
];
