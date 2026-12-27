import { apiClient } from '../client';
import { API_ENDPOINTS } from '../endpoints';
import type {
  ShippingRateRequest,
  ShippingRatesResponse,
  ShippingTracking,
  ShippingTrackingRequest,
} from './shipping.types';

export async function fetchShippingRates(input: ShippingRateRequest): Promise<ShippingRatesResponse> {
  const res = await apiClient<ShippingRatesResponse>(API_ENDPOINTS.SHIPPING_RATES, {
    method: 'POST',
    body: JSON.stringify(input),
  });
  return res.data;
}

export async function fetchShippingTracking(input: ShippingTrackingRequest): Promise<ShippingTracking> {
  const res = await apiClient<ShippingTracking>(API_ENDPOINTS.SHIPPING_TRACKING, {
    method: 'POST',
    body: JSON.stringify(input),
  });
  return res.data;
}
