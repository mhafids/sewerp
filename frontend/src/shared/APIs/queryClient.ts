import { QueryClient, useQueryClient } from '@tanstack/solid-query';

export const sharedQueryClient = new QueryClient({
  defaultOptions: {
    queries: {
      staleTime: 10_000,
      retry: 1,
      refetchOnWindowFocus: true,
    },
  },
});

export function resolveQueryClient(customClient?: QueryClient): QueryClient {
  if (customClient) return customClient;
  try {
    return useQueryClient();
  } catch {
    return sharedQueryClient;
  }
}
