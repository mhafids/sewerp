import { at } from '@/shared/utils/at';
import type { Customer } from './customers.types';

function generateUuidV7(timestampMs = Date.now()): string {
  const bytes = new Uint8Array(16);
  crypto.getRandomValues(bytes);

  const ts = BigInt(timestampMs);
  bytes[0] = Number((ts >> 40n) & 0xffn);
  bytes[1] = Number((ts >> 32n) & 0xffn);
  bytes[2] = Number((ts >> 24n) & 0xffn);
  bytes[3] = Number((ts >> 16n) & 0xffn);
  bytes[4] = Number((ts >> 8n) & 0xffn);
  bytes[5] = Number(ts & 0xffn);

  bytes[6] = ((bytes[6] ?? 0) & 0x0f) | 0x70;
  bytes[8] = ((bytes[8] ?? 0) & 0x3f) | 0x80;

  const hex = Array.from(bytes, (b) => b.toString(16).padStart(2, '0')).join('');
  return `${hex.slice(0, 8)}-${hex.slice(8, 12)}-${hex.slice(12, 16)}-${hex.slice(16, 20)}-${hex.slice(20)}`;
}

function generateCustomerCode(createdAt: string): string {
  const yyyymm = createdAt.slice(0, 7).replace('-', '');
  const random3 = String(Math.floor(Math.random() * 1000)).padStart(3, '0');
  const encoded = Number(`${yyyymm}${random3}`).toString(32).toUpperCase();
  return `C${encoded}`;
}

const BASE_CUSTOMERS: readonly Customer[] = [
  {
    id: generateUuidV7(Date.parse('2026-10-12T08:30:00+07:00')),
    code: generateCustomerCode('2026-10-12T08:30:00+07:00'),
    name: 'PT Maju Jaya Garment',
    phone: '081234567890',
    email: 'purchasing@majujaya.co.id',
    category: 'b2b',
    status: 'active',
    notes: 'Pelanggan B2B prioritas, pengiriman rutin ke gudang Bandung & Jakarta.',
    addresses: [
      {
        id: 'addr-101',
        label: 'Kantor Pusat',
        recipient_name: 'Budi Santoso',
        recipient_phone: '081234567890',
        street: 'Jl. Sukajadi No. 123, Kel. Pasteur',
        city: 'Bandung',
        province: 'Jawa Barat',
        postal_code: '40162',
        is_default: true,
      },
      {
        id: 'addr-102',
        label: 'Gudang Distribusi',
        recipient_name: 'Siti Rahma',
        recipient_phone: '081298765432',
        street: 'Jl. Raya Bekasi KM 22, Cakung',
        city: 'Jakarta Timur',
        province: 'DKI Jakarta',
        postal_code: '13910',
        is_default: false,
      },
    ],
    created_at: '2026-10-12T08:30:00+07:00',
    updated_at: '2026-12-01T14:20:00+07:00',
  },
  {
    id: generateUuidV7(Date.parse('2026-10-20T10:15:00+07:00')),
    code: generateCustomerCode('2026-10-20T10:15:00+07:00'),
    name: 'Komunitas Lari Nusantara',
    phone: '085611223344',
    email: 'halo@larinusantara.id',
    category: 'community',
    status: 'active',
    notes: 'Order jersey event lari kuartalan.',
    addresses: [
      {
        id: 'addr-201',
        label: 'Sekretariat',
        recipient_name: 'Andi Wijaya',
        recipient_phone: '085611223344',
        street: 'Jl. Jend. Sudirman Kav. 45',
        city: 'Jakarta Selatan',
        province: 'DKI Jakarta',
        postal_code: '12930',
        is_default: true,
      },
    ],
    created_at: '2026-10-20T10:15:00+07:00',
    updated_at: '2026-11-28T09:00:00+07:00',
  },
  {
    id: generateUuidV7(Date.parse('2026-11-02T11:00:00+07:00')),
    code: generateCustomerCode('2026-11-02T11:00:00+07:00'),
    name: 'CV Karya Mandiri Apparel',
    phone: '081344556677',
    email: 'admin@karyamandiri.com',
    category: 'b2b',
    status: 'active',
    notes: 'Minta faktur pajak setiap akhir bulan.',
    addresses: [
      {
        id: 'addr-301',
        label: 'Workshop Utama',
        recipient_name: 'Dewi Lestari',
        recipient_phone: '081344556677',
        street: 'Jl. Magelang KM 7, Mlati',
        city: 'Sleman',
        province: 'DI Yogyakarta',
        postal_code: '55285',
        is_default: true,
      },
      {
        id: 'addr-302',
        label: 'Toko Retail',
        recipient_name: 'Rizky Pratama',
        recipient_phone: '081399887766',
        street: 'Jl. Malioboro No. 88',
        city: 'Yogyakarta',
        province: 'DI Yogyakarta',
        postal_code: '55271',
        is_default: false,
      },
    ],
    created_at: '2026-11-02T11:00:00+07:00',
    updated_at: '2026-12-03T16:45:00+07:00',
  },
  {
    id: generateUuidV7(Date.parse('2026-09-15T09:00:00+07:00')),
    code: generateCustomerCode('2026-09-15T09:00:00+07:00'),
    name: 'SMA Negeri 1 Bandung',
    phone: '082177889900',
    email: 'osis@sman1bdg.sch.id',
    category: 'community',
    status: 'archived',
    notes: 'Diarsipkan setelah event tahunan selesai.',
    addresses: [
      {
        id: 'addr-401',
        label: 'Sekolah',
        recipient_name: 'Pak Hendra',
        recipient_phone: '082177889900',
        street: 'Jl. Ir. H. Juanda No. 93',
        city: 'Bandung',
        province: 'Jawa Barat',
        postal_code: '40132',
        is_default: true,
      },
    ],
    created_at: '2026-09-15T09:00:00+07:00',
    updated_at: '2026-11-10T13:10:00+07:00',
  },
  {
    id: generateUuidV7(Date.parse('2026-11-18T14:25:00+07:00')),
    code: generateCustomerCode('2026-11-18T14:25:00+07:00'),
    name: 'Toko Kaos Polos Surabaya',
    phone: '087855443322',
    email: 'order@kaospolossby.com',
    category: 'retail',
    status: 'active',
    notes: 'Pengiriman via ekspedisi kargo darat.',
    addresses: [
      {
        id: 'addr-501',
        label: 'Toko Pusat',
        recipient_name: 'Hendra Gunawan',
        recipient_phone: '087855443322',
        street: 'Jl. Tunjungan No. 54',
        city: 'Surabaya',
        province: 'Jawa Timur',
        postal_code: '60275',
        is_default: true,
      },
    ],
    created_at: '2026-11-18T14:25:00+07:00',
    updated_at: '2026-12-04T10:00:00+07:00',
  },
  {
    id: generateUuidV7(Date.parse('2026-08-05T15:00:00+07:00')),
    code: generateCustomerCode('2026-08-05T15:00:00+07:00'),
    name: 'UD Sumber Rezeki',
    phone: '089911223344',
    email: '',
    category: 'retail',
    status: 'blacklisted',
    notes: 'Terdapat tunggakan invoice belum lunas.',
    addresses: [
      {
        id: 'addr-601',
        label: 'Gudang',
        recipient_name: 'Joko Susilo',
        recipient_phone: '089911223344',
        street: 'Jl. Ahmad Yani No. 210',
        city: 'Semarang',
        province: 'Jawa Tengah',
        postal_code: '50241',
        is_default: true,
      },
    ],
    created_at: '2026-08-05T15:00:00+07:00',
    updated_at: '2026-10-30T17:00:00+07:00',
  },
];

