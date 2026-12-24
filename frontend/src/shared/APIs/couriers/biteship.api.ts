import { apiClient } from '../client';
import { API_ENDPOINTS } from '../endpoints';
import type { CourierService, CourierServiceBiteshipStatus } from './couriers.types';
import type {
  BiteshipArea,
  BiteshipCreateOrderInput,
  BiteshipCreateOrderResponse,
  BiteshipOriginSettings,
  BiteshipRateQuote,
  BiteshipRateRequest,
  BiteshipStatus,
  BiteshipTracking,
} from './biteship.types';

export async function fetchBiteshipStatus(): Promise<BiteshipStatus> {
  const res = await apiClient<BiteshipStatus>(API_ENDPOINTS.BITESHIP_STATUS, { method: 'GET' });
  return res.data;
}

export async function fetchBiteshipSettings(): Promise<BiteshipOriginSettings> {
  const res = await apiClient<BiteshipOriginSettings>(API_ENDPOINTS.BITESHIP_SETTINGS, { method: 'GET' });
  return res.data;
}

export async function updateBiteshipSettings(input: BiteshipOriginSettings): Promise<BiteshipOriginSettings> {
  const res = await apiClient<BiteshipOriginSettings>(API_ENDPOINTS.BITESHIP_SETTINGS, {
    method: 'PUT',
    body: JSON.stringify(input),
  });
  return res.data;
}

export async function searchBiteshipAreas(input: string): Promise<BiteshipArea[]> {
  const res = await apiClient<BiteshipArea[]>(API_ENDPOINTS.BITESHIP_AREAS, {
    method: 'GET',
    params: { input },
  });
  return res.data;
}

export async function syncBiteshipCouriers(): Promise<{ synced: number; synced_at: string }> {
  const res = await apiClient<{ synced: number; synced_at: string }>(API_ENDPOINTS.BITESHIP_SYNC_COURIERS, {
    method: 'POST',
  });
  return res.data;
}

export async function createBiteshipRateQuote(input: BiteshipRateRequest): Promise<BiteshipRateQuote> {
  const res = await apiClient<BiteshipRateQuote>(API_ENDPOINTS.BITESHIP_RATES, {
    method: 'POST',
    body: JSON.stringify(input),
  });
  return res.data;
}

export async function createBiteshipOrder(input: BiteshipCreateOrderInput): Promise<BiteshipCreateOrderResponse> {
  const res = await apiClient<BiteshipCreateOrderResponse>(API_ENDPOINTS.BITESHIP_ORDERS, {
    method: 'POST',
    body: JSON.stringify(input),
  });
  return res.data;
}

export async function cancelBiteshipOrder(id: string, input: { reason_code: string; reason?: string }): Promise<unknown> {
  const res = await apiClient(API_ENDPOINTS.BITESHIP_ORDER_CANCEL(id), {
    method: 'POST',
    body: JSON.stringify(input),
  });
  return res.data;
}

export async function refreshShipmentTracking(shipmentId: string): Promise<BiteshipTracking> {
  const res = await apiClient<BiteshipTracking>(API_ENDPOINTS.SHIPMENT_TRACKING(shipmentId), { method: 'GET' });
  return res.data;
}

export async function updateCourierServiceBiteshipStatus(
  courierId: string,
  serviceId: string,
  status: CourierServiceBiteshipStatus
): Promise<CourierService> {
  const res = await apiClient<CourierService>(API_ENDPOINTS.COURIER_SERVICE_BITESHIP_STATUS(courierId, serviceId), {
    method: 'PATCH',
    body: JSON.stringify({ status }),
  });
  return res.data;
}
