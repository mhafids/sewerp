import { apiClient, generateIdempotencyKey } from '../client';
import { API_ENDPOINTS } from '../endpoints';
import type {
  AssetAccessLinkResponse,
  AssetUploadResponse,
  UploadKeyResponse,
} from '../price-lists/price-lists.api';
import { ProblemDetailsException, type ApiResponse } from '../types';
import {
  belibayarLinkPayloadSchema,
  belibayarPaymentPayloadSchema,
  recordPaymentPayloadSchema,
  standardPerPageSchema,
  updatePaymentGatewayFeePayloadSchema,
  updatePaymentGatewayStatusPayloadSchema,
  voidPaymentPayloadSchema,
} from './billing.schema';
import type {
  BelibayarBalance,
  BelibayarChannel,
  BelibayarPaymentLink,
  BelibayarStaticQR,
  BelibayarStaticQRDetail,
  BelibayarStatus,
  BelibayarTransaction,
  BelibayarTransactionListParams,
  BillingOrderListParams,
  BillingOrderSummary,
  CreateBelibayarPaymentInput,
  CreateBelibayarPaymentLinkInput,
  PaymentGateway,
  PaymentGatewayAccount,
  PaymentGatewayListParams,
  CreatePaymentGatewayAccountInput,
  UpdatePaymentGatewayAccountInput,
  PaymentListParams,
  PaymentProofPhoto,
  PaymentRecord,
  RecordPaymentInput,
  UpdatePaymentGatewayFeeInput,
  UpdatePaymentGatewayStatusInput,
  VoidPaymentInput,
  WithdrawBank,
  WithdrawBankGroups,
  WithdrawInquiryInput,
  WithdrawInquiryResult,
  WithdrawInput,
  WithdrawResult,
} from './billing.types';

function throwValidationError(
  title: string,
  issues: ReadonlyArray<{ path: PropertyKey[]; message: string }>,
  fallbackScope: string
): never {
  throw new ProblemDetailsException({
    title,
    status: 422,
    detail: issues[0]?.message ?? 'Input tidak valid.',
    invalid_params: issues.map((issue) => ({
      name: issue.path.join('.') || fallbackScope,
      reason: issue.message,
    })),
  });
}

function sanitizePerPage(perPage?: number): number | undefined {
  if (perPage === undefined) return undefined;
  const parsed = standardPerPageSchema.safeParse(perPage);
  return parsed.success ? parsed.data : 10;
}

export async function fetchPayments(
  params?: PaymentListParams
): Promise<ApiResponse<PaymentRecord[]>> {
  return apiClient<PaymentRecord[]>(API_ENDPOINTS.PAYMENTS, {
    method: 'GET',
    params: {
      page: params?.page,
      per_page: sanitizePerPage(params?.per_page),
      search: params?.search?.trim() || undefined,
      status: params?.status && params.status !== 'all' ? params.status : undefined,
      method: params?.method && params.method !== 'all' ? params.method : undefined,
      order_id: params?.order_id || undefined,
      date_from: params?.date_from || undefined,
      date_to: params?.date_to || undefined,
      sort_by: params?.sort_by,
      sort_dir: params?.sort_dir,
    },
  });
}

export async function fetchPaymentById(id: string): Promise<PaymentRecord | null> {
  try {
    const res = await apiClient<PaymentRecord>(API_ENDPOINTS.PAYMENT_DETAIL(id), {
      method: 'GET',
    });
    return res.data;
  } catch (err) {
    if (err instanceof ProblemDetailsException && err.problem.status === 404) {
      return null;
    }
    if (
      err instanceof ProblemDetailsException &&
      (err.problem.status === 405 || err.problem.status === 501)
    ) {
      const list = await fetchPayments({ page: 1, per_page: 100 });
      return list.data.find((p) => p.id === id) ?? null;
    }
    throw err;
  }
}

export async function fetchBillingOrders(
  params?: BillingOrderListParams
): Promise<ApiResponse<BillingOrderSummary[]>> {
  return apiClient<BillingOrderSummary[]>(API_ENDPOINTS.ORDERS, {
    method: 'GET',
    params: {
      page: params?.page,
      per_page: sanitizePerPage(params?.per_page),
      search: params?.search?.trim() || undefined,
      status:
        params?.order_status && params.order_status !== 'all'
          ? params.order_status
          : undefined,
      payment_status:
        params?.payment_status && params.payment_status !== 'all'
          ? params.payment_status
          : undefined,
    },
  });
}

