import { createMutation, createQuery, type QueryClient } from '@tanstack/solid-query';
import { resolveQueryClient } from '../queryClient';
import {
  archivePriceList,
  createPriceList,
  deletePriceList,
  fetchAvailablePriceListCustomers,
  fetchPriceListById,
  fetchPriceLists,
  searchPriceListCustomerOptions,
  searchPriceListsLookup,
  updatePriceList,
  uploadPriceListMockup,
} from './price-lists.api';
import type {
  CreatePriceListInput,
  PriceListListParams,
  UpdatePriceListInput,
} from './price-lists.types';

export const PRICE_LISTS_QUERY_KEYS = {
  all: ['crm', 'price-lists'] as const,
  lists: () => ['crm', 'price-lists', 'list'] as const,
  list: (params?: PriceListListParams) => ['crm', 'price-lists', 'list', params ?? {}] as const,
  availableCustomers: () => ['crm', 'price-lists', 'available-customers'] as const,
  customerSearch: (q: string) => ['crm', 'price-lists', 'customer-search', q] as const,
  lookup: (customerId: string, q: string) => ['crm', 'price-lists', 'lookup', customerId, q] as const,
  details: () => ['crm', 'price-lists', 'detail'] as const,
  detail: (id: string) => ['crm', 'price-lists', 'detail', id] as const,
};

export function createPriceListsQuery(
  params?: () => PriceListListParams | undefined,
  customClient?: QueryClient
) {
  const client = resolveQueryClient(customClient);
  return createQuery(
    () => {
      const currentParams = params?.();
      return {
        queryKey: PRICE_LISTS_QUERY_KEYS.list(currentParams),
        queryFn: () => fetchPriceLists(currentParams),
      };
    },
    () => client
  );
}

export function createPriceListDetailQuery(
  id: () => string | undefined,
  customClient?: QueryClient
) {
  const client = resolveQueryClient(customClient);
  return createQuery(
    () => {
      const currentId = id();
      return {
        queryKey: PRICE_LISTS_QUERY_KEYS.detail(currentId ?? ''),
        queryFn: () => fetchPriceListById(currentId!),
        enabled: Boolean(currentId),
      };
    },
    () => client
  );
}

export function createAvailablePriceListCustomersQuery(customClient?: QueryClient) {
  const client = resolveQueryClient(customClient);
  return createQuery(
    () => ({
      queryKey: PRICE_LISTS_QUERY_KEYS.availableCustomers(),
      queryFn: () => fetchAvailablePriceListCustomers(),
    }),
    () => client
  );
}

export function createPriceListCustomerSearchQuery(
  q: () => string,
  customClient?: QueryClient
) {
  const client = resolveQueryClient(customClient);
  return createQuery(
    () => {
      const queryText = q();
      return {
        queryKey: PRICE_LISTS_QUERY_KEYS.customerSearch(queryText),
        queryFn: () => searchPriceListCustomerOptions(queryText),
      };
    },
    () => client
  );
}

export function createPriceListLookupQuery(
  customerId: () => string | undefined,
  q: () => string,
  customClient?: QueryClient
) {
  const client = resolveQueryClient(customClient);
  return createQuery(
    () => {
      const cid = customerId() ?? '';
      const queryText = q();
      return {
        queryKey: PRICE_LISTS_QUERY_KEYS.lookup(cid, queryText),
        queryFn: () => searchPriceListsLookup(cid, queryText),
        enabled: Boolean(cid),
      };
    },
    () => client
  );
}

export function createCreatePriceListMutation(customClient?: QueryClient) {
  const client = resolveQueryClient(customClient);
  return createMutation(
    () => ({
      mutationFn: (
        payload: { input: CreatePriceListInput; idempotencyKey?: string } | CreatePriceListInput
      ) => {
        if ('input' in payload) {
          return createPriceList(payload.input, payload.idempotencyKey);
        }
        return createPriceList(payload);
      },
      onSuccess: (created) => {
        client.setQueryData(PRICE_LISTS_QUERY_KEYS.detail(created.id), created);
        void client.invalidateQueries({ queryKey: PRICE_LISTS_QUERY_KEYS.all });
      },
    }),
    () => client
  );
}

export function createUpdatePriceListMutation(customClient?: QueryClient) {
  const client = resolveQueryClient(customClient);
  return createMutation(
    () => ({
      mutationFn: ({
        id,
        input,
        idempotencyKey,
      }: {
        id: string;
        input: UpdatePriceListInput;
        idempotencyKey?: string;
      }) => updatePriceList(id, input, idempotencyKey),
      onSuccess: (updated) => {
        client.setQueryData(PRICE_LISTS_QUERY_KEYS.detail(updated.id), updated);
        void client.invalidateQueries({ queryKey: PRICE_LISTS_QUERY_KEYS.all });
      },
    }),
    () => client
  );
}

export function createArchivePriceListMutation(customClient?: QueryClient) {
  const client = resolveQueryClient(customClient);
  return createMutation(
    () => ({
      mutationFn: ({ id, archived = true }: { id: string; archived?: boolean }) =>
        archivePriceList(id, archived),
      onSuccess: (updated) => {
        client.setQueryData(PRICE_LISTS_QUERY_KEYS.detail(updated.id), updated);
        void client.invalidateQueries({ queryKey: PRICE_LISTS_QUERY_KEYS.all });
      },
    }),
    () => client
  );
}

export function createDeletePriceListMutation(customClient?: QueryClient) {
  const client = resolveQueryClient(customClient);
  return createMutation(
    () => ({
      mutationFn: (id: string) => deletePriceList(id),
      onSuccess: ({ id }) => {
        client.removeQueries({ queryKey: PRICE_LISTS_QUERY_KEYS.detail(id) });
        void client.invalidateQueries({ queryKey: PRICE_LISTS_QUERY_KEYS.all });
      },
    }),
    () => client
  );
}

export function createUploadPriceListMockupMutation(customClient?: QueryClient) {
  const client = resolveQueryClient(customClient);
  return createMutation(
    () => ({
      mutationFn: (formData: FormData) => uploadPriceListMockup(formData),
    }),
    () => client
  );
}