const GENERATED_CITIES = [
  { city: 'Bandung', province: 'Jawa Barat', postal: '40162' },
  { city: 'Jakarta Selatan', province: 'DKI Jakarta', postal: '12930' },
  { city: 'Surabaya', province: 'Jawa Timur', postal: '60275' },
  { city: 'Semarang', province: 'Jawa Tengah', postal: '50241' },
  { city: 'Yogyakarta', province: 'DI Yogyakarta', postal: '55271' },
  { city: 'Malang', province: 'Jawa Timur', postal: '65111' },
  { city: 'Bekasi', province: 'Jawa Barat', postal: '17111' },
  { city: 'Tangerang', province: 'Banten', postal: '15111' },
] as const;

const GENERATED_CATEGORIES = ['b2b', 'community', 'retail'] as const;
const GENERATED_STATUSES = ['active', 'active', 'active', 'active', 'archived', 'blacklisted'] as const;

const GENERATED_CUSTOMERS: Customer[] = Array.from({ length: 300 - BASE_CUSTOMERS.length }, (_, idx) => {
  const num = BASE_CUSTOMERS.length + idx + 1;
  const loc = at(GENERATED_CITIES, idx % GENERATED_CITIES.length);
  const loc2 = at(GENERATED_CITIES, (idx + 3) % GENERATED_CITIES.length);
  const category = at(GENERATED_CATEGORIES, idx % GENERATED_CATEGORIES.length);
  const status = at(GENERATED_STATUSES, idx % GENERATED_STATUSES.length);
  const phoneSuffix = String(10000000 + num).padStart(8, '0');
  const isMulti = idx % 3 === 0;

  const addresses = [
    {
      id: `addr-${num}-1`,
      label: category === 'b2b' ? 'Kantor Pusat' : category === 'community' ? 'Sekretariat' : 'Rumah',
      recipient_name: `PIC Pelanggan ${num}`,
      recipient_phone: `0812${phoneSuffix}`,
      street: `Jl. Industri Raya No. ${num}`,
      city: loc.city,
      province: loc.province,
      postal_code: loc.postal,
      is_default: true,
    },
  ];

  if (isMulti) {
    addresses.push({
      id: `addr-${num}-2`,
      label: 'Gudang Cabang',
      recipient_name: `Admin Gudang ${num}`,
      recipient_phone: `0856${phoneSuffix}`,
      street: `Jl. Logistik Blok B-${num}`,
      city: loc2.city,
      province: loc2.province,
      postal_code: loc2.postal,
      is_default: false,
    });
  }

  return {
    id: generateUuidV7(Date.parse('2026-11-01T09:00:00+07:00') + idx),
    code: generateCustomerCode('2026-11-01T09:00:00+07:00'),
    name: `${category === 'b2b' ? 'PT Mitra' : category === 'community' ? 'Komunitas' : 'Toko'} Nusantara ${num}`,
    phone: `0812${phoneSuffix}`,
    email: `customer${num}@sewerp-demo.id`,
    category,
    status,
    notes: isMulti ? `Pelanggan multi-alamat #${num}` : undefined,
    addresses,
    created_at: '2026-11-01T09:00:00+07:00',
    updated_at: '2026-12-01T12:00:00+07:00',
  };
});

export const INITIAL_CUSTOMERS: readonly Customer[] = [...BASE_CUSTOMERS, ...GENERATED_CUSTOMERS];
