export type CustomerStatus = 'active' | 'archived' | 'blacklisted';
export type CustomerCategory = 'b2b' | 'community' | 'retail';
export type CustomerAddressFilter = 'all' | 'multi' | 'single';

export interface CustomerAddress {
  id: string;
  label: string;
  recipient_name: string;
  recipient_phone: string;
  street: string;
  city: string;
  province: string;
  postal_code: string;
  is_default: boolean;
}

export interface Customer {
  id: string;
  code: string;
  name: string;
  phone: string;
  email?: string | undefined;
  category: CustomerCategory;
  status: CustomerStatus;
  notes?: string | undefined;
  addresses: CustomerAddress[];
  created_at: string;
  updated_at: string;
}

export interface CustomerListParams {
  page?: number | undefined;
  per_page?: number | undefined;
  search?: string | undefined;
  status?: CustomerStatus | 'all' | undefined;
  category?: CustomerCategory | 'all' | undefined;
  address_type?: CustomerAddressFilter | undefined;
  addressType?: CustomerAddressFilter | undefined;
  sort_by?: 'created_at' | 'updated_at' | 'name' | 'code' | 'category' | 'status' | undefined;
  sort_dir?: 'asc' | 'desc' | undefined;
}

export interface CustomerLookupItem {
  id: string;
  code: string;
  name: string;
  phone: string;
  category: CustomerCategory;
  status: CustomerStatus;
}

export interface CustomerAddressInput {
  id?: string | undefined;
  label: string;
  recipient_name: string;
  recipient_phone: string;
  street: string;
  city: string;
  province: string;
  postal_code: string;
  is_default: boolean;
}

export interface CustomerFormInput {
  name: string;
  phone: string;
  email?: string | undefined;
  category: CustomerCategory;
  status: CustomerStatus;
  notes?: string | undefined;
  addresses: CustomerAddressInput[];
}

export type CreateCustomerInput = CustomerFormInput;
export type UpdateCustomerInput = CustomerFormInput;
