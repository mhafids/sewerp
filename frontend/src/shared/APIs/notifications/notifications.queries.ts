import { createMutation, createQuery, type QueryClient } from '@tanstack/solid-query';
import { resolveQueryClient } from '../queryClient';
import {
  fetchNotifications,
  markAllNotificationsRead,
  markNotificationRead,
} from './notifications.api';
import type { NotificationsListPayload } from './notifications.types';

export const NOTIFICATIONS_QUERY_KEY = ['shared', 'notifications'] as const;

// Polling 30 detik agar bell notifikasi terbaru dari backend (trigger order/
// payment) tampil tanpa reload halaman.
const NOTIFICATIONS_REFETCH_MS = 30_000;

export function createNotificationsQuery(customClient?: QueryClient) {
  const client = resolveQueryClient(customClient);
  return createQuery(
    () => ({
      queryKey: NOTIFICATIONS_QUERY_KEY,
      queryFn: fetchNotifications,
      refetchInterval: NOTIFICATIONS_REFETCH_MS,
    }),
    () => client
  );
}

export function createMarkNotificationReadMutation(customClient?: QueryClient) {
  const client = resolveQueryClient(customClient);
  return createMutation(
    () => ({
      mutationFn: (id: string) => markNotificationRead(id),
      onSuccess: (data, id) => {
        client.setQueryData<NotificationsListPayload>(NOTIFICATIONS_QUERY_KEY, (prev) => {
          if (!prev) return { items: [], unread_count: data.unread_count };
          return {
            items: prev.items.map((item) =>
              item.id === id ? { ...item, read: true } : item
            ),
            unread_count: data.unread_count,
          };
        });
      },
    }),
    () => client
  );
}

export function createMarkAllNotificationsReadMutation(customClient?: QueryClient) {
  const client = resolveQueryClient(customClient);
  return createMutation(
    () => ({
      mutationFn: markAllNotificationsRead,
      onSuccess: (data) => {
        client.setQueryData<NotificationsListPayload>(NOTIFICATIONS_QUERY_KEY, (prev) => {
          if (!prev) return { items: [], unread_count: data.unread_count };
          return {
            items: prev.items.map((item) => ({ ...item, read: true })),
            unread_count: data.unread_count,
          };
        });
        void client.invalidateQueries({ queryKey: NOTIFICATIONS_QUERY_KEY });
      },
    }),
    () => client
  );
}
