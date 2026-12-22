import { apiClient, generateIdempotencyKey } from '../client';
import { API_ENDPOINTS } from '../endpoints';
import { searchCustomersLookup } from '../customers/customers.api';
import type { CustomerLookupItem } from '../customers/customers.types';
import { ProblemDetailsException, type ApiResponse } from '../types';
import {
  createPriceListPayloadSchema,
  updatePriceListPayloadSchema,
} from './price-lists.schema';
import type {
  AvailablePriceListCustomer,
  CreatePriceListInput,
  PriceList,
  PriceListListParams,
  PriceListLookupItem,
  PriceListMockup,
  UpdatePriceListInput,
} from './price-lists.types';

export function resetPriceListsStore(): void {
  // No-op: backed by Go REST API
}

export function buildMockupFormData(file: File): FormData {
  const formData = new FormData();
  formData.append('file', file, file.name);
  formData.append('purpose', 'price_list_mockup');
  return formData;
}

export interface UploadKeyResponse {
  id: string;
  upload_key: string;
  purpose: string;
  declared_file_name: string;
  declared_mime_type: string;
  declared_size_bytes: number;
  expires_at: string;
}

export interface AssetUploadResponse {
  id: string;
  file_name: string;
  mime_type: 'image/webp' | 'application/pdf';
  size_bytes: number;
  sha256_checksum: string;
  view_url?: string;
  download_url?: string;
}

export interface AssetAccessLinkResponse {
  id: string;
  asset_id: string;
  action: 'view' | 'download';
  token: string;
  url: string;
  expires_at: string;
  access_window_seconds: number;
}

/**
 * Two-step idempotent multipart upload via /api/v1/supporting/assets:
 * 1) Request single-use upload_key with TTL
 * 2) Upload multipart/form-data with Idempotency-Key (UUIDv7)
 */
export async function uploadPriceListMockup(
  formData: FormData,
  idempotencyKey?: string
): Promise<PriceListMockup> {
  const entry = formData.get('file');
  if (!(entry instanceof File)) {
    throw new ProblemDetailsException({
      title: 'Upload Mockup Gagal',
      status: 422,
      detail: 'File mockup tidak ditemukan pada multipart form data.',
    });
  }

  const purpose = String(formData.get('purpose') || 'price_list_mockup');
  const isPdf = entry.type === 'application/pdf' || entry.name.toLowerCase().endsWith('.pdf');
  const declaredMime = isPdf
    ? 'application/pdf'
    : entry.type && entry.type.startsWith('image/')
    ? entry.type
    : 'image/webp';

  const keyRes = await apiClient<UploadKeyResponse>(API_ENDPOINTS.ASSET_UPLOAD_KEYS, {
    method: 'POST',
    body: JSON.stringify({
      purpose,
      file_name: entry.name,
      declared_mime_type: declaredMime,
      declared_size_bytes: entry.size,
    }),
  });

  const uploadBody = new FormData();
  uploadBody.append('upload_key', keyRes.data.upload_key);
  uploadBody.append('purpose', purpose);
  uploadBody.append('file', entry, entry.name);

  const assetRes = await apiClient<AssetUploadResponse>(API_ENDPOINTS.ASSETS, {
    method: 'POST',
    idempotent: true,
    headers: { 'Idempotency-Key': idempotencyKey || generateIdempotencyKey() },
    body: uploadBody,
  });

  return {
    asset_id: assetRes.data.id,
    file_name: assetRes.data.file_name,
    mime_type: assetRes.data.mime_type,
    url: assetRes.data.view_url || API_ENDPOINTS.ASSET_VIEW(assetRes.data.id),
    size_bytes: assetRes.data.size_bytes,
  };
}

export async function createAssetAccessLink(
  assetId: string,
  action: 'view' | 'download'
): Promise<AssetAccessLinkResponse> {
  const res = await apiClient<AssetAccessLinkResponse>(
    API_ENDPOINTS.ASSET_ACCESS_LINKS(assetId),
    {
      method: 'POST',
      body: JSON.stringify({ action }),
    }
  );
  return res.data;
}

