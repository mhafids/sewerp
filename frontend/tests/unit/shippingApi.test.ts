import { afterEach, describe, expect, it, vi } from 'vitest';
import {
  ProblemDetailsException,
  fetchShippingRates,
  fetchShippingTracking,
  type ShippingRatesResponse,
} from '@/shared/APIs';

function installFetchMock(
  handler: (url: string, init?: RequestInit) => Response | Promise<Response>
) {
  return vi.spyOn(globalThis, 'fetch').mockImplementation(async (input, init) => {
    const url =
      typeof input === 'string' ? input : input instanceof URL ? input.toString() : input.url;
    return handler(url, init);
  });
}

function jsonResponse(status: number, body: unknown): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { 'Content-Type': 'application/json' },
  });
}

describe('Shipping tools API (Cek Ongkir & Cek Resi)', () => {
  afterEach(() => {
    vi.restoreAllMocks();
  });

  it('posts the merged rate request and returns cheapest-first items with provider errors', async () => {
    const payload: ShippingRatesResponse = {
      items: [
        {
          provider: 'biteship',
          provider_label: 'Biteship',
          courier_code: 'jne',
          service_code: 'reg',
          courier_name: 'JNE',
          service_name: 'REG',
          price: 12000,
        },
        {
          provider: 'kalog',
          provider_label: 'KALOG',
          courier_code: 'KLG',
          service_code: 'RAIL',
          courier_name: 'KALOG',
          service_name: 'RAIL',
          price: 9000,
          weight_kg: 2,
        },
      ],
      provider_errors: [],
    };

    let captured: Record<string, unknown> | undefined;
    const spy = installFetchMock((url, init) => {
      expect(url).toBe('/api/v1/fulfillment/shipping/rates');
      expect(init?.method).toBe('POST');
      captured = JSON.parse(String(init?.body));
      return jsonResponse(200, { data: payload });
    });

    const res = await fetchShippingRates({
      weight_grams: 1500,
      length_cm: 30,
      width_cm: 20,
      height_cm: 10,
      item_value: 150000,
      destination_postal_code: 40115,
      destination_area_id: 'area-1',
      kalog_destination_code: 'dest-1',
      kalog_product_code: 'prod-1',
    });

    expect(spy).toHaveBeenCalledTimes(1);
    expect(captured).toMatchObject({
      weight_grams: 1500,
      length_cm: 30,
      width_cm: 20,
      height_cm: 10,
      item_value: 150000,
      destination_postal_code: 40115,
      destination_area_id: 'area-1',
      kalog_destination_code: 'dest-1',
      kalog_product_code: 'prod-1',
    });
    expect(res.items.map((i) => i.provider)).toEqual(['biteship', 'kalog']);
    expect(res.provider_errors).toEqual([]);
  });

  it('posts tracking number with optional courier id', async () => {
    const bodies: Array<Record<string, unknown>> = [];
    installFetchMock((url, init) => {
      expect(url).toBe('/api/v1/fulfillment/shipping/tracking');
      expect(init?.method).toBe('POST');
      bodies.push(JSON.parse(String(init?.body)));
      return jsonResponse(200, {
        data: {
          waybill_id: 'JNE123',
          status: 'DELIVERED',
          courier_code: 'jne',
          history: [],
          source: 'biteship',
        },
      });
    });

    const withoutCourier = await fetchShippingTracking({ tracking_number: 'JNE123' });
    expect(withoutCourier.waybill_id).toBe('JNE123');
    expect(withoutCourier.source).toBe('biteship');

    await fetchShippingTracking({
      tracking_number: 'KLG999',
      courier_id: '019b0000-0000-7000-8000-000000000001',
    });
    expect(bodies).toEqual([
      { tracking_number: 'JNE123' },
      {
        tracking_number: 'KLG999',
        courier_id: '019b0000-0000-7000-8000-000000000001',
      },
    ]);
  });

  it('surfaces the backend courier-not-detected detail verbatim', async () => {
    installFetchMock(() =>
      jsonResponse(422, {
        title: 'Kurir Belum Terdeteksi',
        status: 422,
        detail: 'Kurir belum terdeteksi, pilih kurir dulu',
        code: 'VALIDATION_FAILED',
      })
    );

    await expect(fetchShippingTracking({ tracking_number: 'UNKNOWN' })).rejects.toMatchObject({
      name: 'ProblemDetailsException',
      problem: {
        status: 422,
        detail: 'Kurir belum terdeteksi, pilih kurir dulu',
      },
    });
  });

  it('wraps network failures as ProblemDetailsException', async () => {
    vi.spyOn(globalThis, 'fetch').mockRejectedValue(new Error('offline'));
    await expect(fetchShippingRates({ weight_grams: 1000 })).rejects.toBeInstanceOf(
      ProblemDetailsException
    );
  });
});