export async function fetchBillingOrderById(orderId: string): Promise<BillingOrderSummary | null> {
  try {
    const res = await apiClient<BillingOrderSummary>(API_ENDPOINTS.ORDER_DETAIL(orderId), {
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

export async function uploadPaymentProof(
  file: File,
  idempotencyKey?: string
): Promise<PaymentProofPhoto> {
  const allowedMimes = ['image/jpeg', 'image/png', 'image/webp'] as const;
  const mime = (allowedMimes as readonly string[]).includes(file.type)
    ? (file.type as PaymentProofPhoto['mime_type'])
    : 'image/webp';

  const keyRes = await apiClient<UploadKeyResponse>(API_ENDPOINTS.ASSET_UPLOAD_KEYS, {
    method: 'POST',
    body: JSON.stringify({
      purpose: 'payment_proof',
      file_name: file.name,
      declared_mime_type: mime,
      declared_size_bytes: file.size,
    }),
  });

  const uploadBody = new FormData();
  uploadBody.append('upload_key', keyRes.data.upload_key);
  uploadBody.append('purpose', 'payment_proof');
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
    mime_type: mime,
    url: assetRes.data.view_url || API_ENDPOINTS.ASSET_VIEW(assetRes.data.id),
    size_bytes: assetRes.data.size_bytes,
  };
}

export async function resolvePaymentProofAccessUrl(assetId: string): Promise<string> {
  try {
    const res = await apiClient<AssetAccessLinkResponse>(API_ENDPOINTS.ASSET_ACCESS_LINKS(assetId), {
      method: 'POST',
      body: JSON.stringify({ action: 'view' }),
    });
    return res.data.url;
  } catch {
    return API_ENDPOINTS.ASSET_VIEW(assetId);
  }
}

export async function recordPayment(
  input: RecordPaymentInput,
  idempotencyKey?: string
): Promise<{ id: string }> {
  const parsed = recordPaymentPayloadSchema.safeParse(input);
  if (!parsed.success) {
    throwValidationError('Validasi Pembayaran Gagal', parsed.error.issues, 'payment');
  }

  const data = parsed.data;
  const firstPhoto = data.proof_photos?.[0];
  const proofPath = firstPhoto?.url || data.proof_file_path;
  const proofAssetId = firstPhoto?.asset_id || data.proof_asset_id;

  const res = await apiClient<{ id: string }>(API_ENDPOINTS.PAYMENTS, {
    method: 'POST',
    idempotent: true,
    headers: idempotencyKey ? { 'Idempotency-Key': idempotencyKey } : undefined,
    body: JSON.stringify({
      transaction: {
        order_id: data.order_id,
        amount: data.amount,
        method: data.payment_method,
        reference: data.reference_number || undefined,
        payment_date: data.payment_date,
        proof_file_path: proofPath || undefined,
        proof_asset_id: proofAssetId || undefined,
      },
    }),
  });
  return res.data;
}

export async function verifyPayment(paymentId: string): Promise<void> {
  await apiClient(API_ENDPOINTS.PAYMENT_VERIFY(paymentId), {
    method: 'POST',
  });
}

export async function voidPayment(paymentId: string, input: VoidPaymentInput): Promise<void> {
  const parsed = voidPaymentPayloadSchema.safeParse(input);
  if (!parsed.success) {
    throwValidationError('Validasi Pembatalan Gagal', parsed.error.issues, 'void');
  }
  await apiClient(API_ENDPOINTS.PAYMENT_VOID(paymentId), {
    method: 'POST',
    body: JSON.stringify({ void: { reason: parsed.data.reason } }),
  });
}

// ---- Belibayar Direct API ---------------------------------------------------

export async function fetchBelibayarStatus(): Promise<BelibayarStatus> {
  const res = await apiClient<BelibayarStatus>(API_ENDPOINTS.BELIBAYAR_STATUS, { method: 'GET' });
  return res.data;
}

export async function fetchBelibayarBalance(): Promise<BelibayarBalance> {
  const res = await apiClient<BelibayarBalance>(API_ENDPOINTS.BELIBAYAR_BALANCE, {
    method: 'GET',
  });
  return res.data;
}

export async function fetchBelibayarChannels(): Promise<BelibayarChannel[]> {
  const res = await apiClient<{ channels: BelibayarChannel[] }>(
    API_ENDPOINTS.BELIBAYAR_CHANNELS,
    { method: 'GET' }
  );
  return res.data.channels;
}

export async function syncBelibayarGateways(): Promise<{
  created: number;
  updated: number;
  channels: number;
}> {
  const res = await apiClient<{ created: number; updated: number; channels: number }>(
    API_ENDPOINTS.BELIBAYAR_SYNC_GATEWAYS,
    { method: 'POST' }
  );
  return res.data;
}

export async function createBelibayarPayment(
  input: CreateBelibayarPaymentInput,
  idempotencyKey?: string
): Promise<PaymentRecord> {
  const parsed = belibayarPaymentPayloadSchema.safeParse(input);
  if (!parsed.success) {
    throwValidationError('Validasi Pembayaran Belibayar Gagal', parsed.error.issues, 'payment');
  }
  const res = await apiClient<PaymentRecord>(API_ENDPOINTS.BELIBAYAR_PAYMENTS, {
    method: 'POST',
    idempotent: true,
    headers: idempotencyKey ? { 'Idempotency-Key': idempotencyKey } : undefined,
    body: JSON.stringify(parsed.data),
  });
  return res.data;
}

export async function fetchBelibayarPaymentStatus(id: string): Promise<PaymentRecord> {
  const res = await apiClient<PaymentRecord>(API_ENDPOINTS.BELIBAYAR_PAYMENT_STATUS(id), {
    method: 'GET',
  });
  return res.data;
}

export async function cancelBelibayarPayment(
  id: string,
  reason?: string
): Promise<PaymentRecord> {
  const res = await apiClient<PaymentRecord>(API_ENDPOINTS.BELIBAYAR_PAYMENT_CANCEL(id), {
    method: 'POST',
    body: JSON.stringify({ reason: reason || '' }),
  });
  return res.data;
}

export async function simulateBelibayarPayment(
  id: string,
  action: 'success' | 'expire'
): Promise<PaymentRecord> {
  const res = await apiClient<PaymentRecord>(API_ENDPOINTS.BELIBAYAR_PAYMENT_SIMULATE(id), {
    method: 'POST',
    body: JSON.stringify({ action }),
  });
  return res.data;
}

export async function fetchPendingBelibayarPayment(
  orderId: string
): Promise<PaymentRecord | null> {
  try {
    const res = await apiClient<PaymentRecord>(API_ENDPOINTS.BELIBAYAR_PENDING_PAYMENT(orderId), {
      method: 'GET',
    });
    return res.data;
  } catch (err) {
    if (err instanceof ProblemDetailsException && err.problem.status === 404) return null;
    throw err;
  }
}

export async function fetchBelibayarTransactions(
  params?: BelibayarTransactionListParams
): Promise<ApiResponse<BelibayarTransaction[]>> {
  return apiClient<BelibayarTransaction[]>(API_ENDPOINTS.BELIBAYAR_TRANSACTIONS, {
    method: 'GET',
    params: {
      page: params?.page,
      per_page: sanitizePerPage(params?.per_page),
      search: params?.search?.trim() || undefined,
      kind: params?.kind && params.kind !== 'all' ? params.kind : undefined,
      status: params?.status || undefined,
      date_from: params?.date_from || undefined,
      date_to: params?.date_to || undefined,
    },
  });
}

export async function createBelibayarPaymentLink(
  input: CreateBelibayarPaymentLinkInput
): Promise<BelibayarPaymentLink> {
  const parsed = belibayarLinkPayloadSchema.safeParse(input);
  if (!parsed.success) {
    throwValidationError('Validasi Tautan Pembayaran Gagal', parsed.error.issues, 'payment_link');
  }
  const res = await apiClient<BelibayarPaymentLink>(API_ENDPOINTS.BELIBAYAR_PAYMENT_LINKS, {
    method: 'POST',
    body: JSON.stringify(parsed.data),
  });
  return res.data;
}

export async function fetchBelibayarPaymentLinks(params?: {
  page?: number;
  per_page?: number;
  status?: string;
  search?: string;
}): Promise<ApiResponse<BelibayarPaymentLink[]>> {
  return apiClient<BelibayarPaymentLink[]>(API_ENDPOINTS.BELIBAYAR_PAYMENT_LINKS, {
    method: 'GET',
    params: {
      page: params?.page,
      per_page: sanitizePerPage(params?.per_page),
      status: params?.status && params.status !== 'all' ? params.status : undefined,
      search: params?.search?.trim() || undefined,
    },
  });
}

export async function refreshBelibayarPaymentLink(id: string): Promise<BelibayarPaymentLink> {
  const res = await apiClient<BelibayarPaymentLink>(
    API_ENDPOINTS.BELIBAYAR_PAYMENT_LINK_STATUS(id),
    { method: 'POST' }
  );
  return res.data;
}

export async function cancelBelibayarPaymentLink(
  id: string,
  reason?: string
): Promise<BelibayarPaymentLink> {
  const res = await apiClient<BelibayarPaymentLink>(
    API_ENDPOINTS.BELIBAYAR_PAYMENT_LINK_CANCEL(id),
    { method: 'POST', body: JSON.stringify({ reason: reason || '' }) }
  );
  return res.data;
}

export async function createBelibayarStaticQR(input: {
  label: string;
  reference?: string;
}): Promise<BelibayarStaticQR> {
  const res = await apiClient<BelibayarStaticQR>(API_ENDPOINTS.BELIBAYAR_STATIC_QRIS, {
    method: 'POST',
    body: JSON.stringify(input),
  });
  return res.data;
}

export async function fetchBelibayarStaticQR(params?: {
  page?: number;
  per_page?: number;
  status?: string;
  search?: string;
}): Promise<ApiResponse<BelibayarStaticQR[]>> {
  return apiClient<BelibayarStaticQR[]>(API_ENDPOINTS.BELIBAYAR_STATIC_QRIS, {
    method: 'GET',
    params: {
      page: params?.page,
      per_page: sanitizePerPage(params?.per_page),
      status: params?.status && params.status !== 'all' ? params.status : undefined,
      search: params?.search?.trim() || undefined,
    },
  });
}

export async function fetchBelibayarStaticQRDetail(
  id: string
): Promise<BelibayarStaticQRDetail> {
  const res = await apiClient<BelibayarStaticQRDetail>(
    API_ENDPOINTS.BELIBAYAR_STATIC_QRIS_DETAIL(id),
    { method: 'GET' }
  );
  return res.data;
}

export async function deactivateBelibayarStaticQR(id: string): Promise<BelibayarStaticQR> {
  const res = await apiClient<BelibayarStaticQR>(
    API_ENDPOINTS.BELIBAYAR_STATIC_QRIS_DEACTIVATE(id),
    { method: 'POST' }
  );
  return res.data;
}

export async function simulateBelibayarStaticQR(
  id: string,
  amount: number
): Promise<Record<string, unknown>> {
  const res = await apiClient<Record<string, unknown>>(
    API_ENDPOINTS.BELIBAYAR_STATIC_QRIS_SIMULATE(id),
    { method: 'POST', body: JSON.stringify({ amount }) }
  );
  return res.data;
}

export async function fetchBelibayarWithdrawBanks(): Promise<WithdrawBankGroups> {
  const res = await apiClient<WithdrawBankGroups>(
    API_ENDPOINTS.BELIBAYAR_WITHDRAW_BANKS,
    { method: 'GET' }
  );
  return res.data;
}

export async function belibayarWithdrawInquiry(
  input: WithdrawInquiryInput
): Promise<WithdrawInquiryResult> {
  const res = await apiClient<WithdrawInquiryResult>(API_ENDPOINTS.BELIBAYAR_WITHDRAW_INQUIRY, {
    method: 'POST',
    body: JSON.stringify(input),
  });
  return res.data;
}

export async function belibayarWithdraw(input: WithdrawInput): Promise<WithdrawResult> {
  const res = await apiClient<WithdrawResult>(API_ENDPOINTS.BELIBAYAR_WITHDRAW, {
    method: 'POST',
    body: JSON.stringify(input),
  });
  return res.data;
}

export async function fetchBelibayarWithdrawStatus(reference: string): Promise<WithdrawResult> {
  const res = await apiClient<WithdrawResult>(
    API_ENDPOINTS.BELIBAYAR_WITHDRAW_STATUS(reference),
    { method: 'GET' }
  );
  return res.data;
}

export async function fetchPaymentGateways(
  params?: PaymentGatewayListParams
): Promise<ApiResponse<PaymentGateway[]>> {
  return apiClient<PaymentGateway[]>(API_ENDPOINTS.PAYMENT_GATEWAYS, {
    method: 'GET',
    params: {
      page: params?.page,
      per_page: sanitizePerPage(params?.per_page),
      search: params?.search?.trim() || undefined,
      channel_type:
        params?.channel_type && params.channel_type !== 'all'
          ? params.channel_type
          : undefined,
      fee_type: params?.fee_type && params.fee_type !== 'all' ? params.fee_type : undefined,
      environment:
        params?.environment && params.environment !== 'all' ? params.environment : undefined,
      status: params?.status && params.status !== 'all' ? params.status : undefined,
      sort_by: params?.sort_by,
      sort_dir: params?.sort_dir,
    },
  });
}

export async function fetchPaymentGatewayById(id: string): Promise<PaymentGateway | null> {
  try {
    const res = await apiClient<PaymentGateway>(API_ENDPOINTS.PAYMENT_GATEWAY_DETAIL(id), {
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

export async function updatePaymentGatewayStatus(
  id: string,
  input: UpdatePaymentGatewayStatusInput
): Promise<PaymentGateway> {
  const parsed = updatePaymentGatewayStatusPayloadSchema.safeParse(input);
  if (!parsed.success) {
    throwValidationError('Validasi Status Pembayaran Online Gagal', parsed.error.issues, 'gateway');
  }
  const res = await apiClient<PaymentGateway>(API_ENDPOINTS.PAYMENT_GATEWAY_STATUS(id), {
    method: 'PATCH',
    body: JSON.stringify(parsed.data),
  });
  return res.data;
}

export async function updatePaymentGatewayFee(
  id: string,
  input: UpdatePaymentGatewayFeeInput
): Promise<PaymentGateway> {
  const parsed = updatePaymentGatewayFeePayloadSchema.safeParse(input);
  if (!parsed.success) {
    throwValidationError('Validasi Fee Pembayaran Online Gagal', parsed.error.issues, 'fee');
  }
  const res = await apiClient<PaymentGateway>(API_ENDPOINTS.PAYMENT_GATEWAY_FEE(id), {
    method: 'PATCH',
    body: JSON.stringify(parsed.data),
  });
  return res.data;
}


export async function fetchManualTransferAccounts(): Promise<PaymentGatewayAccount[]> {
  const res = await apiClient<PaymentGatewayAccount[]>(API_ENDPOINTS.MANUAL_TRANSFER_ACCOUNTS, {
    method: 'GET',
    requiresAuth: false,
  });
  return res.data;
}

export async function fetchGatewayAccounts(gatewayId: string): Promise<PaymentGatewayAccount[]> {
  const res = await apiClient<PaymentGatewayAccount[]>(
    API_ENDPOINTS.PAYMENT_GATEWAY_ACCOUNTS(gatewayId),
    { method: 'GET' }
  );
  return res.data;
}

export async function createGatewayAccount(
  gatewayId: string,
  input: CreatePaymentGatewayAccountInput
): Promise<PaymentGatewayAccount> {
  const res = await apiClient<PaymentGatewayAccount>(
    API_ENDPOINTS.PAYMENT_GATEWAY_ACCOUNTS(gatewayId),
    { method: 'POST', body: JSON.stringify(input) }
  );
  return res.data;
}

export async function updateGatewayAccount(
  gatewayId: string,
  accountId: string,
  input: UpdatePaymentGatewayAccountInput
): Promise<PaymentGatewayAccount> {
  const res = await apiClient<PaymentGatewayAccount>(
    API_ENDPOINTS.PAYMENT_GATEWAY_ACCOUNT(gatewayId, accountId),
    { method: 'PATCH', body: JSON.stringify(input) }
  );
  return res.data;
}

export async function deleteGatewayAccount(gatewayId: string, accountId: string): Promise<void> {
  await apiClient(API_ENDPOINTS.PAYMENT_GATEWAY_ACCOUNT(gatewayId, accountId), { method: 'DELETE' });
}
