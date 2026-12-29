export interface CustomerContact {
  id?: string;
  contact_name: string;
  position?: string;
  phone?: string;
  is_primary: boolean;
}

export interface Customer {
  id: string;
  name: string;
  status: 'active' | 'blacklisted';
  phone?: string | undefined;
  email?: string | undefined;
  address?: string | undefined;
  notes?: string | undefined;
  contacts?: CustomerContact[] | undefined;
  created_at: string;
  updated_at?: string | undefined;
}

export interface CreateCustomerInput {
  name: string;
  phone: string;
  email?: string | undefined;
  address?: string | undefined;
  notes?: string | undefined;
  contacts?:
    | Array<{
        contact_name: string;
        position?: string;
        phone?: string;
        is_primary: boolean;
      }>
    | undefined;
}
