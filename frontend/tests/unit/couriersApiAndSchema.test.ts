import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { at } from '@/shared/utils/at';
import {
  createMultiPackageShipmentsPayloadSchema,
  fetchAllShipments,
  fetchCouriers,
  fetchCourierById,
  fetchCourierOngoingCounts,
  fetchCourierShipments,
  INITIAL_COURIERS,
  INITIAL_COURIER_SHIPMENTS,
  resetCouriersStore,
  shipmentStatusSchema,
  updateCourierStatus,
  updateCourierStatusPayloadSchema,
  updateShipmentReceipt,
  updateShipmentReceiptPayloadSchema,
  type Courier,
  type CourierShipment,
} from '@/shared/APIs';

/**
 * Fetch mock untuk endpoint Go `/api/v1/fulfillment/couriers*`.
 * Menguji couriers.api.ts yang sudah memakai apiClient (bukan mock store).
 */
function installCourierFetchMock() {
  const couriers: Courier[] = INITIAL_COURIERS.map((c) => ({ ...c }));
  const shipments: CourierShipment[] = [...INITIAL_COURIER_SHIPMENTS];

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

    // List + meta
    if (path === '/api/v1/fulfillment/couriers' && method === 'GET') {
      let list = [...couriers];
      const search = (url.searchParams.get('search') || '').trim().toLowerCase();
      if (search) {
        list = list.filter((c) => c.name.toLowerCase().includes(search) || c.code.toLowerCase().includes(search));
      }
      const type = url.searchParams.get('type');
      if (type && type !== 'all') list = list.filter((c) => c.type === type);
      const status = url.searchParams.get('status');
      if (status && status !== 'all') list = list.filter((c) => c.status === status);

      const sortBy = (url.searchParams.get('sort_by') || 'updated_at') as keyof Courier;
      const dir = url.searchParams.get('sort_dir') === 'asc' ? 1 : -1;
      list.sort((a, b) => {
        const va = a[sortBy] as string | undefined;
        const vb = b[sortBy] as string | undefined;
        if (va === vb) return 0;
        return ((va ?? '') < (vb ?? '') ? -1 : 1) * dir;
      });

      const page = Math.max(1, Number(url.searchParams.get('page') || 1));
      const perPage = Math.max(1, Number(url.searchParams.get('per_page') || 10));
      const total = list.length;
      return jsonResp(200, {
        data: list.slice((page - 1) * perPage, page * perPage),
        meta: {
          page,
          per_page: perPage,
          total,
          total_pages: Math.max(1, Math.ceil(total / perPage)),
          max_deliverable: 1000,
        },
      });
    }

    // Ongoing counts
    if (path === '/api/v1/fulfillment/couriers/ongoing-counts' && method === 'GET') {
      const counts: Record<string, number> = {};
      for (const s of shipments) {
        if (s.courier_id && s.current_status !== 'delivered') {
          counts[s.courier_id] = (counts[s.courier_id] ?? 0) + 1;
        }
      }
      return jsonResp(200, { data: counts });
    }

    // Shipments per courier
    const shipMatch = path.match(/^\/api\/v1\/fulfillment\/couriers\/([^/]+)\/shipments$/);
    if (shipMatch && method === 'GET') {
      const ongoingOnly = url.searchParams.get('ongoing_only') !== 'false';
      const list = shipments
        .filter((s) => s.courier_id === shipMatch[1])
        .filter((s) => (ongoingOnly ? s.current_status !== 'delivered' : true))
        .sort((a, b) => b.shipped_at.localeCompare(a.shipped_at));
      return jsonResp(200, {
        data: list,
        meta: {
          page: 1,
          per_page: list.length,
          total: list.length,
          total_pages: 1,
          max_deliverable: 1000,
        },
      });
    }

    // Status update
    const statusMatch = path.match(/^\/api\/v1\/fulfillment\/couriers\/([^/]+)\/status$/);
    if (statusMatch && method === 'PATCH') {
      const idx = couriers.findIndex((c) => c.id === statusMatch[1]);
      if (idx === -1) {
        return jsonResp(404, {
          title: 'Kurir Tidak Ditemukan',
          status: 404,
          detail: `Kurir dengan id ${statusMatch[1]} tidak ditemukan.`,
        });
      }
      const body = JSON.parse(String(init?.body || '{}'));
      const updated: Courier = {
        ...at(couriers, idx),
        status: body.status,
        updated_at: new Date().toISOString(),
      };
      couriers[idx] = updated;
      return jsonResp(200, { data: updated });
    }

    // Detail
    if (path.startsWith('/api/v1/fulfillment/couriers/') && method === 'GET') {
      const id = path.split('/')[5];
      const found = couriers.find((c) => c.id === id);
      if (!found) {
        return jsonResp(404, {
          title: 'Kurir Tidak Ditemukan',
          status: 404,
          detail: `Kurir dengan id ${id} tidak ditemukan.`,
        });
      }
      return jsonResp(200, { data: found });
    }

    return jsonResp(404, { title: 'Unhandled mock route', status: 404, detail: `${method} ${path}` });
  });

  return () => spy.mockRestore();
}

