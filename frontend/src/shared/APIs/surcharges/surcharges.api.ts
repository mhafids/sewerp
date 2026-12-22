import { apiClient } from '../client';
import { API_ENDPOINTS } from '../endpoints';
import { ProblemDetailsException, type ApiResponse } from '../types';
import {
  createSurchargePayloadSchema,
  updateSurchargePayloadSchema,
} from './surcharges.schema';
import type {
  CreateSurchargeInput,
  Surcharge,
  SurchargeListParams,
  SurchargeScope,
  UpdateSurchargeInput,
} from './surcharges.types';

export function resetSurchargesStore(): void {
  // No-op: backed by Go REST API
}

export async function fetchSurchargeById(id: string): Promise<Surcharge | null> {
  try {
    const res = await apiClient<Surcharge>(`${API_ENDPOINTS.SURCHARGES}/${id}`, {
      method: 'GET',
    });
    return res.data;
  } catch (err) {
    if (err instanceof ProblemDetailsException && err.problem.status === 404) {
      return null;
    }
    throw err;
  }
}

export async function fetchSurcharges(
  params?: SurchargeListParams
): Promise<ApiResponse<Surcharge[]>> {
  return apiClient<Surcharge[]>(API_ENDPOINTS.SURCHARGES, {
    method: 'GET',
    params: {
      page: params?.page,
      per_page: params?.per_page,
      search: params?.search?.trim() || undefined,
      scope: params?.scope,
      status: params?.status,
      sort_by: params?.sort_by,
      sort_dir: params?.sort_dir,
    },
  });
}

export async function searchSurchargesLookup(
  q: string,
  scope?: SurchargeScope
): Promise<Surcharge[]> {
  const res = await apiClient<Surcharge[]>(API_ENDPOINTS.SURCHARGES_SEARCH, {
    method: 'GET',
    params: {
      q: q.trim() || undefined,
      scope: scope || undefined,
    },
  });
  return res.data;
}

export async function fetchActiveSurchargesByScope(
  scope?: SurchargeScope,
  q = ''
): Promise<Surcharge[]> {
  return searchSurchargesLookup(q, scope);
}

export async function createSurcharge(
  input: CreateSurchargeInput,
  idempotencyKey?: string
): Promise<Surcharge> {
  const parsed = createSurchargePayloadSchema.safeParse(input);
  if (!parsed.success) {
    throw new ProblemDetailsException({
      title: 'Validasi Biaya Tambahan Gagal',
      status: 422,
      detail: parsed.error.issues[0]?.message ?? 'Data biaya tambahan tidak valid.',
      invalid_params: parsed.error.issues.map((issue) => ({
        name: issue.path.join('.') || 'surcharge',
        reason: issue.message,
      })),
    });
  }

  const res = await apiClient<Surcharge>(API_ENDPOINTS.SURCHARGES, {
    method: 'POST',
    idempotent: true,
    headers: idempotencyKey ? { 'Idempotency-Key': idempotencyKey } : undefined,
    body: JSON.stringify(parsed.data),
  });
  return res.data;
}

export async function updateSurcharge(
  id: string,
  input: UpdateSurchargeInput,
  idempotencyKey?: string
): Promise<Surcharge> {
  const parsed = updateSurchargePayloadSchema.safeParse(input);
  if (!parsed.success) {
    throw new ProblemDetailsException({
      title: 'Validasi Biaya Tambahan Gagal',
      status: 422,
      detail: parsed.error.issues[0]?.message ?? 'Data biaya tambahan tidak valid.',
      invalid_params: parsed.error.issues.map((issue) => ({
        name: issue.path.join('.') || 'surcharge',
        reason: issue.message,
      })),
    });
  }

  const res = await apiClient<Surcharge>(`${API_ENDPOINTS.SURCHARGES}/${id}`, {
    method: 'PUT',
    idempotent: true,
    headers: idempotencyKey ? { 'Idempotency-Key': idempotencyKey } : undefined,
    body: JSON.stringify(parsed.data),
  });
  return res.data;
}

export async function archiveSurcharge(id: string, archived = true): Promise<Surcharge> {
  const res = await apiClient<Surcharge>(`${API_ENDPOINTS.SURCHARGES}/${id}/archive`, {
    method: 'PATCH',
    body: JSON.stringify({ archived }),
  });
  return res.data;
}

export async function deleteSurcharge(id: string): Promise<{ id: string }> {
  const res = await apiClient<{ id: string }>(`${API_ENDPOINTS.SURCHARGES}/${id}`, {
    method: 'DELETE',
  });
  return res.data;
}
