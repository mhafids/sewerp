import { beforeEach, describe, expect, it, vi } from 'vitest';
import { at } from '@/shared/utils/at';
import {
  completeOrder,
  createOrder,
  fetchAvailableOrderCustomers,
  fetchCustomerPriceLists,
  fetchOrderById,
  fetchOrderCouriers,
  fetchOrders,
  INITIAL_CUSTOMERS,
  orderFormSchema,
  orderPaymentSchema,
  orderShipSchema,
  payOrder,
  processOrderToPayment,
  searchOrderCustomers,
  shipOrder,
  submitOrderQc,
  updateOrder,
  type OrderRecord,
} from '@/shared/APIs';
import { apiClient } from '@/shared/APIs/client';
import { API_ENDPOINTS } from '@/shared/APIs/endpoints';
import { ProblemDetailsException } from '@/shared/APIs/types';
import { generateTrOrderCode, TR_ORDER_CODE_REGEX } from '@/shared/utils/orderCode';

vi.mock('@/shared/APIs/client', async (importOriginal) => {
  const actual = await importOriginal<typeof import('@/shared/APIs/client')>();
  return { ...actual, apiClient: vi.fn() };
});

const apiClientMock = vi.mocked(apiClient);

function makeOrder(overrides: Partial<OrderRecord> = {}): OrderRecord {
  const customer = at(INITIAL_CUSTOMERS, 0);
  const now = '2026-12-01T08:00:00.000Z';
  return {
    id: 'ord-1',
    code: 'TR20261201A0001',
    name: 'Order Uji',
    customer_id: customer.id,
    customer_name: customer.name,
    customer_code: customer.code,
    shipping_fee: 0,
    per_order_surcharge_ids: [],
    items: [],
    subtotal_items: 100_000,
    total_per_order_surcharges: 0,
    grand_total: 100_000,
    paid_amount: 0,
    status: 'draft',
    is_archived: false,
    qc_ready: false,
    payment_logs: [],
    status_logs: [],
    created_at: now,
    updated_at: now,
    ...overrides,
  };
}

const validInput = {
  customer_id: at(INITIAL_CUSTOMERS, 0).id,
  name: 'Order Uji',
  deadline: '2026-12-31',
  shipping_fee: 0,
  per_order_surcharge_ids: [],
  items: [
    {
      product_name: 'Kaos Polo',
      description: 'Lacoste CVC 24s',
      mockups: [],
      per_item_surcharge_ids: [],
      sizes: [{ size: 'L' as const, qty: 5, unit_price: 20_000, per_size_surcharge_ids: [] }],
    },
  ],
};

