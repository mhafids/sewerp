import { apiClient, generateIdempotencyKey } from '../client';
import { API_ENDPOINTS } from '../endpoints';
import type { AssetUploadResponse, UploadKeyResponse } from '../price-lists/price-lists.api';
import { ProblemDetailsException, type ApiResponse } from '../types';
import {
  createCourierServicePayloadSchema,
  createMultiPackageShipmentsPayloadSchema,
  updateCourierServicePayloadSchema,
  updateCourierStatusPayloadSchema,
  updateShipmentReceiptPayloadSchema,
} from './couriers.schema';
import type {
  Courier,
  CourierListParams,
  CourierOngoingCounts,
  CourierService,
  CourierShipment,
  CourierShipmentListParams,
  CourierStatus,
  CreateCourierServiceInput,
  CreateShipmentsBatchInput,
  ShipmentListParams,
  ShipmentReceiptPhoto,
  ShipmentStatus,
  UpdateCourierServiceInput,
  UpdateCourierStatusInput,
  UpdateShipmentReceiptInput,
  UpdateShipmentStatusInput,
} from './couriers.types';

/**
 * REST API `Go` `/api/v1/fulfillment/couriers` — signature identik dengan
 * versi mock. Queries maupun halaman tidak perlu berubah.
 */
export function resetCouriersStore(): void {
  // No-op: backed by Go REST API
}

export async function fetchCouriers(
  params?: CourierListParams
): Promise<ApiResponse<Courier[]>> {
  return apiClient<Courier[]>(API_ENDPOINTS.COURIERS, {
    method: 'GET',
    params: {
      page: params?.page,
      per_page: params?.per_page,
      search: params?.search?.trim() || undefined,
      type: params?.type,
      status: params?.status,
      sort_by: params?.sort_by,
      sort_dir: params?.sort_dir,
    },
  });
}

