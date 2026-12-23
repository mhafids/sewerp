import { createQuery, type QueryClient } from '@tanstack/solid-query';
import { resolveQueryClient } from '../queryClient';
import type { SurchargeScope } from '../surcharges/surcharges.types';
import {
  fetchAvailableOrderCustomers,
  fetchCustomerPriceLists,
  fetchOrderById,
  fetchOrderCalendar,
  fetchOrderCouriers,
  fetchOrderPaymentGateways,
  fetchOrderSurchargesByScope,
  fetchOrders,
  searchOrderCustomers,
} from './orders.api';
import { ORDERS_QUERY_KEYS } from './orders.query-keys';
import type { OrderListParams } from './orders.types';

export function createOrdersQuery(
  params?: () => OrderListParams | undefined,
  customClient?: QueryClient
) {
  const client = resolveQueryClient(customClient);
  return createQuery(
    () => {
      const currentParams = params?.();
      return {
        queryKey: ORDERS_QUERY_KEYS.list(currentParams),
        queryFn: () => fetchOrders(currentParams),
      };
    },
    () => client
  );
}

export function createOrderDetailQuery(id: () => string | undefined, customClient?: QueryClient) {
  const client = resolveQueryClient(customClient);
  return createQuery(
    () => {
      const currentId = id();
      return {
        queryKey: ORDERS_QUERY_KEYS.detail(currentId ?? ''),
        queryFn: () => fetchOrderById(currentId!),
        enabled: Boolean(currentId),
        staleTime: 0,
        refetchOnWindowFocus: true,
      };
    },
    () => client
  );
}

export function createAvailableOrderCustomersQuery(customClient?: QueryClient) {
  const client = resolveQueryClient(customClient);
  return createQuery(
    () => ({
      queryKey: ORDERS_QUERY_KEYS.availableCustomers(),
      queryFn: () => fetchAvailableOrderCustomers(),
    }),
    () => client
  );
}

export function createOrderCustomerSearchQuery(q: () => string, customClient?: QueryClient) {
  const client = resolveQueryClient(customClient);
  return createQuery(
    () => {
      const queryText = q();
      return {
        queryKey: ORDERS_QUERY_KEYS.customerSearch(queryText),
        queryFn: () => searchOrderCustomers(queryText),
      };
    },
    () => client
  );
}

export function createCustomerPriceListsQuery(
  customerId: () => string | undefined,
  customClient?: QueryClient
) {
  const client = resolveQueryClient(customClient);
  return createQuery(
    () => {
      const cid = customerId() ?? '';
      return {
        queryKey: ORDERS_QUERY_KEYS.customerPriceLists(cid),
        queryFn: () => fetchCustomerPriceLists(cid),
        enabled: Boolean(cid),
      };
    },
    () => client
  );
}

export function createOrderSurchargeLookupQuery(
  scope: () => SurchargeScope,
  customClient?: QueryClient
) {
  const client = resolveQueryClient(customClient);
  return createQuery(
    () => {
      const currentScope = scope();
      return {
        queryKey: ORDERS_QUERY_KEYS.surchargesByScope(currentScope),
        queryFn: () => fetchOrderSurchargesByScope(currentScope),
      };
    },
    () => client
  );
}

export function createOrderCouriersQuery(customClient?: QueryClient) {
  const client = resolveQueryClient(customClient);
  return createQuery(
    () => ({
      queryKey: ORDERS_QUERY_KEYS.couriers(),
      queryFn: () => fetchOrderCouriers(),
    }),
    () => client
  );
}

export function createOrderPaymentGatewaysQuery(customClient?: QueryClient) {
  const client = resolveQueryClient(customClient);
  return createQuery(
    () => ({
      queryKey: ORDERS_QUERY_KEYS.paymentGateways(),
      queryFn: () => fetchOrderPaymentGateways(),
    }),
    () => client
  );
}

export function createOrderCalendarQuery(
  year: () => number,
  month: () => number,
  customClient?: QueryClient
) {
  const client = resolveQueryClient(customClient);
  return createQuery(
    () => {
      const y = year();
      const m = month();
      return {
        queryKey: ORDERS_QUERY_KEYS.calendar(y, m),
        queryFn: () => fetchOrderCalendar(y, m),
      };
    },
    () => client
  );
}
