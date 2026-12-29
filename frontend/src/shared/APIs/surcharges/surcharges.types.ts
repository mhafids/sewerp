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
  page?: number | undefined;
  per_page?: number | undefined;
  search?: string | undefined;
  scope?: SurchargeScope | 'all' | undefined;
  status?: SurchargeStatus | 'all' | undefined;
  sort_by?: 'name' | 'id' | 'scope' | 'amount' | 'status' | 'created_at' | undefined;
  sort_dir?: 'asc' | 'desc' | undefined;
}

export interface SurchargeFormInput {
  name: string;
  scope: SurchargeScope;
  amount: number;
  duration_days?: number | undefined;
  description?: string | undefined;
  status: SurchargeStatus;
}

export type CreateSurchargeInput = SurchargeFormInput;
export type UpdateSurchargeInput = SurchargeFormInput;