describe('Orders Zod Strict Schema & API wrappers', () => {
  beforeEach(() => {
    apiClientMock.mockReset();
  });

  it('generates TR + Base32(YYYYMMDD + 1digit seq + 5digit random) code', () => {
    const code = generateTrOrderCode('2026-12-07T10:00:00Z', 3, 12345);
    expect(code.startsWith('TR')).toBe(true);
    expect(TR_ORDER_CODE_REGEX.test(code)).toBe(true);
  });

  it('rejects unknown keys via .strict() on orderFormSchema, orderShipSchema, and orderPaymentSchema', () => {
    const formRes = orderFormSchema.safeParse({
      ...validInput,
      extra_field: 'not-allowed',
    });
    expect(formRes.success).toBe(false);

    const shipRes = orderShipSchema.safeParse({
      courier_id: 'c1',
      weight_grams: 1000,
      length_cm: 30,
      width_cm: 20,
      height_cm: 10,
      tracking_number: 'JNE12345',
      receipt_photos: [],
    });
    expect(shipRes.success).toBe(false); // min 1 receipt photo

    const payRes = orderPaymentSchema.safeParse({
      scheme: 'dp',
      payment_gateway_id: 'gw-manual-bca',
    });
    expect(payRes.success).toBe(false); // dp_percent required when scheme === 'dp'
  });

  it('limits customer lookup and fetches available order customers from expected endpoints', async () => {
    const lookup = Array.from({ length: 20 }, (_, i) => ({
      id: `c-${i}`,
      code: `C${i}`,
      name: `Customer ${i}`,
      phone: '081234567890',
      category: 'b2b',
      status: 'active',
    }));
    apiClientMock.mockResolvedValueOnce({ data: lookup } as never);
    apiClientMock.mockResolvedValueOnce({ data: [{ id: 'c-1', code: 'C1', name: 'Customer 1' }] } as never);

    const searched = await searchOrderCustomers('  ');
    expect(searched).toHaveLength(20);
    expect(at(apiClientMock.mock.calls, 0)?.[0]).toBe(API_ENDPOINTS.CUSTOMERS_SEARCH);

    const available = await fetchAvailableOrderCustomers();
    expect(available).toEqual([{ id: 'c-1', code: 'C1', name: 'Customer 1' }]);
    expect(at(apiClientMock.mock.calls, 1)?.[0]).toBe(API_ENDPOINTS.ORDERS_AVAILABLE_CUSTOMERS);
  });

  it('passes idempotency keys on create/update and validates input before calling the API', async () => {
    const order = makeOrder();
    apiClientMock.mockResolvedValue({ data: order } as never);

    const first = await createOrder(validInput, 'idem-key-1');
    const second = await createOrder(validInput, 'idem-key-1');
    expect(first.id).toBe(second.id);
    expect(apiClientMock).toHaveBeenCalledTimes(2);
    expect(at(apiClientMock.mock.calls, 0)?.[0]).toBe(API_ENDPOINTS.ORDERS);
    expect(at(apiClientMock.mock.calls, 0)?.[1]?.headers).toEqual({ 'Idempotency-Key': 'idem-key-1' });
    expect(at(apiClientMock.mock.calls, 0)?.[1]?.method).toBe('POST');

    const updated = await updateOrder(order.id, validInput, 'idem-upd-1');
    expect(updated.id).toBe(order.id);
    expect(at(apiClientMock.mock.calls, 2)?.[0]).toBe(API_ENDPOINTS.ORDER_DETAIL(order.id));
    expect(at(apiClientMock.mock.calls, 2)?.[1]?.headers).toEqual({ 'Idempotency-Key': 'idem-upd-1' });

    await expect(createOrder({ ...validInput, deadline: '' })).rejects.toBeInstanceOf(ProblemDetailsException);
    expect(apiClientMock).toHaveBeenCalledTimes(3);
  });

  it('drives the order lifecycle through validated API calls', async () => {
    let order = makeOrder();
    apiClientMock.mockImplementation(async (url, options) => {
      const method = options?.method ?? 'GET';
      if (url === API_ENDPOINTS.ORDERS && method === 'POST') {
        return { data: order } as never;
      }
      if (url === API_ENDPOINTS.ORDER_PROCESS(order.id) && method === 'POST') {
        order = { ...order, status: 'waiting-payment' };
        return { data: order } as never;
      }
      if (url === API_ENDPOINTS.ORDER_PAY(order.id) && method === 'POST') {
        const body = JSON.parse(String(options?.body));
        const amount =
          body.scheme === 'dp'
            ? Math.round((order.grand_total * (body.dp_percent ?? 50)) / 100)
            : Math.max(0, order.grand_total - order.paid_amount);
        order = {
          ...order,
          status: 'process',
          paid_amount: order.paid_amount + amount,
          payment_logs: [
            ...order.payment_logs,
            {
              id: `pay-${order.payment_logs.length + 1}`,
              scheme: body.scheme,
              dp_percent: body.dp_percent,
              amount,
              gateway_fee: 0,
              total_paid: amount,
              payment_gateway_id: body.payment_gateway_id,
              payment_gateway_name: 'Gateway',
              payment_channel_type: 'bank_transfer',
              status: 'paid',
              paid_at: '2026-12-01T09:00:00.000Z',
            },
          ],
        };
        return { data: order } as never;
      }
      if (url === API_ENDPOINTS.ORDER_QC(order.id) && method === 'PATCH') {
        order = { ...order, qc_ready: true };
        return { data: order } as never;
      }
      if (url === API_ENDPOINTS.ORDER_SHIP(order.id) && method === 'POST') {
        order = { ...order, status: 'shipment' };
        return { data: order } as never;
      }
      if (url === API_ENDPOINTS.ORDER_COMPLETE(order.id) && method === 'POST') {
        if (order.paid_amount < order.grand_total) {
          throw new ProblemDetailsException({
            title: 'Tagihan Belum Lunas',
            status: 409,
            detail: 'Order belum dapat diselesaikan.',
          });
        }
        order = { ...order, status: 'completed' };
        return { data: order } as never;
      }
      if (url === API_ENDPOINTS.COURIERS_SEARCH) {
        return { data: [{ id: 'courier-1', code: 'JNE', name: 'JNE' }] } as never;
      }
      if (url === API_ENDPOINTS.ORDER_DETAIL(order.id) && method === 'GET') {
        return { data: order } as never;
      }
      if (url === API_ENDPOINTS.ORDERS) {
        return { data: Array.from({ length: 10 }, (_, i) => makeOrder({ id: `ord-${i}` })) } as never;
      }
      if (url === API_ENDPOINTS.PRICE_LISTS_SEARCH) {
        return { data: [{ id: 'pl-1', status: 'active' }] } as never;
      }
      if (url === `${API_ENDPOINTS.PRICE_LISTS}/pl-1`) {
        return { data: { id: 'pl-1', status: 'active' } } as never;
      }
      throw new Error(`Unexpected API call: ${method} ${url}`);
    });

    const created = await createOrder(validInput);
    const waiting = await processOrderToPayment(created.id);
    expect(waiting.status).toBe('waiting-payment');

    const afterDp = await payOrder(created.id, {
      scheme: 'dp',
      dp_percent: 50,
      payment_gateway_id: 'gw-manual-bca',
      reference_no: 'TRF-001',
    });
    expect(afterDp.status).toBe('process');
    expect(afterDp.paid_amount).toBe(Math.round(afterDp.grand_total * 0.5));

    const afterQc = await submitOrderQc(created.id, { qc_ready: true });
    expect(afterQc.qc_ready).toBe(true);

    const couriers = await fetchOrderCouriers();
    const afterShip = await shipOrder(created.id, {
      courier_id: at(couriers, 0).id,
      weight_grams: 2500,
      length_cm: 40,
      width_cm: 30,
      height_cm: 20,
      tracking_number: 'JNE99887766',
      receipt_photos: [
        {
          file_name: 'resi.webp',
          mime_type: 'image/webp',
          url: 'data:image/webp;base64,AA==',
          size_bytes: 1024,
        },
      ],
    });
    expect(afterShip.status).toBe('shipment');

    await expect(completeOrder(created.id)).rejects.toBeInstanceOf(ProblemDetailsException);

    const afterSettlement = await payOrder(created.id, {
      scheme: 'cash',
      payment_gateway_id: 'gw-belibayar-qris',
      gateway_reference: 'byr-123',
    });
    expect(afterSettlement.paid_amount).toBe(afterSettlement.grand_total);
    expect(afterSettlement.payment_logs.length).toBe(2);

    const completed = await completeOrder(created.id);
    expect(completed.status).toBe('completed');

    const fetched = await fetchOrderById(created.id);
    expect(fetched?.status).toBe('completed');

    const list = await fetchOrders({ page: 1, per_page: 10 });
    expect(list.data.length).toBe(10);

    const pls = await fetchCustomerPriceLists(at(INITIAL_CUSTOMERS, 0).id);
    expect(pls.length).toBeGreaterThan(0);
  });
});
