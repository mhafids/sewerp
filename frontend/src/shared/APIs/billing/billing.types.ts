export type PaymentMethod =
  | 'manual_transfer'
  | 'bank_transfer'
  | 'cash'
  | 'qris'
  | 'virtual_account'
  | 'ewallet'
  | 'retail_outlet'
  | 'credit_card';
export type PaymentStatus = 'recorded' | 'verified' | 'voided';
export type PaymentScheme = 'dp' | 'pelunasan' | 'custom';

export type GatewayStatus = 'pending' | 'paid' | 'expired' | 'cancelled';

export interface PaymentRecord {
  id: string;
  order_id: string;
  order_number?: string;
  customer_name?: string;
  amount: number;
  gross_amount?: number;
  gateway_fee?: number;
  net_amount?: number;
  payment_method: PaymentMethod;
  reference_number?: string;
  payment_date: string;
  proof_file_path?: string;
  proof_asset_id?: string;
  status: PaymentStatus;
  recorded_by_user_id: string;
  verified_by_user_id?: string;
  verified_at?: string;
  void_reason?: string;
  gateway_name?: string;
  gateway_id?: string;
  gateway_reference?: string;
  gateway_transaction_id?: string;
  gateway_method_code?: string;
  gateway_status?: GatewayStatus;
  payment_link_url?: string;
  payment_code?: string;
  payment_code_type?: string;
  qr_content?: string;
  qr_url?: string;
  expires_at?: string;
  created_at: string;
}

export interface BillingOrderSummary {
  id: string;
  order_number: string;
  customer_id: string;
  customer_name_snapshot: string;
  status: string;
  payment_status: 'unpaid' | 'partial' | 'paid' | 'refunded';
  total_amount: number;
  dp_target_amount: number;
  paid_amount: number;
  pending_amount?: number;
  deadline: string;
  created_at: string;
}

export interface PaymentListParams {
  page?: number | undefined;
  per_page?: number | undefined;
  search?: string | undefined;
  status?: PaymentStatus | 'all' | undefined;
  method?: PaymentMethod | 'all' | undefined;
  order_id?: string | undefined;
  date_from?: string | undefined;
  date_to?: string | undefined;
  sort_by?: 'payment_date' | 'amount' | 'status' | 'created_at' | undefined;
  sort_dir?: 'asc' | 'desc' | undefined;
}

export interface BillingOrderListParams {
  page?: number | undefined;
  per_page?: number | undefined;
  search?: string | undefined;
  payment_status?: 'all' | 'all_unpaid' | 'unpaid' | 'partial' | 'paid' | undefined;
  order_status?: string | undefined;
}

export type SumopodAuditEventType =
  'qris_create' | 'qris_paid' | 'qris_expired' | 'qris_cancel' | 'qris_error' | (string & {});

export type SumopodQrisMethodCode = string;

export interface SumopodDecryptedAuditDetail {
  payment_id?: string;
  payment_link_url?: string;
  reference_number?: string;
  status?: string;
  [key: string]: unknown;
}

export interface SumopodQrisPaymentResponse {
  order_id: string;
  status: string;
  expires_at: string;
  qr_content?: string;
  qr_url?: string;
  amount?: number;
  fee?: number;
  net_amount?: number;
  payment_method_type_code?: SumopodQrisMethodCode;
  [key: string]: unknown;
}

export interface SumopodAuditLogEntry {
  log_id: string;
  timestamp: string;
  event: SumopodAuditEventType;
  order_id: string;
  payment_method_type_code?: SumopodQrisMethodCode | undefined;
  amount?: number | undefined;
  fee?: number | undefined;
  net_amount?: number | undefined;
  status?: string | undefined;
  masked_payment_id?: string | undefined;
  masked_link_url?: string | undefined;
  actor_user_id?: string | undefined;
  encrypted_payload: import('@/shared/utils/crypto').EncryptedEnvelope;
}

