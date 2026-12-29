import type { PaginationMeta } from '../types';

export type DashboardPeriod = 'daily' | 'weekly' | 'monthly' | 'yearly';

export interface DashboardKPIs {
  total_omset: number;
  prev_omset: number;
  omset_growth_pct: number;
  total_paid: number;
  total_receivables: number;
  total_gateway_fee: number;
  total_shipping_fee: number;
  estimated_profit: number;
  total_orders: number;
  active_orders: number;
  completed_orders: number;
  overdue_orders: number;
}

export interface TimeSeriesPoint {
  label: string;
  omset: number;
  paid: number;
  estimated_profit: number;
  order_count: number;
}

export interface StatusCount {
  status: string;
  label: string;
  count: number;
  amount: number;
}

export interface PaymentMethodSummary {
  method: string;
  label: string;
  count: number;
  amount: number;
  fee: number;
}

export interface UrgentOrderSummary {
  id: string;
  order_number: string;
  customer_name: string;
  status: string;
  payment_status: string;
  grand_total: number;
  paid_amount: number;
  remaining: number;
  deadline: string;
  days_left: number;
}

export interface TopCustomerSummary {
  customer_id: string;
  customer_name: string;
  order_count: number;
  total_omset: number;
  total_paid: number;
}

export interface RecentActivity {
  id: string;
  order_id: string;
  order_number: string;
  action_label: string;
  actor_name: string;
  to_status: string;
  created_at: string;
}

export interface DashboardReport {
  period: DashboardPeriod;
  period_label: string;
  margin_percent: number;
  start_date: string;
  end_date: string;
  kpis: DashboardKPIs;
  time_series: TimeSeriesPoint[];
  order_status_counts: StatusCount[];
  payment_status_counts: StatusCount[];
  payment_method_breakdown: PaymentMethodSummary[];
  urgent_orders: UrgentOrderSummary[];
  top_customers: TopCustomerSummary[];
  recent_activities: RecentActivity[];
}

export type ReportType = 'finance' | 'orders' | 'payments' | 'customers' | 'shipments';

export interface ReportFilterParams {
  type: ReportType;
  date_from?: string | undefined;
  date_to?: string | undefined;
  status?: string | undefined;
  payment_status?: string | undefined;
  method?: string | undefined;
  customer_id?: string | undefined;
  courier_id?: string | undefined;
  search?: string | undefined;
  margin_percent?: number | undefined;
  page?: number | undefined;
  per_page?: number | undefined;
}

export interface ReportColumn {
  key: string;
  header: string;
  format?: 'currency' | 'number' | 'date' | 'text';
}

export interface ReportPreviewResult {
  type: ReportType;
  title: string;
  columns: ReportColumn[];
  rows: Record<string, unknown>[];
  summary: Record<string, number | string>;
  meta: PaginationMeta;
}
