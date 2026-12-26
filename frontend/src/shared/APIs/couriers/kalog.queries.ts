import { createMutation, createQuery, type QueryClient } from '@tanstack/solid-query';
import { resolveQueryClient } from '../queryClient';
import { createKalogRate, fetchKalogOptions } from './kalog.api';

export const KALOG_QUERY_KEYS = {
  options: ['kalog', 'options'] as const,
};

export function createKalogOptionsQuery(enabled?: () => boolean, customClient?: QueryClient) {
  const client = resolveQueryClient(customClient);
  return createQuery(
    () => ({
      queryKey: KALOG_QUERY_KEYS.options,
      queryFn: fetchKalogOptions,
      staleTime: 10 * 60_000,
      enabled: enabled ? enabled() : true,
    }),
    () => client
  );
}

export function createKalogRateMutation() {
  return createMutation(() => ({ mutationFn: createKalogRate }));
}
