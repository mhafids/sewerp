import { apiClient } from '@/shared/APIs/client';
import { API_ENDPOINTS } from '@/shared/APIs/endpoints';
import { Customer, CreateCustomerInput } from '../types/customer.types';
import { ApiResponse } from '@/shared/APIs/types';

export const customerService = {
  async listCustomers(params?: {
    search?: string;
    page?: number;
    per_page?: number;
  }): Promise<ApiResponse<Customer[]>> {
    return apiClient<Customer[]>(API_ENDPOINTS.CUSTOMERS, {
      method: 'GET',
      params,
    });
  },

  async lookupCustomers(q: string): Promise<Array<{ id: string; code: string; name: string; phone: string }>> {
    const res = await apiClient<Array<{ id: string; code: string; name: string; phone: string }>>(
      API_ENDPOINTS.CUSTOMERS_SEARCH,
      {
        method: 'GET',
        params: { q },
      }
    );
    return res.data;
  },

  async getCustomer(id: string): Promise<Customer> {
    const res = await apiClient<Customer>(`${API_ENDPOINTS.CUSTOMERS}/${id}`, {
      method: 'GET',
    });
    return res.data;
  },

  async createCustomer(input: CreateCustomerInput): Promise<{ id: string }> {
    const res = await apiClient<{ id: string }>(API_ENDPOINTS.CUSTOMERS, {
      method: 'POST',
      idempotent: true,
      body: JSON.stringify({
        name: input.name,
        phone: input.phone,
        email: input.email || '',
        category: 'retail',
        status: 'active',
        notes: input.notes || '',
        addresses: [
          {
            label: 'Alamat Utama',
            recipient_name: input.name,
            recipient_phone: input.phone,
            street: input.address || 'Alamat belum dilengkapi',
            city: 'Bandung',
            province: 'Jawa Barat',
            postal_code: '40111',
            is_default: true,
          },
        ],
      }),
    });
    return res.data;
  },

  async mergeCustomers(sourceId: string, targetId: string): Promise<void> {
    await apiClient(API_ENDPOINTS.CUSTOMER_MERGE, {
      method: 'POST',
      body: JSON.stringify({
        merge: {
          source_customer_id: sourceId,
          target_customer_id: targetId,
        },
      }),
    });
  },
};
