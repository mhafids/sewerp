import { apiClient } from '../client';
import { API_ENDPOINTS } from '../endpoints';
import { ProblemDetailsException, type ApiResponse } from '../types';
import {
  createCustomerPayloadSchema,
  updateCustomerPayloadSchema,
} from './customers.schema';
import type {
  CreateCustomerInput,
  Customer,
  CustomerListParams,
  CustomerLookupItem,
  UpdateCustomerInput,
} from './customers.types';

export function resetCustomersStore(): void {
  // No-op: backed by Go REST API
}

export async function fetchCustomers(params?: CustomerListParams): Promise<ApiResponse<Customer[]>> {
  return apiClient<Customer[]>(API_ENDPOINTS.CUSTOMERS, {
    method: 'GET',
    params: {
      page: params?.page,
      per_page: params?.per_page,
      search: params?.search?.trim() || undefined,
      status: params?.status,
      category: params?.category,
      address_type: params?.address_type ?? params?.addressType,
      sort_by: params?.sort_by,
      sort_dir: params?.sort_dir,
    },
  });
}

export async function searchCustomersLookup(q: string): Promise<CustomerLookupItem[]> {
  const res = await apiClient<CustomerLookupItem[]>(API_ENDPOINTS.CUSTOMERS_SEARCH, {
    method: 'GET',
    params: { q: q.trim() || undefined },
  });
  return res.data;
}

export async function fetchCustomerById(id: string): Promise<Customer | null> {
  try {
    const res = await apiClient<Customer>(`${API_ENDPOINTS.CUSTOMERS}/${id}`, {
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

export async function createCustomer(
  input: CreateCustomerInput,
  idempotencyKey?: string
): Promise<Customer> {
  const parsed = createCustomerPayloadSchema.safeParse(input);
  if (!parsed.success) {
    throw new ProblemDetailsException({
      title: 'Validasi Pelanggan Gagal',
      status: 422,
      detail: parsed.error.issues[0]?.message ?? 'Data pelanggan tidak valid.',
      invalid_params: parsed.error.issues.map((issue) => ({
        name: issue.path.join('.') || 'customer',
        reason: issue.message,
      })),
    });
  }

  const res = await apiClient<Customer>(API_ENDPOINTS.CUSTOMERS, {
    method: 'POST',
    idempotent: true,
    headers: idempotencyKey ? { 'Idempotency-Key': idempotencyKey } : undefined,
    body: JSON.stringify(parsed.data),
  });
  return res.data;
}

export async function updateCustomer(
  id: string,
  input: UpdateCustomerInput,
  idempotencyKey?: string
): Promise<Customer> {
  const parsed = updateCustomerPayloadSchema.safeParse(input);
  if (!parsed.success) {
    throw new ProblemDetailsException({
      title: 'Validasi Pelanggan Gagal',
      status: 422,
      detail: parsed.error.issues[0]?.message ?? 'Data pelanggan tidak valid.',
      invalid_params: parsed.error.issues.map((issue) => ({
        name: issue.path.join('.') || 'customer',
        reason: issue.message,
      })),
    });
  }

  const res = await apiClient<Customer>(`${API_ENDPOINTS.CUSTOMERS}/${id}`, {
    method: 'PUT',
    idempotent: true,
    headers: idempotencyKey ? { 'Idempotency-Key': idempotencyKey } : undefined,
    body: JSON.stringify(parsed.data),
  });
  return res.data;
}

export async function archiveCustomer(id: string, archived = true): Promise<Customer> {
  const res = await apiClient<Customer>(`${API_ENDPOINTS.CUSTOMERS}/${id}/archive`, {
    method: 'PATCH',
    body: JSON.stringify({ archived }),
  });
  return res.data;
}

export async function deleteCustomer(id: string): Promise<{ id: string }> {
  const res = await apiClient<{ id: string }>(`${API_ENDPOINTS.CUSTOMERS}/${id}`, {
    method: 'DELETE',
  });
  return res.data;
}
