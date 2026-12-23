export type SurchargeScope = 'per_size' | 'per_order' | 'per_item';
export type SurchargeStatus = 'active' | 'archived';

export interface Surcharge {
  id: string;
  name: string;
  scope: SurchargeScope;
  amount: number; // Integer IDR tanpa titik
  duration_days?: number | null;
  description?: string;
  status: SurchargeStatus;
  created_at: string;
  updated_at: string;
}

export interface SurchargeListParams {
  page?: number;
  per_page?: number;
  search?: string;
  scope?: SurchargeScope | 'all';
  status?: SurchargeStatus | 'all';
  sort_by?: 'name' | 'id' | 'scope' | 'amount' | 'status' | 'created_at';
  sort_dir?: 'asc' | 'desc';
}

export interface SurchargeFormInput {
  name: string;
  scope: SurchargeScope;
  amount: number;
  duration_days?: number;
  description?: string;
  status: SurchargeStatus;
}

export type CreateSurchargeInput = SurchargeFormInput;
export type UpdateSurchargeInput = SurchargeFormInput;
