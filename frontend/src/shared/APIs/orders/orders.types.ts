import type { PaymentGateway, PaymentGatewayChannel } from '../billing/billing.types';
import type { ShipmentReceiptPhoto } from '../couriers/couriers.types';
import type { PriceListMockup } from '../price-lists/price-lists.types';

export type OrderWorkflowStatus = 'draft' | 'waiting-payment' | 'process' | 'shipment' | 'completed';

export type OrderPaymentScheme = 'cash' | 'dp';

export interface OrderBankAccountInfo {
  bank_name: string;
  account_number: string;
  account_holder: string;
}

export interface OrderPaymentGatewayOption extends PaymentGateway {
  bank_account?: OrderBankAccountInfo;
}

export type OrderSizeOption =
  | 'XXS'
  | 'XS'
  | 'S'
  | 'M'
  | 'L'
  | 'XL'
  | '2XL'
  | '3XL'
  | '4XL'
  | '5XL'
  | '6XL'
  | '7XL'
  | 'All Size'
  | 'Kids S'
  | 'Kids M'
  | 'Kids L'
  | 'Kids XL'
  | 'Custom';

export interface OrderItemSizeRow {
  id?: string;
  size: OrderSizeOption;
  qty: number;
  unit_price: number;
  per_size_surcharge_ids: string[];
  subtotal: number;
}

export interface OrderItemSizeRowInput {
  id?: string | undefined;
  size: OrderSizeOption;
  qty: number;
  unit_price: number;
  per_size_surcharge_ids: string[];
}

export interface OrderDetailItem {
  id: string;
  price_list_item_id?: string;
  sku?: string;
  product_name: string;
  description: string;
  mockups: PriceListMockup[];
  per_item_surcharge_ids: string[];
  base_days?: number;
  surcharge_days?: number;
  estimated_days?: number;
  sizes: OrderItemSizeRow[];
  total_qty: number;
  subtotal: number;
}

export interface OrderDetailItemInput {
  id?: string | undefined;
  price_list_item_id?: string | undefined;
  sku?: string | undefined;
  product_name: string;
  description: string;
  mockups: PriceListMockup[];
  per_item_surcharge_ids: string[];
  duration_days?: number | undefined;
  sizes: OrderItemSizeRowInput[];
}

export interface OrderShipmentInfo {
  courier_id: string;
  courier_name: string;
  service_id?: string;
  service_name?: string;
  weight_grams: number;
  length_cm: number;
  width_cm: number;
  height_cm: number;
  dimensions_cm: string;
  tracking_number: string;
  receipt_photos: ShipmentReceiptPhoto[];
  shipped_at: string;
}

export interface OrderPaymentLog {
  id: string;
  scheme: OrderPaymentScheme;
  dp_percent?: number;
  amount: number;
  gateway_fee: number;
  total_paid: number;
  payment_gateway_id: string;
  payment_gateway_name: string;
  payment_channel_type: PaymentGatewayChannel;
  bank_account?: OrderBankAccountInfo;
  reference_no?: string;
  /** Reference transaksi gateway (Belibayar) untuk rekonsiliasi. */
  gateway_reference?: string;
  /** Status gateway mentah dari billing.payments ("pending" | "paid" | "expired" | "cancelled"). */
  gateway_status?: string;
  /** Batas waktu instruksi pembayaran gateway (ISO). Lewat dari ini = kedaluwarsa. */
  expires_at?: string;
  status: 'pending' | 'paid' | 'failed';
  paid_at: string;
  notes?: string;
}

export interface OrderStatusLog {
  id: string;
  from_status: OrderWorkflowStatus | null;
  to_status: OrderWorkflowStatus;
  action_label: string;
  note?: string;
  actor_name: string;
  created_at: string;
}

export interface OrderPause {
  id: string;
  order_id: string;
  paused_at: string;
  paused_by_user_id?: string;
  reason: string;
  resumed_at?: string;
  resumed_by_user_id?: string;
}

