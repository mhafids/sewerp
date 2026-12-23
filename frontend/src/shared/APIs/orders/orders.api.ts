import {
  createBelibayarPayment,
  fetchBelibayarPaymentStatus,
  fetchPaymentGateways,
} from '../billing/billing.api';
import type { PaymentRecord } from '../billing/billing.types';
import { apiClient } from '../client';
import { searchActiveCouriers, uploadShipmentReceiptPhoto } from '../couriers/couriers.api';
import type { Courier, ShipmentReceiptPhoto } from '../couriers/couriers.types';
import { searchCustomersLookup } from '../customers/customers.api';
import type { CustomerLookupItem } from '../customers/customers.types';
import { API_ENDPOINTS } from '../endpoints';
import {
  buildMockupFormData,
  fetchPriceListById,
  searchPriceListsLookup,
  uploadPriceListMockup,
} from '../price-lists/price-lists.api';
import type { PriceList, PriceListMockup } from '../price-lists/price-lists.types';
import { fetchActiveSurchargesByScope } from '../surcharges/surcharges.api';
import type { Surcharge, SurchargeScope } from '../surcharges/surcharges.types';
import { ProblemDetailsException, type ApiResponse } from '../types';
import { processMockupFile, processReceiptImageFile } from '@/shared/utils/imageToWebp';
import {
  orderFormSchema,
  orderPaymentSchema,
  orderQcCheckSchema,
  orderShipSchema,
} from './orders.schema';
import type {
  AvailableOrderCustomer,
  OrderCalendarResponse,
  OrderFormInput,
  OrderListParams,
  OrderPaymentGatewayOption,
  OrderPaymentInput,
  OrderQcCheckInput,
  OrderRecord,
  OrderShipInput,
} from './orders.types';

export function resetOrdersStore(): void {
  // No-op: backed by Go REST API
}

function throwZodValidation(
  title: string,
  issues: ReadonlyArray<{ path: PropertyKey[]; message: string }>,
  fallbackScope: string
): never {
  throw new ProblemDetailsException({
    title,
    status: 422,
    detail: issues[0]?.message ?? 'Data tidak valid.',
    invalid_params: issues.map((issue) => ({
      name: issue.path.join('.') || fallbackScope,
      reason: issue.message,
    })),
  });
}

export async function fetchOrders(
  params?: OrderListParams
): Promise<ApiResponse<OrderRecord[]>> {
  return apiClient<OrderRecord[]>(API_ENDPOINTS.ORDERS, {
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
      archived: params?.archived,
      has_price_list: params?.has_price_list,
      sort_by: params?.sort_by,
      sort_dir: params?.sort_dir,
    },
  });
}

