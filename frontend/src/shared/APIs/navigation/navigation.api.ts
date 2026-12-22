import { apiClient } from '../client';
import { API_ENDPOINTS } from '../endpoints';
import type { SidebarMenuPayload } from './navigation.types';

/**
 * Sidebar navigation is stored in the database and filtered server-side by the
 * caller's permissions. The client never falls back to a hardcoded menu.
 */
export async function fetchSidebarMenu(): Promise<SidebarMenuPayload> {
  const res = await apiClient<SidebarMenuPayload>(API_ENDPOINTS.NAVIGATION, { method: 'GET' });
  return res.data;
}
