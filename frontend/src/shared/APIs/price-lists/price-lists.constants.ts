import { INITIAL_CUSTOMERS } from '../customers/customers.constants';
import { at } from '@/shared/utils/at';
import { generatePriceListCode } from '@/shared/utils/priceListCode';
import type { PriceList, PriceListDetailItem } from './price-lists.types';

export const PRICE_LIST_DEFAULT_PAGE_SIZE = 10;
export const PRICE_LIST_PAGE_SIZE_OPTIONS = [10, 20, 50, 100] as const;

// Minimal valid SVG data URI for constant mockup preview
const SAMPLE_WEBP_DATA_URL =
  'data:image/svg+xml;utf8,' +
  encodeURIComponent(
    '<svg xmlns="http://www.w3.org/2000/svg" width="480" height="320" viewBox="0 0 480 320"><rect width="480" height="320" fill="#eaf3e6"/><rect x="40" y="30" width="400" height="260" rx="20" fill="#ffffff" stroke="#3f6f34" stroke-width="4"/><text x="240" y="150" font-family="sans-serif" font-size="22" font-weight="bold" fill="#131b14" text-anchor="middle">Mockup Kaos Combed 30s</text><text x="240" y="185" font-family="sans-serif" font-size="14" fill="#435246" text-anchor="middle">SewERP Sample WEBP Preview</text></svg>'
  );

const SAMPLE_PDF_DATA_URL =
  'data:application/pdf;base64,JVBERi0xLjQKMSAwIG9iago8PCAvVHlwZSAvQ2F0YWxvZyAvUGFnZXMgMiAwIFIgPj4KZW5kb2JqCg==';

const AVAILABLE_CUSTOMERS = INITIAL_CUSTOMERS.slice(0, 8);
const PRIMARY_CUSTOMER = at(AVAILABLE_CUSTOMERS, 0);
const SECONDARY_CUSTOMER = at(AVAILABLE_CUSTOMERS, 1);

const LARGE_DETAIL_ITEMS: PriceListDetailItem[] = Array.from({ length: 14 }, (_, idx) => {
  const basePrice = 75000 + idx * 5000;
  return {
    id: `pli-large-${idx + 1}`,
    sku: `MJG-ITEM-${String(idx + 1).padStart(2, '0')}`,
    item_name:
      idx === 0
        ? 'Kaos Combed 30s Reguler'
        : idx === 1
          ? 'Polo Lacoste CVC 24s'
          : `Seragam Kerja Custom Batch #${idx + 1}`,
    duration_days: 0,
    tiers: [
      { min_qty: 1, unit_price: basePrice },
      { min_qty: 12, unit_price: basePrice - 3000 },
      { min_qty: 24, unit_price: basePrice - 6000 },
    ],
    description: `Jahitan rantai standar ekspor, finishing steam & packing plastik satuan (seri #${idx + 1}).`,
    mockups:
      idx % 3 === 0
        ? [
            {
              file_name: `mockup-item-${idx + 1}.webp`,
              mime_type: 'image/webp',
              url: SAMPLE_WEBP_DATA_URL,
              size_bytes: 42800,
            },
            {
              file_name: `spec-sheet-${idx + 1}.pdf`,
              mime_type: 'application/pdf',
              url: SAMPLE_PDF_DATA_URL,
              size_bytes: 128400,
            },
          ]
        : idx % 3 === 1
          ? [
              {
                file_name: `spec-sheet-${idx + 1}.pdf`,
                mime_type: 'application/pdf',
                url: SAMPLE_PDF_DATA_URL,
                size_bytes: 128400,
              },
            ]
          : [],
    surcharge_ids:
      idx % 2 === 0
        ? [
            '019a1000-0000-7000-8000-000000000001',
            '019a1000-0000-7000-8000-000000000002',
            '019a1000-0000-7000-8000-000000000006',
          ]
        : [
            '019a1000-0000-7000-8000-000000000001',
            '019a1000-0000-7000-8000-000000000003',
            '019a1000-0000-7000-8000-000000000007',
          ],
  };
});

