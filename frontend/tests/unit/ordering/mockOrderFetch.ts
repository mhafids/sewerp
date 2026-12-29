import { vi } from 'vitest';
import { at } from '@/shared/utils/at';
import { DEFAULT_SIDEBAR_CONFIG } from '@/shared/constants';
import { INITIAL_CUSTOMERS, type OrderPaymentLog, type OrderRecord } from '@/shared/APIs';

function makeOrder(overrides: Partial<OrderRecord> & Pick<OrderRecord, 'id' | 'code' | 'name'>): OrderRecord {
  const customer = at(INITIAL_CUSTOMERS, 0);
  const grandTotal = overrides.grand_total ?? 500_000;
  const paidAmount = overrides.paid_amount ?? 0;
  const now = '2026-12-01T08:00:00.000Z';
  return {
    customer_id: customer.id,
    customer_name: customer.name,
    customer_code: customer.code,
    shipping_fee: 0,
    per_order_surcharge_ids: [],
    items: [],
    subtotal_items: grandTotal,
    total_per_order_surcharges: 0,
    grand_total: grandTotal,
    paid_amount: paidAmount,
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

const ORDERS: readonly OrderRecord[] = [
  makeOrder({
    id: 'ord-001',
    code: 'TR20261201A0001',
    name: 'Order Seragam Batch #1',
    status: 'draft',
    deadline: '2026-12-31',
  }),
  makeOrder({
    id: 'ord-002',
    code: 'TR20261202A0002',
    name: 'Order Seragam Batch #2',
    status: 'waiting-payment',
    deadline: '2026-12-31',
  }),
  makeOrder({
    id: 'ord-004',
    code: 'TR20261204A0004',
    name: 'Order Seragam Batch #4',
    status: 'shipment',
    deadline: '2026-12-31',
    grand_total: 1_000_000,
    subtotal_items: 1_000_000,
    paid_amount: 500_000,
    qc_ready: true,
    payment_logs: [
      {
        id: 'pay-1',
        scheme: 'dp',
        dp_percent: 50,
        amount: 500_000,
        gateway_fee: 0,
        total_paid: 500_000,
        payment_gateway_id: 'gw-manual-bca',
        payment_gateway_name: 'Transfer Manual BCA',
        payment_channel_type: 'bank_transfer',
        status: 'paid',
        paid_at: '2026-12-04T09:00:00.000Z',
      } satisfies OrderPaymentLog,
    ],
  }),
];

export function installOrderFetchMock() {
  const spy = vi.spyOn(globalThis, 'fetch').mockImplementation(async (input, init) => {
    const rawUrl = typeof input === 'string' ? input : input instanceof URL ? input.toString() : input.url;
    const url = new URL(rawUrl, 'http://localhost');
    const path = url.pathname;
    const method = (init?.method || 'GET').toUpperCase();

    const jsonResp = (status: number, body: unknown) =>
      new Response(JSON.stringify(body), {
        status,
        headers: { 'Content-Type': 'application/json' },
      });

    if (path === '/api/v1/ordering/orders/available-customers' && method === 'GET') {
      return jsonResp(200, { data: [] });
    }

    if (path === '/api/v1/ordering/orders' && method === 'GET') {
      const q = (url.searchParams.get('search') || '').toLowerCase();
      const list = ORDERS.filter((o) => !q || o.name.toLowerCase().includes(q) || o.code.toLowerCase().includes(q));
      return jsonResp(200, {
        data: list,
        meta: { page: 1, per_page: 10, total: list.length, total_pages: 1 },
      });
    }

    if (path.startsWith('/api/v1/ordering/orders/') && method === 'GET') {
      const id = path.split('/')[5];
      const found = ORDERS.find((o) => o.id === id);
      if (!found) return jsonResp(404, { title: 'Not Found', status: 404 });
      return jsonResp(200, { data: found });
    }

    if (path === '/api/v1/iam/navigation' && method === 'GET') {
      return jsonResp(200, { data: DEFAULT_SIDEBAR_CONFIG });
    }

    if (path === '/api/v1/supporting/notifications' && method === 'GET') {
      return jsonResp(200, { data: { items: [], unread_count: 0 } });
    }

    if (path === '/api/v1/fulfillment/couriers/search' && method === 'GET') {
      return jsonResp(200, { data: [] });
    }

    if (path === '/api/v1/crm/surcharges/search' && method === 'GET') {
      return jsonResp(200, { data: [] });
    }

    if (path === '/api/v1/crm/customers/search' && method === 'GET') {
      return jsonResp(200, { data: [] });
    }

    if (path === '/api/v1/crm/price-lists/search' && method === 'GET') {
      return jsonResp(200, { data: [] });
    }

    if (path === '/api/v1/billing/payment-gateways' && method === 'GET') {
      return jsonResp(200, { data: [] });
    }

    return jsonResp(404, { title: 'Not Found', status: 404, detail: `${method} ${path}` });
  });

  return () => spy.mockRestore();
}
