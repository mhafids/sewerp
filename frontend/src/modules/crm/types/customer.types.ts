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
  phone?: string;
  email?: string;
  address?: string;
  notes?: string;
  contacts?: CustomerContact[];
  created_at: string;
  updated_at?: string;
}

export interface CreateCustomerInput {
  name: string;
  phone: string;
  email?: string;
  address?: string;
  notes?: string;
  contacts?: Array<{
    contact_name: string;
    position?: string;
    phone?: string;
    is_primary: boolean;
  }>;
}
