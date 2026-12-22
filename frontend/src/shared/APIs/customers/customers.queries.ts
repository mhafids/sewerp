import { createMutation, createQuery, type QueryClient } from '@tanstack/solid-query';
import { resolveQueryClient } from '../queryClient';
import {
  archiveCustomer,
  createCustomer,
  deleteCustomer,
  fetchCustomerById,
  fetchCustomers,
  updateCustomer,
} from './customers.api';
import type {
  CreateCustomerInput,
  CustomerListParams,
  UpdateCustomerInput,
} from './customers.types';

export const CUSTOMERS_QUERY_KEYS = {
  all: ['crm', 'customers'] as const,
  lists: () => ['crm', 'customers', 'list'] as const,
  list: (params?: CustomerListParams) => ['crm', 'customers', 'list', params ?? {}] as const,
  details: () => ['crm', 'customers', 'detail'] as const,
  detail: (id: string) => ['crm', 'customers', 'detail', id] as const,
};

export function createCustomersQuery(
  params?: () => CustomerListParams | undefined,
  customClient?: QueryClient
) {
  const client = resolveQueryClient(customClient);
  return createQuery(
    () => {
      const currentParams = params?.();
      return {
        queryKey: CUSTOMERS_QUERY_KEYS.list(currentParams),
        queryFn: () => fetchCustomers(currentParams),
      };
    },
    () => client
  );
}

export function createCustomerDetailQuery(
  id: () => string | undefined,
  customClient?: QueryClient
) {
  const client = resolveQueryClient(customClient);
  return createQuery(
    () => {
      const currentId = id();
      return {
        queryKey: CUSTOMERS_QUERY_KEYS.detail(currentId ?? ''),
        queryFn: () => fetchCustomerById(currentId!),
        enabled: Boolean(currentId),
      };
    },
    () => client
  );
}

export function createCreateCustomerMutation(customClient?: QueryClient) {
  const client = resolveQueryClient(customClient);
  return createMutation(
    () => ({
      mutationFn: (
        payload: { input: CreateCustomerInput; idempotencyKey?: string } | CreateCustomerInput
      ) => {
        if ('input' in payload) {
          return createCustomer(payload.input, payload.idempotencyKey);
        }
        return createCustomer(payload);
      },
      onSuccess: (created) => {
        client.setQueryData(CUSTOMERS_QUERY_KEYS.detail(created.id), created);
        void client.invalidateQueries({ queryKey: CUSTOMERS_QUERY_KEYS.all });
      },
    }),
    () => client
  );
}

export function createUpdateCustomerMutation(customClient?: QueryClient) {
  const client = resolveQueryClient(customClient);
  return createMutation(
    () => ({
      mutationFn: ({
        id,
        input,
        idempotencyKey,
      }: {
        id: string;
        input: UpdateCustomerInput;
        idempotencyKey?: string;
      }) => updateCustomer(id, input, idempotencyKey),
      onSuccess: (updated) => {
        client.setQueryData(CUSTOMERS_QUERY_KEYS.detail(updated.id), updated);
        void client.invalidateQueries({ queryKey: CUSTOMERS_QUERY_KEYS.all });
      },
    }),
    () => client
  );
}

export function createArchiveCustomerMutation(customClient?: QueryClient) {
  const client = resolveQueryClient(customClient);
  return createMutation(
    () => ({
      mutationFn: ({ id, archived = true }: { id: string; archived?: boolean }) =>
        archiveCustomer(id, archived),
      onSuccess: (updated) => {
        client.setQueryData(CUSTOMERS_QUERY_KEYS.detail(updated.id), updated);
        void client.invalidateQueries({ queryKey: CUSTOMERS_QUERY_KEYS.all });
      },
    }),
    () => client
  );
}

export function createDeleteCustomerMutation(customClient?: QueryClient) {
  const client = resolveQueryClient(customClient);
  return createMutation(
    () => ({
      mutationFn: (id: string) => deleteCustomer(id),
      onSuccess: ({ id }) => {
        client.removeQueries({ queryKey: CUSTOMERS_QUERY_KEYS.detail(id) });
        void client.invalidateQueries({ queryKey: CUSTOMERS_QUERY_KEYS.all });
      },
    }),
    () => client
  );
}
