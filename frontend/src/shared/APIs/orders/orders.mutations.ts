import { createMutation, type QueryClient } from '@tanstack/solid-query';
import { BILLING_QUERY_KEYS } from '../billing/billing.queries';
import { COURIERS_QUERY_KEYS } from '../couriers/couriers.queries';
import { resolveQueryClient } from '../queryClient';
import {
  archiveOrder,
  completeOrder,
  createOrder,
  deleteOrder,
  pauseOrder,
  payOrder,
  processOrderToPayment,
  resumeOrder,
  shipOrder,
  submitOrderQc,
  updateOrder,
} from './orders.api';
import { ORDERS_QUERY_KEYS } from './orders.query-keys';
import type { OrderFormInput, OrderPaymentInput, OrderQcCheckInput, OrderShipInput } from './orders.types';

/** Refreshes every list that can be affected by an order state transition. */
export function invalidateOrderRelations(client: QueryClient) {
  void client.invalidateQueries({ queryKey: ORDERS_QUERY_KEYS.all });
  void client.invalidateQueries({ queryKey: BILLING_QUERY_KEYS.all });
  void client.invalidateQueries({ queryKey: COURIERS_QUERY_KEYS.all });
}

export function createCreateOrderMutation(customClient?: QueryClient) {
  const client = resolveQueryClient(customClient);
  return createMutation(
    () => ({
      mutationFn: ({ input, idempotencyKey }: { input: OrderFormInput; idempotencyKey?: string }) =>
        createOrder(input, idempotencyKey),
      onSuccess: (created) => {
        client.setQueryData(ORDERS_QUERY_KEYS.detail(created.id), created);
        invalidateOrderRelations(client);
      },
    }),
    () => client
  );
}

export function createUpdateOrderMutation(customClient?: QueryClient) {
  const client = resolveQueryClient(customClient);
  return createMutation(
    () => ({
      mutationFn: ({
        id,
        input,
        idempotencyKey,
      }: {
        id: string;
        input: OrderFormInput;
        idempotencyKey?: string;
      }) => updateOrder(id, input, idempotencyKey),
      onSuccess: (updated) => {
        client.setQueryData(ORDERS_QUERY_KEYS.detail(updated.id), updated);
        invalidateOrderRelations(client);
      },
    }),
    () => client
  );
}

export function createArchiveOrderMutation(customClient?: QueryClient) {
  const client = resolveQueryClient(customClient);
  return createMutation(
    () => ({
      mutationFn: ({ id, archived = true }: { id: string; archived?: boolean }) =>
        archiveOrder(id, archived),
      onSuccess: (updated) => {
        client.setQueryData(ORDERS_QUERY_KEYS.detail(updated.id), updated);
        invalidateOrderRelations(client);
      },
    }),
    () => client
  );
}

export function createDeleteOrderMutation(customClient?: QueryClient) {
  const client = resolveQueryClient(customClient);
  return createMutation(
    () => ({
      mutationFn: (id: string) => deleteOrder(id),
      onSuccess: ({ id }) => {
        client.removeQueries({ queryKey: ORDERS_QUERY_KEYS.detail(id) });
        void client.invalidateQueries({ queryKey: ORDERS_QUERY_KEYS.all });
      },
    }),
    () => client
  );
}

export function createProcessOrderMutation(customClient?: QueryClient) {
  const client = resolveQueryClient(customClient);
  return createMutation(
    () => ({
      mutationFn: ({ id, idempotencyKey }: { id: string; idempotencyKey?: string }) =>
        processOrderToPayment(id, idempotencyKey),
      onSuccess: (updated) => {
        client.setQueryData(ORDERS_QUERY_KEYS.detail(updated.id), updated);
        invalidateOrderRelations(client);
      },
    }),
    () => client
  );
}

export function createOrderQcMutation(customClient?: QueryClient) {
  const client = resolveQueryClient(customClient);
  return createMutation(
    () => ({
      mutationFn: ({ id, input }: { id: string; input: OrderQcCheckInput }) => submitOrderQc(id, input),
      onSuccess: (updated) => {
        client.setQueryData(ORDERS_QUERY_KEYS.detail(updated.id), updated);
        invalidateOrderRelations(client);
      },
    }),
    () => client
  );
}

export function createShipOrderMutation(customClient?: QueryClient) {
  const client = resolveQueryClient(customClient);
  return createMutation(
    () => ({
      mutationFn: ({
        id,
        input,
        idempotencyKey,
      }: {
        id: string;
        input: OrderShipInput;
        idempotencyKey?: string;
      }) => shipOrder(id, input, idempotencyKey),
      onSuccess: (updated) => {
        client.setQueryData(ORDERS_QUERY_KEYS.detail(updated.id), updated);
        invalidateOrderRelations(client);
      },
    }),
    () => client
  );
}

export function createCompleteOrderMutation(customClient?: QueryClient) {
  const client = resolveQueryClient(customClient);
  return createMutation(
    () => ({
      mutationFn: ({ id, idempotencyKey }: { id: string; idempotencyKey?: string }) =>
        completeOrder(id, idempotencyKey),
      onSuccess: (updated) => {
        client.setQueryData(ORDERS_QUERY_KEYS.detail(updated.id), updated);
        invalidateOrderRelations(client);
      },
    }),
    () => client
  );
}

export function createPayOrderMutation(customClient?: QueryClient) {
  const client = resolveQueryClient(customClient);
  return createMutation(
    () => ({
      mutationFn: ({
        id,
        input,
        idempotencyKey,
      }: {
        id: string;
        input: OrderPaymentInput;
        idempotencyKey?: string;
      }) => payOrder(id, input, idempotencyKey),
      onSuccess: (updated) => {
        client.setQueryData(ORDERS_QUERY_KEYS.detail(updated.id), updated);
        invalidateOrderRelations(client);
      },
    }),
    () => client
  );
}
export function createPauseOrderMutation(customClient?: QueryClient) {
  const client = resolveQueryClient(customClient);
  return createMutation(
    () => ({
      mutationFn: ({ id, reason }: { id: string; reason: string }) => pauseOrder(id, reason),
      onSuccess: (updated) => {
        client.setQueryData(ORDERS_QUERY_KEYS.detail(updated.id), updated);
        invalidateOrderRelations(client);
      },
    }),
    () => client
  );
}

export function createResumeOrderMutation(customClient?: QueryClient) {
  const client = resolveQueryClient(customClient);
  return createMutation(
    () => ({
      mutationFn: (id: string) => resumeOrder(id),
      onSuccess: (updated) => {
        client.setQueryData(ORDERS_QUERY_KEYS.detail(updated.id), updated);
        invalidateOrderRelations(client);
      },
    }),
    () => client
  );
}
