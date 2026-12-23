import type { SurchargeScope } from '../surcharges/surcharges.types';
import type { OrderListParams } from './orders.types';

export const ORDERS_QUERY_KEYS = {
  all: ['ordering', 'orders'] as const,
  lists: () => ['ordering', 'orders', 'list'] as const,
  list: (params?: OrderListParams) => ['ordering', 'orders', 'list', params ?? {}] as const,
  availableCustomers: () => ['ordering', 'orders', 'available-customers'] as const,
  customerSearch: (q: string) => ['ordering', 'orders', 'customer-search', q] as const,
  customerPriceLists: (customerId: string) =>
    ['ordering', 'orders', 'customer-price-lists', customerId] as const,
  surchargesByScope: (scope: SurchargeScope) =>
    ['ordering', 'orders', 'surcharges', scope] as const,
  couriers: () => ['ordering', 'orders', 'couriers'] as const,
  paymentGateways: () => ['ordering', 'orders', 'payment-gateways'] as const,
  detail: (id: string) => ['ordering', 'orders', 'detail', id] as const,
  calendar: (year: number, month: number) =>
    ['ordering', 'orders', 'calendar', year, month] as const,
};