export async function fetchOrderById(id: string): Promise<OrderRecord | null> {
  try {
    const res = await apiClient<OrderRecord>(API_ENDPOINTS.ORDER_DETAIL(id), {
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

export async function fetchAvailableOrderCustomers(): Promise<AvailableOrderCustomer[]> {
  const res = await apiClient<AvailableOrderCustomer[]>(
    API_ENDPOINTS.ORDERS_AVAILABLE_CUSTOMERS,
    { method: 'GET' }
  );
  return res.data ?? [];
}

export async function searchOrderCustomers(q: string): Promise<CustomerLookupItem[]> {
  return searchCustomersLookup(q);
}

export async function fetchCustomerPriceLists(customerId: string): Promise<PriceList[]> {
  if (!customerId) return [];
  const lookups = await searchPriceListsLookup(customerId, '');
  const details = await Promise.all(
    lookups
      .filter((item) => item.status === 'active')
      .map((item) => fetchPriceListById(item.id))
  );
  return details.filter((d): d is PriceList => Boolean(d));
}

export async function fetchOrderSurchargesByScope(scope: SurchargeScope): Promise<Surcharge[]> {
  return fetchActiveSurchargesByScope(scope, '');
}

export async function fetchOrderCouriers(): Promise<Courier[]> {
  return searchActiveCouriers('');
}

export async function fetchOrderPaymentGateways(): Promise<OrderPaymentGatewayOption[]> {
  const res = await fetchPaymentGateways({ status: 'active', per_page: 100 });
  return (res.data ?? []).map((gw) => ({ ...gw }));
}

export async function uploadOrderMockup(file: File): Promise<PriceListMockup> {
  const processed = await processMockupFile(file);
  const formData = buildMockupFormData(processed.file);
  return uploadPriceListMockup(formData);
}

export async function uploadOrderReceiptPhoto(file: File): Promise<ShipmentReceiptPhoto> {
  const processed = await processReceiptImageFile(file);
  return uploadShipmentReceiptPhoto(processed.file);
}

export async function createOrder(
  input: OrderFormInput,
  idempotencyKey?: string
): Promise<OrderRecord> {
  const parsed = orderFormSchema.safeParse(input);
  if (!parsed.success) {
    throwZodValidation('Validasi Order Gagal', parsed.error.issues, 'order');
  }
  const res = await apiClient<OrderRecord>(API_ENDPOINTS.ORDERS, {
    method: 'POST',
    idempotent: true,
    headers: idempotencyKey ? { 'Idempotency-Key': idempotencyKey } : undefined,
    body: JSON.stringify(parsed.data),
  });
  return res.data;
}

export async function updateOrder(
  id: string,
  input: OrderFormInput,
  idempotencyKey?: string
): Promise<OrderRecord> {
  const parsed = orderFormSchema.safeParse(input);
  if (!parsed.success) {
    throwZodValidation('Validasi Order Gagal', parsed.error.issues, 'order');
  }
  const res = await apiClient<OrderRecord>(API_ENDPOINTS.ORDER_DETAIL(id), {
    method: 'PUT',
    idempotent: true,
    headers: idempotencyKey ? { 'Idempotency-Key': idempotencyKey } : undefined,
    body: JSON.stringify(parsed.data),
  });
  return res.data;
}

export async function archiveOrder(id: string, archived = true): Promise<OrderRecord> {
  const res = await apiClient<OrderRecord>(API_ENDPOINTS.ORDER_ARCHIVE(id), {
    method: 'PATCH',
    body: JSON.stringify({ archived }),
  });
  return res.data;
}

export async function deleteOrder(id: string): Promise<{ id: string }> {
  const res = await apiClient<{ id: string }>(API_ENDPOINTS.ORDER_DETAIL(id), {
    method: 'DELETE',
  });
  return res.data;
}

export async function processOrderToPayment(
  id: string,
  idempotencyKey?: string
): Promise<OrderRecord> {
  const res = await apiClient<OrderRecord>(API_ENDPOINTS.ORDER_PROCESS(id), {
    method: 'POST',
    idempotent: true,
    headers: idempotencyKey ? { 'Idempotency-Key': idempotencyKey } : undefined,
  });
  return res.data;
}

export async function submitOrderQc(id: string, input: OrderQcCheckInput): Promise<OrderRecord> {
  const parsed = orderQcCheckSchema.safeParse(input);
  if (!parsed.success) {
    throwZodValidation('Validasi QC Gagal', parsed.error.issues, 'qc');
  }
  const res = await apiClient<OrderRecord>(API_ENDPOINTS.ORDER_QC(id), {
    method: 'PATCH',
    body: JSON.stringify(parsed.data),
  });
  return res.data;
}

export async function shipOrder(
  id: string,
  input: OrderShipInput,
  idempotencyKey?: string
): Promise<OrderRecord> {
  const parsed = orderShipSchema.safeParse(input);
  if (!parsed.success) {
    throwZodValidation('Validasi Pengiriman Gagal', parsed.error.issues, 'shipment');
  }
  const res = await apiClient<OrderRecord>(API_ENDPOINTS.ORDER_SHIP(id), {
    method: 'POST',
    idempotent: true,
    headers: idempotencyKey ? { 'Idempotency-Key': idempotencyKey } : undefined,
    body: JSON.stringify(parsed.data),
  });
  return res.data;
}

export async function completeOrder(
  id: string,
  idempotencyKey?: string
): Promise<OrderRecord> {
  const res = await apiClient<OrderRecord>(API_ENDPOINTS.ORDER_COMPLETE(id), {
    method: 'POST',
    idempotent: true,
    headers: idempotencyKey ? { 'Idempotency-Key': idempotencyKey } : undefined,
  });
  return res.data;
}

export async function createOrderBelibayarPayment(
  orderId: string,
  gateway: Pick<OrderPaymentGatewayOption, 'id'>,
  amount: number
): Promise<PaymentRecord> {
  const origin = typeof window !== 'undefined' ? window.location.origin : '';
  return createBelibayarPayment({
    order_id: orderId,
    gateway_id: gateway.id,
    amount,
    expires_in_minutes: 1440,
    success_return_url: origin ? `${origin}/orders/${orderId}/payment` : undefined,
    cancel_return_url: origin ? `${origin}/orders/${orderId}/payment` : undefined,
  });
}

export async function checkOrderBelibayarPaymentStatus(
  paymentId: string
): Promise<PaymentRecord> {
  return fetchBelibayarPaymentStatus(paymentId);
}

export async function payOrder(
  id: string,
  input: OrderPaymentInput,
  idempotencyKey?: string
): Promise<OrderRecord> {
  const parsed = orderPaymentSchema.safeParse(input);
  if (!parsed.success) {
    throwZodValidation('Validasi Pembayaran Gagal', parsed.error.issues, 'payment');
  }
  const res = await apiClient<OrderRecord>(API_ENDPOINTS.ORDER_PAY(id), {
    method: 'POST',
    idempotent: true,
    headers: idempotencyKey ? { 'Idempotency-Key': idempotencyKey } : undefined,
    body: JSON.stringify(parsed.data),
  });
  return res.data;
}

export async function pauseOrder(id: string, reason: string): Promise<OrderRecord> {
  const res = await apiClient<OrderRecord>(API_ENDPOINTS.ORDER_PAUSE(id), {
    method: 'POST',
    body: JSON.stringify({ reason }),
  });
  return res.data;
}

export async function resumeOrder(id: string): Promise<OrderRecord> {
  const res = await apiClient<OrderRecord>(API_ENDPOINTS.ORDER_RESUME(id), {
    method: 'POST',
    body: JSON.stringify({}),
  });
  return res.data;
}

export async function fetchOrderCalendar(
  year: number,
  month: number
): Promise<OrderCalendarResponse> {
  const res = await apiClient<OrderCalendarResponse>(API_ENDPOINTS.ORDERS_CALENDAR, {
    method: 'GET',
    params: { year, month },
  });
  return res.data;
}
