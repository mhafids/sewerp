export type PriceListStatus = 'active' | 'archived';

export interface PriceListMockup {
  asset_id?: string;
  file_name: string;
  mime_type: 'image/webp' | 'application/pdf';
  url: string;
  size_bytes: number;
}

export interface PriceListSurchargeSummary {
  id: string;
  name: string;
  scope: string;
  amount: number;
  status: string;
}

export interface PriceListTier {
  id?: string;
  min_qty: number;
  unit_price: number; // Integer IDR tanpa titik
}

export interface PriceListDetailItem {
  id: string;
  sku: string;
  item_name: string;
  duration_days: number;
  tiers: PriceListTier[];
  description: string;
  mockups: PriceListMockup[];
  surcharge_ids: string[]; // Hanya ID dari master Surcharges (scope per_size / per_item)
  surcharges?: PriceListSurchargeSummary[];
}

export interface PriceList {
  id: string;
  code: string; // PL + base32(yyyymm + 3-digit random)
  name: string;
  customer_id: string;
  customer_name: string;
  customer_code: string;
  description?: string;
  status: PriceListStatus;
  items: PriceListDetailItem[];
  created_at: string;
  updated_at: string;
}

export interface PriceListListParams {
  page?: number;
  per_page?: number;
  search?: string;
  customer_ids?: string[];
  status?: PriceListStatus | 'all';
  has_upcharge?: 'all' | 'yes' | 'no';
  sort_by?: 'created_at' | 'updated_at' | 'name' | 'code' | 'customer_name' | 'status';
  sort_dir?: 'asc' | 'desc';
}

export interface PriceListDetailItemInput {
  id?: string;
  sku: string;
  item_name: string;
  duration_days?: number;
  tiers: PriceListTier[];
  description: string;
  mockups: PriceListMockup[];
  surcharge_ids: string[];
}

export interface PriceListFormInput {
  code?: string;
  customer_id: string;
  name: string;
  description?: string;
  status: PriceListStatus;
  items: PriceListDetailItemInput[];
}

export type CreatePriceListInput = PriceListFormInput;
export type UpdatePriceListInput = PriceListFormInput;

export interface AvailablePriceListCustomer {
  id: string;
  code: string;
  name: string;
}

export interface PriceListLookupItem {
  id: string;
  code: string;
  name: string;
  customer_id: string;
  customer_name: string;
  status: PriceListStatus;
  item_count: number;
}