export interface PaymentProofPhoto {
  asset_id: string;
  file_name: string;
  mime_type: 'image/jpeg' | 'image/png' | 'image/webp';
  url: string;
  size_bytes: number;
}

export interface RecordPaymentInput {
  order_id: string;
  amount: number;
  payment_method: PaymentMethod;
  payment_date: string;
  reference_number?: string | undefined;
  proof_file_path?: string | undefined;
  proof_asset_id?: string | undefined;
  proof_photos?: PaymentProofPhoto[] | undefined;
}

export interface VoidPaymentInput {
  reason: string;
}

// ---- Belibayar Direct API ---------------------------------------------------

export type BelibayarEnvironment = 'unconfigured' | 'sandbox' | 'live';

export interface BelibayarStatus {
  configured: boolean;
  environment: BelibayarEnvironment;
  sandbox: boolean;
  live: boolean;
  webhook_configured: boolean;
  base_url: string;
}

export interface BelibayarChannel {
  code: string;
  name: string;
  method: string;
  logo_url?: string;
  status?: string;
}

export interface BelibayarBalance {
  available: number;
  pending: number;
  hold: number;
  currency: string;
}

export interface CreateBelibayarPaymentInput {
  order_id: string;
  gateway_id: string;
  amount: number;
  expires_in_minutes?: number | undefined;
  callback_url?: string | undefined;
  success_return_url?: string | undefined;
  cancel_return_url?: string | undefined;
}

export interface BelibayarTransaction {
  id: string;
  kind: 'payment' | 'static_qris_payment' | 'payment_link' | 'withdrawal' | 'withdrawal_inquiry' | 'sandbox_simulation';
  reference: string;
  provider_id: string;
  payment_id?: string;
  order_id?: string;
  payment_method: string;
  payment_channel: string;
  status: string;
  amount: number;
  base_amount: number;
  customer_fee: number;
  provider_fee: number;
  fee_bearer: string;
  net_credit: number;
  currency: string;
  customer_name: string;
  customer_email: string;
  customer_phone: string;
  payment_url: string;
  qr_content: string;
  qr_url: string;
  va_number: string;
  static_qr_reference: string;
  static_qr_label: string;
  expires_at?: string;
  paid_at?: string;
  raw?: Record<string, unknown>;
  meta?: Record<string, unknown>;
  created_at: string;
  updated_at: string;
}

export interface BelibayarTransactionListParams {
  page?: number;
  per_page?: number;
  search?: string;
  kind?: BelibayarTransaction['kind'] | 'all';
  status?: string;
  date_from?: string;
  date_to?: string;
}

export interface CreateBelibayarPaymentLinkInput {
  reference?: string | undefined;
  amount: number;
  channels_allowed?: string[] | undefined;
  description?: string | undefined;
  customer_name?: string | undefined;
  customer_email?: string | undefined;
  customer_phone?: string | undefined;
  expiry_minutes?: number | undefined;
  success_url?: string | undefined;
  failure_url?: string | undefined;
}

export interface BelibayarPaymentLink {
  id: string;
  reference: string;
  link_id?: string;
  payment_link_url: string;
  amount: number;
  base_amount: number;
  customer_fee: number;
  currency: string;
  channels_allowed: string[];
  description: string;
  customer_name: string;
  customer_email: string;
  customer_phone: string;
  expiry_minutes: number;
  status: 'active' | 'selected' | 'paid' | 'expired' | 'cancelled';
  expires_at?: string;
  paid_at?: string;
  transaction_id: string;
  transaction?: Record<string, unknown>;
  created_at: string;
  updated_at: string;
}

export interface BelibayarStaticQR {
  id: string;
  reference: string;
  merchant_reference: string;
  label: string;
  qr_content: string;
  status: string;
  deactivated_at?: string;
  created_at: string;
  updated_at: string;
}

export interface BelibayarStaticQRPayment {
  transaction_id: string;
  amount: number;
  fee?: number;
  net_amount?: number;
  paid_at?: number;
  status: string;
}