export interface OrderShippingPlan {
  order_id: string;
  customer_address_id?: string;
  address_label?: string;
  recipient_name?: string;
  recipient_phone?: string;
  address_street?: string;
  address_city?: string;
  address_province?: string;
  address_postal_code?: string;
  destination_area_id?: string;
  destination_latitude?: string;
  destination_longitude?: string;
  weight_source: 'estimated' | 'actual' | string;
  estimated_weight_grams: number;
  weight_grams: number;
  length_cm: number;
  width_cm: number;
  height_cm: number;
  courier_id?: string;
  service_id?: string;
  biteship_quote_id?: string;
  external_courier_code?: string;
  external_service_code?: string;
  courier_name?: string;
  service_name?: string;
  shipping_fee: number;
  updated_at?: string;
}

export interface OrderShippingInput {
  customer_address_id: string;
  weight_grams?: number | undefined;
  length_cm?: number | undefined;
  width_cm?: number | undefined;
  height_cm?: number | undefined;
  courier_id?: string | undefined;
  service_id?: string | undefined;
  biteship_quote_id?: string | undefined;
  external_courier_code?: string | undefined;
  external_service_code?: string | undefined;
  destination_area_id?: string | undefined;
  destination_latitude?: string | undefined;
  destination_longitude?: string | undefined;
}

export interface OrderRecord {
  id: string;
  code: string; // TR + base32(yyyymmdd + 1digit seq + 5digit random)
  name: string;
  customer_id: string;
  customer_name: string;
  customer_code: string;
  price_list_id?: string;
  price_list_name?: string;
  description?: string;
  shipping_fee: number;
  per_order_surcharge_ids: string[];
  items: OrderDetailItem[];
  subtotal_items: number;
  total_per_order_surcharges: number;
  grand_total: number;
  estimated_days?: number;
  start_date?: string;
  estimated_end_date?: string;
  paused_at?: string;
  pauses?: OrderPause[];
  paid_amount: number;
  deadline?: string;
  status: OrderWorkflowStatus;
  is_archived: boolean;
  qc_ready: boolean;
  chain_valid?: boolean;
  shipment?: OrderShipmentInfo;
  shipping_plan?: OrderShippingPlan;
  payment_logs: OrderPaymentLog[];
  status_logs: OrderStatusLog[];
  created_at: string;
  updated_at: string;
}

export interface OrderListParams {
  page?: number | undefined;
  per_page?: number | undefined;
  search?: string | undefined;
  customer_ids?: string[] | undefined;
  status?: OrderWorkflowStatus | 'all' | undefined;
  archived?: 'active' | 'archived' | 'all' | undefined;
  has_price_list?: 'all' | 'yes' | 'no' | undefined;
  sort_by?: 'created_at' | 'name' | 'customer_name' | 'grand_total' | 'status' | undefined;
  sort_dir?: 'asc' | 'desc' | undefined;
}

export interface OrderFormInput {
  customer_id: string;
  name: string;
  description?: string | undefined;
  deadline: string;
  price_list_id?: string | undefined;
  shipping_fee: number;
  per_order_surcharge_ids: string[];
  items: OrderDetailItemInput[];
  shipping?: OrderShippingInput | undefined;
}

export interface OrderQcCheckInput {
  qc_ready: boolean;
  notes?: string;
}

export interface OrderShipInput {
  courier_id: string;
  service_id?: string | undefined;
  weight_grams: number;
  length_cm: number;
  width_cm: number;
  height_cm: number;
  tracking_number: string;
  receipt_photos: ShipmentReceiptPhoto[];
}

export interface OrderPaymentInput {
  scheme: OrderPaymentScheme;
  dp_percent?: number | undefined;
  payment_gateway_id: string;
  reference_no?: string | undefined;
  gateway_reference?: string | undefined;
}

export interface OrderCalendarItem {
  id: string;
  code: string;
  status: OrderWorkflowStatus;
  estimated_days: number;
  start_date: string;
  estimated_end_date?: string;
  paused_at?: string;
}

export interface OrderCalendarResponse {
  year: number;
  month: number;
  orders: OrderCalendarItem[];
}

export interface AvailableOrderCustomer {
  id: string;
  code: string;
  name: string;
}
