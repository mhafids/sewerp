import { createMutation, createQuery, type QueryClient } from '@tanstack/solid-query';
import { resolveQueryClient } from '../queryClient';
import {
  archiveSurcharge,
  createSurcharge,
  deleteSurcharge,
  fetchActiveSurchargesByScope,
  fetchSurchargeById,
  fetchSurcharges,
  updateSurcharge,
} from './surcharges.api';
import type {
  CreateSurchargeInput,
  SurchargeListParams,
  SurchargeScope,
  UpdateSurchargeInput,
} from './surcharges.types';

export const SURCHARGES_QUERY_KEYS = {
  all: ['crm', 'surcharges'] as const,
  lists: () => ['crm', 'surcharges', 'list'] as const,
  list: (params?: SurchargeListParams) => ['crm', 'surcharges', 'list', params ?? {}] as const,
  lookup: (scope?: SurchargeScope) => ['crm', 'surcharges', 'lookup', scope ?? 'all'] as const,
  details: () => ['crm', 'surcharges', 'detail'] as const,
  detail: (id: string) => ['crm', 'surcharges', 'detail', id] as const,
};

export function createSurchargesQuery(
  params?: () => SurchargeListParams | undefined,
  customClient?: QueryClient
) {
  const client = resolveQueryClient(customClient);
  return createQuery(
    () => {
      const currentParams = params?.();
      return {
        queryKey: SURCHARGES_QUERY_KEYS.list(currentParams),
        queryFn: () => fetchSurcharges(currentParams),
      };
    },
    () => client
  );
}

export function createSurchargeLookupQuery(
  scope?: () => SurchargeScope | undefined,
  customClient?: QueryClient,
  q?: () => string
) {
  const client = resolveQueryClient(customClient);
  return createQuery(
    () => {
      const currentScope = scope?.();
      const queryText = q?.() ?? '';
      return {
        queryKey: [...SURCHARGES_QUERY_KEYS.lookup(currentScope), queryText] as const,
        queryFn: () => fetchActiveSurchargesByScope(currentScope, queryText),
      };
    },
    () => client
  );
}

export function createSurchargeDetailQuery(
  id: () => string | undefined,
  customClient?: QueryClient
) {
  const client = resolveQueryClient(customClient);
  return createQuery(
    () => {
      const currentId = id();
      return {
        queryKey: SURCHARGES_QUERY_KEYS.detail(currentId ?? ''),
        queryFn: () => fetchSurchargeById(currentId!),
        enabled: Boolean(currentId),
      };
    },
    () => client
  );
}

export function createCreateSurchargeMutation(customClient?: QueryClient) {
  const client = resolveQueryClient(customClient);
  return createMutation(
    () => ({
      mutationFn: (
        payload: { input: CreateSurchargeInput; idempotencyKey?: string } | CreateSurchargeInput
      ) => {
        if ('input' in payload) {
          return createSurcharge(payload.input, payload.idempotencyKey);
        }
        return createSurcharge(payload);
      },
      onSuccess: (created) => {
        client.setQueryData(SURCHARGES_QUERY_KEYS.detail(created.id), created);
        void client.invalidateQueries({ queryKey: SURCHARGES_QUERY_KEYS.all });
      },
    }),
    () => client
  );
}

export function createUpdateSurchargeMutation(customClient?: QueryClient) {
  const client = resolveQueryClient(customClient);
  return createMutation(
    () => ({
      mutationFn: ({
        id,
        input,
        idempotencyKey,
      }: {
        id: string;
        input: UpdateSurchargeInput;
        idempotencyKey?: string;
      }) => updateSurcharge(id, input, idempotencyKey),
      onSuccess: (updated) => {
        client.setQueryData(SURCHARGES_QUERY_KEYS.detail(updated.id), updated);
        void client.invalidateQueries({ queryKey: SURCHARGES_QUERY_KEYS.all });
      },
    }),
    () => client
  );
}

export function createArchiveSurchargeMutation(customClient?: QueryClient) {
  const client = resolveQueryClient(customClient);
  return createMutation(
    () => ({
      mutationFn: ({ id, archived = true }: { id: string; archived?: boolean }) =>
        archiveSurcharge(id, archived),
      onSuccess: (updated) => {
        client.setQueryData(SURCHARGES_QUERY_KEYS.detail(updated.id), updated);
        void client.invalidateQueries({ queryKey: SURCHARGES_QUERY_KEYS.all });
      },
    }),
    () => client
  );
}

export function createDeleteSurchargeMutation(customClient?: QueryClient) {
  const client = resolveQueryClient(customClient);
  return createMutation(
    () => ({
      mutationFn: (id: string) => deleteSurcharge(id),
      onSuccess: ({ id }) => {
        client.removeQueries({ queryKey: SURCHARGES_QUERY_KEYS.detail(id) });
        void client.invalidateQueries({ queryKey: SURCHARGES_QUERY_KEYS.all });
      },
    }),
    () => client
  );
}
