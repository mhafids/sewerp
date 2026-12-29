import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { at } from '@/shared/utils/at';
import {
  belibayarLinkPayloadSchema,
  belibayarPaymentPayloadSchema,
  calculateGatewayFee,
  createBelibayarPayment,
  fetchPaymentGateways,
  recordPayment,
  recordPaymentPayloadSchema,
  standardPerPageSchema,
  updatePaymentGatewayFee,
  updatePaymentGatewayStatus,
  voidPayment,
  voidPaymentPayloadSchema,
} from '@/shared/APIs';

const VALID_PHOTO = {
  asset_id: 'asset-001',
  file_name: 'bukti-transfer.webp',
  mime_type: 'image/webp' as const,
  url: '/api/v1/supporting/assets/asset-001/view',
  size_bytes: 120_000,
};

describe('Billing, Belibayar & Payment Gateway — Positive, Negative & Security Tests', () => {
  beforeEach(() => {
    if (typeof globalThis.localStorage === 'undefined') {
      const store = new Map<string, string>();
      Object.defineProperty(globalThis, 'localStorage', {
        configurable: true,
        value: {
          getItem: (k: string) => store.get(k) ?? null,
          setItem: (k: string, v: string) => void store.set(k, String(v)),
          removeItem: (k: string) => void store.delete(k),
          clear: () => store.clear(),
          key: (i: number) => Array.from(store.keys())[i] ?? null,
          get length() {
            return store.size;
          },
        },
      });
    }
    localStorage.clear();
    vi.restoreAllMocks();
  });

  afterEach(() => {
    vi.restoreAllMocks();
  });

  // --- POSITIVE SCENARIOS ---
  it('accepts valid manual_transfer with exact 1 photo and sends Idempotency-Key', async () => {
    const fetchSpy = vi.spyOn(globalThis, 'fetch').mockResolvedValueOnce(
      new Response(JSON.stringify({ data: { id: 'pay-001' } }), {
        status: 201,
        headers: { 'Content-Type': 'application/json' },
      })
    );

    const res = await recordPayment({
      order_id: 'ord-001',
      amount: 250000,
      payment_method: 'manual_transfer',
      payment_date: '2026-12-06',
      reference_number: 'TRF-BCA-001',
      proof_photos: [VALID_PHOTO],
    });

    expect(res.id).toBe('pay-001');
    const [, init] = at(fetchSpy.mock.calls, 0);
    const headers = init?.headers as Headers;
    expect(headers.get('Idempotency-Key')).toBeTruthy();
  });

  it('accepts valid cash payment without photo', () => {
    const parsed = recordPaymentPayloadSchema.safeParse({
      order_id: 'ord-002',
      amount: 100000,
      payment_method: 'cash',
      payment_date: '2026-12-06',
    });
    expect(parsed.success).toBe(true);
  });

  it('calculates flat, percentage and mixed gateway fees accurately', () => {
    expect(calculateGatewayFee(50000, { fee_type: 'flat', fee_flat: 300, fee_percent: 0 })).toEqual({
      fee: 300,
      netAmount: 49700,
    });
    expect(calculateGatewayFee(50000, { fee_type: 'percentage', fee_flat: 0, fee_percent: 0.7 })).toEqual({
      fee: 350,
      netAmount: 49650,
    });
    expect(calculateGatewayFee(50000, { fee_type: 'mixed', fee_flat: 300, fee_percent: 0.7 })).toEqual({
      fee: 650,
      netAmount: 49350,
    });
  });

  it('creates a Belibayar payment through the backend endpoint', async () => {
    const fetchSpy = vi.spyOn(globalThis, 'fetch').mockResolvedValueOnce(
      new Response(
        JSON.stringify({
          data: {
            id: 'pay-byr-1',
            order_id: 'ord-1',
            amount: 50000,
            gateway_fee: 650,
            gateway_status: 'pending',
            gateway_reference: 'byr-ref-1',
            status: 'recorded',
          },
        }),
        { status: 201, headers: { 'Content-Type': 'application/json' } }
      )
    );

    const payment = await createBelibayarPayment(
      {
        order_id: 'ord-1',
        gateway_id: 'gw-byr-qris',
        amount: 50000,
        expires_in_minutes: 1440,
      },
      'idem-001'
    );

    expect(payment.gateway_status).toBe('pending');
    const [url, init] = at(fetchSpy.mock.calls, 0);
    expect(String(url)).toContain('/api/v1/billing/belibayar/payments');
    expect((init?.headers as Headers).get('Idempotency-Key')).toBe('idem-001');
  });

  // --- NEGATIVE SCENARIOS ---
  it('rejects manual_transfer with 0 photos and > 1 photos', () => {
    const zeroPhotos = recordPaymentPayloadSchema.safeParse({
      order_id: 'ord-001',
      amount: 50000,
      payment_method: 'manual_transfer',
      payment_date: '2026-12-06',
      proof_photos: [],
    });
    expect(zeroPhotos.success).toBe(false);

    const twoPhotos = recordPaymentPayloadSchema.safeParse({
      order_id: 'ord-001',
      amount: 50000,
      payment_method: 'manual_transfer',
      payment_date: '2026-12-06',
      proof_photos: [VALID_PHOTO, { ...VALID_PHOTO, asset_id: 'asset-002' }],
    });
    expect(twoPhotos.success).toBe(false);
  });

  it('rejects invalid amount, invalid calendar date, short void reason, and non-standard per_page', async () => {
    expect(
      recordPaymentPayloadSchema.safeParse({
        order_id: 'ord-1',
        amount: 0,
        payment_method: 'cash',
        payment_date: '2026-12-06',
      }).success
    ).toBe(false);

    expect(
      recordPaymentPayloadSchema.safeParse({
        order_id: 'ord-1',
        amount: 10000,
        payment_method: 'cash',
        payment_date: '2026-02-31',
      }).success
    ).toBe(false);

    expect(voidPaymentPayloadSchema.safeParse({ reason: 'abc' }).success).toBe(false);
    await expect(voidPayment('pay-1', { reason: 'abc' })).rejects.toThrow();

    expect(standardPerPageSchema.safeParse(999).success).toBe(false);
    expect(standardPerPageSchema.safeParse(20).success).toBe(true);
  });

  it('rejects invalid Belibayar payment and payment-link payloads', () => {
    expect(
      belibayarPaymentPayloadSchema.safeParse({
        order_id: 'ord-1',
        gateway_id: 'gw-1',
        amount: 0,
      }).success
    ).toBe(false);

    expect(belibayarLinkPayloadSchema.safeParse({ amount: 1000 }).success).toBe(false);
    expect(belibayarLinkPayloadSchema.safeParse({ amount: 50000 }).success).toBe(true);
  });

  // --- SECURITY SCENARIOS ---
  it('rejects unknown/mass-assignment fields via Zod .strict()', () => {
    const massAssignment = recordPaymentPayloadSchema.safeParse({
      order_id: 'ord-1',
      amount: 50000,
      payment_method: 'cash',
      payment_date: '2026-12-06',
      status: 'verified',
      is_verified: true,
    });
    expect(massAssignment.success).toBe(false);
  });

  it('rejects XSS / script injection patterns in text inputs', () => {
    const xssRef = recordPaymentPayloadSchema.safeParse({
      order_id: 'ord-1',
      amount: 50000,
      payment_method: 'cash',
      payment_date: '2026-12-06',
      reference_number: '<script>alert(1)</script>',
    });
    expect(xssRef.success).toBe(false);

    const xssVoid = voidPaymentPayloadSchema.safeParse({
      reason: 'javascript:alert(document.cookie)',
    });
    expect(xssVoid.success).toBe(false);
  });

  it('supports Payment Gateways list (10/20/50/100), status toggle and fee update', async () => {
    const fetchSpy = vi
      .spyOn(globalThis, 'fetch')
      .mockResolvedValueOnce(
        new Response(JSON.stringify({ data: [], meta: { page: 1, per_page: 50, total: 0, total_pages: 1 } }), {
          status: 200,
          headers: { 'Content-Type': 'application/json' },
        })
      )
      .mockResolvedValueOnce(
        new Response(
          JSON.stringify({
            data: { id: 'gw-1', name: 'QRIS', status: 'inactive' },
          }),
          { status: 200, headers: { 'Content-Type': 'application/json' } }
        )
      )
      .mockResolvedValueOnce(
        new Response(
          JSON.stringify({
            data: { id: 'gw-1', name: 'QRIS', fee_type: 'flat', fee_flat: 500, fee_bearer: 'customer' },
          }),
          { status: 200, headers: { 'Content-Type': 'application/json' } }
        )
      );

    await fetchPaymentGateways({ page: 1, per_page: 50, channel_type: 'qris', status: 'active' });
    const [listUrl] = at(fetchSpy.mock.calls, 0);
    expect(String(listUrl)).toContain('per_page=50');
    expect(String(listUrl)).toContain('channel_type=qris');

    const updated = await updatePaymentGatewayStatus('gw-1', { status: 'inactive' });
    expect(updated.status).toBe('inactive');

    const feeUpdated = await updatePaymentGatewayFee('gw-1', {
      fee_type: 'flat',
      fee_flat: 500,
      fee_bearer: 'customer',
    });
    expect(feeUpdated.fee_flat).toBe(500);
    expect(String(at(fetchSpy.mock.calls, 2)[0])).toContain('/payment-gateways/gw-1/fee');
  });
});