export interface BelibayarStaticQRDetail extends BelibayarStaticQR {
  payments?: BelibayarStaticQRPayment[];
}

export interface WithdrawBank {
  code: string;
  name: string;
}

export interface WithdrawBankGroups {
  banks: WithdrawBank[];
  ewallets: WithdrawBank[];
}

export interface WithdrawInquiryInput {
  destination_type: 'bank' | 'ewallet';
  bank_code: string;
  account_no: string;
  amount: number;
}

export interface WithdrawInquiryResult {
  inquiry_id: number;
  amount: number;
  account_name: string;
  bank_code: string;
  account_no: string;
  destination_type: string;
  expires_at: number;
}

export interface WithdrawInput {
  reference?: string;
  amount: number;
  inquiry_id: number;
  account_name: string;
  type?: string;
  gratis?: boolean;
  remark?: string;
}

export interface WithdrawResult {
  reference: string;
  internal_reference: string;
  amount: number;
  fee: number;
  net_received: number;
  account_holder: string;
  bank_code: string;
  bank_account: string;
  status: string;
  remark?: string;
  failure_reason?: string;
  estimated_at?: number;
  requested_at?: number;
  gratis?: boolean;
  alasan_tidak_gratis?: string;
}

export type PaymentGatewayStatus = 'active' | 'inactive';
export type PaymentGatewayEnvironment = 'sandbox' | 'production';
export type PaymentGatewayChannel =
  'virtual_account' | 'ewallet' | 'qris' | 'bank_transfer' | 'retail_outlet' | 'credit_card' | 'cash';
export type PaymentGatewayFeeType = 'none' | 'flat' | 'percentage' | 'mixed';
export type PaymentGatewayFeeBearer = 'customer' | 'merchant';

export interface PaymentGateway {
  id: string;
  name: string;
  provider: string;
  channel_type: PaymentGatewayChannel;
  status: PaymentGatewayStatus;
  environment: PaymentGatewayEnvironment;
  is_prod_ready: boolean;
  requires_api_replacement?: boolean;
  logo_url?: string;
  description?: string;
  fee_type: PaymentGatewayFeeType;
  fee_flat?: number;
  fee_percent?: number;
  fee_bearer?: PaymentGatewayFeeBearer;
  settlement_days?: number;
  settlement_sla?: string;
  min_amount?: number;
  max_amount?: number;
  instructions?: string;
  method_type_code?: string;
  updated_at: string;
}

export interface PaymentGatewayListParams {
  page?: number | undefined;
  per_page?: number | undefined;
  search?: string | undefined;
  channel_type?: PaymentGatewayChannel | 'all' | undefined;
  fee_type?: PaymentGatewayFeeType | 'all' | undefined;
  environment?: PaymentGatewayEnvironment | 'all' | undefined;
  status?: PaymentGatewayStatus | 'all' | undefined;
  sort_by?: 'name' | 'channel_type' | 'status' | 'updated_at' | undefined;
  sort_dir?: 'asc' | 'desc' | undefined;
}

export interface UpdatePaymentGatewayStatusInput {
  status: PaymentGatewayStatus;
}

export interface UpdatePaymentGatewayFeeInput {
  fee_type: PaymentGatewayFeeType;
  fee_flat?: number | undefined;
  fee_percent?: number | undefined;
  fee_bearer: PaymentGatewayFeeBearer;
}

export interface PaymentGatewayAccount {
  id: string;
  gateway_id: string;
  bank_name: string;
  account_number: string;
  account_holder: string;
  is_primary: boolean;
  is_active: boolean;
  sort_order: number;
  created_at: string;
  updated_at: string;
}

export interface CreatePaymentGatewayAccountInput {
  account_number: string;
  account_holder: string;
  is_primary?: boolean;
  is_active?: boolean;
}

export interface UpdatePaymentGatewayAccountInput {
  account_number: string;
  account_holder: string;
  is_primary?: boolean;
  is_active?: boolean;
}
