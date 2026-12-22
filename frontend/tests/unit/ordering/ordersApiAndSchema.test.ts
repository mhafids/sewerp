import { beforeEach, describe, expect, it } from 'vitest';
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
  resetOrdersStore,
  searchOrderCustomers,
  shipOrder,
  submitOrderQc,
  updateOrder,
} from '@/shared/APIs';
import { generateTrOrderCode, TR_ORDER_CODE_REGEX } from '@/shared/utils/orderCode';

describe('Orders Zod Strict Schema & Constant API', () => {
  beforeEach(() => {
    resetOrdersStore();
  });

  it('generates TR + Base32(YYYYMMDD + 1digit seq + 5digit random) code', () => {
    const code = generateTrOrderCode('2026-12-07T10:00:00Z', 3, 12345);
    expect(code.startsWith('TR')).toBe(true);
    expect(TR_ORDER_CODE_REGEX.test(code)).toBe(true);
  });

  it('rejects unknown keys via .strict() on orderFormSchema, orderShipSchema, and orderPaymentSchema', () => {
    const formRes = orderFormSchema.safeParse({
      customer_id: INITIAL_CUSTOMERS[0].id,
      name: 'Order Uji',
      shipping_fee: 20000,
      per_order_surcharge_ids: [],
      extra_field: 'not-allowed',
      items: [
        {
          product_name: 'Kaos Polos',
          description: 'Combed 30s',
          mockups: [],
          per_item_surcharge_ids: [],
          sizes: [{ size: 'M', qty: 10, unit_price: 75000, per_size_surcharge_ids: [] }],
        },
      ],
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

  it('limits customer search to max 20 and returns available customers only', async () => {
    const searched = await searchOrderCustomers('');
    expect(searched.length).toBeLessThanOrEqual(20);
    const available = await fetchAvailableOrderCustomers();
    expect(available.length).toBeGreaterThan(0);
    expect(available.length).toBeLessThanOrEqual(INITIAL_CUSTOMERS.length);
  });

  it('supports idempotency on createOrder and enforces draft-only edit', async () => {
    const input = {
      customer_id: INITIAL_CUSTOMERS[0].id,
      name: 'Order Idempotent Test',
      shipping_fee: 15000,
      per_order_surcharge_ids: [],
      items: [
        {
          product_name: 'Kaos Polo',
          description: 'Lacoste CVC 24s',
          mockups: [],
          per_item_surcharge_ids: [],
          sizes: [{ size: 'L' as const, qty: 5, unit_price: 90000, per_size_surcharge_ids: [] }],
        },
      ],
    };

    const first = await createOrder(input, 'idem-key-1');
    const second = await createOrder(input, 'idem-key-1');
    expect(first.id).toBe(second.id);
    expect(first.code).toBe(second.code);
    expect(first.status).toBe('draft');

    await processOrderToPayment(first.id, 'idem-proc-1');
    await expect(updateOrder(first.id, input, 'idem-upd-1')).rejects.toThrow();
  });

  it('enforces full workflow: draft -> waiting-payment -> process (DP) -> shipment -> reject complete if unpaid -> pay remainder with different gateway -> completed', async () => {
    const created = await createOrder({
      customer_id: INITIAL_CUSTOMERS[0].id,
      name: 'Order Full Flow',
      shipping_fee: 20000,
      per_order_surcharge_ids: [],
      items: [
        {
          product_name: 'Hoodie Fleece',
          description: 'Cotton Fleece 280gsm',
          mockups: [],
          per_item_surcharge_ids: [],
          sizes: [{ size: 'XL' as const, qty: 10, unit_price: 150000, per_size_surcharge_ids: [] }],
        },
      ],
    });

    const waiting = await processOrderToPayment(created.id);
    expect(waiting.status).toBe('waiting-payment');

    // Payment 1: DP 50% via Manual Transfer BCA
    const afterDp = await payOrder(created.id, {
      scheme: 'dp',
      dp_percent: 50,
      payment_gateway_id: 'gw-manual-bca',
      reference_no: 'TRF-001',
    });
    expect(afterDp.status).toBe('process');
    expect(afterDp.paid_amount).toBe(Math.round(afterDp.grand_total * 0.5));

    // QC Passed
    const afterQc = await submitOrderQc(created.id, { qc_ready: true });
    expect(afterQc.qc_ready).toBe(true);

    // Ship
    const couriers = await fetchOrderCouriers();
    const afterShip = await shipOrder(created.id, {
      courier_id: couriers[0].id,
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

    // Cannot complete while DP is not fully paid
    await expect(completeOrder(created.id)).rejects.toThrow();

    // Payment 2: Remaining balance via Belibayar
    const afterSettlement = await payOrder(created.id, {
      scheme: 'cash',
      payment_gateway_id: 'gw-belibayar-qris',
      gateway_reference: 'byr-123',
    });
    expect(afterSettlement.paid_amount).toBe(afterSettlement.grand_total);
    expect(afterSettlement.payment_logs.length).toBe(2);
    expect(afterSettlement.payment_logs[0].payment_gateway_id).toBe('gw-manual-bca');
    expect(afterSettlement.payment_logs[1].payment_gateway_id).toBe('gw-belibayar-qris');

    // Now complete succeeds
    const completed = await completeOrder(created.id);
    expect(completed.status).toBe('completed');

    const fetched = await fetchOrderById(created.id);
    expect(fetched?.status).toBe('completed');

    const list = await fetchOrders({ page: 1, per_page: 10 });
    expect(list.data.length).toBe(10);

    const pls = await fetchCustomerPriceLists(INITIAL_CUSTOMERS[0].id);
    expect(pls.length).toBeGreaterThan(0);
  });
});