const BASE_PRICE_LISTS: PriceList[] = [
  {
    id: 'pl-001',
    code: generatePriceListCode(new Date('2026-11-05T09:00:00+07:00')),
    name: 'Daftar Harga Seragam Q4 2026',
    customer_id: PRIMARY_CUSTOMER.id,
    customer_name: PRIMARY_CUSTOMER.name,
    customer_code: PRIMARY_CUSTOMER.code,
    description: 'Kontrak harga pengadaan seragam & kaos event Q4 untuk PT Maju Jaya Garment.',
    status: 'active',
    items: LARGE_DETAIL_ITEMS,
    created_at: '2026-11-05T09:00:00+07:00',
    updated_at: '2026-12-01T10:30:00+07:00',
  },
  {
    id: 'pl-002',
    code: generatePriceListCode(new Date('2026-11-12T11:00:00+07:00')),
    name: 'Harga Jersey Lari Nusantara 2026',
    customer_id: SECONDARY_CUSTOMER.id,
    customer_name: SECONDARY_CUSTOMER.name,
    customer_code: SECONDARY_CUSTOMER.code,
    description: 'Paket jersey dry-fit full printing sublimasi untuk event lari kuartalan.',
    status: 'active',
    items: [
      {
        id: 'pli-201',
        sku: 'KLN-DRY-01',
        item_name: 'Jersey Running Dry-Fit Milano',
        duration_days: 0,
        tiers: [
          { min_qty: 1, unit_price: 95000 },
          { min_qty: 50, unit_price: 90000 },
        ],
        description: 'Kain Dry-Fit Milano anti-UV, jahitan flatlock, sublimasi full color.',
        mockups: [
          {
            file_name: 'jersey-milano.webp',
            mime_type: 'image/webp',
            url: SAMPLE_WEBP_DATA_URL,
            size_bytes: 51200,
          },
        ],
        surcharge_ids: [
          '019a1000-0000-7000-8000-000000000001',
          '019a1000-0000-7000-8000-000000000002',
          '019a1000-0000-7000-8000-000000000006',
        ],
      },
      {
        id: 'pli-202',
        sku: 'KLN-DRY-02',
        item_name: 'Singlet Marathon Pro',
        duration_days: 0,
        tiers: [
          { min_qty: 1, unit_price: 82000 },
          { min_qty: 30, unit_price: 78000 },
        ],
        description: 'Bahan ringan berpori dengan reflective tape di bagian belakang.',
        mockups: [],
        surcharge_ids: ['019a1000-0000-7000-8000-000000000001', '019a1000-0000-7000-8000-000000000007'],
      },
    ],
    created_at: '2026-11-12T11:00:00+07:00',
    updated_at: '2026-11-30T15:00:00+07:00',
  },
];

const GENERATED_PRICE_LISTS: PriceList[] = Array.from({ length: 23 }, (_, idx) => {
  const num = idx + 3;
  const cust = at(AVAILABLE_CUSTOMERS, idx % AVAILABLE_CUSTOMERS.length);
  const isArchived = idx % 6 === 5;
  return {
    id: `pl-${String(num).padStart(3, '0')}`,
    code: generatePriceListCode(new Date(Date.parse('2026-10-01T08:00:00+07:00') + idx * 86400000)),
    name: `Daftar Harga Paket ${num} — ${cust.name.split(' ').slice(0, 2).join(' ')}`,
    customer_id: cust.id,
    customer_name: cust.name,
    customer_code: cust.code,
    description: `Daftar harga standar produksi konveksi paket #${num}.`,
    status: isArchived ? 'archived' : 'active',
    items: [
      {
        id: `pli-gen-${num}-1`,
        sku: `GEN-${num}-01`,
        item_name: `Kaos Custom Seri ${num}`,
        duration_days: 0,
        tiers: [
          { min_qty: 1, unit_price: 68000 + (idx % 5) * 7500 },
          { min_qty: 20, unit_price: 68000 + (idx % 5) * 7500 - 2500 },
        ],
        description: `Cotton Combed 30s sablon plastisol 2 sisi untuk paket #${num}.`,
        mockups:
          idx % 2 === 0
            ? [
                {
                  file_name: `mockup-paket-${num}.webp`,
                  mime_type: 'image/webp',
                  url: SAMPLE_WEBP_DATA_URL,
                  size_bytes: 38400,
                },
              ]
            : [],
        surcharge_ids: idx % 3 === 0 ? ['019a1000-0000-7000-8000-000000000001'] : [],
      },
    ],
    created_at: '2026-10-15T08:00:00+07:00',
    updated_at: '2026-12-02T09:00:00+07:00',
  };
});

export const INITIAL_PRICE_LISTS: readonly PriceList[] = [...BASE_PRICE_LISTS, ...GENERATED_PRICE_LISTS];
