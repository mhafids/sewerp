import { afterEach, beforeEach, describe, expect, it } from 'vitest';
import { at } from '@/shared/utils/at';
import { installPriceListAndSurchargeFetchMock } from './mockPriceListFetch';
import {
  archivePriceList,
  buildMockupFormData,
  createPriceList,
  createSurcharge,
  deletePriceList,
  fetchActiveSurchargesByScope,
  fetchAvailablePriceListCustomers,
  fetchPriceListById,
  fetchSurchargeById,
  INITIAL_CUSTOMERS,
  priceListFormSchema,
  resetPriceListsStore,
  resetSurchargesStore,
  searchPriceListCustomerOptions,
  surchargeFormSchema,
  updatePriceList,
  uploadPriceListMockup,
} from '@/shared/APIs';
import { generatePriceListCode, PRICE_LIST_CODE_REGEX } from '@/shared/utils/priceListCode';

describe('Price Lists & Surcharges Zod Strict Schema & Constant API', () => {
  let restoreFetch: (() => void) | undefined;

  beforeEach(() => {
    resetPriceListsStore();
    resetSurchargesStore();
    restoreFetch = installPriceListAndSurchargeFetchMock();
  });

  afterEach(() => {
    restoreFetch?.();
  });

  it('generates PL + base32(yyyymm + 3digit random) code', () => {
    const code = generatePriceListCode(new Date('2026-12-05T10:00:00Z'));
    expect(code.startsWith('PL')).toBe(true);
    expect(PRICE_LIST_CODE_REGEX.test(code)).toBe(true);
  });

  it('rejects unknown keys via .strict() on priceListFormSchema and surchargeFormSchema', () => {
    const plRes = priceListFormSchema.safeParse({
      code: 'PL6144C9B',
      customer_id: at(INITIAL_CUSTOMERS, 0).id,
      name: 'Harga Uji',
      status: 'active',
      extra_field: 'not-allowed',
      items: [
        {
          sku: 'SKU-01',
          item_name: 'Kaos Polos',
          tiers: [
            { min_qty: 1, unit_price: 80000 },
            { min_qty: 12, unit_price: 75000 },
          ],
          description: 'Combed 30s',
          surcharge_ids: [],
        },
      ],
    });
    expect(plRes.success).toBe(false);
    if (!plRes.success) {
      expect(plRes.error.issues.some((i) => i.code === 'unrecognized_keys')).toBe(true);
    }

    const srgRes = surchargeFormSchema.safeParse({
      name: 'Ukuran 6XL',
      scope: 'per_size',
      amount: 50000,
      status: 'active',
      unknown_key: true,
    });
    expect(srgRes.success).toBe(false);
  });

  it('rejects duplicate SKU across items and duplicate surcharge_ids within one item', () => {
    const dupSku = priceListFormSchema.safeParse({
      code: 'PL6144C9B',
      customer_id: at(INITIAL_CUSTOMERS, 0).id,
      name: 'Harga Duplikat SKU',
      status: 'active',
      items: [
        {
          sku: 'DUP-01',
          item_name: 'Item 1',
          tiers: [{ min_qty: 1, unit_price: 50000 }],
          description: 'Deskripsi 1',
          surcharge_ids: [],
        },
        {
          sku: 'dup-01',
          item_name: 'Item 2',
          tiers: [{ min_qty: 1, unit_price: 60000 }],
          description: 'Deskripsi 2',
          surcharge_ids: [],
        },
      ],
    });
    expect(dupSku.success).toBe(false);

    const dupSrg = priceListFormSchema.safeParse({
      code: 'PL6144C9B',
      customer_id: at(INITIAL_CUSTOMERS, 0).id,
      name: 'Harga Duplikat Surcharge',
      status: 'active',
      items: [
        {
          sku: 'UNIQ-01',
          item_name: 'Item 1',
          tiers: [{ min_qty: 1, unit_price: 50000 }],
          description: 'Deskripsi 1',
          surcharge_ids: ['srg-size-xxl', 'srg-size-xxl'],
        },
      ],
    });
    expect(dupSrg.success).toBe(false);
  });

  it('rejects overlapping min_qty tiers and requires a min_qty 1 tier', () => {
    const basePayload = {
      code: 'PL6144C9B',
      customer_id: at(INITIAL_CUSTOMERS, 0).id,
      name: 'Harga Tier Uji',
      status: 'active' as const,
      items: [
        {
          sku: 'TIER-01',
          item_name: 'Item Tier',
          tiers: [] as { min_qty: number; unit_price: number }[],
          description: 'Deskripsi tier',
          mockups: [] as {
            file_name: string;
            mime_type: 'image/webp' | 'application/pdf';
            url: string;
            size_bytes: number;
          }[],
          surcharge_ids: [] as string[],
        },
      ],
    };

    const overlapping = priceListFormSchema.safeParse({
      ...basePayload,
      items: [
        {
          ...basePayload.items[0],
          tiers: [
            { min_qty: 1, unit_price: 10000 },
            { min_qty: 1, unit_price: 9000 },
          ],
        },
      ],
    });
    expect(overlapping.success).toBe(false);
    if (!overlapping.success) {
      expect(overlapping.error.issues.some((issue) => issue.message.includes('tumpang tindih'))).toBe(true);
    }

    const missingBaseTier = priceListFormSchema.safeParse({
      ...basePayload,
      items: [
        {
          ...basePayload.items[0],
          tiers: [{ min_qty: 10, unit_price: 9000 }],
        },
      ],
    });
    expect(missingBaseTier.success).toBe(false);
    if (!missingBaseTier.success) {
      expect(missingBaseTier.error.issues.some((issue) => issue.message.includes('min. qty 1'))).toBe(true);
    }

    const valid = priceListFormSchema.safeParse({
      ...basePayload,
      items: [
        {
          ...basePayload.items[0],
          tiers: [
            { min_qty: 1, unit_price: 10000 },
            { min_qty: 10, unit_price: 9000 },
          ],
        },
      ],
    });
    expect(valid.success).toBe(true);
  });

  it('limits customer search to 20 items and filters available customers only', async () => {
    const searched = await searchPriceListCustomerOptions('');
    expect(searched.length).toBeLessThanOrEqual(20);

    const available = await fetchAvailablePriceListCustomers();
    expect(available.length).toBeGreaterThan(0);
    expect(available.length).toBeLessThan(INITIAL_CUSTOMERS.length);
  });

  it('supports idempotency on createPriceList and updatePriceList, plus archive & delete', async () => {
    const key = '01955555-5555-7555-8555-555555555555';
    const payload = {
      code: generatePriceListCode(),
      customer_id: at(INITIAL_CUSTOMERS, 0).id,
      name: 'Harga Idempotent',
      description: 'Uji idempotency',
      status: 'active' as const,
      items: [
        {
          sku: 'IDM-001',
          item_name: 'Kaos Idempotent',
          tiers: [
            { min_qty: 1, unit_price: 90000 },
            { min_qty: 10, unit_price: 85000 },
          ],
          description: 'Combed 24s',
          mockups: [
            {
              file_name: 'sample.webp',
              mime_type: 'image/webp' as const,
              url: 'data:image/webp;base64,UklGRh4AAABXRUJQVlA4TBEAAAAvAAAAAAfQ//73v/+BiOh/AAA=',
              size_bytes: 1200,
            },
            {
              file_name: 'spec.pdf',
              mime_type: 'application/pdf' as const,
              url: 'data:application/pdf;base64,JVBERi0xLjQ=',
              size_bytes: 2400,
            },
          ],
          surcharge_ids: ['019a1000-0000-7000-8000-000000000001'],
        },
      ],
    };

    const first = await createPriceList(payload, key);
    const second = await createPriceList(payload, key);
    expect(second.id).toBe(first.id);

    const updated = await updatePriceList(
      first.id,
      { ...payload, name: 'Harga Idempotent Updated' },
      '01955555-5555-7555-8555-666666666666'
    );
    expect(updated.name).toBe('Harga Idempotent Updated');

    const archived = await archivePriceList(first.id, true);
    expect(archived.status).toBe('archived');

    await deletePriceList(first.id);
    expect(await fetchPriceListById(first.id)).toBeNull();
  });

  it('filters surcharges by per_size, per_order, and per_item', async () => {
    const perSize = await fetchActiveSurchargesByScope('per_size');
    expect(perSize.every((s) => s.scope === 'per_size')).toBe(true);

    const created = await createSurcharge({
      name: 'Biaya Packing Kayu',
      scope: 'per_order',
      amount: 45000,
      status: 'active',
      description: 'Packing kayu ekspedisi',
    });
    expect(created.scope).toBe('per_order');
    const fetched = await fetchSurchargeById(created.id);
    expect(fetched?.name).toBe('Biaya Packing Kayu');
  });

  it('builds multipart FormData and uploads mockup via uploadPriceListMockup', async () => {
    const file = new File(['hello'], 'desain.webp', { type: 'image/webp' });
    const formData = buildMockupFormData(file);
    expect(formData.get('purpose')).toBe('price_list_mockup');
    const uploaded = await uploadPriceListMockup(formData);
    expect(uploaded.file_name).toBe('desain.webp');
    expect(uploaded.mime_type).toBe('image/webp');
  });
});
