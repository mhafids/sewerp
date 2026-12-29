import { vi } from 'vitest';
import { at } from '@/shared/utils/at';
import {
  INITIAL_CUSTOMERS,
  INITIAL_PRICE_LISTS,
  INITIAL_SURCHARGES,
  type PriceList,
  type Surcharge,
} from '@/shared/APIs';

export function installPriceListAndSurchargeFetchMock() {
  let priceLists: PriceList[] = INITIAL_PRICE_LISTS.map((pl) => ({
    ...pl,
    items: pl.items.map((it) => ({
      ...it,
      surcharge_ids: [...it.surcharge_ids],
      mockups: it.mockups.map((m) => ({ ...m })),
    })),
  }));
  let surcharges: Surcharge[] = INITIAL_SURCHARGES.map((s) => ({ ...s }));
  let customers = INITIAL_CUSTOMERS.map((c) => ({
    ...c,
    addresses: c.addresses.map((a) => ({ ...a })),
  }));
  const idempCache = new Map<string, { status: number; body: unknown }>();
  let customerSeq = 0;

  const spy = vi.spyOn(globalThis, 'fetch').mockImplementation(async (input, init) => {
    const rawUrl = typeof input === 'string' ? input : input instanceof URL ? input.toString() : input.url;
    const url = new URL(rawUrl, 'http://localhost');
    const path = url.pathname;
    const method = (init?.method || 'GET').toUpperCase();
    const headers = new Headers(init?.headers);
    const idempKey = headers.get('Idempotency-Key');

    const jsonResp = (status: number, body: unknown, extraHeaders?: Record<string, string>) =>
      new Response(JSON.stringify(body), {
        status,
        headers: { 'Content-Type': 'application/json', ...extraHeaders },
      });

    if (idempKey && (method === 'POST' || method === 'PUT') && idempCache.has(`${method}:${path}:${idempKey}`)) {
      const cached = idempCache.get(`${method}:${path}:${idempKey}`)!;
      return jsonResp(cached.status, cached.body, { 'X-Idempotency-Replayed': 'true' });
    }

    // Customers search
    if (path === '/api/v1/crm/customers/search' && method === 'GET') {
      const q = (url.searchParams.get('q') || '').toLowerCase();
      const filtered = q
        ? customers.filter((c) => c.name.toLowerCase().includes(q) || c.code.toLowerCase().includes(q))
        : customers;
      return jsonResp(200, {
        data: filtered.slice(0, 20).map((c) => ({
          id: c.id,
          code: c.code,
          name: c.name,
          phone: c.phone,
          category: c.category,
          status: c.status,
        })),
      });
    }

    // Customers list/create
    if (path === '/api/v1/crm/customers') {
      if (method === 'GET') {
        let list = [...customers];
        const q = (url.searchParams.get('search') || '').toLowerCase();
        if (q)
          list = list.filter(
            (c) =>
              c.name.toLowerCase().includes(q) ||
              c.code.toLowerCase().includes(q) ||
              c.addresses.some((a) => a.city.toLowerCase().includes(q) || a.province.toLowerCase().includes(q))
          );
        const status = url.searchParams.get('status');
        if (status && status !== 'all') list = list.filter((c) => c.status === status);
        const category = url.searchParams.get('category');
        if (category && category !== 'all') list = list.filter((c) => c.category === category);
        const addressType = url.searchParams.get('address_type');
        if (addressType === 'multi') list = list.filter((c) => c.addresses.length > 1);
        if (addressType === 'single') list = list.filter((c) => c.addresses.length === 1);
        const page = Number(url.searchParams.get('page') || 1);
        const perPage = Number(url.searchParams.get('per_page') || 20);
        const start = (page - 1) * perPage;
        return jsonResp(200, {
          data: list.slice(start, start + perPage),
          meta: {
            page,
            per_page: perPage,
            total: list.length,
            total_pages: Math.max(1, Math.ceil(list.length / perPage)),
          },
        });
      }
      if (method === 'POST') {
        const input = JSON.parse(String(init?.body || '{}'));
        customerSeq += 1;
        const now = new Date().toISOString();
        const created = {
          ...input,
          id: `cust-new-${customerSeq}`,
          code: `CNEW${customerSeq}`,
          addresses: (input.addresses || []).map((a: any, idx: number) => ({
            ...a,
            id: a.id || `addr-new-${customerSeq}-${idx + 1}`,
          })),
          created_at: now,
          updated_at: now,
        };
        customers = [created, ...customers];
        return jsonResp(201, { data: created });
      }
    }

    // Customers detail/update/archive/delete
    if (path.startsWith('/api/v1/crm/customers/')) {
      const parts = path.split('/');
      const id = parts[5];
      const sub = parts[6];
      const idx = customers.findIndex((c) => c.id === id);
      if (idx === -1) return jsonResp(404, { title: 'Not Found', status: 404 });
      if (method === 'GET') return jsonResp(200, { data: at(customers, idx) });
      if (method === 'PUT') {
        const input = JSON.parse(String(init?.body || '{}'));
        const updated = {
          ...at(customers, idx),
          ...input,
          addresses: (input.addresses || []).map((a: any, addrIdx: number) => ({
            ...a,
            id: a.id || `addr-upd-${customerSeq}-${addrIdx + 1}`,
          })),
          updated_at: new Date().toISOString(),
        };
        customers[idx] = updated;
        return jsonResp(200, { data: updated });
      }
      if (method === 'PATCH' && sub === 'archive') {
        const { archived } = JSON.parse(String(init?.body || '{}'));
        customers[idx] = { ...at(customers, idx), status: archived ? 'archived' : 'active' };
        return jsonResp(200, { data: at(customers, idx) });
      }
      if (method === 'DELETE') {
        customers = customers.filter((c) => c.id !== id);
        return jsonResp(200, { data: { id } });
      }
    }

    // Assets upload-keys
    if (path === '/api/v1/supporting/assets/upload-keys' && method === 'POST') {
      return jsonResp(201, {
        data: {
          id: '019a9999-0000-7000-8000-000000000001',
          upload_key: 'uk-test-token-123',
          purpose: 'price_list_mockup',
          expires_at: new Date(Date.now() + 300_000).toISOString(),
        },
      });
    }

    // Assets upload
    if (path === '/api/v1/supporting/assets' && method === 'POST') {
      const body = {
        data: {
          id: '019a9999-0000-7000-8000-000000000002',
          file_name: 'desain.webp',
          mime_type: 'image/webp',
          size_bytes: 1234,
          sha256_checksum: 'a'.repeat(64),
          view_url: '/api/v1/supporting/assets/019a9999-0000-7000-8000-000000000002/view?token=t1',
          download_url: '/api/v1/supporting/assets/019a9999-0000-7000-8000-000000000002/download?token=t2',
        },
      };
      if (idempKey) idempCache.set(`${method}:${path}:${idempKey}`, { status: 201, body });
      return jsonResp(201, body);
    }

    // Assets access-links
    if (path.startsWith('/api/v1/supporting/assets/') && path.endsWith('/access-links') && method === 'POST') {
      const id = path.split('/')[5];
      const req = JSON.parse(String(init?.body || '{}'));
      const action = req.action || 'view';
      return jsonResp(201, {
        data: {
          id: '019a9999-0000-7000-8000-000000000003',
          asset_id: id,
          action,
          token: 'signed-token',
          url: `/api/v1/supporting/assets/${id}/${action}?token=signed-token`,
          expires_at: new Date(Date.now() + 300_000).toISOString(),
          access_window_seconds: 60,
        },
      });
    }

    // PriceLists available-customers
    if (path === '/api/v1/crm/price-lists/available-customers' && method === 'GET') {
      const map = new Map<string, { id: string; code: string; name: string }>();
      for (const pl of priceLists) {
        if (!map.has(pl.customer_id)) {
          map.set(pl.customer_id, { id: pl.customer_id, code: pl.customer_code, name: pl.customer_name });
        }
      }
      return jsonResp(200, { data: Array.from(map.values()) });
    }

    // PriceLists lookup
    if (path === '/api/v1/crm/price-lists/search' && method === 'GET') {
      const cid = url.searchParams.get('customer_id');
      if (!cid) return jsonResp(422, { title: 'Validation Failed', status: 422, detail: 'customer_id is required' });
      const q = (url.searchParams.get('q') || '').toLowerCase();
      const filtered = priceLists.filter(
        (pl) =>
          pl.customer_id === cid &&
          pl.status === 'active' &&
          (!q || pl.name.toLowerCase().includes(q) || pl.code.toLowerCase().includes(q))
      );
      return jsonResp(200, { data: filtered.slice(0, 20) });
    }

    // PriceLists list
    if (path === '/api/v1/crm/price-lists' && method === 'GET') {
      let list = [...priceLists];
      const q = (url.searchParams.get('search') || '').toLowerCase();
      if (q) list = list.filter((pl) => pl.name.toLowerCase().includes(q) || pl.code.toLowerCase().includes(q));
      const status = url.searchParams.get('status');
      if (status && status !== 'all') list = list.filter((pl) => pl.status === status);
      const page = Number(url.searchParams.get('page') || 1);
      const perPage = Number(url.searchParams.get('per_page') || 10);
      const start = (page - 1) * perPage;
      return jsonResp(200, {
        data: list.slice(start, start + perPage),
        meta: {
          page,
          per_page: perPage,
          total: list.length,
          total_pages: Math.max(1, Math.ceil(list.length / perPage)),
        },
      });
    }

    // PriceLists create
    if (path === '/api/v1/crm/price-lists' && method === 'POST') {
      const input = JSON.parse(String(init?.body || '{}'));
      const cust = INITIAL_CUSTOMERS.find((c) => c.id === input.customer_id) ?? at(INITIAL_CUSTOMERS, 0);
      const now = new Date().toISOString();
      const created: PriceList = {
        ...input,
        id: `019a2000-0000-7000-8000-${String(priceLists.length + 1).padStart(12, '0')}`,
        customer_name: cust.name,
        customer_code: cust.code,
        items: (input.items || []).map((it: any, idx: number) => ({
          ...it,
          id: it.id || `019a3000-0000-7000-8000-${String(idx + 1).padStart(12, '0')}`,
        })),
        created_at: now,
        updated_at: now,
      };
      priceLists = [created, ...priceLists];
      const body = { data: created };
      if (idempKey) idempCache.set(`${method}:${path}:${idempKey}`, { status: 201, body });
      return jsonResp(201, body);
    }

    // PriceLists detail / update / archive / delete
    if (path.startsWith('/api/v1/crm/price-lists/')) {
      const parts = path.split('/');
      const id = parts[5];
      const sub = parts[6];
      const idx = priceLists.findIndex((p) => p.id === id);
      if (idx === -1) return jsonResp(404, { title: 'Not Found', status: 404 });

      if (method === 'GET') return jsonResp(200, { data: at(priceLists, idx) });
      if (method === 'PUT') {
        const input = JSON.parse(String(init?.body || '{}'));
        const updated = { ...at(priceLists, idx), ...input, updated_at: new Date().toISOString() };
        priceLists[idx] = updated;
        const body = { data: updated };
        if (idempKey) idempCache.set(`${method}:${path}:${idempKey}`, { status: 200, body });
        return jsonResp(200, body);
      }
      if (method === 'PATCH' && sub === 'archive') {
        const { archived } = JSON.parse(String(init?.body || '{}'));
        priceLists[idx] = { ...at(priceLists, idx), status: archived ? 'archived' : 'active' };
        return jsonResp(200, { data: at(priceLists, idx) });
      }
      if (method === 'DELETE') {
        priceLists = priceLists.filter((p) => p.id !== id);
        return jsonResp(200, { data: { id } });
      }
    }

    // Surcharges search
    if (path === '/api/v1/crm/surcharges/search' && method === 'GET') {
      const scope = url.searchParams.get('scope');
      const q = (url.searchParams.get('q') || '').toLowerCase();
      const filtered = surcharges.filter(
        (s) =>
          s.status === 'active' &&
          (!scope || scope === 'all' || s.scope === scope) &&
          (!q || s.name.toLowerCase().includes(q) || s.id.toLowerCase().includes(q))
      );
      return jsonResp(200, { data: filtered.slice(0, 20) });
    }

    // Surcharges list
    if (path === '/api/v1/crm/surcharges' && method === 'GET') {
      const page = Number(url.searchParams.get('page') || 1);
      const perPage = Number(url.searchParams.get('per_page') || 10);
      const start = (page - 1) * perPage;
      return jsonResp(200, {
        data: surcharges.slice(start, start + perPage),
        meta: { page, per_page: perPage, total: surcharges.length, total_pages: 1 },
      });
    }

    // Surcharges create
    if (path === '/api/v1/crm/surcharges' && method === 'POST') {
      const input = JSON.parse(String(init?.body || '{}'));
      const now = new Date().toISOString();
      const created: Surcharge = {
        ...input,
        id: `019a4000-0000-7000-8000-${String(surcharges.length + 1).padStart(12, '0')}`,
        created_at: now,
        updated_at: now,
      };
      surcharges = [created, ...surcharges];
      return jsonResp(201, { data: created });
    }

    // Surcharges detail
    if (path.startsWith('/api/v1/crm/surcharges/')) {
      const id = path.split('/')[5];
      const found = surcharges.find((s) => s.id === id);
      if (!found) return jsonResp(404, { title: 'Not Found', status: 404 });
      if (method === 'GET') return jsonResp(200, { data: found });
    }

    return jsonResp(404, { title: 'Unhandled mock route', status: 404, detail: `${method} ${path}` });
  });

  return () => spy.mockRestore();
}
