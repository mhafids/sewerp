export type NotificationTone = 'info' | 'success' | 'warning' | 'danger';

export interface NotificationItem {
  id: string;
  title: string;
  message: string;
  created_at: string;
  read: boolean;
  tone?: NotificationTone;
  href?: string;
}

export interface NotificationsListPayload {
  items: NotificationItem[];
  unread_count: number;
}

export interface MarkAllNotificationsReadPayload {
  updated_count: number;
  unread_count: number;
}