export async function fetchPriceLists(
  params?: PriceListListParams
): Promise<ApiResponse<PriceList[]>> {
  return apiClient<PriceList[]>(API_ENDPOINTS.PRICE_LISTS, {
    method: 'GET',
    params: {
      page: params?.page,
      per_page: params?.per_page,
      search: params?.search?.trim() || undefined,
      customer_ids:
        params?.customer_ids && params.customer_ids.length > 0
          ? params.customer_ids.join(',')
          : undefined,
      status: params?.status,
      has_upcharge: params?.has_upcharge,
      sort_by: params?.sort_by,
      sort_dir: params?.sort_dir,
    },
  });
}

export async function searchPriceListsLookup(
  customerId: string,
  q: string
): Promise<PriceListLookupItem[]> {
  const res = await apiClient<PriceListLookupItem[]>(API_ENDPOINTS.PRICE_LISTS_SEARCH, {
    method: 'GET',
    params: {
      customer_id: customerId,
      q: q.trim() || undefined,
    },
  });
  return res.data;
}

export async function fetchAvailablePriceListCustomers(): Promise<AvailablePriceListCustomer[]> {
  const res = await apiClient<AvailablePriceListCustomer[]>(
    API_ENDPOINTS.PRICE_LISTS_AVAILABLE_CUSTOMERS,
    { method: 'GET' }
  );
  return res.data;
}

export async function searchPriceListCustomerOptions(
  q: string
): Promise<CustomerLookupItem[]> {
  return searchCustomersLookup(q);
}

export async function fetchPriceListById(id: string): Promise<PriceList | null> {
  try {
    const res = await apiClient<PriceList>(`${API_ENDPOINTS.PRICE_LISTS}/${id}`, {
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

export async function createPriceList(
  input: CreatePriceListInput,
  idempotencyKey?: string
): Promise<PriceList> {
  const parsed = createPriceListPayloadSchema.safeParse(input);
  if (!parsed.success) {
    throw new ProblemDetailsException({
      title: 'Validasi Daftar Harga Gagal',
      status: 422,
      detail: parsed.error.issues[0]?.message ?? 'Data daftar harga tidak valid.',
      invalid_params: parsed.error.issues.map((issue) => ({
        name: issue.path.join('.') || 'price_list',
        reason: issue.message,
      })),
    });
  }

  const res = await apiClient<PriceList>(API_ENDPOINTS.PRICE_LISTS, {
    method: 'POST',
    idempotent: true,
    headers: idempotencyKey ? { 'Idempotency-Key': idempotencyKey } : undefined,
    body: JSON.stringify(parsed.data),
  });
  return res.data;
}

export async function updatePriceList(
  id: string,
  input: UpdatePriceListInput,
  idempotencyKey?: string
): Promise<PriceList> {
  const parsed = updatePriceListPayloadSchema.safeParse(input);
  if (!parsed.success) {
    throw new ProblemDetailsException({
      title: 'Validasi Daftar Harga Gagal',
      status: 422,
      detail: parsed.error.issues[0]?.message ?? 'Data daftar harga tidak valid.',
      invalid_params: parsed.error.issues.map((issue) => ({
        name: issue.path.join('.') || 'price_list',
        reason: issue.message,
      })),
    });
  }

  const res = await apiClient<PriceList>(`${API_ENDPOINTS.PRICE_LISTS}/${id}`, {
    method: 'PUT',
    idempotent: true,
    headers: idempotencyKey ? { 'Idempotency-Key': idempotencyKey } : undefined,
    body: JSON.stringify(parsed.data),
  });
  return res.data;
}

export async function archivePriceList(id: string, archived = true): Promise<PriceList> {
  const res = await apiClient<PriceList>(`${API_ENDPOINTS.PRICE_LISTS}/${id}/archive`, {
    method: 'PATCH',
    body: JSON.stringify({ archived }),
  });
  return res.data;
}

export async function deletePriceList(id: string): Promise<{ id: string }> {
  const res = await apiClient<{ id: string }>(`${API_ENDPOINTS.PRICE_LISTS}/${id}`, {
    method: 'DELETE',
  });
  return res.data;
}