describe('Couriers Zod Schema & REST API', () => {
  let restoreFetch: (() => void) | undefined;

  beforeEach(() => {
    resetCouriersStore();
    restoreFetch = installCourierFetchMock();
  });

  afterEach(() => {
    restoreFetch?.();
  });

  it('seeds 8 master kurir dari constants', () => {
    expect(INITIAL_COURIERS).toHaveLength(8);
    expect(INITIAL_COURIERS.map((c) => c.code)).toEqual(['JNE', 'JNT', 'SCP', 'ANA', 'NIN', 'KLG', 'GRB', 'GOS']);
  });

  it('rejects unknown keys on status payload via .strict()', () => {
    const res = updateCourierStatusPayloadSchema.safeParse({
      status: 'active',
      extra_field: 'not-allowed',
    });
    expect(res.success).toBe(false);
    if (!res.success) {
      expect(res.error.issues.some((i) => i.code === 'unrecognized_keys')).toBe(true);
    }
  });

  it('fetches couriers with pagination meta', async () => {
    const res = await fetchCouriers({ page: 1, per_page: 3 });
    expect(res.data).toHaveLength(3);
    expect(res.meta).toMatchObject({ page: 1, per_page: 3, total: 8, total_pages: 3, max_deliverable: 1000 });
  });

  it('searches by courier name or code', async () => {
    const byName = await fetchCouriers({ search: 'SiCepat' });
    expect(byName.data.map((c) => c.code)).toEqual(['SCP']);

    const byCode = await fetchCouriers({ search: 'jnt' });
    expect(byCode.data.map((c) => c.name)).toEqual(['J&T Express']);
  });

  it('filters by type and status', async () => {
    const instant = await fetchCouriers({ type: 'instant' });
    expect(instant.data.map((c) => c.code).sort()).toEqual(['GOS', 'GRB']);

    const inactive = await fetchCouriers({ status: 'inactive' });
    expect(inactive.data.map((c) => c.code).sort()).toEqual(['GOS', 'NIN']);
  });

  it('returns null for unknown courier detail', async () => {
    expect(await fetchCourierById('tidak-ada')).toBeNull();
    expect(await fetchCourierById(at(INITIAL_COURIERS, 0).id)).toMatchObject({ code: 'JNE' });
  });

  it('lists only ongoing shipments per courier (status terakhir saja)', async () => {
    const jneId = at(INITIAL_COURIERS, 0).id;
    const res = await fetchCourierShipments(jneId);
    expect(res.meta?.total).toBe(3);
    for (const shipment of res.data) {
      expect(shipment.courier_id).toBe(jneId);
      expect(shipment.current_status).not.toBe('delivered');
    }

    // ongoing_only: false mengembalikan termasuk yang delivered
    const all = await fetchCourierShipments(jneId, { ongoing_only: false });
    expect(all.meta?.total).toBeGreaterThanOrEqual(3);
  });

  it('sorts by id (default ordering contract)', async () => {
    const asc = await fetchCouriers({ sort_by: 'id', sort_dir: 'asc' });
    const idsAsc = asc.data.map((c) => c.id);
    expect([...idsAsc].sort()).toEqual(idsAsc);

    const desc = await fetchCouriers({ sort_by: 'id', sort_dir: 'desc', per_page: 100 });
    const idsDesc = desc.data.map((c) => c.id);
    expect([...idsDesc].sort().reverse()).toEqual(idsDesc);
  });

  it('returns ongoing shipment counts per courier', async () => {
    const counts = await fetchCourierOngoingCounts();
    const jneId = at(INITIAL_COURIERS, 0).id;
    expect(counts[jneId]).toBe(3); // in_transit + out_for_delivery + pending_pickup

    // Kurir tanpa pengiriman berjalan tidak punya entri (0 di sisi UI)
    const grabId = at(
      INITIAL_COURIERS.filter((c) => c.code === 'GRB'),
      0
    ).id;
    expect(counts[grabId] ?? 0).toBe(0); // satu-satunya shipment sudah delivered
  });

  it('validates simplified shipment status enum', () => {
    expect(shipmentStatusSchema.safeParse('processing').success).toBe(true);
    expect(shipmentStatusSchema.safeParse('shipped').success).toBe(true);
    expect(shipmentStatusSchema.safeParse('delivered').success).toBe(true);
    expect(shipmentStatusSchema.safeParse('pending_pickup').success).toBe(false);
  });

  it('requires AWB and 1-5 receipt photos for third_party_courier', () => {
    const baseItem = {
      delivery_method: 'third_party_courier' as const,
      courier_id: at(INITIAL_COURIERS, 0).id,
      tracking_number: 'JNE2606123456',
      recipient_name: 'Toko Kaos',
      destination: 'Bandung',
      packages: [{ contents_summary: 'Kaos 10 pcs', quantity: 10 }],
    };

    const missingPhoto = createMultiPackageShipmentsPayloadSchema.safeParse({
      order_number: 'ORDIDLMT32II',
      shipments: [{ ...baseItem, receipt_photos: [] }],
    });
    expect(missingPhoto.success).toBe(false);

    const valid = createMultiPackageShipmentsPayloadSchema.safeParse({
      order_number: 'ORDIDLMT32II',
      shipments: [
        {
          ...baseItem,
          receipt_photos: [
            {
              file_name: 'resi-1.webp',
              mime_type: 'image/webp',
              url: '/api/v1/supporting/assets/1/view',
              size_bytes: 12000,
            },
          ],
        },
      ],
    });
    expect(valid.success).toBe(true);

    const tooMany = updateShipmentReceiptPayloadSchema.safeParse({
      tracking_number: 'JNE2606123456',
      receipt_photos: Array.from({ length: 6 }, (_, i) => ({
        file_name: `resi-${i}.webp`,
        mime_type: 'image/webp' as const,
        url: `/api/v1/supporting/assets/${i}/view`,
        size_bytes: 1000,
      })),
    });
    expect(tooMany.success).toBe(false);
  });

  it('toggles courier status and updates updated_at', async () => {
    const target = at(
      INITIAL_COURIERS.filter((c) => c.code === 'JNE'),
      0
    );
    const updated = await updateCourierStatus(target.id, { status: 'inactive' });
    expect(updated.status).toBe('inactive');
    expect(updated.updated_at >= target.updated_at).toBe(true);

    await expect(updateCourierStatus('tidak-ada', { status: 'active' })).rejects.toMatchObject({
      problem: { status: 404 },
    });
  });

  it('updates shipment AWB and receipt photos via PATCH /receipt', async () => {
    const target = at(INITIAL_COURIER_SHIPMENTS, 0);
    const fetchSpy = vi.spyOn(globalThis, 'fetch').mockResolvedValueOnce(
      new Response(
        JSON.stringify({
          data: {
            ...target,
            tracking_number: 'JNE9999999999',
            receipt_photos: [
              {
                file_name: 'resi-baru.webp',
                mime_type: 'image/webp',
                url: '/api/v1/supporting/assets/new/view',
                size_bytes: 5000,
              },
            ],
          },
        }),
        { status: 200, headers: { 'Content-Type': 'application/json' } }
      )
    );

    const updated = await updateShipmentReceipt(target.id, {
      tracking_number: 'JNE9999999999',
      receipt_photos: [
        {
          file_name: 'resi-baru.webp',
          mime_type: 'image/webp',
          url: '/api/v1/supporting/assets/new/view',
          size_bytes: 5000,
        },
      ],
    });
    expect(updated.tracking_number).toBe('JNE9999999999');
    expect(updated.receipt_photos).toHaveLength(1);
    expect(String(at(fetchSpy.mock.calls, 0)[0])).toContain(`/api/v1/fulfillment/shipments/${target.id}/receipt`);
  });

  it('semua order_number mengikuti format ORD + Base32', () => {
    expect(INITIAL_COURIER_SHIPMENTS.every((s) => /^ORD[0-9A-V]{9,10}$/.test(s.order_number))).toBe(true);
  });

  it('fetchAllShipments meneruskan search, date_from, dan date_to sebagai query params', async () => {
    const fetchSpy = vi.spyOn(globalThis, 'fetch').mockResolvedValueOnce(
      new Response(
        JSON.stringify({
          data: [],
          meta: { page: 1, per_page: 50, total: 0, total_pages: 1, max_deliverable: 1000 },
        }),
        { status: 200, headers: { 'Content-Type': 'application/json' } }
      )
    );

    await fetchAllShipments({
      page: 1,
      per_page: 50,
      search: '  JNE2606  ',
      date_from: '2026-12-01',
      date_to: '2026-12-06',
      service_type: 'all',
      ongoing_only: false,
    });

    expect(fetchSpy).toHaveBeenCalledTimes(1);
    const calledUrl = String(at(fetchSpy.mock.calls, 0)[0]);
    const url = new URL(calledUrl, 'http://localhost');
    expect(url.pathname).toBe('/api/v1/fulfillment/shipments');
    expect(url.searchParams.get('search')).toBe('JNE2606');
    expect(url.searchParams.get('date_from')).toBe('2026-12-01');
    expect(url.searchParams.get('date_to')).toBe('2026-12-06');
    expect(url.searchParams.get('service_type')).toBeNull();
  });
});