export async function fetchCourierById(id: string): Promise<Courier | null> {
  try {
    const res = await apiClient<Courier>(`${API_ENDPOINTS.COURIERS}/${id}`, {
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

export async function fetchCourierShipments(
  courierId: string,
  params?: CourierShipmentListParams
): Promise<ApiResponse<CourierShipment[]>> {
  return apiClient<CourierShipment[]>(API_ENDPOINTS.COURIER_SHIPMENTS(courierId), {
    method: 'GET',
    params: {
      ongoing_only: params?.ongoing_only,
    },
  });
}

export async function fetchCourierOngoingCounts(): Promise<CourierOngoingCounts> {
  const res = await apiClient<CourierOngoingCounts>(API_ENDPOINTS.COURIERS_ONGOING_COUNTS, {
    method: 'GET',
  });
  return res.data;
}

export async function updateCourierStatus(
  id: string,
  input: UpdateCourierStatusInput
): Promise<Courier> {
  const parsed = updateCourierStatusPayloadSchema.safeParse(input);
  if (!parsed.success) {
    throw new ProblemDetailsException({
      title: 'Validasi Status Kurir Gagal',
      status: 422,
      detail: parsed.error.issues[0]?.message ?? 'Status kurir tidak valid.',
      invalid_params: parsed.error.issues.map((issue) => ({
        name: issue.path.join('.') || 'courier',
        reason: issue.message,
      })),
    });
  }

  const res = await apiClient<Courier>(API_ENDPOINTS.COURIER_STATUS(id), {
    method: 'PATCH',
    body: JSON.stringify(parsed.data),
  });
  return res.data;
}

export async function searchActiveCouriers(q?: string): Promise<Courier[]> {
  const res = await apiClient<Courier[]>(API_ENDPOINTS.COURIERS_SEARCH, {
    method: 'GET',
    params: { q: q?.trim() || undefined },
  });
  return res.data ?? [];
}

export async function fetchCourierServices(courierId: string): Promise<CourierService[]> {
  const res = await apiClient<CourierService[]>(API_ENDPOINTS.COURIER_SERVICES(courierId), {
    method: 'GET',
  });
  return res.data ?? [];
}

export async function createCourierService(
  courierId: string,
  input: CreateCourierServiceInput
): Promise<CourierService> {
  const parsed = createCourierServicePayloadSchema.safeParse(input);
  if (!parsed.success) {
    throw new ProblemDetailsException({
      title: 'Validasi Layanan Kurir Gagal',
      status: 422,
      detail: parsed.error.issues[0]?.message ?? 'Data layanan kurir tidak valid.',
      invalid_params: parsed.error.issues.map((issue) => ({
        name: issue.path.join('.') || 'service',
        reason: issue.message,
      })),
    });
  }
  const res = await apiClient<CourierService>(API_ENDPOINTS.COURIER_SERVICES(courierId), {
    method: 'POST',
    idempotent: true,
    body: JSON.stringify(parsed.data),
  });
  return res.data;
}

export async function updateCourierService(
  courierId: string,
  serviceId: string,
  input: UpdateCourierServiceInput
): Promise<CourierService> {
  const parsed = updateCourierServicePayloadSchema.safeParse(input);
  if (!parsed.success) {
    throw new ProblemDetailsException({
      title: 'Validasi Layanan Kurir Gagal',
      status: 422,
      detail: parsed.error.issues[0]?.message ?? 'Data layanan kurir tidak valid.',
      invalid_params: parsed.error.issues.map((issue) => ({
        name: issue.path.join('.') || 'service',
        reason: issue.message,
      })),
    });
  }
  const res = await apiClient<CourierService>(
    API_ENDPOINTS.COURIER_SERVICE_DETAIL(courierId, serviceId),
    {
      method: 'PUT',
      idempotent: true,
      body: JSON.stringify(parsed.data),
    }
  );
  return res.data;
}

export async function updateCourierServiceStatus(
  courierId: string,
  serviceId: string,
  status: CourierStatus
): Promise<CourierService> {
  const res = await apiClient<CourierService>(
    API_ENDPOINTS.COURIER_SERVICE_STATUS(courierId, serviceId),
    {
      method: 'PATCH',
      body: JSON.stringify({ status }),
    }
  );
  return res.data;
}

export async function fetchAllShipments(
  params?: ShipmentListParams
): Promise<ApiResponse<CourierShipment[]>> {
  return apiClient<CourierShipment[]>(API_ENDPOINTS.SHIPMENTS, {
    method: 'GET',
    params: {
      page: params?.page,
      per_page: params?.per_page,
      search: params?.search?.trim() || undefined,
      date_from: params?.date_from || undefined,
      date_to: params?.date_to || undefined,
      order_number: params?.order_number?.trim() || undefined,
      courier_id: params?.courier_id,
      service_type: params?.service_type && params.service_type !== 'all' ? params.service_type : undefined,
      ongoing_only: params?.ongoing_only,
    },
  });
}

export async function fetchShipmentById(shipmentId: string): Promise<CourierShipment | null> {
  try {
    const res = await apiClient<CourierShipment>(API_ENDPOINTS.SHIPMENT_DETAIL(shipmentId), {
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

export async function createMultiPackageShipments(
  input: CreateShipmentsBatchInput
): Promise<CourierShipment[]> {
  const parsed = createMultiPackageShipmentsPayloadSchema.safeParse(input);
  if (!parsed.success) {
    throw new ProblemDetailsException({
      title: 'Validasi Pengiriman Gagal',
      status: 422,
      detail: parsed.error.issues[0]?.message ?? 'Data pengiriman multi-paket tidak valid.',
      invalid_params: parsed.error.issues.map((issue) => ({
        name: issue.path.join('.') || 'shipments',
        reason: issue.message,
      })),
    });
  }
  const res = await apiClient<CourierShipment[]>(API_ENDPOINTS.SHIPMENTS, {
    method: 'POST',
    idempotent: true,
    body: JSON.stringify(parsed.data),
  });
  return res.data;
}

export async function updateShipmentStatus(
  shipmentId: string,
  input: UpdateShipmentStatusInput
): Promise<CourierShipment> {
  const res = await apiClient<CourierShipment>(API_ENDPOINTS.SHIPMENT_STATUS(shipmentId), {
    method: 'PATCH',
    body: JSON.stringify(input),
  });
  return res.data;
}

export async function uploadShipmentReceiptPhoto(
  file: File,
  idempotencyKey?: string
): Promise<ShipmentReceiptPhoto> {
  const declaredMime =
    file.type && file.type.startsWith('image/') ? file.type : 'image/webp';

  const keyRes = await apiClient<UploadKeyResponse>(API_ENDPOINTS.ASSET_UPLOAD_KEYS, {
    method: 'POST',
    body: JSON.stringify({
      purpose: 'shipment_receipt',
      file_name: file.name,
      declared_mime_type: declaredMime,
      declared_size_bytes: file.size,
    }),
  });

  const uploadBody = new FormData();
  uploadBody.append('upload_key', keyRes.data.upload_key);
  uploadBody.append('purpose', 'shipment_receipt');
  uploadBody.append('file', file, file.name);

  const assetRes = await apiClient<AssetUploadResponse>(API_ENDPOINTS.ASSETS, {
    method: 'POST',
    idempotent: true,
    headers: { 'Idempotency-Key': idempotencyKey || generateIdempotencyKey() },
    body: uploadBody,
  });

  return {
    asset_id: assetRes.data.id,
    file_name: assetRes.data.file_name,
    mime_type: 'image/webp',
    url: assetRes.data.view_url || API_ENDPOINTS.ASSET_VIEW(assetRes.data.id),
    size_bytes: assetRes.data.size_bytes,
  };
}

export async function updateShipmentReceipt(
  shipmentId: string,
  input: UpdateShipmentReceiptInput
): Promise<CourierShipment> {
  const parsed = updateShipmentReceiptPayloadSchema.safeParse(input);
  if (!parsed.success) {
    throw new ProblemDetailsException({
      title: 'Validasi Bukti Resi Gagal',
      status: 422,
      detail: parsed.error.issues[0]?.message ?? 'Data AWB atau foto bukti resi tidak valid.',
      invalid_params: parsed.error.issues.map((issue) => ({
        name: issue.path.join('.') || 'receipt',
        reason: issue.message,
      })),
    });
  }
  const res = await apiClient<CourierShipment>(API_ENDPOINTS.SHIPMENT_RECEIPT(shipmentId), {
    method: 'PATCH',
    body: JSON.stringify(parsed.data),
  });
  return res.data;
}

export async function updateShipmentPackageStatus(
  shipmentId: string,
  packageId: string,
  status: ShipmentStatus
): Promise<void> {
  await apiClient(API_ENDPOINTS.SHIPMENT_PACKAGE_STATUS(shipmentId, packageId), {
    method: 'PATCH',
    body: JSON.stringify({ status }),
  });
}
