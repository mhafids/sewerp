export type OrderStatus =
  | 'draft'
  | 'confirmed'
  | 'in_production'
  | 'qc_in_progress'
  | 'ready_to_ship'
  | 'shipped'
  | 'delivered'
  | 'cancelled';

export type PaymentSummaryStatus = 'unpaid' | 'partial' | 'paid' | 'refunded';

export type StandardSizeKey = 'XS' | 'S' | 'M' | 'L' | 'XL' | '2XL' | '3XL' | '4XL' | 'CUSTOM';

export interface OrderItemFormState {
  id: string;
  product_type: string;
  fabric_type: string;
  fabric_color: string;
  embellishment_type: string;
  size_quantities: Record<StandardSizeKey | string, number>;
  unit_price: number;
  notes?: string;
}

export interface DesignApproval {
  id: string;
  order_item_id: string;
  version: number;
  status: 'draft' | 'revision_requested' | 'approved' | 'rejected';
  file_path: string;
  file_name: string;
  proof_file_path?: string;
  review_notes?: string;
  reviewed_at?: string;
}

export interface OrderDetail {
  id: string;
  order_number: string;
  customer_id: string;
  customer_name_snapshot: string;
  status: OrderStatus;
  payment_status: PaymentSummaryStatus;
  total_amount: number;
  dp_target_amount: number;
  paid_amount: number;
  shipping_fee: number;
  discount_amount: number;
  deadline: string;
  notes?: string;
  on_hold?: boolean;
  hold_reason?: string;
  items: Array<{
    id: string;
    product_type: string;
    fabric_type: string;
    fabric_color: string;
    embellishment_type: string;
    size_quantities: Record<string, number>;
    total_quantity: number;
    unit_price: number;
    subtotal: number;
    notes?: string;
    designs?: DesignApproval[];
  }>;
  created_at: string;
  updated_at?: string;
}
