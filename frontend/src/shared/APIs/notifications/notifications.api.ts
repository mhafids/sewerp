import { apiClient } from '../client';
import { API_ENDPOINTS } from '../endpoints';
import type {
  MarkAllNotificationsReadPayload,
  NotificationItem,
  NotificationsListPayload,
} from './notifications.types';

/** Ambil notifikasi terbaru (broadcast) + jumlah unread. */
export async function fetchNotifications(): Promise<NotificationsListPayload> {
  const res = await apiClient<NotificationsListPayload>(API_ENDPOINTS.NOTIFICATIONS, {
    method: 'GET',
  });
  return res.data ?? { items: [], unread_count: 0 };
}

/** Tandai satu notifikasi sebagai dibaca; mengembalikan unread terbaru. */
export async function markNotificationRead(id: string): Promise<{ unread_count: number }> {
  const res = await apiClient<{ unread_count: number }>(API_ENDPOINTS.NOTIFICATION_READ(id), {
    method: 'PUT',
  });
  return res.data ?? { unread_count: 0 };
}

/** Tandai semua notifikasi sebagai dibaca. */
export async function markAllNotificationsRead(): Promise<MarkAllNotificationsReadPayload> {
  const res = await apiClient<MarkAllNotificationsReadPayload>(API_ENDPOINTS.NOTIFICATIONS_READ_ALL, {
    method: 'PUT',
  });
  return (
    res.data ?? { updated_count: 0, unread_count: 0 }
  );
}

export type { NotificationItem };
