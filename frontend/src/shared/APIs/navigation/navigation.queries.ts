import { createQuery, type QueryClient } from '@tanstack/solid-query';
import { resolveQueryClient } from '../queryClient';
import { fetchSidebarMenu } from './navigation.api';

export const SIDEBAR_MENU_QUERY_KEY = ['shared', 'navigation', 'sidebar'] as const;

export function createSidebarMenuQuery(customClient?: QueryClient, enabled?: () => boolean) {
  const client = resolveQueryClient(customClient);
  return createQuery(
    () => ({
      queryKey: SIDEBAR_MENU_QUERY_KEY,
      queryFn: fetchSidebarMenu,
      enabled: enabled ? enabled() : true,
    }),
    () => client
  );
}
