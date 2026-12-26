import { apiClient } from '../client';
import { API_ENDPOINTS } from '../endpoints';
import type { KalogOptions, KalogRate, KalogRateRequest } from './kalog.types';

export async function fetchKalogOptions(): Promise<KalogOptions> {
  const res = await apiClient<KalogOptions>(API_ENDPOINTS.KALOG_OPTIONS, { method: 'GET' });
  return res.data;
}

export async function createKalogRate(input: KalogRateRequest): Promise<KalogRate> {
  const res = await apiClient<KalogRate>(API_ENDPOINTS.KALOG_RATES, {
    method: 'POST',
    body: JSON.stringify(input),
  });
  return res.data;
}
