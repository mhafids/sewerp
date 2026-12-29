import { apiClient } from '@/shared/APIs/client';
import { API_ENDPOINTS } from '@/shared/APIs/endpoints';
import { OrderDetail } from '../types/order.types';
import { ApiResponse } from '@/shared/APIs/types';
import type { OrderFormInput } from '@/shared/APIs/orders/orders.types';

export const orderService = {
  async listOrders(params?: {
    status?: string;
    customer_id?: string;
    page?: number;
    per_page?: number;
  }): Promise<ApiResponse<OrderDetail[]>> {
    return apiClient<OrderDetail[]>(API_ENDPOINTS.ORDERS, {
      method: 'GET',
      params,
    });
  },

  async getOrder(id: string): Promise<OrderDetail> {
    const res = await apiClient<OrderDetail>(`${API_ENDPOINTS.ORDERS}/${id}`, {
      method: 'GET',
    });
    return res.data;
  },

  async createOrder(payload: OrderFormInput | Record<string, unknown>): Promise<{ id: string; order_number: string }> {
    const res = await apiClient<{ id: string; order_number: string }>(API_ENDPOINTS.ORDERS, {
      method: 'POST',
      idempotent: true,
      body: JSON.stringify(payload),
    });
    return res.data;
  },

  async confirmOrder(id: string): Promise<void> {
    await apiClient(API_ENDPOINTS.ORDER_CONFIRM(id), {
      method: 'PUT',
    });
  },

  async cancelOrder(id: string, reason: string): Promise<void> {
    await apiClient(API_ENDPOINTS.ORDER_CANCEL(id), {
      method: 'POST',
      body: JSON.stringify({ reason }),
    });
  },

  async overrideGate(id: string, reason: string): Promise<void> {
    await apiClient(API_ENDPOINTS.ORDER_GATE_OVERRIDE(id), {
      method: 'POST',
      body: JSON.stringify({ reason }),
    });
  },

  async uploadDesign(orderId: string, itemId: string, formData: FormData): Promise<unknown> {
    const res = await apiClient(API_ENDPOINTS.ORDER_DESIGNS(orderId, itemId), {
      method: 'POST',
      body: formData,
    });
    return res.data;
  },

  async reviewDesign(
    designId: string,
    status: 'approved' | 'rejected' | 'revision_requested',
    notes?: string
  ): Promise<void> {
    await apiClient(API_ENDPOINTS.DESIGN_REVIEW(designId), {
      method: 'PUT',
      body: JSON.stringify({ status, notes }),
    });
  },
};
